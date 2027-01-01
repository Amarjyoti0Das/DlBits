package dev.amarjyoti.dlbits

import android.util.Log
import org.json.JSONObject
import java.io.BufferedReader
import java.io.InputStreamReader
import java.net.HttpURLConnection
import java.net.URL
import java.util.concurrent.Executors
import java.util.concurrent.ScheduledExecutorService
import java.util.concurrent.TimeUnit

internal class DownloadSsePoller(
    private val serverUrlProvider: () -> String,
    private val serverTokenProvider: () -> String,
    private val onPollSnapshot: () -> Unit,
    private val onNotificationSummary: (title: String, body: String, activeCount: Int, progressPercent: Int) -> Unit = { _, _, _, _ -> },
    private val onRestartServer: () -> Boolean,
    private val isDaemonRestarting: () -> Boolean,
    private val onConnectionLost: () -> Unit,
) {
    private var executor: ScheduledExecutorService? = null
    private var pollerUrl: String = ""
    @Volatile
    private var consecutiveFailures: Int = 0
    @Volatile
    private var activeConnection: HttpURLConnection? = null

    fun resetFailures() {
        consecutiveFailures = 0
    }

    fun ensureRunning() {
        val rawUrl = serverUrlProvider()
        val normalized = normalizeBaseUrl(rawUrl)
        if (normalized.isEmpty()) {
            return
        }
        val existing = executor
        if (existing != null && !existing.isShutdown && !existing.isTerminated && pollerUrl == normalized) {
            return
        }
        stop()
        pollerUrl = normalized
        consecutiveFailures = 0
        val exec = Executors.newSingleThreadScheduledExecutor()
        executor = exec
        exec.scheduleWithFixedDelay({
            try {
                if (subscribeNotificationStream(normalized, serverTokenProvider())) {
                    consecutiveFailures = 0
                    return@scheduleWithFixedDelay
                }
                onPollSnapshot()
                consecutiveFailures = 0
            } catch (e: Throwable) {
                consecutiveFailures++
                Log.w(DownloadConstants.APP_NAME, "notification stream failed ($consecutiveFailures)", e)
                if (consecutiveFailures >= SERVER_RESTART_THRESHOLD && isLoopbackServerUrl(serverUrlProvider())) {
                    if (onRestartServer()) {
                        consecutiveFailures = 0
                        return@scheduleWithFixedDelay
                    }
                }
                if (consecutiveFailures >= CONNECTION_LOST_THRESHOLD && !isDaemonRestarting()) {
                    onConnectionLost()
                }
            }
        }, 0, 1, TimeUnit.SECONDS)
    }

    fun stop() {
        val conn = activeConnection
        activeConnection = null
        conn?.disconnect()
        executor?.shutdownNow()
        executor = null
    }

    private fun subscribeNotificationStream(baseUrl: String, token: String): Boolean {
        val url = URL("$baseUrl${DlBitsApiSpec.API_PREFIX}/${DlBitsApiSpec.ROUTE_NOTIFICATIONS_STREAM}")
        val conn = (url.openConnection() as HttpURLConnection).apply {
            requestMethod = "GET"
            connectTimeout = 3000
            readTimeout = 30_000
            setRequestProperty(DownloadConstants.HEADER_ACCEPT, DownloadConstants.MEDIA_TYPE_EVENT_STREAM)
            if (token.isNotEmpty()) {
                setRequestProperty(DownloadConstants.HEADER_AUTHORIZATION, "${DownloadConstants.AUTH_SCHEME_BEARER} $token")
            }
        }
        activeConnection = conn
        return try {
            if (conn.responseCode != HttpURLConnection.HTTP_OK) {
                false
            } else {
                val reader = BufferedReader(InputStreamReader(conn.inputStream, Charsets.UTF_8))
                var eventName = ""
                val dataBuf = StringBuilder()
                while (!Thread.currentThread().isInterrupted) {
                    val line = reader.readLine() ?: break
                    if (line.isEmpty()) {
                        if (dataBuf.isNotEmpty()) {
                            if (eventName == DlBitsApiSpec.SSE_EVENT_NOTIFICATION) {
                                val summary = APINotificationSummary.fromJson(JSONObject(dataBuf.toString()))
                                val title = summary.summaryTitle.ifEmpty { DownloadConstants.APP_NAME }
                                val body = summary.summaryBody.ifEmpty { "Idle" }
                                onNotificationSummary(title, body, summary.activeCount, summary.progressPercent)
                                consecutiveFailures = 0
                            }
                            eventName = ""
                            dataBuf.setLength(0)
                        }
                    } else if (line.startsWith("event:")) {
                        eventName = line.substring(6).trim()
                    } else if (line.startsWith("data:")) {
                        dataBuf.append(line.substring(5).trim())
                    }
                }
                true
            }
        } catch (e: Throwable) {
            if (activeConnection === conn) {
                throw e
            }
            false
        } finally {
            if (activeConnection === conn) {
                activeConnection = null
            }
            conn.disconnect()
        }
    }

    companion object {
        private const val SERVER_RESTART_THRESHOLD = 3
        private const val CONNECTION_LOST_THRESHOLD = 5
    }
}
