package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Server   ServerConfig
	Auth     AuthConfig
	Core     CoreConfig
	Parser   ParserConfig
	Analytics AnalyticsConfig
	Redis    RedisConfig
	Logging  LoggingConfig
	Metrics  MetricsConfig
	RateLimit RateLimitConfig
}

type ServerConfig struct {
	Address         string
	ReadTimeout     int
	WriteTimeout    int
	IdleTimeout     int
	MaxHeaderBytes  int
	RequestTimeout  int // Timeout for entire request processing (including downstream calls)
}

type AuthConfig struct {
	JWTPublicKeyPath string
	JWTIssuer        string
	JWTAudience      string
}

type CoreConfig struct {
	BaseURL string
	Timeout int
}

type ParserConfig struct {
	BaseURL string
	Timeout int
}

type AnalyticsConfig struct {
	BaseURL string
	Timeout int
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type LoggingConfig struct {
	Level  string
	Format string
}

type MetricsConfig struct {
	Enabled bool
	Path    string
}

type RateLimitConfig struct {
	Enabled  bool
	Requests int
	Window   int // seconds
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../../config")

	// Set defaults
	setDefaults()

	// Read from environment variables
	viper.SetEnvPrefix("GATEWAY")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
	
	// Explicitly bind analytics environment variable
	viper.BindEnv("analytics.base_url", "GATEWAY_ANALYTICS_BASE_URL")

	// Try to read config file (optional)
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	cfg := &Config{}

	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Override with environment variables if set (explicit check for analytics)
	if addr := os.Getenv("GATEWAY_SERVER_ADDRESS"); addr != "" {
		cfg.Server.Address = addr
	}
	if coreURL := os.Getenv("GATEWAY_CORE_BASE_URL"); coreURL != "" {
		cfg.Core.BaseURL = coreURL
	}
	if parserURL := os.Getenv("GATEWAY_PARSER_BASE_URL"); parserURL != "" {
		cfg.Parser.BaseURL = parserURL
	}
	// Explicitly check analytics URL from environment or viper
	analyticsURL := os.Getenv("GATEWAY_ANALYTICS_BASE_URL")
	if analyticsURL == "" {
		// Try to get from viper (with prefix)
		analyticsURL = viper.GetString("analytics.base_url")
	}
	if analyticsURL != "" {
		cfg.Analytics.BaseURL = analyticsURL
	} else if cfg.Analytics.BaseURL == "" {
		// Final fallback to default
		cfg.Analytics.BaseURL = "http://core:8081"
	}
	if jwtKey := os.Getenv("GATEWAY_JWT_PUBLIC_KEY_PATH"); jwtKey != "" {
		cfg.Auth.JWTPublicKeyPath = jwtKey
	}
	if jwtIssuer := os.Getenv("GATEWAY_AUTH_JWT_ISSUER"); jwtIssuer != "" {
		cfg.Auth.JWTIssuer = jwtIssuer
	}
	if jwtAudience := os.Getenv("GATEWAY_AUTH_JWT_AUDIENCE"); jwtAudience != "" {
		cfg.Auth.JWTAudience = jwtAudience
	}
	if redisAddr := os.Getenv("GATEWAY_REDIS_ADDR"); redisAddr != "" {
		cfg.Redis.Addr = redisAddr
	}
	if redisPassword := os.Getenv("GATEWAY_REDIS_PASSWORD"); redisPassword != "" {
		cfg.Redis.Password = redisPassword
	}

	// Ensure RequestTimeout has a valid value (fallback to default if 0)
	if cfg.Server.RequestTimeout <= 0 {
		cfg.Server.RequestTimeout = 25 // Default from setDefaults
	}

	// Ensure Core.Timeout has a valid value (fallback to default if 0)
	if cfg.Core.Timeout <= 0 {
		cfg.Core.Timeout = 30 // Default from setDefaults
	}

	// Ensure Parser.Timeout has a valid value (fallback to default if 0)
	if cfg.Parser.Timeout <= 0 {
		cfg.Parser.Timeout = 30 // Default from setDefaults
	}

	// Ensure Analytics.Timeout has a valid value (fallback to default if 0)
	if cfg.Analytics.Timeout <= 0 {
		cfg.Analytics.Timeout = 30 // Default from setDefaults
	}

	return cfg, nil
}

func setDefaults() {
	viper.SetDefault("server.address", ":8080")
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)
	viper.SetDefault("server.idle_timeout", 120)
	viper.SetDefault("server.max_header_bytes", 1048576)
	viper.SetDefault("server.request_timeout", 25) // Slightly less than write_timeout to fail fast

	viper.SetDefault("auth.jwt_public_key_path", "./config/jwt-public.pem")
	viper.SetDefault("auth.jwt_issuer", "budget-saas")
	viper.SetDefault("auth.jwt_audience", "budget-saas-api")

	viper.SetDefault("core.base_url", "http://core:8081")
	viper.SetDefault("core.timeout", 30)

	viper.SetDefault("parser.base_url", "http://parser:8082")
	viper.SetDefault("parser.timeout", 60)

	viper.SetDefault("analytics.base_url", "http://core:8081") // Analytics API находится в Core сервисе
	viper.SetDefault("analytics.timeout", 30)

	viper.SetDefault("redis.addr", "localhost:6379")
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)

	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")

	viper.SetDefault("metrics.enabled", true)
	viper.SetDefault("metrics.path", "/metrics")

	viper.SetDefault("rate_limit.enabled", true)
	viper.SetDefault("rate_limit.requests", 100)
	viper.SetDefault("rate_limit.window", 60)
}

