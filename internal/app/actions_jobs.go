package app

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (m *Manager) Retry(id string) error {
	m.mu.Lock()
	job, err := m.lookupJobLocked(id)
	if err != nil {
		m.mu.Unlock()
		return err
	}
	children := m.groupChildrenLocked(id)
	view := core.CloneDownload(*job)
	if len(children) > 0 {
		view = aggregateGroup(view, children)
	}
	if view.Status != core.StatusFailed && view.Status != core.StatusCanceled {
		m.mu.Unlock()
		return fmt.Errorf("download %q is not failed or canceled", id)
	}
	if len(children) > 0 {
		m.mu.Unlock()
		return m.retryGroup(view)
	}

	if view.Engine == core.EngineAria2 {
		params, err := m.prepareRetryAria2Locked(id, view)
		m.mu.Unlock()
		if err != nil {
			return err
		}
		return m.retryAria2(params)
	}
	ytAvail := m.health.YtDlpAvailable
	ytMsg := m.health.YtDlpMessage
	m.mu.Unlock()
	return m.retryYtDlp(id, view, ytAvail, ytMsg)
}

type aria2RetryParams struct {
	id      string
	job     core.Download
	client  Aria2Client
	avail   bool
	ext     bool
	baseCtx context.Context
}

func (m *Manager) prepareRetryAria2Locked(id string, job core.Download) (aria2RetryParams, error) {
	if _, busy := m.retrying[id]; busy {
		return aria2RetryParams{}, fmt.Errorf("download %q retry already in progress", id)
	}
	p := aria2RetryParams{
		id:      id,
		job:     job,
		client:  m.aria2Client,
		avail:   m.health.Aria2Available,
		ext:     m.health.Aria2External,
		baseCtx: m.actionContextLocked(),
	}
	m.retrying[id] = struct{}{}
	return p, nil
}

func (m *Manager) retryGroup(parent core.Download) error {
	added, err := m.Add(core.AddRequest{
		Input:  parent.Source,
		Dir:    filepath.Dir(parent.Dir),
		Engine: core.EngineYtDlp,
		Title:  parent.Title,
		Media:  parent.Media,
	})
	if err != nil && len(added) == 0 {
		return err
	}
	if removeErr := m.Remove(parent.ID, false); removeErr != nil {
		return errors.Join(err, removeErr)
	}
	return err
}

func (m *Manager) retryAria2(p aria2RetryParams) error {
	id, job, client, avail, ext, baseCtx := p.id, p.job, p.client, p.avail, p.ext, p.baseCtx
	oldGID := aria2GID(&job)
	source := job.Source
	kind := job.SourceKind
	dir := job.Dir
	title := job.Title
	media := job.Media
	category := job.Category
	tags := slices.Clone(job.Tags)
	speedLimit := job.SpeedLimit
	format := job.Format
	logTail := slices.Clone(job.LogTail)
	subfiles := slices.Clone(job.Subfiles)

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
		Category:     category,
		Tags:         tags,
		SpeedLimit:   speedLimit,
		Format:       format,
		LogTail:      logTail,
		Subfiles:     subfiles,
		AddedAt:      now,
		UpdatedAt:    now,
		ExternalOnly: false,
	}

	m.mu.Lock()
	if m.stopped {
		m.mu.Unlock()
		cleanupOrphanedAria2GID(client, newGID)
		return errManagerStopped
	}
	m.reg.Remove(id)
	m.clearJobSpeedLocked(id)
	if oldGID != "" && oldGID != newGID {
		m.reg.UnmarkSubmitted(oldGID)
	}
	m.reg.MarkSubmitted(newGID)
	m.reg.Upsert(&dl)
	m.mu.Unlock()

	m.nudgePoll()
	m.scheduleSave()
	m.emitEvent(core.SSEEventSpecJobRemoved, id, nil)
	m.emitEvent(core.SSEEventSpecJobAdded, dl.ID, nil)
	m.notify()
	return nil
}

func (m *Manager) retryYtDlp(id string, job core.Download, ytAvail bool, ytMsg string) error {
	if !ytAvail {
		msg := ytMsg
		if msg == "" {
			msg = errYtDlpUnavailable.Error()
		}
		return errors.New(msg)
	}
	source := job.Source
	dir := job.Dir
	media := job.Media
	title := job.Title

	added, err := m.Add(core.AddRequest{
		Input:  source,
		Dir:    dir,
		Engine: core.EngineYtDlp,
		Media:  media,
		Title:  title,
	})
	if err != nil {
		return err
	}
	if len(added) > 0 {
		m.mu.Lock()
		m.reg.Remove(id)
		m.clearJobSpeedLocked(id)
		m.mu.Unlock()
		m.scheduleSave()
		m.emitEvent(core.SSEEventSpecJobRemoved, id, nil)
		m.notify()
	}
	return nil
}

func (m *Manager) Remove(id string, deleteFiles bool) error {
	m.mu.Lock()
	children := m.groupChildrenLocked(id)
	childIDs := make([]string, 0, len(children))
	if len(children) > 0 {
		parent, ok := m.reg.Get(id)
		if ok {
			view := aggregateGroup(core.CloneDownload(*parent), children)
			parent.Files = view.Files
			parent.Subfiles = view.Subfiles
		}
		for _, child := range children {
			childIDs = append(childIDs, child.ID)
		}
	}
	m.mu.Unlock()
	var errs []error
	for _, childID := range childIDs {
		if err := m.Remove(childID, false); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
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
	isGroup := job.IsGroup
	status := job.Status
	gid := aria2GID(job)
	dir := job.Dir
	files := append([]string(nil), job.Files...)
	client := m.aria2Client
	a2Avail := m.health.Aria2Available
	baseCtx := m.actionContextLocked()
	m.mu.Unlock()

	switch engine {
	case core.EngineAria2:
		if isGroup {
			break
		}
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
	}

	var deleteErr error
	if deleteFiles {
		m.mu.Lock()
		if cur, exists := m.reg.Get(id); exists {
			dir = cur.Dir
			files = append([]string(nil), cur.Files...)
		}
		rootDir := m.cfgSvc.Current().DownloadDir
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
	m.clearJobSpeedLocked(id)
	if gid != "" {
		if merge := m.merges[gid]; merge != nil && merge.cancel != nil {
			merge.cancel()
		}
		delete(m.merges, gid)
		m.reg.UnmarkSubmitted(gid)
	}
	m.mu.Unlock()

	if engine == core.EngineAria2 {
		m.nudgePoll()
	}
	m.scheduleSave()
	m.emitEvent(core.SSEEventSpecJobRemoved, id, nil)
	m.notify()
	return true, deleteErr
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
		if job.ParentID != "" {
			continue
		}
		status := job.Status
		if job.IsGroup {
			status = aggregateGroup(core.CloneDownload(*job), m.groupChildrenLocked(job.ID)).Status
		}
		if _, match := allowed[status]; match {
			ids = append(ids, job.ID)
		}
	}
	m.mu.Unlock()

	cleared := 0
	var errs []error
	for _, id := range ids {
		m.mu.Lock()
		isGroup := len(m.groupChildrenLocked(id)) > 0
		m.mu.Unlock()
		var removed bool
		var err error
		if isGroup {
			err = m.Remove(id, false)
			removed = err == nil
		} else {
			removed, err = m.removeFiltered(id, false, allowed)
		}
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
		if job.ParentID != "" {
			continue
		}
		status := job.Status
		if job.IsGroup {
			status = aggregateGroup(core.CloneDownload(*job), m.groupChildrenLocked(job.ID)).Status
		}
		if status == core.StatusFailed || status == core.StatusCanceled {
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
