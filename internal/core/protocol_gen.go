package core

import "net/url"

const (
	OpenAPIVersion              = "3.1.0"
	APISpecVersion              = "1.0.0"
	APISpecPrefix               = "/api/v1"
	RouteClassify               = "classify"
	RouteClear                  = "clear"
	RouteConfig                 = "config"
	RouteDownloads              = "downloads"
	RouteEvents                 = "events"
	RouteHealth                 = "health"
	RouteHealthRefresh          = "health/refresh"
	RouteHooks                  = "hooks"
	RouteNotificationsStream    = "notifications/stream"
	RouteProbe                  = "probe"
	RouteProbeDirect            = "probe-direct"
	RouteProbePlaylist          = "probe-playlist"
	RouteRetryAll               = "retry-all"
	RouteRules                  = "rules"
	RouteSchedules              = "schedules"
	RouteShutdown               = "shutdown"
	RouteSnapshot               = "snapshot"
	RouteThemes                 = "themes"
	RouteYtdlpUpdate            = "ytdlp/update"
	ActionCancel                = "cancel"
	ActionDelete                = "delete"
	ActionPause                 = "pause"
	ActionPriority              = "priority"
	ActionResume                = "resume"
	ActionRetry                 = "retry"
	ActionSpeedLimit            = "speed-limit"
	ClearScopeAll               = "all"
	ClearScopeCompleted         = "completed"
	ClearScopeFailed            = "failed"
	SSEEventSpecConfigUpdated   = "config.updated"
	SSEEventSpecHealthUpdated   = "health.updated"
	SSEEventSpecJobAdded        = "job.added"
	SSEEventSpecJobLog          = "job.log"
	SSEEventSpecJobRemoved      = "job.removed"
	SSEEventSpecJobUpdated      = "job.updated"
	SSEEventNotification        = "notification"
	SSEEventSpecNotification    = "notification"
	SSEEventSnapshot            = "snapshot"
	SSEEventSpecSnapshot        = "snapshot"
	SSEEventSpecStatsUpdated    = "stats.updated"
	LabelActivity               = "Activity"
	LabelAddDownload            = "Add Download"
	LabelAll                    = "All"
	LabelAudioFormat            = "Audio format"
	LabelCancel                 = "Cancel"
	LabelClear                  = "Clear"
	LabelClearFilters           = "Clear filters"
	LabelConnectionsPerServer   = "Connections per server"
	LabelCookiesFile            = "Cookies file"
	LabelDelete                 = "Delete"
	LabelDownloadSpeedLimit     = "Download speed limit"
	LabelDropToAdd              = "Drop URL, magnet, or .torrent to add"
	LabelExternalRPCSecret      = "External RPC secret"
	LabelExternalRPCURL         = "External RPC URL"
	LabelFetchFormats           = "Fetch formats"
	LabelFetchingFormats        = "Fetching formats..."
	LabelFileName               = "File name"
	LabelFolderName             = "Folder name"
	LabelInvalidJSONResponse    = "invalid JSON response"
	LabelLogs                   = "Logs"
	LabelMerging                = "Merging audio and video"
	LabelMoveDown               = "Move Down"
	LabelMoveUp                 = "Move Up"
	LabelNoMatching             = "No matching downloads"
	LabelParallelDownloads      = "Parallel downloads"
	LabelPasteClipboard         = "Paste URL"
	LabelPause                  = "Pause"
	LabelProxyURL               = "Proxy URL"
	LabelQuality                = "Quality"
	LabelRefreshHealth          = "Refresh health"
	LabelRequestFailed          = "request failed"
	LabelResume                 = "Resume"
	LabelRetry                  = "Retry"
	LabelRetryFailed            = "Retry Failed"
	LabelSaveFolder             = "Save folder"
	LabelSaveTo                 = "Save to"
	LabelSearchHint             = "Search title, URL, ID, status, engine"
	LabelShortcuts              = "Shortcuts"
	LabelSource                 = "Source"
	LabelSplitsPerDownload      = "Splits per download"
	LabelStreamClosed           = "stream closed"
	LabelStreamFailed           = "stream failed"
	LabelSubtitles              = "Subtitles"
	LabelTabAll                 = "All Tasks"
	LabelTabCompleted           = "Completed"
	LabelTabFailed              = "Failed"
	LabelTabPending             = "Pending"
	LabelTabRunning             = "Running"
	LabelUpdateYtDlp            = "Update yt-dlp"
	LabelUploadSpeedLimit       = "Upload speed limit"
	LabelUseAria2ForYtDlp       = "Use aria2c for yt-dlp"
	LabelUserAgent              = "User-Agent"
	LabelVideoFormat            = "Video format"
	MaxAria2ConnPerServerLimit  = 16
	MaxAria2SplitLimit          = 64
	MaxConcurrentDownloadsLimit = 32
	YtDlpMaxAgeDays             = 45
)

var APISpecRoutes = map[string]string{
	"classify":             "classify",
	"clear":                "clear",
	"config":               "config",
	"downloads":            "downloads",
	"events":               "events",
	"health":               "health",
	"health_refresh":       "health/refresh",
	"hooks":                "hooks",
	"notifications_stream": "notifications/stream",
	"probe":                "probe",
	"probe_direct":         "probe-direct",
	"probe_playlist":       "probe-playlist",
	"retry_all":            "retry-all",
	"rules":                "rules",
	"schedules":            "schedules",
	"shutdown":             "shutdown",
	"snapshot":             "snapshot",
	"themes":               "themes",
	"ytdlp_update":         "ytdlp/update",
}

var APISpecActions = map[string]string{
	"cancel":      "cancel",
	"delete":      "delete",
	"pause":       "pause",
	"priority":    "priority",
	"resume":      "resume",
	"retry":       "retry",
	"speed_limit": "speed-limit",
}

var APISpecClearScopes = map[string]string{
	"all":       "all",
	"completed": "completed",
	"failed":    "failed",
}

var APISpecSSEEvents = map[string]string{
	"config_updated": "config.updated",
	"health_updated": "health.updated",
	"job_added":      "job.added",
	"job_log":        "job.log",
	"job_removed":    "job.removed",
	"job_updated":    "job.updated",
	"notification":   "notification",
	"snapshot":       "snapshot",
	"stats_updated":  "stats.updated",
}

func RoutePath(route string) string {
	return "/" + route
}

func DownloadActionPath(id, action string) string {
	return "/" + RouteDownloads + "/" + url.PathEscape(id) + "/" + action
}

type APIClearRequest struct {
	Scope string `json:"scope"`
}

type APIClearResponse struct {
	Cleared int `json:"cleared"`
}

type APIDeleteRequest struct {
	DeleteFiles bool `json:"delete_files"`
}

type APIErrorResponse struct {
	Code  string `json:"code,omitempty"`
	Error string `json:"error"`
	Field string `json:"field,omitempty"`
}

type APIHealthResponse struct {
	ActiveMerges  int    `json:"active_merges,omitempty"`
	APIVersion    int    `json:"api_version"`
	AuthRequired  bool   `json:"auth_required"`
	Bind          string `json:"bind"`
	HasActiveJobs bool   `json:"has_active_jobs"`
	Managed       bool   `json:"managed,omitempty"`
	Pid           int    `json:"pid,omitempty"`
	Program       string `json:"program"`
	Status        string `json:"status"`
	UptimeSeconds int    `json:"uptime_seconds,omitempty"`
	Version       string `json:"version"`
}

type APINotificationSummary struct {
	ActiveCount     int    `json:"active_count"`
	ProgressPercent int    `json:"progress_percent"`
	SummaryBody     string `json:"summary_body"`
	SummaryTitle    string `json:"summary_title"`
	TotalSpeedText  string `json:"total_speed_text"`
}

type APIPriorityRequest struct {
	Delta int `json:"delta"`
}

type APIProbeRequest struct {
	URL string `json:"url"`
}

type APIRetryAllResponse struct {
	Retried int `json:"retried"`
}

type APISpeedLimitRequest struct {
	BytesPerSec int64 `json:"bytes_per_sec"`
}

type APIYtDlpUpdateResponse struct {
	Message string `json:"message"`
	Updated bool   `json:"updated"`
	Version string `json:"version,omitempty"`
}
