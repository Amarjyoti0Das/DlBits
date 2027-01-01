package app

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m *Manager) Start(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	m.mu.Lock()
	if m.started || m.stopped {
		m.mu.Unlock()
		return nil
	}
	m.started = true
	startDone := make(chan struct{})
	m.startDone = startDone
	m.loopCtx, m.loopCancel = context.WithCancel(ctx)
	loopCtx := m.loopCtx
	cfgCopy := m.cfgSvc.Current()
	m.mu.Unlock()
	defer close(startDone)

	ytHealth := YtDlpHealth{
		Message:       "yt-dlp backend not configured",
		FFmpegMessage: "ffmpeg backend not configured",
	}
	deferVersionProbe := false
	if m.ytDlp != nil {
		if fast, ok := m.ytDlp.(fastHealthChecker); ok {
			ytHealth = fast.CheckHealthFast()
			deferVersionProbe = true
		} else {
			ytHealth = m.ytDlp.CheckHealth()
		}
	}

	isExternalCfg := strings.TrimSpace(cfgCopy.ExternalRPCURL) != ""
	var sessionWarn string
	if !isExternalCfg && m.store != nil {
		if err := m.store.EnsureSessionFile(); err != nil {
			sessionWarn = "session file error: " + core.SanitizeText(err.Error())
		}
	}

	loadedHistory, historyWarn, historyLoadFailed := m.loadInitialHistory()
	if sessionWarn != "" {
		if historyWarn != "" {
			historyWarn = historyWarn + " | " + sessionWarn
		} else {
			historyWarn = sessionWarn
		}
	}
	hasOngoingA2, stopped := m.applyInitialState(ytHealth, loadedHistory, historyWarn, historyLoadFailed)
	if stopped {
		return nil
	}

	m.aria2StartMu.Lock()
	a2Client, a2Health, a2Err, idleManaged := m.startInitialAria2(loopCtx, cfgCopy, isExternalCfg, hasOngoingA2)
	shouldSync, stopped := m.applyAria2StartResult(cfgCopy, isExternalCfg, a2Client, a2Health, a2Err, idleManaged)
	m.aria2StartMu.Unlock()
	if stopped {
		return nil
	}
	if shouldSync {
		m.syncAria2Initial(loopCtx)
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return nil
	}
	needsHistorySave := m.history.dirty
	m.wg.Add(2)
	m.mu.Unlock()

	go m.pollLoop(loopCtx)
	go m.saveLoop(loopCtx)
	if deferVersionProbe {
		m.probeWG.Add(1)
		go func() {
			defer m.probeWG.Done()
			if loopCtx.Err() != nil {
				return
			}
			m.RefreshHealth()
			m.runStartupYtDlpUpdateCheck(loopCtx)
		}()
	} else {
		m.probeWG.Add(1)
		go func() {
			defer m.probeWG.Done()
			m.runStartupYtDlpUpdateCheck(loopCtx)
		}()
	}
	if needsHistorySave {
		m.scheduleSave()
	}
	m.notify()
	return nil
}

func (m *Manager) loadInitialHistory() ([]core.Download, string, bool) {
	if m.store == nil {
		return nil, "", false
	}
	items, err := m.store.LoadHistory()
	if err != nil {
		return nil, core.SanitizeText("history load failed: " + err.Error()), true
	}
	return items, "", false
}

func (m *Manager) applyInitialState(ytHealth YtDlpHealth, loadedHistory []core.Download, historyWarn string, historyLoadFailed bool) (bool, bool) {
	now := time.Now().UTC()
	m.mu.Lock()
	defer m.mu.Unlock()

	m.history.reset(historyLoadFailed)
	m.health.HistoryWarning = historyWarn
	m.health.YtDlpAvailable = ytHealth.Available
	m.health.YtDlpMessage = core.SanitizeText(ytHealth.Message)
	m.health.FFmpegAvailable = ytHealth.FFmpegAvailable
	m.health.FFmpegMessage = core.SanitizeText(ytHealth.FFmpegMessage)
	m.aria2BinOK = ytHealth.Aria2OnPath

	for _, item := range loadedHistory {
		if item.ExternalOnly || strings.TrimSpace(item.ID) == "" {
			continue
		}
		cp := core.CloneDownload(item)
		cp.ExternalOnly = false
		cp.LogTail = sanitizeAndCapLog(cp.LogTail)
		switch cp.Engine {
		case core.EngineYtDlp:
			if cp.Status == core.StatusActive || cp.Status == core.StatusProbing || cp.Status == core.StatusQueued {
				cp.Status = core.StatusPaused
				cp.DownloadSpeed = 0
				cp.ETA = 0
				cp.UpdatedAt = now
				m.history.markDirty()
			}
		case core.EngineAria2:
			gid := aria2GID(&cp)
			if gid != "" {
				cp.ExternalID = gid
				m.reg.MarkSubmitted(gid)
			}
		}
		m.reg.LoadClean(&cp)
		if cp.Engine == core.EngineYtDlp && cp.Status == core.StatusPaused && m.history.dirty {
			m.reg.MarkDirty(cp.ID)
		}
	}
	m.reconstructPendingMergesLocked()
	return m.hasOngoingAria2Locked(), m.stopped
}

func waitForContext(ctx context.Context, done <-chan struct{}) error {
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (m *Manager) waitForLoopsShutdown(ctx context.Context, startDone <-chan struct{}) error {
	loopsDone := make(chan struct{})
	go func() {
		if startDone != nil {
			<-startDone
		}
		m.wg.Wait()
		m.probeWG.Wait()
		close(loopsDone)
	}()
	return waitForContext(ctx, loopsDone)
}

func (m *Manager) Shutdown(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return nil
	}
	m.stopped = true
	wasStarted := m.started
	startDone := m.startDone
	loopCancel := m.loopCancel
	m.mu.Unlock()

	if loopCancel != nil {
		loopCancel()
	}
	if loopsErr := m.waitForLoopsShutdown(ctx, startDone); loopsErr != nil {
		keepAria2, _ := m.finalizeShutdownState()
		locked := m.aria2StartMu.TryLock()
		if locked {
			defer m.aria2StartMu.Unlock()
		}
		m.bestEffortShutdownCleanup(ctx, wasStarted, keepAria2, locked)
		return loopsErr
	}

	m.aria2StartMu.Lock()
	defer m.aria2StartMu.Unlock()

	keepAria2, a2Client := m.finalizeShutdownState()

	var errs []error
	if wasStarted && m.store != nil {
		if err := m.flushHistory(); err != nil {
			errs = append(errs, err)
		}
	}
	if keepAria2 {
		if a2Client != nil {
			if err := a2Client.SaveSession(ctx); err != nil {
				errs = append(errs, err)
			}
		}
		if m.aria2 != nil {
			if err := m.aria2.DetachAndWatch(); err != nil {
				errs = append(errs, err)
			}
		}
	} else {
		if m.aria2 != nil {
			if err := m.aria2.Shutdown(ctx); err != nil {
				errs = append(errs, err)
			}
		}
	}
	return errors.Join(errs...)
}

func (m *Manager) finalizeShutdownState() (bool, Aria2Client) {
	now := time.Now().UTC()
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, job := range m.reg.All() {
		if job.Engine == core.EngineYtDlp && (job.Status == core.StatusActive || job.Status == core.StatusProbing) {
			job.Status = core.StatusPaused
			job.DownloadSpeed = 0
			job.ETA = 0
			job.UpdatedAt = now
			m.reg.MarkDirty(job.ID)
		}
	}
	keepAria2 := !m.health.Aria2External && m.aria2Client != nil && m.hasDownloadingAria2Locked()
	a2Client := m.aria2Client
	m.bus.closeAll()
	return keepAria2, a2Client
}

func (m *Manager) bestEffortShutdownCleanup(ctx context.Context, wasStarted bool, keepAria2 bool, hasStartLock bool) {
	if wasStarted && m.store != nil {
		_ = m.flushHistory()
	}
	shutdownCtx := ctx
	var cancel context.CancelFunc
	if ctx.Err() != nil {
		shutdownCtx, cancel = context.WithTimeout(context.Background(), rpcOpTimeout)
		defer cancel()
	}
	if m.aria2 != nil && hasStartLock {
		if keepAria2 {
			if err := m.aria2.DetachAndWatch(); err != nil {
				_ = m.aria2.Shutdown(shutdownCtx)
			}
		} else {
			_ = m.aria2.Shutdown(shutdownCtx)
		}
	}
}
