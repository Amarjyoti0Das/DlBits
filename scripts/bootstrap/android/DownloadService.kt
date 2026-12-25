package dev.amarjyoti.dlbits

import android.app.AlarmManager
import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.SharedPreferences
import android.content.pm.ServiceInfo
import android.net.wifi.WifiManager
import android.os.Build
import android.os.Environment
import android.os.IBinder
import android.os.PowerManager
import android.os.SystemClock
import android.util.Log
import com.yausername.aria2c.Aria2c
import com.yausername.ffmpeg.FFmpeg
import com.yausername.youtubedl_android.YoutubeDL
import java.io.File
import java.net.HttpURLConnection
import java.net.URL
import java.net.URLEncoder
import java.util.concurrent.Executors
import java.util.concurrent.ScheduledExecutorService
import java.util.concurrent.TimeUnit
import java.util.concurrent.TimeoutException
import kotlin.math.roundToInt
import org.json.JSONObject

class DownloadService : Service() {
    private var wakeLock: PowerManager.WakeLock? = null
    private var wifiLock: WifiManager.WifiLock? = null
    private var poller: ScheduledExecutorService? = null
    private var actionExecutor: ScheduledExecutorService? = null
    private var serverExecutor: ScheduledExecutorService? = null
    private var pollerUrl: String = ""
    private var consecutiveFailures: Int = 0
    private var startedForeground = false
    @Volatile
    private var lastTitle: String = "DlBits"
    @Volatile
    private var lastText: String = "Ready"
    @Volatile
    private var lastSubText: String = ""
    @Volatile
    private var lastBigText: String = ""
    @Volatile
    private var lastActiveCount: Int = 0
    @Volatile
    private var lastProgress: Int = -1
    @Volatile
    private var lastPrimaryId: String = ""
    @Volatile
    private var lastPrimaryStatus: String = ""
    @Volatile
    private var serverUrl: String = ""
    @Volatile
    private var serverToken: String = ""
    @Volatile
    private var serverConfigPath: String = ""
    @Volatile
    private var serverDownloadDir: String = ""
    @Volatile
    private var serverRpcUrl: String = ""
    @Volatile
    private var serverRpcSecret: String = ""
    @Volatile
    private var serverProcess: Process? = null
    @Volatile
    private var restartAttempts: Int = 0
    @Volatile
    private var lastRestartAttemptAt: Long = 0L
    private val serverLock = Any()
    @Volatile
    private var restartingServer: Boolean = false
    @Volatile
    private var toolsInitialized: Boolean = false
    @Volatile
    private var userRequestedQuit: Boolean = false
    @Volatile
    private var hasActiveJobs: Boolean = false

    private fun prefs(): SharedPreferences =
        getSharedPreferences(prefsName, Context.MODE_PRIVATE)

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onCreate() {
        super.onCreate()
        ensureChannel()
        loadPersistedState()
    }

    private fun acquireLocks() {
        try {
            if (wakeLock == null) {
                val pm = getSystemService(Context.POWER_SERVICE) as PowerManager
                wakeLock = pm.newWakeLock(PowerManager.PARTIAL_WAKE_LOCK, "DlBits::DownloadWakeLock").apply {
                    setReferenceCounted(false)
                }
            }
            wakeLock?.let { if (!it.isHeld) it.acquire(4 * 60 * 60 * 1000L) }
        } catch (e: Throwable) {
            Log.w("DlBits", "WakeLock unavailable", e)
        }
        try {
            if (wifiLock == null) {
                val wm = applicationContext.getSystemService(Context.WIFI_SERVICE) as WifiManager
                val mode = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                    WifiManager.WIFI_MODE_FULL_LOW_LATENCY
                } else {
                    @Suppress("DEPRECATION")
                    WifiManager.WIFI_MODE_FULL_HIGH_PERF
                }
                wifiLock = wm.createWifiLock(mode, "DlBits::DownloadWifiLock").apply {
                    setReferenceCounted(false)
                }
            }
            wifiLock?.let { if (!it.isHeld) it.acquire() }
        } catch (e: Throwable) {
            Log.w("DlBits", "WifiLock unavailable", e)
        }
    }

    private fun releaseLocks() {
        try {
            wakeLock?.let { if (it.isHeld) it.release() }
        } catch (_: Throwable) {
        }
        wakeLock = null
        try {
            wifiLock?.let { if (it.isHeld) it.release() }
        } catch (_: Throwable) {
        }
        wifiLock = null
    }

    private fun loadPersistedState() {
        try {
            val p = prefs()
            p.getString(keyTitle, null)?.takeIf { it.isNotBlank() }?.let { lastTitle = it }
            p.getString(keyText, null)?.takeIf { it.isNotBlank() }?.let { lastText = it }
            lastProgress = p.getInt(keyProgress, -1)
            serverUrl = p.getString(keyServerUrl, "")?.trim() ?: ""
            serverToken = p.getString(keyServerToken, "") ?: ""
            serverConfigPath = p.getString(keyConfigPath, "")?.trim() ?: ""
            serverDownloadDir = p.getString(keyDownloadDir, "")?.trim() ?: ""
            serverRpcUrl = p.getString(keyRpcUrl, "")?.trim() ?: ""
            serverRpcSecret = p.getString(keyRpcSecret, "") ?: ""
        } catch (e: Throwable) {
            Log.w("DlBits", "loadPersistedState failed", e)
        }
    }

    private fun savePersistedState() {
        try {
            prefs().edit()
                .putString(keyTitle, lastTitle)
                .putString(keyText, lastText)
                .putInt(keyProgress, lastProgress)
                .putString(keyServerUrl, serverUrl)
                .putString(keyServerToken, serverToken)
                .putString(keyConfigPath, serverConfigPath)
                .putString(keyDownloadDir, serverDownloadDir)
                .putString(keyRpcUrl, serverRpcUrl)
                .putString(keyRpcSecret, serverRpcSecret)
                .apply()
        } catch (e: Throwable) {
            Log.w("DlBits", "savePersistedState failed", e)
        }
    }

    private fun ensureForegroundStarted() {
        val notification = buildNotification(lastTitle, lastText, lastProgress)
        if (!startedForeground) {
            try {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                    startForeground(notificationId, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC)
                } else {
                    startForeground(notificationId, notification)
                }
                startedForeground = true
            } catch (e: Throwable) {
                Log.e("DlBits", "startForeground failed", e)
            }
        } else {
            notifyUpdate(notification)
        }
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val action = intent?.action
        if (action == actionQuit) {
            userRequestedQuit = true
            stopSelfCleanly(clearActiveJobs = true, scheduleRestart = false)
            quitListener?.invoke()
            return START_NOT_STICKY
        }
        userRequestedQuit = false
        if (action == actionRepost) {
            if (startedForeground) {
                notifyUpdate(buildNotification(lastTitle, lastText, lastProgress))
                ensurePollerRunning()
            }
            return START_STICKY
        }
        if (action == actionPause || action == actionResume || action == actionCancel) {
            val targetId = intent.getStringExtra(extraDownloadId) ?: lastPrimaryId
            val endpoint = when (action) {
                actionPause -> "pause"
                actionResume -> "resume"
                else -> "cancel"
            }
            if (targetId.isNotEmpty() && serverUrl.isNotEmpty()) {
                val exec = synchronized(this) {
                    actionExecutor ?: Executors.newSingleThreadScheduledExecutor().also { actionExecutor = it }
                }
                exec.execute {
                    try {
                        sendDownloadAction(targetId, endpoint)
                        pollSnapshotOnce()
                    } catch (e: Throwable) {
                        Log.w("DlBits", "notification action $endpoint failed", e)
                    }
                }
            }
            return START_STICKY
        }
        if (action == actionStartLocalServer) {
            intent.getStringExtra(extraConfigPath)?.trim()?.let { serverConfigPath = it }
            intent.getStringExtra(extraDownloadDir)?.trim()?.let { serverDownloadDir = it }
            intent.getStringExtra(extraRpcUrl)?.trim()?.let { serverRpcUrl = it }
            intent.getStringExtra(extraRpcSecret)?.let { serverRpcSecret = it }
            savePersistedState()
            ensureForegroundStarted()
            cancelRestartAlarm()
            val exec = synchronized(this) {
                serverExecutor ?: Executors.newSingleThreadScheduledExecutor().also { serverExecutor = it }
            }
            exec.execute {
                val url = ensureLocalServerRunning(forceStart = true)
                if (!url.isNullOrBlank()) {
                    ensurePollerRunning()
                }
            }
            return START_STICKY
        }

        intent?.getStringExtra("title")?.takeIf { it.isNotBlank() }?.let { lastTitle = it }
        intent?.getStringExtra("text")?.takeIf { it.isNotBlank() }?.let { lastText = it }
        if (intent != null && intent.hasExtra("progress")) {
            lastProgress = intent.getIntExtra("progress", -1)
        }
        intent?.getStringExtra("serverUrl")?.trim()?.takeIf { it.isNotEmpty() }?.let {
            if (it != serverUrl) {
                serverUrl = it
                consecutiveFailures = 0
                restartAttempts = 0
            }
        }
        if (intent != null && intent.hasExtra("serverToken")) {
            serverToken = intent.getStringExtra("serverToken") ?: ""
        }
        savePersistedState()

        ensureForegroundStarted()
        cancelRestartAlarm()
        if (hasActiveJobs) {
            acquireLocks()
        } else {
            releaseLocks()
        }
        ensurePollerRunning()
        return START_STICKY
    }

    private fun notifyUpdate(notification: Notification) {
        try {
            val manager = getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
            manager.notify(notificationId, notification)
        } catch (e: Throwable) {
            Log.w("DlBits", "notify failed", e)
        }
    }

    private fun normalizedBaseUrl(raw: String): String {
        var value = raw.trim().trimEnd('/')
        if (value.endsWith("/api/v1")) {
            value = value.removeSuffix("/api/v1")
        }
        return value
    }

    private fun ensurePollerRunning() {
        val normalized = normalizedBaseUrl(serverUrl)
        if (normalized.isEmpty()) {
            return
        }
        val existing = poller
        if (existing != null && !existing.isShutdown && !existing.isTerminated && pollerUrl == normalized) {
            return
        }
        stopPoller()
        pollerUrl = normalized
        consecutiveFailures = 0
        val exec = Executors.newSingleThreadScheduledExecutor()
        poller = exec
        exec.scheduleWithFixedDelay({
            try {
                pollSnapshotOnce()
                consecutiveFailures = 0
            } catch (e: Throwable) {
                consecutiveFailures++
                Log.w("DlBits", "snapshot poll failed ($consecutiveFailures)", e)
                if (consecutiveFailures >= serverRestartThreshold &&
                    isLoopbackServerUrl(serverUrl)
                ) {
                    val restarted = ensureLocalServerRunning(forceStart = true) != null
                    if (restarted) {
                        consecutiveFailures = 0
                        return@scheduleWithFixedDelay
                    }
                }
                if (consecutiveFailures >= 5 && !restartingServer) {
                    val pausedText = "Paused · tap to resume"
                    if (lastText != pausedText) {
                        lastText = pausedText
                        savePersistedState()
                        notifyUpdate(buildNotification(lastTitle, lastText, lastProgress))
                    }
                }
            }
        }, 0, 1, TimeUnit.SECONDS)
    }

    private fun pollSnapshotOnce() {
        val base = normalizedBaseUrl(serverUrl)
        if (base.isEmpty()) {
            return
        }
        val url = URL("$base/api/v1/snapshot")
        val conn = (url.openConnection() as HttpURLConnection).apply {
            requestMethod = "GET"
            connectTimeout = 2000
            readTimeout = 2000
            if (serverToken.isNotEmpty()) {
                setRequestProperty("Authorization", "Bearer $serverToken")
            }
        }
        val body: String
        try {
            val code = conn.responseCode
            if (code != HttpURLConnection.HTTP_OK) {
                throw IllegalStateException("snapshot HTTP $code")
            }
            body = conn.inputStream.bufferedReader().use { it.readText() }
        } finally {
            conn.disconnect()
        }

        val root = JSONObject(body)
        val stats = root.optJSONObject("stats") ?: return
        val runningCount = stats.optInt("active_count", 0)
        val queuedCount = stats.optInt("queued_count", 0)
        val activeCount = runningCount + queuedCount
        val totalSpeed = stats.optLong("download_speed", 0L)
        val downloads = root.optJSONArray("downloads")
        var primary: JSONObject? = null
        var pausedPrimary: JSONObject? = null
        var pausedCount = 0
        if (downloads != null) {
            for (i in 0 until downloads.length()) {
                val item = downloads.optJSONObject(i) ?: continue
                val status = item.optString("status")
                if (status == "active" || status == "probing") {
                    if (primary == null || primary.optString("status") == "queued") {
                        primary = item
                    }
                } else if (status == "queued") {
                    if (primary == null) {
                        primary = item
                    }
                } else if (status == "paused") {
                    pausedCount++
                    if (pausedPrimary == null) {
                        pausedPrimary = item
                    }
                }
            }
        }
        if (activeCount <= 0) {
            hasActiveJobs = false
            releaseLocks()
            if (pausedPrimary != null) {
                val rawTitle = pausedPrimary.optString("title").ifBlank { pausedPrimary.optString("source") }.ifBlank { "DlBits" }
                val completedBytes = pausedPrimary.optLong("completed_bytes", 0L)
                val totalBytes = pausedPrimary.optLong("total_bytes", 0L)
                val rawProgress = pausedPrimary.optDouble("progress", 0.0)
                val progress = if (totalBytes > 0 || rawProgress > 0.0) {
                    rawProgress.coerceIn(0.0, 100.0).roundToInt()
                } else {
                    -1
                }
                val subText = if (pausedCount > 1) "$pausedCount paused" else "Paused"
                val parts = mutableListOf<String>()
                if (progress >= 0) {
                    parts.add("$progress%")
                }
                if (totalBytes > 0) {
                    parts.add("${formatBytes(completedBytes)} / ${formatBytes(totalBytes)}")
                } else if (completedBytes > 0) {
                    parts.add(formatBytes(completedBytes))
                }
                val text = if (parts.isNotEmpty()) parts.joinToString(" · ") else "Tap Resume to continue"
                val bigLines = mutableListOf(text)
                if (pausedCount > 1) {
                    bigLines.add("+${pausedCount - 1} more paused")
                }
                val bigText = bigLines.joinToString("\n")
                val primaryId = pausedPrimary.optString("id")
                val status = "paused"
                if (rawTitle == lastTitle && text == lastText && subText == lastSubText && bigText == lastBigText &&
                    progress == lastProgress && primaryId == lastPrimaryId && status == lastPrimaryStatus && lastActiveCount == 0
                ) {
                    return
                }
                lastTitle = rawTitle
                lastText = text
                lastSubText = subText
                lastBigText = bigText
                lastActiveCount = 0
                lastProgress = progress
                lastPrimaryId = primaryId
                lastPrimaryStatus = status
                savePersistedState()
                notifyUpdate(buildNotification(rawTitle, text, progress))
                return
            }
            val idleTitle = "DlBits"
            val idleText = "Ready"
            if (lastTitle != idleTitle || lastText != idleText || lastSubText.isNotEmpty() || lastBigText.isNotEmpty() ||
                lastActiveCount != 0 || lastProgress != -1 || lastPrimaryId.isNotEmpty() || lastPrimaryStatus.isNotEmpty()
            ) {
                lastTitle = idleTitle
                lastText = idleText
                lastSubText = ""
                lastBigText = ""
                lastActiveCount = 0
                lastProgress = -1
                lastPrimaryId = ""
                lastPrimaryStatus = ""
                savePersistedState()
                notifyUpdate(buildNotification(idleTitle, idleText, -1))
            }
            return
        }
        hasActiveJobs = true
        acquireLocks()
        val title = if (primary != null) {
            primary.optString("title").ifBlank { primary.optString("source") }.ifBlank { "DlBits" }
        } else {
            "$activeCount downloads running"
        }
        val isMerging = primary?.optBoolean("is_merging", false) ?: false
        val hasMergeProgress = primary != null && primary.has("merge_progress") && !primary.isNull("merge_progress")
        val mergeProgress = if (hasMergeProgress) {
            primary!!.optDouble("merge_progress", 0.0).coerceIn(0.0, 100.0).roundToInt()
        } else {
            -1
        }
        val rawProgress = primary?.optDouble("progress", 0.0) ?: 0.0
        val completedBytes = primary?.optLong("completed_bytes", 0L) ?: 0L
        val totalBytes = primary?.optLong("total_bytes", 0L) ?: 0L
        val progress = when {
            isMerging && mergeProgress >= 0 -> mergeProgress
            isMerging -> -1
            primary != null && (totalBytes > 0 || rawProgress > 0.0) -> rawProgress.coerceIn(0.0, 100.0).roundToInt()
            else -> -1
        }
        val speed = primary?.optLong("download_speed", 0L) ?: 0L
        val displaySpeed = if (activeCount > 1 && totalSpeed > speed) totalSpeed else speed
        val etaNanos = primary?.optLong("eta", 0L) ?: 0L
        val status = primary?.optString("status") ?: ""
        val subParts = mutableListOf<String>()
        if (isMerging) {
            subParts.add("Merging")
        } else if (runningCount > 0) {
            subParts.add("$runningCount active")
        }
        if (queuedCount > 0) {
            subParts.add("$queuedCount queued")
        }
        val subText = subParts.joinToString(" · ")
        val parts = mutableListOf<String>()
        if (isMerging) {
            parts.add(if (mergeProgress >= 0) "Merging audio & video · $mergeProgress%" else "Merging audio & video…")
        } else {
            if (progress >= 0) {
                parts.add("$progress%")
            } else if (status == "queued") {
                parts.add("Queued")
            } else if (status == "probing") {
                parts.add("Preparing…")
            } else {
                parts.add("Starting…")
            }
            if (displaySpeed > 0) {
                parts.add(formatSpeed(displaySpeed))
            }
            if (etaNanos > 0 && (status == "active" || status == "probing")) {
                parts.add("ETA ${formatEta(etaNanos)}")
            }
        }
        val text = parts.joinToString(" · ")
        val bigLines = mutableListOf(text)
        if (!isMerging && totalBytes > 0) {
            bigLines.add("${formatBytes(completedBytes)} / ${formatBytes(totalBytes)}")
        } else if (!isMerging && completedBytes > 0) {
            bigLines.add("${formatBytes(completedBytes)} downloaded")
        }
        if (activeCount > 1) {
            bigLines.add("+${activeCount - 1} more download${if (activeCount - 1 == 1) "" else "s"}")
        }
        val bigText = bigLines.joinToString("\n")
        val primaryId = primary?.optString("id") ?: ""

        if (title == lastTitle && text == lastText && subText == lastSubText && bigText == lastBigText &&
            progress == lastProgress && primaryId == lastPrimaryId && status == lastPrimaryStatus &&
            activeCount == lastActiveCount
        ) {
            return
        }
        lastTitle = title
        lastText = text
        lastSubText = subText
        lastBigText = bigText
        lastActiveCount = activeCount
        lastProgress = progress
        lastPrimaryId = primaryId
        lastPrimaryStatus = status
        savePersistedState()
        notifyUpdate(buildNotification(title, text, progress))
    }

    private fun sendDownloadAction(id: String, action: String) {
        val base = normalizedBaseUrl(serverUrl)
        val encodedId = URLEncoder.encode(id, "UTF-8").replace("+", "%20")
        val url = URL("$base/api/v1/downloads/$encodedId/$action")
        val conn = (url.openConnection() as HttpURLConnection).apply {
            requestMethod = "POST"
            connectTimeout = 2000
            readTimeout = 2000
            if (serverToken.isNotEmpty()) {
                setRequestProperty("Authorization", "Bearer $serverToken")
            }
        }
        try {
            val code = conn.responseCode
            val stream = if (code in 200..299) conn.inputStream else conn.errorStream
            stream?.use { it.readBytes() }
            if (code !in 200..299) {
                Log.w("DlBits", "sendDownloadAction $action failed for $id: HTTP $code")
            }
        } finally {
            conn.disconnect()
        }
    }

    private fun formatBytes(bytes: Long): String {
        if (bytes <= 0L) {
            return "0 B"
        }
        val units = arrayOf("B", "KiB", "MiB", "GiB", "TiB")
        var v = bytes.toDouble()
        var idx = 0
        while (v >= 1024.0 && idx < units.lastIndex) {
            v /= 1024.0
            idx++
        }
        return if (idx == 0) "$bytes ${units[idx]}" else String.format("%.1f %s", v, units[idx])
    }

    private fun formatSpeed(bytesPerSec: Long): String {
        return "${formatBytes(bytesPerSec)}/s"
    }

    private fun formatEta(nanos: Long): String {
        val totalSec = (nanos / 1_000_000_000L).coerceAtLeast(1L)
        val h = totalSec / 3600L
        val m = (totalSec % 3600L) / 60L
        val s = totalSec % 60L
        return when {
            h > 0 -> "${h}h${m.toString().padStart(2, '0')}m"
            m > 0 -> "${m}m${s.toString().padStart(2, '0')}s"
            else -> "${s}s"
        }
    }

    private fun buildKeepAliveIntent(): Intent {
        return Intent(applicationContext, DownloadService::class.java).apply {
            putExtra("title", lastTitle)
            putExtra("text", lastText)
            putExtra("progress", lastProgress)
            putExtra("serverUrl", serverUrl)
            putExtra("serverToken", serverToken)
            putExtra("serverConfigPath", serverConfigPath)
            putExtra("serverDownloadDir", serverDownloadDir)
            putExtra("serverRpcUrl", serverRpcUrl)
            putExtra("serverRpcSecret", serverRpcSecret)
        }
    }

    private fun restartPendingIntent(): PendingIntent {
        val flags = PendingIntent.FLAG_UPDATE_CURRENT or
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) PendingIntent.FLAG_IMMUTABLE else 0
        val intent = buildKeepAliveIntent()
        return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            PendingIntent.getForegroundService(applicationContext, restartRequestCode, intent, flags)
        } else {
            PendingIntent.getService(applicationContext, restartRequestCode, intent, flags)
        }
    }

    private fun cancelRestartAlarm() {
        try {
            val am = getSystemService(Context.ALARM_SERVICE) as AlarmManager
            am.cancel(restartPendingIntent())
        } catch (_: Throwable) {
        }
    }

    private fun scheduleRestartAlarm() {
        try {
            val am = getSystemService(Context.ALARM_SERVICE) as AlarmManager
            val triggerAt = SystemClock.elapsedRealtime() + 1000L
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
                am.setAndAllowWhileIdle(AlarmManager.ELAPSED_REALTIME_WAKEUP, triggerAt, restartPendingIntent())
            } else {
                am.set(AlarmManager.ELAPSED_REALTIME_WAKEUP, triggerAt, restartPendingIntent())
            }
        } catch (e: Throwable) {
            Log.w("DlBits", "scheduleRestartAlarm failed", e)
        }
    }

    private fun isLoopbackServerUrl(raw: String): Boolean {
        val normalized = normalizedBaseUrl(raw)
        if (normalized.isEmpty()) {
            return false
        }
        return try {
            val host = URL(normalized).host.lowercase()
            host == "127.0.0.1" || host == "localhost" || host == "::1" || host == "[::1]"
        } catch (_: Throwable) {
            false
        }
    }

    private fun loadSavedActiveJobIds(): List<String> {
        return try {
            val f = File(filesDir, activeJobIdsFile)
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
            Log.w("DlBits", "loadSavedActiveJobIds failed", e)
            emptyList()
        }
    }

    private fun saveLocalServerUrlFile(url: String) {
        try {
            File(filesDir, localServerUrlFile).writeText(url.trim())
        } catch (e: Throwable) {
            Log.w("DlBits", "saveLocalServerUrlFile failed", e)
        }
    }

    private fun clearSavedActiveJobIds() {
        try {
            val f = File(filesDir, activeJobIdsFile)
            if (f.exists()) {
                f.delete()
            }
        } catch (e: Throwable) {
            Log.w("DlBits", "clearSavedActiveJobIds failed", e)
        }
    }

    private fun clearLocalServerUrlFile() {
        try {
            val f = File(filesDir, localServerUrlFile)
            if (f.exists()) {
                f.delete()
            }
        } catch (_: Throwable) {
        }
    }

    private fun initEmbeddedTools(): String? {
        if (toolsInitialized) {
            return null
        }
        var ytdlpErr: String? = null
        var ytOK = false
        try {
            YoutubeDL.getInstance().init(applicationContext)
            ytOK = true
        } catch (e: Throwable) {
            ytdlpErr = "YoutubeDL init: ${e.message ?: e.javaClass.simpleName}"
            Log.e("DlBits", ytdlpErr, e)
        }
        try {
            FFmpeg.getInstance().init(applicationContext)
        } catch (e: Throwable) {
            Log.e("DlBits", "FFmpeg init failed", e)
        }
        try {
            Aria2c.getInstance().init(applicationContext)
        } catch (e: Throwable) {
            Log.e("DlBits", "Aria2c init failed", e)
        }
        toolsInitialized = ytOK
        return ytdlpErr
    }

    private fun buildServerEnv(payload: Map<String, String>): Map<String, String> {
        val env = HashMap<String, String>()
        val files = payload["filesDir"].orEmpty()
        if (files.isNotEmpty()) {
            env["HOME"] = files
            env["XDG_CONFIG_HOME"] = files
            env["XDG_DATA_HOME"] = files
        }
        payload["cacheDir"]?.takeIf { it.isNotEmpty() }?.let { env["TMPDIR"] = it }
        payload["pythonBin"]?.takeIf { it.isNotEmpty() }?.let { env["DLBITS_PYTHON_BIN"] = it }
        payload["ytdlpScript"]?.takeIf { it.isNotEmpty() }?.let { env["DLBITS_YTDLP_SCRIPT"] = it }
        payload["ffmpegBin"]?.takeIf { it.isNotEmpty() }?.let { env["DLBITS_FFMPEG_BIN"] = it }
        payload["aria2Bin"]?.takeIf { it.isNotEmpty() }?.let { env["DLBITS_ARIA2_BIN"] = it }
        payload["pythonHome"]?.takeIf { it.isNotEmpty() }?.let { env["PYTHONHOME"] = it }
        payload["ldLibraryPath"]?.takeIf { it.isNotEmpty() }?.let { env["LD_LIBRARY_PATH"] = it }
        payload["sslCertFile"]?.takeIf { it.isNotEmpty() }?.let { env["SSL_CERT_FILE"] = it }
        payload["ytdlpError"]?.takeIf { it.isNotEmpty() }?.let { env["DLBITS_YTDLP_ERROR"] = it }
        return env
    }

    private fun ensureLocalServerRunning(forceStart: Boolean = false): String? {
        val current = serverProcess
        if (current != null && current.isAlive && serverUrl.isNotBlank()) {
            activeServerUrl = serverUrl
            return serverUrl
        }
        val now = SystemClock.elapsedRealtime()
        val shouldWait: Boolean
        synchronized(serverLock) {
            val alive = serverProcess
            if (alive != null && alive.isAlive && serverUrl.isNotBlank()) {
                activeServerUrl = serverUrl
                return serverUrl
            }
            if (restartingServer) {
                shouldWait = true
            } else {
                if (!forceStart &&
                    (restartAttempts >= maxServerRestarts ||
                        (lastRestartAttemptAt > 0L && now - lastRestartAttemptAt < serverRestartCooldownMs))
                ) {
                    return null
                }
                restartingServer = true
                activeServerUrl = ""
                lastRestartAttemptAt = now
                restartAttempts++
                shouldWait = false
            }
        }
        if (shouldWait) {
            return awaitLocalServerUrl(serverBannerTimeoutMs + 5_000L)
        }
        val savedIds = loadSavedActiveJobIds()
        val readerExec = Executors.newSingleThreadExecutor()
        var started: Process? = null
        return try {
            val ytdlpErr = initEmbeddedTools()
            val payload = resolveRuntimePayload(applicationContext, ytdlpErr)
            val executable = payload["executable"].orEmpty()
            val files = payload["filesDir"].orEmpty()
            val downloadDir = serverDownloadDir.ifBlank { payload["downloadDir"].orEmpty() }
            val defaultConfigFile = File(files, "dlbits/config.json")
            val legacyConfigFile = File(files, "config.json")
            if (!defaultConfigFile.exists() && legacyConfigFile.exists()) {
                defaultConfigFile.parentFile?.mkdirs()
                legacyConfigFile.copyTo(defaultConfigFile, overwrite = false)
            }
            val configPath = serverConfigPath.ifBlank { defaultConfigFile.absolutePath }
            if (executable.isEmpty() || files.isEmpty()) {
                return null
            }
            val cmd = mutableListOf(
                executable,
                "serve",
                "--host",
                "127.0.0.1",
                "--port",
                "0",
                "--config",
                configPath,
            )
            if (downloadDir.isNotEmpty()) {
                cmd.add("--dir")
                cmd.add(downloadDir)
            }
            if (serverRpcUrl.isNotEmpty()) {
                cmd.add("--rpc-url")
                cmd.add(serverRpcUrl)
            }
            if (serverRpcSecret.isNotEmpty()) {
                cmd.add("--rpc-secret")
                cmd.add(serverRpcSecret)
            }
            val builder = ProcessBuilder(cmd)
            builder.environment().putAll(buildServerEnv(payload))
            started = builder.start()
            val proc = started
            Thread({
                try {
                    proc.errorStream.bufferedReader().use { r ->
                        while (r.readLine() != null) {
                        }
                    }
                } catch (_: Throwable) {
                }
            }, "dlbits-stderr").apply { isDaemon = true }.start()

            val urlFuture = readerExec.submit<String?> {
                val regex = Regex("""http://\S+""")
                proc.inputStream.bufferedReader().useLines { lines ->
                    for (line in lines) {
                        if (line.contains("serving on http://")) {
                            return@submit regex.find(line)?.value
                        }
                    }
                }
                null
            }
            val serveUrl = try {
                urlFuture.get(serverBannerTimeoutMs, TimeUnit.MILLISECONDS)
            } catch (_: TimeoutException) {
                urlFuture.cancel(true)
                null
            }
            if (serveUrl.isNullOrBlank()) {
                proc.destroy()
                return null
            }
            synchronized(serverLock) {
                serverProcess = proc
                serverUrl = serveUrl
                activeServerUrl = serveUrl
            }
            pollerUrl = normalizedBaseUrl(serveUrl)
            savePersistedState()
            saveLocalServerUrlFile(serveUrl)
            if (savedIds.isNotEmpty()) {
                resumeSavedJobs(savedIds)
            }
            restartAttempts = 0
            Log.i("DlBits", "local dlbits server running at $serveUrl")
            serveUrl
        } catch (e: Throwable) {
            started?.destroy()
            Log.w("DlBits", "ensureLocalServerRunning failed", e)
            null
        } finally {
            readerExec.shutdownNow()
            synchronized(serverLock) {
                restartingServer = false
            }
        }
    }

    private fun resumeSavedJobs(savedIds: List<String>) {
        if (savedIds.isEmpty()) {
            return
        }
        val base = normalizedBaseUrl(serverUrl)
        if (base.isEmpty()) {
            return
        }
        try {
            val url = URL("$base/api/v1/snapshot")
            val conn = (url.openConnection() as HttpURLConnection).apply {
                requestMethod = "GET"
                connectTimeout = 2000
                readTimeout = 2000
                if (serverToken.isNotEmpty()) {
                    setRequestProperty("Authorization", "Bearer $serverToken")
                }
            }
            val body = try {
                if (conn.responseCode != HttpURLConnection.HTTP_OK) {
                    return
                }
                conn.inputStream.bufferedReader().use { it.readText() }
            } finally {
                conn.disconnect()
            }
            val downloads = JSONObject(body).optJSONArray("downloads") ?: return
            val statuses = HashMap<String, String>()
            for (i in 0 until downloads.length()) {
                val item = downloads.optJSONObject(i) ?: continue
                val id = item.optString("id")
                if (id.isNotEmpty()) {
                    statuses[id] = item.optString("status")
                }
            }
            for (id in savedIds) {
                when (statuses[id]) {
                    "paused" -> sendDownloadAction(id, "resume")
                    "failed" -> sendDownloadAction(id, "retry")
                }
            }
        } catch (e: Throwable) {
            Log.w("DlBits", "resumeSavedJobs failed", e)
        }
    }

    private fun stopSelfCleanly(clearActiveJobs: Boolean = false, scheduleRestart: Boolean = false) {
        if (!scheduleRestart) {
            cancelRestartAlarm()
        }
        stopPoller()
        releaseLocks()
        if (clearActiveJobs) {
            clearSavedActiveJobIds()
        }
        synchronized(serverLock) {
            serverProcess?.let { proc ->
                try {
                    proc.destroy()
                } catch (_: Throwable) {
                }
                serverProcess = null
                activeServerUrl = ""
                clearLocalServerUrlFile()
            }
        }
        if (scheduleRestart) {
            scheduleRestartAlarm()
        }
        try {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
                stopForeground(STOP_FOREGROUND_REMOVE)
            } else {
                @Suppress("DEPRECATION")
                stopForeground(true)
            }
        } catch (_: Throwable) {
        }
        startedForeground = false
        stopSelf()
    }

    private fun stopPoller() {
        poller?.shutdownNow()
        poller = null
    }

    override fun onTimeout(startId: Int, fgsType: Int) {
        Log.w("DlBits", "foreground service timeout reached; saving state and stopping cleanly")
        savePersistedState()
        stopSelfCleanly(clearActiveJobs = false, scheduleRestart = false)
    }

    override fun onTaskRemoved(rootIntent: Intent?) {
        super.onTaskRemoved(rootIntent)
        if (userRequestedQuit) {
            return
        }
        try {
            val svcIntent = buildKeepAliveIntent()
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                startForegroundService(svcIntent)
            } else {
                startService(svcIntent)
            }
        } catch (e: Throwable) {
            Log.w("DlBits", "onTaskRemoved keep-alive failed", e)
        }
        scheduleRestartAlarm()
    }

    override fun onDestroy() {
        stopPoller()
        synchronized(this) {
            actionExecutor?.shutdownNow()
            actionExecutor = null
            serverExecutor?.shutdownNow()
            serverExecutor = null
        }
        synchronized(serverLock) {
            try {
                serverProcess?.destroy()
            } catch (_: Throwable) {
            }
            serverProcess = null
            activeServerUrl = ""
        }
        releaseLocks()
        super.onDestroy()
    }

    private fun ensureChannel() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.O) {
            return
        }
        val manager = getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
        val existing = manager.getNotificationChannel(channelId)
        if (existing != null) {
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

    private fun buildNotification(title: String, contentText: String, progress: Int): Notification {
        val launchIntent = packageManager.getLaunchIntentForPackage(packageName)
        val pendingIntent = if (launchIntent != null) {
            PendingIntent.getActivity(
                this,
                0,
                launchIntent,
                PendingIntent.FLAG_UPDATE_CURRENT or
                    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) PendingIntent.FLAG_IMMUTABLE else 0,
            )
        } else {
            null
        }
        val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            Notification.Builder(this, channelId)
        } else {
            @Suppress("DEPRECATION")
            Notification.Builder(this)
        }
        val isDownloading = lastPrimaryId.isNotEmpty() &&
            (lastPrimaryStatus == "active" || lastPrimaryStatus == "probing")
        builder.setSmallIcon(R.drawable.ic_stat_dlbits)
            .setColor(0xFFE05A3F.toInt())
            .setContentTitle(title)
            .setContentText(contentText)
            .setShowWhen(false)
            .setCategory(if (isDownloading) Notification.CATEGORY_PROGRESS else Notification.CATEGORY_SERVICE)
            .setOnlyAlertOnce(true)
            .setAutoCancel(false)
            .setOngoing(true)
        if (lastSubText.isNotBlank()) {
            builder.setSubText(lastSubText)
        }
        if (lastActiveCount > 0) {
            builder.setNumber(lastActiveCount)
        }
        if (lastBigText.isNotBlank()) {
            builder.setStyle(Notification.BigTextStyle().bigText(lastBigText))
        }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            builder.setForegroundServiceBehavior(Notification.FOREGROUND_SERVICE_IMMEDIATE)
        }
        val piFlags = PendingIntent.FLAG_UPDATE_CURRENT or
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) PendingIntent.FLAG_IMMUTABLE else 0
        val repostIntent = Intent(this, DownloadService::class.java).apply {
            action = actionRepost
        }
        builder.setDeleteIntent(PendingIntent.getService(this, 12, repostIntent, piFlags))
        if (lastPrimaryId.isNotEmpty()) {
            if (progress >= 0) {
                builder.setProgress(100, progress.coerceIn(0, 100), false)
            } else {
                builder.setProgress(0, 0, true)
            }
        } else {
            builder.setProgress(0, 0, false)
        }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.LOLLIPOP) {
            builder.setVisibility(Notification.VISIBILITY_PUBLIC)
        }
        if (pendingIntent != null) {
            builder.setContentIntent(pendingIntent)
        }
        if (lastPrimaryId.isNotEmpty()) {
            if (lastPrimaryStatus == "active" || lastPrimaryStatus == "probing") {
                val pauseIntent = Intent(this, DownloadService::class.java).apply {
                    action = actionPause
                    putExtra(extraDownloadId, lastPrimaryId)
                }
                val pausePI = PendingIntent.getService(this, 10, pauseIntent, piFlags)
                builder.addAction(android.R.drawable.ic_media_pause, "Pause", pausePI)
            } else if (lastPrimaryStatus == "paused") {
                val resumeIntent = Intent(this, DownloadService::class.java).apply {
                    action = actionResume
                    putExtra(extraDownloadId, lastPrimaryId)
                }
                val resumePI = PendingIntent.getService(this, 14, resumeIntent, piFlags)
                builder.addAction(android.R.drawable.ic_media_play, "Resume", resumePI)
            }
            val cancelIntent = Intent(this, DownloadService::class.java).apply {
                action = actionCancel
                putExtra(extraDownloadId, lastPrimaryId)
            }
            val cancelPI = PendingIntent.getService(this, 11, cancelIntent, piFlags)
            builder.addAction(android.R.drawable.ic_menu_close_clear_cancel, "Cancel", cancelPI)
        }
        val quitIntent = Intent(this, DownloadService::class.java).apply {
            action = actionQuit
        }
        val quitPI = PendingIntent.getService(this, 13, quitIntent, piFlags)
        builder.addAction(android.R.drawable.ic_lock_power_off, "Quit", quitPI)
        return builder.build().also {
            it.flags = it.flags or Notification.FLAG_ONGOING_EVENT or Notification.FLAG_NO_CLEAR
        }
    }

    companion object {
        const val channelId = "dlbits_downloads"
        const val notificationId = 1001
        const val actionStartLocalServer = "dev.amarjyoti.dlbits.ACTION_START_LOCAL_SERVER"
        const val actionQuit = "dev.amarjyoti.dlbits.ACTION_QUIT"
        const val extraConfigPath = "config_path"
        const val extraDownloadDir = "download_dir"
        const val extraRpcUrl = "rpc_url"
        const val extraRpcSecret = "rpc_secret"
        private const val restartRequestCode = 1003
        private const val actionRepost = "dev.amarjyoti.dlbits.ACTION_REPOST"
        private const val actionPause = "dev.amarjyoti.dlbits.ACTION_PAUSE"
        private const val actionResume = "dev.amarjyoti.dlbits.ACTION_RESUME"
        private const val actionCancel = "dev.amarjyoti.dlbits.ACTION_CANCEL"
        private const val extraDownloadId = "download_id"
        private const val prefsName = "dlbits_service"
        private const val keyTitle = "last_title"
        private const val keyText = "last_text"
        private const val keyProgress = "last_progress"
        private const val keyServerUrl = "server_url"
        private const val keyServerToken = "server_token"
        private const val keyConfigPath = "config_path"
        private const val keyDownloadDir = "download_dir"
        private const val keyRpcUrl = "rpc_url"
        private const val keyRpcSecret = "rpc_secret"
        private const val localServerUrlFile = ".local_server_url"
        private const val activeJobIdsFile = ".active_job_ids"
        private const val serverRestartThreshold = 3
        private const val maxServerRestarts = 3
        private const val serverRestartCooldownMs = 5_000L
        private const val serverBannerTimeoutMs = 10_000L

        @Volatile
        var activeServerUrl: String = ""

        @Volatile
        var quitListener: (() -> Unit)? = null

        fun awaitLocalServerUrl(timeoutMs: Long): String? {
            val deadline = SystemClock.elapsedRealtime() + timeoutMs
            while (SystemClock.elapsedRealtime() < deadline) {
                val url = activeServerUrl
                if (url.isNotBlank()) {
                    return url
                }
                try {
                    Thread.sleep(100L)
                } catch (_: InterruptedException) {
                    return null
                }
            }
            return activeServerUrl.takeIf { it.isNotBlank() }
        }

        internal fun resolveRuntimePayload(context: Context, ytdlpErr: String? = null): HashMap<String, String> {
            val publicDownloads = Environment.getExternalStoragePublicDirectory(Environment.DIRECTORY_DOWNLOADS)
            val downloadDir = if (publicDownloads != null && (publicDownloads.exists() || publicDownloads.mkdirs()) && publicDownloads.canWrite()) {
                publicDownloads
            } else {
                context.getExternalFilesDir(Environment.DIRECTORY_DOWNLOADS) ?: context.filesDir
            }
            val nativeLibDir = context.applicationInfo.nativeLibraryDir
            val baseDir = File(context.noBackupFilesDir, "youtubedl-android")
            val pythonUsr = File(baseDir, "packages/python/usr")
            val ffmpegUsr = File(baseDir, "packages/ffmpeg/usr")
            val aria2Usr = File(baseDir, "packages/aria2c/usr")
            val ytdlpScript = File(baseDir, "yt-dlp/yt-dlp")
            val certFile = File(pythonUsr, "etc/tls/cert.pem")
            val ldPaths = listOf(
                nativeLibDir,
                File(pythonUsr, "lib").absolutePath,
                File(ffmpegUsr, "lib").absolutePath,
                File(aria2Usr, "lib").absolutePath,
            ).joinToString(":")
            val payload = HashMap<String, String>()
            payload["executable"] = "$nativeLibDir/libdlbits.so"
            payload["filesDir"] = context.filesDir.absolutePath
            payload["downloadDir"] = downloadDir.absolutePath
            payload["cacheDir"] = context.cacheDir.absolutePath
            val pythonBin = File(nativeLibDir, "libpython.so")
            val ffmpegBin = File(nativeLibDir, "libffmpeg.so")
            if (pythonBin.exists() && ytdlpScript.exists()) {
                payload["pythonBin"] = pythonBin.absolutePath
                payload["ytdlpScript"] = ytdlpScript.absolutePath
                payload["pythonHome"] = pythonUsr.absolutePath
                payload["ldLibraryPath"] = ldPaths
                if (certFile.exists()) {
                    payload["sslCertFile"] = certFile.absolutePath
                }
            } else {
                val reasons = mutableListOf<String>()
                if (ytdlpErr != null) reasons.add(ytdlpErr)
                if (!pythonBin.exists()) reasons.add("missing libpython.so")
                if (!ytdlpScript.exists()) reasons.add("missing ${ytdlpScript.name}")
                payload["ytdlpError"] = reasons.joinToString("; ")
            }
            if (ffmpegBin.exists()) {
                payload["ffmpegBin"] = ffmpegBin.absolutePath
                payload["ldLibraryPath"] = ldPaths
            }
            val aria2Bin = File(nativeLibDir, "libaria2c.so")
            if (aria2Bin.exists()) {
                payload["aria2Bin"] = aria2Bin.absolutePath
                payload["ldLibraryPath"] = ldPaths
            }
            return payload
        }
    }
}
