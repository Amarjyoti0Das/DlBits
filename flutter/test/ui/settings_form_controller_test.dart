import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/ui/screens/settings/settings_form_controller.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

Snapshot _snapshotWithConfig(AppConfig config, {bool externalAria2 = false}) {
  return Snapshot(
    downloads: const <DownloadItem>[],
    stats: const GlobalStats(),
    health: EngineHealth(
      aria2Available: true,
      aria2External: externalAria2,
      aria2Message: 'ok',
      ytDlpAvailable: true,
      ytDlpOutdated: false,
      ytDlpMessage: 'ok',
      ffmpegAvailable: true,
      ffmpegMessage: 'ok',
      historyWarning: '',
    ),
    config: config,
  );
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('dirty tracking detects changes and normalizes empty limits', () {
    final ctrl = DlBitsController()
      ..snapshot = _snapshotWithConfig(
        const AppConfig(
          downloadDir: '/downloads',
          maxConcurrentDownloads: 3,
          aria2Split: 8,
          aria2MaxConnPerServer: 8,
          globalDownloadLimit: '0',
          globalUploadLimit: '0',
          ytDlpAudioFormat: AudioFormats.mp3,
          theme: 'auto',
        ),
      );
    final form = SettingsFormController(ctrl);
    addTearDown(() {
      form.dispose();
      ctrl.dispose();
    });

    expect(form.computeDirty(), isFalse);
    expect(form.validationError(), isNull);

    form.downLimit.text = '   ';
    expect(form.computeDirty(), isFalse);

    form.dir.text = '/tmp/other';
    expect(form.computeDirty(), isTrue);

    form.dir.text = '/downloads';
    expect(form.computeDirty(), isFalse);
  });

  test('validation checks required directory, limits, and skips read-only external aria2 fields', () {
    final ctrl = DlBitsController()
      ..snapshot = _snapshotWithConfig(
        const AppConfig(
          downloadDir: '/downloads',
          maxConcurrentDownloads: 3,
          aria2Split: 8,
          aria2MaxConnPerServer: 8,
        ),
      );
    final form = SettingsFormController(ctrl);
    addTearDown(() {
      form.dispose();
      ctrl.dispose();
    });

    form.dir.text = '  ';
    expect(form.validationError(), 'Download directory cannot be empty');

    form.dir.text = '/downloads';
    form.maxConcurrent.text = '99';
    expect(
      form.validationError(),
      'Max active downloads must be between 1 and ${AppDefaults.maxConcurrentDownloadsLimit}',
    );

    form.maxConcurrent.text = '4';
    form.split.text = '0';
    expect(
      form.validationError(),
      'aria2c splits must be between 1 and ${AppDefaults.maxAria2SplitLimit}',
    );

    ctrl.snapshot = _snapshotWithConfig(ctrl.snapshot!.config, externalAria2: true);
    expect(form.validationError(), isNull);
  });

  test('buildUpdatedConfig preserves external aria2 values and clear secret flag', () {
    final ctrl = DlBitsController()
      ..snapshot = _snapshotWithConfig(
        const AppConfig(
          downloadDir: '/downloads',
          maxConcurrentDownloads: 3,
          aria2Split: 8,
          aria2MaxConnPerServer: 8,
          globalDownloadLimit: '5M',
          externalRpcSecretSet: true,
        ),
      );
    final form = SettingsFormController(ctrl);
    addTearDown(() {
      form.dispose();
      ctrl.dispose();
    });

    form.dir.text = '/new';
    form.maxConcurrent.text = '5';
    form.downLimit.text = '10M';
    form.setClearExternalRpcSecret(true);

    final updated = form.buildUpdatedConfig();
    expect(updated.downloadDir, '/new');
    expect(updated.maxConcurrentDownloads, 5);
    expect(updated.globalDownloadLimit, '10M');
    expect(updated.clearExternalRpcSecret, isTrue);
    expect(updated.externalRpcSecretSet, isFalse);

    ctrl.snapshot = _snapshotWithConfig(ctrl.snapshot!.config, externalAria2: true);
    final extUpdated = form.buildUpdatedConfig();
    expect(extUpdated.globalDownloadLimit, '5M');
    expect(extUpdated.clearExternalRpcSecret, isFalse);
    expect(extUpdated.externalRpcSecretSet, isTrue);
  });

  test('per-field validation checks speed limits and external rpc url', () {
    final ctrl = DlBitsController()
      ..snapshot = _snapshotWithConfig(
        const AppConfig(
          downloadDir: '/downloads',
          maxConcurrentDownloads: 3,
          aria2Split: 8,
          aria2MaxConnPerServer: 8,
        ),
      );
    final form = SettingsFormController(ctrl);
    addTearDown(() {
      form.dispose();
      ctrl.dispose();
    });

    form.downLimit.text = '5X';
    expect(form.downLimitError, isNotNull);
    expect(form.validationError(), form.downLimitError);

    form.downLimit.text = '10M';
    expect(form.downLimitError, isNull);

    form.upLimit.text = '0';
    expect(form.upLimitError, isNull);

    form.externalRpcUrl.text = 'ftp://127.0.0.1:6800/jsonrpc';
    expect(form.externalRpcUrlError, isNotNull);
    expect(form.validationError(), form.externalRpcUrlError);

    form.externalRpcUrl.text = 'http://127.0.0.1:6800/jsonrpc';
    expect(form.externalRpcUrlError, isNull);
    expect(form.validationError(), isNull);
  });

  test('discardChanges, stepNumericField, setSpeedLimit, and section resets work', () {
    final ctrl = DlBitsController()
      ..snapshot = _snapshotWithConfig(
        const AppConfig(
          downloadDir: '/downloads',
          maxConcurrentDownloads: 3,
          aria2Split: 8,
          aria2MaxConnPerServer: 8,
          globalDownloadLimit: '0',
          globalUploadLimit: '0',
          ytDlpCookiesFile: '/tmp/cookies.txt',
          ytDlpAudioFormat: AudioFormats.mp3,
          ytDlpVideoFormat: VideoFormats.mp4,
          theme: 'auto',
        ),
      );
    final form = SettingsFormController(ctrl);
    addTearDown(() {
      form.dispose();
      ctrl.dispose();
    });

    form.stepNumericField(form.maxConcurrent, delta: -10, min: 1, max: 32);
    expect(form.maxConcurrent.text, '1');
    form.stepNumericField(form.maxConcurrent, delta: 99, min: 1, max: 32);
    expect(form.maxConcurrent.text, '32');

    form.setSpeedLimit(download: true, value: '25M');
    expect(form.downLimit.text, '25M');
    expect(form.computeDirty(), isTrue);

    form.discardChanges();
    expect(form.maxConcurrent.text, '3');
    expect(form.downLimit.text, '0');
    expect(form.computeDirty(), isFalse);

    form.dir.text = '/custom/dir';
    form.maxConcurrent.text = '12';
    ctrl.setDefaultEngine(EngineName.aria2);
    ctrl.setConfirmBeforeClear(false);
    form.resetDownloadsDefaults();
    expect(form.dir.text, '/custom/dir');
    expect(form.maxConcurrent.text, '${AppDefaults.maxConcurrentDownloads}');
    expect(ctrl.defaultEngine, AppDefaults.engine);
    expect(ctrl.confirmBeforeClear, isTrue);

    form.split.text = '16';
    form.maxConn.text = '12';
    form.downLimit.text = '5M';
    form.proxy.text = 'http://127.0.0.1:8080';
    form.userAgent.text = 'CustomUA';
    form.resetNetworkDefaults();
    expect(form.split.text, '${AppDefaults.aria2Split}');
    expect(form.maxConn.text, '${AppDefaults.aria2MaxConnPerServer}');
    expect(form.downLimit.text, '0');
    expect(form.proxy.text, isEmpty);
    expect(form.userAgent.text, isEmpty);

    form.setVideoFormat(VideoFormats.mkv);
    form.setAudioFormat(AudioFormats.opus);
    form.setSubtitles(true);
    form.setUseAria2(false);
    form.resetMediaDefaults();
    expect(form.videoFormat, AppDefaults.videoFormat);
    expect(form.audioFormat, AppDefaults.audioFormat);
    expect(form.subtitles, isFalse);
    expect(form.useAria2, AppDefaults.ytDlpUseAria2);
    expect(form.cookies.text, isEmpty);

    form.setTheme('tokyo');
    ctrl.setThemeMode(ThemeMode.dark);
    ctrl.setCompactCards(true);
    ctrl.setShowSpeedMeters(false);
    ctrl.setHapticFeedback(false);
    form.resetAppearanceDefaults();
    expect(form.theme, AppDefaults.theme);
    expect(ctrl.themeMode, ThemeMode.system);
    expect(ctrl.compactCards, isFalse);
    expect(ctrl.showSpeedMeters, isTrue);
    expect(ctrl.hapticFeedback, isTrue);
  });
}
