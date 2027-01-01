import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/theme/theme_presets.dart';
import 'package:dlbits/ui/dialogs/add_download/add_download_dialog.dart';
import 'package:dlbits/ui/screens/connect/connection_screen.dart';
import 'package:dlbits/ui/screens/settings/settings_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('appThemeForPreset applies centralized DlBitsRadii tokens', () {
    for (final brightness in Brightness.values) {
      final theme = appThemeForPreset('auto', brightness);
      final cardShape = theme.cardTheme.shape as RoundedRectangleBorder;
      final dialogShape = theme.dialogTheme.shape as RoundedRectangleBorder;
      final sheetShape = theme.bottomSheetTheme.shape as RoundedRectangleBorder;
      final tileShape = theme.listTileTheme.shape as RoundedRectangleBorder;
      final inputBorder = theme.inputDecorationTheme.border as OutlineInputBorder;

      expect(cardShape.borderRadius, BorderRadius.circular(DlBitsRadii.card));
      expect(dialogShape.borderRadius, BorderRadius.circular(DlBitsRadii.dialog));
      expect(
        sheetShape.borderRadius,
        const BorderRadius.vertical(top: Radius.circular(DlBitsRadii.sheet)),
      );
      expect(tileShape.borderRadius, BorderRadius.circular(DlBitsRadii.tile));
      expect(inputBorder.borderRadius, BorderRadius.circular(DlBitsRadii.input));
      expect(
        theme.navigationBarTheme.iconTheme?.resolve(<WidgetState>{})?.size,
        DlBitsIconSizes.nav,
      );
      expect(theme.navigationRailTheme.selectedIconTheme?.size, DlBitsIconSizes.xxl);
    }
  });

  test('appThemeForPreset supports new presets with rounded cards', () {
    for (final preset in <String>['kanagawa', 'everforest', 'solarized']) {
      final theme = appThemeForPreset(preset, Brightness.dark);
      expect(theme.extension<DlBitsSemanticColors>(), isNotNull);
      final cardShape = theme.cardTheme.shape as RoundedRectangleBorder;
      expect(cardShape.borderRadius, BorderRadius.circular(DlBitsRadii.card));
      final preview = themePreviewColors(preset, Brightness.dark);
      expect(preview.accents.length, 4);
    }
  });

  testWidgets('ConnectionScreen renders modern error banner and server section', (tester) async {
    final controller = DlBitsController()
      ..mode = ConnectionMode.remote
      ..error = 'Connection refused';
    addTearDown(controller.dispose);

    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: Scaffold(body: ConnectionScreen(controller: controller)),
      ),
    );
    await tester.pump();

    expect(find.text('Connection failed'), findsOneWidget);
    expect(find.text('Connection refused'), findsOneWidget);
    expect(find.text('Retry remote'), findsOneWidget);
    expect(find.text('Connect to separate server'), findsOneWidget);
  });

  testWidgets('AddDownloadDialog lays out cleanly on narrow mobile viewport', (tester) async {
    tester.view.physicalSize = const Size(390, 844);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(() {
      tester.view.resetPhysicalSize();
      tester.view.resetDevicePixelRatio();
    });

    final controller = DlBitsController();
    addTearDown(controller.dispose);

    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: Scaffold(body: AddDownloadDialog(controller: controller)),
      ),
    );
    await tester.pump();

    expect(find.text('Add Download'), findsOneWidget);
    expect(find.text('Source'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('Settings hub opens About section on mobile', (tester) async {
    tester.view.physicalSize = const Size(390, 844);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(() {
      tester.view.resetPhysicalSize();
      tester.view.resetDevicePixelRatio();
    });

    final controller = DlBitsController()
      ..health = const HealthInfo(
        status: 'ok',
        program: AppDefaults.programName,
        version: '0.1.0',
        apiVersion: 1,
        authRequired: false,
        bind: '127.0.0.1:0',
      );
    addTearDown(controller.dispose);

    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: SettingsScreen(controller: controller),
      ),
    );
    await tester.pump();
    await tester.scrollUntilVisible(
      find.text('About'),
      200,
      scrollable: find.byType(Scrollable).last,
    );
    await tester.tap(find.text('About'));
    await tester.pumpAndSettle();

    expect(find.text('Built by Amarjyoti Das'), findsOneWidget);
    expect(find.text('v0.1.0'), findsOneWidget);
    expect(find.text('Portfolio'), findsOneWidget);
    expect(find.text('GitHub'), findsOneWidget);
    expect(find.text('github.com/Amarjyoti0Das/DlBits'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('Settings desktop layout renders master-detail sidebar and switches sections', (tester) async {
    tester.view.physicalSize = const Size(1280, 800);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(() {
      tester.view.resetPhysicalSize();
      tester.view.resetDevicePixelRatio();
    });

    final controller = DlBitsController()
      ..health = const HealthInfo(
        status: 'ok',
        program: AppDefaults.programName,
        version: '0.1.0',
        apiVersion: 1,
        authRequired: false,
        bind: '127.0.0.1:0',
      );
    addTearDown(controller.dispose);

    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: SettingsScreen(controller: controller),
      ),
    );
    await tester.pump();

    expect(find.text('Downloads'), findsWidgets);
    expect(find.text('Network & Engine'), findsOneWidget);
    expect(find.text('Media'), findsOneWidget);
    expect(find.text('Appearance'), findsOneWidget);
    expect(find.text('Server & System'), findsOneWidget);
    expect(find.text('About'), findsOneWidget);
    expect(find.text('Storage & Queue'), findsOneWidget);
    expect(find.text('Built by Amarjyoti Das'), findsNothing);

    await tester.tap(find.text('Network & Engine'));
    await tester.pumpAndSettle();
    expect(find.text('Segmented Downloads (aria2c)'), findsOneWidget);
    expect(find.text('Bandwidth Limits'), findsOneWidget);

    await tester.tap(find.text('Server & System'));
    await tester.pumpAndSettle();
    expect(find.text('External aria2c'), findsOneWidget);

    await tester.tap(find.text('About'));
    await tester.pumpAndSettle();
    expect(find.text('Built by Amarjyoti Das'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  test('appThemeForPreset installs semantic colors and distinct swatches', () async {
    await loadBundledThemes();
    for (final preset in themePresets) {
      for (final brightness in Brightness.values) {
        final theme = appThemeForPreset(preset, brightness);
        final ext = theme.extension<DlBitsSemanticColors>();
        expect(ext, isNotNull, reason: 'missing DlBitsSemanticColors for $preset $brightness');
        final swatches = themeSwatchColors(preset, brightness);
        expect(swatches.length, 4, reason: 'expected 4 swatches for $preset $brightness');
      }
    }
    final rpDark = appThemeForPreset('rosepine', Brightness.dark).extension<DlBitsSemanticColors>()!;
    final rpPrimary = appThemeForPreset('rosepine', Brightness.dark).colorScheme.primary;
    expect(rpDark.success, isNot(equals(rpPrimary)));
    expect(rpDark.engineAria2, isNot(equals(rpPrimary)));
  });

  test('appThemeForPreset builds distinct 5-step tonal surface ladder', () {
    for (final brightness in Brightness.values) {
      final scheme = appThemeForPreset('tokyo', brightness).colorScheme;
      final steps = <Color>[
        scheme.surfaceContainerLowest,
        scheme.surfaceContainerLow,
        scheme.surfaceContainer,
        scheme.surfaceContainerHigh,
        scheme.surfaceContainerHighest,
      ];
      expect(
        steps.toSet().length,
        5,
        reason: 'expected 5 distinct tonal surface steps for tokyo $brightness',
      );
    }
  });
}
