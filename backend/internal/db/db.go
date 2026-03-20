package db

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/Krupesh-21/golinkr/config"
	_ "modernc.org/sqlite"
)

var (
	once     sync.Once
	instance *sql.DB
	errInt   error
)

func Get() (*sql.DB, error) {
	once.Do(func() {
		cfg, err := config.LoadConfig()
		if err != nil {
			log.Fatal("config error:", err)
		}

		dir := filepath.Dir(cfg.DBPath)

		if err := os.MkdirAll(dir, 0755); err != nil {
			errInt = fmt.Errorf("failed tp create DB Directory: %w", err)
			return
		}

		dsn := fmt.Sprintf("%s?mode=rwc&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", cfg.DBPath)

		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			errInt = fmt.Errorf("sql.Open failed: %w", err)
			return
		}

		db.SetMaxOpenConns(25)
		db.SetMaxIdleConns(10)
		db.SetConnMaxLifetime(5 * time.Minute)

		if err = db.Ping(); err != nil {
			errInt = fmt.Errorf("db.Ping failed: %w", err)
			db.Close()
			return
		}

		instance = db
		log.Printf("SQLite connected: %s", cfg.DBPath)
	})

	if errInt != nil {
		return nil, errInt
	}

	return instance, nil
}

func Close() error {
	if instance != nil {
		return instance.Close()
	}
	return nil
}

func InitSchema(ctx context.Context) error {
	db, err := Get()
	if err != nil {
		return err
	}

	// InitSchema creates tables, indexes, and initializes the ID counter.
	// All statements are idempotent (safe to run multiple times).
	_, err = db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			email TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			token_version INTEGER DEFAULT 0,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);

		CREATE TABLE IF NOT EXISTS refresh_tokens (
			jti TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			expires_at DATETIME NOT NULL,
			revoked BOOLEAN DEFAULT FALSE,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
		);

		CREATE TABLE IF NOT EXISTS blacklisted_tokens (
			jti TEXT PRIMARY KEY,
			expires_at DATETIME NOT NULL
		);

		CREATE TABLE IF NOT EXISTS links (
			id          INTEGER PRIMARY KEY AUTOINCREMENT,
			short_code  TEXT NOT NULL UNIQUE,
			original_url TEXT NOT NULL,
			created_at  DATETIME DEFAULT CURRENT_TIMESTAMP,
			expires_at  DATETIME,               -- NULL = never expires
			click_count INTEGER DEFAULT 0,
			last_visited DATETIME DEFAULT NULL
		);

		CREATE TABLE IF NOT EXISTS counters (
			name  TEXT PRIMARY KEY,
			value INTEGER NOT NULL DEFAULT 0
		);

		CREATE INDEX IF NOT EXISTS idx_expires_at ON links(expires_at);
		CREATE INDEX IF NOT EXISTS idx_short_code ON links(short_code);

		-- Ensure our link ID counter exists (starts at 0)
		INSERT OR IGNORE INTO counters (name, value) VALUES ('link_id', 0);
	`)

	if err != nil {
		return fmt.Errorf("schema creation failed: %w", err)
	}

	log.Println("Database schema initialized")
	return nil
}
