package clientv1

import (
	stderr "errors"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/Molov30/bank_chat/internal/errors"
	"github.com/Molov30/bank_chat/internal/middlewares"
	gethistory "github.com/Molov30/bank_chat/internal/usecases/client/get-history"
	"github.com/Molov30/bank_chat/pkg/pointer"
)

func (h Handlers) PostGetHistory(eCtx echo.Context, params PostGetHistoryParams) error {
	ctx := eCtx.Request().Context()
	clientID := middlewares.MustUserID(eCtx)

	var req GetHistoryRequest
	if err := eCtx.Bind(&req); err != nil {
		return errors.NewServerError(http.StatusBadRequest, "failed to bind request", err)
	}

	historyResp, err := h.getHistory.Handle(ctx, gethistory.Request{
		ID:       params.XRequestID,
		ClientID: clientID,
		PageSize: pointer.Indirect(req.PageSize),
		Cursor:   pointer.Indirect(req.Cursor),
	})
	if err != nil {
		if stderr.Is(err, gethistory.ErrInvalidCursor) {
			return errors.NewServerError(http.StatusBadRequest, "invalid cursor", err)
		}
		if stderr.Is(err, gethistory.ErrInvalidRequest) {
			return errors.NewServerError(http.StatusBadRequest, "invalid request", err)
		}
		return fmt.Errorf("failed to handle get history: %v", err)
	}

	resp := getHistryUseCaseRespToHandlerResp(historyResp)
	return eCtx.JSON(http.StatusOK, resp)
}

func getHistryUseCaseRespToHandlerResp(in gethistory.Response) GetHistoryResponse {
	var resp GetHistoryResponse
	msgs := make([]Message, 0, len(in.Messages))
	for _, msg := range in.Messages {
		msgs = append(msgs, useCaseMessageToHandlerMessage(msg))
	}
	resp.Data.Messages = msgs
	resp.Data.Next = pointer.Ptr(in.NextCursor)
	return resp
}

func useCaseMessageToHandlerMessage(in gethistory.Message) Message {
	return Message{
		AuthorId:   pointer.PtrWithZeroAsNil(in.AuthorID),
		Body:       in.Body,
		CreatedAt:  in.CreatedAt,
		Id:         in.ID,
		IsBlocked:  in.IsBlocked,
		IsReceived: in.IsReceived,
		IsService:  in.IsService,
	}
}
