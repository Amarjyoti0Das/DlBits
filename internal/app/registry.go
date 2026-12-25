package app

import (
	"slices"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type jobRegistry struct {
	jobs          map[string]*core.Download
	order         []string
	submittedGIDs map[string]struct{}
}

func newJobRegistry() *jobRegistry {
	return &jobRegistry{
		jobs:          make(map[string]*core.Download),
		submittedGIDs: make(map[string]struct{}),
	}
}

func newJobRegistryWithOrder(order []string) *jobRegistry {
	return &jobRegistry{
		jobs:          make(map[string]*core.Download),
		order:         slices.Clone(order),
		submittedGIDs: make(map[string]struct{}),
	}
}

func (r *jobRegistry) Get(id string) (*core.Download, bool) {
	job, ok := r.jobs[id]
	return job, ok
}

func (r *jobRegistry) HasSubmitted(gid string) bool {
	_, ok := r.submittedGIDs[gid]
	return ok
}

func (r *jobRegistry) MarkSubmitted(gid string) {
	r.submittedGIDs[gid] = struct{}{}
}

func (r *jobRegistry) UnmarkSubmitted(gid string) {
	delete(r.submittedGIDs, gid)
}

func (r *jobRegistry) OrderedIDs() []string {
	return slices.Clone(r.order)
}

func (r *jobRegistry) All() []*core.Download {
	out := make([]*core.Download, 0, len(r.order))
	for _, id := range r.order {
		if job, ok := r.jobs[id]; ok {
			out = append(out, job)
		}
	}
	return out
}

func (r *jobRegistry) Upsert(dl *core.Download) {
	if existing, exists := r.jobs[dl.ID]; exists {
		*existing = *dl
		return
	}
	cp := *dl
	r.jobs[cp.ID] = &cp
	r.order = append(r.order, cp.ID)
}

func (r *jobRegistry) Remove(id string) {
	if _, exists := r.jobs[id]; !exists {
		return
	}
	delete(r.jobs, id)
	if idx := slices.Index(r.order, id); idx >= 0 {
		r.order = slices.Delete(r.order, idx, idx+1)
	}
}

func (r *jobRegistry) MoveOrderRelative(id, targetID string, before bool) {
	fromIdx := slices.Index(r.order, id)
	toIdx := slices.Index(r.order, targetID)
	if fromIdx < 0 || toIdx < 0 || fromIdx == toIdx {
		return
	}
	insertAt := toIdx
	if fromIdx < toIdx {
		insertAt--
	}
	if !before {
		insertAt++
	}
	if insertAt < 0 {
		insertAt = 0
	} else if insertAt >= len(r.order) {
		insertAt = len(r.order) - 1
	}
	r.order = moveSliceItem(r.order, fromIdx, insertAt)
}

func (r *jobRegistry) ComputeStats(a2Avail bool, a2Stats core.GlobalStats) core.GlobalStats {
	var stats core.GlobalStats
	if a2Avail {
		stats.DownloadSpeed = a2Stats.DownloadSpeed
		stats.UploadSpeed = a2Stats.UploadSpeed
	}
	for _, job := range r.jobs {
		if job.Engine == core.EngineYtDlp && hasStatus(job, core.StatusActive, core.StatusProbing) {
			stats.DownloadSpeed += job.DownloadSpeed
		}
		switch job.Status {
		case core.StatusActive, core.StatusProbing:
			stats.ActiveCount++
		case core.StatusQueued:
			stats.QueuedCount++
		case core.StatusCompleted:
			stats.CompletedCount++
		case core.StatusFailed:
			stats.FailedCount++
		}
	}
	return stats
}

func (r *jobRegistry) SnapshotDownloads() []core.Download {
	downloads := make([]core.Download, 0, len(r.order))
	for _, id := range r.order {
		job, ok := r.jobs[id]
		if !ok {
			continue
		}
		downloads = append(downloads, cloneDownload(job))
	}
	return downloads
}

func (r *jobRegistry) HistoryItems() []core.Download {
	items := make([]core.Download, 0, len(r.order))
	for _, id := range r.order {
		job, ok := r.jobs[id]
		if !ok || job.ExternalOnly {
			continue
		}
		items = append(items, cloneDownload(job))
	}
	return items
}

func hasStatus(job *core.Download, statuses ...core.Status) bool {
	if job == nil {
		return false
	}
	return slices.Contains(statuses, job.Status)
}

func cloneDownload(d *core.Download) core.Download {
	cp := *d
	cp.Files = slices.Clone(d.Files)
	cp.Subfiles = slices.Clone(d.Subfiles)
	cp.LogTail = slices.Clone(d.LogTail)
	cp.FollowedBy = slices.Clone(d.FollowedBy)
	if d.MergeProgress != nil {
		pct := *d.MergeProgress
		cp.MergeProgress = &pct
	}
	return cp
}

func moveSliceItem(items []string, fromIdx, toIdx int) []string {
	if fromIdx == toIdx || fromIdx < 0 || toIdx < 0 || fromIdx >= len(items) || toIdx >= len(items) {
		return items
	}
	val := items[fromIdx]
	if fromIdx < toIdx {
		copy(items[fromIdx:toIdx], items[fromIdx+1:toIdx+1])
	} else {
		copy(items[toIdx+1:fromIdx+1], items[toIdx:fromIdx])
	}
	items[toIdx] = val
	return items
}
