package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	sseTickInterval  = 500 * time.Millisecond
	sseKeepaliveTick = 15 * time.Second
	sseWriteTimeout  = 10 * time.Second
)

func encodeSSEEventWithID(id uint64, event string, value any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("encode SSE %s event: %w", event, err)
	}
	if id > 0 {
		return []byte(fmt.Sprintf("id: %d\nevent: %s\ndata: %s\n\n", id, event, data)), nil
	}
	return []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", event, data)), nil
}

func encodeSSEEvent(event string, value any) ([]byte, error) {
	return encodeSSEEventWithID(0, event, value)
}

func parseLastEventID(r *http.Request) uint64 {
	raw := strings.TrimSpace(r.Header.Get(core.HeaderLastEventID))
	if raw == "" {
		return 0
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0
	}
	return id
}

type sseStream struct {
	w       http.ResponseWriter
	flusher http.Flusher
	rc      *http.ResponseController
}

func (s *Server) beginSSEStream(w http.ResponseWriter) (*sseStream, <-chan struct{}, func(), bool) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming unsupported")
		return nil, nil, nil, false
	}
	updates := s.svc.Subscribe()
	s.sseClients.Add(1)
	cleanup := func() {
		s.svc.Unsubscribe(updates)
		s.sseClients.Add(-1)
		s.touchActivity()
	}
	return &sseStream{
		w:       w,
		flusher: flusher,
		rc:      http.NewResponseController(w),
	}, updates, cleanup, true
}

func (st *sseStream) writeRaw(payload []byte) error {
	_ = st.rc.SetWriteDeadline(time.Now().Add(sseWriteTimeout))
	if _, err := st.w.Write(payload); err != nil {
		return err
	}
	st.flusher.Flush()
	return nil
}

func (st *sseStream) writeHeadersAndRetry() error {
	st.w.Header().Set(core.HeaderContentType, core.MediaTypeEventStream)
	st.w.Header().Set(core.HeaderCacheControl, core.CacheControlNoCacheNoStore)
	st.w.Header().Set(core.HeaderXAccelBuffering, "no")
	st.w.WriteHeader(http.StatusOK)
	return st.writeRaw([]byte(core.SSERetryLine))
}

func (st *sseStream) runLoop(ctx context.Context, updates <-chan struct{}, onUpdate func() bool, onTick func() bool) {
	ticker := time.NewTicker(sseTickInterval)
	defer ticker.Stop()
	keepalive := time.NewTicker(sseKeepaliveTick)
	defer keepalive.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case _, ok := <-updates:
			if !ok {
				return
			}
			if !onUpdate() {
				return
			}
		case <-ticker.C:
			if !onTick() {
				return
			}
		case <-keepalive.C:
			if err := st.writeRaw([]byte(core.SSEKeepaliveLine)); err != nil {
				return
			}
		}
	}
}

type sseSession struct {
	svc       app.Service
	streamSvc app.EventStreamService
	hasStream bool
	stream    *sseStream
	lastSeq   uint64
}

func (sess *sseSession) currentSeq() uint64 {
	if !sess.hasStream {
		return 0
	}
	return sess.lastSeq
}

func (sess *sseSession) writeEvent(event string, value any) error {
	payload, err := encodeSSEEventWithID(sess.currentSeq(), event, value)
	if err != nil {
		return err
	}
	if err := sess.stream.writeRaw(payload); err != nil {
		return fmt.Errorf("write SSE %s event: %w", event, err)
	}
	return nil
}

func (sess *sseSession) sendInitial(replayed []core.DomainEvent, sendSnap bool, initial []byte) error {
	if err := sess.stream.writeHeadersAndRetry(); err != nil {
		return err
	}
	if sendSnap {
		return sess.stream.writeRaw(initial)
	}
	for _, ev := range replayed {
		payload, encErr := encodeSSEEventWithID(ev.Seq, ev.Type, ev)
		if encErr != nil {
			return encErr
		}
		if err := sess.stream.writeRaw(payload); err != nil {
			return err
		}
	}
	return nil
}

func (sess *sseSession) flushDeltas() (int, bool) {
	if !sess.hasStream {
		return 0, false
	}
	events, latest, needSnap := sess.streamSvc.EventsSince(sess.lastSeq)
	if needSnap {
		next := buildSnapshot(sess.svc)
		sess.lastSeq = latest
		if err := sess.writeEvent(core.SSEEventSnapshot, next); err != nil {
			return 0, false
		}
		return 1, true
	}
	sent := 0
	for _, ev := range events {
		if ev.Seq <= sess.lastSeq {
			continue
		}
		payload, encErr := encodeSSEEventWithID(ev.Seq, ev.Type, ev)
		if encErr != nil {
			return sent, false
		}
		if err := sess.stream.writeRaw(payload); err != nil {
			return sent, false
		}
		sess.lastSeq = ev.Seq
		sent++
	}
	return sent, true
}

func (sess *sseSession) sendSnapshot() bool {
	if sess.hasStream {
		_, latest, _ := sess.streamSvc.EventsSince(sess.lastSeq)
		if latest > sess.lastSeq {
			sess.lastSeq = latest
		}
	}
	next := buildSnapshot(sess.svc)
	return sess.writeEvent(core.SSEEventSnapshot, next) == nil
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	stream, updates, cleanup, ok := s.beginSSEStream(w)
	if !ok {
		return
	}
	defer cleanup()

	streamSvc, hasStream := s.svc.(app.EventStreamService)
	lastEventID := parseLastEventID(r)
	var replayed []core.DomainEvent
	var currentSeq uint64
	sendInitialSnapshot := true
	if hasStream {
		var needSnap bool
		replayed, currentSeq, needSnap = streamSvc.EventsSince(lastEventID)
		if lastEventID > 0 && !needSnap {
			sendInitialSnapshot = false
		}
	}

	var initial []byte
	var err error
	if sendInitialSnapshot {
		current := buildSnapshot(s.svc)
		initial, err = encodeSSEEventWithID(currentSeq, core.SSEEventSnapshot, current)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to encode snapshot")
			return
		}
	}

	sess := &sseSession{
		svc:       s.svc,
		streamSvc: streamSvc,
		hasStream: hasStream,
		stream:    stream,
		lastSeq:   currentSeq,
	}
	if err := sess.sendInitial(replayed, sendInitialSnapshot, initial); err != nil {
		return
	}
	stream.runLoop(
		r.Context(),
		updates,
		func() bool {
			if sess.hasStream {
				_, ok := sess.flushDeltas()
				return ok
			}
			return sess.sendSnapshot()
		},
		func() bool {
			if !sess.svc.HasActiveJobs() {
				return true
			}
			if sess.hasStream {
				_, ok := sess.flushDeltas()
				return ok
			}
			return sess.sendSnapshot()
		},
	)
}
