package errhandler

import (
	clientv1 "github.com/Molov30/bank_chat/internal/server-client/v1"
	"github.com/Molov30/bank_chat/pkg/pointer"
)

type Response struct {
	Error clientv1.Error `json:"error"`
}

var ResponseBuilder = func(code int, msg string, details string) any {
	return Response{
		Error: clientv1.Error{
			Code:    clientv1.ErrorCode(code),
			Message: msg,
			Details: pointer.PtrWithZeroAsNil(details),
		},
	}
}
