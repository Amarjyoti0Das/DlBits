package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/fsutil"
)

const (
	directProbeTimeout    = 4 * time.Second
	directPreProbeTimeout = 2 * time.Second
)

func checkRedirectHTTP(r *http.Request, via []*http.Request) error {
	if len(via) >= maxHTTPRedirects {
		return fmt.Errorf("stopped after %d redirects", len(via))
	}
	scheme := strings.ToLower(r.URL.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("unsupported redirect scheme %q", scheme)
	}
	return nil
}

func isLocalSourceKind(kind core.SourceKind) bool {
	return kind == core.SourceTorrentFile || kind == core.SourceMetalinkFile
}

func CheckLocalSourceAllowed(rawURL string, disallowLocalPaths bool) error {
	if !disallowLocalPaths {
		return nil
	}
	kind, _, err := core.ClassifySource(rawURL, core.EngineAuto)
	if err == nil && isLocalSourceKind(kind) {
		return ErrLocalPathForbidden
	}
	return nil
}

func parseContentRangeTotal(header string) int64 {
	total, ok := core.ParseContentRangeTotal(header)
	if !ok || total <= 0 {
		return 0
	}
	return total
}

func headNeedsRangeFallback(status int, contentLength int64) bool {
	if status == http.StatusMethodNotAllowed || status == http.StatusForbidden || status == http.StatusNotImplemented {
		return true
	}
	return status < http.StatusBadRequest && contentLength <= 0
}

func (m *Manager) sharedProbeHTTPClient(proxyRaw string) (*http.Client, error) {
	key := strings.TrimSpace(proxyRaw)
	m.mu.Lock()
	if m.probeHTTPClient != nil && m.probeHTTPProxy == key {
		client := m.probeHTTPClient
		m.mu.Unlock()
		return client, nil
	}
	m.mu.Unlock()
	client, _, err := newProxiedHTTPClient(directProbeTimeout, key)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	var oldClient *http.Client
	if m.probeHTTPClient != nil && m.probeHTTPProxy == key {
		existing := m.probeHTTPClient
		m.mu.Unlock()
		client.CloseIdleConnections()
		return existing, nil
	}
	oldClient = m.probeHTTPClient
	m.probeHTTPClient = client
	m.probeHTTPProxy = key
	m.mu.Unlock()
	if oldClient != nil {
		oldClient.CloseIdleConnections()
	}
	return client, nil
}

func (m *Manager) ProbeDirect(ctx context.Context, rawURL string) (core.DirectMetadata, error) {
	trimmed := strings.TrimSpace(rawURL)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "magnet:?") {
		u, err := url.Parse(trimmed)
		if err != nil {
			return core.DirectMetadata{}, err
		}
		q := u.Query()
		var size int64
		if rawXL := strings.TrimSpace(q.Get("xl")); rawXL != "" {
			if parsed, err := strconv.ParseInt(rawXL, 10, 64); err == nil && parsed > 0 {
				size = parsed
			}
		}
		return core.DirectMetadata{
			FileName: strings.TrimSpace(q.Get("dn")),
			Size:     size,
		}, nil
	}
	if strings.HasSuffix(lower, ".torrent") && !strings.Contains(lower, "://") {
		data, err := fsutil.ReadBoundedFile(trimmed, maxTorrentFetchBytes, "torrent file")
		if err != nil {
			return core.DirectMetadata{}, err
		}
		meta, err := core.ParseTorrentMeta(data)
		if err != nil {
			return core.DirectMetadata{
				FileName: filepath.Base(trimmed),
				Size:     0,
			}, nil
		}
		name := core.SanitizeText(meta.Name)
		if name == "" {
			name = filepath.Base(trimmed)
		}
		return core.DirectMetadata{
			FileName: name,
			Size:     meta.TotalLength,
		}, nil
	}
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return core.DirectMetadata{}, nil
	}
	m.mu.Lock()
	proxyRaw := strings.TrimSpace(m.cfgSvc.Current().ProxyURL)
	userAgent := strings.TrimSpace(m.cfgSvc.Current().UserAgent)
	m.mu.Unlock()

	if ctx == nil {
		ctx = context.Background()
	}
	reqCtx, cancel := context.WithTimeout(ctx, directProbeTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodHead, trimmed, nil)
	if err != nil {
		return core.DirectMetadata{}, err
	}
	if userAgent != "" {
		req.Header.Set(core.HeaderUserAgent, userAgent)
	}
	client, err := m.sharedProbeHTTPClient(proxyRaw)
	if err != nil {
		return core.DirectMetadata{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return core.DirectMetadata{}, err
	}
	headStatus := resp.StatusCode
	headLen := resp.ContentLength
	name := core.ParseContentDispositionFileName(resp.Header.Get(core.HeaderContentDisposition))
	_ = resp.Body.Close()

	size := max(int64(0), headLen)
	headFailed := headStatus >= http.StatusBadRequest
	if headNeedsRangeFallback(headStatus, headLen) {
		rangeReq, rangeReqErr := http.NewRequestWithContext(reqCtx, http.MethodGet, trimmed, nil)
		if rangeReqErr == nil {
			rangeReq.Header.Set(core.HeaderRange, "bytes=0-0")
			if userAgent != "" {
				rangeReq.Header.Set(core.HeaderUserAgent, userAgent)
			}
			if rangeResp, rangeErr := client.Do(rangeReq); rangeErr == nil {
				rangeStatus := rangeResp.StatusCode
				if name == "" && rangeStatus < http.StatusBadRequest {
					name = core.ParseContentDispositionFileName(rangeResp.Header.Get(core.HeaderContentDisposition))
				}
				switch rangeStatus {
				case http.StatusPartialContent:
					if total := parseContentRangeTotal(rangeResp.Header.Get(core.HeaderContentRange)); total > 0 {
						size = total
					}
					headFailed = false
				case http.StatusOK:
					if rangeResp.ContentLength > 0 {
						size = rangeResp.ContentLength
					}
					headFailed = false
				default:
					if headFailed {
						headStatus = rangeStatus
					}
				}
				_ = rangeResp.Body.Close()
			}
		}
	}
	if headFailed {
		return core.DirectMetadata{}, fmt.Errorf("probe failed with HTTP %d", headStatus)
	}
	if name == "" {
		name = core.FileNameFromURL(trimmed)
	}
	return core.DirectMetadata{
		FileName: core.SanitizeText(name),
		Size:     size,
	}, nil
}

func (m *Manager) ProbeMedia(ctx context.Context, rawURL string) (core.ProbeResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return core.ProbeResult{}, errManagerStopped
	}
	ytOK := m.health.YtDlpAvailable
	ytMsg := m.health.YtDlpMessage
	yt := m.ytDlp
	cfg := m.cfgSvc.Current()
	baseCtx := m.loopCtx
	m.mu.Unlock()

	ytOK, ytMsg = m.refreshYtDlpHealthIfUnavailable(yt, ytOK, ytMsg)

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return core.ProbeResult{}, errManagerStopped
	}
	if !ytOK || yt == nil {
		m.mu.Unlock()
		return core.ProbeResult{}, errors.New(ytDlpUnavailableMessage(ytMsg))
	}
	if baseCtx == nil {
		m.mu.Unlock()
		return core.ProbeResult{}, errors.New("manager not started")
	}
	m.probeWG.Add(1)
	m.mu.Unlock()

	probeCtx, cancel := context.WithCancel(ctx)
	stopBridge := context.AfterFunc(baseCtx, cancel)
	defer m.probeWG.Done()
	defer cancel()
	defer stopBridge()

	return yt.Probe(probeCtx, rawURL, cfg)
}
