package app

import (
	"context"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m *Manager) pollLoop(ctx context.Context) {
	defer m.wg.Done()

	for {
		interval := m.currentPollInterval()
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-m.pollNudge:
			timer.Stop()
		case <-timer.C:
		}
		if ctx.Err() != nil {
			return
		}
		m.syncAria2(ctx)
	}
}

func (m *Manager) currentPollInterval() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.health.Aria2Available {
		return pollIntervalIdle
	}
	if m.hasDownloadingAria2Locked() {
		return pollIntervalActive
	}
	return pollIntervalIdle
}

func (m *Manager) syncAria2(parentCtx context.Context) {
	m.syncAria2Mode(parentCtx, false)
}

func (m *Manager) syncAria2Initial(parentCtx context.Context) {
	m.syncAria2Mode(parentCtx, true)
}

type aria2SyncClient interface {
	SyncSnapshot(ctx context.Context, offset, num int) (active, waiting, stopped []core.Download, stat core.GlobalStats, allTellOK, statOK bool, err error)
}

func (m *Manager) syncAria2Mode(parentCtx context.Context, reconcileMissing bool) {
	m.mu.Lock()
	client := m.aria2Client
	ext := m.health.Aria2External
	m.mu.Unlock()

	if client == nil {
		if !ext {
			m.maybeRestartManagedAria2(parentCtx)
		}
		return
	}

	opCtx, cancel := context.WithTimeout(parentCtx, rpcOpTimeout)
	defer cancel()

	var (
		active    []core.Download
		waiting   []core.Download
		stopped   []core.Download
		stat      core.GlobalStats
		allTellOK bool
		statOK    bool
	)

	if mc, ok := client.(aria2SyncClient); ok {
		var err error
		active, waiting, stopped, stat, allTellOK, statOK, err = mc.SyncSnapshot(opCtx, 0, aria2ListLimit)
		if err != nil {
			if parentCtx.Err() != nil {
				return
			}
			m.markAria2Disconnected(err)
			if !ext {
				m.maybeRestartManagedAria2(parentCtx)
			}
			return
		}
	} else {
		var errActive, errWaiting, errStopped, errStat error
		active, errActive = client.TellActive(opCtx)
		waiting, errWaiting = client.TellWaiting(opCtx, 0, aria2ListLimit)
		stopped, errStopped = client.TellStopped(opCtx, 0, aria2ListLimit)
		stat, errStat = client.GetGlobalStat(opCtx)

		if errActive != nil && errWaiting != nil && errStopped != nil {
			if parentCtx.Err() != nil {
				return
			}
			m.markAria2Disconnected(errActive)
			if !ext {
				m.maybeRestartManagedAria2(parentCtx)
			}
			return
		}
		allTellOK = errActive == nil && errWaiting == nil && errStopped == nil
		statOK = errStat == nil
	}

	combined := make([]core.Download, 0, len(active)+len(waiting)+len(stopped))
	combined = append(combined, active...)
	combined = append(combined, waiting...)
	combined = append(combined, stopped...)

	changed, saveNeeded := m.applyAria2SyncMode(combined, stat, statOK, allTellOK, ext, reconcileMissing)
	m.checkPendingHLS(parentCtx, combined, client)
	m.checkPendingMerges(parentCtx)
	m.checkStreamRetries(parentCtx)
	m.flushPendingHooks()
	m.applyScheduledSpeedLimit(opCtx, client, time.Now())
	if saveNeeded {
		m.scheduleSave()
	}
	if changed {
		m.notify()
	}
}

func (m *Manager) maybeRestartManagedAria2(parentCtx context.Context) {
	if parentCtx.Err() != nil {
		return
	}
	m.mu.Lock()
	stopped := m.stopped
	ext := m.health.Aria2External
	hasOngoing := m.hasOngoingAria2Locked()
	backend := m.aria2
	avail := m.health.Aria2Available
	m.mu.Unlock()
	if stopped || ext || avail || backend == nil || !hasOngoing {
		return
	}
	m.aria2StartMu.Lock()
	defer m.aria2StartMu.Unlock()
	m.mu.Lock()
	if m.stopped || m.health.Aria2External {
		m.mu.Unlock()
		return
	}
	cfgCopy := m.cfgSvc.Current()
	m.mu.Unlock()
	client, health, err := backend.Start(parentCtx, cfgCopy, m.sessionPath)
	if err != nil || !health.Aria2Available || client == nil {
		return
	}
	m.mu.Lock()
	if !m.stopped {
		m.setAria2HealthLocked(false, "", true, core.SanitizeText(health.Aria2Message), client)
	}
	m.mu.Unlock()
	m.notify()
}

func (m *Manager) markAria2Disconnected(err error) {
	msg := core.SanitizeText(err.Error())
	m.mu.Lock()
	changed := m.health.Aria2Available || m.health.Aria2Message != msg
	m.health.Aria2Available = false
	m.health.Aria2Message = msg
	m.aria2Stats = core.GlobalStats{}
	m.clearSpeedLocked(globalA2DLKey, globalA2ULKey)
	m.mu.Unlock()
	if changed {
		m.notify()
	}
}

func (m *Manager) markAria2AvailableLocked(ext bool) bool {
	if m.health.Aria2Available {
		return false
	}
	m.health.Aria2Available = true
	msg := strings.TrimSpace(m.health.Aria2Message)
	if msg == "" || msg[0] < '0' || msg[0] > '9' {
		if ext {
			m.health.Aria2Message = "external"
		} else {
			m.health.Aria2Message = "running"
		}
		if !m.stopped && m.aria2 != nil && !ext {
			backend := m.aria2
			m.wg.Add(1)
			go func() {
				defer m.wg.Done()
				if ver := core.SanitizeText(strings.TrimSpace(backend.Version())); ver != "" {
					m.mu.Lock()
					if !m.stopped && m.health.Aria2Available && !m.health.Aria2External && m.health.Aria2Message != ver {
						m.health.Aria2Message = ver
						m.mu.Unlock()
						m.notify()
						return
					}
					m.mu.Unlock()
				}
			}()
		}
	}
	return true
}

func (m *Manager) nudgePoll() {
	nudge(m.pollNudge)
}
