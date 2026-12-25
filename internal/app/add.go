package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/storage"
)

func (m *Manager) Add(req core.AddRequest) ([]core.Download, error) {
	lines, err := parseAddInput(req.Input, req.DisallowLocalPaths)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return nil, errManagerStopped
	}
	cfg := m.cfg
	a2Client := m.a2Client
	a2Avail := m.health.Aria2Available
	a2Ext := m.health.Aria2External
	ytAvail := m.health.YtDlpAvailable
	ytMsg := m.health.YtDlpMessage
	ytBackend := m.yt
	baseCtx := m.actionContextLocked()
	m.mu.Unlock()

	ytAvail, ytMsg = m.refreshYtHealthIfUnavailable(ytBackend, ytAvail, ytMsg)

	dir := strings.TrimSpace(req.Dir)
	if dir == "" {
		dir = strings.TrimSpace(cfg.DownloadDir)
	}
	outputName := ""
	if len(lines) == 1 {
		outputName = core.SanitizeFileName(req.Media.OutputName)
	}
	reqMedia := req.Media
	reqMedia.OutputName = outputName

	var added []core.Download
	var errs []error
	needPoll := false
	needSched := false
	needSave := false

	for _, item := range lines {
		kind, engine, classErr := core.ClassifySource(item, req.Engine)
		if classErr != nil {
			errs = append(errs, fmt.Errorf("%s: %w", core.SanitizeText(item), classErr))
			continue
		}

		if req.DisallowLocalPaths && (kind == core.SourceTorrentFile || kind == core.SourceMetalinkFile) {
			errs = append(errs, fmt.Errorf("%s: local file paths are only allowed on loopback requests", core.SanitizeText(item)))
			continue
		}

		now := time.Now().UTC()
		if engine == core.EngineAria2 {
			dl, updatedClient, updatedAvail, addErr := m.addAria2Entry(baseCtx, a2Client, a2Avail, a2Ext, item, kind, dir, outputName, cfg, now)
			a2Client = updatedClient
			a2Avail = updatedAvail
			if addErr != nil {
				errs = append(errs, addErr)
				continue
			}
			added = append(added, dl)
			needPoll = true
			needSave = true
			continue
		}

		dl, addErr := m.addYtDlpEntry(ytAvail, ytMsg, item, kind, dir, req, reqMedia, cfg, now)
		if addErr != nil {
			errs = append(errs, addErr)
			continue
		}
		added = append(added, dl)
		needSched = true
		needSave = true
	}

	if needPoll {
		m.nudgePoll()
	}
	if needSched {
		m.triggerSchedule()
	}
	if needSave {
		m.scheduleSave()
	}
	if len(added) > 0 {
		m.notify()
	}

	return added, errors.Join(errs...)
}

func (m *Manager) addAria2Entry(baseCtx context.Context, a2Client Aria2Client, a2Avail bool, a2Ext bool, item string, kind core.SourceKind, dir string, outputName string, cfg core.Config, now time.Time) (core.Download, Aria2Client, bool, error) {
	opCtx, client, cancel, prepareErr := m.prepareAria2Op(baseCtx, a2Client, a2Avail, !a2Ext)
	if prepareErr != nil {
		return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(item), prepareErr)
	}
	a2Client = client
	a2Avail = true

	if kind == core.SourceHTTP && core.IsRemoteTorrentURL(item) {
		data, fetchErr := fetchRemoteTorrent(opCtx, item, cfg)
		if fetchErr != nil {
			cancel()
			return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(item), fetchErr)
		}
		dl, addErr := m.submitTorrentData(opCtx, a2Client, item, core.SourceTorrentFile, dir, data, nil, now, "")
		cancel()
		if addErr != nil {
			return core.Download{}, a2Client, a2Avail, addErr
		}
		return dl, a2Client, a2Avail, nil
	}

	if kind == core.SourceTorrentFile {
		data, readErr := storage.ReadBoundedFile(item, maxTorrentFetchBytes, "torrent file")
		if readErr != nil {
			cancel()
			return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(item), readErr)
		}
		dl, addErr := m.submitTorrentData(opCtx, a2Client, item, kind, dir, data, nil, now, "")
		cancel()
		if addErr != nil {
			return core.Download{}, a2Client, a2Avail, addErr
		}
		return dl, a2Client, a2Avail, nil
	}

	if kind == core.SourceMagnet && !a2Ext && core.MagnetInfoHash(item) != "" {
		dl, magErr := m.addMagnetEntry(opCtx, a2Client, item, dir, now)
		cancel()
		if magErr != nil {
			return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(item), magErr)
		}
		return dl, a2Client, a2Avail, nil
	}

	folderID, folderErr := newJobID("aria2")
	if folderErr != nil {
		cancel()
		return core.Download{}, a2Client, a2Avail, folderErr
	}
	var preMeta core.DirectMetadata
	if kind == core.SourceHTTP && !core.IsRemoteTorrentURL(item) {
		probeCtx, probeCancel := context.WithTimeout(opCtx, 2*time.Second)
		if meta, probeErr := m.ProbeDirect(probeCtx, item); probeErr == nil {
			preMeta = meta
		}
		probeCancel()
	}
	targetDir := jobDownloadDir(dir, folderID)
	gid, addErr := addAria2Item(opCtx, a2Client, item, kind, targetDir, outputName)
	cancel()
	if addErr != nil {
		return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(item), addErr)
	}

	title := initialTitle(item, kind)
	if outputName == "" && preMeta.FileName != "" {
		title = core.SanitizeText(preMeta.FileName)
	}
	dl := core.Download{
		ID:           core.Aria2IDPrefix + gid,
		ExternalID:   gid,
		Source:       item,
		SourceKind:   kind,
		Engine:       core.EngineAria2,
		Title:        title,
		Dir:          targetDir,
		TotalBytes:   preMeta.Size,
		Status:       core.StatusQueued,
		AddedAt:      now,
		UpdatedAt:    now,
		ExternalOnly: false,
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		cleanupOrphanedAria2GID(a2Client, gid)
		return core.Download{}, a2Client, a2Avail, errManagerStopped
	}
	m.reg.MarkSubmitted(gid)
	m.reg.Upsert(&dl)
	m.mu.Unlock()

	return cloneDownload(&dl), a2Client, a2Avail, nil
}

func (m *Manager) refreshYtHealthIfUnavailable(yt YtDlpBackend, avail bool, msg string) (bool, string) {
	if avail || yt == nil {
		return avail, msg
	}
	refreshed := yt.CheckHealth()
	m.mu.Lock()
	m.applyYtHealthLocked(refreshed)
	m.mu.Unlock()
	return refreshed.Available, refreshed.Message
}

func ytUnavailableMessage(msg string) string {
	trimmed := strings.TrimSpace(msg)
	if trimmed == "" {
		return errYtDlpUnavailable.Error()
	}
	return trimmed
}

func cleanupOrphanedAria2GID(client Aria2Client, gid string) {
	if client == nil || gid == "" {
		return
	}
	rmCtx, rmCancel := context.WithTimeout(context.Background(), rpcOpTimeout)
	defer rmCancel()
	_ = client.ForceRemove(rmCtx, gid)
	_ = client.RemoveDownloadResult(rmCtx, gid)
}

func (m *Manager) applyYtHealthLocked(h YtDlpHealth) {
	m.health.YtDlpAvailable = h.Available
	m.health.YtDlpMessage = core.SanitizeText(h.Message)
	m.health.FFmpegAvailable = h.FFmpegAvailable
	m.health.FFmpegMessage = core.SanitizeText(h.FFmpegMessage)
	m.aria2BinOK = h.Aria2OnPath
}

func (m *Manager) addYtDlpEntry(ytAvail bool, ytMsg string, item string, kind core.SourceKind, dir string, req core.AddRequest, reqMedia core.MediaOptions, cfg core.Config, now time.Time) (core.Download, error) {
	if !ytAvail {
		return core.Download{}, fmt.Errorf("%s: %s", core.SanitizeText(item), ytUnavailableMessage(ytMsg))
	}

	id, idErr := newYtDlpID()
	if idErr != nil {
		return core.Download{}, idErr
	}

	media := applyMediaDefaults(reqMedia, req, cfg)
	jobDir := strings.TrimSpace(dir)
	if !media.Playlist {
		folderName := ""
		if base, _ := core.SplitOutputName(media.OutputName); base != "" {
			folderName = base
		} else {
			folderName = id
		}
		jobDir = jobDownloadDir(dir, folderName)
	}
	dl := core.Download{
		ID:           id,
		Source:       item,
		SourceKind:   kind,
		Engine:       core.EngineYtDlp,
		Title:        core.SanitizeText(item),
		Dir:          jobDir,
		Status:       core.StatusQueued,
		Media:        media,
		AddedAt:      now,
		UpdatedAt:    now,
		ExternalOnly: false,
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return core.Download{}, errManagerStopped
	}
	m.reg.Upsert(&dl)
	m.ytState.enqueue(dl.ID)
	m.mu.Unlock()

	return cloneDownload(&dl), nil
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
	yt := m.yt
	cfg := m.cfg
	baseCtx := m.loopCtx
	m.mu.Unlock()

	ytOK, ytMsg = m.refreshYtHealthIfUnavailable(yt, ytOK, ytMsg)

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return core.ProbeResult{}, errManagerStopped
	}
	if !ytOK || yt == nil {
		m.mu.Unlock()
		return core.ProbeResult{}, errors.New(ytUnavailableMessage(ytMsg))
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

func parseAddInput(raw string, disallowLocalPaths bool) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("input cannot be empty")
	}

	if !strings.ContainsAny(trimmed, "\r\n") &&
		!strings.Contains(trimmed, "://") &&
		strings.HasSuffix(strings.ToLower(trimmed), ".txt") {
		if disallowLocalPaths {
			return nil, errors.New("local batch file paths are only allowed on loopback requests")
		}
		if storage.IsRegularFile(trimmed) {
			data, readErr := storage.ReadBoundedFile(trimmed, core.MaxBodyBytes, "batch file")
			if readErr != nil {
				return nil, readErr
			}
			lines := core.ParseBatchLines(string(data))
			if len(lines) == 0 {
				return nil, errors.New("no valid entries found in batch file")
			}
			return lines, nil
		}
	}

	lines := core.ParseBatchLines(raw)
	if len(lines) == 0 {
		return nil, errors.New("no valid entries found in input")
	}
	return lines, nil
}

func addAria2Item(ctx context.Context, client Aria2Client, source string, kind core.SourceKind, dir string, outputName string) (string, error) {
	opts := make(map[string]string)
	if strings.TrimSpace(dir) != "" {
		opts["dir"] = dir
	}
	if kind == core.SourceHTTP && outputName != "" {
		opts["out"] = outputName
	}
	switch kind {
	case core.SourceTorrentFile:
		return client.AddTorrent(ctx, source, opts)
	case core.SourceMetalinkFile:
		return client.AddMetalink(ctx, source, opts)
	default:
		return client.AddURI(ctx, source, opts)
	}
}

func applyMediaDefaults(req core.MediaOptions, flags core.AddRequest, cfg core.Config) core.MediaOptions {
	out := req
	if !flags.UseAria2DownloaderSet {
		out.UseAria2Downloader = cfg.YtDlpUseAria2
	}
	if !flags.SubtitlesSet {
		out.Subtitles = cfg.YtDlpSubtitles
	}
	if out.Preset == "" {
		out.Preset = core.PresetBest
	}
	if strings.TrimSpace(out.AudioFormat) == "" {
		out.AudioFormat = cfg.YtDlpAudioFormat
	}
	if strings.TrimSpace(out.CookiesFile) == "" {
		out.CookiesFile = cfg.YtDlpCookiesFile
	}
	out.OutputName = core.SanitizeFileName(out.OutputName)
	return out
}

func initialTitle(source string, kind core.SourceKind) string {
	if kind == core.SourceMagnet {
		if dn := core.MagnetDisplayName(source); dn != "" {
			return dn
		}
		if hash := core.MagnetInfoHash(source); hash != "" {
			return core.SanitizeText("magnet:" + hash)
		}
	}
	if kind == core.SourceTorrentFile || kind == core.SourceMetalinkFile {
		base := filepath.Base(source)
		if base != "" && base != "." && base != string(filepath.Separator) {
			return core.SanitizeText(base)
		}
	}
	return core.SanitizeText(source)
}

func aria2GID(job *core.Download) string {
	if job == nil {
		return ""
	}
	if gid := strings.TrimSpace(job.ExternalID); gid != "" {
		return gid
	}
	return strings.TrimSpace(strings.TrimPrefix(job.ID, core.Aria2IDPrefix))
}

func jobDownloadDir(baseDir, folderName string) string {
	trimmed := strings.TrimSpace(baseDir)
	folder := strings.TrimSpace(folderName)
	if trimmed == "" || folder == "" {
		return trimmed
	}
	return filepath.Join(trimmed, folder)
}

func newJobID(prefix string) (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate %s job id: %w", prefix, err)
	}
	return prefix + "-" + hex.EncodeToString(b), nil
}

func newYtDlpID() (string, error) {
	return newJobID("ytdlp")
}
