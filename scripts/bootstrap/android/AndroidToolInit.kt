package dev.amarjyoti.dlbits

import android.content.Context
import android.util.Log
import com.yausername.aria2c.Aria2c
import com.yausername.ffmpeg.FFmpeg
import com.yausername.youtubedl_android.YoutubeDL
import java.io.File

object AndroidToolInit {
    @Volatile
    private var initialized: Boolean = false

    @Synchronized
    fun ensureInitialized(context: Context): String? {
        if (initialized) {
            return null
        }
        val appCtx = context.applicationContext
        var ytdlpErr: String? = null
        var ytOK = false
        try {
            YoutubeDL.getInstance().init(appCtx)
            installBundledYtDlpIfNewer(appCtx)
            ytOK = true
        } catch (e: Throwable) {
            ytdlpErr = "YoutubeDL init: ${e.message ?: e.javaClass.simpleName}"
            Log.e(DownloadConstants.APP_NAME, ytdlpErr, e)
        }
        initCompanionTools(appCtx)
        initialized = ytOK
        return ytdlpErr
    }

    @Synchronized
    fun ensureInitializedOrThrow(context: Context) {
        if (initialized) {
            return
        }
        val appCtx = context.applicationContext
        YoutubeDL.getInstance().init(appCtx)
        installBundledYtDlpIfNewer(appCtx)
        initCompanionTools(appCtx)
        initialized = true
    }

    internal fun isVersionNewer(candidate: String, current: String): Boolean {
        val candParts = parseVersionParts(candidate)
        if (candParts.isEmpty()) {
            return false
        }
        val currParts = parseVersionParts(current)
        if (currParts.isEmpty()) {
            return true
        }
        val maxLen = maxOf(candParts.size, currParts.size)
        for (i in 0 until maxLen) {
            val c = candParts.getOrElse(i) { 0L }
            val cur = currParts.getOrElse(i) { 0L }
            if (c != cur) {
                return c > cur
            }
        }
        return false
    }

    private fun parseVersionParts(raw: String): List<Long> {
        val cleaned = raw.trim().removePrefix("v")
        if (cleaned.isEmpty()) {
            return emptyList()
        }
        return cleaned.split('.').mapNotNull { segment ->
            val digits = segment.takeWhile { it.isDigit() }
            digits.toLongOrNull()
        }
    }

    private fun installBundledYtDlpIfNewer(appCtx: Context) {
        try {
            val bundledVersion = try {
                appCtx.assets.open(DownloadConstants.ASSET_YTDLP_VERSION).bufferedReader().use { it.readText().trim() }
            } catch (_: Throwable) {
                return
            }
            if (bundledVersion.isEmpty()) {
                return
            }
            val prefs = appCtx.getSharedPreferences(DownloadConstants.PREFS_YOUTUBEDL, Context.MODE_PRIVATE)
            val installedVersion = prefs.getString(DownloadConstants.KEY_YTDLP_VERSION, null).orEmpty().trim()
            val targetFile = File(File(appCtx.noBackupFilesDir, "youtubedl-android"), DownloadConstants.YTDLP_SCRIPT_REL)
            if (targetFile.exists() && !isVersionNewer(bundledVersion, installedVersion)) {
                return
            }
            val parent = targetFile.parentFile ?: return
            if (!parent.exists()) {
                parent.mkdirs()
            }
            val tmpFile = File(parent, "${targetFile.name}.tmp")
            appCtx.assets.open(DownloadConstants.ASSET_YTDLP_BIN).use { input ->
                tmpFile.outputStream().use { output ->
                    input.copyTo(output)
                }
            }
            if (tmpFile.length() <= 0L) {
                tmpFile.delete()
                return
            }
            tmpFile.setExecutable(true, false)
            if (targetFile.exists() && !tmpFile.renameTo(targetFile)) {
                tmpFile.copyTo(targetFile, overwrite = true)
                targetFile.setExecutable(true, false)
                tmpFile.delete()
            } else if (!targetFile.exists() && !tmpFile.renameTo(targetFile)) {
                tmpFile.delete()
                return
            }
            prefs.edit().putString(DownloadConstants.KEY_YTDLP_VERSION, bundledVersion).apply()
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "Bundled yt-dlp install skipped: ${e.message ?: e.javaClass.simpleName}")
        }
    }

    private fun initCompanionTools(appCtx: Context) {
        try {
            FFmpeg.getInstance().init(appCtx)
        } catch (e: Throwable) {
            Log.e(DownloadConstants.APP_NAME, "FFmpeg init failed", e)
        }
        try {
            Aria2c.getInstance().init(appCtx)
        } catch (e: Throwable) {
            Log.e(DownloadConstants.APP_NAME, "Aria2c init failed", e)
        }
    }
}
