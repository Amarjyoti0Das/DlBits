package app

import (
	"context"
	"fmt"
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
	rpcOpTimeout          = 10 * time.Second
	ytActionWaitTimeout   = 10 * time.Second
	maxLogTailLines       = 50
	aria2ListLimit        = 1000
	maxYtAutoRetries      = 3
)

type Manager struct {
	store       StorageBackend
	a2          Aria2Backend
	yt          YtDlpBackend
	sessionPath string

	mu                 sync.Mutex
	a2StartMu          sync.Mutex
	configMu           sync.Mutex
	saveMu             sync.Mutex
	cfg                core.Config
	savedCfg           core.Config
	overrides          core.Config
	health             core.EngineHealth
	connectedRPCURL    string
	aria2BinOK         bool
	a2Client           Aria2Client
	a2Stats            core.GlobalStats
	speeds             *speedSmoother
	reg                *jobRegistry
	metaGIDs           map[string]struct{}
	retrying           map[string]struct{}
	ytState            *ytdlpState
	subscribers        []chan struct{}
	historyLoadFailed  bool
	historySaveWarning bool
	historyDirty       bool
	historyGen         uint64
	lastProgressSave   time.Time
	started            bool
	stopped            bool
	startDone          chan struct{}

	loopCtx    context.Context
	loopCancel context.CancelFunc
	ytCtx      context.Context
	ytCancel   context.CancelFunc

	pollNudge   chan struct{}
	schedNudge  chan struct{}
	historyLoop *historyLoop
	wg          sync.WaitGroup
	probeWG     sync.WaitGroup
}

func NewManager(cfg core.Config, store StorageBackend, a2 Aria2Backend, yt YtDlpBackend, sessionPath string) *Manager {
	m := &Manager{
		store:       store,
		a2:          a2,
		yt:          yt,
		sessionPath: strings.TrimSpace(sessionPath),
		cfg:         cfg,
		savedCfg:    cfg,
		speeds:      newSpeedSmoother(),
		reg:         newJobRegistry(),
		metaGIDs:    make(map[string]struct{}),
		retrying:    make(map[string]struct{}),
		ytState:     newYtDlpState(),
		pollNudge:   make(chan struct{}, 1),
		schedNudge:  make(chan struct{}, 1),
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
	changed := m.health.HistoryWarning != msg || !m.historySaveWarning
	m.health.HistoryWarning = msg
	m.historySaveWarning = true
	m.mu.Unlock()
	if changed {
		m.notify()
	}
}

func (m *Manager) RefreshHealth() {
	m.mu.Lock()
	yt := m.yt
	m.mu.Unlock()
	if yt == nil {
		return
	}
	refreshed := yt.CheckHealth()
	m.mu.Lock()
	m.applyYtHealthLocked(refreshed)
	m.mu.Unlock()
	m.notify()
}

func (m *Manager) clearHistorySaveWarning() {
	m.mu.Lock()
	changed := m.historySaveWarning
	if changed {
		m.health.HistoryWarning = ""
		m.historySaveWarning = false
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
	m.saveMu.Lock()
	defer m.saveMu.Unlock()

	m.mu.Lock()
	if m.historyLoadFailed && !m.historyDirty {
		m.mu.Unlock()
		return nil
	}
	gen := m.historyGen
	items := m.reg.HistoryItems()
	m.mu.Unlock()

	if err := m.store.SaveHistory(items); err != nil {
		return err
	}

	m.mu.Lock()
	if m.historyGen == gen {
		m.historyDirty = false
	}
	m.mu.Unlock()
	return nil
}

func (m *Manager) scheduleSave() {
	m.mu.Lock()
	m.historyDirty = true
	m.historyGen++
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
	ch := make(chan struct{}, 1)
	m.mu.Lock()
	if m.stopped {
		close(ch)
		m.mu.Unlock()
		return ch
	}
	m.subscribers = append(m.subscribers, ch)
	m.mu.Unlock()
	return ch
}

func (m *Manager) Unsubscribe(target <-chan struct{}) {
	if target == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, ch := range m.subscribers {
		if ch == target {
			m.subscribers = append(m.subscribers[:i], m.subscribers[i+1:]...)
			close(ch)
			return
		}
	}
}

func (m *Manager) notify() {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, ch := range m.subscribers {
		nudge(ch)
	}
}

func (m *Manager) Snapshot() Snapshot {
	m.mu.Lock()
	defer m.mu.Unlock()

	return Snapshot{
		Downloads: m.reg.SnapshotDownloads(),
		Stats:     m.reg.ComputeStats(m.health.Aria2Available, m.a2Stats),
		Health:    m.health,
		Config:    m.cfg,
	}
}

func (m *Manager) HasActiveJobs() bool {
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, job := range m.reg.All() {
		if job.Engine == core.EngineYtDlp && hasStatus(job, core.StatusActive, core.StatusProbing) {
			return true
		}
		if job.Engine == core.EngineAria2 && !m.health.Aria2External && hasStatus(job, core.StatusActive) {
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
	if job.Engine == core.EngineAria2 && m.health.Aria2External {
		rpcURL := m.connectedRPCURL
		if rpcURL == "" {
			rpcURL = m.cfg.ExternalRPCURL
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

func (m *Manager) activeYtJobLocked(id string, runID uint64) (*core.Download, bool) {
	if !m.ytState.isCurrentRun(id, runID) {
		return nil, false
	}
	job, exists := m.reg.Get(id)
	if !exists {
		return nil, false
	}
	return job, true
}
