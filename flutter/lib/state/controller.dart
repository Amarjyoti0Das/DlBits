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
import '../core/protocol_gen.dart';
import '../core/protocol.dart';
import '../core/timings.dart';
import '../theme/theme_presets.dart';
import 'android_runtime.dart';
import 'download_list_filter.dart';
import 'theme_persistence.dart';
import 'ui_preferences.dart';

part 'controller_actions.dart';
part 'controller_android.dart';
part 'controller_connection.dart';
part 'controller_sse.dart';
part 'controller_theme.dart';

enum ConnectionMode { localManaged, remote }

enum ConnectionStatus { disconnected, connecting, connected }

enum StartupPhase {
  preparing,
  startingEngine,
  connecting,
  syncing,
}

class GlobalLogEntry {
  const GlobalLogEntry({
    required this.jobId,
    required this.jobTitle,
    required this.message,
    required this.timestamp,
  });

  final String jobId;
  final String jobTitle;
  final String message;
  final DateTime timestamp;
}

class DlBitsController extends ChangeNotifier {
  DlBitsController({
    DlBitsClient Function(String url, {String token})? clientFactory,
  }) : _clientFactory = clientFactory ??
            ((String url, {String token = ''}) => DlBitsClient(url, token: token));

  static const int maxLogTailLines = 50;
  static const int maxGlobalLogLines = 2000;
  static const int speedHistoryCap = 40;

  final List<GlobalLogEntry> globalLogs = <GlobalLogEntry>[];
  final Map<String, List<String>> _seededJobLogs = <String, List<String>>{};

  void clearGlobalLogs() {
    globalLogs.clear();
    _notify();
  }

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
  String? engineFilter;
  DownloadSortField sortField = DownloadSortField.added;
  bool sortDescending = false;
  String? pendingSharedInput;
  String? cachedTheme;
  bool themesSynced = false;

  String? get previewTheme => preferences.previewTheme;
  set previewTheme(String? value) => preferences.previewTheme = value;

  String get effectiveTheme =>
      preferences.previewTheme ??
      snapshot?.config.theme ??
      cachedTheme ??
      AppDefaults.theme;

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

  void _applyPref(bool changed) {
    if (changed) {
      _notify();
    }
  }

  void setPreviewTheme(String? theme) {
    if (preferences.setPreviewTheme(theme)) {
      _notify(syncTheme: true);
    }
  }

  void setThemeMode(ThemeMode value) {
    final changed = preferences.setThemeMode(value);
    if (changed) {
      _themeModeModified = true;
      _notify(syncTheme: true);
    }
  }
  void setCompactCards(bool value) => _applyPref(preferences.setCompactCards(value));
  void setHapticFeedback(bool value) => _applyPref(preferences.setHapticFeedback(value));
  void setConfirmBeforeClear(bool value) => _applyPref(preferences.setConfirmBeforeClear(value));
  void setShowSpeedMeters(bool value) => _applyPref(preferences.setShowSpeedMeters(value));
  void setDefaultEngine(String value) => _applyPref(preferences.setDefaultEngine(value));
  void setDefaultQualityPreset(String value) => _applyPref(preferences.setDefaultQualityPreset(value));

  String? _url;
  String? _token;
  String _localExecutable = DlBitsAppIdentity.binaryName;
  String? _localConfigPath;
  String? _localDownloadDir;
  String? _localRpcUrl;
  String? _localRpcSecret;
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
  String? _cachedVisibleEngine;
  DownloadSortField _cachedVisibleSortField = DownloadSortField.added;
  bool _cachedVisibleSortDescending = false;
  List<DownloadItem> _cachedVisibleItems = const <DownloadItem>[];

  String get url => _url ?? '';
  String get token => _token ?? '';
  String get ytDlpChannel => _androidRuntime.ytDlpChannel;
  bool get ytDlpUpdateAvailable => Platform.isAndroid
      ? _ytDlpUpdateAvailable
      : (snapshot?.health.ytDlpUpdateAvailable ?? false);
  String get ytDlpLatestVersion => Platform.isAndroid
      ? _ytDlpLatestVersion
      : (snapshot?.health.ytDlpLatestVersion ?? '');
  bool get ytDlpUpdating => Platform.isAndroid
      ? _ytDlpUpdating
      : (_ytDlpUpdating || (snapshot?.health.ytDlpUpdating ?? false));
  bool get ytDlpCheckingUpdate => _ytDlpCheckingUpdate;
  Color? systemAccentColor;
  bool get hasActiveDownloads => snapshot?.downloads.any((d) => d.isActive || d.isQueued) ?? false;

  bool _ytDlpUpdateAvailable = false;
  String _ytDlpLatestVersion = '';
  bool _ytDlpUpdating = false;
  bool _ytDlpCheckingUpdate = false;
  bool _ytDlpStartupChecked = false;
  bool _bgServiceActive = false;
  bool _resumingInterrupted = false;
  bool _themeAppearanceHydrated = false;
  bool _themeModeModified = false;
  String _lastSyncedThemeKey = '';
  final Set<String> _pendingResumeIds = <String>{};
  int _lastBgActiveCount = -1;
  DateTime? _lastBgUpdateAt;
  String _lastBgServerUrl = '';
  String _lastBgServerToken = '';
  String _lastActiveIdsKey = '';

  void _setStartupPhase(StartupPhase phase) {
    if (startupPhase == phase) {
      return;
    }
    startupPhase = phase;
    _notify();
  }

  void _notify({bool syncTheme = false, bool syncService = false}) {
    if (!_disposed) {
      if (syncTheme) {
        _syncThemeAppearance();
      }
      if (syncService) {
        _syncBackgroundService();
      }
      notifyListeners();
    }
  }

  void _cancelReconnect() {
    _reconnect?.cancel();
    _reconnect = null;
  }

  Future<void> autoConnect() async {
    _androidRuntime.setSharedInputHandler(_receiveSharedInput);
    final initialShared = await _androidRuntime.consumeSharedInput();
    if (_disposed) return;
    if (initialShared != null) {
      pendingSharedInput = initialShared;
    }
    await loadSavedThemeAppearance();
    if (_disposed) return;
    await connectLocalManaged();
  }

  final Set<String> _selectedIds = <String>{};
  final List<int> _speedHistory = <int>[];
  final Map<String, List<int>> _itemSpeedHistory = <String, List<int>>{};

  Set<String> get selectedIds => Set<String>.unmodifiable(_selectedIds);
  List<int> get speedHistory => List<int>.unmodifiable(_speedHistory);
  List<int> speedHistoryFor(String id) {
    final samples = _itemSpeedHistory[id];
    if (samples == null || samples.isEmpty) {
      return const <int>[];
    }
    return List<int>.unmodifiable(samples);
  }

  void _recordSpeedSample(Snapshot next) {
    final sp = next.stats.downloadSpeed < 0 ? 0 : next.stats.downloadSpeed;
    if (_speedHistory.length >= speedHistoryCap) {
      _speedHistory.removeAt(0);
    }
    _speedHistory.add(sp);
    final present = <String>{};
    for (final item in next.downloads) {
      present.add(item.id);
      if (item.isActive || _itemSpeedHistory.containsKey(item.id)) {
        final list = _itemSpeedHistory.putIfAbsent(item.id, () => <int>[]);
        final itemSpeed = item.downloadSpeed < 0 ? 0 : item.downloadSpeed;
        if (list.length >= speedHistoryCap) {
          list.removeAt(0);
        }
        list.add(itemSpeed);
      }
    }
    _itemSpeedHistory.removeWhere((id, _) => !present.contains(id));
  }

  void _pruneSelectedIds(Snapshot next) {
    if (_selectedIds.isEmpty) {
      return;
    }
    final present = next.downloads.map((d) => d.id).toSet();
    _selectedIds.removeWhere((id) => !present.contains(id));
  }

  void toggleSelect(String id) {
    if (id.isEmpty) {
      return;
    }
    if (!_selectedIds.remove(id)) {
      _selectedIds.add(id);
    }
    _notify();
  }

  void selectRange(List<DownloadItem> visible, String toId) {
    final anchorId = selectedId;
    if (anchorId == null || anchorId.isEmpty) {
      toggleSelect(toId);
      return;
    }
    final start = visible.indexWhere((d) => d.id == anchorId);
    final end = visible.indexWhere((d) => d.id == toId);
    if (start < 0 || end < 0) {
      toggleSelect(toId);
      return;
    }
    final lo = min(start, end);
    final hi = max(start, end);
    for (var i = lo; i <= hi; i++) {
      _selectedIds.add(visible[i].id);
    }
    _notify();
  }

  void selectAll(Iterable<String> ids) {
    final before = _selectedIds.length;
    for (final id in ids) {
      if (id.isNotEmpty) {
        _selectedIds.add(id);
      }
    }
    if (_selectedIds.length != before) {
      _notify();
    }
  }

  void selectAllVisible() {
    selectAll(visibleDownloads().map((d) => d.id));
  }

  void clearSelection() {
    if (_selectedIds.isEmpty) {
      return;
    }
    _selectedIds.clear();
    _notify();
  }

  void setEngineFilter(String? engine) {
    final next = (engine == null || engine.trim().isEmpty) ? null : engine.trim().toLowerCase();
    if (engineFilter == next) {
      return;
    }
    engineFilter = next;
    _notify();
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

  bool matchesTab(int index, DownloadItem item) =>
      matchesDownloadTab(index, item);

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
        engineFilter == _cachedVisibleEngine &&
        sortField == _cachedVisibleSortField &&
        sortDescending == _cachedVisibleSortDescending) {
      return _cachedVisibleItems;
    }
    final items = filterAndSortDownloads(
      all: current?.downloads ?? const <DownloadItem>[],
      tabIndex: tabIndex,
      query: q,
      sortField: sortField,
      sortDescending: sortDescending,
      engineFilter: engineFilter,
    );
    _cachedVisibleSnapshot = current;
    _cachedVisibleTab = tabIndex;
    _cachedVisibleQuery = q;
    _cachedVisibleEngine = engineFilter;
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
        _notify(syncTheme: true, syncService: true);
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

  void _cancelNotifyTimers() {
    _logNotifyTimer?.cancel();
    _logNotifyTimer = null;
    _snapshotNotifyTimer?.cancel();
    _snapshotNotifyTimer = null;
  }

  @override
  void dispose() {
    _disposed = true;
    _connectGeneration++;
    _cancelReconnect();
    _cancelNotifyTimers();
    _androidRuntime.setSharedInputHandler(null);
    final keepAliveOnAndroid = Platform.isAndroid &&
        (mode == ConnectionMode.localManaged || hasActiveDownloads);
    if (!keepAliveOnAndroid) {
      unawaited(AndroidRuntime.setBackgroundService(active: false));
    }
    _events?.cancel();
    final previous = client;
    client = null;
    previous?.close();
    super.dispose();
  }
}
