package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func resolveExistingAncestor(absPath string) (string, error) {
	cur := filepath.Clean(absPath)
	var suffix []string
	for {
		resolved, err := filepath.EvalSymlinks(cur)
		if err == nil {
			for i := len(suffix) - 1; i >= 0; i-- {
				resolved = filepath.Join(resolved, suffix[i])
			}
			return filepath.Clean(resolved), nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return filepath.Clean(absPath), nil
		}
		suffix = append(suffix, filepath.Base(cur))
		cur = parent
	}
}

func IsPathConfinedToDir(baseDir, targetDir string) bool {
	baseTrim := strings.TrimSpace(baseDir)
	targetTrim := strings.TrimSpace(targetDir)
	if baseTrim == "" || targetTrim == "" {
		return false
	}
	absBase, err := filepath.Abs(filepath.Clean(baseTrim))
	if err != nil {
		return false
	}
	absTarget, err := filepath.Abs(filepath.Clean(targetTrim))
	if err != nil {
		return false
	}
	resolvedBase, err := resolveExistingAncestor(absBase)
	if err != nil {
		return false
	}
	resolvedTarget, err := resolveExistingAncestor(absTarget)
	if err != nil {
		return false
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		if strings.EqualFold(resolvedBase, resolvedTarget) {
			return true
		}
	} else if resolvedBase == resolvedTarget {
		return true
	}
	return core.IsPathWithinDir(resolvedBase, resolvedTarget)
}

func resolveJobSubdir(rootDir, jobDir string) (string, bool) {
	if rootDir == "" || jobDir == "" {
		return "", false
	}
	absRoot, err := filepath.Abs(filepath.Clean(rootDir))
	if err != nil {
		return "", false
	}
	absJob, err := filepath.Abs(filepath.Clean(jobDir))
	if err != nil || absJob == absRoot {
		return "", false
	}
	resolvedRoot := absRoot
	if r, err := filepath.EvalSymlinks(absRoot); err == nil {
		resolvedRoot = r
	}
	resolvedJob, err := filepath.EvalSymlinks(absJob)
	if err != nil || resolvedJob == resolvedRoot {
		return "", false
	}
	if !core.IsPathWithinDir(resolvedRoot, resolvedJob) {
		return "", false
	}
	return resolvedJob, true
}

func removeJobSubdir(rootDir, jobDir string) error {
	resolvedJob, ok := resolveJobSubdir(rootDir, jobDir)
	if !ok {
		return nil
	}
	if err := os.RemoveAll(resolvedJob); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove job directory %q: %w", resolvedJob, err)
	}
	return nil
}
