package gethistory

import (
	"errors"
	"time"

	"github.com/Molov30/bank_chat/internal/types"
	"github.com/Molov30/bank_chat/internal/validator"
)

type Request struct {
	ID       types.RequestID `validate:"required"`
	ClientID types.UserID    `validate:"required"`
	PageSize int             `validate:"omitempty,gte=10,lte=100"`
	Cursor   string          `validate:"omitempty,base64url"`
}

func (r Request) Validate() error {
	if err := validator.Validator.Struct(r); err != nil {
		return err
	}
	cursorSet := r.Cursor != ""
	pageSizeSet := r.PageSize != 0
	switch {
	case !cursorSet && !pageSizeSet:
		return errors.New("either cursor or page_size must be specified")
	case cursorSet && pageSizeSet:
		return errors.New("cursor and page_size cannot be specified together")
	}
	return nil
}

type Response struct {
	NextCursor string
	Messages   []Message
}

type Message struct {
	ID         types.MessageID
	AuthorID   types.UserID
	Body       string
	CreatedAt  time.Time
	IsBlocked  bool
	IsReceived bool
	IsService  bool
}
