package dev.amarjyoti.dlbits

import android.app.AlarmManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build
import android.os.SystemClock
import android.util.Log

internal object DownloadRestartAlarm {
    private const val RESTART_REQUEST_CODE = 1003

    fun buildKeepAliveIntent(context: Context, state: PersistedServiceState): Intent {
        return Intent(context.applicationContext, DownloadService::class.java).apply {
            putExtra("title", state.title)
            putExtra("text", state.text)
            putExtra("progress", state.progress)
            putExtra("serverUrl", state.serverUrl)
            putExtra("config_path", state.configPath)
            putExtra("download_dir", state.downloadDir)
            putExtra("rpc_url", state.rpcUrl)
        }
    }

    private fun pendingIntent(context: Context, state: PersistedServiceState): PendingIntent {
        val flags = PendingIntent.FLAG_UPDATE_CURRENT or
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) PendingIntent.FLAG_IMMUTABLE else 0
        val intent = buildKeepAliveIntent(context, state)
        return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            PendingIntent.getForegroundService(context.applicationContext, RESTART_REQUEST_CODE, intent, flags)
        } else {
            PendingIntent.getService(context.applicationContext, RESTART_REQUEST_CODE, intent, flags)
        }
    }

    fun cancel(context: Context, state: PersistedServiceState) {
        try {
            val am = context.getSystemService(Context.ALARM_SERVICE) as AlarmManager
            am.cancel(pendingIntent(context, state))
        } catch (_: Throwable) {
        }
    }

    fun schedule(context: Context, state: PersistedServiceState) {
        try {
            val am = context.getSystemService(Context.ALARM_SERVICE) as AlarmManager
            val triggerAt = SystemClock.elapsedRealtime() + 1000L
            if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.M) {
                am.setAndAllowWhileIdle(AlarmManager.ELAPSED_REALTIME_WAKEUP, triggerAt, pendingIntent(context, state))
            } else {
                am.set(AlarmManager.ELAPSED_REALTIME_WAKEUP, triggerAt, pendingIntent(context, state))
            }
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "scheduleRestartAlarm failed", e)
        }
    }
}
