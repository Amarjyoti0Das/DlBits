package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
)

type pendingMediaMerge struct {
	videoGID  string
	audioGID  string
	videoFile string
	audioFile string
	outputExt string
	title     string
	dir       string
	merging   bool
	cancel    context.CancelFunc
}

func appendCappedLog(lines []string, clean string) []string {
	return core.CapLogTail(append(lines, clean))
}

func sanitizeAndCapLog(lines []string) []string {
	if len(lines) == 0 {
		return nil
	}
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		clean := core.SanitizeText(line)
		if clean != "" {
			out = append(out, clean)
		}
	}
	return core.CapLogTail(out)
}

func (m *Manager) registerPendingMergeLocked(pm *pendingMediaMerge) {
	if m.merges == nil {
		m.merges = make(map[string]*pendingMediaMerge)
	}
	m.merges[pm.videoGID] = pm
}

func (m *Manager) reconstructPendingMergesLocked() {
	if m.merges == nil {
		m.merges = make(map[string]*pendingMediaMerge)
	}
	matchedVideos := make(map[string]bool)
	for _, video := range m.reg.All() {
		if video.Engine != core.EngineAria2 || video.MergeRole != "video" || strings.TrimSpace(video.ExternalID) == "" {
			continue
		}
		if video.MergePeerID == "" || matchedVideos[video.ExternalID] {
			continue
		}
		if _, exists := m.merges[video.ExternalID]; exists {
			continue
		}
		audio, ok := m.reg.Get(video.MergePeerID)
		if !ok || audio.Engine != core.EngineAria2 || strings.TrimSpace(audio.ExternalID) == "" {
			continue
		}
		outputExt := strings.TrimSpace(video.MergeOutputExt)
		if outputExt == "" {
			outputExt = strings.TrimSpace(video.Media.VideoFormat)
		}
		if outputExt == "" {
			outputExt = strings.TrimSpace(m.cfgSvc.Current().YtDlpVideoFormat)
		}
		pm := &pendingMediaMerge{
			videoGID:  video.ExternalID,
			audioGID:  audio.ExternalID,
			outputExt: core.NormalizeVideoFormat(outputExt),
			title:     video.Title,
			dir:       video.Dir,
		}
		if pm.dir == "" {
			pm.dir = audio.Dir
		}
		if len(video.Files) > 0 {
			pm.videoFile = video.Files[0]
		}
		if len(audio.Files) > 0 {
			pm.audioFile = audio.Files[0]
		}
		m.registerPendingMergeLocked(pm)
		matchedVideos[video.ExternalID] = true
	}
	for _, audio := range m.reg.All() {
		if audio.Engine != core.EngineAria2 || audio.ParentID == "" || strings.TrimSpace(audio.ExternalID) == "" {
			continue
		}
		if !strings.HasSuffix(audio.Title, " (audio)") {
			continue
		}
		videoTitle := strings.TrimSuffix(audio.Title, " (audio)")
		for _, video := range m.reg.All() {
			if video.Engine != core.EngineAria2 || video.ParentID != audio.ParentID {
				continue
			}
			if strings.TrimSpace(video.ExternalID) == "" || video.ExternalID == audio.ExternalID {
				continue
			}
			if matchedVideos[video.ExternalID] {
				continue
			}
			if video.Title != videoTitle {
				continue
			}
			if _, exists := m.merges[video.ExternalID]; exists {
				break
			}
			if len(video.Files) > 0 && len(audio.Files) == 0 && !strings.Contains(filepath.Base(video.Files[0]), ".fvideo") {
				continue
			}
			outputExt := strings.TrimSpace(video.Media.VideoFormat)
			if outputExt == "" {
				outputExt = strings.TrimSpace(m.cfgSvc.Current().YtDlpVideoFormat)
			}
			pm := &pendingMediaMerge{
				videoGID:  video.ExternalID,
				audioGID:  audio.ExternalID,
				outputExt: core.NormalizeVideoFormat(outputExt),
				title:     videoTitle,
				dir:       video.Dir,
			}
			if pm.dir == "" {
				pm.dir = audio.Dir
			}
			if len(video.Files) > 0 {
				pm.videoFile = video.Files[0]
			}
			if len(audio.Files) > 0 {
				pm.audioFile = audio.Files[0]
			}
			m.registerPendingMergeLocked(pm)
			matchedVideos[video.ExternalID] = true
			break
		}
	}
}

func (m *Manager) checkPendingMerges(parentCtx context.Context) {
	type mergeRun struct {
		item   *pendingMediaMerge
		ctx    context.Context
		cancel context.CancelFunc
	}
	var ready []mergeRun
	m.mu.Lock()
	yt := m.ytDlp
	for _, pm := range m.merges {
		if pm.merging {
			continue
		}
		vJob, vOK := m.reg.Get(core.Aria2IDPrefix + pm.videoGID)
		aJob, aOK := m.reg.Get(core.Aria2IDPrefix + pm.audioGID)
		if !vOK || !aOK {
			continue
		}
		if vJob.Status == core.StatusCompleted && aJob.Status == core.StatusCompleted {
			pm.merging = true
			mergeCtx, cancel := context.WithCancel(parentCtx)
			pm.cancel = cancel
			if len(vJob.Files) > 0 {
				pm.videoFile = vJob.Files[0]
			} else if pm.videoFile != "" {
				pm.videoFile = filepath.Join(pm.dir, filepath.Base(pm.videoFile))
			}
			if len(aJob.Files) > 0 {
				pm.audioFile = aJob.Files[0]
			} else if pm.audioFile != "" {
				pm.audioFile = filepath.Join(pm.dir, filepath.Base(pm.audioFile))
			}
			ready = append(ready, mergeRun{item: pm, ctx: mergeCtx, cancel: cancel})
		}
	}
	m.mu.Unlock()

	if len(ready) == 0 {
		return
	}
	var ffmpegPath string
	var ffErr error
	if yt == nil {
		ffErr = errors.New("yt-dlp backend not configured")
	} else {
		ffmpegPath, ffErr = yt.FFmpegPath()
	}
	for _, run := range ready {
		m.wg.Add(1)
		go func(run mergeRun, ffErr error) {
			defer m.wg.Done()
			defer run.cancel()
			m.runMediaMerge(run.ctx, ffmpegPath, ffErr, run.item)
		}(run, ffErr)
	}
}

func (m *Manager) runMediaMerge(ctx context.Context, ffmpegPath string, ffErr error, pm *pendingMediaMerge) {
	vID := core.Aria2IDPrefix + pm.videoGID
	aID := core.Aria2IDPrefix + pm.audioGID
	if ffErr != nil {
		m.finishMediaMerge(vID, aID, pm.videoGID, "", ffErr)
		return
	}
	if pm.videoFile == "" || pm.audioFile == "" {
		m.finishMediaMerge(vID, aID, pm.videoGID, "", os.ErrNotExist)
		return
	}
	outPath := ytdlp.MergedOutputPath(pm.videoFile, pm.audioFile, pm.outputExt)
	onLog := func(line string) {
		clean := core.SanitizeText(line)
		if clean == "" {
			return
		}
		m.mu.Lock()
		parentID := ""
		if job, ok := m.reg.Get(vID); ok {
			m.appendJobLogLocked(job, clean)
			parentID = job.ParentID
			if merging, pct, matched := core.ParseYtDlpMergeStatus(clean); matched {
				job.IsMerging = merging
				job.MergeProgress = pct
			}
		}
		if parentID != "" {
			m.refreshGroupLocked(parentID, time.Now().UTC())
		}
		m.mu.Unlock()
		m.notify()
	}
	onLog(core.StatusMergingProgress)
	err := ytdlp.MergeStreams(ctx, ffmpegPath, pm.videoFile, pm.audioFile, outPath, onLog)
	if err == nil {
		if info, statErr := os.Stat(outPath); statErr != nil || info.Size() == 0 {
			err = errors.New("merged output file is missing or empty")
		}
	}
	if err == nil {
		onLog("Merge complete")
		_ = os.Remove(pm.videoFile)
		_ = os.Remove(pm.audioFile)
	} else {
		_ = os.Remove(outPath)
	}
	m.finishMediaMerge(vID, aID, pm.videoGID, outPath, err)
}

func (m *Manager) finishMediaMerge(vID, aID, keyGID, outPath string, err error) {
	m.mu.Lock()
	delete(m.merges, keyGID)
	groupID := ""
	if job, ok := m.reg.Get(vID); ok {
		groupID = job.ParentID
		job.IsMerging = false
		job.MergeProgress = nil
		if err != nil {
			if errors.Is(err, context.Canceled) {
				job.Status = core.StatusCanceled
				job.ErrorMessage = ""
			} else {
				job.Status = core.StatusFailed
				job.ErrorMessage = core.SanitizeText(err.Error())
			}
		} else if strings.TrimSpace(outPath) != "" {
			job.Files = []string{outPath}
			job.Status = core.StatusCompleted
			job.Progress = 100
		}
		m.reg.MarkDirty(vID)
	}
	if err == nil {
		if audio, ok := m.reg.Get(aID); ok && audio.ParentID != "" {
			audio.Files = nil
			m.reg.MarkDirty(aID)
		} else {
			m.reg.Remove(aID)
		}
	}
	if groupID != "" {
		m.refreshGroupLocked(groupID, time.Now().UTC())
	}
	m.mu.Unlock()
	m.scheduleSave()
	m.emitEvent(core.SSEEventSpecJobUpdated, vID, nil)
	if err == nil && groupID == "" {
		m.emitEvent(core.SSEEventSpecJobRemoved, aID, nil)
	}
	m.notify()
}
