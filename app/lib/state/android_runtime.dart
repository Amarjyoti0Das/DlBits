import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

bool isYtDlpOutdated(String version, {DateTime? now, int maxAgeDays = 45}) {
  final match = RegExp(r'^(\d{4})\.(\d{2})\.(\d{2})').firstMatch(version.trim());
  if (match == null) {
    return false;
  }
  final year = int.tryParse(match.group(1)!);
  final month = int.tryParse(match.group(2)!);
  final day = int.tryParse(match.group(3)!);
  if (year == null || month == null || day == null) {
    return false;
  }
  final verDate = DateTime.utc(year, month, day);
  final ref = (now ?? DateTime.now()).toUtc();
  return ref.difference(verDate).inDays > maxAgeDays;
}

abstract final class YtDlpChannels {
  static const String stable = 'stable';
  static const String nightly = 'nightly';
  static const List<String> all = <String>[stable, nightly];

  static String normalize(String value) {
    final normalized = value.trim().toLowerCase();
    return normalized == nightly ? nightly : stable;
  }
}

class AndroidRuntimePaths {
  const AndroidRuntimePaths({
    required this.executable,
    required this.filesDir,
    required this.configPath,
    required this.downloadDir,
    required this.env,
    required this.ytDlpUpdated,
    required this.ytDlpChannel,
  });

  final String executable;
  final String filesDir;
  final String configPath;
  final String? downloadDir;
  final Map<String, String> env;
  final bool ytDlpUpdated;
  final String ytDlpChannel;
}

class AndroidRuntime {
  static const String _ytDlpUpdatedMarker = '.ytdlp_updated';
  static const String _ytDlpChannelMarker = '.ytdlp_channel';
  static const String _localServerUrlMarker = '.local_server_url';
  static const String _activeJobIdsMarker = '.active_job_ids';
  static const MethodChannel _channel =
      MethodChannel('dev.amarjyoti.dlbits/runtime');

  static Future<bool> openExternalUrl(String rawUrl) async {
    final uri = Uri.tryParse(rawUrl.trim());
    if (uri == null || (uri.scheme != 'http' && uri.scheme != 'https')) {
      return false;
    }
    final normalized = uri.toString();
    try {
      if (Platform.isAndroid) {
        final opened = await _channel.invokeMethod<bool>(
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

  String? _filesDir;
  bool ytDlpUpdated = false;
  String ytDlpChannel = YtDlpChannels.stable;

  Future<void> _loadUpdatedState(String filesDir) async {
    _filesDir = filesDir;
    try {
      ytDlpUpdated = await File('$filesDir/$_ytDlpUpdatedMarker').exists();
    } catch (_) {
      ytDlpUpdated = false;
    }
    try {
      final channelFile = File('$filesDir/$_ytDlpChannelMarker');
      if (await channelFile.exists()) {
        ytDlpChannel = YtDlpChannels.normalize(await channelFile.readAsString());
      } else {
        ytDlpChannel = YtDlpChannels.stable;
      }
    } catch (_) {
      ytDlpChannel = YtDlpChannels.stable;
    }
  }

  Future<void> _clearUpdatedState() async {
    final filesDir = _filesDir;
    if (filesDir != null && filesDir.isNotEmpty) {
      try {
        final marker = File('$filesDir/$_ytDlpUpdatedMarker');
        if (await marker.exists()) {
          await marker.delete();
        }
      } catch (e) {
        debugPrint('failed to clear $_ytDlpUpdatedMarker: $e');
      }
    }
    ytDlpUpdated = false;
  }

  Future<void> setYtDlpChannel(String channel) async {
    final normalized = YtDlpChannels.normalize(channel);
    if (normalized == ytDlpChannel) {
      return;
    }
    final filesDir = _filesDir;
    if (filesDir != null && filesDir.isNotEmpty) {
      try {
        await File('$filesDir/$_ytDlpChannelMarker').writeAsString(
          normalized,
          flush: true,
        );
      } catch (e) {
        debugPrint('failed to persist $_ytDlpChannelMarker: $e');
        return;
      }
    }
    ytDlpChannel = normalized;
    await _clearUpdatedState();
  }

  Future<void> _markUpdated() async {
    final filesDir = _filesDir;
    if (filesDir == null || filesDir.isEmpty) {
      ytDlpUpdated = true;
      return;
    }
    try {
      await File('$filesDir/$_ytDlpUpdatedMarker').writeAsString(
        DateTime.now().toUtc().toIso8601String(),
        flush: true,
      );
      ytDlpUpdated = true;
    } catch (e) {
      debugPrint('failed to persist $_ytDlpUpdatedMarker: $e');
    }
  }

  Future<String?> loadLocalServerUrl() async {
    final filesDir = _filesDir;
    if (filesDir == null || filesDir.isEmpty) {
      return null;
    }
    try {
      final f = File('$filesDir/$_localServerUrlMarker');
      if (!await f.exists()) {
        return null;
      }
      final raw = (await f.readAsString()).trim();
      return raw.isEmpty ? null : raw;
    } catch (e) {
      debugPrint('failed to read $_localServerUrlMarker: $e');
      return null;
    }
  }

  Future<void> saveLocalServerUrl(String url) async {
    final filesDir = _filesDir;
    if (filesDir == null || filesDir.isEmpty) {
      return;
    }
    try {
      await File('$filesDir/$_localServerUrlMarker').writeAsString(
        url.trim(),
        flush: true,
      );
    } catch (e) {
      debugPrint('failed to persist $_localServerUrlMarker: $e');
    }
  }

  Future<void> clearLocalServerUrl() async {
    final filesDir = _filesDir;
    if (filesDir == null || filesDir.isEmpty) {
      return;
    }
    try {
      final f = File('$filesDir/$_localServerUrlMarker');
      if (await f.exists()) {
        await f.delete();
      }
    } catch (e) {
      debugPrint('failed to clear $_localServerUrlMarker: $e');
    }
  }

  Future<List<String>> loadActiveJobIds() async {
    final filesDir = _filesDir;
    if (filesDir == null || filesDir.isEmpty) {
      return const <String>[];
    }
    try {
      final f = File('$filesDir/$_activeJobIdsMarker');
      if (!await f.exists()) {
        return const <String>[];
      }
      final raw = await f.readAsString();
      return raw
          .split('\n')
          .map((e) => e.trim())
          .where((e) => e.isNotEmpty)
          .toList();
    } catch (e) {
      debugPrint('failed to read $_activeJobIdsMarker: $e');
      return const <String>[];
    }
  }

  Future<void> saveActiveJobIds(List<String> ids) async {
    final filesDir = _filesDir;
    if (filesDir == null || filesDir.isEmpty) {
      return;
    }
    try {
      final f = File('$filesDir/$_activeJobIdsMarker');
      if (ids.isEmpty) {
        if (await f.exists()) {
          await f.delete();
        }
        return;
      }
      await f.writeAsString(ids.join('\n'), flush: true);
    } catch (e) {
      debugPrint('failed to persist $_activeJobIdsMarker: $e');
    }
  }

  Future<void> clearActiveJobIds() async {
    await saveActiveJobIds(const <String>[]);
  }

  Future<AndroidRuntimePaths> resolvePaths({
    String? configPath,
    String? downloadDir,
  }) async {
    final paths = await _channel.invokeMapMethod<String, String>('getPaths');
    final bundled = paths?['executable'];
    final filesDir = paths?['filesDir'];
    final downloads = paths?['downloadDir'];
    final cacheDir = paths?['cacheDir'];
    if (bundled == null ||
        bundled.isEmpty ||
        filesDir == null ||
        filesDir.isEmpty) {
      throw StateError('bundled dlbits runtime paths unavailable');
    }
    await _loadUpdatedState(filesDir);
    final resolvedConfig = (configPath == null || configPath.trim().isEmpty)
        ? '$filesDir/config.json'
        : configPath;
    final resolvedDownloadDir =
        ((downloadDir == null || downloadDir.trim().isEmpty) &&
                downloads != null &&
                downloads.isNotEmpty)
            ? downloads
            : downloadDir;
    final env = <String, String>{
      'HOME': filesDir,
      'XDG_CONFIG_HOME': filesDir,
      'XDG_DATA_HOME': filesDir,
      if (cacheDir != null && cacheDir.isNotEmpty) 'TMPDIR': cacheDir,
      if (paths?['pythonBin'] != null && paths!['pythonBin']!.isNotEmpty)
        'DLBITS_PYTHON_BIN': paths['pythonBin']!,
      if (paths?['ytdlpScript'] != null && paths!['ytdlpScript']!.isNotEmpty)
        'DLBITS_YTDLP_SCRIPT': paths['ytdlpScript']!,
      if (paths?['ffmpegBin'] != null && paths!['ffmpegBin']!.isNotEmpty)
        'DLBITS_FFMPEG_BIN': paths['ffmpegBin']!,
      if (paths?['aria2Bin'] != null && paths!['aria2Bin']!.isNotEmpty)
        'DLBITS_ARIA2_BIN': paths['aria2Bin']!,
      if (paths?['pythonHome'] != null && paths!['pythonHome']!.isNotEmpty)
        'PYTHONHOME': paths['pythonHome']!,
      if (paths?['ldLibraryPath'] != null &&
          paths!['ldLibraryPath']!.isNotEmpty)
        'LD_LIBRARY_PATH': paths['ldLibraryPath']!,
      if (paths?['sslCertFile'] != null && paths!['sslCertFile']!.isNotEmpty)
        'SSL_CERT_FILE': paths['sslCertFile']!,
      if (paths?['ytdlpError'] != null && paths!['ytdlpError']!.isNotEmpty)
        'DLBITS_YTDLP_ERROR': paths['ytdlpError']!,
    };
    return AndroidRuntimePaths(
      executable: bundled,
      filesDir: filesDir,
      configPath: resolvedConfig,
      downloadDir: resolvedDownloadDir,
      env: env,
      ytDlpUpdated: ytDlpUpdated,
      ytDlpChannel: ytDlpChannel,
    );
  }

  Future<String> updateYtDlp({bool? nightly}) async {
    final channel = nightly == null
        ? ytDlpChannel
        : (nightly ? YtDlpChannels.nightly : YtDlpChannels.stable);
    if (!Platform.isAndroid) {
      return 'Use your package manager or yt-dlp -U on desktop';
    }
    try {
      final res = await _channel.invokeMapMethod<String, String>(
        'updateYtDlp',
        {'channel': channel},
      );
      final status = res?['status'] ?? 'DONE';
      final version = res?['version']?.trim() ?? '';
      if (status == 'DONE') {
        await _markUpdated();
      }
      final verSuffix = version.isNotEmpty ? ' ($version)' : '';
      if (status == 'ALREADY_UP_TO_DATE') {
        return 'yt-dlp ($channel) is already up to date$verSuffix';
      }
      return 'yt-dlp ($channel) updated$verSuffix';
    } on PlatformException catch (e) {
      return 'yt-dlp update failed: ${e.message ?? e.code}';
    }
  }

  Future<Color?> getSystemAccentColor() async {
    if (!Platform.isAndroid) {
      return null;
    }
    try {
      final argb = await _channel.invokeMethod<int>('getSystemAccentColor');
      if (argb == null) {
        return null;
      }
      return Color(argb);
    } on MissingPluginException {
      return null;
    } on PlatformException {
      return null;
    }
  }

  void setSharedInputHandler(void Function(String value)? onSharedInput) {
    if (!Platform.isAndroid) {
      return;
    }
    if (onSharedInput == null) {
      _channel.setMethodCallHandler(null);
      return;
    }
    _channel.setMethodCallHandler((call) async {
      if (call.method == 'onSharedInput') {
        final raw = call.arguments;
        if (raw is String && raw.trim().isNotEmpty) {
          onSharedInput(raw.trim());
        }
      }
    });
  }

  static Future<void> moveToBackground() async {
    if (!Platform.isAndroid) {
      return;
    }
    try {
      await _channel.invokeMethod<void>('moveTaskToBack');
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
      final result = await _channel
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
      await _channel.invokeMethod<void>('quitApp');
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
      await _channel.invokeMethod<void>('setBackgroundService', {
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
      final result = await _channel.invokeMethod<bool>('requestBatteryExemption');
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
      await _channel.invokeMethod<void>('showToast', {'message': message});
      return true;
    } on MissingPluginException {
      return false;
    } on PlatformException {
      return false;
    }
  }

  Future<String?> consumeSharedInput() async {
    if (!Platform.isAndroid) {
      return null;
    }
    try {
      final raw = await _channel.invokeMethod<String>('consumeSharedInput');
      if (raw == null || raw.trim().isEmpty) {
        return null;
      }
      return raw.trim();
    } on MissingPluginException {
      return null;
    } on PlatformException {
      return null;
    }
  }
}
