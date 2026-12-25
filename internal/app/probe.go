package app

import (
	"context"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const directProbeTimeout = 4 * time.Second

func checkRedirectHTTP(r *http.Request, via []*http.Request) error {
	if len(via) >= 5 {
		return fmt.Errorf("stopped after %d redirects", len(via))
	}
	scheme := strings.ToLower(r.URL.Scheme)
	if scheme != "http" && scheme != "https" {
		return fmt.Errorf("unsupported redirect scheme %q", scheme)
	}
	return nil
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
		info, err := os.Stat(trimmed)
		if err != nil {
			return core.DirectMetadata{}, err
		}
		if info.IsDir() {
			return core.DirectMetadata{}, fmt.Errorf("%q is a directory", trimmed)
		}
		return core.DirectMetadata{
			FileName: filepath.Base(trimmed),
			Size:     info.Size(),
		}, nil
	}
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return core.DirectMetadata{}, nil
	}
	m.mu.Lock()
	proxyRaw := strings.TrimSpace(m.cfg.ProxyURL)
	userAgent := strings.TrimSpace(m.cfg.UserAgent)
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
		req.Header.Set("User-Agent", userAgent)
	}
	client, tr, err := newProxiedHTTPClient(directProbeTimeout, proxyRaw)
	if err != nil {
		return core.DirectMetadata{}, err
	}
	defer tr.CloseIdleConnections()
	resp, err := client.Do(req)
	if err != nil {
		return core.DirectMetadata{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= http.StatusBadRequest {
		return core.DirectMetadata{}, fmt.Errorf("probe failed with HTTP %d", resp.StatusCode)
	}

	var name string
	if cd := resp.Header.Get("Content-Disposition"); cd != "" {
		if _, params, dispErr := mime.ParseMediaType(cd); dispErr == nil {
			if fn, ok := params["filename"]; ok {
				name = strings.TrimSpace(fn)
			}
		}
	}
	if name == "" {
		name = core.FileNameFromURL(trimmed)
	}
	return core.DirectMetadata{
		FileName: core.SanitizeText(name),
		Size:     max(int64(0), resp.ContentLength),
	}, nil
}
