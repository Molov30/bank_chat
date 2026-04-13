package main

import (
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"go.uber.org/zap"

	keycloakclient "github.com/Molov30/bank_chat/internal/clients/keycloak"
	"github.com/Molov30/bank_chat/internal/config"
	serverclient "github.com/Molov30/bank_chat/internal/server-client"
	clientv1 "github.com/Molov30/bank_chat/internal/server-client/v1"
)

const nameServerClient = "server-client"

func initServerClient(
	addr string,
	allowOrigins []string,
	v1Swagger *openapi3.T,
	resource, role string,
	kClient *keycloakclient.Client,
) (*serverclient.Server, error) {
	lg := zap.L().Named(nameServerClient)

	v1Handlers, err := clientv1.NewHandlers(clientv1.NewOptions(lg))
	if err != nil {
		return nil, fmt.Errorf("create v1 handlers: %v", err)
	}

	srv, err := serverclient.New(serverclient.NewOptions(
		lg,
		addr,
		allowOrigins,
		v1Swagger,
		v1Handlers,
		resource,
		role,
		kClient,
	))
	if err != nil {
		return nil, fmt.Errorf("build server: %v", err)
	}

	return srv, nil
}

func initKeycloakClient(cfg config.KeycloakConfig, env string) (*keycloakclient.Client, error) {
	if cfg.DebugMode && env == "prod" {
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
