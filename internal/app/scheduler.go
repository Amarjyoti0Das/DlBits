package app

import (
	"sort"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

// pickQueuedToStart returns queued jobs ordered by (Priority DESC, AddedAt ASC)
// up to the remaining global concurrency budget across all engines.
func pickQueuedToStart(jobs map[string]core.Job, maxConcurrent int) []core.Job {
	if maxConcurrent <= 0 {
		maxConcurrent = 1
	}
	running := 0
	var queued []core.Job
	for _, j := range jobs {
		switch j.Status {
		case core.StatusActive, core.StatusProbing:
			running++
		case core.StatusQueued:
			queued = append(queued, j)
		}
	}
	available := maxConcurrent - running
	if available <= 0 || len(queued) == 0 {
		return nil
	}
	sort.Slice(queued, func(i, j int) bool {
		if queued[i].Priority != queued[j].Priority {
			return queued[i].Priority > queued[j].Priority
		}
		if !queued[i].AddedAt.Equal(queued[j].AddedAt) {
			return queued[i].AddedAt.Before(queued[j].AddedAt)
		}
		return queued[i].ID < queued[j].ID
	})
	if len(queued) > available {
		queued = queued[:available]
	}
	return queued
}

// computeStats calculates aggregate speeds and canonical tab counts across all jobs.
func computeStats(jobs map[string]core.Job) core.GlobalStats {
	var st core.GlobalStats
	for _, j := range jobs {
		st.Tabs.All++
		if j.Status == core.StatusActive || j.Status == core.StatusProbing {
			st.DownloadSpeed += j.Progress.DownloadSpeed
			st.UploadSpeed += j.Progress.UploadSpeed
		}
		switch j.Status {
		case core.StatusActive, core.StatusProbing:
			st.ActiveCount++
			st.Tabs.Running++
		case core.StatusQueued:
			st.QueuedCount++
			st.Tabs.Pending++
		case core.StatusPaused:
			st.PausedCount++
			st.Tabs.Pending++
		case core.StatusCompleted:
			st.CompletedCount++
			st.Tabs.Completed++
		case core.StatusFailed:
			st.FailedCount++
			st.Tabs.Failed++
		case core.StatusCanceled:
			st.CanceledCount++
			st.Tabs.Failed++
		}
	}
	return st
}
