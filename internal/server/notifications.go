package server

import (
	"fmt"
	"net/http"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func buildNotificationSummary(snap app.Snapshot) core.APINotificationSummary {
	active := 0
	var completedBytes int64
	var totalBytes int64
	for _, dl := range snap.Downloads {
		if dl.Status == core.StatusActive || dl.Status == core.StatusProbing || dl.Status == core.StatusQueued {
			active++
			if dl.TotalBytes > 0 {
				totalBytes += dl.TotalBytes
				completedBytes += dl.CompletedBytes
			}
		}
	}
	speedText := core.FormatSpeed(snap.Stats.DownloadSpeed)
	progressPct := 0
	if totalBytes > 0 {
		progressPct = int((completedBytes * 100) / totalBytes)
		if progressPct > 100 {
			progressPct = 100
		}
	}
	title := core.AppName
	body := "Idle"
	if active > 0 {
		if active == 1 {
			title = "1 active download"
		} else {
			title = fmt.Sprintf("%d active downloads", active)
		}
		body = fmt.Sprintf("%s | %d%%", speedText, progressPct)
	}
	return core.APINotificationSummary{
		ActiveCount:     active,
		TotalSpeedText:  speedText,
		SummaryTitle:    title,
		SummaryBody:     body,
		ProgressPercent: progressPct,
	}
}

func (s *Server) handleNotificationsStream(w http.ResponseWriter, r *http.Request) {
	stream, updates, cleanup, ok := s.beginSSEStream(w)
	if !ok {
		return
	}
	defer cleanup()

	if err := stream.writeHeadersAndRetry(); err != nil {
		return
	}

	var seq uint64 = parseLastEventID(r)
	emit := func(prev *core.APINotificationSummary) (core.APINotificationSummary, bool) {
		summary := buildNotificationSummary(s.svc.Snapshot())
		if prev != nil && *prev == summary {
			return summary, true
		}
		seq++
		payload, err := encodeSSEEventWithID(seq, core.SSEEventNotification, summary)
		if err != nil {
			return summary, false
		}
		if err := stream.writeRaw(payload); err != nil {
			return summary, false
		}
		return summary, true
	}

	last, okEmit := emit(nil)
	if !okEmit {
		return
	}

	stream.runLoop(
		r.Context(),
		updates,
		func() bool {
			var ok bool
			last, ok = emit(&last)
			return ok
		},
		func() bool {
			if last.ActiveCount > 0 || s.svc.HasActiveJobs() {
				var ok bool
				last, ok = emit(&last)
				return ok
			}
			return true
		},
	)
}
