package ytdlp

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func splitDualStreamFormats(media core.MediaOptions) (string, string, bool) {
	if media.Playlist {
		return "", "", false
	}
	preset := resolvePreset(media)
	if rule, ok := presetFormatRuleFor(preset); ok {
		videoFmt := rule.video
		if strings.Contains(videoFmt, "[height<=") {
			videoFmt += "/bv*"
		}
		return videoFmt, rule.audio, true
	}
	if preset == core.PresetCustom {
		if err := core.ValidateFormatID(media.FormatID); err != nil {
			return "", "", false
		}
		if strings.Count(media.FormatID, "+") != 1 {
			return "", "", false
		}
		v, a, ok := strings.Cut(media.FormatID, "+")
		v = strings.TrimSpace(v)
		a = strings.TrimSpace(a)
		if !ok || v == "" || a == "" {
			return "", "", false
		}
		return v, a, true
	}
	return "", "", false
}

type parallelStreams struct {
	runner      *Runner
	ctx         context.Context
	mergeCtx    context.Context
	mergeCancel context.CancelFunc
	job         core.Download
	cfg         core.Config
	aria2BinOK  bool
	ffmpegPath  string
	cb          Callbacks
	h           *Handle

	mu                sync.Mutex
	title             string
	files             [2]string
	streamErrs        [2]error
	anyPaused         bool
	anyCanceled       bool
	siblingAborted    bool
	formatUnavailable bool
	remaining         int
	maxProgress       float64
	subs              []core.Subfile
}

func (r *Runner) startParallelStreams(ctx context.Context, job core.Download, cfg core.Config, aria2BinOK bool, videoFmt, audioFmt, videoOutput, audioOutput, ffmpegPath string, cb Callbacks) (*Handle, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	mergeCtx, mergeCancel := context.WithCancel(ctx)
	p := &parallelStreams{
		runner:      r,
		ctx:         ctx,
		mergeCtx:    mergeCtx,
		mergeCancel: mergeCancel,
		job:         job,
		cfg:         cfg,
		aria2BinOK:  aria2BinOK,
		ffmpegPath:  ffmpegPath,
		cb:          cb,
		h: &Handle{
			mergeCancel: mergeCancel,
			exited:      make(chan struct{}),
			done:        make(chan struct{}),
		},
		remaining: 2,
		subs: []core.Subfile{
			{ID: "video", Title: "Video stream", Kind: "video", Status: core.StatusActive},
			{ID: "audio", Title: "Audio stream", Kind: "audio", Status: core.StatusActive},
		},
	}

	videoJob := job
	videoJob.Media.Playlist = false

	audioJob := job
	audioJob.Media.Playlist = false
	audioJob.Media.Subtitles = false

	videoHandle, err := r.startSingle(ctx, videoJob, cfg, aria2BinOK, videoFmt, videoOutput, p.childCallbacks(0, "Video"))
	if err != nil {
		mergeCancel()
		return nil, err
	}
	audioHandle, err := r.startSingle(ctx, audioJob, cfg, aria2BinOK, audioFmt, audioOutput, p.childCallbacks(1, "Audio"))
	if err != nil {
		mergeCancel()
		_ = videoHandle.Cancel()
		_ = videoHandle.Wait()
		return nil, err
	}

	p.h.mu.Lock()
	p.h.children = []*Handle{videoHandle, audioHandle}
	p.h.mu.Unlock()

	p.mu.Lock()
	aborted := p.siblingAborted
	p.mu.Unlock()
	if aborted {
		go func() {
			_ = videoHandle.Cancel()
			_ = audioHandle.Cancel()
		}()
	}

	if cb.OnSubfiles != nil {
		p.mu.Lock()
		subsCopy := append([]core.Subfile(nil), p.subs...)
		p.mu.Unlock()
		cb.OnSubfiles(subsCopy)
	}

	return p.h, nil
}

func (p *parallelStreams) childCallbacks(idx int, label string) Callbacks {
	return Callbacks{
		OnProgress: func(progress core.YtDlpProgress) {
			p.onChildProgress(idx, progress)
		},
		OnFile: func(path string) {
			p.onChildFile(idx, label, path)
		},
		OnLog: func(line string) {
			p.onChildLog(idx, label, line)
		},
		OnDone: func(err error, paused bool, canceled bool) {
			p.onChildDone(idx, err, paused, canceled)
		},
	}
}

func (p *parallelStreams) emitSnapshot() {
	p.mu.Lock()
	subsCopy := append([]core.Subfile(nil), p.subs...)
	var dlSum, totalSum, speedSum int64
	var maxETA time.Duration
	allTotalsKnown := len(p.subs) > 0
	for _, sf := range p.subs {
		dlSum += sf.CompletedBytes
		totalSum += sf.TotalBytes
		speedSum += sf.DownloadSpeed
		if sf.ETA > maxETA {
			maxETA = sf.ETA
		}
		if sf.TotalBytes <= 0 && sf.Status != core.StatusCompleted {
			allTotalsKnown = false
		}
	}
	reportedTotal := totalSum
	var pct float64
	if allTotalsKnown && totalSum > 0 {
		pct = core.ClampProgress((float64(dlSum) / float64(totalSum)) * 100.0)
	} else {
		reportedTotal = 0
	}
	if pct < p.maxProgress {
		pct = p.maxProgress
	} else {
		p.maxProgress = pct
	}
	curTitle := p.title
	p.mu.Unlock()

	if p.cb.OnSubfiles != nil {
		p.cb.OnSubfiles(subsCopy)
	}
	if p.cb.OnProgress != nil {
		p.cb.OnProgress(core.YtDlpProgress{
			Status:          "downloading",
			DownloadedBytes: dlSum,
			TotalBytes:      reportedTotal,
			Speed:           speedSum,
			ETA:             maxETA,
			Title:           curTitle,
			Progress:        pct,
		})
	}
}

func (p *parallelStreams) finishParent(finalErr error, finalPaused, finalCanceled bool) {
	p.mergeCancel()
	p.h.mu.Lock()
	p.h.finished = true
	p.h.waitErr = finalErr
	p.h.mu.Unlock()

	close(p.h.exited)
	if p.cb.OnDone != nil {
		p.cb.OnDone(finalErr, finalPaused, finalCanceled)
	}
	close(p.h.done)
}

func (p *parallelStreams) onChildProgress(idx int, progress core.YtDlpProgress) {
	p.mu.Lock()
	if strings.TrimSpace(progress.Title) != "" {
		p.title = core.SanitizeText(progress.Title)
	}
	if progress.DownloadedBytes > p.subs[idx].CompletedBytes {
		p.subs[idx].CompletedBytes = progress.DownloadedBytes
	}
	if progress.TotalBytes > 0 && progress.TotalBytes >= p.subs[idx].TotalBytes {
		p.subs[idx].TotalBytes = progress.TotalBytes
	}
	p.subs[idx].DownloadSpeed = progress.Speed
	p.subs[idx].ETA = progress.ETA
	if progress.Progress > p.subs[idx].Progress {
		p.subs[idx].Progress = progress.Progress
	}
	switch progress.Status {
	case "finished":
		p.subs[idx].Status = core.StatusCompleted
		if p.subs[idx].TotalBytes > p.subs[idx].CompletedBytes {
			p.subs[idx].CompletedBytes = p.subs[idx].TotalBytes
		}
		p.subs[idx].Progress = 100
		p.subs[idx].DownloadSpeed = 0
		p.subs[idx].ETA = 0
	case "downloading":
		p.subs[idx].Status = core.StatusActive
	}
	p.mu.Unlock()
	p.emitSnapshot()
}

func (p *parallelStreams) onChildFile(idx int, label, path string) {
	p.mu.Lock()
	p.files[idx] = strings.TrimSpace(path)
	p.subs[idx].Title = label + ": " + core.SanitizeText(filepath.Base(strings.TrimSpace(path)))
	p.subs[idx].Status = core.StatusCompleted
	p.subs[idx].Progress = 100
	p.subs[idx].DownloadSpeed = 0
	p.subs[idx].ETA = 0
	p.mu.Unlock()
	p.emitSnapshot()
}

func isFormatUnavailableLine(line string) bool {
	lower := strings.ToLower(line)
	for _, phrase := range []string{
		"requested format is not available",
		"format is not available",
		"no video formats",
		"no audio formats",
		"no formats found",
	} {
		if strings.Contains(lower, phrase) {
			return true
		}
	}
	return false
}

func (p *parallelStreams) shouldFallbackSingleLocked(firstErr error) bool {
	if firstErr == nil || p.job.Media.Preset == core.PresetCustom {
		return false
	}
	return p.formatUnavailable || isFormatUnavailableLine(firstErr.Error())
}

func (p *parallelStreams) onChildLog(idx int, label, line string) {
	if isFormatUnavailableLine(line) {
		p.mu.Lock()
		p.formatUnavailable = true
		p.mu.Unlock()
	}
	if p.cb.OnLog != nil {
		p.cb.OnLog("[" + label + "] " + core.SanitizeText(line))
	}
}

func (p *parallelStreams) onChildDone(idx int, err error, paused bool, canceled bool) {
	var cancelSibling *Handle
	p.mu.Lock()
	p.streamErrs[idx] = err
	switch {
	case paused:
		p.anyPaused = true
		p.subs[idx].Status = core.StatusPaused
	case canceled:
		if !p.siblingAborted {
			p.anyCanceled = true
		}
		p.subs[idx].Status = core.StatusCanceled
	case err != nil:
		p.subs[idx].Status = core.StatusFailed
		if p.remaining > 1 && !p.siblingAborted {
			p.siblingAborted = true
			p.h.mu.Lock()
			if len(p.h.children) == 2 {
				cancelSibling = p.h.children[1-idx]
			}
			p.h.mu.Unlock()
		}
	default:
		p.subs[idx].Status = core.StatusCompleted
		p.subs[idx].Progress = 100
	}
	p.subs[idx].DownloadSpeed = 0
	p.subs[idx].ETA = 0
	p.remaining--
	allDone := p.remaining == 0
	videoFile, audioFile := p.files[0], p.files[1]
	firstErr := p.streamErrs[0]
	if firstErr == nil {
		firstErr = p.streamErrs[1]
	}
	finalPaused := p.anyPaused && !p.anyCanceled
	finalCanceled := p.anyCanceled
	fallbackSingle := p.shouldFallbackSingleLocked(firstErr)
	subsCopy := append([]core.Subfile(nil), p.subs...)
	p.mu.Unlock()

	if cancelSibling != nil {
		go func(sib *Handle) {
			_ = sib.Cancel()
		}(cancelSibling)
	}

	if p.cb.OnSubfiles != nil {
		p.cb.OnSubfiles(subsCopy)
	}
	if !allDone {
		return
	}

	p.h.mu.Lock()
	if p.h.canceled {
		finalCanceled = true
		finalPaused = false
	} else if p.h.paused {
		finalPaused = true
	}
	p.h.mu.Unlock()

	if !finalCanceled && !finalPaused && firstErr != nil && fallbackSingle {
		p.startFallback()
		return
	}

	finalPaused, finalCanceled, finalErr := p.finalizeStreams(videoFile, audioFile, firstErr, finalCanceled, finalPaused)
	p.finishParent(finalErr, finalPaused, finalCanceled)
}

func (p *parallelStreams) startFallback() {
	p.mu.Lock()
	videoFile, audioFile := p.files[0], p.files[1]
	p.mu.Unlock()
	removeFiles(videoFile, audioFile)
	if p.cb.OnLog != nil {
		p.cb.OnLog("Retrying download as a single stream")
	}
	if p.cb.OnSubfiles != nil {
		p.cb.OnSubfiles(nil)
	}
	singleTmpl, _, _ := outputTemplates(p.job.Media)
	fallbackHandle, fbErr := p.runner.startSingle(p.ctx, p.job, p.cfg, p.aria2BinOK, "", singleTmpl, Callbacks{
		OnProgress: p.cb.OnProgress,
		OnFile:     p.cb.OnFile,
		OnLog:      p.cb.OnLog,
		OnDone: func(err error, paused bool, canceled bool) {
			p.finishParent(err, paused, canceled)
		},
	})
	if fbErr != nil {
		p.finishParent(fbErr, false, false)
		return
	}
	p.h.mu.Lock()
	p.h.children = []*Handle{fallbackHandle}
	shouldCancel := p.h.canceled
	shouldPause := p.h.paused
	p.h.mu.Unlock()
	if shouldCancel {
		_ = fallbackHandle.Cancel()
	} else if shouldPause {
		_ = fallbackHandle.Pause()
	}
}

func (p *parallelStreams) finalizeStreams(videoFile, audioFile string, firstErr error, finalCanceled, finalPaused bool) (bool, bool, error) {
	switch {
	case finalCanceled:
		removeFiles(videoFile, audioFile)
		return finalPaused, finalCanceled, nil
	case finalPaused:
		return finalPaused, finalCanceled, nil
	case firstErr != nil:
		removeFiles(videoFile, audioFile)
		return finalPaused, finalCanceled, firstErr
	case videoFile == "" || audioFile == "":
		removeFiles(videoFile, audioFile)
		return finalPaused, finalCanceled, errors.New("yt-dlp did not report both stream output files")
	default:
		mergedPath := mergedOutputPath(videoFile, audioFile)
		if p.cb.OnLog != nil {
			p.cb.OnLog("Merging audio and video...")
		}
		mergeErr := runFFmpegMerge(p.mergeCtx, p.ffmpegPath, videoFile, audioFile, mergedPath, p.cb.OnLog)
		p.h.mu.Lock()
		if p.h.canceled {
			finalCanceled = true
			finalPaused = false
		} else if p.h.paused {
			finalPaused = true
		}
		p.h.mu.Unlock()
		switch {
		case finalCanceled:
			removeFiles(mergedPath, videoFile, audioFile)
			return finalPaused, finalCanceled, nil
		case finalPaused:
			_ = os.Remove(mergedPath)
			return finalPaused, finalCanceled, nil
		case mergeErr != nil:
			return finalPaused, finalCanceled, mergeErr
		default:
			if p.cb.OnLog != nil {
				p.cb.OnLog("Merge complete")
			}
			removeFiles(videoFile, audioFile)
			if p.cb.OnFile != nil {
				p.cb.OnFile(mergedPath)
			}
			return finalPaused, finalCanceled, nil
		}
	}
}
