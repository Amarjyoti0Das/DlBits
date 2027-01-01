part of 'android_runtime.dart';

abstract final class _AndroidPlatformChannel {
  static const MethodChannel channel =
      MethodChannel(DlBitsAppIdentity.runtimeChannelName);

  static Future<bool> openExternalUrl(String rawUrl) async {
    final trimmed = rawUrl.trim();
    if (trimmed.isEmpty || RegExp(r'[\x00-\x20\x7f]').hasMatch(trimmed)) {
      return false;
    }
    final uri = Uri.tryParse(trimmed);
    if (uri == null || (uri.scheme != 'http' && uri.scheme != 'https')) {
      return false;
    }
    final normalized = uri.toString();
    try {
      if (Platform.isAndroid) {
        final opened = await channel.invokeMethod<bool>(
          DlBitsAppIdentity.methodOpenUrl,
          {'url': normalized},
        );
        return opened == true;
      }
      if (Platform.isLinux) {
        await Process.start(
          'xdg-open',
          <String>[normalized],
          mode: ProcessStartMode.detached,
        );
        return true;
      }
      if (Platform.isMacOS) {
        await Process.start(
          'open',
          <String>[normalized],
          mode: ProcessStartMode.detached,
        );
        return true;
      }
      if (Platform.isWindows) {
        await Process.start(
          'rundll32',
          <String>['url.dll,FileProtocolHandler', normalized],
          mode: ProcessStartMode.detached,
        );
        return true;
      }
    } catch (e) {
      debugPrint('failed to open external url $normalized: $e');
    }
    return false;
  }

  static Future<T?> _invoke<T>(String method, [Object? arguments]) async {
    if (!Platform.isAndroid) {
      return null;
    }
    try {
      return await channel.invokeMethod<T>(method, arguments);
    } on MissingPluginException {
      return null;
    } on PlatformException catch (e) {
      debugPrint('platform channel $method failed: ${e.code} ${e.message ?? ''}');
      return null;
    }
  }

  static Future<void> moveToBackground() async {
    await _invoke<void>(DlBitsAppIdentity.methodMoveTaskToBack);
  }

  static Future<Map<String, String>?> ensureLocalServer({
    String? configPath,
    String? downloadDir,
    String? rpcUrl,
    String? rpcSecret,
    Duration timeout = DlBitsTimings.androidPlatformChannelTimeout,
  }) async {
    if (!Platform.isAndroid) {
      return null;
    }
    try {
      final result = await channel
          .invokeMapMethod<String, String>(DlBitsAppIdentity.methodEnsureLocalServer, {
            if (configPath != null && configPath.trim().isNotEmpty)
              'configPath': configPath.trim(),
            if (downloadDir != null && downloadDir.trim().isNotEmpty)
              'downloadDir': downloadDir.trim(),
            if (rpcUrl != null && rpcUrl.trim().isNotEmpty)
              'rpcUrl': rpcUrl.trim(),
            if (rpcSecret != null && rpcSecret.isNotEmpty)
              'rpcSecret': rpcSecret,
          })
          .timeout(timeout);
      return result;
    } on MissingPluginException {
      return null;
    }
  }

  static Future<void> quitApp() async {
    await _invoke<void>(DlBitsAppIdentity.methodQuitApp);
  }

  static Future<void> setBackgroundService({
    required bool active,
    String title = DlBitsAppIdentity.appName,
    String text = 'Downloads running in background',
    int progress = -1,
    String serverUrl = '',
    String serverToken = '',
  }) async {
    await _invoke<void>(DlBitsAppIdentity.methodSetBackgroundService, {
      'active': active,
      'title': title,
      'text': text,
      'progress': progress,
      'serverUrl': serverUrl,
      'serverToken': serverToken,
    });
  }

  static Future<bool> requestBatteryExemption() async {
    return await _invoke<bool>(DlBitsAppIdentity.methodRequestBatteryExemption) ?? false;
  }

  static Future<bool> showSystemToast(String message) async {
    if (!Platform.isAndroid) {
      return false;
    }
    try {
      await channel.invokeMethod<void>(DlBitsAppIdentity.methodShowToast, {'message': message});
      return true;
    } on MissingPluginException {
      return false;
    } on PlatformException catch (e) {
      debugPrint('platform channel showToast failed: ${e.code} ${e.message ?? ''}');
      return false;
    }
  }

  static Future<void> syncThemeAppearance({
    required String theme,
    required String themeMode,
  }) async {
    await _invoke<void>(DlBitsAppIdentity.methodSyncThemeAppearance, {
      'theme': theme,
      'themeMode': themeMode,
    });
  }

  static Future<Map<Object?, Object?>?> getThemeAppearance() async {
    return _invoke<Map<Object?, Object?>>(DlBitsAppIdentity.methodGetThemeAppearance);
  }
}
