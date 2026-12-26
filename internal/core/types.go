// Package core defines pure domain types, config schema, input classification,
// formatting helpers, and embedded theme palettes with zero OS or network I/O.
package core

import (
	"strings"
	"time"
)

const (
	AppDirName             = "dlbits"
	APIVersion             = 1
	ConfigSchemaVersion    = 1
	BestPresetMaxHeight    = 2160
	YtDlpMaxAgeDays        = 45
	DefaultAria2Connection = 8
	DefaultAudioFormat     = "mp3"
	MaxBodyBytes           = 1 << 20
	ThemeAuto              = "auto"
	DefaultIdleExitSeconds = 300
	DefaultRetentionDays   = 90
	DefaultMaxHistoryItems = 2000
	DefaultLogRingSize     = 200
)

// AudioFormats lists supported audio extraction formats for yt-dlp.
var AudioFormats = []string{"mp3", "opus", "m4a"}

// Engine identifies a download engine backend.
type Engine string

const (
	EngineAuto    Engine = "auto"
	EngineAria2   Engine = "aria2"
	EngineBuiltin Engine = "builtin"
	EngineYtDlp   Engine = "ytdlp"
)

// SourceKind classifies the user-provided download input.
type SourceKind string

const (
	SourceHTTP         SourceKind = "http"
	SourceMagnet       SourceKind = "magnet"
	SourceTorrentFile  SourceKind = "torrent"
	SourceMetalinkFile SourceKind = "metalink"
	SourceMediaURL     SourceKind = "media"
	SourceBatchFile    SourceKind = "batch_file"
)

// Status represents the lifecycle state of a download job.
type Status string

const (
	StatusQueued    Status = "queued"
	StatusProbing   Status = "probing"
	StatusActive    Status = "active"
	StatusPaused    Status = "paused"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
	StatusCanceled  Status = "canceled"
)

// IsOngoing reports whether a job is still waiting, probing, active, or paused.
func (s Status) IsOngoing() bool {
	return s == StatusQueued || s == StatusProbing || s == StatusActive || s == StatusPaused
}

// IsRunning reports whether a job is currently active or probing.
func (s Status) IsRunning() bool {
	return s == StatusActive || s == StatusProbing
}

// IsTerminal reports whether a job has reached a final state.
func (s Status) IsTerminal() bool {
	return s == StatusCompleted || s == StatusFailed || s == StatusCanceled
}

// MediaPreset identifies a yt-dlp quality preset.
type MediaPreset string

const (
	PresetBest   MediaPreset = "best"
	Preset2160p  MediaPreset = "2160p"
	Preset1440p  MediaPreset = "1440p"
	Preset1080p  MediaPreset = "1080p"
	Preset720p   MediaPreset = "720p"
	Preset480p   MediaPreset = "480p"
	Preset360p   MediaPreset = "360p"
	Preset240p   MediaPreset = "240p"
	Preset144p   MediaPreset = "144p"
	PresetAudio  MediaPreset = "audio"
	PresetCustom MediaPreset = "custom"
)

// MediaOptions holds yt-dlp-specific download options for a job.
type MediaOptions struct {
	Preset             MediaPreset `json:"preset"`
	FormatID           string      `json:"format_id,omitempty"`
	Playlist           bool        `json:"playlist,omitempty"`
	AudioFormat        string      `json:"audio_format,omitempty"`
	Subtitles          bool        `json:"subtitles,omitempty"`
	UseAria2Downloader bool        `json:"use_aria2_downloader,omitempty"`
	CookiesFile        string      `json:"cookies_file,omitempty"`
}

// Subfile describes an individual file or stream entry inside a multi-file job.
type Subfile struct {
	ID             string  `json:"id"`
	Title          string  `json:"title"`
	Kind           string  `json:"kind,omitempty"`
	TotalBytes     int64   `json:"total_bytes"`
	CompletedBytes int64   `json:"completed_bytes"`
	DownloadSpeed  int64   `json:"download_speed"`
	ETASeconds     int64   `json:"eta_seconds"`
	Progress       float64 `json:"progress"`
	Status         Status  `json:"status"`
}

// JobSpec captures immutable/user-specified metadata for a download job.
type JobSpec struct {
	Source       string       `json:"source"`
	SourceKind   SourceKind   `json:"source_kind"`
	Engine       Engine       `json:"engine"`
	Dir          string       `json:"dir"`
	OwnsDir      bool         `json:"owns_dir"`
	OutputName   string       `json:"output_name,omitempty"`
	Category     string       `json:"category,omitempty"`
	ExternalOnly bool         `json:"external_only,omitempty"`
	Media        MediaOptions `json:"media"`
}

// JobProgress captures volatile runtime transfer metrics for a job.
type JobProgress struct {
	TotalBytes     int64     `json:"total_bytes"`
	CompletedBytes int64     `json:"completed_bytes"`
	DownloadSpeed  int64     `json:"download_speed"`
	UploadSpeed    int64     `json:"upload_speed"`
	ETASeconds     int64     `json:"eta_seconds"`
	Progress       float64   `json:"progress"`
	Connections    int       `json:"connections"`
	Seeders        int       `json:"seeders"`
	IsMerging      bool      `json:"is_merging,omitempty"`
	MergeProgress  *float64  `json:"merge_progress,omitempty"`
	PlaylistIndex  int       `json:"playlist_index,omitempty"`
	PlaylistCount  int       `json:"playlist_count,omitempty"`
	Subfiles       []Subfile `json:"subfiles,omitempty"`
}

// SegmentState tracks byte-range progress for segmented builtin HTTP downloads.
type SegmentState struct {
	Start      int64 `json:"start"`
	End        int64 `json:"end"`
	Downloaded int64 `json:"downloaded"`
}

// ResumeMeta stores engine-agnostic HTTP/transfer resume metadata persisted in SQLite.
type ResumeMeta struct {
	ETag         string         `json:"etag,omitempty"`
	LastModified string         `json:"last_modified,omitempty"`
	AcceptRanges bool           `json:"accept_ranges,omitempty"`
	TotalBytes   int64          `json:"total_bytes,omitempty"`
	TempPath     string         `json:"temp_path,omitempty"`
	FinalPath    string         `json:"final_path,omitempty"`
	Segments     []SegmentState `json:"segments,omitempty"`
}

// Job represents a single download managed by DlBits.
// ID is an immutable ULID assigned once at creation; EngineRef holds the mutable backend handle (e.g. aria2 GID).
type Job struct {
	ID             string      `json:"id"`
	EngineRef      string      `json:"engine_ref,omitempty"`
	Status         Status      `json:"status"`
	Title          string      `json:"title"`
	Files          []string    `json:"files,omitempty"`
	ErrorMessage   string      `json:"error_message,omitempty"`
	Priority       int         `json:"priority"`
	CanDeleteFiles bool        `json:"can_delete_files"`
	AddedAt        time.Time   `json:"added_at"`
	UpdatedAt      time.Time   `json:"updated_at"`
	Spec           JobSpec     `json:"spec"`
	Progress       JobProgress `json:"progress"`
	ResumeMeta     ResumeMeta  `json:"-"`
}

// LogEntry represents one sequenced log line emitted by a job's engine.
type LogEntry struct {
	Seq  uint64    `json:"seq"`
	Time time.Time `json:"time"`
	Line string    `json:"line"`
}

// EngineStatus describes availability and diagnostics for a single external or built-in engine.
type EngineStatus struct {
	Available bool   `json:"available"`
	External  bool   `json:"external,omitempty"`
	Version   string `json:"version,omitempty"`
	Outdated  bool   `json:"outdated,omitempty"`
	Message   string `json:"message,omitempty"`
}

// EngineHealth aggregates health across all download engines and runtime subsystems.
type EngineHealth struct {
	Aria2          EngineStatus `json:"aria2"`
	Builtin        EngineStatus `json:"builtin"`
	YtDlp          EngineStatus `json:"ytdlp"`
	FFmpeg         EngineStatus `json:"ffmpeg"`
	StorageWarning string       `json:"storage_warning,omitempty"`
}

// IsYtDlpOutdated reports whether a calendar-versioned yt-dlp release is older than maxAgeDays.
func IsYtDlpOutdated(version string, now time.Time, maxAgeDays int) bool {
	v := strings.TrimSpace(version)
	if len(v) < 10 {
		return false
	}
	t, err := time.Parse("2006.01.02", v[:10])
	if err != nil {
		return false
	}
	if maxAgeDays <= 0 {
		maxAgeDays = YtDlpMaxAgeDays
	}
	return now.UTC().Sub(t) > time.Duration(maxAgeDays)*24*time.Hour
}

// TabCounts provides canonical per-tab counters so TUI and GUI badges never drift.
type TabCounts struct {
	All       int `json:"all"`
	Running   int `json:"running"`
	Pending   int `json:"pending"`
	Completed int `json:"completed"`
	Failed    int `json:"failed"`
}

// GlobalStats summarizes live aggregate transfer rates and job counts.
type GlobalStats struct {
	DownloadSpeed  int64     `json:"download_speed"`
	UploadSpeed    int64     `json:"upload_speed"`
	ActiveCount    int       `json:"active_count"`
	QueuedCount    int       `json:"queued_count"`
	PausedCount    int       `json:"paused_count"`
	CompletedCount int       `json:"completed_count"`
	FailedCount    int       `json:"failed_count"`
	CanceledCount  int       `json:"canceled_count"`
	Tabs           TabCounts `json:"tabs"`
}

// MediaFormat describes one selectable stream format returned by yt-dlp probing.
type MediaFormat struct {
	FormatID   string  `json:"format_id"`
	Ext        string  `json:"ext"`
	Resolution string  `json:"resolution"`
	Width      int     `json:"width"`
	Height     int     `json:"height"`
	FPS        float64 `json:"fps"`
	Filesize   int64   `json:"filesize"`
	TBR        float64 `json:"tbr"`
	VCodec     string  `json:"vcodec"`
	ACodec     string  `json:"acodec"`
	FormatNote string  `json:"format_note"`
}

// ProbeResult contains metadata and available formats from yt-dlp probing.
type ProbeResult struct {
	Title      string        `json:"title"`
	Ext        string        `json:"ext"`
	WebpageURL string        `json:"webpage_url"`
	IsPlaylist bool          `json:"is_playlist"`
	EntryCount int           `json:"entry_count"`
	Formats    []MediaFormat `json:"formats"`
}

// DirectMetadata contains filename and content-length metadata for HTTP/magnet/torrent sources.
type DirectMetadata struct {
	FileName string `json:"file_name,omitempty"`
	Size     int64  `json:"size,omitempty"`
}

// AddRequest represents a request to enqueue one or more downloads.
type AddRequest struct {
	Input              string
	Dir                string
	Engine             Engine
	OutputName         string
	Category           string
	Media              MediaOptions
	UseAria2Set        *bool
	SubtitlesSet       *bool
	PlaylistSet        *bool
	DisallowLocalPaths bool
}

// Classification describes the parsed result of user input before submission.
type Classification struct {
	Valid         bool       `json:"valid"`
	IsBatch       bool       `json:"is_batch,omitempty"`
	IsBatchFile   bool       `json:"is_batch_file,omitempty"`
	Items         []string   `json:"items,omitempty"`
	SourceKind    SourceKind `json:"source_kind,omitempty"`
	Engine        Engine     `json:"engine,omitempty"`
	SuggestedName string     `json:"suggested_name,omitempty"`
	Error         string     `json:"error,omitempty"`
}

// YtDlpProgress holds parsed fields from a structured yt-dlp progress template line.
type YtDlpProgress struct {
	Status          string
	DownloadedBytes int64
	TotalBytes      int64
	Speed           int64
	ETASeconds      int64
	PlaylistIndex   int
	PlaylistCount   int
	Title           string
	Progress        float64
}

// Snapshot captures a complete point-in-time view of daemon state.
type Snapshot struct {
	Seq    uint64       `json:"seq"`
	Jobs   []Job        `json:"jobs"`
	Stats  GlobalStats  `json:"stats"`
	Health EngineHealth `json:"health"`
	Config Config       `json:"config"`
}
