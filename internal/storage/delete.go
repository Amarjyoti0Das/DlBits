package storage

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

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
			base + core.SuffixAria2,
			base + core.SuffixPart,
			base + core.SuffixPartAria2,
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
		var removed []string
		for _, resolved := range toDelete {
			if rmErr := os.Remove(resolved); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
				errs = append(errs, fmt.Errorf("delete file %q: %w", resolved, rmErr))
			} else if rmErr == nil {
				removed = append(removed, resolved)
			}
		}
		for _, resolved := range removed {
			pruneEmptyParents(realDir, resolved)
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
