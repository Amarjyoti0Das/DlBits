package dev.amarjyoti.dlbits

internal object DownloadConstants {
    const val APP_NAME = "DlBits"
    const val API_PREFIX = "/api/v1"
    const val ROUTE_EVENTS = "events"
    const val ROUTE_NOTIFICATIONS_STREAM = "notifications/stream"
    const val SSE_EVENT_NOTIFICATION = "notification"
    const val RUNTIME_CHANNEL = "dev.amarjyoti.dlbits/runtime"

    const val METHOD_OPEN_URL = "openUrl"
    const val METHOD_SHOW_TOAST = "showToast"
    const val METHOD_MOVE_TASK_TO_BACK = "moveTaskToBack"
    const val METHOD_ENSURE_LOCAL_SERVER = "ensureLocalServer"
    const val METHOD_QUIT_APP = "quitApp"
    const val METHOD_SET_BACKGROUND_SERVICE = "setBackgroundService"
    const val METHOD_REQUEST_BATTERY_EXEMPTION = "requestBatteryExemption"
    const val METHOD_CONSUME_SHARED_INPUT = "consumeSharedInput"
    const val METHOD_GET_PATHS = "getPaths"
    const val METHOD_CHECK_YTDLP_UPDATE = "checkYtDlpUpdate"
    const val METHOD_UPDATE_YTDLP = "updateYtDlp"
    const val METHOD_GET_SYSTEM_ACCENT_COLOR = "getSystemAccentColor"
    const val METHOD_GET_THEME_APPEARANCE = "getThemeAppearance"
    const val METHOD_SYNC_THEME_APPEARANCE = "syncThemeAppearance"

    const val LOOPBACK_IPV4 = "127.0.0.1"
    const val LOOPBACK_LOCALHOST = "localhost"
    const val LOOPBACK_IPV6 = "::1"
    const val LOOPBACK_IPV6_BRACKETED = "[::1]"

    const val BIN_LIB_DLBITS = "libdlbits.so"
    const val BIN_LIB_PYTHON = "libpython.so"
    const val BIN_LIB_FFMPEG = "libffmpeg.so"
    const val BIN_LIB_ARIA2C = "libaria2c.so"
    const val BIN_LIB_QJS = "libqjs.so"
    const val YTDLP_SCRIPT_REL = "yt-dlp/yt-dlp"
    const val DAEMON_STATE_REL = "dlbits/daemon.json"
    const val ACTIVE_JOB_IDS_FILE = ".active_job_ids"

    const val PREFS_SERVICE = "dlbits_service"
    const val PREFS_UI = "dlbits_ui_prefs"
    const val PREFS_YOUTUBEDL = "youtubedl-android"
    const val KEY_YTDLP_VERSION = "dlpVersion"

    const val ASSET_YTDLP_BIN = "ytdlp/yt-dlp"
    const val ASSET_YTDLP_VERSION = "ytdlp/version.txt"
    const val YTDLP_LATEST_STABLE_URL = "https://github.com/yt-dlp/yt-dlp/releases/latest"
    const val YTDLP_LATEST_NIGHTLY_URL = "https://github.com/yt-dlp/yt-dlp-nightly-builds/releases/latest"
    const val YTDLP_CHECK_TIMEOUT_MS = 8_000

    const val ENV_PYTHON_BIN = "DLBITS_PYTHON_BIN"
    const val ENV_YTDLP_SCRIPT = "DLBITS_YTDLP_SCRIPT"
    const val ENV_FFMPEG_BIN = "DLBITS_FFMPEG_BIN"
    const val ENV_ARIA2_BIN = "DLBITS_ARIA2_BIN"
    const val ENV_QJS_BIN = "DLBITS_QJS_BIN"
    const val ENV_YTDLP_ERROR = "DLBITS_YTDLP_ERROR"
    const val ENV_SSL_CERT_FILE = "SSL_CERT_FILE"
    const val ENV_XDG_CONFIG_HOME = "XDG_CONFIG_HOME"
    const val ENV_XDG_DATA_HOME = "XDG_DATA_HOME"
    const val ENV_RPC_SECRET = "DLBITS_RPC_SECRET"

    const val HEADER_AUTHORIZATION = "Authorization"
    const val HEADER_ACCEPT = "Accept"
    const val HEADER_LAST_EVENT_ID = "Last-Event-ID"
    const val MEDIA_TYPE_EVENT_STREAM = "text/event-stream"
    const val AUTH_SCHEME_BEARER = "Bearer"

    const val ACTION_TIMEOUT_MS = 2000
    const val MAX_SERVER_RESTARTS = 3
    const val SERVER_RESTART_COOLDOWN_MS = 5_000L
    const val SERVER_BANNER_TIMEOUT_MS = 10_000L
    const val STDERR_TAIL_LINES = 8
    const val PROCESS_STOP_WAIT_MS = 500L
    const val PROCESS_STOP_FALLBACK_SLEEP_MS = 100L
    const val MAX_SHARED_FILE_BYTES = 64L * 1024L * 1024L

    const val DEFAULT_THEME = "auto"
    const val DEFAULT_THEME_MODE = "system"

    const val STATUS_ACTIVE = "active"
    const val STATUS_PROBING = "probing"
    const val STATUS_QUEUED = "queued"
    const val STATUS_PAUSED = "paused"

    const val LABEL_PAUSE = "Pause"
    const val LABEL_RESUME = "Resume"
    const val LABEL_CANCEL = "Cancel"
    const val LABEL_QUIT = "Quit"
}
