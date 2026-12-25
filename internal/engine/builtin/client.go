package builtin

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	defaultMaxConcurrent = 3
	defaultBufferBytes   = 64 * 1024
	httpTimeoutHeader    = 30 * time.Second
	defaultMaxRetries    = 5
	maxRetryBackoff      = 10 * time.Second
	engineMessage        = "built-in HTTP engine"
)

var ErrNotFound = errors.New("builtin download not found")

func EngineMessage() string {
	return engineMessage
}

type jobEntry struct {
	dl           core.Download
	destPath     string
	explicitOut  bool
	cancel       context.CancelFunc
	runSeq       uint64
	running      bool
	started      bool
	order        int
	lastBytes    int64
	lastSample   time.Time
	etag         string
	lastModified string
}

type Client struct {
	mu            sync.Mutex
	httpClient    *http.Client
	jobs          map[string]*jobEntry
	orderSeq      int
	maxConcurrent int
	userAgent     string
	proxyURL      string
	rateLimitBPS  int64
	limiterNext   time.Time
	limiterWake   chan struct{}
	closed        bool
	wg            sync.WaitGroup
}

func NewClient() *Client {
	var tr *http.Transport
	if base, ok := http.DefaultTransport.(*http.Transport); ok {
		tr = base.Clone()
	} else {
		tr = &http.Transport{}
	}
	tr.ResponseHeaderTimeout = httpTimeoutHeader
	return &Client{
		httpClient: &http.Client{
			Transport: tr,
		},
		jobs:          make(map[string]*jobEntry),
		maxConcurrent: defaultMaxConcurrent,
		limiterWake:   make(chan struct{}),
	}
}

func (c *Client) Shutdown() {
	c.mu.Lock()
	c.closed = true
	for _, entry := range c.jobs {
		if entry.cancel != nil {
			entry.cancel()
			entry.cancel = nil
		}
	}
	httpClient := c.httpClient
	c.mu.Unlock()
	c.wg.Wait()
	if httpClient != nil {
		httpClient.CloseIdleConnections()
	}
}

func (c *Client) AddURI(_ context.Context, uri string, opts map[string]string) (string, error) {
	trimmed := strings.TrimSpace(uri)
	parsed, err := url.Parse(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.Hostname() == "" {
		return "", errors.New("built-in engine supports http/https URLs only (install aria2c for magnet/other schemes)")
	}
	if strings.HasSuffix(strings.ToLower(parsed.Path), ".torrent") {
		return "", errors.New("torrent downloads require aria2c (install aria2c or connect an external aria2 RPC server)")
	}
	gid, err := newGID()
	if err != nil {
		return "", err
	}
	dir := ""
	outName := ""
	explicitOut := false
	if opts != nil {
		if v, ok := opts["dir"]; ok {
			dir = strings.TrimSpace(v)
		}
		if v, ok := opts["out"]; ok {
			if clean := core.SanitizeFileName(v); clean != "" {
				outName = clean
				explicitOut = true
			}
		}
	}
	if outName == "" {
		base := path.Base(parsed.Path)
		if base == "" || base == "." || base == "/" {
			base = "download"
		}
		outName = core.SanitizeFileName(base)
		if outName == "" {
			outName = "download"
		}
	}
	destPath := outName
	if dir != "" {
		destPath = filepath.Join(dir, outName)
	}
	now := time.Now().UTC()
	dl := core.Download{
		ID:         core.Aria2IDPrefix + gid,
		ExternalID: gid,
		Source:     trimmed,
		SourceKind: core.SourceHTTP,
		Engine:     core.EngineAria2,
		Title:      outName,
		Dir:        dir,
		Files:      []string{destPath},
		Status:     core.StatusQueued,
		AddedAt:    now,
		UpdatedAt:  now,
	}

	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return "", errors.New("built-in engine is closed")
	}
	c.orderSeq++
	c.jobs[gid] = &jobEntry{
		dl:          dl,
		destPath:    destPath,
		explicitOut: explicitOut,
		order:       c.orderSeq,
	}
	c.scheduleLocked()
	c.mu.Unlock()
	return gid, nil
}

func (c *Client) AddTorrent(_ context.Context, _ string, _ map[string]string) (string, error) {
	return "", errors.New("torrent downloads require aria2c")
}

func (c *Client) AddTorrentData(_ context.Context, _ []byte, _ map[string]string) (string, error) {
	return "", errors.New("torrent downloads require aria2c")
}

func (c *Client) AddMetalink(_ context.Context, _ string, _ map[string]string) (string, error) {
	return "", errors.New("metalink downloads require aria2c")
}

func (c *Client) TellActive(_ context.Context) ([]core.Download, error) {
	return c.listByStatus(core.StatusActive, core.StatusProbing), nil
}

func (c *Client) TellWaiting(_ context.Context, offset, num int) ([]core.Download, error) {
	items := c.listByStatus(core.StatusQueued, core.StatusPaused)
	return sliceWindow(items, offset, num), nil
}

func (c *Client) TellStopped(_ context.Context, offset, num int) ([]core.Download, error) {
	items := c.listByStatus(core.StatusCompleted, core.StatusFailed, core.StatusCanceled)
	return sliceWindow(items, offset, num), nil
}

func (c *Client) Pause(_ context.Context, gid string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.jobs[gid]
	if !ok {
		return fmt.Errorf("download %q: %w", gid, ErrNotFound)
	}
	if entry.cancel != nil {
		entry.cancel()
		entry.cancel = nil
	}
	if entry.dl.Status == core.StatusActive || entry.dl.Status == core.StatusQueued || entry.dl.Status == core.StatusProbing {
		entry.dl.Status = core.StatusPaused
		entry.dl.DownloadSpeed = 0
		entry.dl.ETA = 0
		entry.dl.UpdatedAt = time.Now().UTC()
	}
	c.scheduleLocked()
	return nil
}

func (c *Client) Unpause(_ context.Context, gid string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.jobs[gid]
	if !ok {
		return fmt.Errorf("download %q: %w", gid, ErrNotFound)
	}
	if entry.dl.Status == core.StatusPaused || entry.dl.Status == core.StatusFailed {
		entry.dl.Status = core.StatusQueued
		entry.dl.ErrorMessage = ""
		entry.dl.UpdatedAt = time.Now().UTC()
		c.scheduleLocked()
	}
	return nil
}

func (c *Client) ForceRemove(_ context.Context, gid string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.jobs[gid]
	if !ok {
		return nil
	}
	if entry.cancel != nil {
		entry.cancel()
		entry.cancel = nil
	}
	entry.dl.Status = core.StatusCanceled
	entry.dl.DownloadSpeed = 0
	entry.dl.ETA = 0
	entry.dl.UpdatedAt = time.Now().UTC()
	c.scheduleLocked()
	return nil
}

func (c *Client) RemoveDownloadResult(_ context.Context, gid string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.jobs, gid)
	return nil
}

func (c *Client) ChangePosition(_ context.Context, gid string, pos int, how string) (int, error) {
	if how != core.PositionCur && how != core.PositionSet && how != core.PositionEnd {
		return 0, fmt.Errorf("invalid position mode %q", core.SanitizeText(how))
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.jobs[gid]; !ok {
		return 0, fmt.Errorf("download %q: %w", gid, ErrNotFound)
	}
	ordered := make([]*jobEntry, 0, len(c.jobs))
	for _, item := range c.jobs {
		ordered = append(ordered, item)
	}
	slices.SortFunc(ordered, func(a, b *jobEntry) int {
		if a.order != b.order {
			return cmp.Compare(a.order, b.order)
		}
		return cmp.Compare(a.dl.ID, b.dl.ID)
	})
	curIdx := -1
	for i, item := range ordered {
		if item.dl.ExternalID == gid {
			curIdx = i
			break
		}
	}
	if curIdx < 0 {
		return 0, fmt.Errorf("download %q: %w", gid, ErrNotFound)
	}
	var targetIdx int
	switch how {
	case core.PositionCur:
		targetIdx = curIdx + pos
	case core.PositionEnd:
		targetIdx = len(ordered) - 1 + pos
	default:
		targetIdx = pos
	}
	if targetIdx < 0 {
		targetIdx = 0
	}
	if targetIdx >= len(ordered) {
		targetIdx = len(ordered) - 1
	}
	moved := ordered[curIdx]
	ordered = slices.Delete(ordered, curIdx, curIdx+1)
	ordered = slices.Insert(ordered, targetIdx, moved)
	for i, item := range ordered {
		item.order = i + 1
	}
	return targetIdx, nil
}

func (c *Client) Version() string {
	return ""
}

func (c *Client) ChangeGlobalOption(_ context.Context, opts map[string]string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if opts == nil {
		return nil
	}
	var proxyChanged bool
	var nextProxy string
	var parsedProxy *url.URL
	if v, ok := opts["all-proxy"]; ok {
		trimmed := strings.TrimSpace(v)
		if trimmed != c.proxyURL {
			if trimmed != "" {
				var err error
				parsedProxy, err = url.Parse(trimmed)
				if err != nil || parsedProxy.Scheme == "" || parsedProxy.Host == "" {
					return fmt.Errorf("invalid proxy URL %q", core.SanitizeText(trimmed))
				}
			}
			proxyChanged = true
			nextProxy = trimmed
		}
	}
	if v, ok := opts["max-concurrent-downloads"]; ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
			if n > core.MaxConcurrentDownloadsLimit {
				n = core.MaxConcurrentDownloadsLimit
			}
			c.maxConcurrent = n
		}
	}
	if v, ok := opts["user-agent"]; ok {
		c.userAgent = strings.TrimSpace(v)
	}
	if proxyChanged {
		if tr, ok := c.httpClient.Transport.(*http.Transport); ok {
			cloned := tr.Clone()
			if nextProxy == "" {
				cloned.Proxy = http.ProxyFromEnvironment
			} else {
				cloned.Proxy = http.ProxyURL(parsedProxy)
			}
			tr.CloseIdleConnections()
			c.httpClient = &http.Client{Transport: cloned}
			c.proxyURL = nextProxy
		}
	}
	if v, ok := opts["max-overall-download-limit"]; ok {
		if bps, err := core.ParseRateLimitBytes(v); err == nil {
			if bps != c.rateLimitBPS {
				c.rateLimitBPS = bps
				c.limiterNext = time.Time{}
				if c.limiterWake != nil {
					close(c.limiterWake)
				}
				c.limiterWake = make(chan struct{})
			}
		}
	}
	c.scheduleLocked()
	return nil
}

func (c *Client) GetGlobalStat(_ context.Context) (core.GlobalStats, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var stats core.GlobalStats
	for _, entry := range c.jobs {
		switch entry.dl.Status {
		case core.StatusActive, core.StatusProbing:
			stats.ActiveCount++
			stats.DownloadSpeed += entry.dl.DownloadSpeed
		case core.StatusQueued, core.StatusPaused:
			stats.QueuedCount++
		case core.StatusCompleted:
			stats.CompletedCount++
		case core.StatusFailed, core.StatusCanceled:
			stats.FailedCount++
		}
	}
	return stats, nil
}

func (c *Client) SaveSession(_ context.Context) error {
	return nil
}

func (c *Client) scheduleLocked() {
	if c.closed {
		return
	}
	active := 0
	var queued []*jobEntry
	for _, entry := range c.jobs {
		if entry.dl.Status == core.StatusActive || entry.dl.Status == core.StatusProbing {
			active++
		} else if entry.dl.Status == core.StatusQueued {
			queued = append(queued, entry)
		}
	}
	slices.SortFunc(queued, func(a, b *jobEntry) int {
		return cmp.Compare(a.order, b.order)
	})
	for _, entry := range queued {
		if active >= c.maxConcurrent {
			break
		}
		if entry.running {
			continue
		}
		ctx, cancel := context.WithCancel(context.Background())
		entry.runSeq++
		seq := entry.runSeq
		entry.running = true
		entry.cancel = cancel
		entry.dl.Status = core.StatusActive
		entry.dl.UpdatedAt = time.Now().UTC()
		entry.lastSample = time.Now()
		entry.lastBytes = entry.dl.CompletedBytes
		active++
		c.wg.Add(1)
		go c.runJob(ctx, entry, seq)
	}
}

func (c *Client) listByStatus(statuses ...core.Status) []core.Download {
	c.mu.Lock()
	defer c.mu.Unlock()
	var entries []*jobEntry
	for _, entry := range c.jobs {
		if slices.Contains(statuses, entry.dl.Status) {
			entries = append(entries, entry)
		}
	}
	slices.SortFunc(entries, func(a, b *jobEntry) int {
		if ord := cmp.Compare(a.order, b.order); ord != 0 {
			return ord
		}
		return cmp.Compare(a.dl.ID, b.dl.ID)
	})
	out := make([]core.Download, 0, len(entries))
	for _, entry := range entries {
		cp := entry.dl
		if len(entry.dl.Files) > 0 {
			cp.Files = slices.Clone(entry.dl.Files)
		}
		out = append(out, cp)
	}
	return out
}

func openUniqueDestFile(destPath string, flags int, perm os.FileMode) (*os.File, string, error) {
	dir := filepath.Dir(destPath)
	base := filepath.Base(destPath)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	for i := 0; i <= 9999; i++ {
		candidate := destPath
		if i > 0 {
			candidate = filepath.Join(dir, fmt.Sprintf("%s.%d%s", stem, i, ext))
		}
		f, err := os.OpenFile(candidate, flags|os.O_CREATE|os.O_EXCL, perm)
		if err == nil {
			return f, candidate, nil
		}
		if !errors.Is(err, os.ErrExist) {
			return nil, "", err
		}
	}
	return nil, "", fmt.Errorf("could not allocate unique filename for %q", base)
}

func sliceWindow(items []core.Download, offset, num int) []core.Download {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return nil
	}
	end := len(items)
	if num > 0 && offset+num < end {
		end = offset + num
	}
	return items[offset:end]
}

func newGID() (string, error) {
	var raw [8]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw[:]), nil
}
