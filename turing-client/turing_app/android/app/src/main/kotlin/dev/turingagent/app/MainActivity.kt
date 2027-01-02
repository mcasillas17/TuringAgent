package dev.turingagent.app

import android.app.UiModeManager
import android.os.Build
import io.flutter.embedding.android.FlutterActivity
import io.flutter.embedding.engine.FlutterEngine
import io.flutter.plugin.common.MethodChannel

class MainActivity : FlutterActivity() {
    private var themeChannel: MethodChannel? = null

    override fun configureFlutterEngine(flutterEngine: FlutterEngine) {
        super.configureFlutterEngine(flutterEngine)
        themeChannel?.setMethodCallHandler(null)
        themeChannel = MethodChannel(
            flutterEngine.dartExecutor.binaryMessenger,
            THEME_CHANNEL,
        ).also { channel ->
            channel.setMethodCallHandler { call, result ->
                if (call.method != METHOD_SET_APPLICATION_NIGHT_MODE) {
                    result.notImplemented()
                    return@setMethodCallHandler
                }
                val mode = (call.arguments as? Map<*, *>)?.get(ARG_MODE) as? String
                val nightMode = when (mode) {
                    "dark" -> UiModeManager.MODE_NIGHT_YES
                    "light" -> UiModeManager.MODE_NIGHT_NO
                    "system" -> UiModeManager.MODE_NIGHT_AUTO
                    else -> {
                        result.error(
                            "INVALID_ARGUMENT",
                            "Unsupported theme mode: $mode",
                            null,
                        )
                        return@setMethodCallHandler
                    }
                }
                if (Build.VERSION.SDK_INT < Build.VERSION_CODES.S) {
                    result.success(false)
                    return@setMethodCallHandler
                }
                val uiModeManager = getSystemService(UiModeManager::class.java)
                if (uiModeManager == null) {
                    result.success(false)
                    return@setMethodCallHandler
                }
                try {
                    uiModeManager.setApplicationNightMode(nightMode)
                    result.success(true)
                } catch (e: RuntimeException) {
                    result.error("SET_NIGHT_MODE_FAILED", e.message, null)
                }
            }
        }
    }

    override fun cleanUpFlutterEngine(flutterEngine: FlutterEngine) {
        themeChannel?.setMethodCallHandler(null)
        themeChannel = null
        super.cleanUpFlutterEngine(flutterEngine)
    }

    companion object {
        private const val THEME_CHANNEL = "dev.turingagent.app/theme"
        private const val METHOD_SET_APPLICATION_NIGHT_MODE = "setApplicationNightMode"
        private const val ARG_MODE = "mode"
    }
}
