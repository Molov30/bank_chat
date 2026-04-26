package chatsrepo

import (
	"context"
	"fmt"

	"github.com/Molov30/bank_chat/internal/store/chat"
	"github.com/Molov30/bank_chat/internal/types"
)

func (r *Repo) CreateIfNotExists(ctx context.Context, userID types.UserID) (types.ChatID, error) {
	chatID, err := r.db.Chat(ctx).
		Create().
		SetClientID(userID).
		OnConflictColumns(chat.FieldClientID).
		Ignore().
		ID(ctx)
	if err != nil {
		return types.ChatIDNil, fmt.Errorf("failed to create if not exists chat: %v", err)
	}

	return chatID, nil
}
