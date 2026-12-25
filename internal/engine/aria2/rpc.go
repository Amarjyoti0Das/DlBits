package aria2

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

const (
	defaultRPCTimeout   = 10 * time.Second
	maxRPCResponseBytes = 32 << 20
	maxMetaFileBytes    = 16 << 20
	maxErrorBodyBytes   = core.WatcherMaxLineBytes
)

var ErrNotFound = errors.New("aria2 gid not found")

var validPositionModes = map[string]struct{}{
	core.PositionCur: {},
	core.PositionSet: {},
	core.PositionEnd: {},
}

type Client struct {
	endpoint   string
	secret     string
	httpClient *http.Client
	nextID     atomic.Uint64
}

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      string `json:"id"`
	Method  string `json:"method"`
	Params  []any  `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      string          `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

func NewClient(endpoint, secret string, httpClient *http.Client) *Client {
	client := httpClient
	if client == nil {
		client = &http.Client{Timeout: defaultRPCTimeout}
	}
	return &Client{
		endpoint:   strings.TrimSpace(endpoint),
		secret:     secret,
		httpClient: client,
	}
}

func (c *Client) Endpoint() string {
	return c.endpoint
}

func (c *Client) GetVersion(ctx context.Context) (string, error) {
	var res struct {
		Version string `json:"version"`
	}
	if err := c.call(ctx, "aria2.getVersion", nil, &res); err != nil {
		return "", err
	}
	return res.Version, nil
}

func (c *Client) AddURI(ctx context.Context, uri string, opts map[string]string) (string, error) {
	var gid string
	params := []any{[]string{uri}, cloneOptions(opts)}
	if err := c.call(ctx, "aria2.addUri", params, &gid); err != nil {
		return "", err
	}
	return gid, nil
}

func (c *Client) AddTorrent(ctx context.Context, torrentPath string, opts map[string]string) (string, error) {
	data, err := readBoundedFile(torrentPath, maxMetaFileBytes)
	if err != nil {
		return "", fmt.Errorf("read torrent file: %w", err)
	}
	return c.AddTorrentData(ctx, data, opts)
}

func (c *Client) AddTorrentData(ctx context.Context, data []byte, opts map[string]string) (string, error) {
	if int64(len(data)) > maxMetaFileBytes {
		return "", fmt.Errorf("torrent data exceeded %d byte limit", maxMetaFileBytes)
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	var gid string
	params := []any{encoded, []string{}, cloneOptions(opts)}
	if err := c.call(ctx, "aria2.addTorrent", params, &gid); err != nil {
		return "", err
	}
	return gid, nil
}

func (c *Client) AddMetalink(ctx context.Context, metalinkPath string, opts map[string]string) (string, error) {
	data, err := readBoundedFile(metalinkPath, maxMetaFileBytes)
	if err != nil {
		return "", fmt.Errorf("read metalink file: %w", err)
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	var gids []string
	params := []any{encoded, cloneOptions(opts)}
	if err := c.call(ctx, "aria2.addMetalink", params, &gids); err != nil {
		return "", err
	}
	if len(gids) == 0 || strings.TrimSpace(gids[0]) == "" {
		return "", errors.New("aria2 rpc aria2.addMetalink: empty gid result")
	}
	return gids[0], nil
}

func (c *Client) TellActive(ctx context.Context) ([]core.Download, error) {
	var raw []aria2Status
	if err := c.call(ctx, "aria2.tellActive", nil, &raw); err != nil {
		return nil, err
	}
	return mapAria2Downloads(raw), nil
}

func (c *Client) TellWaiting(ctx context.Context, offset, num int) ([]core.Download, error) {
	var raw []aria2Status
	if err := c.call(ctx, "aria2.tellWaiting", []any{offset, num}, &raw); err != nil {
		return nil, err
	}
	return mapAria2Downloads(raw), nil
}

func (c *Client) TellStopped(ctx context.Context, offset, num int) ([]core.Download, error) {
	var raw []aria2Status
	if err := c.call(ctx, "aria2.tellStopped", []any{offset, num}, &raw); err != nil {
		return nil, err
	}
	return mapAria2Downloads(raw), nil
}

func (c *Client) Pause(ctx context.Context, gid string) error {
	return c.call(ctx, "aria2.pause", []any{gid}, nil)
}

func (c *Client) Unpause(ctx context.Context, gid string) error {
	return c.call(ctx, "aria2.unpause", []any{gid}, nil)
}

func (c *Client) ForceRemove(ctx context.Context, gid string) error {
	return c.call(ctx, "aria2.forceRemove", []any{gid}, nil)
}

func (c *Client) RemoveDownloadResult(ctx context.Context, gid string) error {
	return c.call(ctx, "aria2.removeDownloadResult", []any{gid}, nil)
}

func (c *Client) ChangePosition(ctx context.Context, gid string, pos int, how string) (int, error) {
	if _, ok := validPositionModes[how]; !ok {
		return 0, fmt.Errorf("invalid aria2 position mode %q", core.SanitizeText(how))
	}
	var updated int
	if err := c.call(ctx, "aria2.changePosition", []any{gid, pos, how}, &updated); err != nil {
		return 0, err
	}
	return updated, nil
}

func (c *Client) ChangeGlobalOption(ctx context.Context, opts map[string]string) error {
	return c.call(ctx, "aria2.changeGlobalOption", []any{cloneOptions(opts)}, nil)
}

func (c *Client) GetGlobalStat(ctx context.Context) (core.GlobalStats, error) {
	var raw aria2GlobalStat
	if err := c.call(ctx, "aria2.getGlobalStat", nil, &raw); err != nil {
		return core.GlobalStats{}, err
	}
	return core.GlobalStats{
		DownloadSpeed:  parseNonNegativeInt64(raw.DownloadSpeed),
		UploadSpeed:    parseNonNegativeInt64(raw.UploadSpeed),
		ActiveCount:    parseNonNegativeInt(raw.NumActive),
		QueuedCount:    parseNonNegativeInt(raw.NumWaiting),
		CompletedCount: parseNonNegativeInt(raw.NumStopped),
	}, nil
}

func (c *Client) SaveSession(ctx context.Context) error {
	return c.call(ctx, "aria2.saveSession", nil, nil)
}

func (c *Client) ForceShutdown(ctx context.Context) error {
	return c.call(ctx, "aria2.forceShutdown", nil, nil)
}

func (c *Client) call(ctx context.Context, method string, params []any, out any) error {
	if c.endpoint == "" {
		return fmt.Errorf("aria2 rpc %s: empty endpoint", method)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	fullParams := make([]any, 0, len(params)+1)
	if c.secret != "" {
		fullParams = append(fullParams, "token:"+c.secret)
	}
	fullParams = append(fullParams, params...)

	payload := rpcRequest{
		JSONRPC: "2.0",
		ID:      strconv.FormatUint(c.nextID.Add(1), 10),
		Method:  method,
		Params:  fullParams,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("aria2 rpc %s: marshal request: %w", method, err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("aria2 rpc %s: build request: %w", method, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("aria2 rpc %s: %w", method, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		errBody, _, _ := readBounded(resp.Body, maxErrorBodyBytes)
		var rpcResp rpcResponse
		if json.Unmarshal(errBody, &rpcResp) == nil && rpcResp.Error != nil {
			return formatRPCError(method, resp.StatusCode, rpcResp.Error)
		}
		snippet := core.SanitizeText(strings.TrimSpace(string(errBody)))
		if snippet == "" {
			return fmt.Errorf("aria2 rpc %s: http %d", method, resp.StatusCode)
		}
		return fmt.Errorf("aria2 rpc %s: http %d: %s", method, resp.StatusCode, snippet)
	}

	respBody, overflowed, err := readBounded(resp.Body, maxRPCResponseBytes)
	if err != nil {
		return fmt.Errorf("aria2 rpc %s: read response: %w", method, err)
	}
	if overflowed {
		return fmt.Errorf("aria2 rpc %s: response exceeded %d byte limit", method, maxRPCResponseBytes)
	}

	var rpcResp rpcResponse
	if err := json.Unmarshal(respBody, &rpcResp); err != nil {
		return fmt.Errorf("aria2 rpc %s: decode response: %w", method, err)
	}
	if rpcResp.JSONRPC != "2.0" {
		return fmt.Errorf("aria2 rpc %s: invalid jsonrpc version %q", method, core.SanitizeText(rpcResp.JSONRPC))
	}
	if rpcResp.ID != payload.ID {
		return fmt.Errorf("aria2 rpc %s: mismatched response id %q", method, core.SanitizeText(rpcResp.ID))
	}
	if rpcResp.Error != nil {
		return formatRPCError(method, 0, rpcResp.Error)
	}
	if out != nil {
		result := bytes.TrimSpace(rpcResp.Result)
		if len(result) == 0 || bytes.Equal(result, []byte("null")) {
			return fmt.Errorf("aria2 rpc %s: missing result", method)
		}
		if err := json.Unmarshal(result, out); err != nil {
			return fmt.Errorf("aria2 rpc %s: decode result: %w", method, err)
		}
	}
	return nil
}

func formatRPCError(method string, statusCode int, rpcErr *rpcError) error {
	msg := core.SanitizeText(rpcErr.Message)
	lower := strings.ToLower(msg)
	notFound := strings.Contains(lower, "gid") && strings.Contains(lower, "is not found")
	if statusCode != 0 {
		if notFound {
			return fmt.Errorf("aria2 rpc %s: http %d: error %d: %s: %w", method, statusCode, rpcErr.Code, msg, ErrNotFound)
		}
		return fmt.Errorf("aria2 rpc %s: http %d: error %d: %s", method, statusCode, rpcErr.Code, msg)
	}
	if notFound {
		return fmt.Errorf("aria2 rpc %s: error %d: %s: %w", method, rpcErr.Code, msg, ErrNotFound)
	}
	return fmt.Errorf("aria2 rpc %s: error %d: %s", method, rpcErr.Code, msg)
}

func cloneOptions(opts map[string]string) map[string]string {
	out := make(map[string]string, len(opts))
	for k, v := range opts {
		out[k] = v
	}
	return out
}
