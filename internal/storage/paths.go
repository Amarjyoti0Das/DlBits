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
	SessionFile        string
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
		configBase, err := resolveXDGBase("XDG_CONFIG_HOME", home, ".config", homeErr)
		if err != nil {
			return Paths{}, fmt.Errorf("resolve config directory: %w", err)
		}
		configFile = filepath.Join(configBase, core.AppDirName, "config.json")
	}

	dataBase, err := resolveXDGBase("XDG_DATA_HOME", home, filepath.Join(".local", "share"), homeErr)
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
		HistoryFile:        filepath.Join(dataDir, "history.json"),
		SessionFile:        filepath.Join(dataDir, "aria2.session"),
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
