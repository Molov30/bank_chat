package config

type Config struct {
	Global  GlobalConfig  `toml:"global"`
	Log     LogConfig     `toml:"log"`
	Servers ServersConfig `toml:"servers"`
	Sentry  SentryConfig  `toml:"sentry"`
	TLS     TLSConfig     `toml:"tls"`
	Clients ClientsConfig `toml:"clients"`
}

type GlobalConfig struct {
	Env string `toml:"env" validate:"required,oneof=dev stage prod"`
}

func (c GlobalConfig) IsProd() bool {
	return c.Env == "prod"
}

type LogConfig struct {
	Level string `toml:"level" validate:"required,oneof=debug info warn error"`
}

type ServersConfig struct {
	Debug  DebugServerConfig `toml:"debug"`
	Client ClientServerDebug `toml:"client"`
}

type DebugServerConfig struct {
	Addr string `toml:"addr" validate:"required,hostname_port"`
}

type ClientServerDebug struct {
	Addr         string         `toml:"addr" validate:"required,hostname_port"`
	AllowOrigins []string       `toml:"allow_origins" validate:"required,dive,url"`
	Access       AccessConfig   `toml:"required_access" validate:"required"`
	DB           PostgresConfig `toml:"db" validate:"required"`
}

type AccessConfig struct {
	Resource string `toml:"resource" validate:"required"`
	Role     string `toml:"role" validate:"required"`
}

type SentryConfig struct {
	DSN string `toml:"dsn" validate:"uri"`
}

type TLSConfig struct {
	CertPath string `toml:"cert_path" validate:"filepath"`
}

type ClientsConfig struct {
	Keycloak KeycloakConfig `toml:"keycloak" validate:"required"`
}

type KeycloakConfig struct {
	BasePath     string `toml:"base_path" validate:"required,url"`
	Realm        string `toml:"realm" validate:"required"`
	ClientID     string `toml:"client_id" validate:"required"`
	ClientSecret string `toml:"client_secret" validate:"required"`
	DebugMode    bool   `toml:"debug_mode"`
}

type PostgresConfig struct {
	Address  string `toml:"psql_addr" validate:"required,hostname_port"`
	User     string `toml:"psql_user" validate:"required"`
	Password string `toml:"psql_password" validate:"required"`
	Database string `toml:"psql_database" validate:"required"`
	Debug    bool   `toml:"psql_debug" default:"false"`
}
