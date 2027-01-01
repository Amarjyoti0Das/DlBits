import 'dart:convert';
import 'dart:io';

import 'package:flutter/foundation.dart';
import 'package:flutter/services.dart';

import '../core/protocol.dart';
import '../core/timings.dart';

part 'android_platform_channel.dart';

class YtDlpUpdateInfo {
  const YtDlpUpdateInfo({
    required this.updateAvailable,
    required this.currentVersion,
    required this.latestVersion,
    required this.channel,
  });

  const YtDlpUpdateInfo.none({this.channel = YtDlpChannels.stable})
      : updateAvailable = false,
        currentVersion = '',
        latestVersion = '';

  final bool updateAvailable;
  final String currentVersion;
  final String latestVersion;
  final String channel;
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
    required this.ytDlpChannel,
  });

  final String executable;
  final String filesDir;
  final String configPath;
  final String? downloadDir;
  final Map<String, String> env;
  final String ytDlpChannel;
}

class AndroidRuntime {
  static const String _ytDlpChannelMarker = '.ytdlp_channel';
  static const String _ytDlpFirstUpdateMarker = '.ytdlp_first_update_done';
  static const String _daemonStateFile = 'dlbits/daemon.json';
  static const String _activeJobIdsMarker = '.active_job_ids';
  static const MethodChannel _channel = _AndroidPlatformChannel.channel;

  static Future<bool> openExternalUrl(String rawUrl) =>
      _AndroidPlatformChannel.openExternalUrl(rawUrl);

  String? _filesDir;
  String ytDlpChannel = YtDlpChannels.stable;

  Future<void> _loadChannelState(String filesDir) async {
    _filesDir = filesDir;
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
  }

  Future<bool> isYtDlpFirstUpdateDone() async {
    final filesDir = _filesDir;
    if (filesDir == null || filesDir.isEmpty) {
      return true;
    }
    try {
      return await File('$filesDir/$_ytDlpFirstUpdateMarker').exists();
    } catch (_) {
      return true;
    }
  }

  Future<void> markYtDlpFirstUpdateDone() async {
    final filesDir = _filesDir;
    if (filesDir == null || filesDir.isEmpty) {
      return;
    }
    try {
      await File('$filesDir/$_ytDlpFirstUpdateMarker').writeAsString(
        'done\n',
        flush: true,
      );
    } catch (e) {
      debugPrint('failed to persist $_ytDlpFirstUpdateMarker: $e');
    }
  }

  Future<({String url, String token})?> loadDaemonState() async {
    final filesDir = _filesDir;
    if (filesDir == null || filesDir.isEmpty) {
      return null;
    }
    try {
      final f = File('$filesDir/$_daemonStateFile');
      if (!await f.exists()) {
        return null;
      }
      final decoded = jsonDecode(await f.readAsString());
      if (decoded is! Map) {
        return null;
      }
      final url = (decoded['url'] as String?)?.trim() ?? '';
      final token = (decoded['token'] as String?)?.trim() ?? '';
      if (url.isEmpty) {
        return null;
      }
      return (url: url, token: token);
    } catch (e) {
      debugPrint('failed to read $_daemonStateFile: $e');
      return null;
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

  Future<AndroidRuntimePaths> resolvePaths({
    String? configPath,
    String? downloadDir,
  }) async {
    final paths = await _channel
        .invokeMapMethod<String, String>(DlBitsAppIdentity.methodGetPaths);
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
    await _loadChannelState(filesDir);
    final resolvedConfig = (configPath == null || configPath.trim().isEmpty)
        ? '$filesDir/dlbits/config.json'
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
      if (paths?['qjsBin'] != null && paths!['qjsBin']!.isNotEmpty)
        'DLBITS_QJS_BIN': paths['qjsBin']!,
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
      ytDlpChannel: ytDlpChannel,
    );
  }

  Future<YtDlpUpdateInfo> checkYtDlpUpdate({String? channel}) async {
    final targetChannel =
        channel == null ? ytDlpChannel : YtDlpChannels.normalize(channel);
    if (!Platform.isAndroid) {
      return YtDlpUpdateInfo.none(channel: targetChannel);
    }
    try {
      final res = await _channel.invokeMapMethod<String, dynamic>(
        DlBitsAppIdentity.methodCheckYtDlpUpdate,
        {'channel': targetChannel},
      );
      if (res == null) {
        return YtDlpUpdateInfo.none(channel: targetChannel);
      }
      final available = res['updateAvailable'] == true;
      final currentVersion = (res['currentVersion'] as String?)?.trim() ?? '';
      final latestVersion = (res['latestVersion'] as String?)?.trim() ?? '';
      final resolvedChannel =
          YtDlpChannels.normalize((res['channel'] as String?) ?? targetChannel);
      return YtDlpUpdateInfo(
        updateAvailable: available,
        currentVersion: currentVersion,
        latestVersion: latestVersion,
        channel: resolvedChannel,
      );
    } on MissingPluginException {
      return YtDlpUpdateInfo.none(channel: targetChannel);
    } on PlatformException {
      return YtDlpUpdateInfo.none(channel: targetChannel);
    }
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
        DlBitsAppIdentity.methodUpdateYtDlp,
        {'channel': channel},
      );
      final status = res?['status'] ?? 'DONE';
      final version = res?['version']?.trim() ?? '';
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
      final argb = await _channel
          .invokeMethod<int>(DlBitsAppIdentity.methodGetSystemAccentColor);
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
      if (call.method == DlBitsAppIdentity.methodOnSharedInput) {
        final raw = call.arguments;
        if (raw is String && raw.trim().isNotEmpty) {
          onSharedInput(raw.trim());
        }
      }
    });
  }

  static Future<void> moveToBackground() =>
      _AndroidPlatformChannel.moveToBackground();

  static Future<Map<String, String>?> ensureLocalServer({
    String? configPath,
    String? downloadDir,
    String? rpcUrl,
    String? rpcSecret,
    Duration timeout = DlBitsTimings.androidPlatformChannelTimeout,
  }) =>
      _AndroidPlatformChannel.ensureLocalServer(
        configPath: configPath,
        downloadDir: downloadDir,
        rpcUrl: rpcUrl,
        rpcSecret: rpcSecret,
        timeout: timeout,
      );

  static Future<void> quitApp() => _AndroidPlatformChannel.quitApp();

  static Future<void> setBackgroundService({
    required bool active,
    String title = DlBitsAppIdentity.appName,
    String text = 'Downloads running in background',
    int progress = -1,
    String serverUrl = '',
    String serverToken = '',
  }) =>
      _AndroidPlatformChannel.setBackgroundService(
        active: active,
        title: title,
        text: text,
        progress: progress,
        serverUrl: serverUrl,
        serverToken: serverToken,
      );

  static Future<bool> requestBatteryExemption() =>
      _AndroidPlatformChannel.requestBatteryExemption();

  static Future<bool> showSystemToast(String message) =>
      _AndroidPlatformChannel.showSystemToast(message);

  static Future<void> syncThemeAppearance({
    required String theme,
    required String themeMode,
  }) =>
      _AndroidPlatformChannel.syncThemeAppearance(
        theme: theme,
        themeMode: themeMode,
      );

  Future<({String? theme, String? themeMode, Color? systemAccentColor})>
      getThemeAppearance() async {
    final map = await _AndroidPlatformChannel.getThemeAppearance();
    if (map == null) {
      return (theme: null, themeMode: null, systemAccentColor: null);
    }
    final rawTheme = map['theme'];
    final rawMode = map['themeMode'];
    final rawAccent = map['systemAccentColor'];
    final theme = rawTheme is String && rawTheme.trim().isNotEmpty
        ? rawTheme.trim().toLowerCase()
        : null;
    final themeMode = rawMode is String && rawMode.trim().isNotEmpty
        ? rawMode.trim().toLowerCase()
        : null;
    final accent = rawAccent is int ? Color(rawAccent) : null;
    return (theme: theme, themeMode: themeMode, systemAccentColor: accent);
  }

  Future<String?> consumeSharedInput() async {
    if (!Platform.isAndroid) {
      return null;
    }
    try {
      final raw = await _channel
          .invokeMethod<String>(DlBitsAppIdentity.methodConsumeSharedInput);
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
