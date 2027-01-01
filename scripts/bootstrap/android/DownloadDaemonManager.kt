package dev.amarjyoti.dlbits

import android.content.Context
import android.os.Build
import android.os.SystemClock
import android.util.Log
import java.io.File
import java.util.ArrayDeque
import java.util.concurrent.Executors
import java.util.concurrent.TimeUnit
import java.util.concurrent.TimeoutException
import org.json.JSONObject

internal data class DaemonLaunchConfig(
    val configPath: String,
    val downloadDir: String,
    val rpcUrl: String,
    val rpcSecret: String,
    val serverToken: String,
)

internal class DownloadDaemonManager(
    private val context: Context,
    private val filesDir: File,
    private val onEndpointChanged: (serveUrl: String, serveToken: String) -> Unit,
    private val onServerStarted: (serveUrl: String, serveToken: String) -> Unit,
) {
    private val serverLock = Any()

    @Volatile
    private var serverProcess: Process? = null

    @Volatile
    private var serverUrl: String = ""

    @Volatile
    private var serverToken: String = ""

    @Volatile
    private var restartAttempts: Int = 0

    @Volatile
    private var lastRestartAttemptAt: Long = 0L

    @Volatile
    var isRestarting: Boolean = false
        private set

    fun resetRestartAttempts() {
        restartAttempts = 0
    }

    fun loadSavedActiveJobIds(): List<String> =
        DownloadServerSupport.loadSavedActiveJobIds(filesDir, ACTIVE_JOB_IDS_FILE)

    fun clearSavedActiveJobIds() =
        DownloadServerSupport.deleteMarkerFile(filesDir, ACTIVE_JOB_IDS_FILE)

    private fun readDaemonState(files: String): Pair<String, String>? {
        return try {
            val stateFile = File(files, DAEMON_STATE_FILE)
            if (!stateFile.exists()) {
                return null
            }
            val obj = JSONObject(stateFile.readText())
            val url = obj.optString("url").trim()
            val token = obj.optString("token").trim()
            if (url.isEmpty()) null else Pair(url, token)
        } catch (_: Throwable) {
            null
        }
    }

    fun ensureRunning(
        config: DaemonLaunchConfig,
        forceStart: Boolean = false,
    ): String? {
        val current = serverProcess
        if (current != null && current.isAlive && serverUrl.isNotBlank()) {
            onEndpointChanged(serverUrl, serverToken)
            return serverUrl
        }
        val now = SystemClock.elapsedRealtime()
        val shouldWait: Boolean
        synchronized(serverLock) {
            val alive = serverProcess
            if (alive != null && alive.isAlive && serverUrl.isNotBlank()) {
                onEndpointChanged(serverUrl, serverToken)
                return serverUrl
            }
            if (isRestarting) {
                shouldWait = true
            } else {
                if (!forceStart &&
                    (restartAttempts >= MAX_SERVER_RESTARTS ||
                        (lastRestartAttemptAt > 0L && now - lastRestartAttemptAt < SERVER_RESTART_COOLDOWN_MS))
                ) {
                    return null
                }
                isRestarting = true
                onEndpointChanged("", "")
                lastRestartAttemptAt = now
                restartAttempts++
                shouldWait = false
            }
        }
        if (shouldWait) {
            return DownloadService.awaitLocalServerUrl(SERVER_BANNER_TIMEOUT_MS + 5_000L)
        }
        val savedIds = loadSavedActiveJobIds()
        val readerExec = Executors.newSingleThreadExecutor()
        var started: Process? = null
        val stderrTail = ArrayDeque<String>(STDERR_TAIL_LINES)
        return try {
            val ytdlpErr = AndroidToolInit.ensureInitialized(context)
            val payload = resolveDownloadRuntimePayload(context, ytdlpErr)
            val executable = payload["executable"].orEmpty()
            val files = payload["filesDir"].orEmpty()
            val downloadDir = config.downloadDir.ifBlank { payload["downloadDir"].orEmpty() }
            val defaultConfigFile = File(files, "dlbits/config.json")
            val configPath = config.configPath.ifBlank { defaultConfigFile.absolutePath }
            if (executable.isEmpty() || files.isEmpty()) {
                return null
            }
            val cmd = mutableListOf(
                executable,
                "serve",
                "--managed",
                "--host",
                DownloadConstants.LOOPBACK_IPV4,
                "--port",
                "0",
                "--idle-timeout",
                "0",
                "--config",
                configPath,
            )
            if (downloadDir.isNotEmpty()) {
                cmd.add("--dir")
                cmd.add(downloadDir)
            }
            if (config.rpcUrl.isNotEmpty()) {
                cmd.add("--rpc-url")
                cmd.add(config.rpcUrl)
            }
            val builder = ProcessBuilder(cmd)
            builder.environment().putAll(DownloadServerSupport.buildServerEnv(payload))
            if (config.rpcSecret.isNotEmpty()) {
                builder.environment()[DownloadConstants.ENV_RPC_SECRET] = config.rpcSecret
            }
            started = builder.start()
            val proc = started
            Thread({
                try {
                    proc.errorStream.bufferedReader().use { r ->
                        while (true) {
                            val line = r.readLine() ?: break
                            synchronized(stderrTail) {
                                if (stderrTail.size >= STDERR_TAIL_LINES) {
                                    stderrTail.removeFirst()
                                }
                                stderrTail.addLast(line)
                            }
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
            val bannerUrl = try {
                urlFuture.get(SERVER_BANNER_TIMEOUT_MS, TimeUnit.MILLISECONDS)
            } catch (_: TimeoutException) {
                urlFuture.cancel(true)
                null
            }
            if (bannerUrl.isNullOrBlank()) {
                logStderrTail("local dlbits server failed to print startup banner", stderrTail)
                terminateProcess(proc)
                return null
            }
            val state = readDaemonState(files)
            val serveUrl = state?.first?.takeIf { it.isNotBlank() } ?: bannerUrl
            val serveToken = state?.second.orEmpty()
            synchronized(serverLock) {
                serverProcess = proc
                serverUrl = serveUrl
                serverToken = serveToken
            }
            onEndpointChanged(serveUrl, serveToken)
            onServerStarted(serveUrl, serveToken)
            if (savedIds.isNotEmpty()) {
                Thread({
                    resumeSavedJobs(serveUrl, serveToken, savedIds)
                }, "dlbits-resume").apply { isDaemon = true }.start()
            }
            restartAttempts = 0
            Log.i(DownloadConstants.APP_NAME, "local dlbits server running at $serveUrl")
            serveUrl
        } catch (e: Throwable) {
            started?.let { terminateProcess(it) }
            logStderrTail("ensureLocalServerRunning failed", stderrTail, e)
            null
        } finally {
            readerExec.shutdownNow()
            synchronized(serverLock) {
                isRestarting = false
            }
        }
    }

    private fun logStderrTail(prefix: String, tail: ArrayDeque<String>, err: Throwable? = null) {
        val snapshot = synchronized(tail) { tail.joinToString("\n") }
        val message = if (snapshot.isNotEmpty()) "$prefix:\n$snapshot" else prefix
        if (err != null) {
            Log.w(DownloadConstants.APP_NAME, message, err)
        } else {
            Log.w(DownloadConstants.APP_NAME, message)
        }
    }

    private fun terminateProcess(proc: Process) {
        try {
            proc.destroy()
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                if (!proc.waitFor(PROCESS_STOP_WAIT_MS, TimeUnit.MILLISECONDS) && proc.isAlive) {
                    proc.destroyForcibly()
                }
            } else {
                try {
                    Thread.sleep(PROCESS_STOP_FALLBACK_SLEEP_MS)
                } catch (_: InterruptedException) {
                    Thread.currentThread().interrupt()
                }
            }
        } catch (_: Throwable) {
        }
    }

    fun stopProcess(clearMarker: Boolean) {
        synchronized(serverLock) {
            serverProcess?.let { proc ->
                terminateProcess(proc)
                serverProcess = null
                serverUrl = ""
                serverToken = ""
                onEndpointChanged("", "")
                if (clearMarker) {
                    DownloadServerSupport.deleteMarkerFile(filesDir, DAEMON_STATE_FILE)
                }
            }
        }
    }

    private fun resumeSavedJobs(baseUrl: String, token: String, savedIds: List<String>) {
        if (savedIds.isEmpty()) {
            return
        }
        try {
            val root = DownloadServerSupport.fetchSnapshot(baseUrl, token) ?: return
            val downloads = root.optJSONArray("downloads") ?: return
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
                    "paused" -> DownloadServerSupport.sendDownloadAction(baseUrl, token, id, "resume")
                    "failed" -> DownloadServerSupport.sendDownloadAction(baseUrl, token, id, "retry")
                }
            }
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "resumeSavedJobs failed", e)
        }
    }

    companion object {
        const val DAEMON_STATE_FILE = DownloadConstants.DAEMON_STATE_REL
        const val ACTIVE_JOB_IDS_FILE = DownloadConstants.ACTIVE_JOB_IDS_FILE
        private const val MAX_SERVER_RESTARTS = DownloadConstants.MAX_SERVER_RESTARTS
        private const val SERVER_RESTART_COOLDOWN_MS = DownloadConstants.SERVER_RESTART_COOLDOWN_MS
        private const val SERVER_BANNER_TIMEOUT_MS = DownloadConstants.SERVER_BANNER_TIMEOUT_MS
        private const val STDERR_TAIL_LINES = DownloadConstants.STDERR_TAIL_LINES
        private const val PROCESS_STOP_WAIT_MS = DownloadConstants.PROCESS_STOP_WAIT_MS
        private const val PROCESS_STOP_FALLBACK_SLEEP_MS = DownloadConstants.PROCESS_STOP_FALLBACK_SLEEP_MS
    }
}
