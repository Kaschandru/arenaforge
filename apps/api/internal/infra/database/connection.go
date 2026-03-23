package database

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	_ "github.com/go-sql-driver/mysql"
	_ "github.com/lib/pq"
	_ "github.com/mattn/go-sqlite3"

	"github.com/arenaforge/arenaforge/apps/api/internal/adapter/persistence/dialect"
	"github.com/arenaforge/arenaforge/apps/api/internal/infra/config"
)

// NewConnection creates a database connection based on the configured dialect.
// Swapping databases requires only changing DB_DIALECT in config.
func NewConnection(cfg config.DatabaseConfig) (*sqlx.DB, dialect.Dialect, error) {
	var (
		dsn    string
		driver string
		d      dialect.Dialect
	)

	switch cfg.Dialect {
	case "postgres":
		driver = "postgres"
		dsn = fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
			cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.Name, cfg.SSLMode,
		)
		d = dialect.NewPostgres()

	case "mysql":
		driver = "mysql"
		dsn = fmt.Sprintf(
			"%s:%s@tcp(%s:%s)/%s?parseTime=true",
			cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.Name,
		)
		d = dialect.NewMySQL()

	case "sqlite":
		driver = "sqlite3"
		dsn = cfg.Name
		d = dialect.NewSQLite()

	default:
		return nil, nil, fmt.Errorf("unsupported database dialect: %s", cfg.Dialect)
	}

	db, err := sqlx.Connect(driver, dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to connect to %s: %w", cfg.Dialect, err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)

	return db, d, nil
}
