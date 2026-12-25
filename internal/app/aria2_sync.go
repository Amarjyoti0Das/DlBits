package app

import (
	"context"
	"slices"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m *Manager) pollLoop(ctx context.Context) {
	defer m.wg.Done()

	for {
		interval := m.currentPollInterval()
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-m.pollNudge:
			timer.Stop()
		case <-timer.C:
		}
		if ctx.Err() != nil {
			return
		}
		m.syncAria2(ctx)
	}
}

func (m *Manager) currentPollInterval() time.Duration {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.health.Aria2Available {
		return pollIntervalIdle
	}
	for _, job := range m.reg.All() {
		if job.Engine == core.EngineAria2 && hasStatus(job, core.StatusActive, core.StatusQueued, core.StatusProbing) {
			return pollIntervalActive
		}
	}
	return pollIntervalIdle
}

func (m *Manager) syncAria2(parentCtx context.Context) {
	m.syncAria2Mode(parentCtx, false)
}

func (m *Manager) syncAria2Initial(parentCtx context.Context) {
	m.syncAria2Mode(parentCtx, true)
}

func (m *Manager) syncAria2Mode(parentCtx context.Context, reconcileMissing bool) {
	m.mu.Lock()
	client := m.a2Client
	ext := m.health.Aria2External
	m.mu.Unlock()

	if client == nil {
		return
	}

	opCtx, cancel := context.WithTimeout(parentCtx, rpcOpTimeout)
	defer cancel()

	active, errActive := client.TellActive(opCtx)
	waiting, errWaiting := client.TellWaiting(opCtx, 0, aria2ListLimit)
	stopped, errStopped := client.TellStopped(opCtx, 0, aria2ListLimit)
	stat, errStat := client.GetGlobalStat(opCtx)

	if errActive != nil && errWaiting != nil && errStopped != nil {
		if parentCtx.Err() != nil {
			return
		}
		m.markAria2Disconnected(errActive)
		return
	}

	allTellOK := errActive == nil && errWaiting == nil && errStopped == nil
	combined := make([]core.Download, 0, len(active)+len(waiting)+len(stopped))
	combined = append(combined, active...)
	combined = append(combined, waiting...)
	combined = append(combined, stopped...)

	changed, saveNeeded := m.applyAria2SyncMode(combined, stat, errStat == nil, allTellOK, ext, reconcileMissing)
	if saveNeeded {
		m.scheduleSave()
	}
	if changed {
		m.notify()
	}
}

func (m *Manager) markAria2Disconnected(err error) {
	msg := core.SanitizeText(err.Error())
	m.mu.Lock()
	changed := m.health.Aria2Available || m.health.Aria2Message != msg
	m.health.Aria2Available = false
	m.health.Aria2Message = msg
	m.a2Stats = core.GlobalStats{}
	m.clearSpeedLocked(globalA2DLKey, globalA2ULKey)
	m.mu.Unlock()
	if changed {
		m.notify()
	}
}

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
		if m.a2Stats != stat {
			m.a2Stats = stat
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

func (m *Manager) markAria2AvailableLocked(ext bool) bool {
	if m.health.Aria2Available {
		return false
	}
	m.health.Aria2Available = true
	msg := strings.TrimSpace(m.health.Aria2Message)
	if msg == "" || msg[0] < '0' || msg[0] > '9' {
		if ext {
			m.health.Aria2Message = "external"
		} else {
			m.health.Aria2Message = "running"
		}
		if m.a2 != nil && !ext {
			backend := m.a2
			m.wg.Add(1)
			go func() {
				defer m.wg.Done()
				if ver := core.SanitizeText(strings.TrimSpace(backend.Version())); ver != "" {
					m.mu.Lock()
					if !m.stopped && m.health.Aria2Available && !m.health.Aria2External && m.health.Aria2Message != ver {
						m.health.Aria2Message = ver
						m.mu.Unlock()
						m.notify()
						return
					}
					m.mu.Unlock()
				}
			}()
		}
	}
	return true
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
			handoffs[nextGID] = cloneDownload(oldJob)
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
		job.Status = core.StatusPaused
		job.DownloadSpeed = 0
		job.ETA = 0
		job.UpdatedAt = now
		m.clearJobSpeedLocked(id)
		changed = true
		saveNeeded = true
	}
	return changed, saveNeeded
}

func (m *Manager) mergeAria2ItemWithHandoffLocked(id, gid string, item *core.Download, prior *core.Download, ext bool, now time.Time) (bool, bool) {
	cp := cloneDownload(item)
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
	cp := cloneDownload(item)
	cp.ID = id
	cp.ExternalID = gid
	cp.Engine = core.EngineAria2
	cp.ExternalOnly = ext && !m.reg.HasSubmitted(gid)

	changed := false
	saveNeeded := false
	if existing, exists := m.reg.Get(id); exists {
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
		if existing.Media != (core.MediaOptions{}) {
			cp.Media = existing.Media
		}

		if existing.Status == core.StatusActive && cp.Status == core.StatusActive {
			if cp.CompletedBytes < existing.CompletedBytes {
				cp.CompletedBytes = existing.CompletedBytes
			}
			if cp.TotalBytes == 0 && existing.TotalBytes > 0 {
				cp.TotalBytes = existing.TotalBytes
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
				(m.lastProgressSave.IsZero() || now.Sub(m.lastProgressSave) >= progressSaveInterval) {
				saveNeeded = true
				m.lastProgressSave = now
			}
		}
		if cp.Status == core.StatusActive || cp.Status == core.StatusProbing {
			cp.DownloadSpeed = m.smoothSpeedLocked(speedDLKey(id), cp.DownloadSpeed, now)
			cp.UploadSpeed = m.smoothSpeedLocked(speedULKey(id), cp.UploadSpeed, now)
			cp.ETA = calcSmoothedETA(cp.Status, cp.TotalBytes, cp.CompletedBytes, cp.DownloadSpeed, cp.ETA)
		} else {
			m.clearJobSpeedLocked(id)
		}
		if downloadChanged(existing, &cp) {
			changed = true
			cp.UpdatedAt = now
		} else {
			cp.UpdatedAt = existing.UpdatedAt
		}
	} else {
		if cp.Status == core.StatusActive || cp.Status == core.StatusProbing {
			cp.DownloadSpeed = m.smoothSpeedLocked(speedDLKey(id), cp.DownloadSpeed, now)
			cp.UploadSpeed = m.smoothSpeedLocked(speedULKey(id), cp.UploadSpeed, now)
			cp.ETA = calcSmoothedETA(cp.Status, cp.TotalBytes, cp.CompletedBytes, cp.DownloadSpeed, cp.ETA)
		} else {
			m.clearJobSpeedLocked(id)
		}
		cp.AddedAt = now
		cp.UpdatedAt = now
		changed = true
		if !cp.ExternalOnly {
			saveNeeded = true
		}
	}
	m.reg.Upsert(&cp)
	return changed, saveNeeded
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
			changed = true
		}
	}
	return changed
}

func (m *Manager) nudgePoll() {
	nudge(m.pollNudge)
}

func downloadChanged(a, b *core.Download) bool {
	return !core.DownloadFieldsEqualIgnoringLogs(*a, *b)
}
