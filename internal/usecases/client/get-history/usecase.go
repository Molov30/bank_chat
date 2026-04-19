package gethistory

import (
	"context"
	"errors"
	"fmt"

	"github.com/Molov30/bank_chat/internal/cursor"
	messagesrepo "github.com/Molov30/bank_chat/internal/repositories/messages"
	"github.com/Molov30/bank_chat/internal/types"
)

//go:generate mockgen -source=$GOFILE -destination=mocks/usecase_mock.gen.go -package=gethistorymocks

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrInvalidCursor  = errors.New("invalid cursor")
)

type messagesRepository interface {
	GetClientChatMessages(
		ctx context.Context,
		clientID types.UserID,
		pageSize int,
		cursor *messagesrepo.Cursor,
	) ([]messagesrepo.Message, *messagesrepo.Cursor, error)
}

//go:generate options-gen -out-filename=usecase_options.gen.go -from-struct=Options
type Options struct {
	msgRepo messagesRepository `option:"mandatory" validate:"required"`
}

type UseCase struct {
	Options
}

func New(opts Options) (UseCase, error) {
	if err := opts.Validate(); err != nil {
		return UseCase{}, fmt.Errorf("failed to validate get history use case options: %v", err)
	}
	return UseCase{Options: opts}, nil
}

func (u UseCase) Handle(ctx context.Context, req Request) (Response, error) {
	if err := req.Validate(); err != nil {
		return Response{}, fmt.Errorf("failed to validate requirest: %w: %v", ErrInvalidRequest, err)
	}

	var curs *messagesrepo.Cursor
	if req.Cursor != "" {
		var c messagesrepo.Cursor
		if err := cursor.Decode(req.Cursor, &c); err != nil {
			return Response{}, fmt.Errorf("failed to decode cursor: %w: %v", ErrInvalidCursor, err)
		}
		curs = &c
	}

	messages, nextCurs, err := u.msgRepo.GetClientChatMessages(ctx, req.ClientID, req.PageSize, curs)
	if err != nil {
		if errors.Is(err, messagesrepo.ErrInvalidCursor) {
			return Response{}, fmt.Errorf("%w: %v", ErrInvalidCursor, err)
		}
		return Response{}, fmt.Errorf("failed to get client chat messages: %v", err)
	}

	var cursResp string
	if nextCurs != nil {
		cursResp, err = cursor.Encode(nextCurs)
		if err != nil {
			return Response{}, fmt.Errorf("failed to encode cursor: %v", err)
		}
	}

	respMsgs := make([]Message, 0, len(messages))
	for _, msg := range messages {
		isReceived := !msg.IsBlocked && msg.IsVisibleForManager
		respMsgs = append(respMsgs, Message{
			ID:         msg.ID,
			AuthorID:   msg.AuthorID,
			Body:       msg.Body,
			CreatedAt:  msg.CreatedAt,
			IsBlocked:  msg.IsBlocked,
			IsReceived: isReceived,
			IsService:  msg.IsService,
		})
	}

	return Response{NextCursor: cursResp, Messages: respMsgs}, nil
}
