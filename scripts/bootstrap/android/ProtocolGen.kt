package dev.amarjyoti.dlbits

import org.json.JSONObject

internal object DlBitsApiSpec {
    const val OPENAPI_VERSION = "3.1.0"
    const val SPEC_VERSION = "1.0.0"
    const val API_PREFIX = "/api/v1"
    const val ROUTE_CLASSIFY = "classify"
    const val ROUTE_CLEAR = "clear"
    const val ROUTE_CONFIG = "config"
    const val ROUTE_DOWNLOADS = "downloads"
    const val ROUTE_EVENTS = "events"
    const val ROUTE_HEALTH = "health"
    const val ROUTE_HEALTH_REFRESH = "health/refresh"
    const val ROUTE_HOOKS = "hooks"
    const val ROUTE_NOTIFICATIONS_STREAM = "notifications/stream"
    const val ROUTE_PROBE = "probe"
    const val ROUTE_PROBE_DIRECT = "probe-direct"
    const val ROUTE_PROBE_PLAYLIST = "probe-playlist"
    const val ROUTE_RETRY_ALL = "retry-all"
    const val ROUTE_RULES = "rules"
    const val ROUTE_SCHEDULES = "schedules"
    const val ROUTE_SHUTDOWN = "shutdown"
    const val ROUTE_SNAPSHOT = "snapshot"
    const val ROUTE_THEMES = "themes"
    const val ROUTE_YTDLP_UPDATE = "ytdlp/update"
    const val ACTION_CANCEL = "cancel"
    const val ACTION_DELETE = "delete"
    const val ACTION_PAUSE = "pause"
    const val ACTION_PRIORITY = "priority"
    const val ACTION_RESUME = "resume"
    const val ACTION_RETRY = "retry"
    const val ACTION_SPEED_LIMIT = "speed-limit"
    const val CLEAR_SCOPE_ALL = "all"
    const val CLEAR_SCOPE_COMPLETED = "completed"
    const val CLEAR_SCOPE_FAILED = "failed"
    const val SSE_EVENT_CONFIG_UPDATED = "config.updated"
    const val SSE_EVENT_HEALTH_UPDATED = "health.updated"
    const val SSE_EVENT_JOB_ADDED = "job.added"
    const val SSE_EVENT_JOB_LOG = "job.log"
    const val SSE_EVENT_JOB_REMOVED = "job.removed"
    const val SSE_EVENT_JOB_UPDATED = "job.updated"
    const val SSE_EVENT_NOTIFICATION = "notification"
    const val SSE_EVENT_SNAPSHOT = "snapshot"
    const val SSE_EVENT_STATS_UPDATED = "stats.updated"
}

internal data class APIClearRequest(
    val scope: String
) {
    companion object {
        fun fromJson(json: JSONObject): APIClearRequest = APIClearRequest(
            scope = json.optString("scope", "")
        )
    }
}

internal data class APIClearResponse(
    val cleared: Int
) {
    companion object {
        fun fromJson(json: JSONObject): APIClearResponse = APIClearResponse(
            cleared = json.optInt("cleared", 0)
        )
    }
}

internal data class APIDeleteRequest(
    val deleteFiles: Boolean
) {
    companion object {
        fun fromJson(json: JSONObject): APIDeleteRequest = APIDeleteRequest(
            deleteFiles = json.optBoolean("delete_files", false)
        )
    }
}

internal data class APIErrorResponse(
    val code: String,
    val error: String,
    val field: String
) {
    companion object {
        fun fromJson(json: JSONObject): APIErrorResponse = APIErrorResponse(
            code = json.optString("code", ""),
            error = json.optString("error", ""),
            field = json.optString("field", "")
        )
    }
}

internal data class APIHealthResponse(
    val activeMerges: Int,
    val apiVersion: Int,
    val authRequired: Boolean,
    val bind: String,
    val hasActiveJobs: Boolean,
    val managed: Boolean,
    val pid: Int,
    val program: String,
    val status: String,
    val uptimeSeconds: Int,
    val version: String
) {
    companion object {
        fun fromJson(json: JSONObject): APIHealthResponse = APIHealthResponse(
            activeMerges = json.optInt("active_merges", 0),
            apiVersion = json.optInt("api_version", 0),
            authRequired = json.optBoolean("auth_required", false),
            bind = json.optString("bind", ""),
            hasActiveJobs = json.optBoolean("has_active_jobs", false),
            managed = json.optBoolean("managed", false),
            pid = json.optInt("pid", 0),
            program = json.optString("program", ""),
            status = json.optString("status", ""),
            uptimeSeconds = json.optInt("uptime_seconds", 0),
            version = json.optString("version", "")
        )
    }
}

internal data class APINotificationSummary(
    val activeCount: Int,
    val progressPercent: Int,
    val summaryBody: String,
    val summaryTitle: String,
    val totalSpeedText: String
) {
    companion object {
        fun fromJson(json: JSONObject): APINotificationSummary = APINotificationSummary(
            activeCount = json.optInt("active_count", 0),
            progressPercent = json.optInt("progress_percent", 0),
            summaryBody = json.optString("summary_body", ""),
            summaryTitle = json.optString("summary_title", ""),
            totalSpeedText = json.optString("total_speed_text", "")
        )
    }
}

internal data class APIPriorityRequest(
    val delta: Int
) {
    companion object {
        fun fromJson(json: JSONObject): APIPriorityRequest = APIPriorityRequest(
            delta = json.optInt("delta", 0)
        )
    }
}

internal data class APIProbeRequest(
    val url: String
) {
    companion object {
        fun fromJson(json: JSONObject): APIProbeRequest = APIProbeRequest(
            url = json.optString("url", "")
        )
    }
}

internal data class APIRetryAllResponse(
    val retried: Int
) {
    companion object {
        fun fromJson(json: JSONObject): APIRetryAllResponse = APIRetryAllResponse(
            retried = json.optInt("retried", 0)
        )
    }
}

internal data class APISpeedLimitRequest(
    val bytesPerSec: Long
) {
    companion object {
        fun fromJson(json: JSONObject): APISpeedLimitRequest = APISpeedLimitRequest(
            bytesPerSec = json.optLong("bytes_per_sec", 0L)
        )
    }
}

internal data class APIYtDlpUpdateResponse(
    val message: String,
    val updated: Boolean,
    val version: String
) {
    companion object {
        fun fromJson(json: JSONObject): APIYtDlpUpdateResponse = APIYtDlpUpdateResponse(
            message = json.optString("message", ""),
            updated = json.optBoolean("updated", false),
            version = json.optString("version", "")
        )
    }
}
