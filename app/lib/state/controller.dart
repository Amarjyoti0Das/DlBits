import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:math';
import 'dart:ui';

import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart' show ThemeMode;

import '../api/client.dart';
import '../api/models_config.dart';
import '../api/models_download.dart';
import '../core/format.dart';
import '../core/timings.dart';
import '../theme/theme_presets.dart';
import 'android_runtime.dart';
import 'ui_preferences.dart';

part 'controller_actions.dart';
part 'controller_android.dart';
part 'controller_connection.dart';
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
    final generation = _connectGeneration;
    error = null;
    _notify();
    try {
      final result = await action(current);
      if (_disposed || generation != _connectGeneration || client != current) {
        return result;
      }
      try {
        final next = await current.snapshot();
        if (_disposed || generation != _connectGeneration || client != current) {
          return result;
        }
        snapshot = next;
      } catch (_) {
        if (!_disposed && generation == _connectGeneration && client == current) {
          error = 'snapshot refresh failed';
        }
      }
      return result;
    } catch (e) {
      if (!_disposed && generation == _connectGeneration && client == current) {
        error = '$e';
      }
      return null;
    } finally {
      if (!_disposed && generation == _connectGeneration && client == current) {
        _notify();
      }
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
