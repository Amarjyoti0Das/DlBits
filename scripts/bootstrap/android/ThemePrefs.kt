package dev.amarjyoti.dlbits

import android.content.Context
import android.os.Build

internal object ThemePrefs {
    fun normalizeThemeToken(raw: String?, fallback: String): String {
        val cleaned = raw?.trim()?.lowercase()?.replace(Regex("[^a-z0-9_]"), "") ?: ""
        return cleaned.ifEmpty { fallback }
    }

    fun normalizeThemeMode(raw: String?): String {
        return when (normalizeThemeToken(raw, DownloadConstants.DEFAULT_THEME_MODE)) {
            "light" -> "light"
            "dark" -> "dark"
            else -> DownloadConstants.DEFAULT_THEME_MODE
        }
    }

    fun recordDesiredTheme(context: Context, rawTheme: String?, rawMode: String?) {
        val theme = normalizeThemeToken(rawTheme, DownloadConstants.DEFAULT_THEME)
        val mode = normalizeThemeMode(rawMode)
        context.getSharedPreferences(DownloadConstants.PREFS_UI, Context.MODE_PRIVATE)
            .edit()
            .putString("theme", theme)
            .putString("theme_mode", mode)
            .apply()
    }

    fun readSystemAccentColor(context: Context): Int? {
        return if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            context.getColor(android.R.color.system_accent1_500)
        } else {
            null
        }
    }

    fun readThemeAppearance(context: Context): Map<String, Any?> {
        val prefs = context.getSharedPreferences(DownloadConstants.PREFS_UI, Context.MODE_PRIVATE)
        val theme = normalizeThemeToken(
            prefs.getString("theme", DownloadConstants.DEFAULT_THEME),
            DownloadConstants.DEFAULT_THEME,
        )
        val mode = normalizeThemeMode(prefs.getString("theme_mode", DownloadConstants.DEFAULT_THEME_MODE))
        return mapOf(
            "theme" to theme,
            "themeMode" to mode,
            "systemAccentColor" to readSystemAccentColor(context),
        )
    }
}
