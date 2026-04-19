package middlewares

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"

	"github.com/Molov30/bank_chat/internal/errors"
)

// bodyLimitSize is the HTTP request body size limit.
// Based on NFR: max chat message body is 3000 Unicode symbols × 4 bytes = 12 000 bytes → ceil(12000/1024) ~= 13 KB.
const bodyLimitSize = "13K"

func NewRequestLogger(lg *zap.Logger) echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		Skipper: func(c echo.Context) bool {
			return c.Request().Method == http.MethodOptions
		},
		HandleError:  true,
		LogLatency:   true,
		LogRemoteIP:  true,
		LogHost:      true,
		LogMethod:    true,
		LogURIPath:   true,
		LogRequestID: true,
		LogUserAgent: true,
		LogStatus:    true,
		LogError:     true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			var uid string
			if id, ok := userID(c); ok {
				uid = id.String()
			}

			fields := []zap.Field{
				zap.Duration("latency", v.Latency),
				zap.String("remote_ip", v.RemoteIP),
				zap.String("host", v.Host),
				zap.String("method", v.Method),
				zap.String("path", v.URIPath),
				zap.String("request_id", v.RequestID),
				zap.String("user_agent", v.UserAgent),
				zap.String("user_id", uid),
			}

			if v.Error != nil {
				status := errors.GetServerErrorCode(v.Error)
				fields = append(fields, zap.Error(v.Error), zap.Int("status", status))
				lg.Error("request", fields...)
			} else {
				fields = append(fields, zap.Int("status", v.Status))
				lg.Info("request", fields...)
			}

			return nil
		},
	})
}

func NewRecovery(lg *zap.Logger) echo.MiddlewareFunc {
	return middleware.RecoverWithConfig(middleware.RecoverConfig{
		LogErrorFunc: func(_ echo.Context, err error, stack []byte) error {
			lg.Error("panic recovered",
				zap.Error(err),
				zap.ByteString("stack", stack),
			)
			return nil
		},
	})
}

func NewBodyLimit() echo.MiddlewareFunc {
	return middleware.BodyLimit(bodyLimitSize)
}
