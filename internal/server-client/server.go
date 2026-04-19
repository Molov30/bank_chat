package serverclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	oapimdlwr "github.com/oapi-codegen/echo-middleware"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"

	keycloakclient "github.com/Molov30/bank_chat/internal/clients/keycloak"
	"github.com/Molov30/bank_chat/internal/middlewares"
	clientv1 "github.com/Molov30/bank_chat/internal/server-client/v1"
)

const (
	readHeaderTimeout = time.Second
	shutdownTimeout   = 3 * time.Second
)

//go:generate options-gen -out-filename=server_options.gen.go -from-struct=Options
type Options struct {
	logger        *zap.Logger              `option:"mandatory" validate:"required"`
	addr          string                   `option:"mandatory" validate:"required,hostname_port"`
	allowOrigins  []string                 `option:"mandatory" validate:"min=1"`
	v1Swagger     *openapi3.T              `option:"mandatory" validate:"required"`
	v1Handlers    clientv1.ServerInterface `option:"mandatory" validate:"required"`
	resource      string                   `option:"mandatory" validate:"required"`
	role          string                   `option:"mandatory" validate:"required"`
	keyclokClient *keycloakclient.Client   `option:"mandatory" validate:"required"`
	errorHandler  echo.HTTPErrorHandler    `option:"mandatory" validate:"required"`
}

type Server struct {
	lg  *zap.Logger
	srv *http.Server
}

func New(opts Options) (*Server, error) {
	if err := opts.Validate(); err != nil {
		return nil, fmt.Errorf("failed to validate server options: %v", err)
	}

	e := echo.New()
	e.HTTPErrorHandler = opts.errorHandler
	e.Use(
		middlewares.NewRecovery(opts.logger),
		middlewares.NewRequestLogger(opts.logger),
		middleware.CORSWithConfig(middleware.CORSConfig{
			AllowOrigins: opts.allowOrigins,
			AllowMethods: []string{echo.POST},
		}),
		middlewares.NewBodyLimit(),
		middlewares.NewKeycloakTokenAuth(opts.keyclokClient, opts.resource, opts.role),
	)

	v1 := e.Group("v1",
		oapimdlwr.OapiRequestValidatorWithOptions(opts.v1Swagger, &oapimdlwr.Options{
			SilenceServersWarning: true,
			Options: openapi3filter.Options{
				ExcludeRequestBody:  false,
				ExcludeResponseBody: true,
				AuthenticationFunc:  openapi3filter.NoopAuthenticationFunc,
			},
		}))
	clientv1.RegisterHandlers(v1, opts.v1Handlers)

	return &Server{
		lg: opts.logger,
		srv: &http.Server{
			Addr:        opts.addr,
			Handler:     e,
			ReadTimeout: readHeaderTimeout,
		},
	}, nil
}

func (s *Server) Run(ctx context.Context) error {
	eg, ctx := errgroup.WithContext(ctx)

	eg.Go(func() error {
		<-ctx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		//nolint:contextcheck // parent ctx is already cancelled here
		return s.srv.Shutdown(shutdownCtx)
	})

	eg.Go(func() error {
		s.lg.Info("listen and serve", zap.String("addr", s.srv.Addr))
		if err := s.srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	})

	return eg.Wait()
}
