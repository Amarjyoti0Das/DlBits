package core

import "time"

type DomainEvent struct {
	Seq       uint64    `json:"seq"`
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	JobID     string    `json:"job_id,omitempty"`
	Payload   any       `json:"payload,omitempty"`
}

type LogEventPayload struct {
	ID    string   `json:"id"`
	Lines []string `json:"lines"`
}
