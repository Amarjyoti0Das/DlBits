package app

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

const (
	maxTorrentFetchBytes = 16 << 20
	torrentFetchTimeout  = 30 * time.Second
	magnetMetaTimeout    = 2 * time.Minute
	magnetMetaPollEvery  = 150 * time.Millisecond
	magnetRPCPollTicks   = 4
)

func (m *Manager) addMagnetEntry(opCtx context.Context, client Aria2Client, magnet string, dir string, now time.Time) (core.Download, error) {
	metaDir, err := os.MkdirTemp("", "dlbits-meta-*")
	if err != nil {
		return core.Download{}, fmt.Errorf("create magnet metadata dir: %w", err)
	}
	metaOpts := map[string]string{
		"dir":                  metaDir,
		"bt-metadata-only":     "true",
		"follow-torrent":       "false",
		"bt-save-metadata":     "true",
		"enable-dht":           "true",
		"enable-peer-exchange": "true",
		"bt-enable-lpd":        "true",
	}
	if trackers := core.MagnetTrackers(magnet); len(trackers) > 0 {
		metaOpts["bt-tracker"] = strings.Join(trackers, ",")
	}
	metaGID, err := client.AddURI(opCtx, magnet, metaOpts)
	if err != nil {
		_ = os.RemoveAll(metaDir)
		return core.Download{}, err
	}

	placeholderID := core.Aria2IDPrefix + metaGID
	title := initialTitle(magnet, core.SourceMagnet)
	dl := core.Download{
		ID:           placeholderID,
		ExternalID:   metaGID,
		Source:       magnet,
		SourceKind:   core.SourceMagnet,
		Engine:       core.EngineAria2,
		Title:        title,
		Dir:          dir,
		Status:       core.StatusProbing,
		AddedAt:      now,
		UpdatedAt:    now,
		ExternalOnly: false,
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		cleanupOrphanedAria2GID(client, metaGID)
		_ = os.RemoveAll(metaDir)
		return core.Download{}, errManagerStopped
	}
	baseCtx := m.loopCtx
	m.metaGIDs[metaGID] = struct{}{}
	m.reg.MarkSubmitted(metaGID)
	m.reg.Upsert(&dl)
	m.wg.Add(1)
	m.mu.Unlock()

	if baseCtx == nil {
		baseCtx = context.Background()
	}
	go m.awaitMagnetMetadata(baseCtx, client, placeholderID, metaGID, metaDir, magnet, dir, core.MagnetInfoHash(magnet), now)
	return dl, nil
}

func (m *Manager) awaitMagnetMetadata(baseCtx context.Context, client Aria2Client, placeholderID, metaGID, metaDir, magnet, baseDir, infoHash string, addedAt time.Time) {
	defer m.wg.Done()
	defer func() {
		_ = os.RemoveAll(metaDir)
		m.mu.Lock()
		delete(m.metaGIDs, metaGID)
		m.mu.Unlock()
	}()

	ctx, cancel := context.WithTimeout(baseCtx, magnetMetaTimeout)
	defer cancel()

	ticker := time.NewTicker(magnetMetaPollEvery)
	defer ticker.Stop()

	ticks := 0
	for {
		m.mu.Lock()
		_, stillPresent := m.reg.Get(placeholderID)
		stopped := m.stopped
		m.mu.Unlock()
		if !stillPresent || stopped {
			rmCtx, rmCancel := context.WithTimeout(context.Background(), rpcOpTimeout)
			_ = client.ForceRemove(rmCtx, metaGID)
			_ = client.RemoveDownloadResult(rmCtx, metaGID)
			rmCancel()
			return
		}

		if data, ok := readMetadataTorrent(metaDir, infoHash); ok {
			m.promoteMagnetToTorrent(ctx, client, placeholderID, metaGID, magnet, baseDir, data, addedAt)
			return
		}

		if ticks%magnetRPCPollTicks == 0 {
			pollCtx, pollCancel := context.WithTimeout(ctx, rpcOpTimeout)
			stoppedItems, errStopped := client.TellStopped(pollCtx, 0, aria2ListLimit)
			activeItems, errActive := client.TellActive(pollCtx)
			pollCancel()
			if errStopped == nil {
				for _, item := range stoppedItems {
					if aria2GID(&item) != metaGID {
						continue
					}
					if data, ok := readMetadataTorrent(metaDir, infoHash); ok {
						m.promoteMagnetToTorrent(ctx, client, placeholderID, metaGID, magnet, baseDir, data, addedAt)
						return
					}
					if item.Status == core.StatusCompleted {
						m.fallbackMagnetToURI(ctx, client, placeholderID, metaGID, magnet, baseDir, addedAt)
						return
					}
					m.failMagnet(client, placeholderID, metaGID, item.ErrorMessage)
					return
				}
			}
			if errActive == nil {
				for _, item := range activeItems {
					if aria2GID(&item) != metaGID {
						continue
					}
					if len(item.FollowedBy) > 0 || item.Status == core.StatusCompleted {
						if data, ok := readMetadataTorrent(metaDir, infoHash); ok {
							m.promoteMagnetToTorrent(ctx, client, placeholderID, metaGID, magnet, baseDir, data, addedAt)
							return
						}
					}
					m.updateMagnetProbeStats(placeholderID, &item)
					break
				}
			}
		}
		ticks++

		select {
		case <-ctx.Done():
			m.mu.Lock()
			stoppedNow := m.stopped
			m.mu.Unlock()
			if baseCtx.Err() != nil || stoppedNow {
				return
			}
			m.failMagnet(client, placeholderID, metaGID, "metadata fetch timed out (no peers or trackers responded)")
			return
		case <-ticker.C:
		}
	}
}

func (m *Manager) submitTorrentData(opCtx context.Context, client Aria2Client, source string, kind core.SourceKind, baseDir string, data []byte, extraOpts map[string]string, addedAt time.Time, replaceID string) (core.Download, error) {
	meta, parseErr := core.ParseTorrentMeta(data)
	targetDir := baseDir
	if parseErr == nil {
		targetDir = resolveTorrentDir(baseDir, meta)
	}
	opts := make(map[string]string, len(extraOpts)+1)
	for k, v := range extraOpts {
		opts[k] = v
	}
	if targetDir != "" {
		opts["dir"] = targetDir
	}
	gid, addErr := client.AddTorrentData(opCtx, data, opts)
	if addErr != nil {
		return core.Download{}, fmt.Errorf("%s: %w", core.SanitizeText(source), addErr)
	}
	title := meta.Name
	if title == "" {
		title = initialTitle(source, kind)
	}
	now := time.Now().UTC()
	dl := core.Download{
		ID:           core.Aria2IDPrefix + gid,
		ExternalID:   gid,
		Source:       source,
		SourceKind:   kind,
		Engine:       core.EngineAria2,
		Title:        core.SanitizeText(title),
		Dir:          targetDir,
		Subfiles:     buildTorrentSubfiles(meta),
		TotalBytes:   meta.TotalLength,
		Status:       core.StatusQueued,
		AddedAt:      addedAt,
		UpdatedAt:    now,
		ExternalOnly: false,
	}
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		cleanupOrphanedAria2GID(client, gid)
		return core.Download{}, errManagerStopped
	}
	if replaceID != "" {
		m.reg.Remove(replaceID)
	}
	m.reg.MarkSubmitted(gid)
	m.reg.Upsert(&dl)
	m.mu.Unlock()
	return cloneDownload(&dl), nil
}

func (m *Manager) promoteMagnetToTorrent(ctx context.Context, client Aria2Client, placeholderID, metaGID, magnet, baseDir string, data []byte, addedAt time.Time) {
	rmCtx, rmCancel := context.WithTimeout(context.Background(), rpcOpTimeout)
	_ = client.RemoveDownloadResult(rmCtx, metaGID)
	rmCancel()

	var extraOpts map[string]string
	if trackers := core.MagnetTrackers(magnet); len(trackers) > 0 {
		extraOpts = map[string]string{"bt-tracker": strings.Join(trackers, ",")}
	}
	addCtx, addCancel := context.WithTimeout(ctx, rpcOpTimeout)
	_, addErr := m.submitTorrentData(addCtx, client, magnet, core.SourceMagnet, baseDir, data, extraOpts, addedAt, placeholderID)
	addCancel()
	if addErr != nil {
		m.mu.Lock()
		if existing, ok := m.reg.Get(placeholderID); ok {
			existing.Status = core.StatusFailed
			existing.ErrorMessage = core.SanitizeText(addErr.Error())
			existing.UpdatedAt = time.Now().UTC()
		}
		m.mu.Unlock()
		m.scheduleSave()
		m.notify()
		return
	}
	m.nudgePoll()
	m.scheduleSave()
	m.notify()
}

func (m *Manager) updateMagnetProbeStats(placeholderID string, item *core.Download) {
	m.mu.Lock()
	existing, ok := m.reg.Get(placeholderID)
	if !ok || m.stopped || existing.Status != core.StatusProbing {
		m.mu.Unlock()
		return
	}
	changed := existing.Connections != item.Connections ||
		existing.Seeders != item.Seeders ||
		existing.Peers != item.Peers ||
		existing.DownloadSpeed != item.DownloadSpeed ||
		existing.UploadSpeed != item.UploadSpeed
	if changed {
		existing.Connections = item.Connections
		existing.Seeders = item.Seeders
		existing.Peers = item.Peers
		existing.DownloadSpeed = item.DownloadSpeed
		existing.UploadSpeed = item.UploadSpeed
		existing.UpdatedAt = time.Now().UTC()
	}
	m.mu.Unlock()
	if changed {
		m.notify()
	}
}

func (m *Manager) fallbackMagnetToURI(ctx context.Context, client Aria2Client, placeholderID, metaGID, magnet, baseDir string, addedAt time.Time) {
	rmCtx, rmCancel := context.WithTimeout(context.Background(), rpcOpTimeout)
	_ = client.RemoveDownloadResult(rmCtx, metaGID)
	rmCancel()

	folderID, folderErr := newJobID("aria2")
	if folderErr != nil {
		m.failMagnet(client, placeholderID, metaGID, folderErr.Error())
		return
	}
	targetDir := jobDownloadDir(baseDir, folderID)
	addCtx, addCancel := context.WithTimeout(ctx, rpcOpTimeout)
	gid, addErr := addAria2Item(addCtx, client, magnet, core.SourceMagnet, targetDir, "")
	addCancel()
	if addErr != nil {
		m.failMagnet(client, placeholderID, metaGID, addErr.Error())
		return
	}
	now := time.Now().UTC()
	dl := core.Download{
		ID:           core.Aria2IDPrefix + gid,
		ExternalID:   gid,
		Source:       magnet,
		SourceKind:   core.SourceMagnet,
		Engine:       core.EngineAria2,
		Title:        initialTitle(magnet, core.SourceMagnet),
		Dir:          targetDir,
		Status:       core.StatusQueued,
		AddedAt:      addedAt,
		UpdatedAt:    now,
		ExternalOnly: false,
	}
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		cleanupOrphanedAria2GID(client, gid)
		return
	}
	m.reg.Remove(placeholderID)
	m.reg.MarkSubmitted(gid)
	m.reg.Upsert(&dl)
	m.mu.Unlock()
	m.nudgePoll()
	m.scheduleSave()
	m.notify()
}

func (m *Manager) failMagnet(client Aria2Client, placeholderID, metaGID, errMsg string) {
	rmCtx, rmCancel := context.WithTimeout(context.Background(), rpcOpTimeout)
	_ = client.ForceRemove(rmCtx, metaGID)
	_ = client.RemoveDownloadResult(rmCtx, metaGID)
	rmCancel()

	m.mu.Lock()
	existing, ok := m.reg.Get(placeholderID)
	if !ok || m.stopped || existing.Status == core.StatusCanceled {
		m.mu.Unlock()
		return
	}
	if strings.TrimSpace(errMsg) == "" {
		errMsg = "failed to fetch magnet metadata"
	}
	existing.Status = core.StatusFailed
	existing.ErrorMessage = core.SanitizeText(errMsg)
	existing.UpdatedAt = time.Now().UTC()
	m.mu.Unlock()
	m.scheduleSave()
	m.notify()
}

func readMetadataTorrent(metaDir, infoHash string) ([]byte, bool) {
	torrentPath, ok := findMetadataTorrentFile(metaDir, infoHash)
	if !ok {
		return nil, false
	}
	data, err := storage.ReadBoundedFile(torrentPath, maxTorrentFetchBytes, "torrent metadata")
	if err != nil {
		return nil, false
	}
	return data, true
}

func newProxiedHTTPClient(timeout time.Duration, proxyRaw string) (*http.Client, *http.Transport, error) {
	var transport *http.Transport
	if base, ok := http.DefaultTransport.(*http.Transport); ok && base != nil {
		transport = base.Clone()
	} else {
		transport = &http.Transport{}
	}
	if trimmed := strings.TrimSpace(proxyRaw); trimmed != "" {
		proxyURL, err := url.Parse(trimmed)
		if err != nil || proxyURL.Scheme == "" || proxyURL.Host == "" {
			transport.CloseIdleConnections()
			if err != nil {
				return nil, nil, fmt.Errorf("invalid proxy URL: %w", err)
			}
			return nil, nil, fmt.Errorf("invalid proxy URL %q", core.SanitizeText(trimmed))
		}
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	client := &http.Client{
		Transport:     transport,
		Timeout:       timeout,
		CheckRedirect: checkRedirectHTTP,
	}
	return client, transport, nil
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
		req.Header.Set("User-Agent", ua)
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

	data, err := io.ReadAll(io.LimitReader(resp.Body, maxTorrentFetchBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read torrent metadata: %w", err)
	}
	if len(data) > maxTorrentFetchBytes {
		return nil, fmt.Errorf("torrent file exceeded %d byte limit", maxTorrentFetchBytes)
	}
	return data, nil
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
