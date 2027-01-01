package dev.amarjyoti.dlbits

import android.app.Notification
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.os.Build

internal data class DownloadNotificationState(
    val title: String,
    val contentText: String,
    val subText: String,
    val bigText: String,
    val activeCount: Int,
    val progress: Int,
    val primaryId: String,
    val primaryStatus: String,
)

internal object DownloadNotificationBuilder {
    fun build(
        context: Context,
        channelId: String,
        state: DownloadNotificationState,
    ): Notification {
        val launchIntent = context.packageManager.getLaunchIntentForPackage(context.packageName)
        val piFlags = PendingIntent.FLAG_UPDATE_CURRENT or PendingIntent.FLAG_IMMUTABLE
        val pendingIntent = if (launchIntent != null) {
            PendingIntent.getActivity(context, 0, launchIntent, piFlags)
        } else {
            null
        }
        val builder = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            Notification.Builder(context, channelId)
        } else {
            @Suppress("DEPRECATION")
            Notification.Builder(context)
        }
        val isDownloading = state.primaryId.isNotEmpty() &&
            (state.primaryStatus == DownloadConstants.STATUS_ACTIVE || state.primaryStatus == DownloadConstants.STATUS_PROBING)
        builder.setSmallIcon(R.drawable.ic_stat_dlbits)
            .setContentTitle(state.title)
            .setContentText(state.contentText)
            .setShowWhen(false)
            .setCategory(if (isDownloading) Notification.CATEGORY_PROGRESS else Notification.CATEGORY_SERVICE)
            .setOnlyAlertOnce(true)
            .setAutoCancel(false)
            .setOngoing(true)
        if (state.subText.isNotBlank()) {
            builder.setSubText(state.subText)
        }
        if (state.activeCount > 0) {
            builder.setNumber(state.activeCount)
        }
        if (state.bigText.isNotBlank()) {
            builder.setStyle(Notification.BigTextStyle().bigText(state.bigText))
        }
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            builder.setForegroundServiceBehavior(Notification.FOREGROUND_SERVICE_IMMEDIATE)
        }
        val repostIntent = Intent(context, DownloadService::class.java).apply {
            action = DownloadService.ACTION_REPOST
        }
        builder.setDeleteIntent(PendingIntent.getService(context, 12, repostIntent, piFlags))
        if (state.primaryId.isNotEmpty()) {
            if (state.progress >= 0) {
                builder.setProgress(100, state.progress.coerceIn(0, 100), false)
            } else if (state.primaryStatus != DownloadConstants.STATUS_PAUSED) {
                builder.setProgress(0, 0, true)
            } else {
                builder.setProgress(0, 0, false)
            }
        } else {
            builder.setProgress(0, 0, false)
        }
        builder.setVisibility(Notification.VISIBILITY_PRIVATE)
        if (pendingIntent != null) {
            builder.setContentIntent(pendingIntent)
        }
        if (state.primaryId.isNotEmpty()) {
            if (state.primaryStatus == DownloadConstants.STATUS_ACTIVE || state.primaryStatus == DownloadConstants.STATUS_PROBING) {
                val pauseIntent = Intent(context, DownloadService::class.java).apply {
                    action = DownloadService.ACTION_PAUSE
                    putExtra(DownloadService.EXTRA_DOWNLOAD_ID, state.primaryId)
                }
                builder.addAction(
                    android.R.drawable.ic_media_pause,
                    DownloadConstants.LABEL_PAUSE,
                    PendingIntent.getService(context, 10, pauseIntent, piFlags),
                )
            } else if (state.primaryStatus == DownloadConstants.STATUS_PAUSED) {
                val resumeIntent = Intent(context, DownloadService::class.java).apply {
                    action = DownloadService.ACTION_RESUME
                    putExtra(DownloadService.EXTRA_DOWNLOAD_ID, state.primaryId)
                }
                builder.addAction(
                    android.R.drawable.ic_media_play,
                    DownloadConstants.LABEL_RESUME,
                    PendingIntent.getService(context, 14, resumeIntent, piFlags),
                )
            }
            val cancelIntent = Intent(context, DownloadService::class.java).apply {
                action = DownloadService.ACTION_CANCEL
                putExtra(DownloadService.EXTRA_DOWNLOAD_ID, state.primaryId)
            }
            builder.addAction(
                android.R.drawable.ic_menu_close_clear_cancel,
                DownloadConstants.LABEL_CANCEL,
                PendingIntent.getService(context, 11, cancelIntent, piFlags),
            )
        }
        val quitIntent = Intent(context, DownloadService::class.java).apply {
            action = DownloadService.ACTION_QUIT
        }
        builder.addAction(
            android.R.drawable.ic_lock_power_off,
            DownloadConstants.LABEL_QUIT,
            PendingIntent.getService(context, 13, quitIntent, piFlags),
        )
        return builder.build().also {
            it.flags = it.flags or Notification.FLAG_ONGOING_EVENT or Notification.FLAG_NO_CLEAR
        }
    }
}
