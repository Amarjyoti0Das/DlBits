package dev.amarjyoti.dlbits

import android.content.Context
import android.content.SharedPreferences
import android.util.Log

internal data class PersistedServiceState(
    val title: String = DownloadConstants.APP_NAME,
    val text: String = "Ready",
    val progress: Int = -1,
    val serverUrl: String = "",
    val configPath: String = "",
    val downloadDir: String = "",
    val rpcUrl: String = "",
)

internal class DownloadServicePrefs(private val context: Context) {
    private fun prefs(): SharedPreferences =
        context.getSharedPreferences(DownloadConstants.PREFS_SERVICE, Context.MODE_PRIVATE)

    fun load(): PersistedServiceState {
        return try {
            val p = prefs()
            PersistedServiceState(
                title = p.getString(KEY_TITLE, null)?.takeIf { it.isNotBlank() } ?: DownloadConstants.APP_NAME,
                text = p.getString(KEY_TEXT, null)?.takeIf { it.isNotBlank() } ?: "Ready",
                progress = p.getInt(KEY_PROGRESS, -1),
                serverUrl = p.getString(KEY_SERVER_URL, "")?.trim() ?: "",
                configPath = p.getString(KEY_CONFIG_PATH, "")?.trim() ?: "",
                downloadDir = p.getString(KEY_DOWNLOAD_DIR, "")?.trim() ?: "",
                rpcUrl = p.getString(KEY_RPC_URL, "")?.trim() ?: "",
            )
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "loadPersistedState failed", e)
            PersistedServiceState()
        }
    }

    fun save(state: PersistedServiceState) {
        try {
            prefs().edit()
                .putString(KEY_TITLE, state.title)
                .putString(KEY_TEXT, state.text)
                .putInt(KEY_PROGRESS, state.progress)
                .putString(KEY_SERVER_URL, state.serverUrl)
                .putString(KEY_CONFIG_PATH, state.configPath)
                .putString(KEY_DOWNLOAD_DIR, state.downloadDir)
                .putString(KEY_RPC_URL, state.rpcUrl)
                .remove(KEY_SERVER_TOKEN)
                .remove(KEY_RPC_SECRET)
                .apply()
        } catch (e: Throwable) {
            Log.w(DownloadConstants.APP_NAME, "savePersistedState failed", e)
        }
    }

    companion object {
        private const val KEY_TITLE = "last_title"
        private const val KEY_TEXT = "last_text"
        private const val KEY_PROGRESS = "last_progress"
        private const val KEY_SERVER_URL = "server_url"
        private const val KEY_SERVER_TOKEN = "server_token"
        private const val KEY_CONFIG_PATH = "config_path"
        private const val KEY_DOWNLOAD_DIR = "download_dir"
        private const val KEY_RPC_URL = "rpc_url"
        private const val KEY_RPC_SECRET = "rpc_secret"
    }
}
