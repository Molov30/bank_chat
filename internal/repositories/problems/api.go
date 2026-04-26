package problemsrepo

import (
	"context"
	"fmt"

	"github.com/Molov30/bank_chat/internal/store"
	"github.com/Molov30/bank_chat/internal/store/problem"
	"github.com/Molov30/bank_chat/internal/types"
)

func (r *Repo) CreateIfNotExists(ctx context.Context, chatID types.ChatID) (types.ProblemID, error) {
	p, err := r.db.Problem(ctx).
		Query().
		Where(problem.ChatID(chatID), problem.ResolvedAtIsNil()).
		Only(ctx)
	if err != nil && !store.IsNotFound(err) {
		return types.ProblemIDNil, nil
	}
	if p != nil {
		return p.ID, nil
	}

	p, err = r.db.Problem(ctx).
		Create().
		SetChatID(chatID).
		Save(ctx)
	if err != nil {
		return types.ProblemIDNil, fmt.Errorf("failed to create problem: %v", err)
	}

	return p.ID, nil
}
