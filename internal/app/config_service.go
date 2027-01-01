package app

import (
	"strings"
	"sync"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type ConfigService struct {
	updateMu  sync.Mutex
	mu        sync.RWMutex
	cfg       core.Config
	savedCfg  core.Config
	overrides core.Config
}

func (s *ConfigService) Current() core.Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

func (s *ConfigService) SetOverrides(overrides core.Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.overrides = core.Config{
		DownloadDir:       strings.TrimSpace(overrides.DownloadDir),
		ExternalRPCURL:    strings.TrimSpace(overrides.ExternalRPCURL),
		ExternalRPCSecret: overrides.ExternalRPCSecret,
	}
	s.cfg = ApplyConfigOverrides(s.savedCfg, s.overrides)
}

func (s *ConfigService) PrepareUpdate(next core.Config) (toSave, remaining, effective, current core.Config) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	toSave, remaining = mergeConfigUpdate(next, s.cfg, s.savedCfg, s.overrides)
	effective = ApplyConfigOverrides(toSave, remaining)
	return toSave, remaining, effective, s.cfg
}

func (s *ConfigService) Commit(toSave, remaining, effective core.Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.savedCfg = toSave
	s.overrides = remaining
	s.cfg = effective
}
