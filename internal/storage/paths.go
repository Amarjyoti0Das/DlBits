package storage

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type Paths struct {
	ConfigFile         string
	DataDir            string
	HistoryFile        string
	DBFile             string
	SessionFile        string
	DaemonStateFile    string
	DaemonLogFile      string
	DefaultDownloadDir string
}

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
		configBase, err := resolveXDGBase(core.EnvXDGConfigHome, home, ".config", homeErr)
		if err != nil {
			return Paths{}, fmt.Errorf("resolve config directory: %w", err)
		}
		configFile = filepath.Join(configBase, core.AppDirName, core.FileConfigJSON)
	}

	dataBase, err := resolveXDGBase(core.EnvXDGDataHome, home, filepath.Join(".local", "share"), homeErr)
	if err != nil {
		return Paths{}, fmt.Errorf("resolve data directory: %w", err)
	}
	dataDir := filepath.Join(dataBase, core.AppDirName)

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
		HistoryFile:        filepath.Join(dataDir, core.FileHistoryJSON),
		DBFile:             filepath.Join(dataDir, core.FileDB),
		SessionFile:        filepath.Join(dataDir, core.FileAria2Session),
		DaemonStateFile:    filepath.Join(dataDir, core.FileDaemonJSON),
		DaemonLogFile:      filepath.Join(dataDir, core.FileDaemonLog),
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
