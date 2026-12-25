import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:ui';

import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart' show ThemeMode;

import '../api/client.dart';
import '../api/models_config.dart';
import '../api/models_download.dart';
import '../core/format.dart';
import '../theme/theme_presets.dart';
import 'android_runtime.dart';
import 'ui_preferences.dart';

part 'controller_actions.dart';
part 'controller_sse.dart';

enum ConnectionMode { localManaged, remote }

enum ConnectionStatus { disconnected, connecting, connected }

enum StartupPhase {
  preparing,
  startingEngine,
  connecting,
  syncing,
}

enum DownloadSortField {
  added,
  title,
  progress,
  speed,
  size,
}

class DlBitsController extends ChangeNotifier {
  DlBitsController({
    DlBitsClient Function(String url, {String token})? clientFactory,
  }) : _clientFactory = clientFactory ??
            ((String url, {String token = ''}) => DlBitsClient(url, token: token));

  static const int maxLogTailLines = 50;

  final DlBitsClient Function(String url, {String token}) _clientFactory;
  final AndroidRuntime _androidRuntime = AndroidRuntime();
  final UiPreferences preferences = UiPreferences();

  DlBitsClient? client;
  HealthInfo? health;
  Snapshot? snapshot;
  ConnectionMode mode = ConnectionMode.localManaged;
  ConnectionStatus status = ConnectionStatus.disconnected;
  StartupPhase startupPhase = StartupPhase.preparing;
  String? error;
  String? selectedId;
  int tabIndex = 0;
  String query = '';
  DownloadSortField sortField = DownloadSortField.added;
  bool sortDescending = false;
  String? pendingSharedInput;
  bool themesSynced = false;

  String? get previewTheme => preferences.previewTheme;
  set previewTheme(String? value) => preferences.previewTheme = value;

  String get effectiveTheme =>
      preferences.previewTheme ?? snapshot?.config.theme ?? AppDefaults.theme;

  ThemeMode get themeMode => preferences.themeMode;
  set themeMode(ThemeMode value) => preferences.themeMode = value;

  bool get compactCards => preferences.compactCards;
  set compactCards(bool value) => preferences.compactCards = value;

  bool get hapticFeedback => preferences.hapticFeedback;
  set hapticFeedback(bool value) => preferences.hapticFeedback = value;

  bool get confirmBeforeClear => preferences.confirmBeforeClear;
  set confirmBeforeClear(bool value) => preferences.confirmBeforeClear = value;

  bool get showSpeedMeters => preferences.showSpeedMeters;
  set showSpeedMeters(bool value) => preferences.showSpeedMeters = value;

  String get defaultEngine => preferences.defaultEngine;
  set defaultEngine(String value) => preferences.defaultEngine = value;

  String get defaultQualityPreset => preferences.defaultQualityPreset;
  set defaultQualityPreset(String value) => preferences.defaultQualityPreset = value;

  void setPreviewTheme(String? theme) {
    if (preferences.setPreviewTheme(theme)) {
      _notify();
    }
  }

  void setThemeMode(ThemeMode value) {
    if (preferences.setThemeMode(value)) {
      _notify();
    }
  }

  void setCompactCards(bool value) {
    if (preferences.setCompactCards(value)) {
      _notify();
    }
  }

  void setHapticFeedback(bool value) {
    if (preferences.setHapticFeedback(value)) {
      _notify();
    }
  }

  void setConfirmBeforeClear(bool value) {
    if (preferences.setConfirmBeforeClear(value)) {
      _notify();
    }
  }

  void setShowSpeedMeters(bool value) {
    if (preferences.setShowSpeedMeters(value)) {
      _notify();
    }
  }

  void setDefaultEngine(String value) {
    if (preferences.setDefaultEngine(value)) {
      _notify();
    }
  }

  void setDefaultQualityPreset(String value) {
    if (preferences.setDefaultQualityPreset(value)) {
      _notify();
    }
  }

  String? _url;
  String? _token;
  String _localExecutable = 'dlbits';
  String? _localConfigPath;
  String? _localDownloadDir;
  String? _localRpcUrl;
  String? _localRpcSecret;
  Process? _process;
  StreamSubscription<String>? _stderrSub;
  StreamSubscription<ApiEvent>? _events;
  Timer? _reconnect;
  Timer? _logNotifyTimer;
  Timer? _snapshotNotifyTimer;
  int _reconnectAttempts = 0;
  int _connectGeneration = 0;
  bool _permanentFailure = false;
  bool _disposed = false;
  Snapshot? _cachedVisibleSnapshot;
  int _cachedVisibleTab = -1;
  String _cachedVisibleQuery = '';
  DownloadSortField _cachedVisibleSortField = DownloadSortField.added;
  bool _cachedVisibleSortDescending = false;
  List<DownloadItem> _cachedVisibleItems = const <DownloadItem>[];

  String get url => _url ?? '';
  String get token => _token ?? '';
  bool get ytDlpUpdated => _androidRuntime.ytDlpUpdated;
  String get ytDlpChannel => _androidRuntime.ytDlpChannel;
  Color? systemAccentColor;
  bool get hasActiveDownloads => snapshot?.downloads.any((d) => d.isActive || d.isQueued) ?? false;

  bool _bgServiceActive = false;
  bool _resumingInterrupted = false;
  final Set<String> _pendingResumeIds = <String>{};
  int _lastBgActiveCount = -1;
  DateTime? _lastBgUpdateAt;
  String _lastActiveIdsKey = '';

  void _syncBackgroundService() {
    final snap = snapshot;
    final stats = snap?.stats;
    final activeIds = <String>[
      for (final item in snap?.downloads ?? const <DownloadItem>[])
        if (item.isActive || item.isQueued) item.id,
    ];
    if (Platform.isAndroid &&
        !_resumingInterrupted &&
        status == ConnectionStatus.connected &&
        snap != null) {
      final persistedIds = <String>[
        ...activeIds,
        for (final id in _pendingResumeIds)
          if (!activeIds.contains(id)) id,
      ];
      final idsKey = persistedIds.join(',');
      if (idsKey != _lastActiveIdsKey) {
        _lastActiveIdsKey = idsKey;
        unawaited(_androidRuntime.saveActiveJobIds(persistedIds));
      }
    }
    final activeCount = (stats?.activeCount ?? 0) + (stats?.queuedCount ?? 0);
    final keepAliveIdle = Platform.isAndroid && mode == ConnectionMode.localManaged;
    final shouldRun = activeCount > 0 || keepAliveIdle;
    if (!shouldRun) {
      if (!_bgServiceActive) {
        return;
      }
      _bgServiceActive = false;
      _lastBgActiveCount = 0;
      _lastBgUpdateAt = null;
      unawaited(AndroidRuntime.setBackgroundService(active: false));
      return;
    }
    if (activeCount <= 0) {
      if (_bgServiceActive && _lastBgActiveCount == 0) {
        return;
      }
      _bgServiceActive = true;
      _lastBgActiveCount = 0;
      _lastBgUpdateAt = DateTime.now();
      unawaited(AndroidRuntime.setBackgroundService(
        active: true,
        title: 'DlBits',
        text: 'Ready',
        progress: -1,
        serverUrl: _url ?? '',
        serverToken: _token ?? '',
      ));
      return;
    }
    final now = DateTime.now();
    if (_bgServiceActive &&
        activeCount == _lastBgActiveCount &&
        _lastBgUpdateAt != null &&
        now.difference(_lastBgUpdateAt!) < const Duration(seconds: 1)) {
      return;
    }
    _bgServiceActive = true;
    _lastBgActiveCount = activeCount;
    _lastBgUpdateAt = now;

    DownloadItem? primary;
    for (final item in snap?.downloads ?? const <DownloadItem>[]) {
      if (item.status == JobStatus.active) {
        primary = item;
        break;
      }
      primary ??= (item.isActive || item.isQueued) ? item : null;
    }

    final title = primary != null
        ? (activeCount > 1 ? '$activeCount downloads · ${primary.displayTitle}' : primary.displayTitle)
        : '$activeCount downloads running';
    final progress = (primary != null && (primary.totalBytes > 0 || primary.progress > 0))
        ? clampProgress(primary.progress).round()
        : -1;
    final speed = stats?.downloadSpeed ?? primary?.downloadSpeed ?? 0;
    final eta = primary?.effectiveEtaNanos ?? 0;
    final parts = <String>[
      if (progress >= 0) '$progress%',
      if (speed > 0) '↓ ${formatSpeed(speed)}',
      if (eta > 0) 'ETA ${formatEta(eta)}',
    ];
    final text = parts.isNotEmpty ? parts.join(' · ') : 'Downloads running in background';
    unawaited(AndroidRuntime.setBackgroundService(
      active: true,
      title: title,
      text: text,
      progress: progress,
      serverUrl: _url ?? '',
      serverToken: _token ?? '',
    ));
  }

  void _setStartupPhase(StartupPhase phase) {
    if (startupPhase == phase) {
      return;
    }
    startupPhase = phase;
    _notify();
  }

  void _notify() {
    if (!_disposed) {
      _syncBackgroundService();
      notifyListeners();
    }
  }

  void _cancelReconnect() {
    _reconnect?.cancel();
    _reconnect = null;
  }

  void _stopProcess() {
    _stderrSub?.cancel();
    _stderrSub = null;
    final process = _process;
    _process = null;
    process?.kill();
  }

  String? takePendingSharedInput() {
    final value = pendingSharedInput;
    if (value == null) {
      return null;
    }
    pendingSharedInput = null;
    return value;
  }

  void _receiveSharedInput(String value) {
    final trimmed = value.trim();
    if (trimmed.isEmpty || _disposed) {
      return;
    }
    pendingSharedInput = trimmed;
    _notify();
  }

  Future<void> autoConnect() async {
    _androidRuntime.setSharedInputHandler(_receiveSharedInput);
    final initialShared = await _androidRuntime.consumeSharedInput();
    if (_disposed) return;
    if (initialShared != null) {
      pendingSharedInput = initialShared;
    }
    await loadSystemAccentColor();
    if (_disposed) return;
    await connectLocalManaged();
  }

  Future<void> loadSystemAccentColor() async {
    final next = await _androidRuntime.getSystemAccentColor();
    if (next != null && next != systemAccentColor) {
      systemAccentColor = next;
      _notify();
    }
  }

  Future<void> setYtDlpChannel(String channel) async {
    await _androidRuntime.setYtDlpChannel(channel);
    _notify();
  }

  Future<String> updateYtDlp({bool? nightly}) async {
    final msg = await _androidRuntime.updateYtDlp(nightly: nightly);
    final active = client;
    if (status == ConnectionStatus.connected && active != null) {
      try {
        snapshot = await active.refreshHealth();
      } catch (_) {
        try {
          snapshot = await active.snapshot();
        } catch (_) {}
      }
    }
    _notify();
    return msg;
  }

  Future<void> connectLocalManaged({
    String executable = 'dlbits',
    String? configPath,
    String? downloadDir,
    String? rpcUrl,
    String? rpcSecret,
    String? token,
  }) async {
    final generation = ++_connectGeneration;
    _cancelReconnect();
    await _events?.cancel();
    if (_disposed || generation != _connectGeneration) {
      return;
    }
    _events = null;
    _stopProcess();
    final previous = client;
    client = null;
    previous?.close();
    snapshot = null;
    health = null;
    _url = null;
    _token = token ?? '';
    _localExecutable = executable;
    _localConfigPath = configPath;
    _localDownloadDir = downloadDir;
    _localRpcUrl = rpcUrl;
    _localRpcSecret = rpcSecret;
    _permanentFailure = false;
    mode = ConnectionMode.localManaged;
    status = ConnectionStatus.connecting;
    startupPhase = StartupPhase.preparing;
    error = null;
    _notify();

    try {
      var resolvedExecutable = executable;
      var resolvedConfig = configPath;
      var resolvedDownloadDir = downloadDir;
      var interruptedIds = const <String>[];
      Map<String, String>? env;
      if (Platform.isAndroid && executable == 'dlbits') {
        final runtime = await _androidRuntime.resolvePaths(
          configPath: resolvedConfig,
          downloadDir: resolvedDownloadDir,
        );
        resolvedExecutable = runtime.executable;
        resolvedConfig = runtime.configPath;
        resolvedDownloadDir = runtime.downloadDir;
        env = runtime.env;
        interruptedIds = await _androidRuntime.loadActiveJobIds();

        final existingUrl = await _androidRuntime.loadLocalServerUrl();
        if (existingUrl != null && existingUrl.isNotEmpty) {
          final probe = _clientFactory(existingUrl, token: token ?? '');
          try {
            await probe.health().timeout(const Duration(seconds: 2));
            probe.close();
            if (_disposed || generation != _connectGeneration) {
              return;
            }
            await connectRemote(
              existingUrl,
              token: token ?? '',
              mode: ConnectionMode.localManaged,
              resumeJobIds: interruptedIds,
            );
            return;
          } catch (_) {
            probe.close();
            unawaited(_androidRuntime.clearLocalServerUrl());
          }
        }

        _setStartupPhase(StartupPhase.startingEngine);
        final started = await AndroidRuntime.ensureLocalServer(
          configPath: resolvedConfig,
          downloadDir: resolvedDownloadDir,
          rpcUrl: rpcUrl,
          rpcSecret: rpcSecret,
        );
        if (_disposed || generation != _connectGeneration) {
          return;
        }
        final serviceUrl = started?['url']?.trim();
        if (serviceUrl == null || serviceUrl.isEmpty) {
          throw StateError('background download service did not return a local server URL');
        }
        await _androidRuntime.saveLocalServerUrl(serviceUrl);
        await connectRemote(
          serviceUrl,
          token: token ?? '',
          mode: ConnectionMode.localManaged,
          resumeJobIds: interruptedIds,
        );
        return;
      } else if ((Platform.isLinux || Platform.isWindows) &&
          executable == 'dlbits') {
        final binName = Platform.isWindows ? 'dlbits.exe' : 'dlbits';
        final bundled = File(
          '${File(Platform.resolvedExecutable).parent.path}${Platform.pathSeparator}bin${Platform.pathSeparator}$binName',
        );
        if (bundled.existsSync()) {
          resolvedExecutable = bundled.path;
        }
      }
      final args = <String>['serve', '--host', '127.0.0.1', '--port', '0'];
      if (resolvedConfig != null && resolvedConfig.trim().isNotEmpty) {
        args.addAll(['--config', resolvedConfig.trim()]);
      }
      if (resolvedDownloadDir != null && resolvedDownloadDir.trim().isNotEmpty) {
        args.addAll(['--dir', resolvedDownloadDir.trim()]);
      }
      if (rpcUrl != null && rpcUrl.trim().isNotEmpty) {
        args.addAll(['--rpc-url', rpcUrl.trim()]);
      }
      if (rpcSecret != null && rpcSecret.isNotEmpty) {
        args.addAll(['--rpc-secret', rpcSecret]);
      }
      _setStartupPhase(StartupPhase.startingEngine);
      final process = await Process.start(
        resolvedExecutable,
        args,
        environment: env,
      );
      if (_disposed || generation != _connectGeneration) {
        process.kill();
        return;
      }
      _process = process;
      final stderrLines = <String>[];
      _stderrSub?.cancel();
      _stderrSub = process.stderr
          .transform(utf8.decoder)
          .transform(const LineSplitter())
          .listen((entry) {
        if (stderrLines.length >= 10) {
          stderrLines.removeAt(0);
        }
        stderrLines.add(entry);
      });
      process.exitCode.then((code) {
        if (!_disposed && _process == process) {
          _process = null;
          _url = null;
          final detail = stderrLines.isNotEmpty ? ': ${stderrLines.last}' : '';
          _setDisconnected('local dlbits serve exited with code $code$detail');
          if (mode == ConnectionMode.localManaged && !_permanentFailure) {
            _scheduleReconnect();
          }
        }
      });
      final line = await process.stdout
          .transform(utf8.decoder)
          .transform(const LineSplitter())
          .firstWhere((entry) => entry.contains('serving on http://'))
          .timeout(const Duration(seconds: 10));
      if (_disposed || generation != _connectGeneration) {
        process.kill();
        return;
      }
      final match = RegExp(r'http://\S+').firstMatch(line);
      if (match == null || match.group(0) == null) {
        throw StateError('unexpected serve output');
      }
      final serveUrl = match.group(0)!;
      if (Platform.isAndroid) {
        await _androidRuntime.saveLocalServerUrl(serveUrl);
      }
      await connectRemote(
        serveUrl,
        token: token ?? '',
        mode: ConnectionMode.localManaged,
        resumeJobIds: interruptedIds,
      );
    } catch (e) {
      if (_disposed || generation != _connectGeneration) {
        return;
      }
      _stopProcess();
      _setDisconnected('could not start local server: $e');
    }
  }

  Future<void> _resumeInterruptedAndroidDownloads(List<String> savedIds, int generation) async {
    final active = client;
    final snap = snapshot;
    if (active == null || snap == null || status != ConnectionStatus.connected || savedIds.isEmpty) {
      return;
    }
    var resumedAny = false;
    final unresolved = <String>{};
    for (final id in savedIds) {
      if (_disposed || generation != _connectGeneration || client != active) {
        return;
      }
      final item = snap.find(id);
      if (item == null) {
        continue;
      }
      if (item.isPaused) {
        try {
          await active.resume(id);
          resumedAny = true;
        } catch (e) {
          unresolved.add(id);
          debugPrint('auto-resume failed for $id: $e');
        }
      } else if (item.isFailed) {
        try {
          await active.retry(id);
          resumedAny = true;
        } catch (e) {
          unresolved.add(id);
          debugPrint('auto-retry failed for $id: $e');
        }
      }
    }
    _pendingResumeIds
      ..clear()
      ..addAll(unresolved);
    if (resumedAny && !_disposed && generation == _connectGeneration && client == active) {
      try {
        snapshot = await active.snapshot();
      } catch (_) {
      }
    }
  }

  Future<void> connectRemote(
    String rawUrl, {
    String token = '',
    ConnectionMode? mode,
    List<String> resumeJobIds = const <String>[],
  }) async {
    final trimmed = rawUrl.trim();
    if (trimmed.isEmpty) {
      _setDisconnected('server URL cannot be empty');
      return;
    }
    final generation = ++_connectGeneration;
    final nextMode = mode ?? ConnectionMode.remote;
    _cancelReconnect();
    await _events?.cancel();
    if (_disposed || generation != _connectGeneration) {
      return;
    }
    _events = null;
    if (nextMode == ConnectionMode.remote) {
      _stopProcess();
    }
    final previous = client;
    client = null;
    previous?.close();
    this.mode = nextMode;
    _url = trimmed;
    _token = token;
    _permanentFailure = false;
    status = ConnectionStatus.connecting;
    if (nextMode == ConnectionMode.remote) {
      startupPhase = StartupPhase.connecting;
    }
    error = null;
    _notify();

    final next = _clientFactory(trimmed, token: token);
    client = next;
    try {
      _setStartupPhase(StartupPhase.syncing);
      final healthResult = await next.health();
      final snapshotResult = await next.snapshot();
      if (_disposed || generation != _connectGeneration) {
        next.close();
        return;
      }
      health = healthResult;
      snapshot = snapshotResult;
      status = ConnectionStatus.connected;
      _reconnectAttempts = 0;
      unawaited(_syncRemoteThemes(next, generation));
      if (resumeJobIds.isNotEmpty) {
        _resumingInterrupted = true;
        try {
          await _resumeInterruptedAndroidDownloads(resumeJobIds, generation);
        } finally {
          _resumingInterrupted = false;
        }
        if (_disposed || generation != _connectGeneration || client != next) {
          return;
        }
      }
      _notify();
      _subscribe(next, generation);
    } catch (e) {
      if (_disposed || generation != _connectGeneration) {
        next.close();
        return;
      }
      if (client == next) {
        client = null;
      }
      next.close();
      final permanent = e is ApiException && (e.statusCode == 401 || e.statusCode == 404);
      _permanentFailure = permanent;
      final message = (!permanent && nextMode == ConnectionMode.remote)
          ? 'Connection failed: remote server unavailable'
          : 'connect failed: $e';
      _setDisconnected(message);
      if (!permanent) {
        _scheduleReconnect();
      }
    }
  }

  bool get _needsLocalProcessRestart =>
      mode == ConnectionMode.localManaged && !Platform.isAndroid && _process == null;

  Future<void> reconnect() async {
    _cancelReconnect();
    if (_needsLocalProcessRestart) {
      await connectLocalManaged(
        executable: _localExecutable,
        configPath: _localConfigPath,
        downloadDir: _localDownloadDir,
        rpcUrl: _localRpcUrl,
        rpcSecret: _localRpcSecret,
        token: _token,
      );
      return;
    }
    final known = _url;
    if (known != null && known.isNotEmpty) {
      await connectRemote(known, token: _token ?? '', mode: mode);
      return;
    }
    await autoConnect();
  }

  Future<void> ensureConnected() async {
    if (_disposed || status == ConnectionStatus.connecting) {
      return;
    }
    if (_needsLocalProcessRestart) {
      await reconnect();
      return;
    }
    if (status == ConnectionStatus.disconnected && !_permanentFailure) {
      await reconnect();
      return;
    }
    final active = client;
    if (status == ConnectionStatus.connected && active != null) {
      try {
        await active.health();
      } catch (_) {
        if (!_disposed && client == active) {
          await reconnect();
        }
      }
    }
  }

  void select(String? id) {
    selectedId = id;
    _notify();
  }

  void setTab(int index) {
    tabIndex = index;
    _notify();
  }

  void setQuery(String value) {
    query = value;
    _notify();
  }

  void clearError() {
    if (error == null) {
      return;
    }
    error = null;
    _notify();
  }

  bool matchesTab(int index, DownloadItem item) {
    return switch (index) {
      0 => true,
      1 => item.isActive,
      2 => item.isQueued || item.isPaused,
      3 => item.isCompleted,
      _ => item.isFailed,
    };
  }

  void setSortField(DownloadSortField field) {
    if (sortField == field) {
      sortDescending = !sortDescending;
    } else {
      sortField = field;
      sortDescending = field == DownloadSortField.progress ||
          field == DownloadSortField.speed ||
          field == DownloadSortField.size;
    }
    _notify();
  }

  void toggleSortDirection() {
    sortDescending = !sortDescending;
    _notify();
  }

  List<DownloadItem> visibleDownloads() {
    final current = snapshot;
    final q = query.trim().toLowerCase();
    if (identical(current, _cachedVisibleSnapshot) &&
        tabIndex == _cachedVisibleTab &&
        q == _cachedVisibleQuery &&
        sortField == _cachedVisibleSortField &&
        sortDescending == _cachedVisibleSortDescending) {
      return _cachedVisibleItems;
    }
    final all = current?.downloads ?? const <DownloadItem>[];
    final items = all.where((item) {
      final matchesQuery = q.isEmpty ||
          item.title.toLowerCase().contains(q) ||
          item.source.toLowerCase().contains(q) ||
          item.id.toLowerCase().contains(q) ||
          item.engine.toLowerCase().contains(q) ||
          item.status.toLowerCase().contains(q);
      return matchesTab(tabIndex, item) && matchesQuery;
    }).toList();
    if (sortField == DownloadSortField.added) {
      if (sortDescending) {
        final reversed = items.reversed.toList();
        items
          ..clear()
          ..addAll(reversed);
      }
    } else {
      items.sort((a, b) {
        final cmp = switch (sortField) {
          DownloadSortField.added => 0,
          DownloadSortField.title =>
            (a.title.isEmpty ? a.source : a.title).toLowerCase().compareTo((b.title.isEmpty ? b.source : b.title).toLowerCase()),
          DownloadSortField.progress => a.progress.compareTo(b.progress),
          DownloadSortField.speed => a.downloadSpeed.compareTo(b.downloadSpeed),
          DownloadSortField.size =>
            (a.totalBytes > a.completedBytes ? a.totalBytes : a.completedBytes)
                .compareTo(b.totalBytes > b.completedBytes ? b.totalBytes : b.completedBytes),
        };
        if (cmp != 0) {
          return sortDescending ? -cmp : cmp;
        }
        return sortDescending ? b.id.compareTo(a.id) : a.id.compareTo(b.id);
      });
    }
    _cachedVisibleSnapshot = current;
    _cachedVisibleTab = tabIndex;
    _cachedVisibleQuery = q;
    _cachedVisibleSortField = sortField;
    _cachedVisibleSortDescending = sortDescending;
    _cachedVisibleItems = items;
    return items;
  }

  DownloadItem? selectedDownload() {
    final id = selectedId;
    if (id == null) {
      return null;
    }
    return snapshot?.find(id);
  }

  Future<T?> run<T>(Future<T> Function(DlBitsClient client) action) async {
    final current = client;
    if (current == null || status != ConnectionStatus.connected) {
      error = 'not connected';
      _notify();
      return null;
    }
    error = null;
    _notify();
    try {
      final result = await action(current);
      try {
        snapshot = await current.snapshot();
      } catch (_) {
        error = 'snapshot refresh failed';
      }
      return result;
    } catch (e) {
      error = '$e';
      return null;
    } finally {
      _notify();
    }
  }

  Future<bool> perform(Future<void> Function(DlBitsClient client) action) async {
    final result = await run<dynamic>((client) async {
      await action(client);
      return true;
    });
    return result == true;
  }

  Future<void> _syncRemoteThemes(DlBitsClient active, int generation) async {
    try {
      final payload = await active.themes();
      if (_disposed || generation != _connectGeneration || client != active) {
        return;
      }
      if (applyRemoteThemes(payload)) {
        themesSynced = true;
        _notify();
      }
    } catch (_) {
    }
  }

  Future<ClassifyResult?> classifyInputRemote(String input, {String engine = EngineName.auto}) async {
    final active = client;
    if (active == null || status != ConnectionStatus.connected) {
      return null;
    }
    try {
      return await active.classifySource(input, engine: engine);
    } catch (_) {
      return null;
    }
  }

  @override
  void dispose() {
    _disposed = true;
    _connectGeneration++;
    _cancelReconnect();
    _androidRuntime.setSharedInputHandler(null);
    final keepAliveOnAndroid = Platform.isAndroid &&
        (mode == ConnectionMode.localManaged || hasActiveDownloads);
    if (!keepAliveOnAndroid) {
      unawaited(AndroidRuntime.setBackgroundService(active: false));
    }
    _logNotifyTimer?.cancel();
    _logNotifyTimer = null;
    _snapshotNotifyTimer?.cancel();
    _snapshotNotifyTimer = null;
    _events?.cancel();
    final previous = client;
    client = null;
    previous?.close();
    if (!keepAliveOnAndroid) {
      if (Platform.isAndroid) {
        unawaited(_androidRuntime.clearLocalServerUrl());
      }
      _stopProcess();
    }
    super.dispose();
  }
}
