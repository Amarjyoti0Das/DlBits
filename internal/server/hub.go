package server

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/Amarjyoti0Das/DlBits/internal/app"
)

const replayBufferSize = 1000

type encodedEvent struct {
	seq     uint64
	payload []byte
}

// Hub fans out pre-serialized DeltaEvents from a single actor subscription
// so serialization cost is O(1) regardless of connected SSE client count.
type Hub struct {
	svc    app.Service
	mu     sync.RWMutex
	replay []encodedEvent
	subs   map[chan encodedEvent]struct{}
	stopCh chan struct{}
	doneCh chan struct{}
}

// NewHub creates a Hub subscribed to svc.
func NewHub(svc app.Service) *Hub {
	return &Hub{
		svc:    svc,
		replay: make([]encodedEvent, 0, replayBufferSize),
		subs:   make(map[chan encodedEvent]struct{}),
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
}

// Start runs the broadcast loop until Stop is called or svc closes its stream.
func (h *Hub) Start() {
	updates := h.svc.Subscribe()
	go func() {
		defer close(h.doneCh)
		defer h.svc.Unsubscribe(updates)
		for {
			select {
			case <-h.stopCh:
				h.closeAll()
				return
			case ev, ok := <-updates:
				if !ok {
					h.closeAll()
					return
				}
				payload, err := formatSSE(ev)
				if err != nil {
					continue
				}
				encoded := encodedEvent{seq: ev.Seq, payload: payload}
				h.mu.Lock()
				if len(h.replay) >= replayBufferSize {
					copy(h.replay, h.replay[1:])
					h.replay[len(h.replay)-1] = encoded
				} else {
					h.replay = append(h.replay, encoded)
				}
				for ch := range h.subs {
					select {
					case ch <- encoded:
					default:
					}
				}
				h.mu.Unlock()
			}
		}
	}()
}

// Stop terminates the hub loop and closes all subscriber channels.
func (h *Hub) Stop() {
	select {
	case <-h.stopCh:
	default:
		close(h.stopCh)
	}
	<-h.doneCh
}

func (h *Hub) closeAll() {
	h.mu.Lock()
	for ch := range h.subs {
		close(ch)
		delete(h.subs, ch)
	}
	h.mu.Unlock()
}

// Subscribe returns a live encoded event channel and any replayable events with Seq > lastSeq.
// If lastSeq is older than the replay buffer, gapExceeded is true so the caller sends a fresh snapshot.
func (h *Hub) Subscribe(lastSeq uint64) (ch chan encodedEvent, replay []encodedEvent, gapExceeded bool) {
	ch = make(chan encodedEvent, 64)
	h.mu.Lock()
	defer h.mu.Unlock()
	if lastSeq > 0 {
		switch {
		case len(h.replay) == 0, lastSeq < h.replay[0].seq-1:
			gapExceeded = true
		default:
			for _, ev := range h.replay {
				if ev.seq > lastSeq {
					replay = append(replay, ev)
				}
			}
		}
	}
	h.subs[ch] = struct{}{}
	return ch, replay, gapExceeded
}

// Unsubscribe removes a client channel from the hub.
func (h *Hub) Unsubscribe(ch chan encodedEvent) {
	h.mu.Lock()
	if _, ok := h.subs[ch]; ok {
		delete(h.subs, ch)
		close(ch)
	}
	h.mu.Unlock()
}

func formatSSE(ev app.DeltaEvent) ([]byte, error) {
	data, err := json.Marshal(ev)
	if err != nil {
		return nil, err
	}
	return []byte(fmt.Sprintf("id: %d\nevent: %s\ndata: %s\n\n", ev.Seq, ev.Kind, data)), nil
}
