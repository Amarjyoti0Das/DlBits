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

	"github.com/Amarjyoti0Das/DlBits/internal/core"
	"github.com/Amarjyoti0Das/DlBits/internal/fsutil"
)

const (
	defaultRPCTimeout   = core.DefaultRPCTimeout
	maxRPCResponseBytes = 32 << 20
	maxMetaFileBytes    = core.MaxMetaFileBytes
	maxErrorBodyBytes   = core.DefaultTailLimitBytes

	rpcGetVersion           = "aria2.getVersion"
	rpcAddURI               = "aria2.addUri"
	rpcAddTorrent           = "aria2.addTorrent"
	rpcAddMetalink          = "aria2.addMetalink"
	rpcTellActive           = "aria2.tellActive"
	rpcTellWaiting          = "aria2.tellWaiting"
	rpcTellStopped          = "aria2.tellStopped"
	rpcPause                = "aria2.pause"
	rpcUnpause              = "aria2.unpause"
	rpcForceRemove          = "aria2.forceRemove"
	rpcRemoveDownloadResult = "aria2.removeDownloadResult"
	rpcChangePosition       = "aria2.changePosition"
	rpcChangeOption         = "aria2.changeOption"
	rpcChangeGlobalOption   = "aria2.changeGlobalOption"
	rpcGetGlobalStat        = "aria2.getGlobalStat"
	rpcSaveSession          = "aria2.saveSession"
	rpcForceShutdown        = "aria2.forceShutdown"
	rpcSystemMulticall      = "system.multicall"
)

var ErrNotFound = errors.New("aria2 gid not found")

func IsGIDNotFoundMessage(msg string) bool {
	lower := strings.ToLower(msg)
	return strings.Contains(lower, "gid") && strings.Contains(lower, "is not found")
}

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
	if err := c.call(ctx, rpcGetVersion, nil, &res); err != nil {
		return "", err
	}
	return res.Version, nil
}

func (c *Client) AddURI(ctx context.Context, uri string, opts map[string]string) (string, error) {
	var gid string
	params := []any{[]string{uri}, cloneOptions(opts)}
	if err := c.call(ctx, rpcAddURI, params, &gid); err != nil {
		return "", err
	}
	return gid, nil
}

func (c *Client) AddTorrent(ctx context.Context, torrentPath string, opts map[string]string) (string, error) {
	data, err := fsutil.ReadBoundedFile(torrentPath, maxMetaFileBytes, fmt.Sprintf("file %q", torrentPath))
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
	params := []any{encoded, []string{}, cloneRPCOptions(opts)}
	if err := c.call(ctx, rpcAddTorrent, params, &gid); err != nil {
		return "", err
	}
	return gid, nil
}

func (c *Client) AddMetalink(ctx context.Context, metalinkPath string, opts map[string]string) (string, error) {
	data, err := fsutil.ReadBoundedFile(metalinkPath, maxMetaFileBytes, fmt.Sprintf("file %q", metalinkPath))
	if err != nil {
		return "", fmt.Errorf("read metalink file: %w", err)
	}
	encoded := base64.StdEncoding.EncodeToString(data)
	var gids []string
	params := []any{encoded, cloneOptions(opts)}
	if err := c.call(ctx, rpcAddMetalink, params, &gids); err != nil {
		return "", err
	}
	if len(gids) == 0 || strings.TrimSpace(gids[0]) == "" {
		return "", errors.New("aria2 rpc " + rpcAddMetalink + ": empty gid result")
	}
	return gids[0], nil
}

func (c *Client) TellActive(ctx context.Context) ([]core.Download, error) {
	var raw []aria2Status
	if err := c.call(ctx, rpcTellActive, nil, &raw); err != nil {
		return nil, err
	}
	return mapAria2Downloads(raw), nil
}

func (c *Client) TellWaiting(ctx context.Context, offset, num int) ([]core.Download, error) {
	var raw []aria2Status
	if err := c.call(ctx, rpcTellWaiting, []any{offset, num}, &raw); err != nil {
		return nil, err
	}
	return mapAria2Downloads(raw), nil
}

func (c *Client) TellStopped(ctx context.Context, offset, num int) ([]core.Download, error) {
	var raw []aria2Status
	if err := c.call(ctx, rpcTellStopped, []any{offset, num}, &raw); err != nil {
		return nil, err
	}
	return mapAria2Downloads(raw), nil
}

func (c *Client) Pause(ctx context.Context, gid string) error {
	return c.call(ctx, rpcPause, []any{gid}, nil)
}

func (c *Client) Unpause(ctx context.Context, gid string) error {
	return c.call(ctx, rpcUnpause, []any{gid}, nil)
}

func (c *Client) ForceRemove(ctx context.Context, gid string) error {
	return c.call(ctx, rpcForceRemove, []any{gid}, nil)
}

func (c *Client) RemoveDownloadResult(ctx context.Context, gid string) error {
	return c.call(ctx, rpcRemoveDownloadResult, []any{gid}, nil)
}

func (c *Client) ChangePosition(ctx context.Context, gid string, pos int, how string) (int, error) {
	if _, ok := validPositionModes[how]; !ok {
		return 0, fmt.Errorf("invalid aria2 position mode %q", core.SanitizeText(how))
	}
	var updated int
	if err := c.call(ctx, rpcChangePosition, []any{gid, pos, how}, &updated); err != nil {
		return 0, err
	}
	return updated, nil
}

func (c *Client) ChangeOption(ctx context.Context, gid string, opts map[string]string) error {
	return c.call(ctx, rpcChangeOption, []any{gid, cloneOptions(opts)}, nil)
}

func (c *Client) SetSpeedLimit(gid string, bytesPerSec int64) error {
	if bytesPerSec < 0 {
		bytesPerSec = 0
	}
	ctx, cancel := context.WithTimeout(context.Background(), defaultRPCTimeout)
	defer cancel()
	return c.ChangeOption(ctx, gid, map[string]string{
		"max-download-limit": strconv.FormatInt(bytesPerSec, 10),
	})
}

func (c *Client) ChangeGlobalOption(ctx context.Context, opts map[string]string) error {
	return c.call(ctx, rpcChangeGlobalOption, []any{cloneOptions(opts)}, nil)
}

func (c *Client) GetGlobalStat(ctx context.Context) (core.GlobalStats, error) {
	var raw aria2GlobalStat
	if err := c.call(ctx, rpcGetGlobalStat, nil, &raw); err != nil {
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
	return c.call(ctx, rpcSaveSession, nil, nil)
}

func (c *Client) ForceShutdown(ctx context.Context) error {
	return c.call(ctx, rpcForceShutdown, nil, nil)
}

type multicallItem struct {
	MethodName string `json:"methodName"`
	Params     []any  `json:"params"`
}

func (c *Client) SyncSnapshot(ctx context.Context, offset, num int) (active, waiting, stopped []core.Download, stat core.GlobalStats, allTellOK, statOK bool, err error) {
	withSecret := func(params ...any) []any {
		out := make([]any, 0, len(params)+1)
		if c.secret != "" {
			out = append(out, "token:"+c.secret)
		}
		return append(out, params...)
	}
	calls := []multicallItem{
		{MethodName: rpcTellActive, Params: withSecret()},
		{MethodName: rpcTellWaiting, Params: withSecret(offset, num)},
		{MethodName: rpcTellStopped, Params: withSecret(offset, num)},
		{MethodName: rpcGetGlobalStat, Params: withSecret()},
	}
	var results []json.RawMessage
	if err = c.callRaw(ctx, rpcSystemMulticall, []any{calls}, &results); err != nil {
		return nil, nil, nil, core.GlobalStats{}, false, false, err
	}
	if len(results) < 4 {
		return nil, nil, nil, core.GlobalStats{}, false, false, fmt.Errorf("aria2 rpc %s: expected 4 results, got %d", rpcSystemMulticall, len(results))
	}

	var activeErr, waitingErr, stoppedErr error
	var rawActive, rawWaiting, rawStopped []aria2Status
	var rawStat aria2GlobalStat
	activeErr = decodeMulticallList(results[0], &rawActive)
	waitingErr = decodeMulticallList(results[1], &rawWaiting)
	stoppedErr = decodeMulticallList(results[2], &rawStopped)
	statErr := decodeMulticallValue(results[3], &rawStat)

	if activeErr != nil && waitingErr != nil && stoppedErr != nil {
		return nil, nil, nil, core.GlobalStats{}, false, false, activeErr
	}
	if activeErr == nil {
		active = mapAria2Downloads(rawActive)
	}
	if waitingErr == nil {
		waiting = mapAria2Downloads(rawWaiting)
	}
	if stoppedErr == nil {
		stopped = mapAria2Downloads(rawStopped)
	}
	if statErr == nil {
		statOK = true
		stat = core.GlobalStats{
			DownloadSpeed:  parseNonNegativeInt64(rawStat.DownloadSpeed),
			UploadSpeed:    parseNonNegativeInt64(rawStat.UploadSpeed),
			ActiveCount:    parseNonNegativeInt(rawStat.NumActive),
			QueuedCount:    parseNonNegativeInt(rawStat.NumWaiting),
			CompletedCount: parseNonNegativeInt(rawStat.NumStopped),
		}
	}
	allTellOK = activeErr == nil && waitingErr == nil && stoppedErr == nil
	return active, waiting, stopped, stat, allTellOK, statOK, nil
}

func decodeMulticallValue(raw json.RawMessage, out any) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return errors.New("empty multicall result")
	}
	var rpcErr rpcError
	if trimmed[0] == '{' {
		if json.Unmarshal(trimmed, &rpcErr) == nil && rpcErr.Code != 0 {
			return formatRPCError(rpcSystemMulticall, 0, &rpcErr)
		}
	}
	var wrapped []json.RawMessage
	if err := json.Unmarshal(trimmed, &wrapped); err == nil && len(wrapped) == 1 {
		return json.Unmarshal(wrapped[0], out)
	}
	return json.Unmarshal(trimmed, out)
}

func decodeMulticallList(raw json.RawMessage, out *[]aria2Status) error {
	return decodeMulticallValue(raw, out)
}

func (c *Client) call(ctx context.Context, method string, params []any, out any) error {
	fullParams := make([]any, 0, len(params)+1)
	if c.secret != "" {
		fullParams = append(fullParams, "token:"+c.secret)
	}
	fullParams = append(fullParams, params...)
	return c.callRaw(ctx, method, fullParams, out)
}

func (c *Client) callRaw(ctx context.Context, method string, fullParams []any, out any) error {
	if c.endpoint == "" {
		return fmt.Errorf("aria2 rpc %s: empty endpoint", method)
	}
	if ctx == nil {
		ctx = context.Background()
	}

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
	req.Header.Set(core.HeaderContentType, core.MediaTypeJSON)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("aria2 rpc %s: %w", method, err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		errBody, _, _ := readBoundedReader(resp.Body, maxErrorBodyBytes)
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

	respBody, overflowed, err := readBoundedReader(resp.Body, maxRPCResponseBytes)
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
	notFound := IsGIDNotFoundMessage(msg)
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

func cloneRPCOptions(opts map[string]string) map[string]any {
	out := make(map[string]any, len(opts))
	for k, v := range opts {
		if k == "index-out" {
			lines := splitNonEmptyLines(v)
			if len(lines) > 0 {
				out[k] = lines
			}
			continue
		}
		out[k] = v
	}
	return out
}

func splitNonEmptyLines(raw string) []string {
	parts := strings.Split(raw, "\n")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
