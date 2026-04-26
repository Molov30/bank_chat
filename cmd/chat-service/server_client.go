package main

import (
	"context"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"go.uber.org/zap"

	keycloakclient "github.com/Molov30/bank_chat/internal/clients/keycloak"
	"github.com/Molov30/bank_chat/internal/config"
	chatsrepo "github.com/Molov30/bank_chat/internal/repositories/chats"
	messagesrepo "github.com/Molov30/bank_chat/internal/repositories/messages"
	problemsrepo "github.com/Molov30/bank_chat/internal/repositories/problems"
	serverclient "github.com/Molov30/bank_chat/internal/server-client"
	"github.com/Molov30/bank_chat/internal/server-client/errhandler"
	clientv1 "github.com/Molov30/bank_chat/internal/server-client/v1"
	"github.com/Molov30/bank_chat/internal/store"
	gethistory "github.com/Molov30/bank_chat/internal/usecases/client/get-history"
	sendmessage "github.com/Molov30/bank_chat/internal/usecases/client/send-message"
)

const nameServerClient = "server-client"

//go:generate options-gen -out-filename=server_client_options.gen.go -from-struct=Options
type Options struct {
	addr         string                 `option:"mandatory" validate:"required,hostname_port"`
	allowOrigins []string               `option:"mandatory" validate:"required,dive,url"`
	v1Swagger    *openapi3.T            `option:"mandatory" validate:"required"`
	resource     string                 `option:"mandatory" validate:"required"`
	role         string                 `option:"mandatory" validate:"required"`
	kClient      *keycloakclient.Client `option:"mandatory" validate:"required"`
	dbConfig     config.PostgresConfig  `option:"mandatory" validate:"required"`
	prodMode     bool
}

func initServerClient(ctx context.Context, opts Options) (*serverclient.Server, error) {
	lg := zap.L().Named(nameServerClient)

	db, err := initDB(ctx, opts.dbConfig, opts.prodMode)
	if err != nil {
		return nil, fmt.Errorf("failed to init db: %v", err)
	}

	getHistoryUseCase, err := initGetHistoryUseCase(db)
	if err != nil {
		return nil, fmt.Errorf("failed init get history use case :%v", err)
	}

	sendMsgUseCase, err := initSendMsgUseCase(db)
	if err != nil {
		return nil, fmt.Errorf("failed init send msg use case: %v", err)
	}

	v1Handlers, err := clientv1.NewHandlers(clientv1.NewOptions(*getHistoryUseCase, sendMsgUseCase))
	if err != nil {
		return nil, fmt.Errorf("create v1 handlers: %v", err)
	}
	errHandler, err := errhandler.New(errhandler.NewOptions(lg, opts.prodMode, errhandler.ResponseBuilder))
	if err != nil {
		return nil, fmt.Errorf("failed to new error handler: %v", err)
	}

	//nolint:contextcheck // request context is obtained inside echo middleware via eCtx.Request().Context()
	srv, err := serverclient.New(serverclient.NewOptions(
		lg,
		opts.addr,
		opts.allowOrigins,
		opts.v1Swagger,
		v1Handlers,
		opts.resource,
		opts.role,
		opts.kClient,
		errHandler.Handle,
	))
	if err != nil {
		return nil, fmt.Errorf("build server: %v", err)
	}

	return srv, nil
}

func initKeycloakClient(cfg config.KeycloakConfig, isProd bool) (*keycloakclient.Client, error) {
	if cfg.DebugMode && isProd {
		zap.L().Warn("keycloak client debug mode is enabled in production environment")
	}

	client, err := keycloakclient.New(keycloakclient.NewOptions(
		cfg.BasePath,
		cfg.Realm,
		cfg.ClientID,
		cfg.ClientSecret,
		keycloakclient.WithDebugMode(cfg.DebugMode),
	))
	if err != nil {
		return nil, fmt.Errorf("failed to create keycloak client: %v", err)
	}
	return client, nil
}

func initDB(ctx context.Context, cfg config.PostgresConfig, isProd bool) (*store.Database, error) {
	if cfg.Debug && isProd {
		zap.L().Warn("PSQL client debug mode is enabled in production environment")
	}
	client, err := store.NewPSQLClient(store.NewPSQLOptions(
		cfg.Address,
		cfg.User,
		cfg.Password,
		cfg.Database,
	))
	if err != nil {
		return nil, fmt.Errorf("failed to new psql client: %v", err)
	}

	if err := client.Schema.Create(ctx); err != nil {
		return nil, fmt.Errorf("failed to create db schemas: %v", err)
	}

	return store.NewDatabase(client), nil
}

func initGetHistoryUseCase(db *store.Database) (*gethistory.UseCase, error) {
	msgRepo, err := messagesrepo.New(messagesrepo.NewOptions(db))
	if err != nil {
		return nil, fmt.Errorf("failed to new message repo: %v", err)
	}

	getHistoryUseCase, err := gethistory.New(gethistory.NewOptions(msgRepo))
	if err != nil {
		return nil, fmt.Errorf("failed to new get history use case :%v", err)
	}
	return &getHistoryUseCase, nil
}

func initSendMsgUseCase(db *store.Database) (*sendmessage.UseCase, error) {
	msgRepo, err := messagesrepo.New(messagesrepo.NewOptions(db))
	if err != nil {
		return nil, fmt.Errorf("failed to new message repo: %v", err)
	}

	chatRepo, err := chatsrepo.New(chatsrepo.NewOptions(db))
	if err != nil {
		return nil, fmt.Errorf("failed to new chat repo: %v", err)
	}

	problemRepo, err := problemsrepo.New(problemsrepo.NewOptions(db))
	if err != nil {
		return nil, fmt.Errorf("failed to new problem repo: %v", err)
	}

	sendMsgUseCase, err := sendmessage.New(sendmessage.NewOptions(chatRepo, msgRepo, problemRepo, db))
	if err != nil {
		return nil, fmt.Errorf("failed to new send mgs use case: %v", err)
	}
	return &sendMsgUseCase, nil
}
