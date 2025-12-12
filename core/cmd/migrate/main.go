package main

import (
	"core/internal/config"
	"database/sql"
	"flag"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"go.uber.org/zap"
)

func main() {
	var (
		command  = flag.String("command", "up", "migrate command: up, down, version, force")
		migratePath = flag.String("path", "./migrations", "path to migrations directory")
		forceVersion = flag.Int("force-version", -1, "version to force set (use with force command)")
	)
	flag.Parse()

	// Initialize logger
	logger, _ := zap.NewDevelopment()
	defer logger.Sync()

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("failed to load config", zap.Error(err))
	}

	// Используем прямое подключение к PostgreSQL для миграций
	dsn := cfg.GetPostgresDSN()
	logger.Info("connecting to PostgreSQL for migrations",
		zap.String("host", cfg.Postgres.Host),
		zap.Int("port", cfg.Postgres.Port),
		zap.String("user", cfg.Postgres.User),
		zap.String("dbname", cfg.Postgres.DBName),
	)

	// Открываем соединение
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		logger.Fatal("failed to open database connection", zap.Error(err))
	}
	defer db.Close()

	// Проверяем соединение
	if err := db.Ping(); err != nil {
		logger.Fatal("failed to ping database", zap.Error(err))
	}

	// Создаем driver для migrate
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		logger.Fatal("failed to create postgres driver", zap.Error(err))
	}

	// Создаем migrate instance
	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", *migratePath),
		"postgres", driver)
	if err != nil {
		logger.Fatal("failed to create migrate instance", zap.Error(err))
	}

	// Выполняем команду
	switch *command {
	case "up":
		if err := m.Up(); err != nil {
			if err == migrate.ErrNoChange {
				logger.Info("no migrations to apply")
				return
			}
			logger.Fatal("failed to apply migrations", zap.Error(err))
		}
		logger.Info("migrations applied successfully")
		
		// Проверяем версию после применения
		version, dirty, err := m.Version()
		if err != nil {
			logger.Warn("failed to get migration version after apply", zap.Error(err))
		} else {
			logger.Info("current migration version",
				zap.Uint("version", version),
				zap.Bool("dirty", dirty),
			)
		}

	case "down":
		if err := m.Down(); err != nil {
			if err == migrate.ErrNoChange {
				logger.Info("no migrations to rollback")
				return
			}
			logger.Fatal("failed to rollback migrations", zap.Error(err))
		}
		logger.Info("migrations rolled back successfully")

	case "version":
		version, dirty, err := m.Version()
		if err != nil {
			logger.Fatal("failed to get migration version", zap.Error(err))
		}
		logger.Info("migration version",
			zap.Uint("version", version),
			zap.Bool("dirty", dirty),
		)

	case "force":
		if *forceVersion < 0 {
			logger.Fatal("force-version is required for force command")
		}
		if err := m.Force(*forceVersion); err != nil {
			logger.Fatal("failed to force migration version", zap.Error(err))
		}
		logger.Info("migration version forced",
			zap.Int("version", *forceVersion),
		)
		// Проверяем версию после принудительной установки
		version, dirty, err := m.Version()
		if err != nil {
			logger.Warn("failed to get migration version after force", zap.Error(err))
		} else {
			logger.Info("current migration version",
				zap.Uint("version", version),
				zap.Bool("dirty", dirty),
			)
		}

	default:
		logger.Fatal("unknown command", zap.String("command", *command))
	}
}

