package app

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	maxTorrentFetchBytes = core.MaxMetaFileBytes
	torrentFetchTimeout  = 30 * time.Second
	magnetMetaTimeout    = 2 * time.Minute
	magnetMetaPollEvery  = 150 * time.Millisecond
	magnetRPCPollTicks   = 4
	magnetMetaDirPattern = "dlbits-meta-*"
)

func (m *Manager) addMagnetEntry(opCtx context.Context, client Aria2Client, magnet string, dir string, now time.Time) (core.Download, error) {
	metaDir, err := os.MkdirTemp("", magnetMetaDirPattern)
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

	var baseCtx context.Context
	committed := m.tryCommitAria2Jobs(client, []string{metaGID}, func() {
		baseCtx = m.loopCtx
		m.metaGIDs[metaGID] = struct{}{}
		m.reg.MarkSubmitted(metaGID)
		m.reg.Upsert(&dl)
		m.wg.Add(1)
	})
	if !committed {
		_ = os.RemoveAll(metaDir)
		return core.Download{}, errManagerStopped
	}

	if baseCtx == nil {
		baseCtx = context.Background()
	}
	go m.awaitMagnetMetadata(magnetWaitParams{
		baseCtx:       baseCtx,
		client:        client,
		placeholderID: placeholderID,
		metaGID:       metaGID,
		metaDir:       metaDir,
		magnet:        magnet,
		baseDir:       dir,
		infoHash:      core.MagnetInfoHash(magnet),
		addedAt:       now,
	})
	return dl, nil
}

type magnetWaitParams struct {
	baseCtx       context.Context
	client        Aria2Client
	placeholderID string
	metaGID       string
	metaDir       string
	magnet        string
	baseDir       string
	infoHash      string
	addedAt       time.Time
}

func (m *Manager) awaitMagnetMetadata(p magnetWaitParams) {
	baseCtx := p.baseCtx
	client := p.client
	placeholderID := p.placeholderID
	metaGID := p.metaGID
	metaDir := p.metaDir
	magnet := p.magnet
	baseDir := p.baseDir
	infoHash := p.infoHash
	addedAt := p.addedAt

	defer m.wg.Done()
	defer func() {
		_ = os.RemoveAll(metaDir)
		m.mu.Lock()
		delete(m.metaGIDs, metaGID)
		m.reg.UnmarkSubmitted(metaGID)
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
			cleanupOrphanedAria2GID(client, metaGID)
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
				cleanupOrphanedAria2GID(client, metaGID)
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
	opts := make(map[string]string, len(extraOpts)+2)
	for k, v := range extraOpts {
		opts[k] = v
	}
	if targetDir != "" {
		opts["dir"] = targetDir
	}
	if parseErr == nil && meta.IsMultiFile && targetDir != strings.TrimSpace(baseDir) {
		if indexOut := buildTorrentIndexOut(meta); indexOut != "" {
			opts["index-out"] = indexOut
		}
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
	committed := m.tryCommitAria2Jobs(client, []string{gid}, func() {
		if replaceID != "" {
			m.reg.Remove(replaceID)
		}
		m.reg.MarkSubmitted(gid)
		m.reg.Upsert(&dl)
	})
	if !committed {
		return core.Download{}, errManagerStopped
	}
	return core.CloneDownload(dl), nil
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
	if !m.tryCommitAria2Jobs(client, []string{gid}, func() {
		m.reg.Remove(placeholderID)
		m.reg.MarkSubmitted(gid)
		m.reg.Upsert(&dl)
	}) {
		return
	}
	m.nudgePoll()
	m.scheduleSave()
	m.notify()
}

func (m *Manager) failMagnet(client Aria2Client, placeholderID, metaGID, errMsg string) {
	cleanupOrphanedAria2GID(client, metaGID)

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
