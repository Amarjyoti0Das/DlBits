package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

const maxHistoryFileBytes int64 = 32 << 20

type Store struct {
	paths Paths
}

func NewStore(paths Paths) *Store {
	return &Store{paths: paths}
}

func (s *Store) Paths() Paths {
	return s.paths
}

const maxConfigFileBytes int64 = 1 << 20

func (s *Store) LoadConfig() (core.Config, error) {
	cfg := core.DefaultConfig(s.paths.DefaultDownloadDir)
	data, err := ReadBoundedFile(s.paths.ConfigFile, maxConfigFileBytes, fmt.Sprintf("config %q", s.paths.ConfigFile))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return core.Config{}, err
	}

	if err := json.Unmarshal(data, &cfg); err != nil {
		return core.Config{}, fmt.Errorf("parse config %q: %w", s.paths.ConfigFile, err)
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
	if err := core.ValidateConfig(cfg); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	data = append(data, '\n')
	if err := writeFileAtomic(s.paths.ConfigFile, data); err != nil {
		return fmt.Errorf("save config %q: %w", s.paths.ConfigFile, err)
	}
	return nil
}

func (s *Store) LoadHistory() ([]core.Download, error) {
	data, err := ReadBoundedFile(s.paths.HistoryFile, maxHistoryFileBytes, "history")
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
	filtered := make([]core.Download, 0, len(items))
	for _, item := range items {
		if item.ExternalOnly || strings.TrimSpace(item.ID) == "" {
			continue
		}
		item.Title = core.SanitizeText(item.Title)
		item.ErrorMessage = core.SanitizeText(item.ErrorMessage)
		item.Progress = core.ClampProgress(item.Progress)
		filtered = append(filtered, item)
	}
	return filtered, nil
}

func (s *Store) SaveHistory(items []core.Download) error {
	filtered := make([]core.Download, 0, len(items))
	for _, item := range items {
		if item.ExternalOnly {
			continue
		}
		filtered = append(filtered, item)
	}
	data, err := json.MarshalIndent(filtered, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal history: %w", err)
	}
	data = append(data, '\n')
	if err := writeFileAtomic(s.paths.HistoryFile, data); err != nil {
		return fmt.Errorf("save history %q: %w", s.paths.HistoryFile, err)
	}
	return nil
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

func (s *Store) DeleteJobFiles(dir string, files []string) error {
	if strings.TrimSpace(dir) == "" {
		return errors.New("delete job files: directory cannot be empty")
	}
	absDir, err := filepath.Abs(filepath.Clean(dir))
	if err != nil {
		return fmt.Errorf("resolve download directory %q: %w", dir, err)
	}
	realDir, err := filepath.EvalSymlinks(absDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("resolve download directory %q: %w", dir, err)
	}
	dirInfo, err := os.Stat(realDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("stat download directory %q: %w", dir, err)
	}
	if !dirInfo.IsDir() {
		return fmt.Errorf("download path %q is not a directory", dir)
	}

	var errs []error
	for _, raw := range files {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		var base string
		var withinBase bool
		if filepath.IsAbs(raw) {
			base = filepath.Clean(raw)
			withinBase = core.IsPathWithinDir(realDir, base) || core.IsPathWithinDir(absDir, base)
		} else {
			base = filepath.Clean(filepath.Join(realDir, raw))
			withinBase = core.IsPathWithinDir(realDir, base)
		}
		if !withinBase {
			errs = append(errs, fmt.Errorf("refusing to delete path %q outside directory %q", raw, realDir))
			continue
		}

		candidates := []string{
			base,
			base + ".aria2",
			base + ".part",
			base + ".part.aria2",
			base + ".ytdl",
			base + ".temp",
		}
		parentDir := filepath.Dir(base)
		parentSafe := false
		if realParent, parentErr := filepath.EvalSymlinks(parentDir); parentErr == nil {
			parentSafe = realParent == realDir || core.IsPathWithinDir(realDir, realParent)
		}
		if parentSafe {
			if entries, readErr := os.ReadDir(parentDir); readErr == nil {
				fragPrefix := filepath.Base(base) + ".part-Frag"
				for _, entry := range entries {
					if !entry.IsDir() && strings.HasPrefix(entry.Name(), fragPrefix) {
						candidates = append(candidates, filepath.Join(parentDir, entry.Name()))
					}
				}
			}
		}
		toDelete := make([]string, 0, len(candidates))
		rejected := false
		for _, candidate := range candidates {
			resolved, ok, checkErr := resolveSafeDeleteTarget(absDir, realDir, candidate)
			if checkErr != nil {
				errs = append(errs, checkErr)
				rejected = true
				continue
			}
			if ok {
				toDelete = append(toDelete, resolved)
			}
		}
		if rejected {
			continue
		}
		for _, resolved := range toDelete {
			if rmErr := os.Remove(resolved); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
				errs = append(errs, fmt.Errorf("delete file %q: %w", resolved, rmErr))
			} else if rmErr == nil {
				pruneEmptyParents(realDir, resolved)
			}
		}
	}
	return errors.Join(errs...)
}

func pruneEmptyParents(rootDir, filePath string) {
	dir := filepath.Dir(filePath)
	for {
		if dir == rootDir || !core.IsPathWithinDir(rootDir, dir) {
			return
		}
		if err := os.Remove(dir); err != nil {
			return
		}
		next := filepath.Dir(dir)
		if next == dir {
			return
		}
		dir = next
	}
}

func resolveSafeDeleteTarget(absDir, realDir, candidate string) (string, bool, error) {
	if !core.IsPathWithinDir(realDir, candidate) && !core.IsPathWithinDir(absDir, candidate) {
		return "", false, fmt.Errorf("refusing to delete path %q outside directory %q", candidate, realDir)
	}
	parent := filepath.Dir(candidate)
	realParent, err := filepath.EvalSymlinks(parent)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("resolve parent directory for %q: %w", candidate, err)
	}
	resolvedCandidate := filepath.Join(realParent, filepath.Base(candidate))
	if !core.IsPathWithinDir(realDir, resolvedCandidate) {
		return "", false, fmt.Errorf("refusing to delete path %q resolving outside directory %q", candidate, realDir)
	}

	info, err := os.Lstat(resolvedCandidate)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", false, nil
		}
		return "", false, fmt.Errorf("lstat %q: %w", candidate, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, symErr := filepath.EvalSymlinks(resolvedCandidate)
		if symErr != nil {
			return "", false, fmt.Errorf("refusing to delete unresolvable symlink %q: %w", candidate, symErr)
		}
		if !core.IsPathWithinDir(realDir, target) {
			return "", false, fmt.Errorf("refusing to delete symlink %q escaping directory %q", candidate, realDir)
		}
		targetInfo, targetErr := os.Stat(target)
		if targetErr != nil {
			return "", false, fmt.Errorf("stat symlink target %q: %w", candidate, targetErr)
		}
		if targetInfo.IsDir() {
			return "", false, fmt.Errorf("refusing to delete symlink %q pointing to directory", candidate)
		}
	} else if info.IsDir() {
		return "", false, fmt.Errorf("refusing to delete directory %q", candidate)
	}
	return resolvedCandidate, true, nil
}

func writeFileAtomic(targetPath string, data []byte) error {
	dir := filepath.Dir(targetPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create directory %q: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpPath := tmp.Name()
	committed := false
	defer func() {
		if !committed {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("sync temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	committed = true
	return nil
}
