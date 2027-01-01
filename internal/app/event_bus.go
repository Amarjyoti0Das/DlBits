package app

import (
	"sync"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const defaultEventRingSize = 1024

type EventBus struct {
	mu      sync.Mutex
	closed  bool
	subs    []chan struct{}
	nextSeq uint64
	cap     int
	buf     []core.DomainEvent
	head    int
	count   int
}

func newEventBus(capacity int) *EventBus {
	if capacity <= 0 {
		capacity = defaultEventRingSize
	}
	return &EventBus{
		cap: capacity,
		buf: make([]core.DomainEvent, capacity),
	}
}

func (b *EventBus) subscribe() <-chan struct{} {
	ch := make(chan struct{}, 1)
	b.mu.Lock()
	if b.closed {
		close(ch)
		b.mu.Unlock()
		return ch
	}
	b.subs = append(b.subs, ch)
	b.mu.Unlock()
	return ch
}

func (b *EventBus) unsubscribe(target <-chan struct{}) {
	if target == nil {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for i, ch := range b.subs {
		if ch == target {
			b.subs = append(b.subs[:i], b.subs[i+1:]...)
			close(ch)
			return
		}
	}
}

func (b *EventBus) append(eventType, jobID string, payload any) core.DomainEvent {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.nextSeq++
	ev := core.DomainEvent{
		Seq:       b.nextSeq,
		Type:      eventType,
		Timestamp: time.Now().UTC(),
		JobID:     jobID,
		Payload:   payload,
	}
	if b.count < b.cap {
		b.buf[(b.head+b.count)%b.cap] = ev
		b.count++
	} else {
		b.buf[b.head] = ev
		b.head = (b.head + 1) % b.cap
	}
	return ev
}

func (b *EventBus) since(lastSeq uint64) ([]core.DomainEvent, uint64, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	cur := b.nextSeq
	if lastSeq == 0 || lastSeq > cur {
		return nil, cur, true
	}
	if lastSeq == cur {
		return nil, cur, false
	}
	if b.count == 0 {
		return nil, cur, true
	}
	oldest := b.buf[b.head].Seq
	if lastSeq+1 < oldest {
		return nil, cur, true
	}
	needed := int(cur - lastSeq)
	startOffset := int((lastSeq + 1) - oldest)
	out := make([]core.DomainEvent, needed)
	for i := 0; i < needed; i++ {
		out[i] = b.buf[(b.head+startOffset+i)%b.cap]
	}
	return out, cur, false
}

func (b *EventBus) notify() {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, ch := range b.subs {
		nudge(ch)
	}
}

func (b *EventBus) closeAll() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.closed = true
	for _, ch := range b.subs {
		close(ch)
	}
	b.subs = nil
}
