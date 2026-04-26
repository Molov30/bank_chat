package clientv1

import (
	stderr "errors"
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/Molov30/bank_chat/internal/errors"
	"github.com/Molov30/bank_chat/internal/middlewares"
	sendmessage "github.com/Molov30/bank_chat/internal/usecases/client/send-message"
	"github.com/Molov30/bank_chat/pkg/pointer"
)

func (h Handlers) PostSendMessage(eCtx echo.Context, params PostSendMessageParams) error {
	ctx := eCtx.Request().Context()
	clientID := middlewares.MustUserID(eCtx)

	var req SendMessageRequest
	if err := eCtx.Bind(&req); err != nil {
		return errors.NewServerError(http.StatusBadRequest, "failed to bind request", err)
	}

	msgResp, err := h.sendMessage.Handle(ctx, sendmessage.Request{
		ID:          params.XRequestID,
		ClientID:    clientID,
		MessageBody: req.MessageBody,
	})
	if err != nil {
		return useCaseErrToServerErr(err)
	}

	resp := sendMsgUseCaseRespToHandlerResp(msgResp)
	return eCtx.JSON(http.StatusOK, resp)
}

func sendMsgUseCaseRespToHandlerResp(in sendmessage.Response) SendMessageResponse {
	return SendMessageResponse{
		Data: &MessageHeader{
			AuthorId:  pointer.Ptr(in.AuthorID),
			Id:        in.MessageID,
			CreatedAt: in.CreatedAt,
		},
	}
}

func useCaseErrToServerErr(err error) *errors.ServerError {
	switch {
	case stderr.Is(err, sendmessage.ErrChatNotCreated):
		return errors.NewServerError(int(ErrorCodeCreateChatError), "chat not created", err)
	case stderr.Is(err, sendmessage.ErrProblemNotCreated):
		return errors.NewServerError(int(ErrorCodeCreateProblemError), "problem not created", err)
	case stderr.Is(err, sendmessage.ErrInvalidRequest):
		return errors.NewServerError(http.StatusBadRequest, "invalid requiest", err)
	}
	return errors.NewServerError(http.StatusInternalServerError, "internal error", err)
}
