package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	_ "modernc.org/sqlite"
)

type DB struct {
	*sql.DB
	writeMu      sync.Mutex
	checkVersion atomic.Int64
	historyReads chan struct{}
}

// CheckVersion returns a monotonically increasing counter bumped on check/monitor mutations.
func (db *DB) CheckVersion() int64 {
	return db.checkVersion.Load()
}

func (db *DB) bumpCheckVersion() {
	db.checkVersion.Add(1)
}

func Open(dbPath string) (*DB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create database directory %s: %w", dir, err)
	}

	dsn := fmt.Sprintf("%s?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)&_pragma=temp_store(MEMORY)&_txlock=immediate", dbPath)
	sqlDB, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open sqlite database: %w", err)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)
	sqlDB.SetConnMaxLifetime(1 * time.Hour)

	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping sqlite database: %w", err)
	}

	// Public pages load one series per monitor. Keep capacity for probes and
	// identity requests even when several pages refresh at once.
	db := &DB{DB: sqlDB, historyReads: make(chan struct{}, 4)}
	if err := db.Migrate(); err != nil {
		return nil, fmt.Errorf("failed to run database migrations: %w", err)
	}

	log.Printf("[DB] SQLite database initialized at %s (WAL mode enabled)", dbPath)
	return db, nil
}
