package app

import (
	"testing"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func TestEventRingAppendAndSince(t *testing.T) {
	r := newEventBus(3)
	evs, latest, needSnap := r.since(0)
	if !needSnap || latest != 0 || len(evs) != 0 {
		t.Fatalf("empty ring since(0): needSnap=%v latest=%d len=%d", needSnap, latest, len(evs))
	}

	r.append(core.SSEEventSpecJobAdded, "j1", nil)
	r.append(core.SSEEventSpecJobUpdated, "j1", nil)
	r.append(core.SSEEventSpecJobRemoved, "j1", nil)

	evs, latest, needSnap = r.since(1)
	if needSnap || latest != 3 || len(evs) != 2 {
		t.Fatalf("since(1): needSnap=%v latest=%d len=%d", needSnap, latest, len(evs))
	}
	if evs[0].Seq != 2 || evs[1].Seq != 3 {
		t.Fatalf("unexpected seqs: %d, %d", evs[0].Seq, evs[1].Seq)
	}

	evs, latest, needSnap = r.since(3)
	if needSnap || latest != 3 || len(evs) != 0 {
		t.Fatalf("since(3): needSnap=%v latest=%d len=%d", needSnap, latest, len(evs))
	}

	r.append(core.SSEEventSpecConfigUpdated, "", nil)
	evs, latest, needSnap = r.since(1)
	if needSnap || latest != 4 || len(evs) != 3 {
		t.Fatalf("wrapped ring since(1): needSnap=%v latest=%d len=%d", needSnap, latest, len(evs))
	}
	if evs[0].Seq != 2 || evs[2].Seq != 4 {
		t.Fatalf("unexpected wrapped seqs: %d..%d", evs[0].Seq, evs[2].Seq)
	}
	r.append(core.SSEEventSpecHealthUpdated, "", nil)
	evs, latest, needSnap = r.since(1)
	if !needSnap || latest != 5 || len(evs) != 0 {
		t.Fatalf("evicted ring since(1): needSnap=%v latest=%d len=%d", needSnap, latest, len(evs))
	}
	evs, latest, needSnap = r.since(2)
	if needSnap || latest != 5 || len(evs) != 3 {
		t.Fatalf("evicted ring since(2): needSnap=%v latest=%d len=%d", needSnap, latest, len(evs))
	}
}
