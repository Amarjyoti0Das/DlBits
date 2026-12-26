package dev.amarjyoti.dlbits

import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.ServiceConnection
import android.os.IBinder
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    private var service: DownloadService? = null
    private var bound = false

    private val connection = object : ServiceConnection {
        override fun onServiceConnected(name: ComponentName?, binder: IBinder?) {
            service = (binder as? DownloadService.LocalBinder)?.getService()
            bound = true
        }

        override fun onServiceDisconnected(name: ComponentName?) {
            service = null
            bound = false
        }
    }

    override fun onStart() {
        super.onStart()
        val intent = Intent(this, DownloadService::class.java)
        bindService(intent, connection, Context.BIND_AUTO_CREATE)
    }

    override fun onStop() {
        if (bound) {
            unbindService(connection)
            bound = false
        }
        super.onStop()
    }

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        MethodChannel(flutterEngine.dartExecutor.binaryMessenger, "dev.amarjyoti.dlbits/runtime")
            .setMethodCallHandler { call, result ->
                when (call.method) {
                    "ensureLocalServer" -> {
                        val svc = service
                        if (svc == null) {
                            result.error("UNAVAILABLE", "DownloadService not bound yet", null)
                            return@setMethodCallHandler
                        }
                        svc.ensureLocalServer().whenComplete { ep, err ->
                            runOnUiThread {
                                if (err != null || ep == null) {
                                    result.error("FAILED", err?.message ?: "daemon failed to start", null)
                                } else {
                                    result.success(mapOf("url" to ep.url, "token" to ep.token))
                                }
                            }
                        }
                    }
                    else -> result.notImplemented()
                }
            }
    }
}
