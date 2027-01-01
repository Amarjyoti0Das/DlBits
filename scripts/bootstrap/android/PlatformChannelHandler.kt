package dev.amarjyoti.dlbits

import android.app.Activity
import android.content.Context
import android.content.Intent
import android.net.Uri
import android.os.Handler
import android.os.PowerManager
import android.provider.Settings
import android.util.Log
import android.widget.Toast
import io.flutter.plugin.common.MethodCall
import io.flutter.plugin.common.MethodChannel
import java.util.concurrent.ExecutorService

internal class PlatformChannelHandler(
    private val activity: Activity,
    private val executor: ExecutorService,
    private val mainHandler: Handler,
    private val consumeSharedInput: () -> String?,
    private val onSetBackgroundService: (
        active: Boolean,
        title: String,
        text: String,
        progress: Int,
        serverUrl: String,
        serverToken: String,
    ) -> Unit,
) : MethodChannel.MethodCallHandler {
    private val appContext: Context
        get() = activity.applicationContext

    override fun onMethodCall(call: MethodCall, result: MethodChannel.Result) {
        when (call.method) {
            DownloadConstants.METHOD_OPEN_URL -> handleOpenUrl(call, result)
            DownloadConstants.METHOD_SHOW_TOAST -> handleShowToast(call, result)
            DownloadConstants.METHOD_MOVE_TASK_TO_BACK -> {
                mainHandler.post { activity.moveTaskToBack(true) }
                result.success(null)
            }
            DownloadConstants.METHOD_ENSURE_LOCAL_SERVER -> handleEnsureLocalServer(call, result)
            DownloadConstants.METHOD_QUIT_APP -> handleQuitApp(result)
            DownloadConstants.METHOD_SET_BACKGROUND_SERVICE -> handleSetBackgroundService(call, result)
            DownloadConstants.METHOD_REQUEST_BATTERY_EXEMPTION -> handleRequestBatteryExemption(result)
            DownloadConstants.METHOD_CONSUME_SHARED_INPUT -> result.success(consumeSharedInput())
            DownloadConstants.METHOD_GET_PATHS -> handleGetPaths(result)
            DownloadConstants.METHOD_CHECK_YTDLP_UPDATE -> handleCheckYtDlpUpdate(call, result)
            DownloadConstants.METHOD_UPDATE_YTDLP -> handleUpdateYtDlp(call, result)
            DownloadConstants.METHOD_GET_SYSTEM_ACCENT_COLOR -> result.success(ThemePrefs.readSystemAccentColor(activity))
            DownloadConstants.METHOD_GET_THEME_APPEARANCE -> {
                result.success(ThemePrefs.readThemeAppearance(activity))
            }
            DownloadConstants.METHOD_SYNC_THEME_APPEARANCE -> {
                val theme = call.argument<String>("theme")
                val themeMode = call.argument<String>("themeMode")
                ThemePrefs.recordDesiredTheme(appContext, theme, themeMode)
                result.success(null)
            }
            else -> result.notImplemented()
        }
    }

    private fun handleOpenUrl(call: MethodCall, result: MethodChannel.Result) {
        val rawUrl = call.argument<String>("url")?.trim() ?: ""
        val uri = try {
            Uri.parse(rawUrl)
        } catch (_: Throwable) {
            null
        }
        val scheme = uri?.scheme?.lowercase() ?: ""
        if (uri == null || (scheme != "http" && scheme != "https")) {
            result.success(false)
            return
        }
        mainHandler.post {
            try {
                val viewIntent = Intent(Intent.ACTION_VIEW, uri).apply {
                    addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                }
                activity.startActivity(viewIntent)
                result.success(true)
            } catch (e: Throwable) {
                Log.w(DownloadConstants.APP_NAME, "openUrl failed for $rawUrl", e)
                result.success(false)
            }
        }
    }

    private fun handleShowToast(call: MethodCall, result: MethodChannel.Result) {
        val message = call.argument<String>("message")?.trim() ?: ""
        if (message.isNotEmpty()) {
            mainHandler.post {
                Toast.makeText(appContext, message, Toast.LENGTH_SHORT).show()
            }
        }
        result.success(null)
    }

    private fun handleEnsureLocalServer(call: MethodCall, result: MethodChannel.Result) {
        val configPath = call.argument<String>("configPath") ?: ""
        val downloadDir = call.argument<String>("downloadDir") ?: ""
        val rpcUrl = call.argument<String>("rpcUrl") ?: ""
        val rpcSecret = call.argument<String>("rpcSecret") ?: ""
        mainHandler.post {
            try {
                val svcIntent = Intent(appContext, DownloadService::class.java).apply {
                    action = DownloadService.ACTION_START_LOCAL_SERVER
                    if (configPath.isNotEmpty()) putExtra(DownloadService.EXTRA_CONFIG_PATH, configPath)
                    if (downloadDir.isNotEmpty()) putExtra(DownloadService.EXTRA_DOWNLOAD_DIR, downloadDir)
                    if (rpcUrl.isNotEmpty()) putExtra(DownloadService.EXTRA_RPC_URL, rpcUrl)
                    if (rpcSecret.isNotEmpty()) putExtra(DownloadService.EXTRA_RPC_SECRET, rpcSecret)
                }
                DownloadServerSupport.startServiceCompat(activity, svcIntent)
            } catch (e: Throwable) {
                Log.w(DownloadConstants.APP_NAME, "ensureLocalServer startForegroundService failed", e)
            }
        }
        executor.execute {
            val url = DownloadService.awaitLocalServerUrl(20_000L)
            val token = DownloadService.activeServerToken
            mainHandler.post {
                if (!url.isNullOrBlank()) {
                    result.success(mapOf("url" to url, "token" to token))
                } else {
                    result.error(
                        "SERVER_START_FAILED",
                        "Background service failed to start local dlbits server",
                        null,
                    )
                }
            }
        }
    }

    private fun handleQuitApp(result: MethodChannel.Result) {
        mainHandler.post {
            try {
                val quitIntent = Intent(appContext, DownloadService::class.java).apply {
                    action = DownloadService.ACTION_QUIT
                }
                activity.startService(quitIntent)
            } catch (e: Throwable) {
                Log.w(DownloadConstants.APP_NAME, "quitApp failed", e)
                activity.stopService(Intent(appContext, DownloadService::class.java))
            }
            activity.finishAffinity()
        }
        result.success(null)
    }

    private fun handleSetBackgroundService(call: MethodCall, result: MethodChannel.Result) {
        val active = call.argument<Boolean>("active") ?: false
        val title = call.argument<String>("title") ?: DownloadConstants.APP_NAME
        val text = call.argument<String>("text") ?: "Downloads running in background"
        val progress = call.argument<Int>("progress") ?: -1
        val serverUrl = call.argument<String>("serverUrl") ?: ""
        val serverToken = call.argument<String>("serverToken") ?: ""
        mainHandler.post {
            onSetBackgroundService(active, title, text, progress, serverUrl, serverToken)
        }
        result.success(null)
    }

    private fun handleRequestBatteryExemption(result: MethodChannel.Result) {
        var exempt = false
        try {
            val pm = activity.getSystemService(Context.POWER_SERVICE) as PowerManager
            exempt = pm.isIgnoringBatteryOptimizations(activity.packageName)
            if (!exempt) {
                val intent = Intent(Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS)
                intent.data = Uri.parse("package:${activity.packageName}")
                intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                activity.startActivity(intent)
            }
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "Battery exemption request failed", e)
        }
        result.success(exempt)
    }

    private fun handleGetPaths(result: MethodChannel.Result) {
        executor.execute {
            val ytdlpErr = AndroidToolInit.ensureInitialized(appContext)
            val payload = DownloadService.resolveRuntimePayload(appContext, ytdlpErr)
            mainHandler.post { result.success(payload) }
        }
    }

    private fun handleCheckYtDlpUpdate(call: MethodCall, result: MethodChannel.Result) {
        val rawChannel = call.argument<String>("channel")
        executor.execute {
            val response = YtDlpUpdater.checkUpdate(appContext, rawChannel)
            mainHandler.post { result.success(response) }
        }
    }

    private fun handleUpdateYtDlp(call: MethodCall, result: MethodChannel.Result) {
        val rawChannel = call.argument<String>("channel")
        executor.execute {
            try {
                val response = YtDlpUpdater.performUpdate(appContext, rawChannel)
                mainHandler.post { result.success(response) }
            } catch (e: Throwable) {
                val msg = e.message ?: "failed to update yt-dlp"
                mainHandler.post {
                    result.error("UPDATE_FAILED", msg, null)
                }
            }
        }
    }
}
