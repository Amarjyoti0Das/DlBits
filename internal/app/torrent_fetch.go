package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/fsutil"
)

func readMetadataTorrent(metaDir, infoHash string) ([]byte, bool) {
	torrentPath, ok := findMetadataTorrentFile(metaDir, infoHash)
	if !ok {
		return nil, false
	}
	data, err := fsutil.ReadBoundedFile(torrentPath, maxTorrentFetchBytes, "torrent metadata")
	if err != nil {
		return nil, false
	}
	return data, true
}

func fetchRemoteTorrent(ctx context.Context, rawURL string, cfg core.Config) ([]byte, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	reqCtx, cancel := context.WithTimeout(ctx, torrentFetchTimeout)
	defer cancel()

	client, transport, err := newProxiedHTTPClient(torrentFetchTimeout, cfg.ProxyURL)
	if err != nil {
		return nil, err
	}
	defer transport.CloseIdleConnections()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build torrent request: %w", err)
	}
	if ua := strings.TrimSpace(cfg.UserAgent); ua != "" {
		req.Header.Set(core.HeaderUserAgent, ua)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch torrent metadata: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch torrent metadata: http %d", resp.StatusCode)
	}

	return fsutil.ReadBoundedReader(resp.Body, maxTorrentFetchBytes, "torrent metadata")
}

func resolveTorrentDir(baseDir string, meta core.TorrentMeta) string {
	trimmed := strings.TrimSpace(baseDir)
	if trimmed == "" {
		return ""
	}
	subdir := core.TorrentSubdirName(meta.Name, meta.IsMultiFile)
	if subdir == "" {
		return trimmed
	}
	return filepath.Join(trimmed, subdir)
}

func buildTorrentIndexOut(meta core.TorrentMeta) string {
	if !meta.IsMultiFile || len(meta.Files) == 0 {
		return ""
	}
	lines := make([]string, 0, len(meta.Files))
	for i, f := range meta.Files {
		if f.Path == "" {
			continue
		}
		lines = append(lines, fmt.Sprintf("%d=%s", i+1, f.Path))
	}
	return strings.Join(lines, "\n")
}

func buildTorrentSubfiles(meta core.TorrentMeta) []core.Subfile {
	if len(meta.Files) <= 1 {
		return nil
	}
	subs := make([]core.Subfile, 0, len(meta.Files))
	for i, f := range meta.Files {
		subs = append(subs, core.Subfile{
			ID:         fmt.Sprintf("file-%d", i+1),
			Title:      core.SanitizeText(f.Path),
			Kind:       "file",
			TotalBytes: f.Length,
			Status:     core.StatusQueued,
		})
	}
	return subs
}

func findMetadataTorrentFile(dir, infoHash string) (string, bool) {
	if infoHash != "" {
		exact := filepath.Join(dir, strings.ToLower(infoHash)+".torrent")
		if info, err := os.Stat(exact); err == nil && !info.IsDir() {
			return exact, true
		}
		upper := filepath.Join(dir, strings.ToUpper(infoHash)+".torrent")
		if info, err := os.Stat(upper); err == nil && !info.IsDir() {
			return upper, true
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", false
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if strings.HasSuffix(strings.ToLower(entry.Name()), ".torrent") {
			return filepath.Join(dir, entry.Name()), true
		}
	}
	return "", false
}
