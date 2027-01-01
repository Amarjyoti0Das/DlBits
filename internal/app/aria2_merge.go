package app

import (
	"slices"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m *Manager) applyAria2Sync(combined []core.Download, stat core.GlobalStats, statOK bool, allTellOK bool, ext bool) (bool, bool) {
	return m.applyAria2SyncMode(combined, stat, statOK, allTellOK, ext, false)
}

func (m *Manager) applyAria2SyncMode(combined []core.Download, stat core.GlobalStats, statOK bool, allTellOK bool, ext bool, reconcileMissing bool) (bool, bool) {
	now := time.Now().UTC()
	seen := make(map[string]struct{}, len(combined))
	changed := false
	saveNeeded := false

	m.mu.Lock()
	defer m.mu.Unlock()

	if m.markAria2AvailableLocked(ext) {
		changed = true
	}
	if statOK {
		stat.DownloadSpeed = m.smoothSpeedLocked(globalA2DLKey, stat.DownloadSpeed, now)
		stat.UploadSpeed = m.smoothSpeedLocked(globalA2ULKey, stat.UploadSpeed, now)
		if m.aria2Stats != stat {
			m.aria2Stats = stat
			changed = true
		}
	}

	superseded, handoffs := m.computeAria2HandoffsLocked(combined)
	itemsChanged, itemsSave := m.mergeAria2ItemsLocked(combined, seen, superseded, handoffs, ext, now)
	if itemsChanged {
		changed = true
	}
	if itemsSave {
		saveNeeded = true
	}

	if allTellOK && m.pruneExternalOnlyLocked(seen) {
		changed = true
	}
	if allTellOK && !ext && reconcileMissing {
		reconciledChanged, reconciledSave := m.reconcileMissingManagedAria2Locked(seen, now)
		if reconciledChanged {
			changed = true
		}
		if reconciledSave {
			saveNeeded = true
		}
	}
	return changed, saveNeeded
}

func (m *Manager) computeAria2HandoffsLocked(combined []core.Download) (map[string]string, map[string]core.Download) {
	presentGIDs := make(map[string]struct{}, len(combined))
	for _, item := range combined {
		if gid := aria2GID(&item); gid != "" {
			presentGIDs[gid] = struct{}{}
		}
	}
	superseded := make(map[string]string)
	handoffs := make(map[string]core.Download)
	for _, item := range combined {
		gid := aria2GID(&item)
		if gid == "" || len(item.FollowedBy) == 0 {
			continue
		}
		nextGID := item.FollowedBy[0]
		if nextGID == "" || nextGID == gid {
			continue
		}
		if m.reg.HasSubmitted(gid) {
			m.reg.MarkSubmitted(nextGID)
		}
		if _, ok := presentGIDs[nextGID]; !ok {
			continue
		}
		superseded[gid] = nextGID
		if oldJob, exists := m.reg.Get(core.Aria2IDPrefix + gid); exists {
			handoffs[nextGID] = core.CloneDownload(*oldJob)
		}
	}
	return superseded, handoffs
}

func (m *Manager) mergeAria2ItemsLocked(combined []core.Download, seen map[string]struct{}, superseded map[string]string, handoffs map[string]core.Download, ext bool, now time.Time) (bool, bool) {
	changed := false
	saveNeeded := false
	for _, item := range combined {
		gid := aria2GID(&item)
		if gid == "" {
			continue
		}
		if _, isMeta := m.metaGIDs[gid]; isMeta {
			continue
		}
		if _, skip := superseded[gid]; skip {
			id := core.Aria2IDPrefix + gid
			if _, exists := m.reg.Get(id); exists {
				m.reg.Remove(id)
				m.clearJobSpeedLocked(id)
				changed = true
				saveNeeded = true
			}
			continue
		}
		id := core.Aria2IDPrefix + gid
		seen[id] = struct{}{}

		if prior, ok := handoffs[gid]; ok {
			if _, exists := m.reg.Get(id); !exists {
				itemChanged, itemSave := m.mergeAria2ItemWithHandoffLocked(id, gid, &item, &prior, ext, now)
				if itemChanged {
					changed = true
				}
				if itemSave {
					saveNeeded = true
				}
				continue
			}
		}

		itemChanged, itemSave := m.mergeAria2ItemLocked(id, gid, &item, ext, now)
		if itemChanged {
			changed = true
		}
		if itemSave {
			saveNeeded = true
		}
	}
	return changed, saveNeeded
}

func (m *Manager) reconcileMissingManagedAria2Locked(seen map[string]struct{}, now time.Time) (bool, bool) {
	changed := false
	saveNeeded := false
	for _, id := range m.reg.OrderedIDs() {
		job, ok := m.reg.Get(id)
		if !ok || job.ExternalOnly || job.Engine != core.EngineAria2 {
			continue
		}
		if _, okSeen := seen[id]; okSeen {
			continue
		}
		if !hasStatus(job, core.StatusActive, core.StatusQueued, core.StatusProbing) {
			continue
		}
		previousStatus := job.Status
		previousError := job.ErrorMessage
		job.Status = core.StatusPaused
		job.DownloadSpeed = 0
		job.ETA = 0
		job.UpdatedAt = now
		m.logJobStateChangeLocked(job, previousStatus, previousError)
		m.reg.MarkDirty(id)
		m.clearJobSpeedLocked(id)
		changed = true
		saveNeeded = true
	}
	return changed, saveNeeded
}

func (m *Manager) mergeAria2ItemWithHandoffLocked(id, gid string, item *core.Download, prior *core.Download, ext bool, now time.Time) (bool, bool) {
	cp := core.CloneDownload(*item)
	if !prior.AddedAt.IsZero() {
		cp.AddedAt = prior.AddedAt
	}
	if len(prior.LogTail) > 0 && len(cp.LogTail) == 0 {
		cp.LogTail = append([]string(nil), prior.LogTail...)
	}
	if cp.Source == "" {
		cp.Source = prior.Source
	}
	itemChanged, itemSave := m.mergeAria2ItemLocked(id, gid, &cp, ext, now)
	if !prior.AddedAt.IsZero() {
		if stored, ok := m.reg.Get(id); ok {
			stored.AddedAt = prior.AddedAt
		}
	}
	return itemChanged, itemSave
}

func (m *Manager) mergeAria2ItemLocked(id, gid string, item *core.Download, ext bool, now time.Time) (bool, bool) {
	cp := core.CloneDownload(*item)
	cp.ID = id
	cp.ExternalID = gid
	cp.Engine = core.EngineAria2
	cp.ExternalOnly = ext && !m.reg.HasSubmitted(gid)

	changed := false
	saveNeeded := false
	existing, exists := m.reg.Get(id)
	if exists {
		cp.AddedAt = existing.AddedAt
		if cp.AddedAt.IsZero() {
			cp.AddedAt = now
		}
		if cp.Source == "" {
			cp.Source = existing.Source
		}
		if cp.SourceKind == "" {
			cp.SourceKind = existing.SourceKind
		}
		if cp.Dir == "" {
			cp.Dir = existing.Dir
		}
		if cp.Title == "" {
			cp.Title = existing.Title
		}
		if len(existing.LogTail) > 0 {
			cp.LogTail = append([]string(nil), existing.LogTail...)
		}
		if !core.MediaOptionsEqual(existing.Media, core.MediaOptions{}) {
			cp.Media = existing.Media
		}
		cp.ParentID = existing.ParentID

		if cp.TotalBytes == 0 && existing.TotalBytes > 0 && hasStatus(&cp, core.StatusActive, core.StatusQueued, core.StatusProbing) {
			cp.TotalBytes = existing.TotalBytes
		}
		if existing.Status == core.StatusActive && cp.Status == core.StatusActive {
			if cp.CompletedBytes < existing.CompletedBytes {
				cp.CompletedBytes = existing.CompletedBytes
			}
			if cp.Progress < existing.Progress {
				cp.Progress = existing.Progress
			}
		}
		if !cp.ExternalOnly {
			if existing.Status != cp.Status ||
				existing.ErrorMessage != cp.ErrorMessage ||
				!slices.Equal(existing.Files, cp.Files) ||
				!slices.Equal(existing.Subfiles, cp.Subfiles) {
				saveNeeded = true
			} else if (existing.CompletedBytes != cp.CompletedBytes || existing.TotalBytes != cp.TotalBytes || existing.Progress != cp.Progress) &&
				m.history.shouldSaveProgress(now, progressSaveInterval) {
				saveNeeded = true
			}
		}
		m.applyAria2SpeedLocked(id, &cp, now)
		m.logJobStateChangeLocked(&cp, existing.Status, existing.ErrorMessage)
		if existing.Status != cp.Status {
			if cp.ParentID == "" {
				switch cp.Status {
				case core.StatusCompleted:
					m.hookRun.pending = append(m.hookRun.pending, pendingHook{event: core.HookOnCompleted, download: core.CloneDownload(cp)})
				case core.StatusFailed:
					m.hookRun.pending = append(m.hookRun.pending, pendingHook{event: core.HookOnFailed, download: core.CloneDownload(cp)})
				}
			}
		}
		if downloadChanged(existing, &cp) {
			changed = true
			cp.UpdatedAt = now
			m.emitEvent(core.SSEEventSpecJobUpdated, id, nil)
		} else {
			cp.UpdatedAt = existing.UpdatedAt
		}
	} else {
		m.applyAria2SpeedLocked(id, &cp, now)
		cp.AddedAt = now
		cp.UpdatedAt = now
		changed = true
		if !cp.ExternalOnly {
			saveNeeded = true
		}
	}
	m.reg.Upsert(&cp)
	if !exists {
		m.emitEvent(core.SSEEventSpecJobAdded, id, nil)
		if stored, ok := m.reg.Get(id); ok {
			m.logJobStateChangeLocked(stored, "", "")
		}
	}
	if cp.ParentID != "" {
		if groupChanged, groupSave := m.refreshGroupLocked(cp.ParentID, now); groupChanged {
			changed = true
			saveNeeded = saveNeeded || groupSave
		}
	}
	return changed, saveNeeded
}

func (m *Manager) applyAria2SpeedLocked(id string, cp *core.Download, now time.Time) {
	if cp.Status == core.StatusActive || cp.Status == core.StatusProbing {
		rawDL := cp.DownloadSpeed
		cp.DownloadSpeed = m.smoothSpeedLocked(speedDownloadKey(id), rawDL, now)
		cp.UploadSpeed = m.smoothSpeedLocked(speedUploadKey(id), cp.UploadSpeed, now)
		etaSpeed := m.smoothETASpeedLocked(id, rawDL, now)
		cp.ETA = calcSmoothedETA(cp.Status, cp.TotalBytes, cp.CompletedBytes, etaSpeed, cp.ETA)
		return
	}
	m.clearJobSpeedLocked(id)
}

func (m *Manager) pruneExternalOnlyLocked(seen map[string]struct{}) bool {
	changed := false
	for _, id := range m.reg.OrderedIDs() {
		job, ok := m.reg.Get(id)
		if !ok || !job.ExternalOnly {
			continue
		}
		if _, okSeen := seen[id]; !okSeen {
			m.reg.Remove(id)
			m.clearJobSpeedLocked(id)
			m.emitEvent(core.SSEEventSpecJobRemoved, id, nil)
			changed = true
		}
	}
	return changed
}

func downloadChanged(a, b *core.Download) bool {
	return !core.DownloadFieldsEqualIgnoringLogs(*a, *b)
}
