package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	defaultRequestTimeout = 15 * time.Second
	defaultProbeTimeout   = 60 * time.Second
	defaultSSECloseWait   = 2 * time.Second
	maxAPIResponseBytes   = 16 << 20
)

type HealthInfo = core.APIHealthResponse

type Client struct {
	baseURL    string
	token      string
	statePath  string
	httpClient *http.Client
	sseClient  *http.Client

	mu        sync.RWMutex
	snapshot  app.Snapshot
	canDelete map[string]bool
	lastErr   string

	subsMu sync.Mutex
	subs   map[chan struct{}]struct{}

	sseCancel    context.CancelFunc
	sseDone      chan struct{}
	sseConnected atomic.Bool
	closed       bool
}

var (
	_ app.Service              = (*Client)(nil)
	_ app.PowerFeaturesService = (*Client)(nil)
)

func (c *Client) SSEConnected() bool {
	return c.sseConnected.Load()
}

func (c *Client) LastError() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.lastErr
}

func (c *Client) WithStatePath(path string) *Client {
	c.mu.Lock()
	c.statePath = strings.TrimSpace(path)
	c.mu.Unlock()
	return c
}

func (c *Client) setLastError(err error) {
	msg := ""
	if err != nil {
		msg = core.SanitizeText(err.Error())
	}
	c.mu.Lock()
	c.lastErr = msg
	c.mu.Unlock()
}

func (c *Client) endpoint() (string, string) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.baseURL, c.token
}

func (c *Client) refreshEndpointFromState() bool {
	c.mu.RLock()
	statePath := c.statePath
	curURL := c.baseURL
	curToken := c.token
	c.mu.RUnlock()
	if statePath == "" {
		return false
	}
	st, err := ReadState(statePath)
	if err != nil {
		return false
	}
	nextURL := normalizeBaseURL(st.URL)
	nextToken := strings.TrimSpace(st.Token)
	if nextURL == "" || (nextURL == curURL && nextToken == curToken) {
		return false
	}
	c.mu.Lock()
	c.baseURL = nextURL
	c.token = nextToken
	c.mu.Unlock()
	return true
}

func normalizeBaseURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimRight(trimmed, "/")
	trimmed = strings.TrimSuffix(trimmed, core.APIPrefix)
	return strings.TrimRight(trimmed, "/")
}

func NewClient(baseURL, token string) *Client {
	return &Client{
		baseURL:    normalizeBaseURL(baseURL),
		token:      strings.TrimSpace(token),
		httpClient: &http.Client{},
		sseClient:  &http.Client{},
		canDelete:  make(map[string]bool),
		subs:       make(map[chan struct{}]struct{}),
	}
}

func (c *Client) BaseURL() string {
	return c.baseURL
}

func (c *Client) Connect(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := c.fetchSnapshot(ctx); err != nil {
		return err
	}
	c.mu.Lock()
	if c.closed || c.sseCancel != nil {
		c.mu.Unlock()
		return nil
	}
	sseCtx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	c.sseCancel = cancel
	c.sseDone = done
	c.mu.Unlock()

	go c.runSSE(sseCtx, done)
	return nil
}

func (c *Client) Close() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	cancel := c.sseCancel
	done := c.sseDone
	c.sseCancel = nil
	c.sseDone = nil
	c.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	c.sseClient.CloseIdleConnections()
	c.httpClient.CloseIdleConnections()
	if done != nil {
		select {
		case <-done:
		case <-time.After(defaultSSECloseWait):
		}
	}
}

func (c *Client) newRequest(ctx context.Context, method, path string, body any) (*http.Request, error) {
	baseURL, token := c.endpoint()
	if baseURL == "" {
		return nil, errors.New("daemon url is empty")
	}
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode request: %w", err)
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, baseURL+core.APIPrefix+path, reader)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}
	if body != nil {
		req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)
	}
	req.Header.Set(core.HeaderAccept, core.MediaTypeJSON)
	if token != "" {
		req.Header.Set(core.HeaderAuthorization, core.AuthSchemeBearer+" "+token)
	}
	return req, nil
}

func (c *Client) doJSON(ctx context.Context, method, path string, body, out any) error {
	err := c.doJSONOnce(ctx, method, path, body, out)
	if err == nil {
		c.setLastError(nil)
		return nil
	}
	if method == http.MethodGet && ctx.Err() == nil && c.refreshEndpointFromState() {
		retryErr := c.doJSONOnce(ctx, method, path, body, out)
		if retryErr == nil {
			c.setLastError(nil)
			return nil
		}
		err = retryErr
	}
	c.setLastError(err)
	return err
}

func (c *Client) doJSONOnce(ctx context.Context, method, path string, body, out any) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultRequestTimeout)
		defer cancel()
	}
	req, err := c.newRequest(ctx, method, path, body)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request %s %s: %w", method, path, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAPIResponseBytes))
	if err != nil {
		return fmt.Errorf("read response %s %s: %w", method, path, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var ep core.APIErrorResponse
		if json.Unmarshal(data, &ep) == nil && strings.TrimSpace(ep.Error) != "" {
			if resp.StatusCode == http.StatusNotFound {
				return fmt.Errorf("%w: %s", app.ErrNotFound, ep.Error)
			}
			return errors.New(ep.Error)
		}
		return fmt.Errorf("daemon returned HTTP %d", resp.StatusCode)
	}
	if out != nil && len(bytes.TrimSpace(data)) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode response %s %s: %w", method, path, err)
		}
	}
	return nil
}

func (c *Client) Health(ctx context.Context) (HealthInfo, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	var info HealthInfo
	if err := c.doJSON(ctx, http.MethodGet, core.RoutePath(core.RouteHealth), nil, &info); err != nil {
		return HealthInfo{}, err
	}
	return info, nil
}

func (c *Client) Shutdown(ctx context.Context) error {
	if ctx == nil {
		ctx = context.Background()
	}
	return c.doJSON(ctx, http.MethodPost, core.RoutePath(core.RouteShutdown), struct{}{}, nil)
}

func (c *Client) fetchSnapshot(ctx context.Context) error {
	var payload core.APISnapshotResponse
	if err := c.doJSON(ctx, http.MethodGet, core.RoutePath(core.RouteSnapshot), nil, &payload); err != nil {
		return err
	}
	c.applySnapshot(payload)
	return nil
}

func (c *Client) applySnapshot(payload core.APISnapshotResponse) {
	downloads := make([]core.Download, len(payload.Downloads))
	canDelete := make(map[string]bool, len(payload.Downloads))
	for i, view := range payload.Downloads {
		downloads[i] = core.CloneDownload(view.Download)
		canDelete[view.ID] = view.CanDeleteFiles
	}
	snap := app.Snapshot{
		Downloads: downloads,
		Stats:     payload.Stats,
		Health:    payload.Health,
		Config:    payload.Config.Config,
	}
	c.mu.Lock()
	c.snapshot = snap
	c.canDelete = canDelete
	c.mu.Unlock()
	c.notify()
}

func (c *Client) applyLogEvent(id string, lines []string) {
	if id == "" || len(lines) == 0 {
		return
	}
	c.mu.Lock()
	found := false
	for i := range c.snapshot.Downloads {
		if c.snapshot.Downloads[i].ID == id {
			next := append([]string(nil), c.snapshot.Downloads[i].LogTail...)
			next = core.CapLogTail(append(next, lines...))
			c.snapshot.Downloads[i].LogTail = next
			found = true
			break
		}
	}
	c.mu.Unlock()
	if found {
		c.notify()
	}
}

func (c *Client) Snapshot() app.Snapshot {
	c.mu.RLock()
	defer c.mu.RUnlock()
	downloads := make([]core.Download, len(c.snapshot.Downloads))
	for i, dl := range c.snapshot.Downloads {
		downloads[i] = core.CloneDownload(dl)
	}
	return app.Snapshot{
		Downloads: downloads,
		Stats:     c.snapshot.Stats,
		Health:    c.snapshot.Health,
		Config:    c.snapshot.Config,
	}
}

func (c *Client) Subscribe() <-chan struct{} {
	ch := make(chan struct{}, 1)
	c.subsMu.Lock()
	c.subs[ch] = struct{}{}
	c.subsMu.Unlock()
	return ch
}

func (c *Client) Unsubscribe(ch <-chan struct{}) {
	if ch == nil {
		return
	}
	c.subsMu.Lock()
	for sub := range c.subs {
		if sub == ch {
			delete(c.subs, sub)
			break
		}
	}
	c.subsMu.Unlock()
}

func (c *Client) notify() {
	c.subsMu.Lock()
	defer c.subsMu.Unlock()
	for ch := range c.subs {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
}

func (c *Client) HasActiveJobs() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, dl := range c.snapshot.Downloads {
		if dl.Status == core.StatusActive || dl.Status == core.StatusProbing || dl.Status == core.StatusQueued {
			return true
		}
	}
	return false
}

func (c *Client) HasDownload(id string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, dl := range c.snapshot.Downloads {
		if dl.ID == id {
			return true
		}
	}
	return false
}

func (c *Client) GetDownload(id string) (core.Download, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	for _, dl := range c.snapshot.Downloads {
		if dl.ID == id {
			return core.CloneDownload(dl), true
		}
	}
	return core.Download{}, false
}

func (c *Client) CanDeleteFiles(id string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.canDelete[id]
}

func (c *Client) CanDeleteFilesBatch(ids []string) map[string]bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = c.canDelete[id]
	}
	return out
}
