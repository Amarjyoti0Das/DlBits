package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

// DB wraps the pure-Go SQLite database storing download jobs and history.
type DB struct {
	sql  *sql.DB
	path string
}

// OpenDB opens or initializes the SQLite database at dbPath in WAL mode.
// If the existing file fails integrity verification, it is quarantined with a timestamped
// backup rather than silently overwritten, and a fresh database is created.
func OpenDB(dbPath string) (*DB, string, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, "", fmt.Errorf("create db directory: %w", err)
	}
	db, err := openAndInit(dbPath)
	if err == nil {
		return db, "", nil
	}
	// If an existing db file is corrupt, quarantine it so user data is never silently lost.
	if _, statErr := os.Stat(dbPath); statErr != nil {
		return nil, "", err
	}
	backupPath := fmt.Sprintf("%s.corrupt.%d", dbPath, time.Now().UTC().Unix())
	for _, suffix := range []string{"", "-wal", "-shm"} {
		src := dbPath + suffix
		if _, sErr := os.Stat(src); sErr == nil {
			_ = os.Rename(src, backupPath+suffix)
		}
	}
	fresh, freshErr := openAndInit(dbPath)
	if freshErr != nil {
		return nil, "", fmt.Errorf("recreate db after corruption (%v): %w", err, freshErr)
	}
	warning := fmt.Sprintf("corrupt database backed up to %s", backupPath)
	return fresh, warning, nil
}

func openAndInit(dbPath string) (*DB, error) {
	dsn := dbPath + "?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)"
	sqldb, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", dbPath, err)
	}
	sqldb.SetMaxOpenConns(1)
	if err := sqldb.Ping(); err != nil {
		_ = sqldb.Close()
		return nil, fmt.Errorf("ping sqlite %q: %w", dbPath, err)
	}
	var check string
	if err := sqldb.QueryRow("PRAGMA quick_check").Scan(&check); err != nil || check != "ok" {
		_ = sqldb.Close()
		if err != nil {
			return nil, fmt.Errorf("integrity check failed: %w", err)
		}
		return nil, fmt.Errorf("integrity check failed: %s", check)
	}
	if err := applyMigrations(sqldb); err != nil {
		_ = sqldb.Close()
		return nil, err
	}
	_ = os.Chmod(dbPath, 0o600)
	return &DB{sql: sqldb, path: dbPath}, nil
}

// Close closes the underlying SQLite connection.
func (d *DB) Close() error {
	if d == nil || d.sql == nil {
		return nil
	}
	return d.sql.Close()
}

// Path returns the filesystem path of the database file.
func (d *DB) Path() string {
	return d.path
}

// LoadJobs returns all persisted jobs ordered by added_at ascending.
func (d *DB) LoadJobs(ctx context.Context) ([]core.Job, error) {
	rows, err := d.sql.QueryContext(ctx, `
SELECT id, engine, engine_ref, source, source_kind, status, title, dir, owns_dir,
       output_name, category, priority, total_bytes, completed_bytes, progress,
       error_message, media_json, resume_meta_json, files_json, subfiles_json,
       added_at, updated_at
FROM jobs
ORDER BY added_at ASC, id ASC`)
	if err != nil {
		return nil, fmt.Errorf("query jobs: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []core.Job
	for rows.Next() {
		job, scanErr := scanJob(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, job)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate jobs: %w", err)
	}
	if out == nil {
		out = []core.Job{}
	}
	return out, nil
}

func scanJob(rows *sql.Rows) (core.Job, error) {
	var (
		job            core.Job
		engine         string
		sourceKind     string
		status         string
		ownsDir        int
		mediaJSON      string
		resumeMetaJSON string
		filesJSON      string
		subfilesJSON   string
		addedNano      int64
		updatedNano    int64
	)
	err := rows.Scan(
		&job.ID, &engine, &job.EngineRef, &job.Spec.Source, &sourceKind, &status,
		&job.Title, &job.Spec.Dir, &ownsDir, &job.Spec.OutputName, &job.Spec.Category,
		&job.Priority, &job.Progress.TotalBytes, &job.Progress.CompletedBytes, &job.Progress.Progress,
		&job.ErrorMessage, &mediaJSON, &resumeMetaJSON, &filesJSON, &subfilesJSON,
		&addedNano, &updatedNano,
	)
	if err != nil {
		return core.Job{}, fmt.Errorf("scan job: %w", err)
	}
	job.Spec.Engine = core.Engine(engine)
	job.Spec.SourceKind = core.SourceKind(sourceKind)
	job.Status = core.Status(status)
	job.Spec.OwnsDir = ownsDir != 0
	job.Title = core.SanitizeText(job.Title)
	job.ErrorMessage = core.SanitizeText(job.ErrorMessage)
	job.Progress.Progress = core.ClampProgress(job.Progress.Progress)
	job.AddedAt = time.Unix(0, addedNano).UTC()
	job.UpdatedAt = time.Unix(0, updatedNano).UTC()
	if mediaJSON != "" {
		_ = json.Unmarshal([]byte(mediaJSON), &job.Spec.Media)
	}
	if resumeMetaJSON != "" {
		_ = json.Unmarshal([]byte(resumeMetaJSON), &job.ResumeMeta)
	}
	if filesJSON != "" {
		_ = json.Unmarshal([]byte(filesJSON), &job.Files)
	}
	if subfilesJSON != "" {
		_ = json.Unmarshal([]byte(subfilesJSON), &job.Progress.Subfiles)
	}
	return job, nil
}

// UpsertJob persists a single job record (skipping ExternalOnly jobs).
func (d *DB) UpsertJob(ctx context.Context, job core.Job) error {
	if job.Spec.ExternalOnly || job.ID == "" {
		return nil
	}
	return d.UpsertJobs(ctx, []core.Job{job})
}

// UpsertJobs persists a batch of jobs in one transaction.
func (d *DB) UpsertJobs(ctx context.Context, jobs []core.Job) error {
	if len(jobs) == 0 {
		return nil
	}
	tx, err := d.sql.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin upsert tx: %w", err)
	}
	stmt, err := tx.PrepareContext(ctx, `
INSERT INTO jobs (
  id, engine, engine_ref, source, source_kind, status, title, dir, owns_dir,
  output_name, category, priority, total_bytes, completed_bytes, progress,
  error_message, media_json, resume_meta_json, files_json, subfiles_json,
  added_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
  engine = excluded.engine,
  engine_ref = excluded.engine_ref,
  source = excluded.source,
  source_kind = excluded.source_kind,
  status = excluded.status,
  title = excluded.title,
  dir = excluded.dir,
  owns_dir = excluded.owns_dir,
  output_name = excluded.output_name,
  category = excluded.category,
  priority = excluded.priority,
  total_bytes = excluded.total_bytes,
  completed_bytes = excluded.completed_bytes,
  progress = excluded.progress,
  error_message = excluded.error_message,
  media_json = excluded.media_json,
  resume_meta_json = excluded.resume_meta_json,
  files_json = excluded.files_json,
  subfiles_json = excluded.subfiles_json,
  updated_at = excluded.updated_at`)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("prepare upsert: %w", err)
	}
	defer func() { _ = stmt.Close() }()

	for _, job := range jobs {
		if job.Spec.ExternalOnly || job.ID == "" {
			continue
		}
		owns := 0
		if job.Spec.OwnsDir {
			owns = 1
		}
		mediaJSON, _ := json.Marshal(job.Spec.Media)
		resumeJSON, _ := json.Marshal(job.ResumeMeta)
		filesJSON, _ := json.Marshal(job.Files)
		subfilesJSON, _ := json.Marshal(job.Progress.Subfiles)
		if _, err := stmt.ExecContext(ctx,
			job.ID, string(job.Spec.Engine), job.EngineRef, job.Spec.Source, string(job.Spec.SourceKind),
			string(job.Status), job.Title, job.Spec.Dir, owns, job.Spec.OutputName, job.Spec.Category,
			job.Priority, job.Progress.TotalBytes, job.Progress.CompletedBytes, core.ClampProgress(job.Progress.Progress),
			job.ErrorMessage, string(mediaJSON), string(resumeJSON), string(filesJSON), string(subfilesJSON),
			job.AddedAt.UTC().UnixNano(), job.UpdatedAt.UTC().UnixNano(),
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("upsert job %s: %w", job.ID, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit upsert tx: %w", err)
	}
	return nil
}

// DeleteJob removes a job row by ID.
func (d *DB) DeleteJob(ctx context.Context, id string) error {
	if id == "" {
		return nil
	}
	_, err := d.sql.ExecContext(ctx, "DELETE FROM jobs WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete job %s: %w", id, err)
	}
	return nil
}

// PruneHistory deletes terminal jobs older than maxAgeDays or exceeding maxItems.
func (d *DB) PruneHistory(ctx context.Context, maxItems, maxAgeDays int, now time.Time) (int64, error) {
	var totalDeleted int64
	if maxAgeDays > 0 {
		cutoff := now.UTC().Add(-time.Duration(maxAgeDays) * 24 * time.Hour).UnixNano()
		res, err := d.sql.ExecContext(ctx,
			`DELETE FROM jobs WHERE status IN ('completed','failed','canceled') AND updated_at < ?`, cutoff)
		if err != nil {
			return 0, fmt.Errorf("prune old jobs: %w", err)
		}
		n, _ := res.RowsAffected()
		totalDeleted += n
	}
	if maxItems > 0 {
		res, err := d.sql.ExecContext(ctx, `
DELETE FROM jobs
WHERE status IN ('completed','failed','canceled')
  AND id NOT IN (
    SELECT id FROM jobs ORDER BY updated_at DESC LIMIT ?
  )`, maxItems)
		if err != nil {
			return totalDeleted, fmt.Errorf("prune excess jobs: %w", err)
		}
		n, _ := res.RowsAffected()
		totalDeleted += n
	}
	return totalDeleted, nil
}

// ErrLockHeld is returned when another daemon process already holds the single-instance lock.
var ErrLockHeld = errors.New("daemon lock already held by another process")
