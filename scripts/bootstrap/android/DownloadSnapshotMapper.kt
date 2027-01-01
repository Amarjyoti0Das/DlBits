package dev.amarjyoti.dlbits

import kotlin.math.roundToInt
import org.json.JSONObject

internal data class MappedSnapshotState(
    val hasActiveJobs: Boolean,
    val activeIds: List<String>,
    val notification: DownloadNotificationState,
)

internal object DownloadSnapshotMapper {
    fun map(root: JSONObject): MappedSnapshotState? {
        val stats = root.optJSONObject("stats") ?: return null
        val runningCount = stats.optInt("active_count", 0)
        val queuedCount = stats.optInt("queued_count", 0)
        val activeCount = runningCount + queuedCount
        val totalSpeed = stats.optLong("download_speed", 0L)
        val downloads = root.optJSONArray("downloads")
        var primary: JSONObject? = null
        var pausedPrimary: JSONObject? = null
        var pausedCount = 0
        val activeIds = mutableListOf<String>()
        if (downloads != null) {
            for (i in 0 until downloads.length()) {
                val item = downloads.optJSONObject(i) ?: continue
                val status = item.optString("status")
                val itemId = item.optString("id")
                if (status == DownloadConstants.STATUS_ACTIVE || status == DownloadConstants.STATUS_PROBING) {
                    if (itemId.isNotEmpty()) {
                        activeIds.add(itemId)
                    }
                    if (primary == null || primary.optString("status") == DownloadConstants.STATUS_QUEUED) {
                        primary = item
                    }
                } else if (status == DownloadConstants.STATUS_QUEUED) {
                    if (itemId.isNotEmpty()) {
                        activeIds.add(itemId)
                    }
                    if (primary == null) {
                        primary = item
                    }
                } else if (status == DownloadConstants.STATUS_PAUSED) {
                    pausedCount++
                    if (pausedPrimary == null) {
                        pausedPrimary = item
                    }
                }
            }
        }
        if (activeCount <= 0) {
            if (pausedPrimary != null) {
                return MappedSnapshotState(
                    hasActiveJobs = false,
                    activeIds = activeIds,
                    notification = mapPaused(pausedPrimary, pausedCount),
                )
            }
            return MappedSnapshotState(
                hasActiveJobs = false,
                activeIds = activeIds,
                notification = DownloadNotificationState(
                    title = DownloadConstants.APP_NAME,
                    contentText = "Ready",
                    subText = "",
                    bigText = "",
                    activeCount = 0,
                    progress = -1,
                    primaryId = "",
                    primaryStatus = "",
                ),
            )
        }
        return MappedSnapshotState(
            hasActiveJobs = true,
            activeIds = activeIds,
            notification = mapActive(primary, runningCount, queuedCount, activeCount, totalSpeed),
        )
    }

    private fun computeProgress(rawProgress: Double, completedBytes: Long, totalBytes: Long): Int {
        val clean = if (rawProgress.isNaN()) 0.0 else rawProgress
        return when {
            clean > 0.0 -> clean.coerceIn(0.0, 100.0).roundToInt()
            totalBytes > 0 && completedBytes > 0 ->
                (completedBytes.toDouble() * 100.0 / totalBytes.toDouble()).coerceIn(0.0, 100.0).roundToInt()
            totalBytes > 0 -> 0
            else -> -1
        }
    }

    private fun mapPaused(pausedPrimary: JSONObject, pausedCount: Int): DownloadNotificationState {
        val title = pausedPrimary.optString("title").ifBlank { pausedPrimary.optString("source") }.ifBlank { DownloadConstants.APP_NAME }
        val completedBytes = pausedPrimary.optLong("completed_bytes", 0L)
        val totalBytes = pausedPrimary.optLong("total_bytes", 0L)
        val progress = computeProgress(pausedPrimary.optDouble("progress", 0.0), completedBytes, totalBytes)
        val subText = if (pausedCount > 1) "$pausedCount paused" else "Paused"
        val parts = mutableListOf<String>()
        if (progress >= 0) {
            parts.add("$progress%")
        }
        if (totalBytes > 0) {
            parts.add("${formatBytes(completedBytes)} / ${formatBytes(totalBytes)}")
        } else if (completedBytes > 0) {
            parts.add(formatBytes(completedBytes))
        }
        val text = if (parts.isNotEmpty()) parts.joinToString(" \u00b7 ") else "Tap Resume to continue"
        val bigLines = mutableListOf(text)
        if (pausedCount > 1) {
            bigLines.add("+${pausedCount - 1} more paused")
        }
        return DownloadNotificationState(
            title = title,
            contentText = text,
            subText = subText,
            bigText = bigLines.joinToString("\n"),
            activeCount = 0,
            progress = progress,
            primaryId = pausedPrimary.optString("id"),
            primaryStatus = DownloadConstants.STATUS_PAUSED,
        )
    }

    private fun mapActive(
        primary: JSONObject?,
        runningCount: Int,
        queuedCount: Int,
        activeCount: Int,
        totalSpeed: Long,
    ): DownloadNotificationState {
        val title = if (primary != null) {
            primary.optString("title").ifBlank { primary.optString("source") }.ifBlank { DownloadConstants.APP_NAME }
        } else {
            "$activeCount downloads running"
        }
        val isMerging = primary?.optBoolean("is_merging", false) ?: false
        val mergeProgress = if (primary != null && primary.has("merge_progress") && !primary.isNull("merge_progress")) {
            primary.optDouble("merge_progress", 0.0)
                .let { if (it.isNaN()) -1.0 else it }
                .let { if (it < 0.0) -1 else it.coerceIn(0.0, 100.0).roundToInt() }
        } else {
            -1
        }
        val completedBytes = primary?.optLong("completed_bytes", 0L) ?: 0L
        val totalBytes = primary?.optLong("total_bytes", 0L) ?: 0L
        val progress = when {
            isMerging && mergeProgress >= 0 -> mergeProgress
            isMerging -> -1
            primary != null -> computeProgress(primary.optDouble("progress", 0.0), completedBytes, totalBytes)
            else -> -1
        }
        val speed = primary?.optLong("download_speed", 0L) ?: 0L
        val displaySpeed = if (activeCount > 1 && totalSpeed > speed) totalSpeed else speed
        val etaNanos = primary?.optLong("eta", 0L) ?: 0L
        val status = primary?.optString("status") ?: ""
        val subParts = mutableListOf<String>()
        if (isMerging) {
            subParts.add("Merging")
        } else if (runningCount > 0) {
            subParts.add("$runningCount active")
        }
        if (queuedCount > 0) {
            subParts.add("$queuedCount queued")
        }
        val parts = mutableListOf<String>()
        if (isMerging) {
            parts.add(if (mergeProgress >= 0) "Merging audio and video \u00b7 $mergeProgress%" else "Merging audio and video\u2026")
        } else {
            if (progress >= 0) {
                parts.add("$progress%")
            } else if (status == DownloadConstants.STATUS_QUEUED) {
                parts.add("Queued")
            } else if (status == DownloadConstants.STATUS_PROBING) {
                parts.add("Preparing\u2026")
            } else {
                parts.add("Starting\u2026")
            }
            if (displaySpeed > 0) {
                parts.add(formatSpeed(displaySpeed))
            }
            if (etaNanos > 0 && (status == DownloadConstants.STATUS_ACTIVE || status == DownloadConstants.STATUS_PROBING)) {
                parts.add("ETA ${formatEta(etaNanos)}")
            }
        }
        val text = parts.joinToString(" \u00b7 ")
        val bigLines = mutableListOf(text)
        if (!isMerging && totalBytes > 0) {
            bigLines.add("${formatBytes(completedBytes)} / ${formatBytes(totalBytes)}")
        } else if (!isMerging && completedBytes > 0) {
            bigLines.add("${formatBytes(completedBytes)} downloaded")
        }
        if (activeCount > 1) {
            bigLines.add("+${activeCount - 1} more download${if (activeCount - 1 == 1) "" else "s"}")
        }
        return DownloadNotificationState(
            title = title,
            contentText = text,
            subText = subParts.joinToString(" \u00b7 "),
            bigText = bigLines.joinToString("\n"),
            activeCount = activeCount,
            progress = progress,
            primaryId = primary?.optString("id") ?: "",
            primaryStatus = status,
        )
    }
}
