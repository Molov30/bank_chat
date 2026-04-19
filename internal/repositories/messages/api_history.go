package messagesrepo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/Molov30/bank_chat/internal/store/chat"
	"github.com/Molov30/bank_chat/internal/store/message"
	"github.com/Molov30/bank_chat/internal/types"
)

var (
	ErrInvalidPageSize = errors.New("invalid page size")
	ErrInvalidCursor   = errors.New("invalid cursor")
)

type Cursor struct {
	LastCreatedAt time.Time
	PageSize      int
}

// GetClientChatMessages returns Nth page of messages in the chat for client side.
func (r *Repo) GetClientChatMessages(
	ctx context.Context,
	clientID types.UserID,
	pageSize int,
	cursor *Cursor,
) ([]Message, *Cursor, error) {
	pSize := pageSize
	if pageSize != 0 && !isValidPageSize(pageSize) {
		return nil, nil, ErrInvalidPageSize
	}

	if cursor != nil {
		if !isValidPageSize(cursor.PageSize) {
			return nil, nil, fmt.Errorf("cursor invalid page size: %w", ErrInvalidCursor)
		}
		if cursor.LastCreatedAt.Equal(time.Time{}) {
			return nil, nil, fmt.Errorf("cursor invalid last created at: %w", ErrInvalidCursor)
		}
		pSize = cursor.PageSize
	}
	if !isValidPageSize(pSize) {
		return nil, nil, errors.New("expected pageSize or cursor")
	}

	q := r.db.Message(ctx).Query().Where(
		message.HasChatWith(chat.ClientIDEQ(clientID)),
		message.IsVisibleForClient(true),
	).
		Order(message.ByCreatedAt(sql.OrderDesc()))

	if cursor != nil {
		q = q.Where(message.CreatedAtLT(cursor.LastCreatedAt)).Limit(pSize + 1)
	} else {
		q = q.Limit(pSize + 1)
	}

	storeMessages, err := q.All(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to exec get client msgs query: %w", err)
	}
	var nextCursor *Cursor
	if len(storeMessages) > pSize {
		storeMessages = storeMessages[:pSize]
		nextCursor = &Cursor{
			LastCreatedAt: storeMessages[len(storeMessages)-1].CreatedAt,
			PageSize:      pSize,
		}
	}

	messages := make([]Message, 0, len(storeMessages))
	for _, msg := range storeMessages {
		messages = append(messages, adaptStoreMessage(msg))
	}

	return messages, nextCursor, nil
}

func isValidPageSize(pageSize int) bool {
	return pageSize >= 10 && pageSize <= 100
}
