package db

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

var DB *sqlx.DB

func Init(host, port, user, password, dbname, sslmode string) (*sqlx.DB, error) {
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		host, port, user, password, dbname, sslmode)

	slog.Info("Connecting to database...", "host", host, "port", port, "db", dbname)

	var db *sqlx.DB
	var err error

	// Retry database connection a few times (helps in docker compose startup sequence)
	for i := 1; i <= 5; i++ {
		db, err = sqlx.Connect("postgres", dsn)
		if err == nil {
			break
		}
		slog.Warn("Database connection failed, retrying...", "attempt", i, "error", err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	DB = db
	slog.Info("Successfully connected to database")

	return db, nil
}

// RunMigrations programmatically executes up migrations.
func RunMigrations(migrationsDir string) error {
	slog.Info("Running migrations from directory...", "dir", migrationsDir)

	upFile := filepath.Join(migrationsDir, "000001_init_schema.up.sql")
	content, err := os.ReadFile(upFile)
	if err != nil {
		return fmt.Errorf("failed to read migration file %s: %w", upFile, err)
	}

	// Execute queries in a transaction
	tx, err := DB.Beginx()
	if err != nil {
		return fmt.Errorf("failed to start migration transaction: %w", err)
	}
	defer tx.Rollback()

	// Execute migration content
	// Slog logs info
	queries := string(content)
	_, err = tx.Exec(queries)
	if err != nil {
		return fmt.Errorf("failed to execute migration SQL: %w", err)
	}

	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("failed to commit migration transaction: %w", err)
	}

	slog.Info("Successfully completed programmatic database migrations")
	return nil
}
