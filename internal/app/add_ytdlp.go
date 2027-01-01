package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
)

func (m *Manager) refreshYtDlpHealthIfUnavailable(yt YtDlpBackend, avail bool, msg string) (bool, string) {
	if avail || yt == nil {
		return avail, msg
	}
	refreshed := yt.CheckHealth()
	m.mu.Lock()
	m.applyYtDlpHealthLocked(refreshed)
	m.mu.Unlock()
	return refreshed.Available, refreshed.Message
}

func ytDlpUnavailableMessage(msg string) string {
	trimmed := strings.TrimSpace(msg)
	if trimmed == "" {
		return errYtDlpUnavailable.Error()
	}
	return trimmed
}

func (m *Manager) applyYtDlpHealthLocked(h YtDlpHealth) {
	m.health.YtDlpAvailable = h.Available
	m.health.YtDlpMessage = core.SanitizeText(h.Message)
	m.health.FFmpegAvailable = h.FFmpegAvailable
	m.health.FFmpegMessage = core.SanitizeText(h.FFmpegMessage)
	m.aria2BinOK = h.Aria2OnPath
}

type ytDlpAddParams struct {
	baseCtx   context.Context
	a2Client  Aria2Client
	a2Avail   bool
	a2Ext     bool
	ytBackend YtDlpBackend
	ytAvail   bool
	ytMsg     string
	item      addItemContext
	req       core.AddRequest
	media     core.MediaOptions
}

func (m *Manager) tryCommitAria2Jobs(client Aria2Client, gids []string, commit func()) bool {
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		for _, gid := range gids {
			cleanupOrphanedAria2GID(client, gid)
		}
		return false
	}
	commit()
	m.mu.Unlock()
	return true
}

func newAria2Download(gid, parentID string, ic addItemContext, title, dir string, totalBytes int64, format string, media core.MediaOptions) core.Download {
	return core.Download{
		ID:           core.Aria2IDPrefix + gid,
		ParentID:     parentID,
		ExternalID:   gid,
		Source:       ic.item,
		SourceKind:   ic.kind,
		Engine:       core.EngineAria2,
		Title:        title,
		Dir:          dir,
		TotalBytes:   totalBytes,
		Format:       format,
		Media:        media,
		Status:       core.StatusQueued,
		AddedAt:      ic.now,
		UpdatedAt:    ic.now,
		ExternalOnly: false,
	}
}

func playlistEntryTitle(entry core.PlaylistEntry) string {
	if title := strings.TrimSpace(entry.Title); title != "" {
		return title
	}
	if id := strings.TrimSpace(entry.ID); id != "" {
		return id
	}
	return fmt.Sprintf("Entry %d", entry.Index)
}

func (m *Manager) addYtDlpEntry(p ytDlpAddParams) (core.Download, Aria2Client, bool, error) {
	baseCtx := p.baseCtx
	a2Client := p.a2Client
	a2Avail := p.a2Avail
	a2Ext := p.a2Ext
	ytBackend := p.ytBackend
	ytAvail := p.ytAvail
	ytMsg := p.ytMsg
	ic := p.item
	req := p.req
	reqMedia := p.media

	if !ytAvail || ytBackend == nil {
		return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %s", core.SanitizeText(ic.item), ytDlpUnavailableMessage(ytMsg))
	}

	media := applyMediaDefaults(reqMedia, req, ic.cfg)
	resolved, err := ytBackend.Resolve(baseCtx, ic.item, media, ic.cfg)
	if err != nil {
		return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(ic.item), err)
	}

	targetDir := ic.targetDir
	if targetDir == "" {
		folderID, folderErr := newJobID("media")
		if folderErr != nil {
			return core.Download{}, a2Client, a2Avail, folderErr
		}
		targetDir = jobDownloadDir(ic.dir, folderID)
	}

	title := resolved.Title
	if ic.preTitle != "" {
		title = ic.preTitle
	} else if media.OutputName != "" {
		title = core.SanitizeText(media.OutputName)
	}

	if resolved.IsManifest && resolved.ManifestURL != "" {
		return m.addHLSStream(p, resolved, targetDir, title, media)
	}

	opCtx, client, cancel, prepareErr := m.prepareAria2Op(baseCtx, a2Client, a2Avail, !a2Ext)
	if prepareErr != nil {
		return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(ic.item), prepareErr)
	}
	defer cancel()
	a2Client = client
	a2Avail = true

	if resolved.NeedsMerge && resolved.Video != nil && resolved.Audio != nil {
		parentID := ic.parentID
		isGroupRoot := parentID == ""
		if isGroupRoot {
			groupID, groupErr := newJobID("group")
			if groupErr != nil {
				return core.Download{}, a2Client, a2Avail, groupErr
			}
			parentID = groupID
		}
		vOpts := ytdlp.Aria2OptionsForStreamWithConfig(*resolved.Video, targetDir, ic.cfg, true)
		vGID, err := a2Client.AddURI(opCtx, resolved.Video.URL, vOpts)
		if err != nil {
			return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(ic.item), err)
		}
		aOpts := ytdlp.Aria2OptionsForStreamWithConfig(*resolved.Audio, targetDir, ic.cfg, true)
		aGID, err := a2Client.AddURI(opCtx, resolved.Audio.URL, aOpts)
		if err != nil {
			cleanupOrphanedAria2GID(a2Client, vGID)
			return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(ic.item), err)
		}
		totalBytes := resolved.Video.Filesize + resolved.Audio.Filesize
		if totalBytes <= 0 {
			totalBytes = ic.preTotalBytes
		}
		videoBytes := resolved.Video.Filesize
		if videoBytes <= 0 && totalBytes > resolved.Audio.Filesize {
			videoBytes = totalBytes - resolved.Audio.Filesize
		}
		if videoBytes <= 0 {
			videoBytes = totalBytes
		}
		formatLabel := resolved.Video.FormatID + "+" + resolved.Audio.FormatID
		if ic.preFormat != "" {
			formatLabel = ic.preFormat
		}
		vDL := newAria2Download(vGID, parentID, ic, title, targetDir, videoBytes, formatLabel, media)
		aDL := newAria2Download(aGID, parentID, ic, title+" (audio)", targetDir, resolved.Audio.Filesize, resolved.Audio.FormatID, media)
		vDL.MergeRole = "video"
		vDL.MergePeerID = aDL.ID
		vDL.MergeOutputExt = resolved.OutputExt
		aDL.MergeRole = "audio"
		aDL.MergePeerID = vDL.ID
		aDL.MergeOutputExt = resolved.OutputExt
		var result core.Download
		committed := m.tryCommitAria2Jobs(a2Client, []string{vGID, aGID}, func() {
			m.reg.MarkSubmitted(vGID)
			m.reg.MarkSubmitted(aGID)
			m.reg.Upsert(&vDL)
			m.reg.Upsert(&aDL)
			if isGroupRoot {
				group := core.Download{
					ID:         parentID,
					IsGroup:    true,
					Source:     ic.item,
					SourceKind: ic.kind,
					Engine:     core.EngineAria2,
					Title:      title,
					Dir:        targetDir,
					TotalBytes: totalBytes,
					Format:     formatLabel,
					Media:      media,
					Status:     core.StatusQueued,
					AddedAt:    ic.now,
					UpdatedAt:  ic.now,
				}
				m.reg.Upsert(&group)
				m.refreshGroupLocked(parentID, ic.now)
			}
			m.registerPendingMergeLocked(&pendingMediaMerge{
				videoGID:  vGID,
				audioGID:  aGID,
				videoFile: resolved.Video.Filename,
				audioFile: resolved.Audio.Filename,
				outputExt: resolved.OutputExt,
				title:     title,
				dir:       targetDir,
			})
			if isGroupRoot {
				group, _ := m.reg.Get(parentID)
				result = m.downloadViewLocked(group)
			} else {
				result = core.CloneDownload(vDL)
			}
		})
		if !committed {
			return core.Download{}, a2Client, a2Avail, errManagerStopped
		}
		return result, a2Client, a2Avail, nil
	}

	stream := resolved.Video
	if stream == nil {
		stream = resolved.Audio
	}
	if stream == nil {
		return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: no resolved stream URL", core.SanitizeText(ic.item))
	}
	opts := ytdlp.Aria2OptionsForStreamWithConfig(*stream, targetDir, ic.cfg, false)
	gid, err := a2Client.AddURI(opCtx, stream.URL, opts)
	if err != nil {
		return core.Download{}, a2Client, a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(ic.item), err)
	}
	totalBytes := stream.Filesize
	if totalBytes <= 0 {
		totalBytes = ic.preTotalBytes
	}
	formatLabel := stream.FormatID
	if ic.preFormat != "" {
		formatLabel = ic.preFormat
	}
	dl := newAria2Download(gid, ic.parentID, ic, title, targetDir, totalBytes, formatLabel, media)
	committed := m.tryCommitAria2Jobs(a2Client, []string{gid}, func() {
		m.reg.MarkSubmitted(gid)
		m.reg.Upsert(&dl)
	})
	if !committed {
		return core.Download{}, a2Client, a2Avail, errManagerStopped
	}
	return core.CloneDownload(dl), a2Client, a2Avail, nil
}

func (m *Manager) addYtDlpPlaylist(p ytDlpAddParams) (core.Download, Aria2Client, bool, error) {
	if !p.ytAvail || p.ytBackend == nil {
		return core.Download{}, p.a2Client, p.a2Avail, fmt.Errorf("%s: %s", core.SanitizeText(p.item.item), ytDlpUnavailableMessage(p.ytMsg))
	}
	prober, ok := p.ytBackend.(playlistProber)
	if !ok {
		return core.Download{}, p.a2Client, p.a2Avail, fmt.Errorf("%s: playlist probing is unavailable", core.SanitizeText(p.item.item))
	}
	playlist, err := prober.ProbePlaylist(p.baseCtx, p.item.item, p.item.cfg)
	if err != nil {
		return core.Download{}, p.a2Client, p.a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(p.item.item), err)
	}
	if len(playlist.Entries) == 0 {
		return core.Download{}, p.a2Client, p.a2Avail, fmt.Errorf("%s: playlist contains no downloadable entries", core.SanitizeText(p.item.item))
	}
	groupID, err := newJobID("group")
	if err != nil {
		return core.Download{}, p.a2Client, p.a2Avail, err
	}
	title := playlist.Title
	if p.item.preTitle != "" {
		title = p.item.preTitle
	} else if p.item.outputName != "" {
		title = p.item.outputName
	}
	if title == "" {
		title = initialTitle(p.item.item, p.item.kind)
	}
	targetDir := jobDownloadDir(p.item.dir, core.SanitizeFileName(title))
	parent := core.Download{
		ID:         groupID,
		IsGroup:    true,
		Source:     p.item.item,
		SourceKind: p.item.kind,
		Engine:     core.EngineAria2,
		Title:      core.SanitizeText(title),
		Dir:        targetDir,
		Media:      p.media,
		Status:     core.StatusQueued,
		AddedAt:    p.item.now,
		UpdatedAt:  p.item.now,
	}
	var errs []error
	for _, entry := range playlist.Entries {
		entryURL, ok := playlistEntryURL(entry)
		if !ok {
			err := fmt.Errorf("playlist entry %d has no direct webpage URL", entry.Index)
			m.addFailedPlaylistSubtask(groupID, p.item, entry, err)
			errs = append(errs, err)
			continue
		}
		entryTitle := playlistEntryTitle(entry)
		item := p.item
		item.item = entryURL
		item.kind = core.SourceMediaURL
		item.parentID = groupID
		item.targetDir = targetDir
		item.preTitle = core.SanitizeText(entryTitle)
		item.preTotalBytes = 0
		item.preFormat = ""
		media := p.media
		media.Playlist = false
		media.OutputName = ""
		_, client, avail, addErr := m.addYtDlpEntry(ytDlpAddParams{
			baseCtx: p.baseCtx, a2Client: p.a2Client, a2Avail: p.a2Avail, a2Ext: p.a2Ext,
			ytBackend: p.ytBackend, ytAvail: p.ytAvail, ytMsg: p.ytMsg, item: item, req: p.req, media: media,
		})
		p.a2Client, p.a2Avail = client, avail
		if addErr != nil {
			m.addFailedPlaylistSubtask(groupID, p.item, entry, addErr)
			errs = append(errs, groupSubtaskError(fmt.Sprint(entry.Index), addErr))
			continue
		}
	}
	m.mu.Lock()
	if m.stopped {
		children := m.groupChildrenLocked(groupID)
		gids := make([]string, 0, len(children))
		for _, child := range children {
			m.reg.Remove(child.ID)
			m.clearJobSpeedLocked(child.ID)
			if child.Engine == core.EngineAria2 && child.ExternalID != "" {
				gids = append(gids, child.ExternalID)
				m.reg.UnmarkSubmitted(child.ExternalID)
				delete(m.merges, child.ExternalID)
			}
		}
		m.mu.Unlock()
		for _, gid := range gids {
			cleanupOrphanedAria2GID(p.a2Client, gid)
		}
		return core.Download{}, p.a2Client, p.a2Avail, errManagerStopped
	}
	m.reg.Upsert(&parent)
	m.refreshGroupLocked(groupID, p.item.now)
	result := m.downloadViewLocked(&parent)
	m.mu.Unlock()
	return result, p.a2Client, p.a2Avail, errors.Join(errs...)
}

func playlistEntryURL(entry core.PlaylistEntry) (string, bool) {
	entryURL := strings.TrimSpace(entry.URL)
	parsed, err := url.Parse(entryURL)
	if err == nil && (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != "" {
		return entryURL, true
	}
	if strings.Contains(strings.ToLower(entry.ExtractorKey), "youtube") && strings.TrimSpace(entry.ID) != "" {
		return "https://www.youtube.com/watch?v=" + url.QueryEscape(strings.TrimSpace(entry.ID)), true
	}
	return entryURL, false
}

func (m *Manager) addFailedPlaylistSubtask(parentID string, ic addItemContext, entry core.PlaylistEntry, err error) {
	title := playlistEntryTitle(entry)
	dl := core.Download{
		ID:           fmt.Sprintf("%s:entry-%d", parentID, entry.Index),
		ParentID:     parentID,
		Source:       entry.URL,
		SourceKind:   core.SourceMediaURL,
		Engine:       core.EngineYtDlp,
		Title:        core.SanitizeText(title),
		Dir:          ic.targetDir,
		Status:       core.StatusFailed,
		ErrorMessage: core.SanitizeText(err.Error()),
		AddedAt:      ic.now,
		UpdatedAt:    ic.now,
	}
	m.mu.Lock()
	m.reg.Upsert(&dl)
	m.mu.Unlock()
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
	if strings.TrimSpace(out.VideoFormat) == "" {
		out.VideoFormat = core.NormalizeVideoFormat(cfg.YtDlpVideoFormat)
	} else {
		out.VideoFormat = core.NormalizeVideoFormat(out.VideoFormat)
	}
	if strings.TrimSpace(out.CookiesFile) == "" {
		out.CookiesFile = cfg.YtDlpCookiesFile
	}
	out.OutputName = core.SanitizeFileName(out.OutputName)
	return out
}
