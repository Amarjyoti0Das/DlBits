package aria2

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"
)

// ErrNotFound indicates aria2 could not locate the requested GID.
var ErrNotFound = errors.New("aria2 gid not found")

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      string `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	ID     string          `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

type wsNotification struct {
	Method string            `json:"method"`
	Params []json.RawMessage `json:"params"`
}

// Client speaks aria2 JSON-RPC over WebSocket with HTTP fallback for external proxies.
type Client struct {
	httpURL  string
	wsURL    string
	secret   string
	httpCli  *http.Client
	seq      atomic.Uint64
	mu       sync.Mutex
	wsConn   *websocket.Conn
	pending  map[string]chan rpcResponse
	onEvent  func(method, gid string)
	stopOnce sync.Once
	stopCh   chan struct{}
}

// NewClient constructs a JSON-RPC client for endpoint (http:// or https://).
func NewClient(endpoint, secret string, onEvent func(method, gid string)) *Client {
	ep := strings.TrimSpace(endpoint)
	wsEp := ep
	if u, err := url.Parse(ep); err == nil {
		switch strings.ToLower(u.Scheme) {
		case "https":
			u.Scheme = "wss"
		case "http":
			u.Scheme = "ws"
		}
		wsEp = u.String()
	}
	return &Client{
		httpURL: ep,
		wsURL:   wsEp,
		secret:  secret,
		httpCli: &http.Client{Timeout: 10 * time.Second},
		pending: make(map[string]chan rpcResponse),
		onEvent: onEvent,
		stopCh:  make(chan struct{}),
	}
}

// ConnectWS attempts to open a persistent WebSocket RPC connection for push notifications.
// Returns an error if the remote endpoint does not support WebSockets (HTTP fallback remains usable).
func (c *Client) ConnectWS(ctx context.Context) error {
	dialCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(dialCtx, c.wsURL, nil)
	if err != nil {
		return err
	}
	conn.SetReadLimit(16 << 20)
	c.mu.Lock()
	c.wsConn = conn
	c.mu.Unlock()
	go c.readLoop(conn)
	return nil
}

// Close shuts down any active WebSocket connection and cancels pending callers.
func (c *Client) Close() {
	c.stopOnce.Do(func() {
		close(c.stopCh)
	})
	c.mu.Lock()
	conn := c.wsConn
	c.wsConn = nil
	for id, ch := range c.pending {
		close(ch)
		delete(c.pending, id)
	}
	c.mu.Unlock()
	if conn != nil {
		_ = conn.Close(websocket.StatusNormalClosure, "")
	}
}

func (c *Client) readLoop(conn *websocket.Conn) {
	defer func() {
		c.mu.Lock()
		if c.wsConn == conn {
			c.wsConn = nil
		}
		for id, ch := range c.pending {
			close(ch)
			delete(c.pending, id)
		}
		c.mu.Unlock()
	}()
	for {
		_, data, err := conn.Read(context.Background())
		if err != nil {
			return
		}
		var probe struct {
			ID     string `json:"id"`
			Method string `json:"method"`
		}
		if json.Unmarshal(data, &probe) != nil {
			continue
		}
		if probe.ID != "" {
			var resp rpcResponse
			if json.Unmarshal(data, &resp) != nil {
				continue
			}
			c.mu.Lock()
			ch, ok := c.pending[probe.ID]
			if ok {
				delete(c.pending, probe.ID)
			}
			c.mu.Unlock()
			if ok {
				ch <- resp
				close(ch)
			}
			continue
		}
		if probe.Method != "" && c.onEvent != nil {
			var note wsNotification
			if json.Unmarshal(data, &note) != nil {
				continue
			}
			gid := ""
			if len(note.Params) > 0 {
				var p struct {
					GID string `json:"gid"`
				}
				if json.Unmarshal(note.Params[0], &p) == nil {
					gid = p.GID
				}
			}
			c.onEvent(note.Method, gid)
		}
	}
}

// Call invokes an aria2 JSON-RPC method, preferring WebSocket and falling back to HTTP POST.
func (c *Client) Call(ctx context.Context, method string, params []any, out any) error {
	fullParams := make([]any, 0, len(params)+1)
	if c.secret != "" {
		fullParams = append(fullParams, "token:"+c.secret)
	}
	fullParams = append(fullParams, params...)
	id := fmt.Sprintf("req-%d", c.seq.Add(1))
	req := rpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  fullParams,
	}

	var resp rpcResponse
	var err error
	c.mu.Lock()
	conn := c.wsConn
	c.mu.Unlock()
	if conn != nil {
		resp, err = c.callWS(ctx, conn, req)
	} else {
		resp, err = c.callHTTP(ctx, req)
	}
	if err != nil {
		return err
	}
	if resp.Error != nil {
		if strings.Contains(strings.ToLower(resp.Error.Message), "is not found") {
			return fmt.Errorf("%w: %s", ErrNotFound, resp.Error.Message)
		}
		return fmt.Errorf("aria2 %s error %d: %s", method, resp.Error.Code, resp.Error.Message)
	}
	if out != nil && len(resp.Result) > 0 {
		if err := json.Unmarshal(resp.Result, out); err != nil {
			return fmt.Errorf("decode aria2 %s result: %w", method, err)
		}
	}
	return nil
}

func (c *Client) callWS(ctx context.Context, conn *websocket.Conn, req rpcRequest) (rpcResponse, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return rpcResponse{}, err
	}
	ch := make(chan rpcResponse, 1)
	c.mu.Lock()
	c.pending[req.ID] = ch
	c.mu.Unlock()

	if err := conn.Write(ctx, websocket.MessageText, payload); err != nil {
		c.mu.Lock()
		delete(c.pending, req.ID)
		c.mu.Unlock()
		return c.callHTTP(ctx, req)
	}
	select {
	case <-ctx.Done():
		c.mu.Lock()
		delete(c.pending, req.ID)
		c.mu.Unlock()
		return rpcResponse{}, ctx.Err()
	case resp, ok := <-ch:
		if !ok {
			return rpcResponse{}, errors.New("aria2 websocket closed")
		}
		return resp, nil
	}
}

func (c *Client) callHTTP(ctx context.Context, req rpcRequest) (rpcResponse, error) {
	payload, err := json.Marshal(req)
	if err != nil {
		return rpcResponse{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.httpURL, bytes.NewReader(payload))
	if err != nil {
		return rpcResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpResp, err := c.httpCli.Do(httpReq)
	if err != nil {
		return rpcResponse{}, err
	}
	defer func() { _ = httpResp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(httpResp.Body, 16<<20))
	if err != nil {
		return rpcResponse{}, err
	}
	if httpResp.StatusCode >= 400 {
		return rpcResponse{}, fmt.Errorf("aria2 HTTP %d: %s", httpResp.StatusCode, strings.TrimSpace(string(body)))
	}
	var resp rpcResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return rpcResponse{}, err
	}
	return resp, nil
}

// Multicall batches multiple RPC method invocations in a single round-trip.
func (c *Client) Multicall(ctx context.Context, calls []map[string]any) ([]json.RawMessage, error) {
	wrapped := make([]map[string]any, len(calls))
	for i, call := range calls {
		method, _ := call["methodName"].(string)
		params, _ := call["params"].([]any)
		full := make([]any, 0, len(params)+1)
		if c.secret != "" {
			full = append(full, "token:"+c.secret)
		}
		full = append(full, params...)
		wrapped[i] = map[string]any{"methodName": method, "params": full}
	}
	var raw []json.RawMessage
	if err := c.Call(ctx, "system.multicall", []any{wrapped}, &raw); err != nil {
		return nil, err
	}
	return raw, nil
}
