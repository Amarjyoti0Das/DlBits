package app

import (
	"context"
	"errors"
	"strings"
	"sync"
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
	m.ytCtx, m.ytCancel = context.WithCancel(context.WithoutCancel(ctx))
	loopCtx := m.loopCtx
	cfgCopy := m.cfg
	m.mu.Unlock()
	defer close(startDone)

	ytHealth := YtDlpHealth{
		Message:       "yt-dlp backend not configured",
		FFmpegMessage: "ffmpeg backend not configured",
	}
	if m.yt != nil {
		ytHealth = m.yt.CheckHealth()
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

	m.a2StartMu.Lock()
	a2Client, a2Health, a2Err, idleManaged := m.startInitialAria2(loopCtx, cfgCopy, isExternalCfg, hasOngoingA2)
	shouldSync, stopped := m.applyAria2StartResult(cfgCopy, isExternalCfg, a2Client, a2Health, a2Err, idleManaged)
	m.a2StartMu.Unlock()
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
	needsHistorySave := m.historyDirty
	m.wg.Add(3)
	m.mu.Unlock()

	go m.pollLoop(loopCtx)
	go m.saveLoop(loopCtx)
	go m.scheduleLoop(loopCtx)

	if needsHistorySave {
		m.scheduleSave()
	}
	m.triggerSchedule()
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

	m.historyLoadFailed = historyLoadFailed
	m.historySaveWarning = false
	m.historyDirty = false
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
		cp := cloneDownload(&item)
		cp.ExternalOnly = false
		cp.LogTail = sanitizeAndCapLog(cp.LogTail)
		switch cp.Engine {
		case core.EngineYtDlp:
			if cp.Status == core.StatusActive || cp.Status == core.StatusProbing {
				cp.Status = core.StatusPaused
				cp.DownloadSpeed = 0
				cp.ETA = 0
				cp.UpdatedAt = now
				m.historyDirty = true
				m.historyGen++
			}
			if cp.Status == core.StatusQueued {
				m.ytState.enqueue(cp.ID)
			}
		case core.EngineAria2:
			gid := aria2GID(&cp)
			if gid != "" {
				cp.ExternalID = gid
				m.reg.MarkSubmitted(gid)
			}
		}
		m.reg.Upsert(&cp)
	}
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
	ytCancel := m.ytCancel
	m.mu.Unlock()

	if loopCancel != nil {
		loopCancel()
	}
	loopsDone := make(chan struct{})
	go func() {
		if startDone != nil {
			<-startDone
		}
		m.wg.Wait()
		m.probeWG.Wait()
		close(loopsDone)
	}()
	if loopsErr := waitForContext(ctx, loopsDone); loopsErr != nil {
		if ytCancel != nil {
			ytCancel()
		}
		keepAria2, _ := m.finalizeShutdownState()
		locked := m.a2StartMu.TryLock()
		if locked {
			defer m.a2StartMu.Unlock()
		}
		m.bestEffortShutdownCleanup(ctx, wasStarted, keepAria2, locked)
		return loopsErr
	}

	m.mu.Lock()
	handles := m.ytState.snapshotHandles()
	m.mu.Unlock()

	var pauseWG sync.WaitGroup
	for _, ah := range handles {
		pauseWG.Add(1)
		go func(item activeYtHandle) {
			defer pauseWG.Done()
			_ = item.handle.Pause()
			_ = item.handle.Wait()
			m.mu.Lock()
			if job, ok := m.reg.Get(item.id); ok && job.Engine == core.EngineYtDlp {
				if job.Status == core.StatusActive || job.Status == core.StatusProbing || job.Status == core.StatusQueued {
					job.Status = core.StatusPaused
					job.DownloadSpeed = 0
					job.ETA = 0
					job.UpdatedAt = time.Now().UTC()
				}
			}
			m.ytState.clearRun(item.id)
			m.mu.Unlock()
		}(ah)
	}
	pauseDone := make(chan struct{})
	go func() {
		pauseWG.Wait()
		close(pauseDone)
	}()
	pauseErr := waitForContext(ctx, pauseDone)
	if ytCancel != nil {
		ytCancel()
	}

	m.a2StartMu.Lock()
	defer m.a2StartMu.Unlock()

	keepAria2, a2Client := m.finalizeShutdownState()

	if pauseErr != nil {
		m.bestEffortShutdownCleanup(ctx, wasStarted, keepAria2, true)
		return pauseErr
	}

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
		if m.a2 != nil {
			if err := m.a2.DetachAndWatch(); err != nil {
				errs = append(errs, err)
			}
		}
	} else if m.a2 != nil {
		if err := m.a2.Shutdown(ctx); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func (m *Manager) finalizeShutdownState() (bool, Aria2Client) {
	now := time.Now().UTC()
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ytState.cancelAllRetryTimers()
	for _, job := range m.reg.All() {
		if job.Engine == core.EngineYtDlp && (job.Status == core.StatusActive || job.Status == core.StatusProbing) {
			job.Status = core.StatusPaused
			job.DownloadSpeed = 0
			job.ETA = 0
			job.UpdatedAt = now
		}
	}
	keepAria2 := !m.health.Aria2External && m.a2Client != nil && m.hasDownloadingAria2Locked()
	a2Client := m.a2Client
	for _, ch := range m.subscribers {
		close(ch)
	}
	m.subscribers = nil
	return keepAria2, a2Client
}

func (m *Manager) bestEffortShutdownCleanup(ctx context.Context, wasStarted bool, keepAria2 bool, hasStartLock bool) {
	if wasStarted && m.store != nil {
		_ = m.flushHistory()
	}
	if m.a2 == nil || !hasStartLock {
		return
	}
	shutdownCtx := ctx
	var cancel context.CancelFunc
	if ctx.Err() != nil {
		shutdownCtx, cancel = context.WithTimeout(context.Background(), rpcOpTimeout)
		defer cancel()
	}
	if keepAria2 {
		if err := m.a2.DetachAndWatch(); err != nil {
			_ = m.a2.Shutdown(shutdownCtx)
		}
		return
	}
	_ = m.a2.Shutdown(shutdownCtx)
}
