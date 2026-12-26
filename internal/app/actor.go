// Package app implements the single-owner actor orchestrator, global scheduler,
// delta event emission, desktop notifications, and post-download hooks.
package app

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/oklog/ulid/v2"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

const (
	progressFlushInterval = 2 * time.Second
	commandQueueSize      = 256
)

// ErrNotFound is returned when a requested job ID does not exist.
var ErrNotFound = errors.New("job not found")

// ErrStopped is returned when operations are sent to a shut-down orchestrator.
var ErrStopped = errors.New("orchestrator stopped")

// MediaProber probes format metadata for media URLs.
type MediaProber interface {
	Probe(ctx context.Context, rawURL string) (core.ProbeResult, error)
}

// HealthRefresher probes external engine health on demand.
type HealthRefresher interface {
	ProbeHealth(ctx context.Context) core.EngineStatus
	ProbeFFmpeg() core.EngineStatus
}

// Service is the facade consumed by the HTTP/SSE server and tests.
type Service interface {
	Snapshot() core.Snapshot
	Jobs() []core.Job
	Job(id string) (core.Job, bool)
	JobLogs(id string, sinceSeq uint64) ([]core.LogEntry, error)
	Add(req core.AddRequest) ([]core.Job, error)
	Pause(id string) error
	Resume(id string) error
	Cancel(id string) error
	Retry(id string) error
	RetryAll() (int, error)
	Delete(id string, deleteFiles bool) error
	Clear(scope string) (int, error)
	SetPriority(id string, delta int) error
	UpdateConfig(patch core.ConfigPatch) (core.Config, error)
	RefreshHealth() core.EngineHealth
	ProbeMedia(ctx context.Context, rawURL string) (core.ProbeResult, error)
	ProbeDirect(ctx context.Context, rawURL string) (core.DirectMetadata, error)
	Subscribe() <-chan DeltaEvent
	Unsubscribe(ch <-chan DeltaEvent)
	HasActiveJobs() bool
}

type actorCmd struct {
	run  func()
	done chan struct{}
}

// Actor owns all mutable job state on a single goroutine, eliminating lock-order deadlocks.
type Actor struct {
	store   *storage.Store
	db      *storage.DB
	engines map[core.Engine]engine.Engine
	prober  MediaProber
	healthR HealthRefresher
	limiter *engine.BandwidthLimiter
	notify  func(core.Job)
	hook    func(string, core.Job)

	cfg       core.Config
	health    core.EngineHealth
	jobs      map[string]core.Job
	logs      map[string]*LogRing
	dirtyIDs  map[string]struct{}
	seq       uint64
	entropy   *ulid.MonotonicEntropy
	entropyMu sync.Mutex

	subMu sync.Mutex
	subs  []chan DeltaEvent

	cmds      chan actorCmd
	stopCh    chan struct{}
	doneCh    chan struct{}
	startOnce sync.Once
	stopOnce  sync.Once
	runCtx    context.Context
	runCancel context.CancelFunc
	wg        sync.WaitGroup
}

// Options configures an Actor instance.
type Options struct {
	Config        core.Config
	Store         *storage.Store
	DB            *storage.DB
	Engines       []engine.Engine
	Prober        MediaProber
	HealthRefresh HealthRefresher
	DisableNotify bool
}

// NewActor constructs a new single-owner Actor orchestrator.
func NewActor(opts Options) *Actor {
	engMap := make(map[core.Engine]engine.Engine, len(opts.Engines))
	for _, e := range opts.Engines {
		if e != nil {
			engMap[e.Name()] = e
		}
	}
	bps, _ := core.ParseRateLimitBytes(opts.Config.General.GlobalDownloadLimit)
	a := &Actor{
		store:    opts.Store,
		db:       opts.DB,
		engines:  engMap,
		prober:   opts.Prober,
		healthR:  opts.HealthRefresh,
		limiter:  engine.NewBandwidthLimiter(bps),
		cfg:      opts.Config,
		jobs:     make(map[string]core.Job),
		logs:     make(map[string]*LogRing),
		dirtyIDs: make(map[string]struct{}),
		entropy:  ulid.Monotonic(rand.Reader, 0),
		cmds:     make(chan actorCmd, commandQueueSize),
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
		hook:     RunPostDownloadHook,
	}
	if !opts.DisableNotify {
		a.notify = SendDesktopNotification
	}
	a.health.Builtin = core.EngineStatus{Available: true, Message: "built-in segmented HTTP ready"}
	return a
}

// Start loads persisted jobs from SQLite, starts all engines, and launches the actor loop.
func (a *Actor) Start(ctx context.Context) error {
	var startErr error
	a.startOnce.Do(func() {
		a.runCtx, a.runCancel = context.WithCancel(ctx)
		if a.db != nil {
			loaded, err := a.db.LoadJobs(a.runCtx)
			if err != nil {
				a.health.StorageWarning = core.SanitizeText("load jobs: " + err.Error())
			} else {
				for _, j := range loaded {
					if j.Status == core.StatusActive || j.Status == core.StatusProbing {
						j.Status = core.StatusPaused
						j.Progress.DownloadSpeed = 0
						j.Progress.UploadSpeed = 0
						j.Progress.ETASeconds = 0
					}
					j.CanDeleteFiles = a.canDeleteFiles(j)
					a.jobs[j.ID] = j
				}
			}
			_, _ = a.db.PruneHistory(a.runCtx, a.cfg.General.MaxHistoryItems, a.cfg.General.HistoryRetentionDays, time.Now().UTC())
		}
		for name, eng := range a.engines {
			if err := eng.Start(a.runCtx, a.cfg); err != nil {
				startErr = nil
				a.setEngineHealth(name, core.EngineStatus{Available: false, Message: core.SanitizeText(err.Error())})
			} else {
				a.setEngineHealth(name, eng.Health(a.runCtx))
			}
		}
		if a.healthR != nil {
			a.health.FFmpeg = a.healthR.ProbeFFmpeg()
		}
		evCh := make(chan engine.Event, 512)
		for _, eng := range a.engines {
			e := eng
			a.wg.Add(1)
			go func() {
				defer a.wg.Done()
				for {
					select {
					case <-a.runCtx.Done():
						return
					case ev, ok := <-e.Events():
						if !ok {
							return
						}
						select {
						case evCh <- ev:
						case <-a.runCtx.Done():
							return
						}
					}
				}
			}()
		}
		go a.loop(evCh)
	})
	return startErr
}

// Shutdown gracefully stops all engines, flushes dirty jobs to SQLite, and halts the actor loop.
func (a *Actor) Shutdown(ctx context.Context) error {
	a.stopOnce.Do(func() {
		close(a.stopCh)
		if a.runCancel != nil {
			a.runCancel()
		}
	})
	select {
	case <-a.doneCh:
	case <-ctx.Done():
	}
	for _, eng := range a.engines {
		_ = eng.Shutdown(ctx)
	}
	a.wg.Wait()
	a.subMu.Lock()
	for _, ch := range a.subs {
		close(ch)
	}
	a.subs = nil
	a.subMu.Unlock()
	return nil
}

func (a *Actor) loop(evCh <-chan engine.Event) {
	defer close(a.doneCh)
	flushTicker := time.NewTicker(progressFlushInterval)
	defer flushTicker.Stop()

	for {
		select {
		case <-a.stopCh:
			a.flushDirty()
			return
		case cmd := <-a.cmds:
			cmd.run()
			close(cmd.done)
		case ev := <-evCh:
			a.handleEngineEvent(ev)
		case <-flushTicker.C:
			a.flushDirty()
		}
	}
}

func (a *Actor) call(fn func()) error {
	done := make(chan struct{})
	select {
	case <-a.stopCh:
		return ErrStopped
	case a.cmds <- actorCmd{run: fn, done: done}:
	}
	select {
	case <-done:
		return nil
	case <-a.doneCh:
		return ErrStopped
	}
}

func (a *Actor) nextID() string {
	a.entropyMu.Lock()
	defer a.entropyMu.Unlock()
	return ulid.MustNew(ulid.Timestamp(time.Now().UTC()), a.entropy).String()
}

func (a *Actor) publish(ev DeltaEvent) {
	a.seq++
	ev.Seq = a.seq
	a.subMu.Lock()
	for _, ch := range a.subs {
		select {
		case ch <- ev:
		default:
		}
	}
	a.subMu.Unlock()
}

func (a *Actor) markDirty(id string) {
	a.dirtyIDs[id] = struct{}{}
}

func (a *Actor) flushDirty() {
	if a.db == nil || len(a.dirtyIDs) == 0 {
		return
	}
	batch := make([]core.Job, 0, len(a.dirtyIDs))
	for id := range a.dirtyIDs {
		if j, ok := a.jobs[id]; ok {
			batch = append(batch, j)
		}
		delete(a.dirtyIDs, id)
	}
	if len(batch) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if err := a.db.UpsertJobs(ctx, batch); err != nil {
			a.health.StorageWarning = core.SanitizeText("db save failed: " + err.Error())
			h := a.health
			a.publish(DeltaEvent{Kind: DeltaHealthUpdated, Health: &h})
		}
		cancel()
	}
}

func (a *Actor) persistNow(j core.Job) {
	if a.db == nil || j.Spec.ExternalOnly {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	_ = a.db.UpsertJob(ctx, j)
	cancel()
}

func (a *Actor) handleEngineEvent(ev engine.Event) {
	switch ev.Kind {
	case engine.EventHealthChanged:
		if ev.Health != nil {
			a.setEngineHealth(ev.Engine, *ev.Health)
			h := a.health
			a.publish(DeltaEvent{Kind: DeltaHealthUpdated, Health: &h})
		}
		return
	case engine.EventRefChanged:
		j, ok := a.jobs[ev.JobID]
		if !ok {
			return
		}
		j.EngineRef = ev.NewRef
		j.UpdatedAt = time.Now().UTC()
		a.jobs[j.ID] = j
		a.persistNow(j)
		jc := cloneJob(j)
		a.publish(DeltaEvent{Kind: DeltaJobUpdated, JobID: j.ID, Job: &jc})
		return
	case engine.EventLog:
		if ev.JobID == "" || ev.LogLine == "" {
			return
		}
		ring, ok := a.logs[ev.JobID]
		if !ok {
			ring = NewLogRing(core.DefaultLogRingSize)
			a.logs[ev.JobID] = ring
		}
		a.seq++
		entry := makeLogEntry(a.seq, ev.LogLine, ev.Time)
		ring.Append(entry)
		evOut := DeltaEvent{Seq: entry.Seq, Kind: DeltaJobLog, JobID: ev.JobID, Log: &entry}
		a.subMu.Lock()
		for _, ch := range a.subs {
			select {
			case ch <- evOut:
			default:
			}
		}
		a.subMu.Unlock()
		return
	}

	j, ok := a.jobs[ev.JobID]
	if !ok {
		return
	}
	prevStatus := j.Status
	if ev.EngineRef != "" {
		j.EngineRef = ev.EngineRef
	}
	if ev.Title != "" {
		j.Title = core.SanitizeText(ev.Title)
	}
	if len(ev.Files) > 0 {
		j.Files = append([]string(nil), ev.Files...)
	}
	if ev.ResumeMeta != nil {
		j.ResumeMeta = *ev.ResumeMeta
	}
	if ev.Error != "" {
		j.ErrorMessage = core.SanitizeText(ev.Error)
	}
	if ev.Progress != nil {
		p := *ev.Progress
		if p.TotalBytes == 0 && j.Progress.TotalBytes > 0 {
			p.TotalBytes = j.Progress.TotalBytes
		}
		if p.CompletedBytes == 0 && j.Progress.CompletedBytes > 0 && ev.Status == core.StatusCompleted {
			p.CompletedBytes = p.TotalBytes
		}
		if p.PlaylistIndex == 0 {
			p.PlaylistIndex = j.Progress.PlaylistIndex
			p.PlaylistCount = j.Progress.PlaylistCount
		}
		if p.IsMerging {
			p.Progress = 100
		} else {
			p.Progress = core.ClampProgress(p.Progress)
		}
		j.Progress = p
	}
	if ev.Status != "" {
		j.Status = ev.Status
		if j.Status.IsTerminal() || j.Status == core.StatusPaused {
			j.Progress.DownloadSpeed = 0
			j.Progress.UploadSpeed = 0
			j.Progress.ETASeconds = 0
		}
	}
	j.UpdatedAt = time.Now().UTC()
	j.CanDeleteFiles = a.canDeleteFiles(j)
	a.jobs[j.ID] = j

	if j.Status != prevStatus {
		a.persistNow(j)
		if j.Status == core.StatusCompleted || j.Status == core.StatusFailed {
			if a.cfg.Notifications.DesktopEnabled && a.notify != nil {
				a.notify(cloneJob(j))
			}
			if j.Status == core.StatusCompleted && a.hook != nil && a.cfg.Notifications.PostDownloadHook != "" {
				a.hook(a.cfg.Notifications.PostDownloadHook, cloneJob(j))
			}
		}
		a.scheduleLocked()
	} else {
		a.markDirty(j.ID)
	}

	jc := cloneJob(j)
	a.publish(DeltaEvent{Kind: DeltaJobUpdated, JobID: j.ID, Job: &jc})
	st := computeStats(a.jobs)
	a.publish(DeltaEvent{Kind: DeltaStatsUpdated, Stats: &st})
}

func (a *Actor) scheduleLocked() {
	toStart := pickQueuedToStart(a.jobs, a.cfg.General.MaxConcurrentDownloads)
	for _, j := range toStart {
		eng := a.resolveEngine(j.Spec.Engine)
		if eng == nil {
			j.Status = core.StatusFailed
			j.ErrorMessage = fmt.Sprintf("engine %q unavailable", j.Spec.Engine)
			j.UpdatedAt = time.Now().UTC()
			a.jobs[j.ID] = j
			a.persistNow(j)
			jc := cloneJob(j)
			a.publish(DeltaEvent{Kind: DeltaJobUpdated, JobID: j.ID, Job: &jc})
			continue
		}
		j.Status = core.StatusActive
		j.ErrorMessage = ""
		j.UpdatedAt = time.Now().UTC()
		a.jobs[j.ID] = j
		jobCopy := cloneJob(j)
		go a.submitAsync(eng, jobCopy)
	}
}

func (a *Actor) submitAsync(eng engine.Engine, job core.Job) {
	ctx := a.runCtx
	if ctx == nil {
		ctx = context.Background()
	}
	var (
		ref string
		err error
	)
	if job.EngineRef != "" {
		ref, err = eng.Resume(ctx, job, a.limiter)
	} else {
		ref, err = eng.Submit(ctx, job, a.limiter)
	}
	_ = a.call(func() {
		cur, ok := a.jobs[job.ID]
		if !ok {
			return
		}
		if err != nil {
			cur.Status = core.StatusFailed
			cur.ErrorMessage = core.SanitizeText(err.Error())
			cur.UpdatedAt = time.Now().UTC()
			a.jobs[cur.ID] = cur
			a.persistNow(cur)
			jc := cloneJob(cur)
			a.publish(DeltaEvent{Kind: DeltaJobUpdated, JobID: cur.ID, Job: &jc})
			a.scheduleLocked()
			return
		}
		if ref != "" && cur.EngineRef == "" {
			cur.EngineRef = ref
			cur.UpdatedAt = time.Now().UTC()
			a.jobs[cur.ID] = cur
			a.persistNow(cur)
		}
	})
}

func (a *Actor) resolveEngine(name core.Engine) engine.Engine {
	if eng, ok := a.engines[name]; ok {
		return eng
	}
	if name == core.EngineAria2 {
		if b, ok := a.engines[core.EngineBuiltin]; ok {
			return b
		}
	}
	return nil
}

func (a *Actor) setEngineHealth(name core.Engine, st core.EngineStatus) {
	switch name {
	case core.EngineAria2:
		a.health.Aria2 = st
	case core.EngineBuiltin:
		a.health.Builtin = st
	case core.EngineYtDlp:
		a.health.YtDlp = st
	}
}

func (a *Actor) canDeleteFiles(j core.Job) bool {
	if j.Spec.Engine == core.EngineAria2 && a.health.Aria2.External {
		if !core.IsLoopbackURL(a.cfg.Aria2.ExternalRPCURL) {
			return false
		}
	}
	return true
}

func (a *Actor) snapshotLocked() core.Snapshot {
	list := make([]core.Job, 0, len(a.jobs))
	for _, j := range a.jobs {
		list = append(list, cloneJob(j))
	}
	sortJobs(list)
	masked, _ := a.cfg.MaskSecrets()
	return core.Snapshot{
		Seq:    a.seq,
		Jobs:   list,
		Stats:  computeStats(a.jobs),
		Health: a.health,
		Config: masked,
	}
}

func sortJobs(list []core.Job) {
	sort.Slice(list, func(i, j int) bool {
		if list[i].Priority != list[j].Priority {
			return list[i].Priority > list[j].Priority
		}
		if !list[i].AddedAt.Equal(list[j].AddedAt) {
			return list[i].AddedAt.Before(list[j].AddedAt)
		}
		return list[i].ID < list[j].ID
	})
}

func cloneJob(j core.Job) core.Job {
	if len(j.Files) > 0 {
		j.Files = append([]string(nil), j.Files...)
	}
	if len(j.Progress.Subfiles) > 0 {
		j.Progress.Subfiles = append([]core.Subfile(nil), j.Progress.Subfiles...)
	}
	if j.Progress.MergeProgress != nil {
		v := *j.Progress.MergeProgress
		j.Progress.MergeProgress = &v
	}
	if len(j.ResumeMeta.Segments) > 0 {
		j.ResumeMeta.Segments = append([]core.SegmentState(nil), j.ResumeMeta.Segments...)
	}
	return j
}

// Snapshot returns a complete point-in-time snapshot of daemon state.
func (a *Actor) Snapshot() core.Snapshot {
	var snap core.Snapshot
	_ = a.call(func() { snap = a.snapshotLocked() })
	return snap
}

// Jobs returns all jobs ordered by priority and added time.
func (a *Actor) Jobs() []core.Job {
	return a.Snapshot().Jobs
}

// Job returns a single job by immutable ULID.
func (a *Actor) Job(id string) (core.Job, bool) {
	var (
		out core.Job
		ok  bool
	)
	_ = a.call(func() {
		j, exists := a.jobs[id]
		if exists {
			out = cloneJob(j)
			ok = true
		}
	})
	return out, ok
}

// JobLogs returns buffered log entries for id with Seq > sinceSeq.
func (a *Actor) JobLogs(id string, sinceSeq uint64) ([]core.LogEntry, error) {
	var (
		out []core.LogEntry
		err error
	)
	if cErr := a.call(func() {
		if _, ok := a.jobs[id]; !ok {
			err = fmt.Errorf("%w: %s", ErrNotFound, id)
			return
		}
		out = a.logs[id].Since(sinceSeq)
	}); cErr != nil {
		return nil, cErr
	}
	return out, err
}

// Add enqueues one or more URLs, magnets, torrent/metalink files, or batch .txt files.
func (a *Actor) Add(req core.AddRequest) ([]core.Job, error) {
	rawItems := core.ParseBatchLines(req.Input)
	if len(rawItems) == 0 {
		return nil, errors.New("source cannot be empty")
	}
	var expanded []string
	for _, item := range rawItems {
		kind, _, err := core.ClassifySource(item, req.Engine)
		if err != nil {
			return nil, err
		}
		if kind == core.SourceBatchFile {
			if req.DisallowLocalPaths {
				return nil, errors.New("local batch files are forbidden for non-loopback requests")
			}
			data, rErr := os.ReadFile(item)
			if rErr != nil {
				return nil, fmt.Errorf("read batch file %q: %w", item, rErr)
			}
			expanded = append(expanded, core.ParseBatchLines(string(data))...)
		} else {
			expanded = append(expanded, item)
		}
	}
	if len(expanded) == 0 {
		return nil, errors.New("no valid sources found")
	}

	var (
		created []core.Job
		addErr  error
	)
	if err := a.call(func() {
		dir := strings.TrimSpace(req.Dir)
		if dir == "" {
			dir = a.cfg.General.DownloadDir
		}
		now := time.Now().UTC()
		for _, src := range expanded {
			kind, eng, err := core.ClassifySource(src, req.Engine)
			if err != nil {
				addErr = err
				continue
			}
			if req.DisallowLocalPaths && (kind == core.SourceTorrentFile || kind == core.SourceMetalinkFile) &&
				!strings.HasPrefix(strings.ToLower(src), "http://") && !strings.HasPrefix(strings.ToLower(src), "https://") {
				addErr = errors.New("local torrent/metalink paths are forbidden for non-loopback requests")
				continue
			}
			if eng == core.EngineAria2 && !a.health.Aria2.Available && kind == core.SourceHTTP {
				eng = core.EngineBuiltin
			}
			media := core.MediaOptionsFromConfig(a.cfg)
			if req.Media.Preset != "" {
				media.Preset = req.Media.Preset
			}
			if req.Media.FormatID != "" {
				media.FormatID = req.Media.FormatID
			}
			if req.Media.AudioFormat != "" {
				media.AudioFormat = core.NormalizeAudioFormat(req.Media.AudioFormat)
			}
			if req.Media.CookiesFile != "" {
				media.CookiesFile = strings.TrimSpace(req.Media.CookiesFile)
			}
			if req.UseAria2Set != nil {
				media.UseAria2Downloader = *req.UseAria2Set
			}
			if req.SubtitlesSet != nil {
				media.Subtitles = *req.SubtitlesSet
			}
			if req.PlaylistSet != nil {
				media.Playlist = *req.PlaylistSet
			}
			title := strings.TrimSpace(req.OutputName)
			if title == "" {
				if kind == core.SourceMagnet {
					title = core.MagnetDisplayName(src)
				} else {
					title = core.FileNameFromURL(src)
				}
			}
			if title == "" {
				title = filepath.Base(src)
			}
			job := core.Job{
				ID:        a.nextID(),
				Status:    core.StatusQueued,
				Title:     core.SanitizeText(title),
				AddedAt:   now,
				UpdatedAt: now,
				Spec: core.JobSpec{
					Source:     src,
					SourceKind: kind,
					Engine:     eng,
					Dir:        dir,
					OwnsDir:    false,
					OutputName: strings.TrimSpace(req.OutputName),
					Category:   strings.TrimSpace(req.Category),
					Media:      media,
				},
			}
			job.CanDeleteFiles = a.canDeleteFiles(job)
			a.jobs[job.ID] = job
			a.persistNow(job)
			jc := cloneJob(job)
			created = append(created, jc)
			a.publish(DeltaEvent{Kind: DeltaJobAdded, JobID: job.ID, Job: &jc})
		}
		a.scheduleLocked()
		st := computeStats(a.jobs)
		a.publish(DeltaEvent{Kind: DeltaStatsUpdated, Stats: &st})
	}); err != nil {
		return nil, err
	}
	return created, addErr
}

// Pause pauses a running or queued job.
func (a *Actor) Pause(id string) error {
	var (
		err    error
		target core.Job
		eng    engine.Engine
	)
	if cErr := a.call(func() {
		j, ok := a.jobs[id]
		if !ok {
			err = fmt.Errorf("%w: %s", ErrNotFound, id)
			return
		}
		if j.Status == core.StatusQueued {
			j.Status = core.StatusPaused
			j.UpdatedAt = time.Now().UTC()
			a.jobs[id] = j
			a.persistNow(j)
			jc := cloneJob(j)
			a.publish(DeltaEvent{Kind: DeltaJobUpdated, JobID: id, Job: &jc})
			return
		}
		if j.Status == core.StatusActive || j.Status == core.StatusProbing {
			target = cloneJob(j)
			eng = a.resolveEngine(j.Spec.Engine)
		}
	}); cErr != nil {
		return cErr
	}
	if err != nil {
		return err
	}
	if eng != nil {
		return eng.Pause(a.runCtx, target)
	}
	return nil
}

// Resume moves a paused job back to queued and triggers scheduling.
func (a *Actor) Resume(id string) error {
	var err error
	if cErr := a.call(func() {
		j, ok := a.jobs[id]
		if !ok {
			err = fmt.Errorf("%w: %s", ErrNotFound, id)
			return
		}
		if j.Status == core.StatusPaused {
			j.Status = core.StatusQueued
			j.ErrorMessage = ""
			j.UpdatedAt = time.Now().UTC()
			a.jobs[id] = j
			a.persistNow(j)
			jc := cloneJob(j)
			a.publish(DeltaEvent{Kind: DeltaJobUpdated, JobID: id, Job: &jc})
			a.scheduleLocked()
		}
	}); cErr != nil {
		return cErr
	}
	return err
}

// Cancel terminates a running job or marks a queued/paused job canceled.
func (a *Actor) Cancel(id string) error {
	var (
		err    error
		target core.Job
		eng    engine.Engine
	)
	if cErr := a.call(func() {
		j, ok := a.jobs[id]
		if !ok {
			err = fmt.Errorf("%w: %s", ErrNotFound, id)
			return
		}
		if j.Status == core.StatusActive || j.Status == core.StatusProbing {
			target = cloneJob(j)
			eng = a.resolveEngine(j.Spec.Engine)
		}
		j.Status = core.StatusCanceled
		j.Progress.DownloadSpeed = 0
		j.Progress.UploadSpeed = 0
		j.Progress.ETASeconds = 0
		j.UpdatedAt = time.Now().UTC()
		a.jobs[id] = j
		a.persistNow(j)
		jc := cloneJob(j)
		a.publish(DeltaEvent{Kind: DeltaJobUpdated, JobID: id, Job: &jc})
		a.scheduleLocked()
	}); cErr != nil {
		return cErr
	}
	if err != nil {
		return err
	}
	if eng != nil {
		return eng.Cancel(a.runCtx, target)
	}
	return nil
}

// Retry resets a failed or canceled job in place (preserving its immutable ULID).
func (a *Actor) Retry(id string) error {
	var err error
	if cErr := a.call(func() {
		j, ok := a.jobs[id]
		if !ok {
			err = fmt.Errorf("%w: %s", ErrNotFound, id)
			return
		}
		if !j.Status.IsTerminal() || j.Status == core.StatusCompleted {
			return
		}
		j.EngineRef = ""
		j.Status = core.StatusQueued
		j.ErrorMessage = ""
		j.Files = nil
		j.Progress = core.JobProgress{}
		j.UpdatedAt = time.Now().UTC()
		a.jobs[id] = j
		a.persistNow(j)
		jc := cloneJob(j)
		a.publish(DeltaEvent{Kind: DeltaJobUpdated, JobID: id, Job: &jc})
		a.scheduleLocked()
	}); cErr != nil {
		return cErr
	}
	return err
}

// RetryAll re-queues all failed and canceled jobs.
func (a *Actor) RetryAll() (int, error) {
	var count int
	err := a.call(func() {
		now := time.Now().UTC()
		for id, j := range a.jobs {
			if j.Status == core.StatusFailed || j.Status == core.StatusCanceled {
				j.EngineRef = ""
				j.Status = core.StatusQueued
				j.ErrorMessage = ""
				j.Files = nil
				j.Progress = core.JobProgress{}
				j.UpdatedAt = now
				a.jobs[id] = j
				a.persistNow(j)
				jc := cloneJob(j)
				a.publish(DeltaEvent{Kind: DeltaJobUpdated, JobID: id, Job: &jc})
				count++
			}
		}
		a.scheduleLocked()
	})
	return count, err
}

// Delete removes a job and optionally deletes its tracked files (honoring OwnsDir).
func (a *Actor) Delete(id string, deleteFiles bool) error {
	var (
		err    error
		target core.Job
		eng    engine.Engine
	)
	if cErr := a.call(func() {
		j, ok := a.jobs[id]
		if !ok {
			err = fmt.Errorf("%w: %s", ErrNotFound, id)
			return
		}
		if deleteFiles && !a.canDeleteFiles(j) {
			err = errors.New("deleting local files is forbidden for non-loopback external RPC jobs")
			return
		}
		target = cloneJob(j)
		if j.Status == core.StatusActive || j.Status == core.StatusProbing {
			eng = a.resolveEngine(j.Spec.Engine)
		}
		delete(a.jobs, id)
		delete(a.logs, id)
		delete(a.dirtyIDs, id)
		if a.db != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_ = a.db.DeleteJob(ctx, id)
			cancel()
		}
		a.publish(DeltaEvent{Kind: DeltaJobRemoved, JobID: id})
		st := computeStats(a.jobs)
		a.publish(DeltaEvent{Kind: DeltaStatsUpdated, Stats: &st})
		a.scheduleLocked()
	}); cErr != nil {
		return cErr
	}
	if err != nil {
		return err
	}
	if eng != nil {
		_ = eng.Cancel(a.runCtx, target)
	}
	if deleteFiles && a.store != nil {
		files := append([]string(nil), target.Files...)
		if target.ResumeMeta.TempPath != "" {
			files = append(files, target.ResumeMeta.TempPath)
		}
		if len(files) > 0 || target.Spec.OwnsDir {
			return a.store.DeleteJobFiles(target.Spec.Dir, target.Spec.OwnsDir, files)
		}
	}
	return nil
}

// Clear removes finished jobs matching scope ("completed", "failed", or "all").
func (a *Actor) Clear(scope string) (int, error) {
	var count int
	err := a.call(func() {
		for id, j := range a.jobs {
			match := false
			switch strings.ToLower(strings.TrimSpace(scope)) {
			case "completed":
				match = j.Status == core.StatusCompleted
			case "failed":
				match = j.Status == core.StatusFailed || j.Status == core.StatusCanceled
			case "all", "":
				match = j.Status.IsTerminal()
			}
			if !match {
				continue
			}
			delete(a.jobs, id)
			delete(a.logs, id)
			delete(a.dirtyIDs, id)
			if a.db != nil {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				_ = a.db.DeleteJob(ctx, id)
				cancel()
			}
			a.publish(DeltaEvent{Kind: DeltaJobRemoved, JobID: id})
			count++
		}
		if count > 0 {
			st := computeStats(a.jobs)
			a.publish(DeltaEvent{Kind: DeltaStatsUpdated, Stats: &st})
		}
	})
	return count, err
}

// SetPriority adjusts a job's queue priority by delta.
func (a *Actor) SetPriority(id string, delta int) error {
	var err error
	if cErr := a.call(func() {
		j, ok := a.jobs[id]
		if !ok {
			err = fmt.Errorf("%w: %s", ErrNotFound, id)
			return
		}
		j.Priority += delta
		j.UpdatedAt = time.Now().UTC()
		a.jobs[id] = j
		a.persistNow(j)
		jc := cloneJob(j)
		a.publish(DeltaEvent{Kind: DeltaJobUpdated, JobID: id, Job: &jc})
	}); cErr != nil {
		return cErr
	}
	return err
}

// UpdateConfig validates, persists, and live-applies a partial ConfigPatch.
func (a *Actor) UpdateConfig(patch core.ConfigPatch) (core.Config, error) {
	var (
		out core.Config
		err error
	)
	if cErr := a.call(func() {
		next := core.ApplyConfigPatch(a.cfg, patch)
		next = core.NormalizeConfig(next, a.cfg.General.DownloadDir)
		if vErr := core.ValidateConfig(next); vErr != nil {
			err = vErr
			return
		}
		if a.store != nil {
			if sErr := a.store.SaveConfig(next); sErr != nil {
				err = sErr
				return
			}
		}
		a.cfg = next
		bps, _ := core.ParseRateLimitBytes(next.General.GlobalDownloadLimit)
		a.limiter.SetLimit(bps)
		for _, eng := range a.engines {
			_ = eng.ApplyConfig(a.runCtx, next)
		}
		a.scheduleLocked()
		masked, _ := next.MaskSecrets()
		out = masked
		a.publish(DeltaEvent{Kind: DeltaConfigUpdated, Config: &masked})
	}); cErr != nil {
		return core.Config{}, cErr
	}
	return out, err
}

// RefreshHealth re-probes yt-dlp and ffmpeg availability on demand.
func (a *Actor) RefreshHealth() core.EngineHealth {
	var h core.EngineHealth
	_ = a.call(func() {
		if a.healthR != nil {
			a.health.YtDlp = a.healthR.ProbeHealth(a.runCtx)
			a.health.FFmpeg = a.healthR.ProbeFFmpeg()
		}
		h = a.health
		a.publish(DeltaEvent{Kind: DeltaHealthUpdated, Health: &h})
	})
	return h
}

// ProbeMedia probes available formats for a media URL via yt-dlp.
func (a *Actor) ProbeMedia(ctx context.Context, rawURL string) (core.ProbeResult, error) {
	if a.prober == nil {
		return core.ProbeResult{}, errors.New("yt-dlp prober unavailable")
	}
	return a.prober.Probe(ctx, rawURL)
}

// ProbeDirect fetches filename and content length for HTTP/magnet/torrent sources.
func (a *Actor) ProbeDirect(ctx context.Context, rawURL string) (core.DirectMetadata, error) {
	kind, _, err := core.ClassifySource(rawURL, core.EngineAuto)
	if err != nil {
		return core.DirectMetadata{}, err
	}
	if kind == core.SourceMagnet {
		return core.DirectMetadata{FileName: core.MagnetDisplayName(rawURL)}, nil
	}
	if kind == core.SourceTorrentFile && !strings.HasPrefix(strings.ToLower(rawURL), "http") {
		data, rErr := storage.ReadBoundedFile(rawURL, 16<<20, "torrent")
		if rErr != nil {
			return core.DirectMetadata{}, rErr
		}
		meta, pErr := core.ParseTorrentMeta(data)
		if pErr != nil {
			return core.DirectMetadata{}, pErr
		}
		return core.DirectMetadata{FileName: meta.Name, Size: meta.TotalLength}, nil
	}
	pCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(pCtx, http.MethodHead, rawURL, nil)
	if err != nil {
		return core.DirectMetadata{}, err
	}
	cli := &http.Client{Timeout: 5 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return core.DirectMetadata{FileName: core.FileNameFromURL(rawURL)}, nil
	}
	_ = resp.Body.Close()
	meta := core.DirectMetadata{FileName: core.FileNameFromURL(rawURL)}
	if cl := resp.Header.Get("Content-Length"); cl != "" {
		if n, parseErr := strconv.ParseInt(cl, 10, 64); parseErr == nil && n > 0 {
			meta.Size = n
		}
	}
	return meta, nil
}

// Subscribe registers a non-blocking delta event channel.
func (a *Actor) Subscribe() <-chan DeltaEvent {
	ch := make(chan DeltaEvent, 64)
	a.subMu.Lock()
	a.subs = append(a.subs, ch)
	a.subMu.Unlock()
	return ch
}

// Unsubscribe removes a delta event channel.
func (a *Actor) Unsubscribe(target <-chan DeltaEvent) {
	a.subMu.Lock()
	defer a.subMu.Unlock()
	for i, ch := range a.subs {
		if ch == target {
			a.subs = append(a.subs[:i], a.subs[i+1:]...)
			close(ch)
			return
		}
	}
}

// HasActiveJobs reports whether any job is currently active, probing, or queued.
func (a *Actor) HasActiveJobs() bool {
	var active bool
	_ = a.call(func() {
		for _, j := range a.jobs {
			if j.Status == core.StatusActive || j.Status == core.StatusProbing || j.Status == core.StatusQueued {
				active = true
				return
			}
		}
	})
	return active
}
