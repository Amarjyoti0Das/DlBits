package dev.amarjyoti.dlbits

import android.content.Intent
import android.util.Log

internal object DownloadActionDispatcher {
    fun endpointForAction(action: String?): String? {
        return when (action) {
            DownloadService.ACTION_PAUSE -> "pause"
            DownloadService.ACTION_RESUME -> "resume"
            DownloadService.ACTION_CANCEL -> "cancel"
            else -> null
        }
    }

    fun resolveTargetId(intent: Intent, fallbackId: String): String {
        return intent.getStringExtra(DownloadService.EXTRA_DOWNLOAD_ID) ?: fallbackId
    }

    fun dispatch(
        serverUrl: String,
        serverToken: String,
        targetId: String,
        endpoint: String,
        onComplete: () -> Unit,
    ) {
        if (targetId.isEmpty() || serverUrl.isEmpty()) {
            return
        }
        try {
            DownloadServerSupport.sendDownloadAction(serverUrl, serverToken, targetId, endpoint)
            onComplete()
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "notification action $endpoint failed", e)
        }
    }
}
