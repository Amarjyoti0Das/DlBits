package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type powerFeatureStore interface {
	LoadRoutingRules() ([]core.RoutingRule, error)
	SaveRoutingRules([]core.RoutingRule) error
	LoadBandwidthSchedules() ([]core.BandwidthSchedule, error)
	SaveBandwidthSchedules([]core.BandwidthSchedule) error
	LoadHooks() ([]core.HookConfig, error)
	SaveHooks([]core.HookConfig) error
}

type playlistProber interface {
	ProbePlaylist(ctx context.Context, rawURL string, cfg core.Config) (core.PlaylistProbeResult, error)
}

type jobSpeedLimiter interface {
	SetSpeedLimit(gid string, bytesPerSec int64) error
}

var _ PowerFeaturesService = (*Manager)(nil)

func (m *Manager) Rules() []core.RoutingRule {
	return loadPowerItems(&m.power, m.store, &m.power.rulesLoaded, &m.power.rules, func(ps powerFeatureStore) ([]core.RoutingRule, error) {
		return ps.LoadRoutingRules()
	})
}

func (m *Manager) SetRules(rules []core.RoutingRule) error {
	if err := savePowerItems(&m.power, m.store, rules, core.ValidateRoutingRule, func(ps powerFeatureStore, items []core.RoutingRule) error {
		return ps.SaveRoutingRules(items)
	}, &m.power.rulesLoaded, &m.power.rules); err != nil {
		return err
	}
	m.notify()
	return nil
}

func (m *Manager) Schedules() []core.BandwidthSchedule {
	return loadPowerItems(&m.power, m.store, &m.power.schedulesLoaded, &m.power.schedules, func(ps powerFeatureStore) ([]core.BandwidthSchedule, error) {
		return ps.LoadBandwidthSchedules()
	})
}

func (m *Manager) SetSchedules(schedules []core.BandwidthSchedule) error {
	if err := savePowerItems(&m.power, m.store, schedules, core.ValidateBandwidthSchedule, func(ps powerFeatureStore, items []core.BandwidthSchedule) error {
		return ps.SaveBandwidthSchedules(items)
	}, &m.power.schedulesLoaded, &m.power.schedules); err != nil {
		return err
	}
	m.notify()
	return nil
}

func (m *Manager) Hooks() []core.HookConfig {
	return loadPowerItems(&m.power, m.store, &m.power.hooksLoaded, &m.power.hooks, func(ps powerFeatureStore) ([]core.HookConfig, error) {
		return ps.LoadHooks()
	})
}

func (m *Manager) SetHooks(hooks []core.HookConfig) error {
	if err := savePowerItems(&m.power, m.store, hooks, core.ValidateHookConfig, func(ps powerFeatureStore, items []core.HookConfig) error {
		return ps.SaveHooks(items)
	}, &m.power.hooksLoaded, &m.power.hooks); err != nil {
		return err
	}
	m.notify()
	return nil
}

func (m *Manager) SetJobSpeedLimit(id string, bytesPerSec int64) error {
	if bytesPerSec < 0 {
		return errors.New("speed limit must be >= 0")
	}
	if handled, err := m.actOnSubtasks(id, func(status core.Status) bool {
		return status == core.StatusActive || status == core.StatusQueued || status == core.StatusProbing || status == core.StatusPaused
	}, func(childID string) error {
		return m.SetJobSpeedLimit(childID, bytesPerSec)
	}); handled {
		if err != nil {
			return err
		}
		m.mu.Lock()
		if parent, ok := m.reg.Get(id); ok {
			parent.SpeedLimit = bytesPerSec
			parent.UpdatedAt = time.Now().UTC()
			m.reg.MarkDirty(id)
		}
		m.mu.Unlock()
		m.scheduleSave()
		m.emitEvent(core.SSEEventSpecJobUpdated, id, nil)
		m.notify()
		return nil
	}
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return errManagerStopped
	}
	job, ok := m.reg.Get(id)
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("download %q: %w", id, ErrNotFound)
	}
	extID := job.ExternalID
	client := m.aria2Client
	m.mu.Unlock()

	if limiter, ok := client.(jobSpeedLimiter); ok && extID != "" {
		if err := limiter.SetSpeedLimit(extID, bytesPerSec); err != nil {
			return fmt.Errorf("apply speed limit to %q: %w", id, err)
		}
	}

	m.mu.Lock()
	if cur, ok := m.reg.Get(id); ok {
		cur.SpeedLimit = bytesPerSec
		cur.UpdatedAt = time.Now().UTC()
	}
	m.mu.Unlock()

	m.scheduleSave()
	m.emitEvent(core.SSEEventSpecJobUpdated, id, nil)
	m.notify()
	return nil
}

func (m *Manager) ProbePlaylist(ctx context.Context, rawURL string) (core.PlaylistProbeResult, error) {
	m.mu.Lock()
	yt := m.ytDlp
	cfg := m.cfgSvc.Current()
	m.mu.Unlock()
	if yt == nil {
		return core.PlaylistProbeResult{}, errYtDlpUnavailable
	}
	if pp, ok := yt.(playlistProber); ok {
		return pp.ProbePlaylist(ctx, rawURL, cfg)
	}
	return core.PlaylistProbeResult{}, errors.New("yt-dlp backend does not support playlist probing")
}

func (m *Manager) applyRoutingRules(item string, kind core.SourceKind, dir string, media core.MediaOptions, explicitDir bool) (string, core.MediaOptions, core.RoutingDecision) {
	rules := m.Rules()
	if len(rules) == 0 {
		return dir, media, core.RoutingDecision{}
	}
	dec := core.EvaluateRoutingRules(rules, item, kind)
	if !explicitDir && dec.Dir != "" {
		dir = dec.Dir
	}
	if media.Preset == "" && dec.Preset != "" {
		media.Preset = dec.Preset
	}
	return dir, media, dec
}

func (m *Manager) ActiveScheduledSpeedLimit(now time.Time) int64 {
	return core.ActiveSpeedLimit(m.Schedules(), now)
}

func (m *Manager) applyScheduledSpeedLimit(ctx context.Context, client Aria2Client, now time.Time) {
	if client == nil {
		return
	}
	limit := m.ActiveScheduledSpeedLimit(now)
	m.mu.Lock()
	ext := m.health.Aria2External
	m.mu.Unlock()
	if ext {
		return
	}
	prevActive, prevLimit := m.power.scheduleState()
	baseLimit := m.cfgSvc.Current().GlobalDownloadLimit
	if limit > 0 {
		if prevActive && prevLimit == limit {
			return
		}
		if err := client.ChangeGlobalOption(ctx, map[string]string{
			"max-overall-download-limit": fmt.Sprintf("%d", limit),
		}); err == nil {
			m.power.setScheduleState(true, limit)
		}
		return
	}
	if prevActive {
		restore := strings.TrimSpace(baseLimit)
		if restore == "" {
			restore = "0"
		}
		if err := client.ChangeGlobalOption(ctx, map[string]string{
			"max-overall-download-limit": restore,
		}); err == nil {
			m.power.setScheduleState(false, 0)
		}
	}
}
