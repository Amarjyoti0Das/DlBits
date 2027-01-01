package core

import "time"

const (
	AppName                      = "DlBits"
	AppBinaryName                = "dlbits"
	AppAlias                     = "dlb"
	AppRepo                      = "Amarjyoti0Das/DlBits"
	AppDeveloperURL              = "https://amarjyoti.dev/"
	AppDirName                   = AppBinaryName
	EnvToken                     = "DLBITS_TOKEN"
	EnvRPCSecret                 = "DLBITS_RPC_SECRET"
	EnvAria2Bin                  = "DLBITS_ARIA2_BIN"
	EnvFFmpegBin                 = "DLBITS_FFMPEG_BIN"
	EnvQjsBin                    = "DLBITS_QJS_BIN"
	EnvPythonBin                 = "DLBITS_PYTHON_BIN"
	EnvYtDlpScript               = "DLBITS_YTDLP_SCRIPT"
	EnvYtDlpError                = "DLBITS_YTDLP_ERROR"
	EnvSSLCertFile               = "SSL_CERT_FILE"
	EnvGoPath                    = "GOPATH"
	EnvXDGConfigHome             = "XDG_CONFIG_HOME"
	EnvXDGDataHome               = "XDG_DATA_HOME"
	FileConfigJSON               = "config.json"
	FileHistoryJSON              = "history.json"
	FileDB                       = "dlbits.db"
	FileAria2Session             = "aria2.session"
	FileDaemonJSON               = "daemon.json"
	FileDaemonLog                = "daemon.log"
	SuffixAria2                  = ".aria2"
	SuffixPart                   = ".part"
	SuffixPartAria2              = ".part.aria2"
	Aria2Binary                  = "aria2c"
	YtDlpBinary                  = "yt-dlp"
	FFmpegBinary                 = "ffmpeg"
	BestPresetMaxHeight          = 2160
	Aria2IDPrefix                = "aria2:"
	DefaultMaxConcurrentDownload = 3
	DefaultAria2Connection       = 8
	DefaultAudioFormat           = "mp3"
	DefaultVideoFormat           = "mp4"
	MaxBodyBytes                 = 1 << 20
	MaxMetaFileBytes             = 16 << 20
	DefaultTailLimitBytes        = 4096
	MaxLogTailLines              = 50
	WatcherMaxLineBytes          = DefaultTailLimitBytes
	DefaultRPCTimeout            = 10 * time.Second
	ProgressPrefix               = "DLBITS|"
	FilePrefix                   = "DLBITS_FILE|"
	PositionCur                  = "POS_CUR"
	PositionSet                  = "POS_SET"
	PositionEnd                  = "POS_END"
	ThemeAuto                    = "auto"
	Aria2InternalWatchFlag       = "--internal-watch-aria2"
	StatusMergingProgress        = LabelMerging + "..."
)

var (
	AudioFormats = []string{"mp3", "opus", "m4a"}
	VideoFormats = []string{"mp4", "mkv", "webm"}
)
