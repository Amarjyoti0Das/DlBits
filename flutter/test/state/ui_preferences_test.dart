import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/state/ui_preferences.dart';
import 'package:dlbits/theme/theme_presets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  tearDown(resetRemoteThemes);

  test('UiPreferences setters report changes only when value changes', () {
    final prefs = UiPreferences();

    expect(prefs.setPreviewTheme('nord'), isTrue);
    expect(prefs.setPreviewTheme('nord'), isFalse);
    expect(prefs.previewTheme, 'nord');

    expect(prefs.setThemeMode(ThemeMode.dark), isTrue);
    expect(prefs.setThemeMode(ThemeMode.dark), isFalse);
    expect(prefs.themeMode, ThemeMode.dark);

    expect(prefs.setCompactCards(true), isTrue);
    expect(prefs.setCompactCards(true), isFalse);

    expect(prefs.setHapticFeedback(false), isTrue);
    expect(prefs.setHapticFeedback(false), isFalse);

    expect(prefs.setConfirmBeforeClear(false), isTrue);
    expect(prefs.setConfirmBeforeClear(false), isFalse);

    expect(prefs.setShowSpeedMeters(false), isTrue);
    expect(prefs.setShowSpeedMeters(false), isFalse);

    expect(prefs.setDefaultEngine(EngineName.ytDlp), isTrue);
    expect(prefs.setDefaultEngine(EngineName.ytDlp), isFalse);

    expect(prefs.setDefaultQualityPreset(MediaPreset.p1080), isTrue);
    expect(prefs.setDefaultQualityPreset(MediaPreset.p1080), isFalse);
  });

  test('applyRemoteThemes hydrates palettes and ignores non-hex auto tokens', () {
    final applied = applyRemoteThemes(<String, dynamic>{
      'order': <String>['auto', 'custom', 'tokyo'],
      'palettes': <String, dynamic>{
        'auto': <String, dynamic>{
          'primary': <String, dynamic>{'light': '4', 'dark': '4'},
        },
        'custom': <String, dynamic>{
          'primary': <String, dynamic>{'light': '#123456', 'dark': '#ABCDEF'},
          'secondary': <String, dynamic>{'light': '#223344', 'dark': '#556677'},
          'success': <String, dynamic>{'light': '#11AA22', 'dark': '#33CC44'},
          'warning': <String, dynamic>{'light': '#AA7700', 'dark': '#EEBB33'},
          'danger': <String, dynamic>{'light': '#AA1111', 'dark': '#FF4444'},
          'text': <String, dynamic>{'light': '#111111', 'dark': '#EEEEEE'},
          'muted': <String, dynamic>{'light': '#555555', 'dark': '#999999'},
          'border': <String, dynamic>{'light': '#CCCCCC', 'dark': '#333333'},
          'elevated': <String, dynamic>{'light': '#EAEAEA', 'dark': '#222222'},
          'pill_fg': <String, dynamic>{'light': '#FFFFFF', 'dark': '#000000'},
          'amber': <String, dynamic>{'light': '#AA5500', 'dark': '#FFAA44'},
          'blue': <String, dynamic>{'light': '#0055AA', 'dark': '#44AAFF'},
        },
      },
    });

    expect(applied, isTrue);
    expect(remoteThemeOrder, <String>['auto', 'custom', 'tokyo']);
    expect(tokensForPreset('custom', Brightness.dark).primary, const Color(0xFFABCDEF));
    expect(tokensForPreset('custom', Brightness.light).primary, const Color(0xFF123456));
    expect(tokensForPreset('custom', Brightness.dark).onPrimary, const Color(0xFF000000));

    resetRemoteThemes();
    expect(remoteThemeOrder, isEmpty);
  });

  test('applyRemoteThemes returns false for invalid payload', () {
    expect(applyRemoteThemes(<String, dynamic>{}), isFalse);
    expect(applyRemoteThemes(<String, dynamic>{'palettes': 'invalid'}), isFalse);
  });

  test('controller defaults to system theme and resolves cached, snapshot, and preview themes', () {
    final controller = DlBitsController();
    addTearDown(controller.dispose);

    expect(controller.effectiveTheme, AppDefaults.theme);
    expect(controller.themeMode, ThemeMode.system);

    controller.cachedTheme = 'nord';
    expect(controller.effectiveTheme, 'nord');

    controller.snapshot = const Snapshot(
      downloads: <DownloadItem>[],
      stats: GlobalStats(),
      health: EngineHealth(),
      config: AppConfig(downloadDir: '/tmp', theme: 'dracula'),
    );
    expect(controller.effectiveTheme, 'dracula');

    controller.setPreviewTheme('gruvbox');
    expect(controller.effectiveTheme, 'gruvbox');

    controller.setPreviewTheme(null);
    expect(controller.effectiveTheme, 'dracula');
  });
}
