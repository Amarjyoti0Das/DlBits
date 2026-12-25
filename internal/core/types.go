package core

import (
	"strings"
	"time"
)

const (
	AppDirName             = "dlbits"
	Aria2Binary            = "aria2c"
	YtDlpBinary            = "yt-dlp"
	FFmpegBinary           = "ffmpeg"
	BestPresetMaxHeight    = 2160
	YtDlpMaxAgeDays        = 45
	Aria2IDPrefix          = "aria2:"
	DefaultAria2Connection = 8
	DefaultAudioFormat     = "mp3"
	MaxBodyBytes           = 1 << 20
	WatcherMaxLineBytes    = 4096
	ProgressPrefix         = "DLBITS|"
	FilePrefix             = "DLBITS_FILE|"
	PositionCur            = "POS_CUR"
	PositionSet            = "POS_SET"
	PositionEnd            = "POS_END"
	ThemeAuto              = "auto"
)

var (
	AudioFormats = []string{"mp3", "opus", "m4a"}
)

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

type MediaOptions struct {
	Preset             MediaPreset `json:"preset"`
	FormatID           string      `json:"format_id,omitempty"`
	Playlist           bool        `json:"playlist,omitempty"`
	AudioFormat        string      `json:"audio_format,omitempty"`
	Subtitles          bool        `json:"subtitles,omitempty"`
	UseAria2Downloader bool        `json:"use_aria2_downloader,omitempty"`
	CookiesFile        string      `json:"cookies_file,omitempty"`
	OutputName         string      `json:"output_name,omitempty"`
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
	ID             string        `json:"id"`
	ExternalID     string        `json:"external_id,omitempty"`
	Source         string        `json:"source"`
	SourceKind     SourceKind    `json:"source_kind"`
	Engine         Engine        `json:"engine"`
	Title          string        `json:"title"`
	Dir            string        `json:"dir"`
	Files          []string      `json:"files,omitempty"`
	Subfiles       []Subfile     `json:"subfiles,omitempty"`
	TotalBytes     int64         `json:"total_bytes"`
	CompletedBytes int64         `json:"completed_bytes"`
	DownloadSpeed  int64         `json:"download_speed"`
	UploadSpeed    int64         `json:"upload_speed"`
	ETA            time.Duration `json:"eta"`
	Connections    int           `json:"connections"`
	Seeders        int           `json:"seeders"`
	Peers          int           `json:"peers"`
	Progress       float64       `json:"progress"`
	IsMerging      bool          `json:"is_merging,omitempty"`
	MergeProgress  *float64      `json:"merge_progress,omitempty"`
	PlaylistIndex  int           `json:"playlist_index,omitempty"`
	PlaylistCount  int           `json:"playlist_count,omitempty"`
	Status         Status        `json:"status"`
	ErrorMessage   string        `json:"error_message,omitempty"`
	Media          MediaOptions  `json:"media"`
	AddedAt        time.Time     `json:"added_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
	LogTail        []string      `json:"log_tail,omitempty"`
	ExternalOnly   bool          `json:"-"`
	FollowedBy     []string      `json:"-"`
}

type EngineHealth struct {
	Aria2Available  bool   `json:"aria2_available"`
	Aria2External   bool   `json:"aria2_external"`
	Aria2Message    string `json:"aria2_message"`
	YtDlpAvailable  bool   `json:"ytdlp_available"`
	YtDlpMessage    string `json:"ytdlp_message"`
	YtDlpOutdated   bool   `json:"ytdlp_outdated,omitempty"`
	FFmpegAvailable bool   `json:"ffmpeg_available"`
	FFmpegMessage   string `json:"ffmpeg_message"`
	HistoryWarning  string `json:"history_warning"`
}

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

type GlobalStats struct {
	DownloadSpeed  int64 `json:"download_speed"`
	UploadSpeed    int64 `json:"upload_speed"`
	ActiveCount    int   `json:"active_count"`
	QueuedCount    int   `json:"queued_count"`
	CompletedCount int   `json:"completed_count"`
	FailedCount    int   `json:"failed_count"`
}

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

func DownloadFieldsEqualIgnoringLogs(a, b Download) bool {
	if a.ID != b.ID ||
		a.ExternalID != b.ExternalID ||
		a.Source != b.Source ||
		a.SourceKind != b.SourceKind ||
		a.Engine != b.Engine ||
		a.Title != b.Title ||
		a.Dir != b.Dir ||
		a.TotalBytes != b.TotalBytes ||
		a.CompletedBytes != b.CompletedBytes ||
		a.DownloadSpeed != b.DownloadSpeed ||
		a.UploadSpeed != b.UploadSpeed ||
		a.ETA != b.ETA ||
		a.Connections != b.Connections ||
		a.Seeders != b.Seeders ||
		a.Peers != b.Peers ||
		a.Progress != b.Progress ||
		a.IsMerging != b.IsMerging ||
		a.PlaylistIndex != b.PlaylistIndex ||
		a.PlaylistCount != b.PlaylistCount ||
		a.Status != b.Status ||
		a.ErrorMessage != b.ErrorMessage ||
		a.Media != b.Media ||
		!a.AddedAt.Equal(b.AddedAt) ||
		a.ExternalOnly != b.ExternalOnly {
		return false
	}
	if (a.MergeProgress == nil) != (b.MergeProgress == nil) {
		return false
	}
	if a.MergeProgress != nil && *a.MergeProgress != *b.MergeProgress {
		return false
	}
	if len(a.Files) != len(b.Files) {
		return false
	}
	for i := range a.Files {
		if a.Files[i] != b.Files[i] {
			return false
		}
	}
	if len(a.Subfiles) != len(b.Subfiles) {
		return false
	}
	for i := range a.Subfiles {
		if a.Subfiles[i] != b.Subfiles[i] {
			return false
		}
	}
	return true
}
