package dev.amarjyoti.dlbits

import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Context
import android.content.Intent
import android.os.Build
import android.util.Log
import java.io.File
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLEncoder
import org.json.JSONObject

object DownloadServerSupport {
    fun buildServerEnv(payload: Map<String, String>): Map<String, String> {
        val env = HashMap<String, String>()
        val files = payload["filesDir"].orEmpty()
        if (files.isNotEmpty()) {
            env["HOME"] = files
            env[DownloadConstants.ENV_XDG_CONFIG_HOME] = files
            env[DownloadConstants.ENV_XDG_DATA_HOME] = files
        }
        payload["cacheDir"]?.takeIf { it.isNotEmpty() }?.let { env["TMPDIR"] = it }
        payload["pythonBin"]?.takeIf { it.isNotEmpty() }?.let {
            env[DownloadConstants.ENV_PYTHON_BIN] = it
            env["PYTHONUNBUFFERED"] = "1"
        }
        payload["ytdlpScript"]?.takeIf { it.isNotEmpty() }?.let { env[DownloadConstants.ENV_YTDLP_SCRIPT] = it }
        payload["ffmpegBin"]?.takeIf { it.isNotEmpty() }?.let { env[DownloadConstants.ENV_FFMPEG_BIN] = it }
        payload["aria2Bin"]?.takeIf { it.isNotEmpty() }?.let { env[DownloadConstants.ENV_ARIA2_BIN] = it }
        payload["qjsBin"]?.takeIf { it.isNotEmpty() }?.let { env[DownloadConstants.ENV_QJS_BIN] = it }
        payload["pythonHome"]?.takeIf { it.isNotEmpty() }?.let { env["PYTHONHOME"] = it }
        payload["ldLibraryPath"]?.takeIf { it.isNotEmpty() }?.let { env["LD_LIBRARY_PATH"] = it }
        payload["sslCertFile"]?.takeIf { it.isNotEmpty() }?.let { env[DownloadConstants.ENV_SSL_CERT_FILE] = it }
        payload["ytdlpError"]?.takeIf { it.isNotEmpty() }?.let { env[DownloadConstants.ENV_YTDLP_ERROR] = it }
        return env
    }

    fun fetchSnapshot(baseUrl: String, token: String): JSONObject? {
        val base = normalizeBaseUrl(baseUrl)
        if (base.isEmpty()) {
            return null
        }
        val url = URL("$base${DownloadConstants.API_PREFIX}/snapshot")
        val conn = (url.openConnection() as HttpURLConnection).apply {
            requestMethod = "GET"
            connectTimeout = DownloadConstants.ACTION_TIMEOUT_MS
            readTimeout = DownloadConstants.ACTION_TIMEOUT_MS
            if (token.isNotEmpty()) {
                setRequestProperty(
                    DownloadConstants.HEADER_AUTHORIZATION,
                    "${DownloadConstants.AUTH_SCHEME_BEARER} $token",
                )
            }
        }
        val body = try {
            val code = conn.responseCode
            if (code != HttpURLConnection.HTTP_OK) {
                return null
            }
            conn.inputStream.bufferedReader().use { it.readText() }
        } finally {
            conn.disconnect()
        }
        return JSONObject(body)
    }

    fun sendDownloadAction(baseUrl: String, token: String, id: String, action: String) {
        val base = normalizeBaseUrl(baseUrl)
        val encodedId = URLEncoder.encode(id, "UTF-8").replace("+", "%20")
        val url = URL("$base${DownloadConstants.API_PREFIX}/downloads/$encodedId/$action")
        val conn = (url.openConnection() as HttpURLConnection).apply {
            requestMethod = "POST"
            connectTimeout = DownloadConstants.ACTION_TIMEOUT_MS
            readTimeout = DownloadConstants.ACTION_TIMEOUT_MS
            if (token.isNotEmpty()) {
                setRequestProperty(
                    DownloadConstants.HEADER_AUTHORIZATION,
                    "${DownloadConstants.AUTH_SCHEME_BEARER} $token",
                )
            }
        }
        try {
            val code = conn.responseCode
            val stream = if (code in 200..299) conn.inputStream else conn.errorStream
            stream?.use { it.readBytes() }
            if (code !in 200..299) {
                Log.w(DownloadConstants.APP_NAME, "sendDownloadAction $action failed for $id: HTTP $code")
            }
        } finally {
            conn.disconnect()
        }
    }

    fun loadSavedActiveJobIds(filesDir: File, markerName: String): List<String> {
        return try {
            val f = File(filesDir, markerName)
            if (!f.exists()) {
                emptyList()
            } else {
                f.readText()
                    .lineSequence()
                    .map { it.trim() }
                    .filter { it.isNotEmpty() }
                    .toList()
            }
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "loadSavedActiveJobIds failed", e)
            emptyList()
        }
    }

    fun saveMarkerFile(filesDir: File, markerName: String, content: String) {
        try {
            File(filesDir, markerName).writeText(content.trim())
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "saveMarkerFile($markerName) failed", e)
        }
    }

    fun deleteMarkerFile(filesDir: File, markerName: String) {
        try {
            val f = File(filesDir, markerName)
            if (f.exists()) {
                f.delete()
            }
        } catch (_: Throwable) {
        }
    }

    fun startServiceCompat(context: Context, intent: Intent) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            context.startForegroundService(intent)
        } else {
            context.startService(intent)
        }
    }

    fun ensureNotificationChannel(context: Context, channelId: String) {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) {
            return
        }
        val manager = context.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        if (manager.getNotificationChannel(channelId) != null) {
            return
        }
        val channel = NotificationChannel(
            channelId,
            "Active downloads",
            NotificationManager.IMPORTANCE_LOW,
        )
        channel.setShowBadge(false)
        channel.description = "Keeps downloads running reliably on background-restricted devices"
        manager.createNotificationChannel(channel)
    }
}
