package app

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/fsutil"
)

type addItemContext struct {
	item          string
	kind          core.SourceKind
	parentID      string
	targetDir     string
	dir           string
	outputName    string
	preTitle      string
	preTotalBytes int64
	preFormat     string
	cfg           core.Config
	now           time.Time
}

type addTargetOptions struct {
	explicitDir   bool
	dir           string
	outputName    string
	preTitle      string
	preFormat     string
	preTotalBytes int64
	media         core.MediaOptions
}

func resolveAddTarget(req core.AddRequest, cfg core.Config, lineCount int) (addTargetOptions, error) {
	if req.DisallowLocalPaths && strings.TrimSpace(req.Media.CookiesFile) != "" {
		return addTargetOptions{}, errors.New("cookies_file is only allowed on loopback requests")
	}
	explicitDir := strings.TrimSpace(req.Dir) != ""
	dir := strings.TrimSpace(req.Dir)
	if dir == "" {
		dir = strings.TrimSpace(cfg.DownloadDir)
	}
	if req.DisallowLocalPaths && explicitDir && !IsPathConfinedToDir(cfg.DownloadDir, dir) {
		return addTargetOptions{}, errors.New("download directory must be within configured download_dir on non-loopback requests")
	}
	opts := addTargetOptions{
		explicitDir: explicitDir,
		dir:         dir,
		media:       req.Media,
	}
	if lineCount == 1 {
		opts.outputName = core.SanitizeFileName(req.Media.OutputName)
		opts.preTitle = core.SanitizeText(strings.TrimSpace(req.Title))
		opts.preFormat = core.SanitizeText(strings.TrimSpace(req.Format))
		if req.TotalBytes > 0 {
			opts.preTotalBytes = req.TotalBytes
		}
	}
	opts.media.OutputName = opts.outputName
	return opts, nil
}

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
	cfg := m.cfgSvc.Current()
	a2Client := m.aria2Client
	a2Avail := m.health.Aria2Available
	a2Ext := m.health.Aria2External
	ytAvail := m.health.YtDlpAvailable
	ytMsg := m.health.YtDlpMessage
	ytBackend := m.ytDlp
	baseCtx := m.actionContextLocked()
	m.mu.Unlock()

	ytAvail, ytMsg = m.refreshYtDlpHealthIfUnavailable(ytBackend, ytAvail, ytMsg)

	target, err := resolveAddTarget(req, cfg, len(lines))
	if err != nil {
		return nil, err
	}

	var added []core.Download
	var errs []error
	needPoll := false
	needSave := false

	for _, item := range lines {
		kind, engine, classErr := core.ClassifySource(item, req.Engine)
		if classErr != nil {
			errs = append(errs, fmt.Errorf("%s: %w", core.SanitizeText(item), classErr))
			continue
		}

		if req.DisallowLocalPaths && isLocalSourceKind(kind) {
			errs = append(errs, fmt.Errorf("%s: local file paths are only allowed on loopback requests", core.SanitizeText(item)))
			continue
		}

		itemDir, itemMedia, dec := m.applyRoutingRules(item, kind, target.dir, target.media, target.explicitDir)
		if engine == core.EngineYtDlp && core.IsPlaylistURL(item) {
			itemMedia.Playlist = true
		}
		if req.DisallowLocalPaths && strings.TrimSpace(itemDir) != "" && !IsPathConfinedToDir(cfg.DownloadDir, itemDir) {
			errs = append(errs, fmt.Errorf("%s: download directory must be within configured download_dir on non-loopback requests", core.SanitizeText(item)))
			continue
		}
		itemCtx := addItemContext{
			item:          item,
			kind:          kind,
			dir:           itemDir,
			outputName:    target.outputName,
			preTitle:      target.preTitle,
			preTotalBytes: target.preTotalBytes,
			preFormat:     target.preFormat,
			cfg:           cfg,
			now:           time.Now().UTC(),
		}
		var dl core.Download
		var addErr error
		if engine == core.EngineAria2 {
			var updatedClient Aria2Client
			var updatedAvail bool
			dl, updatedClient, updatedAvail, addErr = m.addAria2Entry(baseCtx, a2Client, a2Avail, a2Ext, itemCtx)
			a2Client = updatedClient
			a2Avail = updatedAvail
			if addErr == nil {
				needPoll = true
			}
		} else {
			if itemMedia.Playlist {
				dl, a2Client, a2Avail, addErr = m.addYtDlpPlaylist(ytDlpAddParams{
					baseCtx:   baseCtx,
					a2Client:  a2Client,
					a2Avail:   a2Avail,
					a2Ext:     a2Ext,
					ytBackend: ytBackend,
					ytAvail:   ytAvail,
					ytMsg:     ytMsg,
					item:      itemCtx,
					req:       req,
					media:     itemMedia,
				})
			} else {
				var updatedClient Aria2Client
				var updatedAvail bool
				dl, updatedClient, updatedAvail, addErr = m.addYtDlpEntry(ytDlpAddParams{
					baseCtx:   baseCtx,
					a2Client:  a2Client,
					a2Avail:   a2Avail,
					a2Ext:     a2Ext,
					ytBackend: ytBackend,
					ytAvail:   ytAvail,
					ytMsg:     ytMsg,
					item:      itemCtx,
					req:       req,
					media:     itemMedia,
				})
				a2Client = updatedClient
				a2Avail = updatedAvail
			}
			hasRunnableSubtasks := false
			for _, sub := range dl.Subfiles {
				if sub.Status != core.StatusFailed && sub.Status != core.StatusCanceled {
					hasRunnableSubtasks = true
					break
				}
			}
			if addErr == nil || hasRunnableSubtasks {
				needPoll = true
			}
		}
		if addErr != nil {
			errs = append(errs, addErr)
			if dl.ID == "" {
				continue
			}
		}
		m.applyRoutingDecision(&dl, dec)
		added = append(added, dl)
		m.fireHooks(core.HookOnAdded, dl)
		needSave = true
	}

	if len(added) > 0 {
		for i := range added {
			m.emitEvent(core.SSEEventSpecJobAdded, added[i].ID, nil)
			added[i].LogTail = m.appendJobLog(added[i].ID, "Download added")
		}
	}
	if needPoll {
		m.nudgePoll()
	}
	if needSave {
		m.scheduleSave()
	}
	if len(added) > 0 {
		m.notify()
	}

	return added, errors.Join(errs...)
}

func (m *Manager) applyRoutingDecision(dl *core.Download, dec core.RoutingDecision) {
	if dec.Category == "" && len(dec.Tags) == 0 && dec.SpeedLimit <= 0 {
		return
	}
	m.mu.Lock()
	if stored, ok := m.reg.Get(dl.ID); ok {
		if dec.Category != "" {
			stored.Category = dec.Category
			dl.Category = dec.Category
		}
		if len(dec.Tags) > 0 {
			stored.Tags = append([]string(nil), dec.Tags...)
			dl.Tags = append([]string(nil), dec.Tags...)
		}
		if dec.SpeedLimit > 0 {
			stored.SpeedLimit = dec.SpeedLimit
			dl.SpeedLimit = dec.SpeedLimit
		}
		m.reg.Upsert(stored)
	}
	m.mu.Unlock()
}

func parseAddInput(raw string, disallowLocalPaths bool) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil, errors.New("input cannot be empty")
	}

	if !strings.ContainsAny(trimmed, "\r\n") && core.IsBatchFilePath(trimmed) {
		if disallowLocalPaths {
			return nil, errors.New("local batch file paths are only allowed on loopback requests")
		}
		if fsutil.IsRegularFile(trimmed) {
			data, readErr := fsutil.ReadBoundedFile(trimmed, core.MaxBodyBytes, "batch file")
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
