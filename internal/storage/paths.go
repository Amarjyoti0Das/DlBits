package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

// Paths holds all XDG configuration, data, and runtime filesystem locations for DlBits.
type Paths struct {
	ConfigFile         string
	DataDir            string
	DBFile             string
	SessionFile        string
	RuntimeDir         string
	LockFile           string
	SocketPath         string
	RuntimeStateFile   string
	DefaultDownloadDir string
}

// ResolvePaths resolves XDG-compliant paths with an optional config.toml override.
func ResolvePaths(configOverride string) (Paths, error) {
	home, homeErr := os.UserHomeDir()
	if homeErr != nil {
		home = ""
	}

	override := strings.TrimSpace(configOverride)
	var configFile string
	if override != "" {
		if abs, absErr := filepath.Abs(override); absErr == nil {
			configFile = abs
		} else {
			configFile = filepath.Clean(override)
		}
	} else {
		configBase, err := resolveXDGBase("XDG_CONFIG_HOME", home, ".config", homeErr)
		if err != nil {
			return Paths{}, fmt.Errorf("resolve config directory: %w", err)
		}
		configFile = filepath.Join(configBase, core.AppDirName, "config.toml")
	}

	dataBase, err := resolveXDGBase("XDG_DATA_HOME", home, filepath.Join(".local", "share"), homeErr)
	if err != nil {
		return Paths{}, fmt.Errorf("resolve data directory: %w", err)
	}
	dataDir := filepath.Join(dataBase, core.AppDirName)

	runtimeDir := filepath.Join(dataDir, "run")
	if raw := strings.TrimSpace(os.Getenv("XDG_RUNTIME_DIR")); raw != "" && filepath.IsAbs(raw) {
		runtimeDir = filepath.Join(filepath.Clean(raw), core.AppDirName)
	}

	var defaultDownloadDir string
	if home != "" {
		defaultDownloadDir = filepath.Join(home, "Downloads")
	} else {
		cwd, cwdErr := os.Getwd()
		if cwdErr != nil {
			return Paths{}, fmt.Errorf("resolve default download directory: %w", cwdErr)
		}
		defaultDownloadDir = cwd
	}

	return Paths{
		ConfigFile:         configFile,
		DataDir:            dataDir,
		DBFile:             filepath.Join(dataDir, "dlbits.db"),
		SessionFile:        filepath.Join(dataDir, "aria2.session"),
		RuntimeDir:         runtimeDir,
		LockFile:           filepath.Join(runtimeDir, "daemon.lock"),
		SocketPath:         filepath.Join(runtimeDir, "daemon.sock"),
		RuntimeStateFile:   filepath.Join(runtimeDir, "daemon.json"),
		DefaultDownloadDir: defaultDownloadDir,
	}, nil
}

func resolveXDGBase(envKey, home, fallbackRel string, homeErr error) (string, error) {
	if raw := strings.TrimSpace(os.Getenv(envKey)); raw != "" && filepath.IsAbs(raw) {
		return filepath.Clean(raw), nil
	}
	if home != "" {
		return filepath.Join(home, fallbackRel), nil
	}
	if homeErr != nil {
		return "", homeErr
	}
	return "", fmt.Errorf("%s unset and home directory unavailable", envKey)
}
