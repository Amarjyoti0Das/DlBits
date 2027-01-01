package app

import (
	"context"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/engine/ytdlp"
)

const maxStreamRetries = 3

var streamRetryBackoffs = []time.Duration{
	2 * time.Second,
	5 * time.Second,
	10 * time.Second,
}

var retryableStreamErrorMarkers = []string{
	"403",
	"404",
	"410",
	"429",
	"forbidden",
	"expired",
	"gone",
	"timeout",
	"timed out",
	"connection reset",
	"broken pipe",
	"unexpected eof",
	"temporary failure",
	"status=500",
	"status=502",
	"status=503",
	"status=504",
}

func isRetryableStreamError(msg string) bool {
	lower := strings.ToLower(strings.TrimSpace(msg))
	if lower == "" {
		return false
	}
	for _, marker := range retryableStreamErrorMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

type bypassCacheResolver interface {
	ResolveWithOptions(ctx context.Context, rawURL string, media core.MediaOptions, cfg core.Config, opts ytdlp.ResolveOptions) (ytdlp.ResolvedMedia, error)
}

func (m *Manager) checkStreamRetries(parentCtx context.Context) {
	type retryTarget struct {
		jobID      string
		oldGID     string
		source     string
		media      core.MediaOptions
		dir        string
		mergeRole  string
		retryCount int
	}
	var targets []retryTarget

	m.mu.Lock()
	yt := m.ytDlp
	if yt == nil || m.stopped {
		m.mu.Unlock()
		return
	}
	for _, job := range m.reg.All() {
		if job.Engine != core.EngineAria2 || job.ExternalOnly {
			continue
		}
		if job.SourceKind != core.SourceMediaURL || job.Status != core.StatusFailed {
			continue
		}
		if job.StreamRetryCount >= maxStreamRetries {
			continue
		}
		if !isRetryableStreamError(job.ErrorMessage) {
			continue
		}
		if _, busy := m.retrying[job.ID]; busy {
			continue
		}
		m.retrying[job.ID] = struct{}{}
		targets = append(targets, retryTarget{
			jobID:      job.ID,
			oldGID:     job.ExternalID,
			source:     job.Source,
			media:      job.Media,
			dir:        job.Dir,
			mergeRole:  job.MergeRole,
			retryCount: job.StreamRetryCount,
		})
	}
	m.mu.Unlock()

	for _, t := range targets {
		m.wg.Add(1)
		go func(target retryTarget) {
			defer m.wg.Done()
			defer func() {
				m.mu.Lock()
				delete(m.retrying, target.jobID)
				m.mu.Unlock()
			}()

			delayIdx := target.retryCount
			if delayIdx >= len(streamRetryBackoffs) {
				delayIdx = len(streamRetryBackoffs) - 1
			}
			timer := time.NewTimer(streamRetryBackoffs[delayIdx])
			select {
			case <-parentCtx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}

			m.mu.Lock()
			cfg := m.cfgSvc.Current()
			a2Client := m.aria2Client
			a2Avail := m.health.Aria2Available
			a2Ext := m.health.Aria2External
			m.mu.Unlock()

			var resolved ytdlp.ResolvedMedia
			var err error
			if bcr, ok := yt.(bypassCacheResolver); ok {
				resolved, err = bcr.ResolveWithOptions(parentCtx, target.source, target.media, cfg, ytdlp.ResolveOptions{BypassCache: true})
			} else {
				resolved, err = yt.Resolve(parentCtx, target.source, target.media, cfg)
			}
			if err != nil {
				m.markStreamRetryFailed(target.jobID, target.retryCount+1, err.Error())
				return
			}

			var stream *ytdlp.ResolvedStream
			if target.mergeRole == "audio" && resolved.Audio != nil {
				stream = resolved.Audio
			} else if target.mergeRole == "video" && resolved.Video != nil {
				stream = resolved.Video
			} else if resolved.Video != nil {
				stream = resolved.Video
			} else if resolved.Audio != nil {
				stream = resolved.Audio
			}
			if stream == nil {
				m.markStreamRetryFailed(target.jobID, target.retryCount+1, "no refreshed direct stream URL available")
				return
			}

			opCtx, client, cancel, prepErr := m.prepareAria2Op(parentCtx, a2Client, a2Avail, !a2Ext)
			if prepErr != nil {
				m.markStreamRetryFailed(target.jobID, target.retryCount+1, prepErr.Error())
				return
			}
			defer cancel()

			opts := ytdlp.Aria2OptionsForStreamWithConfig(*stream, target.dir, cfg, target.mergeRole != "")
			newGID, addErr := client.AddURI(opCtx, stream.URL, opts)
			if addErr != nil {
				m.markStreamRetryFailed(target.jobID, target.retryCount+1, addErr.Error())
				return
			}

			m.mu.Lock()
			if m.stopped {
				m.mu.Unlock()
				cleanupOrphanedAria2GID(client, newGID)
				return
			}
			newID := core.Aria2IDPrefix + newGID
			job, ok := m.reg.Get(target.jobID)
			if !ok {
				m.mu.Unlock()
				cleanupOrphanedAria2GID(client, newGID)
				return
			}
			updated := core.CloneDownload(*job)
			updated.ID = newID
			updated.ExternalID = newGID
			updated.Status = core.StatusQueued
			updated.ErrorMessage = ""
			updated.StreamRetryCount = target.retryCount + 1
			updated.UpdatedAt = time.Now().UTC()
			m.reg.Remove(target.jobID)
			if target.oldGID != "" {
				m.reg.UnmarkSubmitted(target.oldGID)
			}
			m.reg.MarkSubmitted(newGID)
			m.reg.Upsert(&updated)

			for key, pm := range m.merges {
				if pm.videoGID == target.oldGID {
					delete(m.merges, key)
					pm.videoGID = newGID
					m.merges[newGID] = pm
					break
				}
				if pm.audioGID == target.oldGID {
					pm.audioGID = newGID
					break
				}
			}
			if updated.MergePeerID != "" {
				if peer, exists := m.reg.Get(updated.MergePeerID); exists {
					peer.MergePeerID = newID
					m.reg.MarkDirty(peer.ID)
				}
			}
			if updated.ParentID != "" {
				m.refreshGroupLocked(updated.ParentID, updated.UpdatedAt)
			}
			m.mu.Unlock()

			m.scheduleSave()
			m.emitEvent(core.SSEEventSpecJobRemoved, target.jobID, nil)
			m.emitEvent(core.SSEEventSpecJobAdded, newID, nil)
			m.notify()
		}(t)
	}
}

func (m *Manager) markStreamRetryFailed(jobID string, attempt int, errMsg string) {
	m.mu.Lock()
	if job, ok := m.reg.Get(jobID); ok {
		job.StreamRetryCount = attempt
		job.ErrorMessage = core.SanitizeText(errMsg)
		job.UpdatedAt = time.Now().UTC()
		m.reg.MarkDirty(jobID)
	}
	m.mu.Unlock()
	m.scheduleSave()
	m.emitEvent(core.SSEEventSpecJobUpdated, jobID, nil)
	m.notify()
}
