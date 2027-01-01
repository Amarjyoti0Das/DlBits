package app

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	pollIntervalActive    = 500 * time.Millisecond
	pollIntervalIdle      = 1500 * time.Millisecond
	progressSaveInterval  = 2 * time.Second
	historySaveDebounce   = defaultHistoryDebounce
	historySaveMaxBackoff = defaultHistoryMaxBackoff
	rpcOpTimeout          = core.DefaultRPCTimeout
	aria2ListLimit        = 1000
)

type hookRunner struct {
	allowShellHooks bool
	sem             chan struct{}
	webhookClient   *http.Client
	pending         []pendingHook
}

type Manager struct {
	store       StorageBackend
	aria2       Aria2Backend
	ytDlp       YtDlpBackend
	sessionPath string

	mu              sync.Mutex
	aria2StartMu    sync.Mutex
	cfgSvc          ConfigService
	health          core.EngineHealth
	connectedRPCURL string
	aria2BinOK      bool
	aria2Client     Aria2Client
	aria2Stats      core.GlobalStats
	speeds          *speedSmoother
	reg             *jobRegistry
	metaGIDs        map[string]struct{}
	retrying        map[string]struct{}
	power           PowerService
	hookRun         hookRunner
	probeHTTPClient *http.Client
	probeHTTPProxy  string
	merges          map[string]*pendingMediaMerge
	hlsJobs         map[string]*pendingHLSConcat
	bus             *EventBus
	history         historyCoordinator
	started         bool
	stopped         bool
	startDone       chan struct{}

	loopCtx    context.Context
	loopCancel context.CancelFunc

	pollNudge   chan struct{}
	historyLoop *historyLoop
	wg          sync.WaitGroup
	probeWG     sync.WaitGroup
}

func NewManager(cfg core.Config, store StorageBackend, a2 Aria2Backend, yt YtDlpBackend, sessionPath string) *Manager {
	m := &Manager{
		store:       store,
		aria2:       a2,
		ytDlp:       yt,
		sessionPath: strings.TrimSpace(sessionPath),
		cfgSvc:      ConfigService{cfg: cfg, savedCfg: cfg},
		speeds:      newSpeedSmoother(),
		reg:         newJobRegistry(),
		metaGIDs:    make(map[string]struct{}),
		retrying:    make(map[string]struct{}),
		hookRun: hookRunner{
			sem: make(chan struct{}, maxConcurrentHooks),
		},
		merges:    make(map[string]*pendingMediaMerge),
		hlsJobs:   make(map[string]*pendingHLSConcat),
		bus:       newEventBus(defaultEventRingSize),
		pollNudge: make(chan struct{}, 1),
	}
	m.historyLoop = newHistoryLoop(historyLoopConfig{
		debounce:   historySaveDebounce,
		maxBackoff: historySaveMaxBackoff,
		flush:      m.flushHistory,
		onWarn:     m.setHistorySaveWarning,
		onClear:    m.clearHistorySaveWarning,
	})
	return m
}

func (m *Manager) saveLoop(ctx context.Context) {
	defer m.wg.Done()
	m.historyLoop.Run(ctx)
}

func (m *Manager) setHistorySaveWarning(err error) {
	msg := core.SanitizeText("history save failed: " + err.Error())
	m.mu.Lock()
	changed := m.health.HistoryWarning != msg || !m.history.saveWarning
	m.health.HistoryWarning = msg
	m.history.saveWarning = true
	m.mu.Unlock()
	if changed {
		m.notify()
	}
}

func (m *Manager) RefreshHealth() {
	m.mu.Lock()
	yt := m.ytDlp
	m.mu.Unlock()
	if yt == nil {
		return
	}
	refreshed := yt.CheckHealth()
	m.mu.Lock()
	m.applyYtDlpHealthLocked(refreshed)
	m.mu.Unlock()
	m.emitEvent(core.SSEEventSpecHealthUpdated, "", nil)
	m.notify()
}

func (m *Manager) UpdateYtDlp(ctx context.Context) (core.APIYtDlpUpdateResponse, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	m.mu.Lock()
	if m.health.YtDlpUpdating {
		m.mu.Unlock()
		return core.APIYtDlpUpdateResponse{
			Updated: false,
			Message: "yt-dlp update already in progress",
		}, nil
	}
	yt := m.ytDlp
	updater, hasUpdater := yt.(ytDlpUpdater)
	if !hasUpdater {
		m.mu.Unlock()
		return core.APIYtDlpUpdateResponse{
			Updated: false,
			Message: "yt-dlp updater not available",
		}, errYtDlpUnavailable
	}
	m.health.YtDlpUpdating = true
	m.mu.Unlock()
	m.emitEvent(core.SSEEventSpecHealthUpdated, "", nil)
	m.notify()

	updated, msg, err := updater.Update(ctx)

	var version string
	if yt != nil {
		refreshed := yt.CheckHealth()
		m.mu.Lock()
		m.applyYtDlpHealthLocked(refreshed)
		version = m.health.YtDlpMessage
		m.health.YtDlpUpdating = false
		lowerMsg := strings.ToLower(msg)
		if updated || strings.Contains(lowerMsg, "up to date") {
			m.health.YtDlpUpdateAvailable = false
			m.health.YtDlpLatestVersion = ""
		}
		m.mu.Unlock()
	} else {
		m.mu.Lock()
		m.health.YtDlpUpdating = false
		m.mu.Unlock()
	}
	m.emitEvent(core.SSEEventSpecHealthUpdated, "", nil)
	m.notify()

	return core.APIYtDlpUpdateResponse{
		Updated: updated,
		Message: core.SanitizeText(msg),
		Version: core.SanitizeText(version),
	}, err
}

func (m *Manager) runStartupYtDlpUpdateCheck(ctx context.Context) {
	if ctx.Err() != nil {
		return
	}
	m.mu.Lock()
	yt := m.ytDlp
	store := m.store
	available := m.health.YtDlpAvailable
	currentVer := m.health.YtDlpMessage
	m.mu.Unlock()
	if !available || yt == nil {
		return
	}
	updater, ok := yt.(ytDlpUpdater)
	if !ok {
		return
	}
	if marker, hasMarker := store.(ytDlpFirstUpdateMarker); hasMarker && !marker.YtDlpFirstUpdateDone() {
		_ = marker.MarkYtDlpFirstUpdateDone()
		_, _ = m.UpdateYtDlp(ctx)
		return
	}
	latestVer, err := updater.CheckLatestVersion(ctx)
	if err != nil || ctx.Err() != nil {
		return
	}
	if core.IsYtDlpVersionNewer(currentVer, latestVer) {
		m.mu.Lock()
		m.health.YtDlpUpdateAvailable = true
		m.health.YtDlpLatestVersion = latestVer
		m.mu.Unlock()
		m.emitEvent(core.SSEEventSpecHealthUpdated, "", nil)
		m.notify()
	}
}

func (m *Manager) clearHistorySaveWarning() {
	m.mu.Lock()
	changed := m.history.saveWarning
	if changed {
		m.health.HistoryWarning = ""
		m.history.saveWarning = false
	}
	m.mu.Unlock()
	if changed {
		m.notify()
	}
}

func (m *Manager) flushHistory() error {
	if m.store == nil {
		return nil
	}
	m.history.saveMu.Lock()
	defer m.history.saveMu.Unlock()

	m.mu.Lock()
	if m.history.loadFailed && !m.history.dirty {
		m.mu.Unlock()
		return nil
	}
	gen := m.history.gen
	inc, supportsInc := m.store.(IncrementalStorageBackend)
	if supportsInc {
		delta := m.reg.TakeDelta()
		if !delta.orderDirty && len(delta.upserts) == 0 && len(delta.deletes) == 0 {
			m.history.markCleanIfGen(gen)
			m.mu.Unlock()
			return nil
		}
		if !delta.orderDirty {
			m.mu.Unlock()
			handled, err := inc.SaveHistoryDelta(delta.upserts, delta.priorities, delta.deletes)
			if err != nil {
				m.mu.Lock()
				m.reg.RestoreDelta(delta)
				m.mu.Unlock()
				return err
			}
			if handled {
				m.mu.Lock()
				m.history.markCleanIfGen(gen)
				m.mu.Unlock()
				return nil
			}
			m.mu.Lock()
			m.reg.RestoreDelta(delta)
		}
	}
	items := m.reg.HistoryItems()
	m.mu.Unlock()

	if err := m.store.SaveHistory(items); err != nil {
		return err
	}

	m.mu.Lock()
	m.history.markCleanIfGen(gen)
	m.mu.Unlock()
	return nil
}

func (m *Manager) scheduleSave() {
	m.mu.Lock()
	m.history.markDirty()
	m.mu.Unlock()

	m.historyLoop.Nudge()
}

func nudge(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

func (m *Manager) Subscribe() <-chan struct{} {
	return m.bus.subscribe()
}

func (m *Manager) Unsubscribe(target <-chan struct{}) {
	m.bus.unsubscribe(target)
}

func (m *Manager) EventsSince(lastSeq uint64) ([]core.DomainEvent, uint64, bool) {
	if m.bus == nil {
		return nil, 0, true
	}
	return m.bus.since(lastSeq)
}

func (m *Manager) emitEvent(eventType, jobID string, payload any) {
	if m.bus == nil {
		return
	}
	m.bus.append(eventType, jobID, payload)
}

func (m *Manager) notify() {
	m.bus.notify()
}

func (m *Manager) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	return Snapshot{
		Downloads: m.snapshotDownloadsLocked(),
		Stats:     m.reg.ComputeStats(m.health.Aria2Available, m.aria2Stats),
		Health:    m.health,
		Config:    m.cfgSvc.Current(),
	}
}

func (m *Manager) ActiveMergeCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.merges)
}

func (m *Manager) HasActiveJobs() bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	if len(m.merges) > 0 || len(m.retrying) > 0 || len(m.hlsJobs) > 0 {
		return true
	}
	for _, job := range m.reg.All() {
		if job.Engine == core.EngineAria2 && m.health.Aria2External {
			continue
		}
		if job.IsMerging || hasStatus(job, core.StatusActive, core.StatusProbing) {
			return true
		}
	}
	return false
}

func (m *Manager) HasDownload(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, ok := m.reg.Get(id)
	return ok
}

func (m *Manager) GetDownload(id string) (core.Download, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	job, ok := m.reg.Get(id)
	if !ok {
		return core.Download{}, false
	}
	return m.downloadViewLocked(job), true
}

func (m *Manager) CanDeleteFiles(id string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	job, ok := m.reg.Get(id)
	if !ok {
		return false
	}
	return m.canDeleteFilesLocked(job)
}

func (m *Manager) CanDeleteFilesBatch(ids []string) map[string]bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		if job, ok := m.reg.Get(id); ok {
			out[id] = m.canDeleteFilesLocked(job)
		}
	}
	return out
}

func (m *Manager) canDeleteFilesLocked(job *core.Download) bool {
	if job.IsGroup {
		for _, child := range m.groupChildrenLocked(job.ID) {
			if !m.canDeleteFilesLocked(child) {
				return false
			}
		}
		return true
	}
	if job.Engine == core.EngineAria2 && m.health.Aria2External {
		rpcURL := m.connectedRPCURL
		if rpcURL == "" {
			rpcURL = m.cfgSvc.Current().ExternalRPCURL
		}
		if !core.IsLoopbackURL(rpcURL) {
			return false
		}
	}
	return true
}

func (m *Manager) hasDownloadingAria2Locked() bool {
	for _, job := range m.reg.All() {
		if job.Engine == core.EngineAria2 &&
			hasStatus(job, core.StatusActive, core.StatusQueued, core.StatusProbing) {
			return true
		}
	}
	return false
}

func (m *Manager) hasOngoingAria2Locked() bool {
	for _, job := range m.reg.All() {
		if job.Engine == core.EngineAria2 &&
			hasStatus(job, core.StatusActive, core.StatusQueued, core.StatusPaused, core.StatusProbing) {
			return true
		}
	}
	return false
}

func (m *Manager) lookupJobLocked(id string) (*core.Download, error) {
	if m.stopped {
		return nil, errManagerStopped
	}
	job, ok := m.reg.Get(id)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	return job, nil
}
