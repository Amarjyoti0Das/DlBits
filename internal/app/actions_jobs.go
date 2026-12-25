package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

func (m *Manager) Retry(id string) error {
	m.mu.Lock()
	job, err := m.lookupJobLocked(id)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	if job.Status != core.StatusFailed && job.Status != core.StatusCanceled {
		m.mu.Unlock()
		return fmt.Errorf("download %q is not failed or canceled", id)
	}

	if job.Engine == core.EngineAria2 {
		return m.retryAria2Locked(id, job)
	}
	return m.retryYtDlpLocked(id, job)
}

func (m *Manager) retryAria2Locked(id string, job *core.Download) error {
	if _, busy := m.retrying[id]; busy {
		m.mu.Unlock()
		return fmt.Errorf("download %q retry already in progress", id)
	}
	client := m.a2Client
	avail := m.health.Aria2Available
	ext := m.health.Aria2External
	oldGID := aria2GID(job)
	source := job.Source
	kind := job.SourceKind
	dir := job.Dir
	title := job.Title
	media := job.Media
	baseCtx := m.actionContextLocked()
	m.retrying[id] = struct{}{}
	m.mu.Unlock()

	defer func() {
		m.mu.Lock()
		delete(m.retrying, id)
		m.mu.Unlock()
	}()

	opCtx, client, cancel, err := m.prepareAria2Op(baseCtx, client, avail, !ext)
	if err != nil {
		return err
	}
	newGID, err := addAria2Item(opCtx, client, source, kind, dir, "")
	if err == nil && oldGID != "" && oldGID != newGID {
		_ = client.RemoveDownloadResult(opCtx, oldGID)
	}
	cancel()
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	dl := core.Download{
		ID:           core.Aria2IDPrefix + newGID,
		ExternalID:   newGID,
		Source:       source,
		SourceKind:   kind,
		Engine:       core.EngineAria2,
		Title:        title,
		Dir:          dir,
		Status:       core.StatusQueued,
		Media:        media,
		AddedAt:      now,
		UpdatedAt:    now,
		ExternalOnly: false,
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		rmCtx, rmCancel := context.WithTimeout(context.Background(), rpcOpTimeout)
		_ = client.ForceRemove(rmCtx, newGID)
		_ = client.RemoveDownloadResult(rmCtx, newGID)
		rmCancel()
		return errManagerStopped
	}
	m.reg.Remove(id)
	if oldGID != "" && oldGID != newGID {
		m.reg.UnmarkSubmitted(oldGID)
	}
	m.reg.MarkSubmitted(newGID)
	m.reg.Upsert(&dl)
	m.mu.Unlock()

	m.nudgePoll()
	m.scheduleSave()
	m.notify()
	return nil
}

func (m *Manager) retryYtDlpLocked(id string, job *core.Download) error {
	if !m.health.YtDlpAvailable {
		msg := m.health.YtDlpMessage
		m.mu.Unlock()
		if msg == "" {
			msg = errYtDlpUnavailable.Error()
		}
		return errors.New(msg)
	}
	job.Progress = 0
	job.CompletedBytes = 0
	job.TotalBytes = 0
	job.DownloadSpeed = 0
	job.UploadSpeed = 0
	job.ETA = 0
	m.clearJobSpeedLocked(id)
	job.ErrorMessage = ""
	job.Status = core.StatusQueued
	job.UpdatedAt = time.Now().UTC()
	m.ytState.enqueue(id)
	m.mu.Unlock()

	m.scheduleSave()
	m.triggerSchedule()
	m.notify()
	return nil
}

func (m *Manager) Remove(id string, deleteFiles bool) error {
	_, err := m.removeFiltered(id, deleteFiles, nil)
	return err
}

func (m *Manager) removeFiltered(id string, deleteFiles bool, allowedStatuses map[core.Status]struct{}) (bool, error) {
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return false, errManagerStopped
	}
	job, ok := m.reg.Get(id)
	if !ok {
		m.mu.Unlock()
		if allowedStatuses != nil {
			return false, nil
		}
		return false, fmt.Errorf("%w: %q", ErrNotFound, id)
	}
	if allowedStatuses != nil {
		if _, match := allowedStatuses[job.Status]; !match {
			m.mu.Unlock()
			return false, nil
		}
	}
	if deleteFiles && !m.canDeleteFilesLocked(job) {
		m.mu.Unlock()
		return false, errors.New("cannot delete files for remote external aria2 job")
	}
	engine := job.Engine
	status := job.Status
	gid := aria2GID(job)
	dir := job.Dir
	files := append([]string(nil), job.Files...)
	client := m.a2Client
	a2Avail := m.health.Aria2Available
	baseCtx := m.actionContextLocked()
	m.mu.Unlock()

	switch engine {
	case core.EngineAria2:
		if a2Avail && client != nil && gid != "" {
			opCtx, cancel := context.WithTimeout(baseCtx, rpcOpTimeout)
			if status == core.StatusActive || status == core.StatusQueued || status == core.StatusPaused {
				if err := client.ForceRemove(opCtx, gid); err != nil && !isAria2GIDNotFound(err) {
					cancel()
					return false, err
				}
			}
			_ = client.RemoveDownloadResult(opCtx, gid)
			cancel()
		}
	case core.EngineYtDlp:
		handle, running, _, err := m.acquireYtActionTarget(id, nil)
		if err != nil {
			return false, err
		}
		if running {
			_ = handle.Cancel()
			_ = handle.Wait()
		}
	}

	var deleteErr error
	if deleteFiles {
		m.mu.Lock()
		if cur, exists := m.reg.Get(id); exists {
			dir = cur.Dir
			files = append([]string(nil), cur.Files...)
		}
		rootDir := m.cfg.DownloadDir
		m.mu.Unlock()

		if m.store != nil {
			deleteErr = m.store.DeleteJobFiles(dir, files)
		}
		if deleteErr == nil {
			if err := removeJobSubdir(rootDir, dir); err != nil {
				deleteErr = err
			}
		}
	}

	m.mu.Lock()
	if allowedStatuses != nil {
		cur, exists := m.reg.Get(id)
		if !exists {
			m.mu.Unlock()
			return false, nil
		}
		if _, match := allowedStatuses[cur.Status]; !match {
			m.mu.Unlock()
			return false, nil
		}
	}
	m.reg.Remove(id)
	m.ytState.removeJob(id)
	if gid != "" {
		m.reg.UnmarkSubmitted(gid)
	}
	m.mu.Unlock()

	if engine == core.EngineAria2 {
		m.nudgePoll()
	}
	m.scheduleSave()
	m.notify()
	return true, deleteErr
}

func resolveJobSubdir(rootDir, jobDir string) (string, bool) {
	if rootDir == "" || jobDir == "" {
		return "", false
	}
	absRoot, err := filepath.Abs(filepath.Clean(rootDir))
	if err != nil {
		return "", false
	}
	absJob, err := filepath.Abs(filepath.Clean(jobDir))
	if err != nil || absJob == absRoot {
		return "", false
	}
	resolvedRoot := absRoot
	if r, err := filepath.EvalSymlinks(absRoot); err == nil {
		resolvedRoot = r
	}
	resolvedJob, err := filepath.EvalSymlinks(absJob)
	if err != nil || resolvedJob == resolvedRoot {
		return "", false
	}
	if !core.IsPathWithinDir(resolvedRoot, resolvedJob) {
		return "", false
	}
	return resolvedJob, true
}

func removeJobSubdir(rootDir, jobDir string) error {
	resolvedJob, ok := resolveJobSubdir(rootDir, jobDir)
	if !ok {
		return nil
	}
	if err := os.RemoveAll(resolvedJob); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove job directory %q: %w", resolvedJob, err)
	}
	return nil
}

func (m *Manager) ClearByStatus(statuses ...core.Status) (int, error) {
	allowed := make(map[core.Status]struct{}, len(statuses))
	for _, st := range statuses {
		switch st {
		case core.StatusCompleted, core.StatusFailed, core.StatusCanceled:
			allowed[st] = struct{}{}
		}
	}
	if len(allowed) == 0 {
		return 0, nil
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return 0, errManagerStopped
	}
	ids := make([]string, 0)
	for _, job := range m.reg.All() {
		if _, match := allowed[job.Status]; match {
			ids = append(ids, job.ID)
		}
	}
	m.mu.Unlock()

	cleared := 0
	var errs []error
	for _, id := range ids {
		removed, err := m.removeFiltered(id, false, allowed)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if removed {
			cleared++
		}
	}
	return cleared, errors.Join(errs...)
}

func (m *Manager) RetryAllFailed() (int, error) {
	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		return 0, errManagerStopped
	}
	ids := make([]string, 0)
	for _, job := range m.reg.All() {
		if job.Status == core.StatusFailed || job.Status == core.StatusCanceled {
			ids = append(ids, job.ID)
		}
	}
	m.mu.Unlock()

	retried := 0
	var errs []error
	for _, id := range ids {
		if err := m.Retry(id); err != nil {
			errs = append(errs, err)
			continue
		}
		retried++
	}
	return retried, errors.Join(errs...)
}
