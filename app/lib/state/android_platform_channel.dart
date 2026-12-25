part of 'android_runtime.dart';

abstract final class _AndroidPlatformChannel {
  static const MethodChannel channel =
      MethodChannel('dev.amarjyoti.dlbits/runtime');

  static Future<bool> openExternalUrl(String rawUrl) async {
    final uri = Uri.tryParse(rawUrl.trim());
    if (uri == null || (uri.scheme != 'http' && uri.scheme != 'https')) {
      return false;
    }
    final normalized = uri.toString();
    try {
      if (Platform.isAndroid) {
        final opened = await channel.invokeMethod<bool>(
          'openUrl',
          {'url': normalized},
        );
        return opened == true;
      }
      if (Platform.isLinux) {
        await Process.start('xdg-open', <String>[normalized]);
        return true;
      }
      if (Platform.isMacOS) {
        await Process.start('open', <String>[normalized]);
        return true;
      }
      if (Platform.isWindows) {
        await Process.start('cmd', <String>['/c', 'start', '', normalized]);
        return true;
      }
    } catch (e) {
      debugPrint('failed to open external url $normalized: $e');
    }
    return false;
  }

  static Future<void> moveToBackground() async {
    if (!Platform.isAndroid) {
      return;
    }
    try {
      await channel.invokeMethod<void>('moveTaskToBack');
    } on MissingPluginException {
      return;
    } on PlatformException {
      return;
    }
  }

  static Future<Map<String, String>?> ensureLocalServer({
    String? configPath,
    String? downloadDir,
    String? rpcUrl,
    String? rpcSecret,
    Duration timeout = const Duration(seconds: 25),
  }) async {
    if (!Platform.isAndroid) {
      return null;
    }
    try {
      final result = await channel
          .invokeMapMethod<String, String>('ensureLocalServer', {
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
    if (!Platform.isAndroid) {
      return;
    }
    try {
      await channel.invokeMethod<void>('quitApp');
    } on MissingPluginException {
      return;
    } on PlatformException {
      return;
    }
  }

  static Future<void> setBackgroundService({
    required bool active,
    String title = 'DlBits',
    String text = 'Downloads running in background',
    int progress = -1,
    String serverUrl = '',
    String serverToken = '',
  }) async {
    if (!Platform.isAndroid) {
      return;
    }
    try {
      await channel.invokeMethod<void>('setBackgroundService', {
        'active': active,
        'title': title,
        'text': text,
        'progress': progress,
        'serverUrl': serverUrl,
        'serverToken': serverToken,
      });
    } on MissingPluginException {
      return;
    } on PlatformException {
      return;
    }
  }

  static Future<bool> requestBatteryExemption() async {
    if (!Platform.isAndroid) {
      return false;
    }
    try {
      final result = await channel.invokeMethod<bool>('requestBatteryExemption');
      return result ?? false;
    } on MissingPluginException {
      return false;
    } on PlatformException {
      return false;
    }
  }

  static Future<bool> showSystemToast(String message) async {
    if (!Platform.isAndroid) {
      return false;
    }
    try {
      await channel.invokeMethod<void>('showToast', {'message': message});
      return true;
    } on MissingPluginException {
      return false;
    } on PlatformException {
      return false;
    }
  }
}
