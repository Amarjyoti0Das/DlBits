package dev.amarjyoti.dlbits

import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Environment
import android.os.Handler
import android.os.Looper
import android.provider.OpenableColumns
import android.util.Log
import android.view.Display
import android.widget.Toast
import com.yausername.aria2c.Aria2c
import com.yausername.ffmpeg.FFmpeg
import com.yausername.youtubedl_android.YoutubeDL
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.io.File
import java.util.concurrent.Executors

class MainActivity : FlutterActivity() {
    private val channelName = "dev.amarjyoti.dlbits/runtime"
    private val executor = Executors.newSingleThreadExecutor()
    private val mainHandler = Handler(Looper.getMainLooper())
    private var methodChannel: MethodChannel? = null
    @Volatile
    private var pendingSharedInput: String? = null
    @Volatile
    private var pendingServiceText: String? = null
    private var pendingServiceTitle: String? = null
    private var pendingServiceProgress: Int = -1
    @Volatile
    private var toolsInitialized = false

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        DownloadService.quitListener = {
            mainHandler.post { finishAffinity() }
        }
        requestHighestRefreshRate()
        requestNotificationPermissionIfNeeded()
        captureShareIntent(intent, notifyFlutter = false)
    }

    private fun requestNotificationPermissionIfNeeded() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) {
            return
        }
        try {
            if (checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS) !=
                android.content.pm.PackageManager.PERMISSION_GRANTED
            ) {
                requestPermissions(arrayOf(android.Manifest.permission.POST_NOTIFICATIONS), 1002)
            }
        } catch (e: Throwable) {
            Log.w("DlBits", "Failed to request POST_NOTIFICATIONS", e)
        }
    }

    override fun onRequestPermissionsResult(
        requestCode: Int,
        permissions: Array<out String>,
        grantResults: IntArray,
    ) {
        super.onRequestPermissionsResult(requestCode, permissions, grantResults)
        if (requestCode == 1002 &&
            grantResults.isNotEmpty() &&
            grantResults[0] == android.content.pm.PackageManager.PERMISSION_GRANTED
        ) {
            val text = pendingServiceText
            if (!text.isNullOrEmpty()) {
                startDownloadService(pendingServiceTitle ?: "DlBits", text, pendingServiceProgress)
            }
        }
    }

    private fun startDownloadService(title: String, text: String, progress: Int, serverUrl: String = "", serverToken: String = "") {
        try {
            val svcIntent = Intent(applicationContext, DownloadService::class.java)
            svcIntent.putExtra("title", title)
            svcIntent.putExtra("text", text)
            svcIntent.putExtra("progress", progress)
            if (serverUrl.isNotEmpty()) {
                svcIntent.putExtra("serverUrl", serverUrl)
            }
            if (serverToken.isNotEmpty()) {
                svcIntent.putExtra("serverToken", serverToken)
            }
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                startForegroundService(svcIntent)
            } else {
                startService(svcIntent)
            }
        } catch (e: Throwable) {
            Log.w("DlBits", "startDownloadService failed", e)
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        captureShareIntent(intent, notifyFlutter = true)
    }

    private fun captureShareIntent(intent: Intent?, notifyFlutter: Boolean) {
        if (intent == null) {
            return
        }
        val action = intent.action ?: return
        when (action) {
            Intent.ACTION_SEND -> {
                val sharedText = intent.getStringExtra(Intent.EXTRA_TEXT)?.trim()
                if (!sharedText.isNullOrEmpty()) {
                    deliverSharedInput(sharedText, notifyFlutter)
                    return
                }
                val streamUri = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
                    intent.getParcelableExtra(Intent.EXTRA_STREAM, Uri::class.java)
                } else {
                    @Suppress("DEPRECATION")
                    intent.getParcelableExtra(Intent.EXTRA_STREAM)
                }
                if (streamUri != null) {
                    executor.execute {
                        val copied = copySharedUriToCache(streamUri)
                        if (!copied.isNullOrEmpty()) {
                            mainHandler.post { deliverSharedInput(copied, notifyFlutter) }
                        }
                    }
                }
            }
            Intent.ACTION_VIEW -> {
                val data = intent.dataString?.trim()
                if (!data.isNullOrEmpty()) {
                    deliverSharedInput(data, notifyFlutter)
                }
            }
        }
    }

    private fun copySharedUriToCache(uri: Uri): String? {
        return try {
            var fileName = "shared_file"
            contentResolver.query(uri, arrayOf(OpenableColumns.DISPLAY_NAME), null, null, null)?.use { cursor ->
                if (cursor.moveToFirst()) {
                    val idx = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME)
                    if (idx >= 0) {
                        val raw = cursor.getString(idx)?.trim()
                        if (!raw.isNullOrEmpty()) {
                            val cleaned = raw.replace(Regex("[^A-Za-z0-9._-]"), "_")
                            if (cleaned.isNotEmpty() && cleaned != "." && cleaned != "..") {
                                fileName = cleaned
                            }
                        }
                    }
                }
            }
            val dir = File(cacheDir, "shared")
            if (!dir.exists()) {
                dir.mkdirs()
            }
            val uniqueName = "${System.currentTimeMillis()}_$fileName"
            val target = File(dir, uniqueName)
            val maxBytes = 64L * 1024L * 1024L
            var copied = 0L
            contentResolver.openInputStream(uri)?.use { input ->
                target.outputStream().use { output ->
                    val buf = ByteArray(16 * 1024)
                    while (true) {
                        val n = input.read(buf)
                        if (n <= 0) break
                        copied += n
                        if (copied > maxBytes) {
                            target.delete()
                            return null
                        }
                        output.write(buf, 0, n)
                    }
                }
            } ?: return null
            target.absolutePath
        } catch (e: Throwable) {
            Log.e("DlBits", "Failed to copy shared file", e)
            null
        }
    }

    private fun deliverSharedInput(value: String, notifyFlutter: Boolean) {
        if (notifyFlutter && methodChannel != null) {
            methodChannel?.invokeMethod("onSharedInput", value)
        } else {
            pendingSharedInput = value
        }
    }

    override fun onResume() {
        super.onResume()
        requestHighestRefreshRate()
    }

    private fun requestHighestRefreshRate() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.M) {
            return
        }
        val activeDisplay: Display? = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.R) {
            display
        } else {
            @Suppress("DEPRECATION")
            windowManager.defaultDisplay
        }
        val current = activeDisplay?.mode ?: return
        val modes = activeDisplay.supportedModes
        if (modes.isEmpty()) {
            return
        }
        val sameRes = modes.filter {
            it.physicalWidth == current.physicalWidth && it.physicalHeight == current.physicalHeight
        }
        val candidates = if (sameRes.isNotEmpty()) sameRes else modes.toList()
        val best = candidates.maxByOrNull { it.refreshRate } ?: return
        if (window.attributes.preferredDisplayModeId == best.modeId) {
            return
        }
        val params = window.attributes
        params.preferredDisplayModeId = best.modeId
        window.attributes = params
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        val channel = MethodChannel(flutterEngine.dartExecutor.binaryMessenger, channelName)
        methodChannel = channel
        channel.setMethodCallHandler { call, result ->
                if (call.method == "openUrl") {
                    val rawUrl = call.argument<String>("url")?.trim() ?: ""
                    val uri = try {
                        Uri.parse(rawUrl)
                    } catch (_: Throwable) {
                        null
                    }
                    val scheme = uri?.scheme?.lowercase() ?: ""
                    if (uri == null || (scheme != "http" && scheme != "https")) {
                        result.success(false)
                    } else {
                        mainHandler.post {
                            try {
                                val viewIntent = Intent(Intent.ACTION_VIEW, uri).apply {
                                    addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                                }
                                startActivity(viewIntent)
                                result.success(true)
                            } catch (e: Throwable) {
                                Log.w("DlBits", "openUrl failed for $rawUrl", e)
                                result.success(false)
                            }
                        }
                    }
                } else if (call.method == "showToast") {
                    val message = call.argument<String>("message")?.trim() ?: ""
                    if (message.isNotEmpty()) {
                        mainHandler.post {
                            Toast.makeText(applicationContext, message, Toast.LENGTH_SHORT).show()
                        }
                    }
                    result.success(null)
                } else if (call.method == "moveTaskToBack") {
                    mainHandler.post { moveTaskToBack(true) }
                    result.success(null)
                } else if (call.method == "ensureLocalServer") {
                    val configPath = call.argument<String>("configPath") ?: ""
                    val downloadDir = call.argument<String>("downloadDir") ?: ""
                    val rpcUrl = call.argument<String>("rpcUrl") ?: ""
                    val rpcSecret = call.argument<String>("rpcSecret") ?: ""
                    mainHandler.post {
                        try {
                            val svcIntent = Intent(applicationContext, DownloadService::class.java).apply {
                                action = DownloadService.actionStartLocalServer
                                if (configPath.isNotEmpty()) putExtra(DownloadService.extraConfigPath, configPath)
                                if (downloadDir.isNotEmpty()) putExtra(DownloadService.extraDownloadDir, downloadDir)
                                if (rpcUrl.isNotEmpty()) putExtra(DownloadService.extraRpcUrl, rpcUrl)
                                if (rpcSecret.isNotEmpty()) putExtra(DownloadService.extraRpcSecret, rpcSecret)
                            }
                            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                                startForegroundService(svcIntent)
                            } else {
                                startService(svcIntent)
                            }
                        } catch (e: Throwable) {
                            Log.w("DlBits", "ensureLocalServer startForegroundService failed", e)
                        }
                    }
                    executor.execute {
                        val url = DownloadService.awaitLocalServerUrl(20_000L)
                        mainHandler.post {
                            if (!url.isNullOrBlank()) {
                                result.success(mapOf("url" to url))
                            } else {
                                result.error("SERVER_START_FAILED", "Background service failed to start local dlbits server", null)
                            }
                        }
                    }
                } else if (call.method == "quitApp") {
                    mainHandler.post {
                        try {
                            val quitIntent = Intent(applicationContext, DownloadService::class.java).apply {
                                action = DownloadService.actionQuit
                            }
                            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
                                startForegroundService(quitIntent)
                            } else {
                                startService(quitIntent)
                            }
                        } catch (e: Throwable) {
                            Log.w("DlBits", "quitApp failed", e)
                            stopService(Intent(applicationContext, DownloadService::class.java))
                        }
                        finishAffinity()
                    }
                    result.success(null)
                } else if (call.method == "setBackgroundService") {
                    val active = call.argument<Boolean>("active") ?: false
                    val title = call.argument<String>("title") ?: "DlBits"
                    val text = call.argument<String>("text") ?: "Downloads running in background"
                    val progress = call.argument<Int>("progress") ?: -1
                    val serverUrl = call.argument<String>("serverUrl") ?: ""
                    val serverToken = call.argument<String>("serverToken") ?: ""
                    mainHandler.post {
                        try {
                            if (active) {
                                pendingServiceTitle = title
                                pendingServiceText = text
                                pendingServiceProgress = progress
                                val canPost = Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU ||
                                    checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS) ==
                                        android.content.pm.PackageManager.PERMISSION_GRANTED
                                startDownloadService(title, text, progress, serverUrl, serverToken)
                                if (!canPost) {
                                    requestNotificationPermissionIfNeeded()
                                }
                            } else {
                                pendingServiceTitle = null
                                pendingServiceText = null
                                pendingServiceProgress = -1
                                stopService(Intent(applicationContext, DownloadService::class.java))
                            }
                        } catch (e: Throwable) {
                            Log.w("DlBits", "setBackgroundService failed", e)
                        }
                    }
                    result.success(null)
                } else if (call.method == "requestBatteryExemption") {
                    var exempt = false
                    if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
                        try {
                            val pm = getSystemService(android.content.Context.POWER_SERVICE) as android.os.PowerManager
                            exempt = pm.isIgnoringBatteryOptimizations(packageName)
                            if (!exempt) {
                                val intent = Intent(android.provider.Settings.ACTION_REQUEST_IGNORE_BATTERY_OPTIMIZATIONS)
                                intent.data = Uri.parse("package:$packageName")
                                intent.addFlags(Intent.FLAG_ACTIVITY_NEW_TASK)
                                startActivity(intent)
                            }
                        } catch (e: Throwable) {
                            Log.w("DlBits", "Battery exemption request failed", e)
                        }
                    }
                    result.success(exempt)
                } else if (call.method == "consumeSharedInput") {
                    val value = pendingSharedInput
                    pendingSharedInput = null
                    result.success(value)
                } else if (call.method == "getPaths") {
                    executor.execute {
                        var ytdlpErr: String? = null
                        if (!toolsInitialized) {
                            var ytOK = false
                            try {
                                YoutubeDL.getInstance().init(applicationContext)
                                ytOK = true
                            } catch (e: Throwable) {
                                ytdlpErr = "YoutubeDL init: ${e.message ?: e.javaClass.simpleName}"
                                Log.e("DlBits", ytdlpErr!!, e)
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
                        }
                        val payload = DownloadService.resolveRuntimePayload(applicationContext, ytdlpErr)
                        mainHandler.post { result.success(payload) }
                    }
                } else if (call.method == "updateYtDlp") {
                    val channelName = call.argument<String>("channel") ?: "stable"
                    executor.execute {
                        try {
                            if (!toolsInitialized) {
                                YoutubeDL.getInstance().init(applicationContext)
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
                                toolsInitialized = true
                            }
                            val channel = if (channelName == "nightly") {
                                YoutubeDL.UpdateChannel.NIGHTLY
                            } else {
                                YoutubeDL.UpdateChannel.STABLE
                            }
                            val prefs = applicationContext.getSharedPreferences("youtubedl-android", 0)
                            val prevVersion = prefs.getString("dlpVersion", null)
                            val status = YoutubeDL.getInstance().updateYoutubeDL(applicationContext, channel)
                            if (status == null && prevVersion != null) {
                                prefs.edit().putString("dlpVersion", prevVersion).apply()
                            }
                            val name = status?.name ?: "DONE"
                            val updatedVersion = prefs
                                .getString("dlpVersion", null)
                                .orEmpty()
                            mainHandler.post {
                                result.success(mapOf("status" to name, "version" to updatedVersion))
                            }
                        } catch (e: Throwable) {
                            val msg = e.message ?: "failed to update yt-dlp"
                            mainHandler.post {
                                result.error("UPDATE_FAILED", msg, null)
                            }
                        }
                    }
                } else if (call.method == "getSystemAccentColor") {
                    if (android.os.Build.VERSION.SDK_INT >= android.os.Build.VERSION_CODES.S) {
                        result.success(getColor(android.R.color.system_accent1_500))
                    } else {
                        result.success(null)
                    }
                } else {
                    result.notImplemented()
                }
            }
    }

    override fun onDestroy() {
        DownloadService.quitListener = null
        executor.shutdownNow()
        super.onDestroy()
    }
}
