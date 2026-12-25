package app

import (
	"context"
	"errors"
	"strings"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
	"github.com/Amarjyoti0Dev/DlBits/internal/engine/aria2"
)

func (m *Manager) SetSessionOverrides(overrides core.Config) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.overrides = core.Config{
		DownloadDir:       strings.TrimSpace(overrides.DownloadDir),
		ExternalRPCURL:    strings.TrimSpace(overrides.ExternalRPCURL),
		ExternalRPCSecret: overrides.ExternalRPCSecret,
	}
	m.cfg = ApplyConfigOverrides(m.savedCfg, m.overrides)
}

func ApplyConfigOverrides(base, overrides core.Config) core.Config {
	out := base
	if overrides.DownloadDir != "" {
		out.DownloadDir = overrides.DownloadDir
	}
	if overrides.ExternalRPCURL != "" {
		out.ExternalRPCURL = overrides.ExternalRPCURL
	}
	if overrides.ExternalRPCSecret != "" {
		out.ExternalRPCSecret = overrides.ExternalRPCSecret
	}
	return out
}

func mergeConfigUpdate(next, effective, saved, overrides core.Config) (core.Config, core.Config) {
	toSave := next
	remaining := core.Config{
		DownloadDir:       overrides.DownloadDir,
		ExternalRPCURL:    overrides.ExternalRPCURL,
		ExternalRPCSecret: overrides.ExternalRPCSecret,
	}
	if overrides.DownloadDir != "" {
		if next.DownloadDir == effective.DownloadDir {
			toSave.DownloadDir = saved.DownloadDir
		} else {
			remaining.DownloadDir = ""
		}
	}
	if overrides.ExternalRPCURL != "" {
		if strings.TrimSpace(next.ExternalRPCURL) == strings.TrimSpace(effective.ExternalRPCURL) {
			toSave.ExternalRPCURL = saved.ExternalRPCURL
		} else {
			remaining.ExternalRPCURL = ""
		}
	}
	if overrides.ExternalRPCSecret != "" {
		if next.ExternalRPCSecret == effective.ExternalRPCSecret {
			toSave.ExternalRPCSecret = saved.ExternalRPCSecret
		} else {
			remaining.ExternalRPCSecret = ""
		}
	}
	return toSave, remaining
}

func (m *Manager) UpdateConfig(cfg core.Config) error {
	if err := core.ValidateConfig(cfg); err != nil {
		return err
	}
	m.configMu.Lock()
	defer m.configMu.Unlock()

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return errManagerStopped
	}
	toSave, remainingOverrides := mergeConfigUpdate(cfg, m.cfg, m.savedCfg, m.overrides)
	effective := ApplyConfigOverrides(toSave, remainingOverrides)
	if m.health.Aria2External &&
		(strings.TrimSpace(effective.ExternalRPCURL) != strings.TrimSpace(m.cfg.ExternalRPCURL) ||
			effective.ExternalRPCSecret != m.cfg.ExternalRPCSecret) {
		m.mu.Unlock()
		return errors.New("external RPC settings cannot be changed while connected to an external daemon")
	}
	client := m.a2Client
	callGlobal := m.health.Aria2Available && !m.health.Aria2External && client != nil
	baseCtx := m.actionContextLocked()
	m.mu.Unlock()

	if callGlobal {
		opCtx, cancel := context.WithTimeout(baseCtx, rpcOpTimeout)
		err := client.ChangeGlobalOption(opCtx, aria2.BuildGlobalOptions(effective))
		cancel()
		if err != nil {
			return err
		}
	}

	if m.store != nil {
		if err := m.store.SaveConfig(toSave); err != nil {
			return err
		}
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return errManagerStopped
	}
	m.savedCfg = toSave
	m.overrides = remainingOverrides
	m.cfg = effective
	m.mu.Unlock()
	m.triggerSchedule()
	m.notify()
	return nil
}
