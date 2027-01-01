package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
)

const (
	maxHLSManifestBytes = 4 << 20
	hlsSegmentBatchSize = 16
)

type pendingHLSConcat struct {
	jobID      string
	segDir     string
	outputPath string
	headers    map[string]string
	allURLs    []string
	nextIndex  int
	activeGIDs map[string]string
	doneFiles  []string
	concatting bool
	cancel     context.CancelFunc
}

func (m *Manager) fetchHLSManifest(ctx context.Context, manifestURL string, headers map[string]string, cfg core.Config) (ytdlp.HLSManifest, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, manifestURL, nil)
	if err != nil {
		return ytdlp.HLSManifest{}, fmt.Errorf("build HLS manifest request: %w", err)
	}
	for k, v := range headers {
		if strings.TrimSpace(k) != "" && strings.TrimSpace(v) != "" && !core.HasControlRune(k) && !core.HasControlRune(v) {
			req.Header.Set(k, v)
		}
	}
	if req.Header.Get("User-Agent") == "" && strings.TrimSpace(cfg.UserAgent) != "" {
		req.Header.Set("User-Agent", strings.TrimSpace(cfg.UserAgent))
	}
	client, err := m.probeHTTPClientFor(cfg.ProxyURL)
	if err != nil {
		return ytdlp.HLSManifest{}, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return ytdlp.HLSManifest{}, fmt.Errorf("fetch HLS manifest: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return ytdlp.HLSManifest{}, fmt.Errorf("HLS manifest HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxHLSManifestBytes))
	if err != nil {
		return ytdlp.HLSManifest{}, fmt.Errorf("read HLS manifest: %w", err)
	}
	manifest, err := ytdlp.ParseHLSManifest(manifestURL, body)
	if err != nil {
		return ytdlp.HLSManifest{}, err
	}
	if manifest.IsLive {
		return ytdlp.HLSManifest{}, errors.New("live HLS streams are not supported by aria2c")
	}
	return manifest, nil
}

func (m *Manager) probeHTTPClientFor(proxyURL string) (*http.Client, error) {
	trimmed := strings.TrimSpace(proxyURL)
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.probeHTTPClient != nil && m.probeHTTPProxy == trimmed {
		return m.probeHTTPClient, nil
	}
	client, _, err := newProxiedHTTPClient(rpcOpTimeout, trimmed)
	if err != nil {
		return nil, err
	}
	m.probeHTTPClient = client
	m.probeHTTPProxy = trimmed
	return client, nil
}

func (m *Manager) addHLSStream(p ytDlpAddParams, resolved ytdlp.ResolvedMedia, targetDir, title string, media core.MediaOptions) (core.Download, Aria2Client, bool, error) {
	manifest, err := m.fetchHLSManifest(p.baseCtx, resolved.ManifestURL, resolved.Headers, p.item.cfg)
	if err != nil {
		return core.Download{}, p.a2Client, p.a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(p.item.item), err)
	}

	opCtx, client, cancel, prepareErr := m.prepareAria2Op(p.baseCtx, p.a2Client, p.a2Avail, !p.a2Ext)
	if prepareErr != nil {
		return core.Download{}, p.a2Client, p.a2Avail, fmt.Errorf("%s: %w", core.SanitizeText(p.item.item), prepareErr)
	}
	defer cancel()

	allURLs := make([]string, 0, len(manifest.SegmentURLs)+1)
	if manifest.InitSegmentURL != "" {
		allURLs = append(allURLs, manifest.InitSegmentURL)
	}
	allURLs = append(allURLs, manifest.SegmentURLs...)

	jobID, err := newJobID("hls")
	if err != nil {
		return core.Download{}, client, true, err
	}
	segDir := filepath.Join(targetDir, ".segments-"+jobID)
	if err := os.MkdirAll(segDir, 0o755); err != nil {
		return core.Download{}, client, true, fmt.Errorf("create segment directory: %w", err)
	}
	outExt := core.NormalizeVideoFormat(resolved.OutputExt)
	outName := core.SanitizeFileName(title)
	if outName == "" {
		outName = "media"
	}
	outputPath := filepath.Join(targetDir, outName+"."+outExt)

	pc := &pendingHLSConcat{
		jobID:      jobID,
		segDir:     segDir,
		outputPath: outputPath,
		headers:    resolved.Headers,
		allURLs:    allURLs,
		activeGIDs: make(map[string]string),
		doneFiles:  make([]string, len(allURLs)),
	}
	if err := m.queueNextHLSBatch(opCtx, client, pc, p.item.cfg); err != nil {
		cleanupHLSArtifacts(client, segDir, mapKeys(pc.activeGIDs))
		return core.Download{}, client, true, fmt.Errorf("%s: %w", core.SanitizeText(p.item.item), err)
	}

	dl := core.Download{
		ID:         jobID,
		ParentID:   p.item.parentID,
		Source:     p.item.item,
		SourceKind: p.item.kind,
		Engine:     core.EngineAria2,
		Title:      title,
		Dir:        targetDir,
		Format:     resolved.Protocol,
		Media:      media,
		Status:     core.StatusActive,
		AddedAt:    p.item.now,
		UpdatedAt:  p.item.now,
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		cleanupHLSArtifacts(client, segDir, mapKeys(pc.activeGIDs))
		return core.Download{}, client, true, errManagerStopped
	}
	if m.hlsJobs == nil {
		m.hlsJobs = make(map[string]*pendingHLSConcat)
	}
	if m.metaGIDs == nil {
		m.metaGIDs = make(map[string]struct{})
	}
	for gid := range pc.activeGIDs {
		m.metaGIDs[gid] = struct{}{}
	}
	m.hlsJobs[jobID] = pc
	m.reg.Upsert(&dl)
	result := core.CloneDownload(dl)
	m.mu.Unlock()

	return result, client, true, nil
}

func (m *Manager) queueNextHLSBatch(ctx context.Context, client Aria2Client, pc *pendingHLSConcat, cfg core.Config) error {
	for len(pc.activeGIDs) < hlsSegmentBatchSize && pc.nextIndex < len(pc.allURLs) {
		idx := pc.nextIndex
		segURL := pc.allURLs[idx]
		segFile := fmt.Sprintf("seg-%06d.ts", idx)
		opts := ytdlp.Aria2OptionsForStreamWithConfig(ytdlp.ResolvedStream{
			URL:      segURL,
			Headers:  pc.headers,
			Filename: segFile,
		}, pc.segDir, cfg, true)
		gid, err := client.AddURI(ctx, segURL, opts)
		if err != nil {
			return err
		}
		pc.activeGIDs[gid] = filepath.Join(pc.segDir, segFile)
		pc.doneFiles[idx] = filepath.Join(pc.segDir, segFile)
		pc.nextIndex++
	}
	return nil
}

func mapKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func cleanupHLSArtifacts(client Aria2Client, segDir string, gids []string) {
	for _, gid := range gids {
		cleanupOrphanedAria2GID(client, gid)
	}
	if segDir != "" {
		_ = os.RemoveAll(segDir)
	}
}

func (m *Manager) checkPendingHLS(parentCtx context.Context, combined []core.Download, client Aria2Client) {
	statusByGID := make(map[string]core.Download, len(combined))
	for _, dl := range combined {
		if gid := aria2GID(&dl); gid != "" {
			statusByGID[gid] = dl
		}
	}

	type concatTask struct {
		pc     *pendingHLSConcat
		ctx    context.Context
		cancel context.CancelFunc
	}
	type failedHLS struct {
		id     string
		err    error
		segDir string
		gids   []string
	}
	var toConcat []concatTask
	var failed []failedHLS

	failLocked := func(id string, pc *pendingHLSConcat, err error) {
		gids := mapKeys(pc.activeGIDs)
		for _, gid := range gids {
			delete(m.metaGIDs, gid)
		}
		delete(m.hlsJobs, id)
		failed = append(failed, failedHLS{id: id, err: err, segDir: pc.segDir, gids: gids})
	}

	m.mu.Lock()
	cfg := m.cfgSvc.Current()
	yt := m.ytDlp
	for id, pc := range m.hlsJobs {
		if pc.concatting {
			continue
		}
		var completed []string
		var batchErr error
		for gid, expectedPath := range pc.activeGIDs {
			st, ok := statusByGID[gid]
			if !ok {
				continue
			}
			switch st.Status {
			case core.StatusCompleted:
				if len(st.Files) > 0 && st.Files[0] != "" {
					for i, p := range pc.doneFiles {
						if p == expectedPath {
							pc.doneFiles[i] = st.Files[0]
							break
						}
					}
				}
				completed = append(completed, gid)
			case core.StatusFailed, core.StatusCanceled:
				msg := st.ErrorMessage
				if msg == "" {
					msg = "HLS segment download failed"
				}
				batchErr = errors.New(msg)
			}
		}
		for _, gid := range completed {
			delete(pc.activeGIDs, gid)
			delete(m.metaGIDs, gid)
		}
		if batchErr != nil {
			failLocked(id, pc, batchErr)
			continue
		}
		if len(pc.activeGIDs) < hlsSegmentBatchSize && pc.nextIndex < len(pc.allURLs) && client != nil {
			if err := m.queueNextHLSBatch(parentCtx, client, pc, cfg); err != nil {
				failLocked(id, pc, err)
				continue
			}
			for gid := range pc.activeGIDs {
				m.metaGIDs[gid] = struct{}{}
			}
		}
		now := time.Now().UTC()
		total := len(pc.allURLs)
		doneCount := pc.nextIndex - len(pc.activeGIDs)
		if job, ok := m.reg.Get(id); ok && total > 0 {
			job.Progress = core.ClampProgress(float64(doneCount) / float64(total) * 100.0)
			job.UpdatedAt = now
			m.reg.MarkDirty(id)
			if job.ParentID != "" {
				m.refreshGroupLocked(job.ParentID, now)
			}
		}
		if pc.nextIndex >= total && len(pc.activeGIDs) == 0 {
			pc.concatting = true
			ctx, cancel := context.WithCancel(parentCtx)
			pc.cancel = cancel
			if job, ok := m.reg.Get(id); ok {
				job.IsMerging = true
				job.UpdatedAt = now
				m.reg.MarkDirty(id)
				if job.ParentID != "" {
					m.refreshGroupLocked(job.ParentID, now)
				}
			}
			toConcat = append(toConcat, concatTask{pc: pc, ctx: ctx, cancel: cancel})
		}
	}
	m.mu.Unlock()

	for _, f := range failed {
		cleanupHLSArtifacts(client, f.segDir, f.gids)
		m.mu.Lock()
		if job, ok := m.reg.Get(f.id); ok {
			now := time.Now().UTC()
			job.Status = core.StatusFailed
			job.ErrorMessage = core.SanitizeText(f.err.Error())
			job.UpdatedAt = now
			m.reg.MarkDirty(f.id)
			if job.ParentID != "" {
				m.refreshGroupLocked(job.ParentID, now)
			}
		}
		m.mu.Unlock()
		m.scheduleSave()
		m.emitEvent(core.SSEEventSpecJobUpdated, f.id, nil)
		m.notify()
	}

	if len(toConcat) == 0 {
		return
	}
	var ffmpegPath string
	var ffErr error
	if yt == nil {
		ffErr = errors.New("yt-dlp backend not configured")
	} else {
		ffmpegPath, ffErr = yt.FFmpegPath()
	}
	for _, task := range toConcat {
		m.emitEvent(core.SSEEventSpecJobUpdated, task.pc.jobID, nil)
		m.wg.Add(1)
		go func(t concatTask) {
			defer m.wg.Done()
			defer t.cancel()
			err := ffErr
			if err == nil {
				err = ytdlp.ConcatSegments(t.ctx, ffmpegPath, t.pc.doneFiles, t.pc.outputPath)
			}
			if err == nil {
				_ = os.RemoveAll(t.pc.segDir)
			}
			m.mu.Lock()
			delete(m.hlsJobs, t.pc.jobID)
			if job, ok := m.reg.Get(t.pc.jobID); ok {
				now := time.Now().UTC()
				job.IsMerging = false
				job.UpdatedAt = now
				if err != nil {
					job.Status = core.StatusFailed
					job.ErrorMessage = core.SanitizeText(err.Error())
				} else {
					job.Status = core.StatusCompleted
					job.Progress = 100
					job.Files = []string{t.pc.outputPath}
				}
				m.reg.MarkDirty(t.pc.jobID)
				if job.ParentID != "" {
					m.refreshGroupLocked(job.ParentID, now)
				}
			}
			m.mu.Unlock()
			m.scheduleSave()
			m.emitEvent(core.SSEEventSpecJobUpdated, t.pc.jobID, nil)
			m.notify()
		}(task)
	}
}
