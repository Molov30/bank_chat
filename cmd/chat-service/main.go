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
	clientv1 "github.com/Molov30/bank_chat/internal/server-client/v1"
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
			logger.WithProductionMode(cfg.Global.IsProd()),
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

	v1Swagger, err := clientv1.GetSwagger()
	if err != nil {
		return fmt.Errorf("get client v1 swagger: %v", err)
	}

	keycloakClient, err := initKeycloakClient(cfg.Clients.Keycloak, cfg.Global.IsProd())
	if err != nil {
		return fmt.Errorf("init keycloak client: %v", err)
	}

	srvClient, err := initServerClient(ctx,
		NewOptions(
			cfg.Servers.Client.Addr,
			cfg.Servers.Client.AllowOrigins,
			v1Swagger,
			cfg.Servers.Client.Access.Resource,
			cfg.Servers.Client.Access.Role,
			keycloakClient,
			cfg.Servers.Client.DB,
			WithProdMode(cfg.Global.IsProd()),
		))
	if err != nil {
		return fmt.Errorf("init server client: %v", err)
	}

	eg, ctx := errgroup.WithContext(ctx)

	// Run servers.
	eg.Go(func() error { return srvDebug.Run(ctx) })

	eg.Go(func() error { return srvClient.Run(ctx) })

	// Run services.
	// Ждут своего часа.
	// ...

	if err = eg.Wait(); err != nil && !errors.Is(err, context.Canceled) {
		return fmt.Errorf("wait app stop: %v", err)
	}

	return nil
}
