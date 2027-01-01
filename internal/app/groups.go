package app

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

var errNoEligibleSubtasks = errors.New("no subtasks are eligible for this action")

func (m *Manager) snapshotDownloadsLocked() []core.Download {
	downloads := m.reg.SnapshotDownloads()
	for i := range downloads {
		downloads[i] = m.downloadViewLocked(&downloads[i])
	}
	return downloads
}

func (m *Manager) downloadViewLocked(job *core.Download) core.Download {
	view := core.CloneDownload(*job)
	children := m.groupChildrenLocked(job.ID)
	if len(children) == 0 {
		return view
	}
	return aggregateGroup(view, children)
}

func (m *Manager) groupChildrenLocked(parentID string) []*core.Download {
	children := make([]*core.Download, 0)
	for _, job := range m.reg.All() {
		if job.ParentID == parentID {
			children = append(children, job)
		}
	}
	return children
}

func (m *Manager) cancelGroupMerges(parentID string) bool {
	m.mu.Lock()
	var cancels []context.CancelFunc
	for _, child := range m.groupChildrenLocked(parentID) {
		if merge := m.merges[child.ExternalID]; merge != nil && merge.cancel != nil {
			cancels = append(cancels, merge.cancel)
		}
	}
	m.mu.Unlock()
	for _, cancel := range cancels {
		cancel()
	}
	return len(cancels) > 0
}

func (m *Manager) actOnSubtasks(id string, eligible func(core.Status) bool, action func(string) error) (bool, error) {
	m.mu.Lock()
	children := m.groupChildrenLocked(id)
	ids := make([]string, 0, len(children))
	for _, child := range children {
		if eligible(child.Status) {
			ids = append(ids, child.ID)
		}
	}
	m.mu.Unlock()
	if len(ids) == 0 {
		if len(children) == 0 {
			return false, nil
		}
		return true, errNoEligibleSubtasks
	}
	var errs []error
	for _, childID := range ids {
		if err := action(childID); err != nil {
			errs = append(errs, groupSubtaskError(childID, err))
		}
	}
	return true, errors.Join(errs...)
}

func (m *Manager) refreshGroupLocked(parentID string, now time.Time) (bool, bool) {
	parent, ok := m.reg.Get(parentID)
	if !ok {
		return false, false
	}
	view := aggregateGroup(core.CloneDownload(*parent), m.groupChildrenLocked(parentID))
	if core.DownloadFieldsEqualIgnoringLogs(*parent, view) {
		return false, false
	}
	statusChanged := parent.Status != view.Status
	previousStatus := parent.Status
	previousError := parent.ErrorMessage
	*parent = view
	m.logJobStateChangeLocked(parent, previousStatus, previousError)
	parent.UpdatedAt = now
	m.reg.MarkDirty(parentID)
	m.emitEvent(core.SSEEventSpecJobUpdated, parentID, nil)
	if statusChanged && parent.Status == core.StatusCompleted {
		m.hookRun.pending = append(m.hookRun.pending, pendingHook{event: core.HookOnCompleted, download: core.CloneDownload(*parent)})
	} else if statusChanged && parent.Status == core.StatusFailed {
		m.hookRun.pending = append(m.hookRun.pending, pendingHook{event: core.HookOnFailed, download: core.CloneDownload(*parent)})
	}
	return true, true
}

func aggregateGroup(parent core.Download, children []*core.Download) core.Download {
	parent.Subfiles = make([]core.Subfile, 0, len(children))
	parent.Files = nil
	parent.TotalBytes = 0
	parent.CompletedBytes = 0
	parent.DownloadSpeed = 0
	parent.UploadSpeed = 0
	parent.Connections = 0
	parent.Seeders = 0
	parent.Peers = 0
	parent.ErrorMessage = ""
	parent.Progress = 0
	parent.ETA = 0
	parent.IsMerging = false
	parent.MergeProgress = nil

	var active, queued, paused, probing, failed, canceled, completed int
	allSizesKnown := true
	for _, child := range children {
		parent.Subfiles = append(parent.Subfiles, core.Subfile{
			ID:             child.ID,
			Title:          child.Title,
			Kind:           "task",
			TotalBytes:     child.TotalBytes,
			CompletedBytes: child.CompletedBytes,
			DownloadSpeed:  child.DownloadSpeed,
			ETA:            child.ETA,
			Progress:       child.Progress,
			Status:         child.Status,
		})
		parent.Files = append(parent.Files, child.Files...)
		parent.TotalBytes += child.TotalBytes
		parent.CompletedBytes += child.CompletedBytes
		parent.DownloadSpeed += child.DownloadSpeed
		parent.UploadSpeed += child.UploadSpeed
		parent.Connections += child.Connections
		parent.Seeders += child.Seeders
		parent.Peers += child.Peers
		allSizesKnown = allSizesKnown && child.TotalBytes > 0
		if child.IsMerging {
			parent.IsMerging = true
			if child.MergeProgress != nil {
				progress := *child.MergeProgress
				parent.MergeProgress = &progress
			}
		}
		switch child.Status {
		case core.StatusActive:
			active++
		case core.StatusProbing:
			probing++
		case core.StatusQueued:
			queued++
		case core.StatusPaused:
			paused++
		case core.StatusFailed:
			failed++
			if parent.ErrorMessage == "" {
				parent.ErrorMessage = child.ErrorMessage
			}
		case core.StatusCanceled:
			canceled++
		case core.StatusCompleted:
			completed++
		}
	}
	if parent.TotalBytes > 0 && allSizesKnown {
		parent.Progress = core.ClampProgress(float64(parent.CompletedBytes) / float64(parent.TotalBytes) * 100)
	} else if len(parent.Subfiles) > 0 {
		for _, sub := range parent.Subfiles {
			parent.Progress += sub.Progress
		}
		parent.Progress /= float64(len(parent.Subfiles))
	}
	switch {
	case len(children) == 0:
		parent.Status = core.StatusFailed
	case parent.IsMerging:
		parent.Status = core.StatusActive
	case completed == len(children):
		parent.Status = core.StatusCompleted
		parent.Progress = 100
	case active > 0:
		parent.Status = core.StatusActive
	case probing > 0:
		parent.Status = core.StatusProbing
	case queued > 0:
		parent.Status = core.StatusQueued
	case paused > 0:
		parent.Status = core.StatusPaused
	case failed > 0:
		parent.Status = core.StatusFailed
	case canceled > 0:
		parent.Status = core.StatusCanceled
	default:
		parent.Status = core.StatusQueued
	}
	if parent.Status == core.StatusActive && parent.DownloadSpeed > 0 && parent.TotalBytes > parent.CompletedBytes {
		parent.ETA = core.CalcETA(parent.TotalBytes, parent.CompletedBytes, parent.DownloadSpeed)
	}
	return parent
}

func groupSubtaskError(id string, err error) error {
	return fmt.Errorf("subtask %s: %w", id, err)
}
