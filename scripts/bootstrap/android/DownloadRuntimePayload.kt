package dev.amarjyoti.dlbits

import android.content.Context
import android.os.Environment
import java.io.File

internal fun resolveDownloadRuntimePayload(context: Context, ytdlpErr: String? = null): HashMap<String, String> {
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
    val ytdlpScript = File(baseDir, DownloadConstants.YTDLP_SCRIPT_REL)
    val certFile = File(pythonUsr, "etc/tls/cert.pem")
    val ldPaths = listOf(
        nativeLibDir,
        File(pythonUsr, "lib").absolutePath,
        File(ffmpegUsr, "lib").absolutePath,
        File(aria2Usr, "lib").absolutePath,
    ).joinToString(":")
    val payload = HashMap<String, String>()
    payload["executable"] = "$nativeLibDir/${DownloadConstants.BIN_LIB_DLBITS}"
    payload["filesDir"] = context.filesDir.absolutePath
    payload["downloadDir"] = downloadDir.absolutePath
    payload["cacheDir"] = context.cacheDir.absolutePath
    val pythonBin = File(nativeLibDir, DownloadConstants.BIN_LIB_PYTHON)
    val ffmpegBin = File(nativeLibDir, DownloadConstants.BIN_LIB_FFMPEG)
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
        if (!pythonBin.exists()) reasons.add("missing ${DownloadConstants.BIN_LIB_PYTHON}")
        if (!ytdlpScript.exists()) reasons.add("missing ${ytdlpScript.name}")
        payload["ytdlpError"] = reasons.joinToString("; ")
    }
    if (ffmpegBin.exists()) {
        payload["ffmpegBin"] = ffmpegBin.absolutePath
        payload["ldLibraryPath"] = ldPaths
    }
    val aria2Bin = File(nativeLibDir, DownloadConstants.BIN_LIB_ARIA2C)
    if (aria2Bin.exists()) {
        payload["aria2Bin"] = aria2Bin.absolutePath
        payload["ldLibraryPath"] = ldPaths
    }
    val qjsBin = File(nativeLibDir, DownloadConstants.BIN_LIB_QJS)
    if (qjsBin.exists()) {
        payload["qjsBin"] = qjsBin.absolutePath
        payload["ldLibraryPath"] = ldPaths
    }
    return payload
}
