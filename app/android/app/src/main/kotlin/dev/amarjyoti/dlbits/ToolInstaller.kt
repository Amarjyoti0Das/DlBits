package dev.amarjyoti.dlbits

import android.content.Context
import com.yausername.aria2c.Aria2c
import com.yausername.ffmpeg.FFmpeg
import com.yausername.youtubedl_android.YoutubeDL

object ToolInstaller {
    @Volatile
    private var initialized = false

    @Synchronized
    fun ensureInitialized(context: Context) {
        if (initialized) return
        val appCtx = context.applicationContext
        YoutubeDL.getInstance().init(appCtx)
        FFmpeg.getInstance().init(appCtx)
        Aria2c.getInstance().init(appCtx)
        initialized = true
    }
}
