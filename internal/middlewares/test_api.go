package middlewares

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"

	"github.com/Molov30/bank_chat/internal/types"
)

func SetToken(c echo.Context, uid types.UserID) {
	now := time.Now()
	token := &jwt.Token{
		Claims: claims{
			RegisteredClaims: jwt.RegisteredClaims{
				IssuedAt:  jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
			},
			Subject: uid,
			ResourceAccess: map[string]struct {
				Roles []string `json:"roles"`
			}{
				"chat-ui-client": {Roles: []string{"support-chat-client"}},
			},
		},
	}
	c.Set(tokenCtxKey, token)
}
