package daemon

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/Amarjyoti0Das/DlBits/internal/core"
)

func (c *Client) doAndRefresh(method, path string, body, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultRequestTimeout)
	err := c.doJSON(ctx, method, path, body, out)
	cancel()
	if err != nil {
		return err
	}
	refreshCtx, refreshCancel := context.WithTimeout(context.Background(), defaultRequestTimeout)
	_ = c.fetchSnapshot(refreshCtx)
	refreshCancel()
	return nil
}

func (c *Client) Add(req core.AddRequest) ([]core.Download, error) {
	payload := core.APIAddRequest{
		Input:      req.Input,
		Dir:        req.Dir,
		Engine:     req.Engine,
		Title:      req.Title,
		TotalBytes: req.TotalBytes,
		Format:     req.Format,
		Media: core.APIAddMediaRequest{
			MediaOptions: req.Media,
		},
	}
	if req.UseAria2DownloaderSet {
		v := req.Media.UseAria2Downloader
		payload.Media.UseAria2Downloader = &v
	}
	if req.SubtitlesSet {
		v := req.Media.Subtitles
		payload.Media.Subtitles = &v
	}
	var res core.APIAddResponse
	if err := c.doAndRefresh(http.MethodPost, core.RoutePath(core.RouteDownloads), payload, &res); err != nil {
		return nil, err
	}
	if res.Error != "" {
		return res.Downloads, errors.New(res.Error)
	}
	return res.Downloads, nil
}

func doProbe[T any](c *Client, ctx context.Context, route, rawURL string) (T, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	probeCtx, cancel := context.WithTimeout(ctx, defaultProbeTimeout)
	defer cancel()
	var res T
	if err := c.doJSON(probeCtx, http.MethodPost, core.RoutePath(route), core.APIProbeRequest{URL: rawURL}, &res); err != nil {
		var zero T
		return zero, err
	}
	return res, nil
}

func (c *Client) ProbeMedia(ctx context.Context, rawURL string) (core.ProbeResult, error) {
	return doProbe[core.ProbeResult](c, ctx, core.RouteProbe, rawURL)
}

func (c *Client) ProbeDirect(ctx context.Context, rawURL string) (core.DirectMetadata, error) {
	return doProbe[core.DirectMetadata](c, ctx, core.RouteProbeDirect, rawURL)
}

func (c *Client) RefreshHealth() {
	ctx, cancel := context.WithTimeout(context.Background(), defaultRequestTimeout)
	defer cancel()
	var payload core.APISnapshotResponse
	if err := c.doJSON(ctx, http.MethodPost, core.RoutePath(core.RouteHealthRefresh), struct{}{}, &payload); err == nil {
		c.applySnapshot(payload)
	}
}

func (c *Client) UpdateYtDlp(ctx context.Context) (core.APIYtDlpUpdateResponse, error) {
	if ctx == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
	}
	var res core.APIYtDlpUpdateResponse
	if err := c.doJSON(ctx, http.MethodPost, core.RoutePath(core.RouteYtdlpUpdate), struct{}{}, &res); err != nil {
		return core.APIYtDlpUpdateResponse{}, err
	}
	c.RefreshHealth()
	return res, nil
}

func (c *Client) jobAction(id, action string) error {
	return c.doAndRefresh(http.MethodPost, core.DownloadActionPath(id, action), struct{}{}, nil)
}

func (c *Client) Pause(id string) error  { return c.jobAction(id, core.ActionPause) }
func (c *Client) Resume(id string) error { return c.jobAction(id, core.ActionResume) }
func (c *Client) Cancel(id string) error { return c.jobAction(id, core.ActionCancel) }
func (c *Client) Retry(id string) error  { return c.jobAction(id, core.ActionRetry) }

func (c *Client) Remove(id string, deleteFiles bool) error {
	return c.doAndRefresh(http.MethodPost, core.DownloadActionPath(id, core.ActionDelete), core.APIDeleteRequest{DeleteFiles: deleteFiles}, nil)
}

func (c *Client) ClearByStatus(statuses ...core.Status) (int, error) {
	scope := clearScope(statuses)
	var res core.APIClearResponse
	if err := c.doAndRefresh(http.MethodPost, core.RoutePath(core.RouteClear), core.APIClearRequest{Scope: scope}, &res); err != nil {
		return 0, err
	}
	return res.Cleared, nil
}

func clearScope(statuses []core.Status) string {
	hasCompleted := false
	hasFailed := false
	for _, st := range statuses {
		switch st {
		case core.StatusCompleted:
			hasCompleted = true
		case core.StatusFailed, core.StatusCanceled:
			hasFailed = true
		}
	}
	if hasCompleted && !hasFailed {
		return core.ClearScopeCompleted
	}
	if hasFailed && !hasCompleted {
		return core.ClearScopeFailed
	}
	return core.ClearScopeAll
}

func (c *Client) RetryAllFailed() (int, error) {
	var res core.APIRetryAllResponse
	if err := c.doAndRefresh(http.MethodPost, core.RoutePath(core.RouteRetryAll), struct{}{}, &res); err != nil {
		return 0, err
	}
	return res.Retried, nil
}

func (c *Client) MovePriority(id string, delta int) error {
	return c.doAndRefresh(http.MethodPost, core.DownloadActionPath(id, core.ActionPriority), core.APIPriorityRequest{Delta: delta}, nil)
}

func (c *Client) UpdateConfig(cfg core.Config) error {
	var updated core.Config
	return c.doAndRefresh(http.MethodPut, core.RoutePath(core.RouteConfig), cfg, &updated)
}

func (c *Client) Rules() []core.RoutingRule {
	ctx, cancel := context.WithTimeout(context.Background(), defaultRequestTimeout)
	defer cancel()
	var rules []core.RoutingRule
	if err := c.doJSON(ctx, http.MethodGet, core.RoutePath(core.RouteRules), nil, &rules); err != nil {
		return nil
	}
	return rules
}

func (c *Client) SetRules(rules []core.RoutingRule) error {
	if rules == nil {
		rules = []core.RoutingRule{}
	}
	return c.doAndRefresh(http.MethodPut, core.RoutePath(core.RouteRules), rules, nil)
}

func (c *Client) Schedules() []core.BandwidthSchedule {
	ctx, cancel := context.WithTimeout(context.Background(), defaultRequestTimeout)
	defer cancel()
	var scheds []core.BandwidthSchedule
	if err := c.doJSON(ctx, http.MethodGet, core.RoutePath(core.RouteSchedules), nil, &scheds); err != nil {
		return nil
	}
	return scheds
}

func (c *Client) SetSchedules(schedules []core.BandwidthSchedule) error {
	if schedules == nil {
		schedules = []core.BandwidthSchedule{}
	}
	return c.doAndRefresh(http.MethodPut, core.RoutePath(core.RouteSchedules), schedules, nil)
}

func (c *Client) Hooks() []core.HookConfig {
	ctx, cancel := context.WithTimeout(context.Background(), defaultRequestTimeout)
	defer cancel()
	var hooks []core.HookConfig
	if err := c.doJSON(ctx, http.MethodGet, core.RoutePath(core.RouteHooks), nil, &hooks); err != nil {
		return nil
	}
	return hooks
}

func (c *Client) SetHooks(hooks []core.HookConfig) error {
	if hooks == nil {
		hooks = []core.HookConfig{}
	}
	return c.doAndRefresh(http.MethodPut, core.RoutePath(core.RouteHooks), hooks, nil)
}

func (c *Client) SetJobSpeedLimit(id string, bytesPerSec int64) error {
	return c.doAndRefresh(
		http.MethodPost,
		core.DownloadActionPath(id, core.ActionSpeedLimit),
		core.APISpeedLimitRequest{BytesPerSec: bytesPerSec},
		nil,
	)
}

func (c *Client) ProbePlaylist(ctx context.Context, rawURL string) (core.PlaylistProbeResult, error) {
	return doProbe[core.PlaylistProbeResult](c, ctx, core.RouteProbePlaylist, rawURL)
}
