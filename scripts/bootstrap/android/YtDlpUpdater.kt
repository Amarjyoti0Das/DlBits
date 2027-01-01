package dev.amarjyoti.dlbits

import android.content.Context
import com.yausername.youtubedl_android.YoutubeDL
import java.net.HttpURLConnection
import java.net.URL

internal object YtDlpUpdater {
    fun checkUpdate(context: Context, rawChannel: String?): Map<String, Any> {
        val channelName = if (rawChannel?.trim()?.lowercase() == "nightly") "nightly" else "stable"
        AndroidToolInit.ensureInitialized(context)
        val prefs = context.getSharedPreferences(DownloadConstants.PREFS_YOUTUBEDL, Context.MODE_PRIVATE)
        val currentVersion = prefs.getString(DownloadConstants.KEY_YTDLP_VERSION, null).orEmpty().trim()
        val targetUrl = if (channelName == "nightly") {
            DownloadConstants.YTDLP_LATEST_NIGHTLY_URL
        } else {
            DownloadConstants.YTDLP_LATEST_STABLE_URL
        }
        var latestVersion = ""
        try {
            val conn = (URL(targetUrl).openConnection() as HttpURLConnection).apply {
                requestMethod = "HEAD"
                instanceFollowRedirects = false
                connectTimeout = DownloadConstants.YTDLP_CHECK_TIMEOUT_MS
                readTimeout = DownloadConstants.YTDLP_CHECK_TIMEOUT_MS
            }
            try {
                val location = conn.getHeaderField("Location").orEmpty().trim()
                val marker = "/tag/"
                val idx = location.indexOf(marker)
                if (idx >= 0) {
                    latestVersion = location.substring(idx + marker.length).trim()
                }
            } finally {
                conn.disconnect()
            }
        } catch (_: Throwable) {
            latestVersion = ""
        }
        val updateAvailable = latestVersion.isNotEmpty() &&
            AndroidToolInit.isVersionNewer(latestVersion, currentVersion)
        return mapOf(
            "updateAvailable" to updateAvailable,
            "currentVersion" to currentVersion,
            "latestVersion" to latestVersion,
            "channel" to channelName,
        )
    }

    fun performUpdate(context: Context, rawChannel: String?): Map<String, String> {
        val channelName = rawChannel ?: "stable"
        AndroidToolInit.ensureInitializedOrThrow(context)
        val channel = if (channelName == "nightly") {
            YoutubeDL.UpdateChannel.NIGHTLY
        } else {
            YoutubeDL.UpdateChannel.STABLE
        }
        val prefs = context.getSharedPreferences(DownloadConstants.PREFS_YOUTUBEDL, Context.MODE_PRIVATE)
        val prevVersion = prefs.getString(DownloadConstants.KEY_YTDLP_VERSION, null)
        val status = YoutubeDL.getInstance().updateYoutubeDL(context, channel)
        if (status == null && prevVersion != null) {
            prefs.edit().putString(DownloadConstants.KEY_YTDLP_VERSION, prevVersion).apply()
        }
        val name = status?.name ?: "DONE"
        val updatedVersion = prefs.getString(DownloadConstants.KEY_YTDLP_VERSION, null).orEmpty()
        return mapOf("status" to name, "version" to updatedVersion)
    }
}
