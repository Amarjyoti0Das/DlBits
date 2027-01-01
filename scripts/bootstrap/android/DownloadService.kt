package dev.amarjyoti.dlbits

import android.app.Notification
import android.app.NotificationManager
import android.app.Service
import android.content.Context
import android.content.Intent
import android.content.pm.ServiceInfo
import android.os.Build
import android.os.IBinder
import android.os.SystemClock
import android.util.Log
import java.util.concurrent.Executors
import java.util.concurrent.ScheduledExecutorService
import java.util.concurrent.atomic.AtomicReference

private data class ServerEndpoint(
    val url: String = "",
    val token: String = "",
    val configPath: String = "",
    val downloadDir: String = "",
    val rpcUrl: String = "",
    val rpcSecret: String = "",
)

private data class NotificationSnapshot(
    val title: String = DownloadConstants.APP_NAME,
    val text: String = "Ready",
    val subText: String = "",
    val bigText: String = "",
    val activeCount: Int = 0,
    val progress: Int = -1,
    val primaryId: String = "",
    val primaryStatus: String = "",
)

class DownloadService : Service() {
    private lateinit var wakeLocks: DownloadWakeLocks
    private lateinit var servicePrefs: DownloadServicePrefs
    private lateinit var ssePoller: DownloadSsePoller
    private lateinit var daemonManager: DownloadDaemonManager
    private var actionExecutor: ScheduledExecutorService? = null
    private var serverExecutor: ScheduledExecutorService? = null
    private var startedForeground = false
    private val notifRef = AtomicReference(NotificationSnapshot())
    private val endpointRef = AtomicReference(ServerEndpoint())
    @Volatile
    private var lastActiveJobIds: List<String> = emptyList()
    @Volatile
    private var userRequestedQuit: Boolean = false
    @Volatile
    private var hasActiveJobs: Boolean = false
    @Volatile
    private var pollerHasSnapshot: Boolean = false

    private fun currentPersistedState(): PersistedServiceState {
        val n = notifRef.get()
        val ep = endpointRef.get()
        return PersistedServiceState(
            title = n.title,
            text = n.text,
            progress = n.progress,
            serverUrl = ep.url,
            configPath = ep.configPath,
            downloadDir = ep.downloadDir,
            rpcUrl = ep.rpcUrl,
        )
    }

    override fun onBind(intent: Intent?): IBinder? = null

    override fun onCreate() {
        super.onCreate()
        wakeLocks = DownloadWakeLocks(applicationContext)
        servicePrefs = DownloadServicePrefs(this)
        daemonManager = DownloadDaemonManager(
            context = applicationContext,
            filesDir = filesDir,
            onEndpointChanged = { serveUrl, serveToken ->
                activeServerUrl = serveUrl
                activeServerToken = serveToken
            },
            onServerStarted = { serveUrl, serveToken ->
                val prev = endpointRef.getAndUpdate { it.copy(url = serveUrl, token = serveToken) }
                if (serveUrl != prev.url || serveToken != prev.token) {
                    pollerHasSnapshot = false
                }
                savePersistedState()
            },
        )
        ssePoller = DownloadSsePoller(
            serverUrlProvider = { endpointRef.get().url },
            serverTokenProvider = { endpointRef.get().token },
            onPollSnapshot = { pollSnapshotOnce() },
            onNotificationSummary = { title, body, activeCount, progressPercent ->
                applyNotificationSummary(title, body, activeCount, progressPercent)
            },
            onRestartServer = { ensureLocalServerRunning(forceStart = true) != null },
            isDaemonRestarting = { daemonManager.isRestarting },
            onConnectionLost = { handleConnectionLost() },
        )
        ensureChannel()
        loadPersistedState()
    }

    private fun loadPersistedState() {
        val state = servicePrefs.load()
        notifRef.updateAndGet {
            it.copy(title = state.title, text = state.text, progress = state.progress)
        }
        endpointRef.updateAndGet {
            it.copy(
                url = state.serverUrl,
                configPath = state.configPath,
                downloadDir = state.downloadDir,
                rpcUrl = state.rpcUrl,
            )
        }
    }

    private fun savePersistedState() {
        servicePrefs.save(currentPersistedState())
    }

    private fun handleConnectionLost() {
        pollerHasSnapshot = false
        val pausedText = "Paused \u00b7 tap to resume"
        val cur = notifRef.get()
        if (cur.text != pausedText || cur.bigText.isNotEmpty() || cur.subText.isNotEmpty()) {
            val next = notifRef.updateAndGet {
                it.copy(
                    text = pausedText,
                    subText = "",
                    bigText = "",
                    primaryStatus = if (it.primaryId.isNotEmpty()) DownloadConstants.STATUS_PAUSED else it.primaryStatus,
                )
            }
            savePersistedState()
            notifyUpdate(buildNotification(next))
        }
    }

    private fun ensureForegroundStarted() {
        val notification = buildNotification(notifRef.get())
        if (!startedForeground) {
            try {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.Q) {
                    startForeground(NOTIFICATION_ID, notification, ServiceInfo.FOREGROUND_SERVICE_TYPE_DATA_SYNC)
                } else {
                    startForeground(NOTIFICATION_ID, notification)
                }
                startedForeground = true
            } catch (e: Throwable) {
                Log.e(DownloadConstants.APP_NAME, "startForeground failed", e)
            }
        } else {
            notifyUpdate(notification)
        }
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int): Int {
        val action = intent?.action
        if (action == ACTION_QUIT) {
            userRequestedQuit = true
            stopSelfCleanly(clearActiveJobs = true, scheduleRestart = false)
            quitListener?.invoke()
            return START_NOT_STICKY
        }
        userRequestedQuit = false
        if (action == ACTION_REPOST) {
            if (startedForeground) {
                notifyUpdate(buildNotification(notifRef.get()))
                ssePoller.ensureRunning()
            }
            return START_STICKY
        }
        val endpoint = DownloadActionDispatcher.endpointForAction(action)
        if (endpoint != null && intent != null) {
            if (!startedForeground) {
                ensureForegroundStarted()
            }
            val targetId = DownloadActionDispatcher.resolveTargetId(intent, notifRef.get().primaryId)
            val ep = endpointRef.get()
            if (targetId.isNotEmpty() && ep.url.isNotEmpty()) {
                val exec = synchronized(this) {
                    actionExecutor ?: Executors.newSingleThreadScheduledExecutor().also { actionExecutor = it }
                }
                exec.execute {
                    DownloadActionDispatcher.dispatch(ep.url, ep.token, targetId, endpoint) {
                        pollSnapshotOnce()
                    }
                }
            }
            return START_STICKY
        }
        if (action == ACTION_START_LOCAL_SERVER) {
            endpointRef.updateAndGet { cur ->
                cur.copy(
                    configPath = intent.getStringExtra(EXTRA_CONFIG_PATH)?.trim() ?: cur.configPath,
                    downloadDir = intent.getStringExtra(EXTRA_DOWNLOAD_DIR)?.trim() ?: cur.downloadDir,
                    rpcUrl = intent.getStringExtra(EXTRA_RPC_URL)?.trim() ?: cur.rpcUrl,
                    rpcSecret = intent.getStringExtra(EXTRA_RPC_SECRET) ?: cur.rpcSecret,
                )
            }
            savePersistedState()
            ensureForegroundStarted()
            DownloadRestartAlarm.cancel(this, currentPersistedState())
            val exec = synchronized(this) {
                serverExecutor ?: Executors.newSingleThreadScheduledExecutor().also { serverExecutor = it }
            }
            exec.execute {
                val url = ensureLocalServerRunning(forceStart = true)
                if (!url.isNullOrBlank()) {
                    ssePoller.ensureRunning()
                }
            }
            return START_STICKY
        }

        var serverChanged = false
        val nextUrl = intent?.getStringExtra("serverUrl")?.trim()?.takeIf { it.isNotEmpty() }
        val hasToken = intent != null && intent.hasExtra("serverToken")
        val nextToken = if (hasToken) intent!!.getStringExtra("serverToken") ?: "" else null
        endpointRef.updateAndGet { cur ->
            var updated = cur
            if (nextUrl != null && nextUrl != cur.url) {
                updated = updated.copy(url = nextUrl)
                ssePoller.resetFailures()
                pollerHasSnapshot = false
                serverChanged = true
                daemonManager.resetRestartAttempts()
            }
            if (nextToken != null && nextToken != cur.token) {
                updated = updated.copy(token = nextToken)
                pollerHasSnapshot = false
                serverChanged = true
            }
            updated
        }
        if (!pollerHasSnapshot) {
            val nextTitle = intent?.getStringExtra("title")?.takeIf { it.isNotBlank() }
            val nextText = intent?.getStringExtra("text")?.takeIf { it.isNotBlank() }
            val hasProg = intent != null && intent.hasExtra("progress")
            val nextProg = if (hasProg) intent!!.getIntExtra("progress", -1) else null
            notifRef.updateAndGet { cur ->
                val title = nextTitle ?: cur.title
                val text = nextText ?: cur.text
                val progress = nextProg ?: cur.progress
                if (progress < 0 && title == DownloadConstants.APP_NAME && text == "Ready") {
                    NotificationSnapshot(title = title, text = text, progress = progress)
                } else {
                    cur.copy(title = title, text = text, progress = progress)
                }
            }
        }
        savePersistedState()

        if (!startedForeground || !pollerHasSnapshot) {
            ensureForegroundStarted()
        }
        DownloadRestartAlarm.cancel(this, currentPersistedState())
        if (hasActiveJobs) {
            wakeLocks.acquire()
        } else {
            wakeLocks.release()
        }
        ssePoller.ensureRunning()
        if (pollerHasSnapshot && !serverChanged && endpointRef.get().url.isNotEmpty()) {
            triggerImmediatePoll()
        }
        return START_STICKY
    }

    private fun notifyUpdate(notification: Notification) {
        try {
            val manager = getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager
            manager.notify(NOTIFICATION_ID, notification)
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "notify failed", e)
        }
    }

    private fun triggerImmediatePoll() {
        val exec = synchronized(this) {
            actionExecutor ?: Executors.newSingleThreadScheduledExecutor().also { actionExecutor = it }
        }
        exec.execute {
            try {
                pollSnapshotOnce()
            } catch (_: Throwable) {
            }
        }
    }

    private fun applyNotificationSummary(title: String, body: String, activeCount: Int, progressPercent: Int) {
        pollerHasSnapshot = true
        hasActiveJobs = activeCount > 0
        if (hasActiveJobs) {
            wakeLocks.acquire()
        } else {
            wakeLocks.release()
        }
        val next = notifRef.updateAndGet { cur ->
            cur.copy(
                title = title,
                text = body,
                activeCount = activeCount,
                progress = if (activeCount > 0) progressPercent else -1,
            )
        }
        savePersistedState()
        notifyUpdate(buildNotification(next))
    }

    private fun pollSnapshotOnce() {
        val ep = endpointRef.get()
        val base = normalizeBaseUrl(ep.url)
        if (base.isEmpty()) {
            return
        }
        val root = DownloadServerSupport.fetchSnapshot(ep.url, ep.token)
            ?: throw IllegalStateException("snapshot fetch failed")
        val mapped = DownloadSnapshotMapper.map(root) ?: return
        pollerHasSnapshot = true
        syncActiveJobIdsMarker(mapped.activeIds)
        hasActiveJobs = mapped.hasActiveJobs
        if (hasActiveJobs) {
            wakeLocks.acquire()
        } else {
            wakeLocks.release()
        }
        val n = mapped.notification
        val next = NotificationSnapshot(
            title = n.title,
            text = n.contentText,
            subText = n.subText,
            bigText = n.bigText,
            activeCount = n.activeCount,
            progress = n.progress,
            primaryId = n.primaryId,
            primaryStatus = n.primaryStatus,
        )
        if (notifRef.getAndSet(next) == next) {
            return
        }
        savePersistedState()
        notifyUpdate(buildNotification(next))
    }

    private fun ensureLocalServerRunning(forceStart: Boolean = false): String? {
        val ep = endpointRef.get()
        return daemonManager.ensureRunning(
            DaemonLaunchConfig(
                configPath = ep.configPath,
                downloadDir = ep.downloadDir,
                rpcUrl = ep.rpcUrl,
                rpcSecret = ep.rpcSecret,
                serverToken = ep.token,
            ),
            forceStart = forceStart,
        )
    }

    private fun stopSelfCleanly(clearActiveJobs: Boolean = false, scheduleRestart: Boolean = false) {
        val state = currentPersistedState()
        if (!scheduleRestart) {
            DownloadRestartAlarm.cancel(this, state)
        }
        ssePoller.stop()
        wakeLocks.release()
        if (clearActiveJobs) {
            daemonManager.clearSavedActiveJobIds()
        }
        daemonManager.stopProcess(clearMarker = true)
        if (scheduleRestart) {
            DownloadRestartAlarm.schedule(this, state)
        }
        try {
            stopForeground(STOP_FOREGROUND_REMOVE)
        } catch (_: Throwable) {
        }
        startedForeground = false
        stopSelf()
    }

    private fun syncActiveJobIdsMarker(activeIds: List<String>) {
        if (activeIds == lastActiveJobIds) {
            return
        }
        lastActiveJobIds = activeIds
        persistActiveJobIds(activeIds)
    }

    private fun persistActiveJobIds(activeIds: List<String>) {
        if (activeIds.isEmpty()) {
            DownloadServerSupport.deleteMarkerFile(filesDir, ACTIVE_JOB_IDS_FILE)
        } else {
            DownloadServerSupport.saveMarkerFile(filesDir, ACTIVE_JOB_IDS_FILE, activeIds.joinToString("\n"))
        }
    }

    override fun onTimeout(startId: Int, fgsType: Int) {
        Log.w(DownloadConstants.APP_NAME, "foreground service timeout reached; saving state and stopping cleanly")
        savePersistedState()
        persistActiveJobIds(lastActiveJobIds)
        stopSelfCleanly(clearActiveJobs = false, scheduleRestart = false)
    }

    override fun onTaskRemoved(rootIntent: Intent?) {
        super.onTaskRemoved(rootIntent)
        if (userRequestedQuit) {
            return
        }
        val state = currentPersistedState()
        try {
            val svcIntent = DownloadRestartAlarm.buildKeepAliveIntent(this, state)
            DownloadServerSupport.startServiceCompat(this, svcIntent)
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "onTaskRemoved keep-alive failed", e)
        }
        DownloadRestartAlarm.schedule(this, state)
    }

    override fun onDestroy() {
        if (!userRequestedQuit && lastActiveJobIds.isNotEmpty()) {
            persistActiveJobIds(lastActiveJobIds)
        }
        ssePoller.stop()
        synchronized(this) {
            actionExecutor?.shutdownNow()
            actionExecutor = null
            serverExecutor?.shutdownNow()
            serverExecutor = null
        }
        daemonManager.stopProcess(clearMarker = false)
        wakeLocks.release()
        super.onDestroy()
    }

    private fun ensureChannel() =
        DownloadServerSupport.ensureNotificationChannel(this, CHANNEL_ID)

    private fun buildNotification(n: NotificationSnapshot): Notification =
        DownloadNotificationBuilder.build(
            context = this,
            channelId = CHANNEL_ID,
            state = DownloadNotificationState(
                title = n.title,
                contentText = n.text,
                subText = n.subText,
                bigText = n.bigText,
                activeCount = n.activeCount,
                progress = n.progress,
                primaryId = n.primaryId,
                primaryStatus = n.primaryStatus,
            ),
        )

    companion object {
        const val CHANNEL_ID = "dlbits_downloads"
        const val NOTIFICATION_ID = 1001
        const val ACTION_START_LOCAL_SERVER = "dev.amarjyoti.dlbits.ACTION_START_LOCAL_SERVER"
        const val ACTION_QUIT = "dev.amarjyoti.dlbits.ACTION_QUIT"
        const val EXTRA_CONFIG_PATH = "config_path"
        const val EXTRA_DOWNLOAD_DIR = "download_dir"
        const val EXTRA_RPC_URL = "rpc_url"
        const val EXTRA_RPC_SECRET = "rpc_secret"
        internal const val ACTION_REPOST = "dev.amarjyoti.dlbits.ACTION_REPOST"
        internal const val ACTION_PAUSE = "dev.amarjyoti.dlbits.ACTION_PAUSE"
        internal const val ACTION_RESUME = "dev.amarjyoti.dlbits.ACTION_RESUME"
        internal const val ACTION_CANCEL = "dev.amarjyoti.dlbits.ACTION_CANCEL"
        internal const val EXTRA_DOWNLOAD_ID = "download_id"
        private const val ACTIVE_JOB_IDS_FILE = DownloadDaemonManager.ACTIVE_JOB_IDS_FILE

        @Volatile
        var activeServerUrl: String = ""

        @Volatile
        var activeServerToken: String = ""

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
            return resolveDownloadRuntimePayload(context, ytdlpErr)
        }
    }
}
