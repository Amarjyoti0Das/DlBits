// Package client provides a typed Go HTTP/JSON and Delta SSE client for DlBits.
package client

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/api/gen"
	"github.com/Amarjyoti0Das/DlBits/internal/app"
	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

// Options configures a Client connecting via Unix socket or HTTP(S).
type Options struct {
	BaseURL            string
	SocketPath         string
	Token              string
	InsecureSkipVerify bool
}

// Client speaks /api/v1 to a local or remote DlBits daemon.
type Client struct {
	baseURL string
	token   string
	httpCli *http.Client
	sseCli  *http.Client
}

// New constructs a Client from opts. When SocketPath is set, requests dial the Unix socket directly.
func New(opts Options) *Client {
	base := strings.TrimRight(strings.TrimSpace(opts.BaseURL), "/")
	if base == "" {
		base = "http://localhost"
	}
	base = strings.TrimSuffix(base, gen.APIPrefix)

	transport := &http.Transport{}
	if opts.SocketPath != "" {
		sock := opts.SocketPath
		transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			var d net.Dialer
			return d.DialContext(ctx, "unix", sock)
		}
	}
	if opts.InsecureSkipVerify {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true}
	}
	return &Client{
		baseURL: base,
		token:   strings.TrimSpace(opts.Token),
		httpCli: &http.Client{Transport: transport, Timeout: 30 * time.Second},
		sseCli:  &http.Client{Transport: transport},
	}
}

func (c *Client) doJSON(ctx context.Context, method, path string, reqBody, out any) error {
	var bodyReader io.Reader
	if reqBody != nil {
		data, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return err
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.httpCli.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		var er gen.ErrorResponse
		if json.Unmarshal(data, &er) == nil && er.Error != "" {
			return fmt.Errorf("%s", er.Error)
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(data)))
	}
	if out != nil && len(data) > 0 {
		return json.Unmarshal(data, out)
	}
	return nil
}

func (c *Client) Health(ctx context.Context) (gen.HealthResponse, error) {
	var out gen.HealthResponse
	err := c.doJSON(ctx, http.MethodGet, gen.RouteHealth, nil, &out)
	return out, err
}

func (c *Client) RefreshHealth(ctx context.Context) (core.EngineHealth, error) {
	var out core.EngineHealth
	err := c.doJSON(ctx, http.MethodPost, gen.RouteHealthRefresh, nil, &out)
	return out, err
}

func (c *Client) Classify(ctx context.Context, input string, eng core.Engine) (core.Classification, error) {
	var out core.Classification
	err := c.doJSON(ctx, http.MethodPost, gen.RouteClassify, gen.ClassifyRequest{Input: input, Engine: string(eng)}, &out)
	return out, err
}

func (c *Client) Snapshot(ctx context.Context) (core.Snapshot, error) {
	var out core.Snapshot
	err := c.doJSON(ctx, http.MethodGet, gen.RouteJobs, nil, &out)
	return out, err
}

func (c *Client) Job(ctx context.Context, id string) (core.Job, error) {
	var out core.Job
	err := c.doJSON(ctx, http.MethodGet, gen.RouteJobs+"/"+url.PathEscape(id), nil, &out)
	return out, err
}

func (c *Client) Add(ctx context.Context, req gen.AddJobsRequest) ([]core.Job, error) {
	var resp struct {
		Jobs  []core.Job `json:"jobs"`
		Error string     `json:"error"`
	}
	err := c.doJSON(ctx, http.MethodPost, gen.RouteJobs, req, &resp)
	if err != nil {
		return resp.Jobs, err
	}
	if resp.Error != "" {
		return resp.Jobs, fmt.Errorf("%s", resp.Error)
	}
	return resp.Jobs, nil
}

func (c *Client) Pause(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodPost, gen.RouteJobs+"/"+url.PathEscape(id)+"/pause", nil, nil)
}

func (c *Client) Resume(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodPost, gen.RouteJobs+"/"+url.PathEscape(id)+"/resume", nil, nil)
}

func (c *Client) Cancel(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodPost, gen.RouteJobs+"/"+url.PathEscape(id)+"/cancel", nil, nil)
}

func (c *Client) Retry(ctx context.Context, id string) error {
	return c.doJSON(ctx, http.MethodPost, gen.RouteJobs+"/"+url.PathEscape(id)+"/retry", nil, nil)
}

func (c *Client) RetryAll(ctx context.Context) (int, error) {
	var out gen.CountResponse
	return out.Count, c.doJSON(ctx, http.MethodPost, gen.RouteJobsRetryAll, nil, &out)
}

func (c *Client) Delete(ctx context.Context, id string, deleteFiles bool) error {
	path := fmt.Sprintf("%s/%s?delete_files=%t", gen.RouteJobs, url.PathEscape(id), deleteFiles)
	return c.doJSON(ctx, http.MethodDelete, path, nil, nil)
}

func (c *Client) Clear(ctx context.Context, scope string) (int, error) {
	var out gen.CountResponse
	return out.Count, c.doJSON(ctx, http.MethodPost, gen.RouteJobsClear, gen.ClearRequest{Scope: scope}, &out)
}

func (c *Client) SetPriority(ctx context.Context, id string, delta int) error {
	return c.doJSON(ctx, http.MethodPost, gen.RouteJobs+"/"+url.PathEscape(id)+"/priority", gen.PriorityRequest{Delta: delta}, nil)
}

func (c *Client) Logs(ctx context.Context, id string, sinceSeq uint64) ([]core.LogEntry, error) {
	var out struct {
		Logs []core.LogEntry `json:"logs"`
	}
	path := fmt.Sprintf("%s/%s/logs?since_seq=%d", gen.RouteJobs, url.PathEscape(id), sinceSeq)
	return out.Logs, c.doJSON(ctx, http.MethodGet, path, nil, &out)
}

func (c *Client) Config(ctx context.Context) (core.Config, error) {
	var out struct {
		Config core.Config `json:"config"`
	}
	return out.Config, c.doJSON(ctx, http.MethodGet, gen.RouteConfig, nil, &out)
}

func (c *Client) PatchConfig(ctx context.Context, patch core.ConfigPatch) (core.Config, error) {
	var out struct {
		Config core.Config `json:"config"`
	}
	return out.Config, c.doJSON(ctx, http.MethodPatch, gen.RouteConfig, patch, &out)
}

func (c *Client) ProbeMedia(ctx context.Context, rawURL string) (core.ProbeResult, error) {
	var out core.ProbeResult
	err := c.doJSON(ctx, http.MethodPost, gen.RouteProbeMedia, gen.ProbeRequest{URL: rawURL}, &out)
	return out, err
}

func (c *Client) ProbeDirect(ctx context.Context, rawURL string) (core.DirectMetadata, error) {
	var out core.DirectMetadata
	err := c.doJSON(ctx, http.MethodPost, gen.RouteProbeDirect, gen.ProbeRequest{URL: rawURL}, &out)
	return out, err
}

func (c *Client) ShutdownDaemon(ctx context.Context) error {
	return c.doJSON(ctx, http.MethodPost, gen.RouteDaemonShutdown, nil, nil)
}

// StreamEvents subscribes to the daemon's Delta SSE endpoint with Last-Event-ID resumption.
func (c *Client) StreamEvents(ctx context.Context, lastEventID uint64, onEvent func(app.DeltaEvent)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+gen.RouteEvents, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	if lastEventID > 0 {
		req.Header.Set("Last-Event-ID", strconv.FormatUint(lastEventID, 10))
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := c.sseCli.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("SSE stream HTTP %d", resp.StatusCode)
	}

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 4096), 8<<20)
	var dataBuf strings.Builder
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if dataBuf.Len() > 0 {
				var ev app.DeltaEvent
				if json.Unmarshal([]byte(dataBuf.String()), &ev) == nil {
					onEvent(ev)
				}
				dataBuf.Reset()
			}
			continue
		}
		if strings.HasPrefix(line, ":") {
			continue
		}
		if strings.HasPrefix(line, "data:") {
			if dataBuf.Len() > 0 {
				dataBuf.WriteByte('\n')
			}
			dataBuf.WriteString(strings.TrimLeft(line[5:], " "))
		}
	}
	return scanner.Err()
}
