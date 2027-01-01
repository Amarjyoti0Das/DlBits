package core

import "time"

type Engine string

const (
	EngineAuto  Engine = "auto"
	EngineAria2 Engine = "aria2"
	EngineYtDlp Engine = "ytdlp"
)

type SourceKind string

const (
	SourceHTTP         SourceKind = "http"
	SourceMagnet       SourceKind = "magnet"
	SourceTorrentFile  SourceKind = "torrent"
	SourceMetalinkFile SourceKind = "metalink"
	SourceMediaURL     SourceKind = "media"
)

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

var MediaPresets = []MediaPreset{
	PresetBest,
	Preset2160p,
	Preset1440p,
	Preset1080p,
	Preset720p,
	Preset480p,
	Preset360p,
	Preset240p,
	Preset144p,
	PresetAudio,
}

func MediaPresetLabel(p MediaPreset) string {
	switch p {
	case PresetBest:
		return "Best available"
	case Preset2160p:
		return "2160p (4K)"
	case Preset1440p:
		return "1440p (2K)"
	case Preset1080p:
		return "1080p (HD)"
	case Preset720p:
		return "720p"
	case Preset480p:
		return "480p"
	case Preset360p:
		return "360p"
	case Preset240p:
		return "240p"
	case Preset144p:
		return "144p"
	case PresetAudio:
		return "Audio only"
	case PresetCustom:
		return "Custom format"
	default:
		return string(p)
	}
}

type MediaOptions struct {
	Preset             MediaPreset `json:"preset"`
	FormatID           string      `json:"format_id,omitempty"`
	Playlist           bool        `json:"playlist,omitempty"`
	AudioFormat        string      `json:"audio_format,omitempty"`
	VideoFormat        string      `json:"video_format,omitempty"`
	Subtitles          bool        `json:"subtitles,omitempty"`
	UseAria2Downloader bool        `json:"use_aria2_downloader,omitempty"`
	CookiesFile        string      `json:"cookies_file,omitempty"`
	OutputName         string      `json:"output_name,omitempty"`
	SelectedItems      []string    `json:"selected_items,omitempty"`
	SelectedFiles      []int       `json:"selected_files,omitempty"`
}

type PlaylistEntry struct {
	Index        int     `json:"index"`
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	URL          string  `json:"url,omitempty"`
	ExtractorKey string  `json:"extractor_key,omitempty"`
	Duration     float64 `json:"duration,omitempty"`
}

type PlaylistProbeResult struct {
	Title   string          `json:"title"`
	URL     string          `json:"url,omitempty"`
	Entries []PlaylistEntry `json:"entries"`
}

type Subfile struct {
	ID             string        `json:"id"`
	Title          string        `json:"title"`
	Kind           string        `json:"kind,omitempty"`
	TotalBytes     int64         `json:"total_bytes"`
	CompletedBytes int64         `json:"completed_bytes"`
	DownloadSpeed  int64         `json:"download_speed"`
	ETA            time.Duration `json:"eta"`
	Progress       float64       `json:"progress"`
	Status         Status        `json:"status"`
}

type Download struct {
	ID               string        `json:"id"`
	ParentID         string        `json:"parent_id,omitempty"`
	IsGroup          bool          `json:"is_group,omitempty"`
	ExternalID       string        `json:"external_id,omitempty"`
	Source           string        `json:"source"`
	SourceKind       SourceKind    `json:"source_kind"`
	Engine           Engine        `json:"engine"`
	Title            string        `json:"title"`
	Dir              string        `json:"dir"`
	Files            []string      `json:"files,omitempty"`
	Subfiles         []Subfile     `json:"subfiles,omitempty"`
	TotalBytes       int64         `json:"total_bytes"`
	CompletedBytes   int64         `json:"completed_bytes"`
	DownloadSpeed    int64         `json:"download_speed"`
	UploadSpeed      int64         `json:"upload_speed"`
	ETA              time.Duration `json:"eta"`
	Connections      int           `json:"connections"`
	Seeders          int           `json:"seeders"`
	Peers            int           `json:"peers"`
	Progress         float64       `json:"progress"`
	IsMerging        bool          `json:"is_merging,omitempty"`
	MergeProgress    *float64      `json:"merge_progress,omitempty"`
	MergeRole        string        `json:"merge_role,omitempty"`
	MergePeerID      string        `json:"merge_peer_id,omitempty"`
	MergeOutputExt   string        `json:"merge_output_ext,omitempty"`
	StreamRetryCount int           `json:"stream_retry_count,omitempty"`
	PlaylistIndex    int           `json:"playlist_index,omitempty"`
	PlaylistCount    int           `json:"playlist_count,omitempty"`
	Category         string        `json:"category,omitempty"`
	Tags             []string      `json:"tags,omitempty"`
	Format           string        `json:"format,omitempty"`
	SpeedLimit       int64         `json:"speed_limit,omitempty"`
	Status           Status        `json:"status"`
	ErrorMessage     string        `json:"error_message,omitempty"`
	Media            MediaOptions  `json:"media"`
	AddedAt          time.Time     `json:"added_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	LogTail          []string      `json:"log_tail,omitempty"`
	ExternalOnly     bool          `json:"-"`
	FollowedBy       []string      `json:"-"`
}

type EngineHealth struct {
	Aria2Available       bool   `json:"aria2_available"`
	Aria2External        bool   `json:"aria2_external"`
	Aria2Message         string `json:"aria2_message"`
	YtDlpAvailable       bool   `json:"ytdlp_available"`
	YtDlpMessage         string `json:"ytdlp_message"`
	YtDlpOutdated        bool   `json:"ytdlp_outdated,omitempty"`
	YtDlpUpdateAvailable bool   `json:"ytdlp_update_available,omitempty"`
	YtDlpLatestVersion   string `json:"ytdlp_latest_version,omitempty"`
	YtDlpUpdating        bool   `json:"ytdlp_updating,omitempty"`
	FFmpegAvailable      bool   `json:"ffmpeg_available"`
	FFmpegMessage        string `json:"ffmpeg_message"`
	HistoryWarning       string `json:"history_warning"`
}

type GlobalStats struct {
	DownloadSpeed  int64 `json:"download_speed"`
	UploadSpeed    int64 `json:"upload_speed"`
	ActiveCount    int   `json:"active_count"`
	QueuedCount    int   `json:"queued_count"`
	CompletedCount int   `json:"completed_count"`
	FailedCount    int   `json:"failed_count"`
}

type MediaFormat struct {
	FormatID       string  `json:"format_id"`
	Ext            string  `json:"ext"`
	Resolution     string  `json:"resolution"`
	Width          int     `json:"width"`
	Height         int     `json:"height"`
	FPS            float64 `json:"fps"`
	Filesize       int64   `json:"filesize"`
	FilesizeApprox bool    `json:"filesize_approx,omitempty"`
	TBR            float64 `json:"tbr"`
	VCodec         string  `json:"vcodec"`
	ACodec         string  `json:"acodec"`
	FormatNote     string  `json:"format_note"`
	Language       string  `json:"language,omitempty"`
	LanguagePref   int     `json:"language_preference,omitempty"`
	Quality        float64 `json:"quality,omitempty"`
	DynamicRange   string  `json:"dynamic_range,omitempty"`
	AudioChannels  float64 `json:"audio_channels,omitempty"`
	ASR            int     `json:"asr,omitempty"`
	Protocol       string  `json:"protocol,omitempty"`
	SourcePref     int     `json:"source_preference,omitempty"`
	Preference     int     `json:"preference,omitempty"`
	HasDRM         bool    `json:"has_drm,omitempty"`
}

type ProbeResult struct {
	Title      string        `json:"title"`
	Ext        string        `json:"ext"`
	WebpageURL string        `json:"webpage_url"`
	IsPlaylist bool          `json:"is_playlist"`
	EntryCount int           `json:"entry_count"`
	Formats    []MediaFormat `json:"formats"`
}

type AddRequest struct {
	Input                 string
	Dir                   string
	Engine                Engine
	Media                 MediaOptions
	Title                 string
	TotalBytes            int64
	Format                string
	UseAria2DownloaderSet bool
	SubtitlesSet          bool
	DisallowLocalPaths    bool
}

type YtDlpProgress struct {
	Status          string
	DownloadedBytes int64
	TotalBytes      int64
	Speed           int64
	ETA             time.Duration
	PlaylistIndex   int
	PlaylistCount   int
	Title           string
	Progress        float64
}

type Classification struct {
	Valid         bool       `json:"valid"`
	IsBatch       bool       `json:"is_batch,omitempty"`
	Items         []string   `json:"items,omitempty"`
	SourceKind    SourceKind `json:"source_kind,omitempty"`
	Engine        Engine     `json:"engine,omitempty"`
	SuggestedName string     `json:"suggested_name,omitempty"`
	Error         string     `json:"error,omitempty"`
}

type DirectMetadata struct {
	FileName string `json:"file_name,omitempty"`
	Size     int64  `json:"size,omitempty"`
}
