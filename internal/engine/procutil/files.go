package procutil

import (
	"fmt"
	"os"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/fsutil"
)

func StatCacheKey(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%s:%d:%d", path, info.Size(), info.ModTime().UnixNano())
}

func ResolveEnvFile(envKey string) string {
	candidate := strings.TrimSpace(os.Getenv(envKey))
	if fsutil.IsRegularFile(candidate) {
		return candidate
	}
	return ""
}

func ResolveAria2Bin(fallback string) (string, error) {
	if override := ResolveEnvFile(core.EnvAria2Bin); override != "" {
		return override, nil
	}
	if fallback == "" {
		fallback = core.Aria2Binary
	}
	return LookPath(fallback)
}

func SSLCertFile() string {
	certFile := strings.TrimSpace(os.Getenv(core.EnvSSLCertFile))
	if certFile == "" {
		return ""
	}
	if info, err := os.Stat(certFile); err == nil && !info.IsDir() {
		return certFile
	}
	return ""
}
