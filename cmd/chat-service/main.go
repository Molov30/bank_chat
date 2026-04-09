package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"

	"github.com/Molov30/bank_chat/internal/config"
	"github.com/Molov30/bank_chat/internal/logger"
	serverdebug "github.com/Molov30/bank_chat/internal/server-debug"
)

var configPath = flag.String("config", "configs/config.toml", "Path to config file")

func init() {
	flag.Parse()
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("run app: %v", err)
	}
}

func run() (errReturned error) {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.ParseAndValidate(*configPath)
	if err != nil {
		return fmt.Errorf("parse and validate config %q: %v", *configPath, err)
	}

	err = logger.Init(
		logger.NewOptions(
			cfg.Log.Level,
			logger.WithProductionMode(cfg.Global.Env == "prod"),
			logger.WithSentryDSN(cfg.Sentry.DSN),
			logger.WithEnv(cfg.Global.Env),
			logger.WithCertPath(cfg.TLS.CertPath),
		),
	)
	if err != nil {
		return fmt.Errorf("init logger: %v", err)
	}

	defer logger.Sync()

	srvDebug, err := serverdebug.New(serverdebug.NewOptions(cfg.Servers.Debug.Addr))
	if err != nil {
		return fmt.Errorf("init debug server: %v", err)
	}

	eg, ctx := errgroup.WithContext(ctx)

	// Run servers.
	eg.Go(func() error { return srvDebug.Run(ctx) })

	// Run services.
	// Ждут своего часа.
	// ...

	if err = eg.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("wait app stop: %v", err)
	}

	return nil
}
