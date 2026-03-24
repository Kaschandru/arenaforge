package config

import (
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	Database DatabaseConfig
	Redis    RedisConfig
	Storage  StorageConfig
	Auth     AuthConfig
	Tenant   TenantConfig
}

type AppConfig struct {
	Env      string `mapstructure:"env"`
	Port     string `mapstructure:"port"`
	LogLevel string `mapstructure:"log_level"`
}

type DatabaseConfig struct {
	Dialect      string `mapstructure:"dialect"`
	Host         string `mapstructure:"host"`
	Port         string `mapstructure:"port"`
	User         string `mapstructure:"user"`
	Password     string `mapstructure:"password"`
	Name         string `mapstructure:"name"`
	SSLMode      string `mapstructure:"ssl_mode"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
}

type RedisConfig struct {
	Addr     string `mapstructure:"addr"`
	Password string `mapstructure:"password"`
	DB       int    `mapstructure:"db"`
}

type StorageConfig struct {
	Provider  string `mapstructure:"provider"`
	Endpoint  string `mapstructure:"endpoint"`
	AccessKey string `mapstructure:"access_key"`
	SecretKey string `mapstructure:"secret_key"`
	Bucket    string `mapstructure:"bucket"`
	UseSSL    bool   `mapstructure:"use_ssl"`
	LocalPath string `mapstructure:"local_path"` // only used when Provider == "local"
	BaseURL   string `mapstructure:"base_url"`   // public URL prefix for serving stored files
}

type AuthConfig struct {
	// Provider selects the auth backend: "jwt" (default) or "oidc" (SSO)
	Provider string `mapstructure:"provider"`

	// JWT-specific
	Secret string `mapstructure:"secret"`
	Expiry string `mapstructure:"expiry"`

	// OIDC-specific (only used when Provider == "oidc")
	OIDCIssuerURL    string `mapstructure:"oidc_issuer_url"`
	OIDCClientID     string `mapstructure:"oidc_client_id"`
	OIDCJWKSUrl      string `mapstructure:"oidc_jwks_url"`     // auto-discovered if empty
	OIDCClaimPlayer  string `mapstructure:"oidc_claim_player"` // defaults to "sub"
	OIDCClaimEmail   string `mapstructure:"oidc_claim_email"`  // defaults to "email"
	OIDCClaimRoles   string `mapstructure:"oidc_claim_roles"`  // defaults to "roles"
}

type TenantConfig struct {
	Mode      string `mapstructure:"mode"`
	Header    string `mapstructure:"header"`
	DefaultID string `mapstructure:"default_id"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath("./internal/infra/config")
	viper.AddConfigPath(".")

	viper.SetEnvPrefix("AF")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	// Defaults
	viper.SetDefault("app.env", "development")
	viper.SetDefault("app.port", "8080")
	viper.SetDefault("app.log_level", "debug")
	viper.SetDefault("database.dialect", "postgres")
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "5432")
	viper.SetDefault("database.ssl_mode", "disable")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 5)
	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("tenant.mode", "shared")
	viper.SetDefault("tenant.header", "X-Tenant-ID")

	// Explicit bindings for keys with underscores — AutomaticEnv + Unmarshal
	// can miss these when the env var contains multiple underscores.
	_ = viper.BindEnv("tenant.default_id", "AF_TENANT_DEFAULT_ID")
	_ = viper.BindEnv("database.ssl_mode", "AF_DATABASE_SSL_MODE")
	_ = viper.BindEnv("database.max_open_conns", "AF_DATABASE_MAX_OPEN_CONNS")
	_ = viper.BindEnv("database.max_idle_conns", "AF_DATABASE_MAX_IDLE_CONNS")
	_ = viper.BindEnv("app.log_level", "AF_APP_LOG_LEVEL")
	_ = viper.BindEnv("auth.oidc_issuer_url", "AF_AUTH_OIDC_ISSUER_URL")
	_ = viper.BindEnv("auth.oidc_client_id", "AF_AUTH_OIDC_CLIENT_ID")
	_ = viper.BindEnv("auth.oidc_jwks_url", "AF_AUTH_OIDC_JWKS_URL")
	_ = viper.BindEnv("auth.oidc_claim_player", "AF_AUTH_OIDC_CLAIM_PLAYER")
	_ = viper.BindEnv("auth.oidc_claim_email", "AF_AUTH_OIDC_CLAIM_EMAIL")
	_ = viper.BindEnv("auth.oidc_claim_roles", "AF_AUTH_OIDC_CLAIM_ROLES")
	_ = viper.BindEnv("storage.access_key", "AF_STORAGE_ACCESS_KEY")
	_ = viper.BindEnv("storage.secret_key", "AF_STORAGE_SECRET_KEY")
	_ = viper.BindEnv("storage.use_ssl", "AF_STORAGE_USE_SSL")
	_ = viper.BindEnv("storage.local_path", "AF_STORAGE_LOCAL_PATH")
	_ = viper.BindEnv("storage.base_url", "AF_STORAGE_BASE_URL")

	viper.SetDefault("storage.provider", "local")
	viper.SetDefault("storage.local_path", "./uploads")
	viper.SetDefault("storage.base_url", "http://localhost:8080/uploads")
	viper.SetDefault("storage.bucket", "arenaforge")

	_ = viper.ReadInConfig()

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
