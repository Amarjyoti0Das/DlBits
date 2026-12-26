package app

import (
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

// DeltaKind identifies the type of incremental state event emitted by the actor.
type DeltaKind string

const (
	DeltaSnapshot      DeltaKind = "snapshot"
	DeltaJobAdded      DeltaKind = "job.added"
	DeltaJobUpdated    DeltaKind = "job.updated"
	DeltaJobRemoved    DeltaKind = "job.removed"
	DeltaJobLog        DeltaKind = "job.log"
	DeltaStatsUpdated  DeltaKind = "stats.updated"
	DeltaHealthUpdated DeltaKind = "health.updated"
	DeltaConfigUpdated DeltaKind = "config.updated"
)

// DeltaEvent is published with a strictly monotonic sequence ID for SSE fanout and replay.
type DeltaEvent struct {
	Seq      uint64             `json:"seq"`
	Kind     DeltaKind          `json:"kind"`
	JobID    string             `json:"job_id,omitempty"`
	Job      *core.Job          `json:"job,omitempty"`
	Log      *core.LogEntry     `json:"log,omitempty"`
	Stats    *core.GlobalStats  `json:"stats,omitempty"`
	Health   *core.EngineHealth `json:"health,omitempty"`
	Config   *core.Config       `json:"config,omitempty"`
	Snapshot *core.Snapshot     `json:"snapshot,omitempty"`
}

// LogRing stores a bounded sequence of recent log entries for a single job.
type LogRing struct {
	max     int
	entries []core.LogEntry
}

// NewLogRing creates a bounded log ring keeping at most max entries.
func NewLogRing(max int) *LogRing {
	if max <= 0 {
		max = core.DefaultLogRingSize
	}
	return &LogRing{max: max}
}

// Append adds a new entry, evicting the oldest when full.
func (r *LogRing) Append(entry core.LogEntry) {
	if len(r.entries) >= r.max {
		copy(r.entries, r.entries[1:])
		r.entries[len(r.entries)-1] = entry
		return
	}
	r.entries = append(r.entries, entry)
}

// Since returns all entries with Seq > sinceSeq.
func (r *LogRing) Since(sinceSeq uint64) []core.LogEntry {
	if r == nil || len(r.entries) == 0 {
		return []core.LogEntry{}
	}
	var out []core.LogEntry
	for _, e := range r.entries {
		if e.Seq > sinceSeq {
			out = append(out, e)
		}
	}
	if out == nil {
		return []core.LogEntry{}
	}
	return out
}

func makeLogEntry(seq uint64, line string, at time.Time) core.LogEntry {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	return core.LogEntry{
		Seq:  seq,
		Time: at,
		Line: core.SanitizeText(line),
	}
}
