package serverdebug

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/pprof"
	"time"

	"github.com/ASsssker/proxy/bank_chat/internal/buildinfo"
	"github.com/ASsssker/proxy/bank_chat/internal/logger"
	"github.com/ASsssker/proxy/bank_chat/internal/validator"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
	"golang.org/x/sync/errgroup"
)

const (
	readHeaderTimeout = time.Second
	shutdownTimeout   = 3 * time.Second
)

//go:generate options-gen -out-filename=server_options.gen.go -from-struct=Options
type Options struct {
	addr string `option:"mandatory" validate:"required,hostname_port"`
}

type Server struct {
	lg  *zap.Logger
	srv *http.Server
}

func New(opts Options) (*Server, error) {
	if err := validator.Validator.Struct(opts); err != nil {
		return nil, fmt.Errorf("failed to validate debug server options: %v", err)
	}

	lg := zap.L().Named("server-debug")

	e := echo.New()
	e.Use(middleware.Recover())

	e.HTTPErrorHandler = func(err error, eCtx echo.Context) {
		if err != nil {
			lg.Error(err.Error())
			if errors.Is(err, logger.ErrUnexpectedLevel) {
				_ = eCtx.NoContent(http.StatusBadRequest)
				return
			}

			_ = eCtx.NoContent(http.StatusInternalServerError)
		}
	}

	s := &Server{
		lg: lg,
		srv: &http.Server{
			Addr:              opts.addr,
			Handler:           e,
			ReadHeaderTimeout: readHeaderTimeout,
		},
	}
	index := newIndexPage()

	e.GET("/version", s.Version)
	index.addPage("/version", "Get build information")

	e.GET("/log/level", s.GetLoggerLevel)
	e.PUT("/log/level", s.SetLoggerLevel)

	e.GET("/debug/pprof", echo.WrapHandler(http.HandlerFunc(pprof.Index)))
	index.addPage("/debug/pprof", "/debug/pprof/")

	e.GET("/debug/pprof/cmdline", echo.WrapHandler(http.HandlerFunc(pprof.Cmdline)))
	index.addPage("/debug/pprof/cmdline", "/debug/pprof/cmdline")

	e.GET("/debug/pprof/profile", echo.WrapHandler(http.HandlerFunc(pprof.Profile)))
	index.addPage("/debug/pprof/profile", "/debug/pprof/profile")

	e.GET("/debug/pprof/symbol", echo.WrapHandler(http.HandlerFunc(pprof.Symbol)))
	index.addPage("/debug/pprof/symbol", "/debug/pprof/symbol")

	e.GET("/debug/pprof/trace", echo.WrapHandler(http.HandlerFunc(pprof.Trace)))
	index.addPage("/debug/pprof/trace", "/debug/pprof/trace")

	e.GET("/debug/error", s.CreateErrorLog)
	index.addPage("/debug/error", "Create error log")

	e.GET("/", index.handler)
	return s, nil
}

func (s *Server) Run(ctx context.Context) error {
	eg, ctx := errgroup.WithContext(ctx)

	eg.Go(func() error {
		<-ctx.Done()

		ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		return s.srv.Shutdown(ctx) //nolint:contextcheck // graceful shutdown with new context
	})

	eg.Go(func() error {
		s.lg.Info("listen and serve", zap.String("addr", s.srv.Addr))

		if err := s.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("listen and serve: %v", err)
		}
		return nil
	})

	return eg.Wait()
}

func (s *Server) GetLoggerLevel(eCtx echo.Context) error {
	level := logger.GetLoggerLevel()
	return eCtx.JSON(http.StatusOK, map[string]string{"level": level})
}

func (s *Server) SetLoggerLevel(eCtx echo.Context) error {
	level := eCtx.FormValue("level")
	if level == "" {
		return eCtx.NoContent(http.StatusBadRequest)
	}

	if err := logger.SetLoggerlevel(level); err != nil {
		return fmt.Errorf("failed to set logger level: %w", err)
	}

	s.lg.Debug("change logger level", zap.String("new_level", level))

	return nil
}

func (s *Server) Version(eCtx echo.Context) error {
	return eCtx.JSON(http.StatusOK, buildinfo.BuildInfo)
}

func (s *Server) CreateErrorLog(eCtx echo.Context) error {
	s.lg.Error("debug error")
	return eCtx.NoContent(http.StatusOK)
}
