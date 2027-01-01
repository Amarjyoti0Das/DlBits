package app_test

import (
	"context"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
)

type fakeStore struct {
	mu               sync.Mutex
	history          []core.Download
	loadHistoryErr   error
	saveHistoryErr   error
	saveHistoryCalls [][]core.Download
	savedConfigs     []core.Config
	ensureCalls      int
	deletedCalls     []deleteCall
	deleteErr        error
}

type deleteCall struct {
	dir   string
	files []string
}

func (s *fakeStore) LoadHistory() ([]core.Download, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.loadHistoryErr != nil {
		return nil, s.loadHistoryErr
	}
	out := make([]core.Download, len(s.history))
	for i, d := range s.history {
		out[i] = cloneDL(d)
	}
	return out, nil
}

func (s *fakeStore) SaveHistory(items []core.Download) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saveHistoryErr != nil {
		return s.saveHistoryErr
	}
	cp := make([]core.Download, len(items))
	for i, d := range items {
		cp[i] = cloneDL(d)
	}
	s.saveHistoryCalls = append(s.saveHistoryCalls, cp)
	s.history = cp
	return nil
}

func (s *fakeStore) SaveConfig(cfg core.Config) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.savedConfigs = append(s.savedConfigs, cfg)
	return nil
}

func (s *fakeStore) EnsureSessionFile() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ensureCalls++
	return nil
}

func (s *fakeStore) DeleteJobFiles(dir string, files []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deletedCalls = append(s.deletedCalls, deleteCall{
		dir:   dir,
		files: append([]string(nil), files...),
	})
	return s.deleteErr
}

func (s *fakeStore) lastSavedHistory() ([]core.Download, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.saveHistoryCalls) == 0 {
		return nil, false
	}
	last := s.saveHistoryCalls[len(s.saveHistoryCalls)-1]
	cp := make([]core.Download, len(last))
	for i, d := range last {
		cp[i] = cloneDL(d)
	}
	return cp, true
}

func (s *fakeStore) deleteCallCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.deletedCalls)
}

func (s *fakeStore) savedConfigCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.savedConfigs)
}

func (s *fakeStore) saveHistoryCallCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.saveHistoryCalls)
}

type fakeAria2Client struct {
	mu                sync.Mutex
	nextGID           int
	active            []core.Download
	waiting           []core.Download
	stopped           []core.Download
	tellErr           error
	globalStat        core.GlobalStats
	addedURIs         []string
	addedOuts         []string
	addedTorrents     []string
	addedTorrentOpts  []map[string]string
	addedMetalinks    []string
	pausedGIDs        []string
	unpausedGIDs      []string
	forceRemovedGIDs  []string
	removedResultGIDs []string
	positionChanges   []positionChange
	changeGlobalCalls int
	tellActiveCalls   int
	saveSessionCalls  int
	changeGlobalOpts  map[string]string
}

type positionChange struct {
	gid string
	pos int
	how string
}

func (c *fakeAria2Client) allocGIDLocked() string {
	c.nextGID++
	return fmt.Sprintf("gid-%d", c.nextGID)
}

func (c *fakeAria2Client) AddURI(ctx context.Context, uri string, opts map[string]string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	gid := c.allocGIDLocked()
	c.addedURIs = append(c.addedURIs, uri)
	c.addedOuts = append(c.addedOuts, opts["out"])
	dir := ""
	if v, ok := opts["dir"]; ok {
		dir = v
	}
	c.waiting = append(c.waiting, core.Download{
		ID:         "aria2:" + gid,
		ExternalID: gid,
		Source:     uri,
		SourceKind: core.SourceHTTP,
		Engine:     core.EngineAria2,
		Title:      uri,
		Dir:        dir,
		Status:     core.StatusQueued,
	})
	return gid, nil
}

func (c *fakeAria2Client) AddTorrent(ctx context.Context, torrentPath string, opts map[string]string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	gid := c.allocGIDLocked()
	c.addedTorrents = append(c.addedTorrents, torrentPath)
	dir := ""
	if v, ok := opts["dir"]; ok {
		dir = v
	}
	c.waiting = append(c.waiting, core.Download{
		ID:         "aria2:" + gid,
		ExternalID: gid,
		Source:     torrentPath,
		SourceKind: core.SourceTorrentFile,
		Engine:     core.EngineAria2,
		Title:      filepath.Base(torrentPath),
		Dir:        dir,
		Status:     core.StatusQueued,
	})
	return gid, nil
}

func (c *fakeAria2Client) AddTorrentData(ctx context.Context, data []byte, opts map[string]string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	gid := c.allocGIDLocked()
	c.addedTorrents = append(c.addedTorrents, fmt.Sprintf("data:%d", len(data)))
	copiedOpts := make(map[string]string, len(opts))
	for k, v := range opts {
		copiedOpts[k] = v
	}
	c.addedTorrentOpts = append(c.addedTorrentOpts, copiedOpts)
	dir := ""
	if v, ok := opts["dir"]; ok {
		dir = v
	}
	meta, _ := core.ParseTorrentMeta(data)
	title := meta.Name
	if title == "" {
		title = gid
	}
	c.waiting = append(c.waiting, core.Download{
		ID:         "aria2:" + gid,
		ExternalID: gid,
		Source:     title,
		SourceKind: core.SourceTorrentFile,
		Engine:     core.EngineAria2,
		Title:      title,
		Dir:        dir,
		TotalBytes: meta.TotalLength,
		Status:     core.StatusQueued,
	})
	return gid, nil
}

func (c *fakeAria2Client) AddMetalink(ctx context.Context, metalinkPath string, opts map[string]string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	gid := c.allocGIDLocked()
	c.addedMetalinks = append(c.addedMetalinks, metalinkPath)
	dir := ""
	if v, ok := opts["dir"]; ok {
		dir = v
	}
	c.waiting = append(c.waiting, core.Download{
		ID:         "aria2:" + gid,
		ExternalID: gid,
		Source:     metalinkPath,
		SourceKind: core.SourceMetalinkFile,
		Engine:     core.EngineAria2,
		Title:      filepath.Base(metalinkPath),
		Dir:        dir,
		Status:     core.StatusQueued,
	})
	return gid, nil
}

func (c *fakeAria2Client) TellActive(ctx context.Context) ([]core.Download, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.tellActiveCalls++
	if c.tellErr != nil {
		return nil, c.tellErr
	}
	return cloneDLs(c.active), nil
}

func (c *fakeAria2Client) TellWaiting(ctx context.Context, offset, num int) ([]core.Download, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.tellErr != nil {
		return nil, c.tellErr
	}
	return cloneDLs(c.waiting), nil
}

func (c *fakeAria2Client) TellStopped(ctx context.Context, offset, num int) ([]core.Download, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.tellErr != nil {
		return nil, c.tellErr
	}
	return cloneDLs(c.stopped), nil
}

func (c *fakeAria2Client) Pause(ctx context.Context, gid string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.pausedGIDs = append(c.pausedGIDs, gid)
	for i := range c.active {
		if c.active[i].ExternalID == gid {
			item := c.active[i]
			item.Status = core.StatusPaused
			item.DownloadSpeed = 0
			c.active = append(c.active[:i], c.active[i+1:]...)
			c.waiting = append(c.waiting, item)
			return nil
		}
	}
	return nil
}

func (c *fakeAria2Client) Unpause(ctx context.Context, gid string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.unpausedGIDs = append(c.unpausedGIDs, gid)
	for i := range c.waiting {
		if c.waiting[i].ExternalID == gid {
			item := c.waiting[i]
			item.Status = core.StatusActive
			c.waiting = append(c.waiting[:i], c.waiting[i+1:]...)
			c.active = append(c.active, item)
			return nil
		}
	}
	return nil
}

func (c *fakeAria2Client) ForceRemove(ctx context.Context, gid string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.forceRemovedGIDs = append(c.forceRemovedGIDs, gid)
	c.active = removeByGID(c.active, gid)
	c.waiting = removeByGID(c.waiting, gid)
	return nil
}

func (c *fakeAria2Client) RemoveDownloadResult(ctx context.Context, gid string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.removedResultGIDs = append(c.removedResultGIDs, gid)
	c.stopped = removeByGID(c.stopped, gid)
	return nil
}

func (c *fakeAria2Client) ChangePosition(ctx context.Context, gid string, pos int, how string) (int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.positionChanges = append(c.positionChanges, positionChange{gid: gid, pos: pos, how: how})
	return 0, nil
}

func (c *fakeAria2Client) ChangeGlobalOption(ctx context.Context, opts map[string]string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.changeGlobalCalls++
	cp := make(map[string]string, len(opts))
	for k, v := range opts {
		cp[k] = v
	}
	c.changeGlobalOpts = cp
	return nil
}

func (c *fakeAria2Client) GetGlobalStat(ctx context.Context) (core.GlobalStats, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.globalStat, nil
}

func (c *fakeAria2Client) SaveSession(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.saveSessionCalls++
	return nil
}

func removeByGID(items []core.Download, gid string) []core.Download {
	out := make([]core.Download, 0, len(items))
	for _, item := range items {
		if item.ExternalID != gid {
			out = append(out, item)
		}
	}
	return out
}

type fakeAria2Backend struct {
	mu               sync.Mutex
	client           app.Aria2Client
	health           core.EngineHealth
	startErr         error
	startFn          func(ctx context.Context, cfg core.Config, sessionPath string) (app.Aria2Client, core.EngineHealth, error)
	external         bool
	observedExternal bool
	startCalls       int
	shutdownCalls    int
	detachCalls      int
}

func (b *fakeAria2Backend) Start(ctx context.Context, cfg core.Config, sessionPath string) (app.Aria2Client, core.EngineHealth, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.startCalls++
	if b.startFn != nil {
		return b.startFn(ctx, cfg, sessionPath)
	}
	if b.startErr != nil {
		return nil, b.health, b.startErr
	}
	return b.client, b.health, nil
}

func (b *fakeAria2Backend) Shutdown(ctx context.Context) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.shutdownCalls++
	return nil
}

func (b *fakeAria2Backend) DetachAndWatch() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.detachCalls++
	return nil
}

func (b *fakeAria2Backend) IsExternal() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.external || b.observedExternal
}

func (b *fakeAria2Backend) Version() string {
	return ""
}

type fakeYtBackend struct {
	mu          sync.Mutex
	ytOK        bool
	ffOK        bool
	a2BinOK     bool
	probeRes    core.ProbeResult
	probeErr    error
	probeFn     func(ctx context.Context, rawURL string, cfg core.Config) (core.ProbeResult, error)
	resolveRes  ytdlp.ResolvedMedia
	resolveErr  error
	resolveFn   func(ctx context.Context, rawURL string, media core.MediaOptions, cfg core.Config) (ytdlp.ResolvedMedia, error)
	playlistRes core.PlaylistProbeResult
	playlistErr error
	playlistFn  func(ctx context.Context, rawURL string, cfg core.Config) (core.PlaylistProbeResult, error)
	ffmpegPath  string
	ffmpegErr   error
}

func newFakeYtBackend() *fakeYtBackend {
	return &fakeYtBackend{
		ytOK:    true,
		ffOK:    true,
		a2BinOK: true,
	}
}

func (b *fakeYtBackend) CheckHealth() app.YtDlpHealth {
	b.mu.Lock()
	defer b.mu.Unlock()
	if !b.ytOK {
		return app.YtDlpHealth{
			Available:       false,
			Message:         "yt-dlp missing",
			FFmpegAvailable: b.ffOK,
			FFmpegMessage:   "ok",
			Aria2OnPath:     b.a2BinOK,
		}
	}
	return app.YtDlpHealth{
		Available:       true,
		Message:         "ok",
		FFmpegAvailable: b.ffOK,
		FFmpegMessage:   "ok",
		Aria2OnPath:     b.a2BinOK,
	}
}

func (b *fakeYtBackend) Probe(ctx context.Context, rawURL string, cfg core.Config) (core.ProbeResult, error) {
	b.mu.Lock()
	fn := b.probeFn
	res := b.probeRes
	err := b.probeErr
	b.mu.Unlock()
	if fn != nil {
		return fn(ctx, rawURL, cfg)
	}
	return res, err
}

func (b *fakeYtBackend) Resolve(ctx context.Context, rawURL string, media core.MediaOptions, cfg core.Config) (ytdlp.ResolvedMedia, error) {
	b.mu.Lock()
	fn := b.resolveFn
	res := b.resolveRes
	err := b.resolveErr
	b.mu.Unlock()
	if fn != nil {
		return fn(ctx, rawURL, media, cfg)
	}
	if err != nil {
		return ytdlp.ResolvedMedia{}, err
	}
	if res.Video != nil || res.Audio != nil {
		return res, nil
	}
	return ytdlp.ResolvedMedia{
		Title: "resolved-media",
		Video: &ytdlp.ResolvedStream{
			URL:      rawURL,
			Filename: "resolved.mp4",
			Ext:      "mp4",
			FormatID: "18",
			Protocol: "https",
		},
		OutputExt: "mp4",
	}, nil
}

func (b *fakeYtBackend) ProbePlaylist(ctx context.Context, rawURL string, cfg core.Config) (core.PlaylistProbeResult, error) {
	b.mu.Lock()
	fn := b.playlistFn
	res := b.playlistRes
	err := b.playlistErr
	b.mu.Unlock()
	if fn != nil {
		return fn(ctx, rawURL, cfg)
	}
	return res, err
}

func (b *fakeYtBackend) FFmpegPath() (string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.ffmpegPath, b.ffmpegErr
}

func cloneDL(d core.Download) core.Download {
	cp := d
	if d.Files != nil {
		cp.Files = append([]string(nil), d.Files...)
	}
	if d.Subfiles != nil {
		cp.Subfiles = append([]core.Subfile(nil), d.Subfiles...)
	}
	if d.LogTail != nil {
		cp.LogTail = append([]string(nil), d.LogTail...)
	}
	return cp
}

func cloneDLs(items []core.Download) []core.Download {
	out := make([]core.Download, len(items))
	for i, d := range items {
		out[i] = cloneDL(d)
	}
	return out
}

func waitForCondition(t *testing.T, timeout time.Duration, fn func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if fn() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for: %s", msg)
}

func findDownload(snap app.Snapshot, id string) (core.Download, bool) {
	for _, d := range snap.Downloads {
		if d.ID == id {
			return d, true
		}
	}
	return core.Download{}, false
}
