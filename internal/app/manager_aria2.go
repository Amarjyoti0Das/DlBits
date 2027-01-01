package app

import (
	"context"
	"errors"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m *Manager) startInitialAria2(loopCtx context.Context, cfgCopy core.Config, isExternalCfg bool, hasOngoingA2 bool) (Aria2Client, core.EngineHealth, error, bool) {
	if m.aria2 == nil {
		return nil, core.EngineHealth{
			Aria2Available: false,
			Aria2External:  isExternalCfg,
			Aria2Message:   "aria2 backend not configured",
		}, nil, false
	}
	if isExternalCfg || hasOngoingA2 {
		client, health, err := m.aria2.Start(loopCtx, cfgCopy, m.sessionPath)
		return client, health, err, false
	}
	msg := "idle"
	if ver := m.aria2.Version(); ver != "" {
		msg = ver
	}
	return nil, core.EngineHealth{
		Aria2Available: true,
		Aria2External:  false,
		Aria2Message:   msg,
	}, nil, true
}

func (m *Manager) applyAria2StartResult(cfgCopy core.Config, isExternalCfg bool, a2Client Aria2Client, a2Health core.EngineHealth, a2Err error, idleManaged bool) (bool, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	external := isExternalCfg || a2Health.Aria2External
	if m.aria2 != nil && m.aria2.IsExternal() {
		external = true
	}
	if idleManaged && !external {
		idleMsg := a2Health.Aria2Message
		if idleMsg == "" {
			idleMsg = "idle"
		}
		m.setAria2HealthLocked(external, cfgCopy.ExternalRPCURL, true, core.SanitizeText(idleMsg), nil)
	} else if a2Err != nil {
		m.setAria2HealthLocked(external, cfgCopy.ExternalRPCURL, false, aria2StartFailureMessage(a2Health, a2Err), nil)
	} else if a2Health.Aria2Available && a2Client != nil {
		m.setAria2HealthLocked(external, cfgCopy.ExternalRPCURL, true, core.SanitizeText(a2Health.Aria2Message), a2Client)
	} else {
		m.setAria2HealthLocked(external, cfgCopy.ExternalRPCURL, false, core.SanitizeText(a2Health.Aria2Message), nil)
	}
	shouldSync := !m.stopped && m.health.Aria2Available && m.aria2Client != nil
	return shouldSync, m.stopped
}

func (m *Manager) setAria2HealthLocked(external bool, rpcURL string, available bool, message string, client Aria2Client) {
	m.health.Aria2External = external
	m.health.Aria2Available = available
	m.health.Aria2Message = message
	m.aria2Client = client
	if external {
		m.connectedRPCURL = strings.TrimSpace(rpcURL)
	} else {
		m.connectedRPCURL = ""
	}
}

func (m *Manager) ensureAria2Started(ctx context.Context) (Aria2Client, error) {
	m.aria2StartMu.Lock()
	defer m.aria2StartMu.Unlock()

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return nil, errManagerStopped
	}
	if m.aria2Client != nil && m.health.Aria2Available {
		client := m.aria2Client
		m.mu.Unlock()
		return client, nil
	}
	if m.aria2 == nil || m.health.Aria2External {
		m.mu.Unlock()
		return nil, errors.New("aria2 is unavailable")
	}
	cfgCopy := m.cfgSvc.Current()
	loopCtx := m.loopCtx
	if loopCtx == nil {
		loopCtx = ctx
	}
	if loopCtx == nil {
		loopCtx = context.Background()
	}
	m.mu.Unlock()

	client, health, err := m.aria2.Start(loopCtx, cfgCopy, m.sessionPath)
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), rpcOpTimeout)
		defer cancel()
		_ = m.aria2.Shutdown(shutdownCtx)
		return nil, errManagerStopped
	}
	external := health.Aria2External || m.aria2.IsExternal()
	if err != nil {
		keepAvail := m.aria2Client != nil
		m.setAria2HealthLocked(external, cfgCopy.ExternalRPCURL, keepAvail, aria2StartFailureMessage(health, err), m.aria2Client)
		m.mu.Unlock()
		m.notify()
		return nil, err
	}
	if health.Aria2Available && client != nil {
		m.setAria2HealthLocked(external, cfgCopy.ExternalRPCURL, true, core.SanitizeText(health.Aria2Message), client)
		m.mu.Unlock()
		m.notify()
		return client, nil
	}
	m.setAria2HealthLocked(external, cfgCopy.ExternalRPCURL, false, core.SanitizeText(health.Aria2Message), nil)
	m.mu.Unlock()
	m.notify()
	return nil, errors.New("aria2 is unavailable")
}

func (m *Manager) prepareAria2Op(baseCtx context.Context, client Aria2Client, avail bool, mayStart bool) (context.Context, Aria2Client, context.CancelFunc, error) {
	if client == nil && mayStart {
		started, err := m.ensureAria2Started(baseCtx)
		if err != nil {
			return nil, nil, nil, err
		}
		client = started
		avail = true
	}
	if !avail || client == nil {
		return nil, nil, nil, errors.New("aria2 engine unavailable")
	}
	opCtx, cancel := context.WithTimeout(baseCtx, rpcOpTimeout)
	return opCtx, client, cancel, nil
}

func (m *Manager) actionContextLocked() context.Context {
	if m.loopCtx != nil {
		return m.loopCtx
	}
	return context.Background()
}
