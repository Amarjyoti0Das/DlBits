package dev.amarjyoti.dlbits

import android.content.Intent
import android.net.Uri
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.provider.OpenableColumns
import android.util.Log
import android.view.Display
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel
import java.io.File
import java.util.concurrent.Executors

class MainActivity : FlutterActivity() {
    private val channelName = DownloadConstants.RUNTIME_CHANNEL
    private val executor = Executors.newSingleThreadExecutor()
    private val mainHandler = Handler(Looper.getMainLooper())
    private var methodChannel: MethodChannel? = null
    @Volatile
    private var pendingSharedInput: String? = null
    @Volatile
    private var pendingServiceText: String? = null
    @Volatile
    private var pendingServiceTitle: String? = null
    @Volatile
    private var pendingServiceProgress: Int = -1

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
            Log.w(DownloadConstants.APP_NAME, "Failed to request POST_NOTIFICATIONS", e)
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
                startDownloadService(pendingServiceTitle ?: DownloadConstants.APP_NAME, text, pendingServiceProgress)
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
            DownloadServerSupport.startServiceCompat(this, svcIntent)
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "startDownloadService failed", e)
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
        if (uri.scheme?.lowercase() != "content") {
            Log.w(DownloadConstants.APP_NAME, "Rejected non-content shared URI scheme: ${uri.scheme}")
            return null
        }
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
            } else {
                pruneSharedCache(dir)
            }
            val uniqueName = "${System.currentTimeMillis()}_$fileName"
            val target = File(dir, uniqueName)
            val maxBytes = DownloadConstants.MAX_SHARED_FILE_BYTES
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
            Log.e(DownloadConstants.APP_NAME, "Failed to copy shared file", e)
            null
        }
    }

    private fun pruneSharedCache(dir: File) {
        try {
            val cutoff = System.currentTimeMillis() - 60L * 60L * 1000L
            val files = dir.listFiles()?.filter { it.isFile } ?: return
            val remaining = mutableListOf<File>()
            for (f in files) {
                if (f.lastModified() < cutoff) {
                    f.delete()
                } else {
                    remaining.add(f)
                }
            }
            if (remaining.size >= 10) {
                remaining.sortBy { it.lastModified() }
                for (i in 0..(remaining.size - 10)) {
                    remaining[i].delete()
                }
            }
        } catch (_: Throwable) {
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
        channel.setMethodCallHandler(
            PlatformChannelHandler(
                activity = this,
                executor = executor,
                mainHandler = mainHandler,
                consumeSharedInput = {
                    val value = pendingSharedInput
                    pendingSharedInput = null
                    value
                },
                onSetBackgroundService = { active, title, text, progress, serverUrl, serverToken ->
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
                        Log.w(DownloadConstants.APP_NAME, "setBackgroundService failed", e)
                    }
                },
            ),
        )
    }

    override fun onDestroy() {
        DownloadService.quitListener = null
        executor.shutdownNow()
        super.onDestroy()
    }
}
