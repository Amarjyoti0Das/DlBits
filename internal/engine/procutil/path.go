package procutil

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func LookPath(bin string) (string, error) {
	if resolved, err := exec.LookPath(bin); err == nil {
		return resolved, nil
	}
	if strings.ContainsRune(bin, filepath.Separator) {
		return "", exec.ErrNotFound
	}
	for _, dir := range extraBinDirs() {
		candidate := filepath.Join(dir, bin)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			if runtime.GOOS == "windows" || info.Mode()&0o111 != 0 {
				return candidate, nil
			}
		}
		if runtime.GOOS == "windows" && filepath.Ext(bin) == "" {
			exeCandidate := candidate + ".exe"
			if info, err := os.Stat(exeCandidate); err == nil && !info.IsDir() {
				return exeCandidate, nil
			}
		}
	}
	return "", exec.ErrNotFound
}

func extraBinDirs() []string {
	var dirs []string
	if gopath := strings.TrimSpace(os.Getenv(core.EnvGoPath)); gopath != "" {
		for _, p := range filepath.SplitList(gopath) {
			if p != "" {
				dirs = append(dirs, filepath.Join(p, "bin"))
			}
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		dirs = append(dirs, filepath.Join(home, "go", "bin"), filepath.Join(home, ".local", "bin"))
	}
	if runtime.GOOS != "windows" {
		dirs = append(dirs, "/go/bin", "/usr/local/bin", "/opt/homebrew/bin")
	}
	return dirs
}
