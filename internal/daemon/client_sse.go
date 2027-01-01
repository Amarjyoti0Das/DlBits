package daemon

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	sseReconnectDelay    = 1 * time.Second
	sseReconnectMaxDelay = 30 * time.Second
	maxSSELineBytes      = 8 << 20
)

func (c *Client) startSSERefreshWorker(ctx context.Context) (chan struct{}, func()) {
	refreshCh := make(chan struct{}, 1)
	refreshDone := make(chan struct{})
	go func() {
		defer close(refreshDone)
		for {
			select {
			case <-ctx.Done():
				return
			case <-refreshCh:
				rCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
				_ = c.fetchSnapshot(rCtx)
				cancel()
				c.notify()
			}
		}
	}()
	return refreshCh, func() { <-refreshDone }
}

func (c *Client) runSSE(ctx context.Context, done chan struct{}) {
	defer close(done)
	refreshCh, waitRefresh := c.startSSERefreshWorker(ctx)
	defer waitRefresh()
	var lastID atomic.Uint64
	backoff := sseReconnectDelay
	for {
		if ctx.Err() != nil {
			return
		}
		start := time.Now()
		streamErr := c.streamEventsOnce(ctx, &lastID, refreshCh)
		if ctx.Err() != nil {
			return
		}
		if streamErr != nil {
			c.setLastError(streamErr)
			if c.refreshEndpointFromState() {
				lastID.Store(0)
				backoff = sseReconnectDelay
				continue
			}
		}
		if time.Since(start) >= sseReconnectMaxDelay {
			backoff = sseReconnectDelay
		}
		jitter := time.Duration(rand.Int64N(int64(backoff/2) + 1))
		wait := backoff/2 + jitter
		if backoff < sseReconnectMaxDelay {
			backoff = min(backoff*2, sseReconnectMaxDelay)
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}

func (c *Client) streamEventsOnce(ctx context.Context, lastID *atomic.Uint64, refreshCh chan<- struct{}) error {
	req, err := c.newRequest(ctx, http.MethodGet, "/"+core.RouteEvents, nil)
	if err != nil {
		return err
	}
	req.Header.Set(core.HeaderAccept, core.MediaTypeEventStream)
	if lastID != nil {
		if id := lastID.Load(); id > 0 {
			req.Header.Set(core.HeaderLastEventID, strconv.FormatUint(id, 10))
		}
	}
	resp, err := c.sseClient.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		_ = resp.Body.Close()
	}()
	if resp.StatusCode != http.StatusOK {
		c.sseConnected.Store(false)
		return io.ErrUnexpectedEOF
	}
	c.sseConnected.Store(true)
	c.notify()
	defer func() {
		c.sseConnected.Store(false)
		c.notify()
	}()
	return readSSEStreamWithID(resp.Body, func(id uint64, event string, data []byte) {
		if id > 0 && lastID != nil {
			lastID.Store(id)
		}
		c.handleSSEEvent(refreshCh, event, data)
	})
}

func readSSEStreamWithID(r io.Reader, handle func(id uint64, event string, data []byte)) error {
	reader := bufio.NewReaderSize(r, 64<<10)
	var eventName string
	var eventID uint64
	var dataBuf strings.Builder
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			trimmed := strings.TrimRight(line, "\r\n")
			if trimmed == "" {
				if dataBuf.Len() > 0 {
					if eventName == "" {
						eventName = core.SSEEventMessage
					}
					handle(eventID, eventName, []byte(dataBuf.String()))
					eventName = ""
					eventID = 0
					dataBuf.Reset()
				}
			} else if strings.HasPrefix(trimmed, ":") {
			} else if strings.HasPrefix(trimmed, "id:") {
				rawID := strings.TrimSpace(strings.TrimPrefix(trimmed, "id:"))
				if parsed, parseErr := strconv.ParseUint(rawID, 10, 64); parseErr == nil {
					eventID = parsed
				}
			} else if strings.HasPrefix(trimmed, core.SSEFieldEvent) {
				eventName = strings.TrimSpace(strings.TrimPrefix(trimmed, core.SSEFieldEvent))
			} else if strings.HasPrefix(trimmed, core.SSEFieldData) {
				part := strings.TrimPrefix(trimmed, core.SSEFieldData)
				part = strings.TrimPrefix(part, " ")
				if dataBuf.Len() > 0 {
					dataBuf.WriteByte('\n')
				}
				if dataBuf.Len()+len(part) > maxSSELineBytes {
					return fmt.Errorf("SSE event payload exceeded %d byte limit", maxSSELineBytes)
				}
				dataBuf.WriteString(part)
			}
		}
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
	}
}

func (c *Client) handleSSEEvent(refreshCh chan<- struct{}, event string, data []byte) {
	switch event {
	case core.SSEEventSnapshot:
		var payload core.APISnapshotResponse
		if json.Unmarshal(data, &payload) == nil {
			c.applySnapshot(payload)
		}
	case core.SSEEventSpecJobLog:
		var env struct {
			JobID   string               `json:"job_id"`
			Payload core.LogEventPayload `json:"payload"`
		}
		if json.Unmarshal(data, &env) == nil && len(env.Payload.Lines) > 0 {
			id := env.Payload.ID
			if id == "" {
				id = env.JobID
			}
			if id != "" {
				c.applyLogEvent(id, env.Payload.Lines)
				return
			}
		}
		select {
		case refreshCh <- struct{}{}:
		default:
		}
	case core.SSEEventSpecJobAdded,
		core.SSEEventSpecJobUpdated,
		core.SSEEventSpecJobRemoved,
		core.SSEEventSpecStatsUpdated,
		core.SSEEventSpecHealthUpdated,
		core.SSEEventSpecConfigUpdated:
		select {
		case refreshCh <- struct{}{}:
		default:
		}
	}
}
