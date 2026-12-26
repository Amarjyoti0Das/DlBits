package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestConfigTOMLRoundTrip(t *testing.T) {
	dir := t.TempDir()
	store := NewStore(Paths{
		ConfigFile:         filepath.Join(dir, "config.toml"),
		DataDir:            dir,
		DefaultDownloadDir: filepath.Join(dir, "Downloads"),
	})

	cfg, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("load default config: %v", err)
	}
	cfg.General.MaxConcurrentDownloads = 5
	cfg.General.Theme = "nord"
	cfg.Server.CORSOrigins = []string{"chrome-extension://abc"}
	if err := store.SaveConfig(cfg); err != nil {
		t.Fatalf("save config: %v", err)
	}

	reloaded, err := store.LoadConfig()
	if err != nil {
		t.Fatalf("reload config: %v", err)
	}
	if reloaded.SchemaVersion != core.ConfigSchemaVersion || reloaded.General.MaxConcurrentDownloads != 5 || reloaded.General.Theme != "nord" || len(reloaded.Server.CORSOrigins) != 1 {
		t.Fatalf("unexpected reloaded config: %+v", reloaded)
	}
}

func TestDBLifecycleAndCorruptQuarantine(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "dlbits.db")

	db, warn, err := OpenDB(dbPath)
	if err != nil || warn != "" {
		t.Fatalf("OpenDB failed: warn=%q err=%v", warn, err)
	}

	now := time.Now().UTC().Truncate(time.Second)
	j1 := core.Job{
		ID:        "01ARZ3NDEKTSV4RRFFQ69G5FAV",
		EngineRef: "gid1",
		Status:    core.StatusActive,
		Title:     "sample.bin",
		AddedAt:   now,
		UpdatedAt: now,
		Spec: core.JobSpec{
			Source:     "https://example.com/sample.bin",
			SourceKind: core.SourceHTTP,
			Engine:     core.EngineBuiltin,
			Dir:        dir,
			OwnsDir:    false,
		},
		Progress: core.JobProgress{TotalBytes: 100, CompletedBytes: 50, Progress: 50},
		ResumeMeta: core.ResumeMeta{
			ETag:         `"abc"`,
			AcceptRanges: true,
			TotalBytes:   100,
		},
	}
	if err := db.UpsertJob(ctx, j1); err != nil {
		t.Fatalf("upsert job: %v", err)
	}

	jobs, err := db.LoadJobs(ctx)
	if err != nil || len(jobs) != 1 || jobs[0].ResumeMeta.ETag != `"abc"` {
		t.Fatalf("load jobs mismatch: err=%v jobs=%+v", err, jobs)
	}

	j2 := j1
	j2.ID = "01ARZ3NDEKTSV4RRFFQ69G5FAW"
	j2.Status = core.StatusCompleted
	j2.UpdatedAt = now.Add(-100 * 24 * time.Hour)
	if err := db.UpsertJob(ctx, j2); err != nil {
		t.Fatalf("upsert old job: %v", err)
	}
	deleted, err := db.PruneHistory(ctx, 10, 90, now)
	if err != nil || deleted != 1 {
		t.Fatalf("expected 1 pruned job, got %d err=%v", deleted, err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	if err := os.WriteFile(dbPath, []byte("not a sqlite database"), 0o600); err != nil {
		t.Fatalf("corrupt db write: %v", err)
	}
	db2, warn2, err := OpenDB(dbPath)
	if err != nil {
		t.Fatalf("expected quarantine recovery, got err=%v", err)
	}
	defer db2.Close()
	if !strings.Contains(warn2, ".corrupt.") {
		t.Fatalf("expected corruption warning, got %q", warn2)
	}
}

func TestDeleteJobFilesRespectsOwnsDir(t *testing.T) {
	dir := t.TempDir()
	shared := filepath.Join(dir, "Movies")
	if err := os.MkdirAll(shared, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(shared, "video.mp4")
	sibling := filepath.Join(shared, "keep.mp4")
	if err := os.WriteFile(target, []byte("v"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sibling, []byte("k"), 0o644); err != nil {
		t.Fatal(err)
	}

	store := NewStore(Paths{DataDir: dir})
	if err := store.DeleteJobFiles(shared, false, []string{target}); err != nil {
		t.Fatalf("delete shared job file: %v", err)
	}
	if _, err := os.Stat(target); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("expected target file removed")
	}
	if _, err := os.Stat(sibling); err != nil {
		t.Fatalf("sibling file MUST remain untouched when ownsDir=false: %v", err)
	}

	owned := filepath.Join(dir, "owned-torrent")
	if err := os.MkdirAll(owned, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(owned, "a.bin"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteJobFiles(owned, true, []string{filepath.Join(owned, "a.bin")}); err != nil {
		t.Fatalf("delete owned dir: %v", err)
	}
	if _, err := os.Stat(owned); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("expected owned dir removed")
	}
}

func TestAcquireLockExclusive(t *testing.T) {
	lockPath := filepath.Join(t.TempDir(), "daemon.lock")
	l1, err := AcquireLock(lockPath)
	if err != nil {
		t.Fatalf("first lock failed: %v", err)
	}
	if _, err := AcquireLock(lockPath); !errors.Is(err, ErrLockHeld) {
		t.Fatalf("expected ErrLockHeld, got %v", err)
	}
	if err := l1.Release(); err != nil {
		t.Fatalf("release failed: %v", err)
	}
	l2, err := AcquireLock(lockPath)
	if err != nil {
		t.Fatalf("re-acquire after release failed: %v", err)
	}
	_ = l2.Release()
}
