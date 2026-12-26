package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/pelletier/go-toml/v2"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const maxConfigFileBytes int64 = 1 << 20

// Store manages atomic TOML configuration, session files, and safe job file deletion.
type Store struct {
	paths Paths
}

// NewStore creates a Store bound to paths.
func NewStore(paths Paths) *Store {
	return &Store{paths: paths}
}

// Paths returns the resolved filesystem paths used by the store.
func (s *Store) Paths() Paths {
	return s.paths
}

// LoadConfig loads and validates config.toml, returning DefaultConfig if the file does not exist.
func (s *Store) LoadConfig() (core.Config, error) {
	cfg := core.DefaultConfig(s.paths.DefaultDownloadDir)
	data, err := ReadBoundedFile(s.paths.ConfigFile, maxConfigFileBytes, fmt.Sprintf("config %q", s.paths.ConfigFile))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return core.Config{}, err
	}
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return core.Config{}, fmt.Errorf("parse config %q: %w", s.paths.ConfigFile, err)
	}
	cfg = core.NormalizeConfig(cfg, s.paths.DefaultDownloadDir)
	if err := core.ValidateConfig(cfg); err != nil {
		return core.Config{}, fmt.Errorf("invalid config %q: %w", s.paths.ConfigFile, err)
	}
	return cfg, nil
}

// SaveConfig validates and atomically writes config.toml with parent-dir fsync.
func (s *Store) SaveConfig(cfg core.Config) error {
	cfg = core.NormalizeConfig(cfg, s.paths.DefaultDownloadDir)
	cfg.SchemaVersion = core.ConfigSchemaVersion
	if err := core.ValidateConfig(cfg); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	data, err := toml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := WriteFileAtomic(s.paths.ConfigFile, data); err != nil {
		return fmt.Errorf("save config %q: %w", s.paths.ConfigFile, err)
	}
	return nil
}

// EnsureSessionFile creates the aria2 session file if missing.
func (s *Store) EnsureSessionFile() error {
	sessionDir := filepath.Dir(s.paths.SessionFile)
	if err := os.MkdirAll(sessionDir, 0o700); err != nil {
		return fmt.Errorf("create session directory %q: %w", sessionDir, err)
	}
	f, err := os.OpenFile(s.paths.SessionFile, os.O_CREATE|os.O_RDONLY, 0o600)
	if err != nil {
		return fmt.Errorf("ensure session file %q: %w", s.paths.SessionFile, err)
	}
	return f.Close()
}

// DeleteJobFiles safely removes tracked files and sidecars within dir.
// It removes jobDir itself ONLY when ownsDir is true, preventing accidental deletion
// of shared download directories such as ~/Downloads/Movies.
func (s *Store) DeleteJobFiles(dir string, ownsDir bool, files []string) error {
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

	if ownsDir && len(errs) == 0 {
		if rmErr := os.RemoveAll(realDir); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			errs = append(errs, fmt.Errorf("remove owned job dir %q: %w", realDir, rmErr))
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

// WriteFileAtomic writes data via a 0600 temp file, fsyncs it, renames it into place,
// and fsyncs the parent directory on POSIX systems for crash durability.
func WriteFileAtomic(targetPath string, data []byte) error {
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
	if runtime.GOOS != "windows" {
		if df, openErr := os.Open(dir); openErr == nil {
			_ = df.Sync()
			_ = df.Close()
		}
	}
	committed = true
	return nil
}
