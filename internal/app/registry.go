package app

import (
	"slices"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

type jobRegistry struct {
	jobs          map[string]*core.Download
	order         []string
	submittedGIDs map[string]struct{}
	dirtyIDs      map[string]struct{}
	deletedIDs    map[string]struct{}
	orderDirty    bool
}

type registryDelta struct {
	upserts    []core.Download
	priorities map[string]int
	deletes    []string
	orderDirty bool
	dirtyIDs   []string
	deletedIDs []string
}

func newJobRegistry() *jobRegistry {
	return &jobRegistry{
		jobs:          make(map[string]*core.Download),
		submittedGIDs: make(map[string]struct{}),
		dirtyIDs:      make(map[string]struct{}),
		deletedIDs:    make(map[string]struct{}),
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

func (r *jobRegistry) LoadClean(dl *core.Download) {
	if existing, exists := r.jobs[dl.ID]; exists {
		*existing = *dl
		return
	}
	cp := *dl
	r.jobs[cp.ID] = &cp
	r.order = append(r.order, cp.ID)
}

func (r *jobRegistry) MarkDirty(id string) {
	if id == "" {
		return
	}
	job, ok := r.jobs[id]
	if !ok || job.ExternalOnly {
		return
	}
	if r.dirtyIDs == nil {
		r.dirtyIDs = make(map[string]struct{})
	}
	r.dirtyIDs[id] = struct{}{}
	delete(r.deletedIDs, id)
}

func (r *jobRegistry) TakeDelta() registryDelta {
	d := registryDelta{
		orderDirty: r.orderDirty,
	}
	r.orderDirty = false
	if len(r.dirtyIDs) == 0 && len(r.deletedIDs) == 0 {
		return d
	}
	if len(r.dirtyIDs) > 0 {
		prio := make(map[string]int, len(r.dirtyIDs))
		idx := 0
		for _, id := range r.order {
			job, ok := r.jobs[id]
			if !ok || job.ExternalOnly {
				continue
			}
			if _, dirty := r.dirtyIDs[id]; dirty {
				d.upserts = append(d.upserts, core.CloneDownload(*job))
				prio[id] = idx
				d.dirtyIDs = append(d.dirtyIDs, id)
			}
			idx++
		}
		d.priorities = prio
		clear(r.dirtyIDs)
	}
	if len(r.deletedIDs) > 0 {
		for id := range r.deletedIDs {
			d.deletes = append(d.deletes, id)
			d.deletedIDs = append(d.deletedIDs, id)
		}
		clear(r.deletedIDs)
	}
	return d
}

func (r *jobRegistry) RestoreDelta(d registryDelta) {
	if d.orderDirty {
		r.orderDirty = true
	}
	for _, id := range d.dirtyIDs {
		if job, ok := r.jobs[id]; ok && !job.ExternalOnly {
			if r.dirtyIDs == nil {
				r.dirtyIDs = make(map[string]struct{})
			}
			r.dirtyIDs[id] = struct{}{}
		}
	}
	for _, id := range d.deletedIDs {
		if _, exists := r.jobs[id]; !exists {
			if r.deletedIDs == nil {
				r.deletedIDs = make(map[string]struct{})
			}
			r.deletedIDs[id] = struct{}{}
		}
	}
}

func (r *jobRegistry) Upsert(dl *core.Download) {
	if existing, exists := r.jobs[dl.ID]; exists {
		*existing = *dl
		if !dl.ExternalOnly {
			r.MarkDirty(dl.ID)
		}
		return
	}
	cp := *dl
	r.jobs[cp.ID] = &cp
	r.order = append(r.order, cp.ID)
	if !cp.ExternalOnly {
		r.MarkDirty(cp.ID)
	}
}

func (r *jobRegistry) Remove(id string) {
	job, exists := r.jobs[id]
	if !exists {
		return
	}
	wasExternal := job.ExternalOnly
	delete(r.jobs, id)
	delete(r.dirtyIDs, id)
	if !wasExternal {
		if r.deletedIDs == nil {
			r.deletedIDs = make(map[string]struct{})
		}
		r.deletedIDs[id] = struct{}{}
	}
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
	r.orderDirty = true
}

func (r *jobRegistry) ComputeStats(aria2Available bool, aria2Stats core.GlobalStats) core.GlobalStats {
	var stats core.GlobalStats
	if aria2Available {
		stats.DownloadSpeed = aria2Stats.DownloadSpeed
		stats.UploadSpeed = aria2Stats.UploadSpeed
	}
	for _, job := range r.jobs {
		if job.ParentID != "" {
			continue
		}
		if !job.IsGroup && job.Engine == core.EngineYtDlp && hasStatus(job, core.StatusActive, core.StatusProbing) {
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
		if !ok || job.ParentID != "" {
			continue
		}
		downloads = append(downloads, core.CloneDownload(*job))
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
		items = append(items, core.CloneDownload(*job))
	}
	return items
}

func hasStatus(job *core.Download, statuses ...core.Status) bool {
	if job == nil {
		return false
	}
	return slices.Contains(statuses, job.Status)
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
