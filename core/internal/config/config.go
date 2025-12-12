package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Server      ServerConfig      `mapstructure:"server"`
	Database    DatabaseConfig    `mapstructure:"database"`
	Postgres    PostgresConfig    `mapstructure:"postgres"` // Прямое подключение к PostgreSQL (для миграций)
	Kafka       KafkaConfig       `mapstructure:"kafka"`
	Logging     LoggingConfig     `mapstructure:"logging"`
	Metrics     MetricsConfig     `mapstructure:"metrics"`
	Auth        AuthConfig        `mapstructure:"auth"`
}

type AuthConfig struct {
	JWTSecret       string        `mapstructure:"jwt_secret"`
	TokenTTL        time.Duration `mapstructure:"token_ttl"`
	RefreshTokenTTL time.Duration `mapstructure:"refresh_token_ttl"`
	PrivateKeyPath  string        `mapstructure:"private_key_path"`
	PublicKeyPath   string        `mapstructure:"public_key_path"`
	Issuer          string        `mapstructure:"issuer"`
	Audience        string        `mapstructure:"audience"`
}

type ServerConfig struct {
	Address      string `mapstructure:"address"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
}

// DatabaseConfig - конфигурация для подключения через pgDoorman (для приложений)
type DatabaseConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
	// Использовать pgDoorman вместо прямого подключения
	UseDoorman bool `mapstructure:"use_doorman"`
}

// PostgresConfig - конфигурация для прямого подключения к PostgreSQL (для миграций, бэкапов)
type PostgresConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	DBName   string `mapstructure:"dbname"`
	SSLMode  string `mapstructure:"sslmode"`
}

type KafkaConfig struct {
	Brokers       []string `mapstructure:"brokers"`
	TopicPrefix   string   `mapstructure:"topic_prefix"`
	BatchSize     int      `mapstructure:"batch_size"`
	BatchTimeout  int      `mapstructure:"batch_timeout"`
}

type LoggingConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

type MetricsConfig struct {
	Enabled bool   `mapstructure:"enabled"`
	Path    string `mapstructure:"path"`
}

func Load() (*Config, error) {
	// Загружаем .env файл если он существует
	_ = godotenv.Load()
	_ = godotenv.Load(".env.local")
	_ = godotenv.Load("../../.env")

	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")
	viper.AddConfigPath("../../config")

	setDefaults()

	viper.SetEnvPrefix("CORE")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("error reading config file: %w", err)
		}
	}

	cfg := &Config{}
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("error unmarshaling config: %w", err)
	}

	// Override with environment variables (приоритет: env > .env > config file)
	loadFromEnv(cfg)

	return cfg, nil
}

func loadFromEnv(cfg *Config) {
	// Server config
	if addr := os.Getenv("CORE_SERVER_ADDRESS"); addr != "" {
		cfg.Server.Address = addr
	}

	// Database config (pgDoorman для приложений)
	if host := os.Getenv("CORE_DB_HOST"); host != "" {
		cfg.Database.Host = host
	}
	if port := os.Getenv("CORE_DB_PORT"); port != "" {
		if p := parseInt(port); p > 0 {
			cfg.Database.Port = p
		}
	}
	if dbname := os.Getenv("CORE_DB_NAME"); dbname != "" {
		cfg.Database.DBName = dbname
	}
	if user := os.Getenv("CORE_DB_USER"); user != "" {
		cfg.Database.User = user
	}
	if password := os.Getenv("CORE_DB_PASSWORD"); password != "" {
		cfg.Database.Password = password
	}
	if useDoorman := os.Getenv("CORE_DB_USE_DOORMAN"); useDoorman != "" {
		cfg.Database.UseDoorman = useDoorman == "true" || useDoorman == "1"
	}

	// PostgreSQL config (прямое подключение для миграций)
	if host := os.Getenv("POSTGRES_HOST"); host != "" {
		cfg.Postgres.Host = host
	}
	if port := os.Getenv("POSTGRES_PORT"); port != "" {
		if p := parseInt(port); p > 0 {
			cfg.Postgres.Port = p
		}
	}
	if dbname := os.Getenv("POSTGRES_DB"); dbname != "" {
		cfg.Postgres.DBName = dbname
	}
	if user := os.Getenv("POSTGRES_USER"); user != "" {
		cfg.Postgres.User = user
	}
	if password := os.Getenv("POSTGRES_PASSWORD"); password != "" {
		cfg.Postgres.Password = password
	}
	if sslmode := os.Getenv("POSTGRES_SSLMODE"); sslmode != "" {
		cfg.Postgres.SSLMode = sslmode
	}

	// Kafka config
	if brokers := os.Getenv("KAFKA_BROKERS"); brokers != "" {
		// Поддерживаем как один брокер, так и список через запятую
		// Разделяем по запятой и удаляем пробелы
		brokerList := []string{}
		for _, broker := range strings.Split(brokers, ",") {
			broker = strings.TrimSpace(broker)
			if broker != "" {
				brokerList = append(brokerList, broker)
			}
		}
		if len(brokerList) > 0 {
			cfg.Kafka.Brokers = brokerList
		}
	}
	if topicPrefix := os.Getenv("KAFKA_TOPIC_PREFIX"); topicPrefix != "" {
		cfg.Kafka.TopicPrefix = topicPrefix
	}
	
	// Auth config
	if secret := os.Getenv("CORE_AUTH_JWT_SECRET"); secret != "" {
		cfg.Auth.JWTSecret = secret
	}
	if ttl := os.Getenv("CORE_AUTH_TOKEN_TTL"); ttl != "" {
		if duration, err := time.ParseDuration(ttl); err == nil {
			cfg.Auth.TokenTTL = duration
		}
	}
	if ttl := os.Getenv("CORE_AUTH_REFRESH_TOKEN_TTL"); ttl != "" {
		if duration, err := time.ParseDuration(ttl); err == nil {
			cfg.Auth.RefreshTokenTTL = duration
		}
	}
	if path := os.Getenv("CORE_AUTH_PRIVATE_KEY_PATH"); path != "" {
		cfg.Auth.PrivateKeyPath = path
	}
	if path := os.Getenv("CORE_AUTH_PUBLIC_KEY_PATH"); path != "" {
		cfg.Auth.PublicKeyPath = path
	}
	if issuer := os.Getenv("CORE_AUTH_ISSUER"); issuer != "" {
		cfg.Auth.Issuer = issuer
	}
	if audience := os.Getenv("CORE_AUTH_AUDIENCE"); audience != "" {
		cfg.Auth.Audience = audience
	}
}

func parseInt(s string) int {
	var result int
	fmt.Sscanf(s, "%d", &result)
	return result
}

func setDefaults() {
	viper.SetDefault("server.address", ":8081")
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)

	// Database config (pgDoorman) - по умолчанию используется pgDoorman
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", 6432) // pgDoorman порт по умолчанию
	viper.SetDefault("database.user", "doorman_user") // Отдельный пользователь для pgDoorman
	viper.SetDefault("database.password", "doorman_pass") // Отдельный пароль для pgDoorman
	viper.SetDefault("database.dbname", "budget_saas")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.use_doorman", true)

	// PostgreSQL config (прямое подключение) - для миграций и бэкапов
	viper.SetDefault("postgres.host", "localhost")
	viper.SetDefault("postgres.port", 5432)
	viper.SetDefault("postgres.user", "budget_app")
	viper.SetDefault("postgres.password", "5326")
	viper.SetDefault("postgres.dbname", "budget_saas")
	viper.SetDefault("postgres.sslmode", "disable")

	viper.SetDefault("kafka.brokers", []string{"localhost:9092"})
	viper.SetDefault("kafka.topic_prefix", "budget-saas")
	viper.SetDefault("kafka.batch_size", 100)
	viper.SetDefault("kafka.batch_timeout", 5)

	viper.SetDefault("logging.level", "info")
	viper.SetDefault("logging.format", "json")

	viper.SetDefault("metrics.enabled", true)
	viper.SetDefault("metrics.path", "/metrics")
	
	// Auth defaults
	viper.SetDefault("auth.jwt_secret", "secret")
	viper.SetDefault("auth.token_ttl", 15*time.Minute)
	viper.SetDefault("auth.refresh_token_ttl", 24*time.Hour*7)
	viper.SetDefault("auth.private_key_path", "./config/jwt-private.pem")
	viper.SetDefault("auth.public_key_path", "./config/jwt-public.pem")
	viper.SetDefault("auth.issuer", "budget-saas")
	viper.SetDefault("auth.audience", "budget-saas-users")
}

// DSN возвращает connection string для подключения через pgDoorman (для приложений)
func (c *DatabaseConfig) DSN() string {
	// URL-кодируем пароль для безопасной передачи специальных символов
	encodedPassword := url.QueryEscape(c.Password)
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, encodedPassword, c.DBName, c.SSLMode)
}

// DSN возвращает connection string для прямого подключения к PostgreSQL (для миграций)
func (c *PostgresConfig) DSN() string {
	// URL-кодируем пароль для безопасной передачи специальных символов
	encodedPassword := url.QueryEscape(c.Password)
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, encodedPassword, c.DBName, c.SSLMode)
}

// GetDatabaseDSN возвращает DSN для использования (через pgDoorman или напрямую)
func (c *Config) GetDatabaseDSN() string {
	if c.Database.UseDoorman {
		return c.Database.DSN()
	}
	return c.Postgres.DSN()
}

// GetPostgresDSN возвращает DSN для прямого подключения к PostgreSQL (для миграций)
func (c *Config) GetPostgresDSN() string {
	return c.Postgres.DSN()
}

