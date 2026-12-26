package dev.amarjyoti.dlbits

import android.app.Notification
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.Service
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Binder
import android.os.Build
import android.os.IBinder
import android.util.Log
import java.io.BufferedReader
import java.io.File
import java.io.InputStreamReader
import java.net.HttpURLConnection
import java.net.URL
import java.security.SecureRandom
import java.util.concurrent.CompletableFuture
import java.util.concurrent.Executors
import java.util.concurrent.atomic.AtomicBoolean
import org.json.JSONObject

class DownloadService : Service() {
    data class Endpoint(val url: String, val token: String)

    inner class LocalBinder : Binder() {
        fun getService(): DownloadService = this@DownloadService
    }

    private val binder = LocalBinder()
    private val executor = Executors.newCachedThreadPool()
    private val sseRunning = AtomicBoolean(false)
    private val inForeground = AtomicBoolean(false)

    @Volatile
    private var serverProcess: Process? = null
    @Volatile
    private var endpoint: Endpoint? = null
    private var readyFuture: CompletableFuture<Endpoint?> = CompletableFuture()

    override fun onBind(intent: Intent?): IBinder = binder

    override fun onCreate() {
        super.onCreate()
        ensureChannel()
    }

    fun ensureLocalServer(): CompletableFuture<Endpoint?> {
        endpoint?.let { return CompletableFuture.completedFuture(it) }
        synchronized(this) {
            if (serverProcess?.isAlive == true) return readyFuture
            val future = CompletableFuture<Endpoint?>()
            readyFuture = future
            executor.execute { startDaemonProcess(future) }
            return future
        }
    }

    private fun startDaemonProcess(future: CompletableFuture<Endpoint?>) {
        try {
            ToolInstaller.ensureInitialized(this)
            val token = generateRandomToken()
            val libDir = applicationInfo.nativeLibraryDir
            val bin = File(libDir, "libdlbits.so")
            val stagingDir = File(filesDir, "staging").apply { mkdirs() }
            val pb = ProcessBuilder(
                bin.absolutePath,
                "daemon",
                "serve",
                "--host", "127.0.0.1",
                "--port", "0",
                "--token", token,
                "--idle-timeout", "0"
            )
            pb.redirectErrorStream(true)
            val env = pb.environment()
            env["HOME"] = filesDir.absolutePath
            env["XDG_CONFIG_HOME"] = File(filesDir, "config").apply { mkdirs() }.absolutePath
            env["XDG_DATA_HOME"] = File(filesDir, "data").apply { mkdirs() }.absolutePath
            env["DLBITS_STAGING_DIR"] = stagingDir.absolutePath

            val proc = pb.start()
            serverProcess = proc
            BufferedReader(InputStreamReader(proc.inputStream)).use { reader ->
                while (true) {
                    val line = reader.readLine() ?: break
                    if (line.contains("serving on http://")) {
                        val url = line.substringAfter("serving on ").substringBefore("/api/v1").trim()
                        val ep = Endpoint(url, token)
                        endpoint = ep
                        future.complete(ep)
                        startSseMonitor(ep)
                    }
                }
            }
            if (!future.isDone) {
                future.complete(null)
            }
        } catch (e: Throwable) {
            Log.e("DlBits", "startDaemonProcess failed", e)
            if (!future.isDone) {
                future.complete(null)
            }
        }
    }

    private fun startSseMonitor(ep: Endpoint) {
        if (!sseRunning.compareAndSet(false, true)) return
        executor.execute {
            try {
                val conn = (URL("${ep.url}/api/v1/events").openConnection() as HttpURLConnection).apply {
                    setRequestProperty("Authorization", "Bearer ${ep.token}")
                    setRequestProperty("Accept", "text/event-stream")
                    readTimeout = 0
                }
                BufferedReader(InputStreamReader(conn.inputStream)).use { reader ->
                    while (sseRunning.get()) {
                        val line = reader.readLine() ?: break
                        if (!line.startsWith("data:")) continue
                        val payload = line.removePrefix("data:").trim()
                        handleDeltaJson(payload)
                    }
                }
            } catch (e: Throwable) {
                Log.w("DlBits", "SSE monitor stopped", e)
            } finally {
                sseRunning.set(false)
            }
        }
    }

    private fun handleDeltaJson(raw: String) {
        try {
            val obj = JSONObject(raw)
            val kind = obj.optString("kind")
            if (kind == "stats.updated") {
                val stats = obj.optJSONObject("stats") ?: return
                val active = stats.optInt("active_count") + stats.optInt("queued_count")
                if (active > 0) {
                    promoteForeground("DlBits", "Downloading ($active active)")
                } else {
                    demoteForeground()
                }
            } else if (kind == "job.updated") {
                val job = obj.optJSONObject("job") ?: return
                if (job.optString("status") == "completed") {
                    val files = job.optJSONArray("files") ?: return
                    for (i in 0 until files.length()) {
                        val fp = files.optString(i)
                        if (fp.isNotBlank()) {
                            StorageExporter.exportToPublicDownloads(this, File(fp))
                        }
                    }
                }
            }
        } catch (_: Throwable) {
        }
    }

    private fun promoteForeground(title: String, text: String) {
        val notif = buildNotification(title, text)
        if (inForeground.compareAndSet(false, true)) {
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                startForeground(notificationId, notif, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC)
            } else {
                startForeground(notificationId, notif)
            }
        } else {
            val nm = getSystemService(NotificationManager::class.java)
            nm.notify(notificationId, notif)
        }
    }

    private fun demoteForeground() {
        if (inForeground.compareAndSet(true, false)) {
            stopForeground(STOP_FOREGROUND_REMOVE)
        }
    }

    private fun buildNotification(title: String, text: String): Notification {
        val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            Notification.Builder(this, channelId)
        } else {
            @Suppress("DEPRECATION")
            Notification.Builder(this)
        }
        return builder
            .setSmallIcon(android.R.drawable.stat_sys_download)
            .setContentTitle(title)
            .setContentText(text)
            .setOngoing(true)
            .build()
    }

    private fun ensureChannel() {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val nm = getSystemService(NotificationManager::class.java)
            val ch = NotificationChannel(channelId, "DlBits Downloads", NotificationManager.IMPORTANCE_LOW)
            nm.createNotificationChannel(ch)
        }
    }

    override fun onDestroy() {
        sseRunning.set(false)
        demoteForeground()
        serverProcess?.destroy()
        executor.shutdownNow()
        super.onDestroy()
    }

    private fun generateRandomToken(): String {
        val bytes = ByteArray(32)
        SecureRandom().nextBytes(bytes)
        return bytes.joinToString("") { "%02x".format(it) }
    }

    companion object {
        private const val channelId = "dlbits_downloads"
        private const val notificationId = 1001
    }
}
