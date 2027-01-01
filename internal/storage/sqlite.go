package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const sqliteSchemaVersion = 3

type SQLiteDB struct {
	db *sql.DB
}

func OpenSQLite(dbPath string) (*SQLiteDB, error) {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create sqlite directory %q: %w", dir, err)
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dbPath, err)
	}
	db.SetMaxOpenConns(1)
	pragmas := []string{
		"PRAGMA journal_mode = WAL;",
		"PRAGMA synchronous = NORMAL;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA foreign_keys = ON;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("sqlite pragma %q: %w", p, err)
		}
	}
	s := &SQLiteDB{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLiteDB) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *SQLiteDB) SchemaVersion() (int, error) {
	var v int
	err := s.db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&v)
	return v, err
}

func (s *SQLiteDB) migrate() error {
	if _, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			applied_at INTEGER NOT NULL
		)
	`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	current, err := s.SchemaVersion()
	if err != nil {
		return fmt.Errorf("query schema version: %w", err)
	}
	if current >= sqliteSchemaVersion {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin migration tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	if current < 1 {
		stmts := []string{
			`CREATE TABLE IF NOT EXISTS downloads (
				id TEXT PRIMARY KEY,
				engine TEXT NOT NULL,
				status TEXT NOT NULL,
				title TEXT NOT NULL,
				url TEXT NOT NULL,
				dir TEXT NOT NULL,
				progress REAL NOT NULL,
				speed INTEGER NOT NULL,
				total_bytes INTEGER NOT NULL,
				done_bytes INTEGER NOT NULL,
				priority INTEGER NOT NULL DEFAULT 0,
				metadata_json TEXT NOT NULL,
				error_msg TEXT NOT NULL DEFAULT '',
				created_at INTEGER NOT NULL,
				updated_at INTEGER NOT NULL
			)`,
			`CREATE TABLE IF NOT EXISTS download_subfiles (
				download_id TEXT NOT NULL,
				idx INTEGER NOT NULL,
				path TEXT NOT NULL,
				length INTEGER NOT NULL,
				completed INTEGER NOT NULL,
				selected INTEGER NOT NULL DEFAULT 1,
				PRIMARY KEY (download_id, idx),
				FOREIGN KEY (download_id) REFERENCES downloads(id) ON DELETE CASCADE
			)`,
			`CREATE TABLE IF NOT EXISTS download_logs (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				download_id TEXT NOT NULL,
				ts INTEGER NOT NULL,
				line TEXT NOT NULL,
				FOREIGN KEY (download_id) REFERENCES downloads(id) ON DELETE CASCADE
			)`,
			`CREATE TABLE IF NOT EXISTS routing_rules (
				id TEXT PRIMARY KEY,
				priority INTEGER NOT NULL DEFAULT 0,
				payload_json TEXT NOT NULL
			)`,
			`CREATE TABLE IF NOT EXISTS bandwidth_schedules (
				id TEXT PRIMARY KEY,
				payload_json TEXT NOT NULL
			)`,
			`CREATE TABLE IF NOT EXISTS hooks (
				id TEXT PRIMARY KEY,
				event TEXT NOT NULL,
				payload_json TEXT NOT NULL
			)`,
			`CREATE TABLE IF NOT EXISTS download_segments (
				download_id TEXT NOT NULL,
				idx INTEGER NOT NULL,
				start_offset INTEGER NOT NULL,
				end_offset INTEGER NOT NULL,
				downloaded INTEGER NOT NULL DEFAULT 0,
				PRIMARY KEY (download_id, idx),
				FOREIGN KEY (download_id) REFERENCES downloads(id) ON DELETE CASCADE
			)`,
			`CREATE INDEX IF NOT EXISTS idx_download_logs_job ON download_logs(download_id, id)`,
			`CREATE INDEX IF NOT EXISTS idx_downloads_status_created ON downloads(status, created_at)`,
			`CREATE INDEX IF NOT EXISTS idx_downloads_updated ON downloads(updated_at)`,
		}
		for _, stmt := range stmts {
			if _, err := tx.Exec(stmt); err != nil {
				return fmt.Errorf("migrate sqlite schema v1: %w", err)
			}
		}
		if _, err := tx.Exec("INSERT OR REPLACE INTO schema_migrations(version, applied_at) VALUES(1, ?)", time.Now().UTC().UnixNano()); err != nil {
			return fmt.Errorf("record migration v1: %w", err)
		}
	}
	if current < 2 {
		if _, err := tx.Exec(`CREATE TABLE IF NOT EXISTS app_config (
			id INTEGER PRIMARY KEY CHECK (id = 1),
			payload_json TEXT NOT NULL,
			updated_at INTEGER NOT NULL
		)`); err != nil {
			return fmt.Errorf("migrate sqlite schema v2: %w", err)
		}
		if _, err := tx.Exec("INSERT OR REPLACE INTO schema_migrations(version, applied_at) VALUES(2, ?)", time.Now().UTC().UnixNano()); err != nil {
			return fmt.Errorf("record migration v2: %w", err)
		}
	}
	if current < 3 {
		stmts := []string{
			"ALTER TABLE downloads ADD COLUMN source_kind TEXT NOT NULL DEFAULT ''",
			"ALTER TABLE downloads ADD COLUMN external_id TEXT NOT NULL DEFAULT ''",
			"ALTER TABLE downloads ADD COLUMN parent_id TEXT NOT NULL DEFAULT ''",
			"ALTER TABLE downloads ADD COLUMN is_group INTEGER NOT NULL DEFAULT 0",
			"ALTER TABLE downloads ADD COLUMN format_id TEXT NOT NULL DEFAULT ''",
			"ALTER TABLE downloads ADD COLUMN playlist_index INTEGER NOT NULL DEFAULT 0",
			"ALTER TABLE downloads ADD COLUMN playlist_count INTEGER NOT NULL DEFAULT 0",
			"ALTER TABLE downloads ADD COLUMN is_merging INTEGER NOT NULL DEFAULT 0",
			"ALTER TABLE downloads ADD COLUMN merge_progress REAL",
			"CREATE INDEX IF NOT EXISTS idx_downloads_status ON downloads(status)",
			"CREATE INDEX IF NOT EXISTS idx_downloads_parent_id ON downloads(parent_id)",
		}
		for _, stmt := range stmts {
			if _, err := tx.Exec(stmt); err != nil {
				return fmt.Errorf("migrate sqlite schema v3: %w", err)
			}
		}
		if _, err := tx.Exec("INSERT OR REPLACE INTO schema_migrations(version, applied_at) VALUES(3, ?)", time.Now().UTC().UnixNano()); err != nil {
			return fmt.Errorf("record migration v3: %w", err)
		}
	}
	return tx.Commit()
}
