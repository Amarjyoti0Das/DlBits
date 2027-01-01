package dev.amarjyoti.dlbits

import java.net.URL

internal fun formatBytes(bytes: Long): String {
    if (bytes <= 0L) {
        return "0 B"
    }
    val units = arrayOf("B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB")
    var v = bytes.toDouble()
    var idx = 0
    while (v >= 1024.0 && idx < units.lastIndex) {
        v /= 1024.0
        idx++
    }
    return if (idx == 0) "$bytes ${units[idx]}" else String.format("%.1f %s", v, units[idx])
}

internal fun formatSpeed(bytesPerSec: Long): String {
    return "${formatBytes(bytesPerSec)}/s"
}

internal fun formatEta(nanos: Long): String {
    if (nanos <= 0L) {
        return "--"
    }
    val totalSec = (nanos / 1_000_000_000L).coerceAtLeast(1L)
    val d = totalSec / 86400L
    val h = (totalSec % 86400L) / 3600L
    val m = (totalSec % 3600L) / 60L
    val s = totalSec % 60L
    return when {
        d > 0 -> "${d}d${h.toString().padStart(2, '0')}h"
        h > 0 -> "${h}h${m.toString().padStart(2, '0')}m"
        m > 0 -> "${m}m${s.toString().padStart(2, '0')}s"
        else -> "${s}s"
    }
}

internal fun normalizeBaseUrl(raw: String): String {
    var value = raw.trim().trimEnd('/')
    if (value.endsWith(DownloadConstants.API_PREFIX)) {
        value = value.removeSuffix(DownloadConstants.API_PREFIX)
    }
    return value
}

internal fun isLoopbackServerUrl(raw: String): Boolean {
    val normalized = normalizeBaseUrl(raw)
    if (normalized.isEmpty()) {
        return false
    }
    return try {
        val host = URL(normalized).host.lowercase()
        host == DownloadConstants.LOOPBACK_IPV4 ||
            host == DownloadConstants.LOOPBACK_LOCALHOST ||
            host == DownloadConstants.LOOPBACK_IPV6 ||
            host == DownloadConstants.LOOPBACK_IPV6_BRACKETED
    } catch (_: Throwable) {
        false
    }
}
