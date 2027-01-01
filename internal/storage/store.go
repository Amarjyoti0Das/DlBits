package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/fsutil"
)

const (
	maxConfigFileBytes  int64 = core.MaxBodyBytes
	maxHistoryFileBytes int64 = 32 << 20
)

type Store struct {
	mu    sync.RWMutex
	paths Paths
	db    *SQLiteDB
}

func NewStore(paths Paths) *Store {
	return &Store{paths: paths}
}

func (s *Store) sqliteDB() *SQLiteDB {
	s.mu.RLock()
	db := s.db
	s.mu.RUnlock()
	return db
}

func (s *Store) EnableSQLite() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		return nil
	}
	db, err := OpenSQLite(s.paths.DBFile)
	if err != nil {
		return err
	}
	s.db = db
	return nil
}

func (s *Store) Close() error {
	s.mu.Lock()
	db := s.db
	s.db = nil
	s.mu.Unlock()
	if db == nil {
		return nil
	}
	return db.Close()
}

func (s *Store) Paths() Paths {
	return s.paths
}

func (s *Store) LoadConfig() (core.Config, error) {
	cfg := core.DefaultConfig(s.paths.DefaultDownloadDir)
	if db := s.sqliteDB(); db != nil {
		loaded, found, err := db.LoadConfig()
		if err != nil {
			return core.Config{}, err
		}
		if found {
			return s.normalizeLoadedConfig(loaded)
		}
	}
	data, err := fsutil.ReadBoundedFile(s.paths.ConfigFile, maxConfigFileBytes, fmt.Sprintf("config %q", s.paths.ConfigFile))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return core.Config{}, err
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return core.Config{}, fmt.Errorf("parse config %q: %w", s.paths.ConfigFile, err)
	}
	normalized, err := s.normalizeLoadedConfig(cfg)
	if err != nil {
		return core.Config{}, err
	}
	if db := s.sqliteDB(); db != nil {
		if err := db.SaveConfig(normalized); err != nil {
			return core.Config{}, err
		}
	}
	return normalized, nil
}

func (s *Store) normalizeLoadedConfig(cfg core.Config) (core.Config, error) {
	if cfg.SchemaVersion < core.ConfigSchemaVersion {
		cfg.SchemaVersion = core.ConfigSchemaVersion
	}
	if strings.TrimSpace(cfg.DownloadDir) == "" {
		cfg.DownloadDir = s.paths.DefaultDownloadDir
	}
	if err := core.ValidateConfig(cfg); err != nil {
		return core.Config{}, fmt.Errorf("invalid config %q: %w", s.paths.ConfigFile, err)
	}
	return cfg, nil
}

func (s *Store) SaveConfig(cfg core.Config) error {
	cfg.SchemaVersion = core.ConfigSchemaVersion
	if err := core.ValidateConfig(cfg); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	if db := s.sqliteDB(); db != nil {
		return db.SaveConfig(cfg)
	}
	return writeJSONAtomic(s.paths.ConfigFile, "config", cfg)
}

func (s *Store) LoadHistory() ([]core.Download, error) {
	if db := s.sqliteDB(); db != nil {
		return db.LoadDownloads()
	}
	data, err := fsutil.ReadBoundedFile(s.paths.HistoryFile, maxHistoryFileBytes, "history")
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []core.Download{}, nil
		}
		return nil, fmt.Errorf("read history %q: %w", s.paths.HistoryFile, err)
	}

	var items []core.Download
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, fmt.Errorf("parse history %q: %w", s.paths.HistoryFile, err)
	}
	if items == nil {
		return []core.Download{}, nil
	}
	return sanitizeDownloads(items), nil
}

func (s *Store) SaveHistory(items []core.Download) error {
	if db := s.sqliteDB(); db != nil {
		return db.SaveDownloads(items)
	}
	return writeJSONAtomic(s.paths.HistoryFile, "history", sanitizeDownloads(items))
}

func (s *Store) SaveHistoryDelta(upserts []core.Download, priorities map[string]int, deletes []string) (bool, error) {
	if db := s.sqliteDB(); db != nil {
		return true, db.SaveDownloadsDelta(upserts, priorities, deletes)
	}
	return false, nil
}

func (s *Store) requireSQLite() (*SQLiteDB, error) {
	db := s.sqliteDB()
	if db == nil {
		return nil, fmt.Errorf("sqlite storage is not initialized")
	}
	return db, nil
}

func (s *Store) LoadRoutingRules() ([]core.RoutingRule, error) {
	db, err := s.requireSQLite()
	if err != nil {
		return nil, err
	}
	return db.LoadRoutingRules()
}

func (s *Store) SaveRoutingRules(rules []core.RoutingRule) error {
	db, err := s.requireSQLite()
	if err != nil {
		return err
	}
	return db.SaveRoutingRules(rules)
}

func (s *Store) LoadBandwidthSchedules() ([]core.BandwidthSchedule, error) {
	db, err := s.requireSQLite()
	if err != nil {
		return nil, err
	}
	return db.LoadBandwidthSchedules()
}

func (s *Store) SaveBandwidthSchedules(schedules []core.BandwidthSchedule) error {
	db, err := s.requireSQLite()
	if err != nil {
		return err
	}
	return db.SaveBandwidthSchedules(schedules)
}

func (s *Store) LoadHooks() ([]core.HookConfig, error) {
	db, err := s.requireSQLite()
	if err != nil {
		return nil, err
	}
	return db.LoadHooks()
}

func (s *Store) SaveHooks(hooks []core.HookConfig) error {
	db, err := s.requireSQLite()
	if err != nil {
		return err
	}
	return db.SaveHooks(hooks)
}

func (s *Store) EnsureSessionFile() error {
	sessionDir := filepath.Dir(s.paths.SessionFile)
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		return fmt.Errorf("create session directory %q: %w", sessionDir, err)
	}
	f, err := os.OpenFile(s.paths.SessionFile, os.O_CREATE|os.O_RDONLY, 0o600)
	if err != nil {
		return fmt.Errorf("ensure session file %q: %w", s.paths.SessionFile, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close session file %q: %w", s.paths.SessionFile, err)
	}
	return nil
}

const ytDlpFirstUpdateMarker = ".ytdlp_first_update_done"

func (s *Store) ytDlpFirstUpdateMarkerPath() string {
	return filepath.Join(s.paths.DataDir, ytDlpFirstUpdateMarker)
}

func (s *Store) YtDlpFirstUpdateDone() bool {
	if strings.TrimSpace(s.paths.DataDir) == "" {
		return false
	}
	_, err := os.Stat(s.ytDlpFirstUpdateMarkerPath())
	return err == nil
}

func (s *Store) MarkYtDlpFirstUpdateDone() error {
	if strings.TrimSpace(s.paths.DataDir) == "" {
		return nil
	}
	if err := os.MkdirAll(s.paths.DataDir, 0o700); err != nil {
		return fmt.Errorf("create data directory %q: %w", s.paths.DataDir, err)
	}
	return fsutil.WriteFileAtomic(s.ytDlpFirstUpdateMarkerPath(), []byte("done\n"), ".tmp-*")
}

func writeJSONAtomic(targetPath, label string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal %s: %w", label, err)
	}
	data = append(data, '\n')
	if err := fsutil.WriteFileAtomic(targetPath, data, ".tmp-*"); err != nil {
		return fmt.Errorf("save %s %q: %w", label, targetPath, err)
	}
	return nil
}
