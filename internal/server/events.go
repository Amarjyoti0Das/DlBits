package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/Amarjyoti0Dev/DlBits/internal/core"
)

const (
	sseTickInterval  = 500 * time.Millisecond
	sseKeepaliveTick = 15 * time.Second
	sseWriteTimeout  = 10 * time.Second
)

type logEvent struct {
	ID    string   `json:"id"`
	Lines []string `json:"lines"`
}

type logCursor []string

func encodeSSEEvent(event string, value any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode SSE %s event: %w", event, err)
	}
	return []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", event, data)), nil
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return
	}

	updates := s.svc.Subscribe()
	defer s.svc.Unsubscribe(updates)

	current := buildSnapshot(s.svc)
	initial, err := encodeSSEEvent("snapshot", current)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to encode snapshot")
		return
	}

	rc := http.NewResponseController(w)
	writeRaw := func(payload []byte) error {
		_ = rc.SetWriteDeadline(time.Now().Add(sseWriteTimeout))
		if _, err := w.Write(payload); err != nil {
			return err
		}
		flusher.Flush()
		return nil
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-store")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	if err := writeRaw([]byte("retry: 1000\n\n")); err != nil {
		return
	}
	if err := writeRaw(initial); err != nil {
		return
	}

	writeSSE := func(event string, value any) error {
		payload, err := encodeSSEEvent(event, value)
		if err != nil {
			return err
		}
		if err := writeRaw(payload); err != nil {
			return fmt.Errorf("write SSE %s event: %w", event, err)
		}
		return nil
	}

	seenLogs := seedLogCursors(current.Downloads)
	ticker := time.NewTicker(sseTickInterval)
	defer ticker.Stop()
	keepalive := time.NewTicker(sseKeepaliveTick)
	defer keepalive.Stop()

	refresh := func() bool {
		next := buildSnapshot(s.svc)
		if snapshotsEqualIgnoringLogs(current, next) {
			if err := emitNewLogs(writeSSE, seenLogs, next.Downloads); err != nil {
				return false
			}
		} else {
			if err := writeSSE("snapshot", next); err != nil {
				return false
			}
			seenLogs = seedLogCursors(next.Downloads)
		}
		current = next
		return true
	}

	for {
		select {
		case <-r.Context().Done():
			return
		case _, ok := <-updates:
			if !ok {
				_ = refresh()
				return
			}
			if !refresh() {
				return
			}
		case <-ticker.C:
			if hasActiveDownloads(current.Downloads) {
				if !refresh() {
					return
				}
			}
		case <-keepalive.C:
			if err := writeRaw([]byte(": keepalive\n\n")); err != nil {
				return
			}
		}
	}
}

func hasActiveDownloads(downloads []downloadView) bool {
	for _, dl := range downloads {
		if dl.Status == core.StatusActive || dl.Status == core.StatusProbing || dl.Status == core.StatusQueued {
			return true
		}
	}
	return false
}

func snapshotsEqualIgnoringLogs(a, b snapshotResponse) bool {
	if a.Stats != b.Stats || a.Health != b.Health || a.Config != b.Config || len(a.Downloads) != len(b.Downloads) {
		return false
	}
	for i := range a.Downloads {
		if !downloadViewsEqualIgnoringLogs(a.Downloads[i], b.Downloads[i]) {
			return false
		}
	}
	return true
}

func downloadViewsEqualIgnoringLogs(a, b downloadView) bool {
	return a.CanDeleteFiles == b.CanDeleteFiles &&
		core.DownloadFieldsEqualIgnoringLogs(a.Download, b.Download)
}

func seedLogCursors(downloads []downloadView) map[string]logCursor {
	cursors := make(map[string]logCursor, len(downloads))
	for _, dl := range downloads {
		cursors[dl.ID] = cloneLogTail(dl.LogTail)
	}
	return cursors
}

func cloneLogTail(tail []string) logCursor {
	if len(tail) == 0 {
		return logCursor{}
	}
	return slices.Clone(tail)
}

func logOverlap(prev, next []string) int {
	if len(prev) == 0 || len(next) == 0 {
		return 0
	}
	if slices.Equal(prev, next) {
		return len(next)
	}
	pi := make([]int, len(next))
	for i, j := 1, 0; i < len(next); i++ {
		for j > 0 && next[i] != next[j] {
			j = pi[j-1]
		}
		if next[i] == next[j] {
			j++
		}
		pi[i] = j
	}
	q := 0
	for i, line := range prev {
		for q > 0 && line != next[q] {
			q = pi[q-1]
		}
		if line == next[q] {
			q++
		}
		if q == len(next) {
			if i == len(prev)-1 {
				return q
			}
			q = pi[q-1]
		}
	}
	return q
}

func emitNewLogs(writeSSE func(string, any) error, cursors map[string]logCursor, downloads []downloadView) error {
	present := make(map[string]struct{}, len(downloads))
	for _, dl := range downloads {
		present[dl.ID] = struct{}{}
		tail := dl.LogTail
		prev, exists := cursors[dl.ID]
		overlap := 0
		if exists {
			overlap = logOverlap(prev, tail)
		}
		if overlap < len(tail) {
			lines := make([]string, len(tail)-overlap)
			copy(lines, tail[overlap:])
			if err := writeSSE("log", logEvent{ID: dl.ID, Lines: lines}); err != nil {
				return err
			}
		}
		if !exists || overlap != len(tail) || len(prev) != len(tail) {
			cursors[dl.ID] = cloneLogTail(tail)
		}
	}
	for id := range cursors {
		if _, ok := present[id]; !ok {
			delete(cursors, id)
		}
	}
	return nil
}
