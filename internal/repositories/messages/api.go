package messagesrepo

import (
	"context"
	"errors"
	"fmt"

	"github.com/Molov30/bank_chat/internal/store"
	"github.com/Molov30/bank_chat/internal/store/message"
	"github.com/Molov30/bank_chat/internal/types"
)

var ErrMsgNotFound = errors.New("message not found")

func (r *Repo) GetMessageByRequestID(ctx context.Context, reqID types.RequestID) (*Message, error) {
	msg, err := r.db.Message(ctx).
		Query().
		Where(message.InitialRequestID(reqID)).
		Only(ctx)
	if err != nil {
		if store.IsNotFound(err) {
			return nil, ErrMsgNotFound
		}
		return nil, fmt.Errorf("failed to get msg by req id: %v", err)
	}

	adaptMsg := adaptStoreMessage(msg)
	return &adaptMsg, nil
}

// CreateClientVisible creates a message that is visible only to the client.
func (r *Repo) CreateClientVisible(
	ctx context.Context,
	reqID types.RequestID,
	problemID types.ProblemID,
	chatID types.ChatID,
	authorID types.UserID,
	msgBody string,
) (*Message, error) {
	msg, err := r.db.Message(ctx).
		Create().
		SetInitialRequestID(reqID).
		SetProblemID(problemID).
		SetChatID(chatID).
		SetAuthorID(authorID).
		SetBody(msgBody).
		SetIsVisibleForClient(true).
		Save(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to create client visible msg: %v", err)
	}

	adaptMsg := adaptStoreMessage(msg)
	return &adaptMsg, nil
}
