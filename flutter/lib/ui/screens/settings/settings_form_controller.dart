import 'dart:async';

import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../core/timings.dart';
import '../../../state/controller.dart';

class SettingsFormController extends ChangeNotifier {
  SettingsFormController(this.controller) {
    final cfg = controller.snapshot?.config ?? const AppConfig(downloadDir: '');
    final initialAudioFormat = cfg.ytDlpAudioFormat.trim().toLowerCase();
    _audioFormat = AudioFormats.all.contains(initialAudioFormat) ? initialAudioFormat : AppDefaults.audioFormat;
    final initialVideoFormat = cfg.ytDlpVideoFormat.trim().toLowerCase();
    _videoFormat = VideoFormats.all.contains(initialVideoFormat) ? initialVideoFormat : AppDefaults.videoFormat;
    _theme = cfg.theme.isEmpty ? AppDefaults.theme : cfg.theme;
    _subtitles = cfg.ytDlpSubtitles;
    _useAria2 = cfg.ytDlpUseAria2;
    _initial = _snapshotConfig(cfg);
    dir = TextEditingController(text: cfg.downloadDir);
    maxConcurrent = TextEditingController(text: '${cfg.maxConcurrentDownloads}');
    split = TextEditingController(text: '${cfg.aria2Split}');
    maxConn = TextEditingController(text: '${cfg.aria2MaxConnPerServer}');
    downLimit = TextEditingController(text: cfg.globalDownloadLimit);
    upLimit = TextEditingController(text: cfg.globalUploadLimit);
    userAgent = TextEditingController(text: cfg.userAgent);
    proxy = TextEditingController(text: cfg.proxyUrl);
    cookies = TextEditingController(text: cfg.ytDlpCookiesFile);
    externalRpcUrl = TextEditingController(text: cfg.externalRpcUrl);
    externalRpcSecret = TextEditingController(text: cfg.externalRpcSecret);
    serverUrl = TextEditingController(
      text: controller.url.isEmpty ? AppDefaults.defaultRemoteUrl : controller.url,
    );
    serverToken = TextEditingController(text: controller.token);
    for (final field in _watchedControllers) {
      field.addListener(updateDirty);
    }
  }

  final DlBitsController controller;
  late AppConfig _initial;
  late final TextEditingController dir;
  late final TextEditingController maxConcurrent;
  late final TextEditingController split;
  late final TextEditingController maxConn;
  late final TextEditingController downLimit;
  late final TextEditingController upLimit;
  late final TextEditingController userAgent;
  late final TextEditingController proxy;
  late final TextEditingController cookies;
  late final TextEditingController externalRpcUrl;
  late final TextEditingController externalRpcSecret;
  late final TextEditingController serverUrl;
  late final TextEditingController serverToken;
  late String _audioFormat;
  late String _videoFormat;
  late String _theme;
  late bool _subtitles;
  late bool _useAria2;
  bool _clearExternalRpcSecret = false;
  bool _dirty = false;
  bool _saving = false;
  bool _justSaved = false;
  bool _disposed = false;
  Timer? _autoSaveTimer;
  Timer? _savedIndicatorTimer;
  static final RegExp _speedLimitPattern = RegExp(r'^(0|[1-9]\d*[kKmMgG]?)$');

  void Function(String message)? onMessage;
  VoidCallback? onSavedClose;

  AppConfig get initial => _initial;
  String get audioFormat => _audioFormat;
  String get videoFormat => _videoFormat;
  String get theme => _theme;
  bool get subtitles => _subtitles;
  bool get useAria2 => _useAria2;
  bool get clearExternalRpcSecret => _clearExternalRpcSecret;
  bool get dirty => _dirty;
  bool get saving => _saving;
  bool get justSaved => _justSaved;
  bool get isExternalAria2 => controller.snapshot?.health.aria2External ?? false;

  List<TextEditingController> get _watchedControllers => [
        dir,
        maxConcurrent,
        split,
        maxConn,
        downLimit,
        upLimit,
        userAgent,
        proxy,
        cookies,
        externalRpcUrl,
        externalRpcSecret,
      ];

  AppConfig _snapshotConfig(AppConfig cfg) {
    final audioFmt = cfg.ytDlpAudioFormat.trim().toLowerCase();
    final videoFmt = cfg.ytDlpVideoFormat.trim().toLowerCase();
    return AppConfig(
      downloadDir: cfg.downloadDir.trim(),
      maxConcurrentDownloads: cfg.maxConcurrentDownloads,
      aria2Split: cfg.aria2Split,
      aria2MaxConnPerServer: cfg.aria2MaxConnPerServer,
      globalDownloadLimit: cfg.globalDownloadLimit.trim().isEmpty ? '0' : cfg.globalDownloadLimit.trim(),
      globalUploadLimit: cfg.globalUploadLimit.trim().isEmpty ? '0' : cfg.globalUploadLimit.trim(),
      userAgent: cfg.userAgent,
      proxyUrl: cfg.proxyUrl.trim(),
      externalRpcUrl: cfg.externalRpcUrl,
      externalRpcSecret: cfg.externalRpcSecret,
      externalRpcSecretSet: cfg.externalRpcSecretSet,
      ytDlpUseAria2: cfg.ytDlpUseAria2,
      ytDlpAudioFormat: AudioFormats.all.contains(audioFmt) ? audioFmt : AppDefaults.audioFormat,
      ytDlpVideoFormat: VideoFormats.all.contains(videoFmt) ? videoFmt : AppDefaults.videoFormat,
      ytDlpSubtitles: cfg.ytDlpSubtitles,
      ytDlpCookiesFile: cfg.ytDlpCookiesFile.trim(),
      theme: cfg.theme.isEmpty ? AppDefaults.theme : cfg.theme,
    );
  }

  void setAudioFormat(String value) {
    _audioFormat = value;
    updateDirty(immediate: true);
    _safeNotify();
  }

  void setVideoFormat(String value) {
    _videoFormat = value;
    updateDirty(immediate: true);
    _safeNotify();
  }

  void setTheme(String value) {
    _theme = value;
    controller.setPreviewTheme(value);
    updateDirty(immediate: true);
    _safeNotify();
  }

  void setSubtitles(bool value) {
    _subtitles = value;
    updateDirty(immediate: true);
    _safeNotify();
  }

  void setUseAria2(bool value) {
    _useAria2 = value;
    updateDirty(immediate: true);
    _safeNotify();
  }

  void setClearExternalRpcSecret(bool value, {bool saveImmediately = false}) {
    _clearExternalRpcSecret = value;
    if (saveImmediately) {
      updateDirty(immediate: true);
    }
    _safeNotify();
  }

  void notifyPreferenceChanged() {
    _safeNotify();
  }

  void resetTuningDefaults() {
    split.text = '8';
    maxConn.text = '8';
    updateDirty(immediate: true);
    _safeNotify();
  }

  void clearSpeedLimits() {
    downLimit.text = '0';
    upLimit.text = '0';
    updateDirty(immediate: true);
    _safeNotify();
  }

  void clearProxy() {
    proxy.clear();
    updateDirty(immediate: true);
    _safeNotify();
  }

  void clearUserAgent() {
    userAgent.clear();
    updateDirty(immediate: true);
    _safeNotify();
  }

  void setUserAgent(String value) {
    userAgent.text = value;
    updateDirty(immediate: true);
    _safeNotify();
  }

  void clearCookies() {
    cookies.clear();
    updateDirty(immediate: true);
    _safeNotify();
  }

  void stepNumericField(
    TextEditingController field, {
    required int delta,
    required int min,
    required int max,
  }) {
    final current = int.tryParse(field.text.trim()) ?? min;
    final next = (current + delta).clamp(min, max);
    field.text = '$next';
    updateDirty(immediate: true);
    _safeNotify();
  }

  void setSpeedLimit({required bool download, required String value}) {
    final target = download ? downLimit : upLimit;
    target.text = value;
    updateDirty(immediate: true);
    _safeNotify();
  }

  void discardChanges() {
    _autoSaveTimer?.cancel();
    _savedIndicatorTimer?.cancel();
    _justSaved = false;
    dir.text = _initial.downloadDir;
    maxConcurrent.text = '${_initial.maxConcurrentDownloads}';
    split.text = '${_initial.aria2Split}';
    maxConn.text = '${_initial.aria2MaxConnPerServer}';
    downLimit.text = _initial.globalDownloadLimit;
    upLimit.text = _initial.globalUploadLimit;
    userAgent.text = _initial.userAgent;
    proxy.text = _initial.proxyUrl;
    cookies.text = _initial.ytDlpCookiesFile;
    externalRpcUrl.text = _initial.externalRpcUrl;
    externalRpcSecret.text = _initial.externalRpcSecret;
    _audioFormat = _initial.ytDlpAudioFormat;
    _videoFormat = _initial.ytDlpVideoFormat;
    _theme = _initial.theme;
    _subtitles = _initial.ytDlpSubtitles;
    _useAria2 = _initial.ytDlpUseAria2;
    _clearExternalRpcSecret = false;
    controller.setPreviewTheme(null);
    updateDirty();
    _safeNotify();
  }

  void resetDownloadsDefaults() {
    maxConcurrent.text = '${AppDefaults.maxConcurrentDownloads}';
    controller.setDefaultEngine(AppDefaults.engine);
    controller.setConfirmBeforeClear(true);
    updateDirty(immediate: true);
    _safeNotify();
  }

  void resetNetworkDefaults() {
    if (isExternalAria2) {
      return;
    }
    split.text = '${AppDefaults.aria2Split}';
    maxConn.text = '${AppDefaults.aria2MaxConnPerServer}';
    downLimit.text = AppDefaults.globalLimit;
    upLimit.text = AppDefaults.globalLimit;
    proxy.clear();
    userAgent.clear();
    updateDirty(immediate: true);
    _safeNotify();
  }

  void resetMediaDefaults() {
    controller.setDefaultQualityPreset(AppDefaults.preset);
    _videoFormat = AppDefaults.videoFormat;
    _audioFormat = AppDefaults.audioFormat;
    _subtitles = false;
    _useAria2 = AppDefaults.ytDlpUseAria2;
    cookies.clear();
    updateDirty(immediate: true);
    _safeNotify();
  }

  void resetAppearanceDefaults() {
    _theme = AppDefaults.theme;
    controller.setPreviewTheme(AppDefaults.theme);
    controller.setThemeMode(ThemeMode.system);
    controller.setCompactCards(false);
    controller.setShowSpeedMeters(true);
    controller.setHapticFeedback(true);
    updateDirty(immediate: true);
    _safeNotify();
  }

  void cancelAutoSave() {
    _autoSaveTimer?.cancel();
  }

  bool computeDirty() {
    final nextDown = downLimit.text.trim().isEmpty ? '0' : downLimit.text.trim();
    final nextUp = upLimit.text.trim().isEmpty ? '0' : upLimit.text.trim();
    return dir.text.trim() != _initial.downloadDir ||
        maxConcurrent.text.trim() != '${_initial.maxConcurrentDownloads}' ||
        split.text.trim() != '${_initial.aria2Split}' ||
        maxConn.text.trim() != '${_initial.aria2MaxConnPerServer}' ||
        nextDown != _initial.globalDownloadLimit ||
        nextUp != _initial.globalUploadLimit ||
        userAgent.text.trim() != _initial.userAgent.trim() ||
        proxy.text.trim() != _initial.proxyUrl ||
        externalRpcUrl.text.trim() != _initial.externalRpcUrl.trim() ||
        externalRpcSecret.text.trim() != _initial.externalRpcSecret.trim() ||
        _clearExternalRpcSecret ||
        _audioFormat != _initial.ytDlpAudioFormat ||
        _videoFormat != _initial.ytDlpVideoFormat ||
        cookies.text.trim() != _initial.ytDlpCookiesFile ||
        _theme != _initial.theme ||
        _subtitles != _initial.ytDlpSubtitles ||
        _useAria2 != _initial.ytDlpUseAria2;
  }

  void updateDirty({bool immediate = false}) {
    final next = computeDirty();
    final clearSaved = next && _justSaved;
    if (clearSaved) {
      _savedIndicatorTimer?.cancel();
    }
    if (next != _dirty || clearSaved) {
      _dirty = next;
      if (clearSaved) {
        _justSaved = false;
      }
      _safeNotify();
    }
    if (next) {
      _scheduleAutoSave(immediate: immediate);
    } else {
      _autoSaveTimer?.cancel();
    }
  }

  void _markJustSaved() {
    _savedIndicatorTimer?.cancel();
    if (_disposed) {
      return;
    }
    _justSaved = true;
    _safeNotify();
    _savedIndicatorTimer = Timer(DlBitsTimings.settingsSavedIndicator, () {
      if (!_disposed && _justSaved) {
        _justSaved = false;
        _safeNotify();
      }
    });
  }

  void _scheduleAutoSave({bool immediate = false}) {
    _autoSaveTimer?.cancel();
    if (immediate) {
      unawaited(save(silent: true));
      return;
    }
    _autoSaveTimer = Timer(DlBitsTimings.settingsAutoSaveDebounce, () {
      if (!_disposed && computeDirty()) {
        unawaited(save(silent: true));
      }
    });
  }

  String? get dirError {
    if (dir.text.trim().isEmpty) {
      return 'Download directory cannot be empty';
    }
    return null;
  }

  String? get maxConcurrentError {
    final parsedMaxConcurrent = int.tryParse(maxConcurrent.text.trim());
    if (parsedMaxConcurrent == null ||
        parsedMaxConcurrent < 1 ||
        parsedMaxConcurrent > AppDefaults.maxConcurrentDownloadsLimit) {
      return 'Max active downloads must be between 1 and ${AppDefaults.maxConcurrentDownloadsLimit}';
    }
    return null;
  }

  String? get splitError {
    if (isExternalAria2) {
      return null;
    }
    final parsedSplit = int.tryParse(split.text.trim());
    if (parsedSplit == null || parsedSplit < 1 || parsedSplit > AppDefaults.maxAria2SplitLimit) {
      return 'aria2c splits must be between 1 and ${AppDefaults.maxAria2SplitLimit}';
    }
    return null;
  }

  String? get maxConnError {
    if (isExternalAria2) {
      return null;
    }
    final parsedMaxConn = int.tryParse(maxConn.text.trim());
    if (parsedMaxConn == null ||
        parsedMaxConn < 1 ||
        parsedMaxConn > AppDefaults.maxAria2ConnPerServerLimit) {
      return 'Connections per server must be between 1 and ${AppDefaults.maxAria2ConnPerServerLimit}';
    }
    return null;
  }

  String? _speedLimitError(String raw) {
    if (isExternalAria2) {
      return null;
    }
    final trimmed = raw.trim();
    if (trimmed.isEmpty || _speedLimitPattern.hasMatch(trimmed)) {
      return null;
    }
    return 'Use 0 for unlimited, or a value like 500K, 5M, or 1G';
  }

  String? get downLimitError => _speedLimitError(downLimit.text);

  String? get upLimitError => _speedLimitError(upLimit.text);

  String? get externalRpcUrlError {
    if (isExternalAria2) {
      return null;
    }
    final trimmed = externalRpcUrl.text.trim();
    if (trimmed.isEmpty) {
      return null;
    }
    final uri = Uri.tryParse(trimmed);
    if (uri == null || (uri.scheme != 'http' && uri.scheme != 'https') || uri.host.isEmpty) {
      return 'External RPC URL must start with http:// or https://';
    }
    return null;
  }

  String? validationError() {
    final fieldError = dirError ??
        maxConcurrentError ??
        splitError ??
        maxConnError ??
        downLimitError ??
        upLimitError ??
        externalRpcUrlError;
    if (fieldError != null) {
      return fieldError;
    }
    if (!AudioFormats.all.contains(_audioFormat)) {
      return 'Audio format must be mp3, opus, or m4a';
    }
    if (!VideoFormats.all.contains(_videoFormat)) {
      return 'Video format must be mp4, mkv, or webm';
    }
    return null;
  }

  AppConfig buildUpdatedConfig() {
    final externalAria2 = isExternalAria2;
    final parsedMaxConcurrent = int.parse(maxConcurrent.text.trim());
    final parsedSplit = externalAria2 ? _initial.aria2Split : int.tryParse(split.text.trim());
    final parsedMaxConn = externalAria2 ? _initial.aria2MaxConnPerServer : int.tryParse(maxConn.text.trim());
    return AppConfig(
      downloadDir: dir.text.trim(),
      maxConcurrentDownloads: parsedMaxConcurrent,
      aria2Split: parsedSplit ?? _initial.aria2Split,
      aria2MaxConnPerServer: parsedMaxConn ?? _initial.aria2MaxConnPerServer,
      globalDownloadLimit: externalAria2
          ? _initial.globalDownloadLimit
          : (downLimit.text.trim().isEmpty ? '0' : downLimit.text.trim()),
      globalUploadLimit: externalAria2
          ? _initial.globalUploadLimit
          : (upLimit.text.trim().isEmpty ? '0' : upLimit.text.trim()),
      userAgent: externalAria2 ? _initial.userAgent : userAgent.text.trim(),
      proxyUrl: externalAria2 ? _initial.proxyUrl : proxy.text.trim(),
      externalRpcUrl: externalAria2 ? _initial.externalRpcUrl : externalRpcUrl.text.trim(),
      externalRpcSecret: externalAria2
          ? _initial.externalRpcSecret
          : (_clearExternalRpcSecret ? '' : externalRpcSecret.text.trim()),
      externalRpcSecretSet: externalAria2
          ? _initial.externalRpcSecretSet
          : (_clearExternalRpcSecret ? false : _initial.externalRpcSecretSet),
      clearExternalRpcSecret: externalAria2 ? false : _clearExternalRpcSecret,
      ytDlpUseAria2: _useAria2,
      ytDlpAudioFormat: _audioFormat,
      ytDlpVideoFormat: _videoFormat,
      ytDlpSubtitles: _subtitles,
      ytDlpCookiesFile: cookies.text.trim(),
      theme: _theme,
    );
  }

  Future<void> save({bool silent = false}) async {
    if (_saving) {
      return;
    }
    final err = validationError();
    if (err != null) {
      if (!silent && !_disposed) {
        onMessage?.call(err);
      }
      return;
    }
    await saveConfig(buildUpdatedConfig(), silent: silent);
  }

  Future<void> saveConfig(
    AppConfig updated, {
    bool silent = false,
    bool fromDispose = false,
  }) async {
    if (_saving) {
      return;
    }
    _saving = true;
    if (!_disposed && !fromDispose) {
      _safeNotify();
    }
    AppConfig? saved;
    try {
      saved = await controller.updateConfig(updated);
    } finally {
      _saving = false;
      if (!_disposed && !fromDispose) {
        _safeNotify();
      }
    }
    if (_disposed || fromDispose) {
      return;
    }
    if (saved != null) {
      controller.setPreviewTheme(null);
      _clearExternalRpcSecret = false;
      _initial = _snapshotConfig(saved);
      updateDirty();
      _markJustSaved();
      if (!silent) {
        onSavedClose?.call();
      }
    } else {
      if (controller.error != null) {
        onMessage?.call(controller.error!);
      }
    }
  }

  void _safeNotify() {
    if (!_disposed) {
      notifyListeners();
    }
  }

  @override
  void dispose() {
    final flushPending = (_autoSaveTimer?.isActive ?? false) && computeDirty();
    _autoSaveTimer?.cancel();
    _savedIndicatorTimer?.cancel();
    if (flushPending && validationError() == null) {
      unawaited(saveConfig(buildUpdatedConfig(), silent: true, fromDispose: true));
    }
    _disposed = true;
    for (final field in _watchedControllers) {
      field.removeListener(updateDirty);
    }
    dir.dispose();
    maxConcurrent.dispose();
    split.dispose();
    maxConn.dispose();
    downLimit.dispose();
    upLimit.dispose();
    userAgent.dispose();
    proxy.dispose();
    cookies.dispose();
    externalRpcUrl.dispose();
    externalRpcSecret.dispose();
    serverUrl.dispose();
    serverToken.dispose();
    if (controller.previewTheme != null) {
      final ctrl = controller;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        ctrl.setPreviewTheme(null);
      });
    }
    super.dispose();
  }
}
