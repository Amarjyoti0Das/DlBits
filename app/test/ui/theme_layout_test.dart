import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/ui/dialogs/add_download/add_download_dialog.dart';
import 'package:dlbits/ui/screens/connect/connection_screen.dart';
import 'package:dlbits/ui/screens/settings/settings_screen.dart';
import 'package:dlbits/ui/screens/connect/startup_screen.dart';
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
        26,
      );
      expect(theme.navigationRailTheme.selectedIconTheme?.size, 24);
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

    expect(find.text('Add download'), findsOneWidget);
    expect(find.text('Source'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('StartupScreen stays minimal until slow-start triggers', (tester) async {
    final controller = DlBitsController()
      ..mode = ConnectionMode.localManaged
      ..status = ConnectionStatus.connecting;
    addTearDown(controller.dispose);
    var openedSettings = false;

    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: StartupScreen(
          controller: controller,
          onOpenSettings: () => openedSettings = true,
        ),
      ),
    );
    await tester.pump();

    expect(find.text('DlBits'), findsOneWidget);
    expect(find.byType(LinearProgressIndicator), findsOneWidget);
    expect(find.byTooltip('Settings'), findsNothing);
    expect(find.text('Settings'), findsNothing);

    await tester.pump(StartupScreen.slowStartDelay);
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 300));
    await tester.tap(find.text('Settings'));
    expect(openedSettings, isTrue);

    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: StartupScreen(controller: controller),
      ),
    );
    await tester.pump(StartupScreen.slowStartDelay);
    await tester.pump();
    expect(find.text('Settings'), findsNothing);
  });

  testWidgets('Settings hub shows developer info card', (tester) async {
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
    await tester.scrollUntilVisible(find.text('Built by Amarjyoti Das'), 200);

    expect(find.text('Built by Amarjyoti Das'), findsOneWidget);
    expect(find.text('v0.1.0'), findsOneWidget);
    expect(find.text('amarjyoti.dev'), findsOneWidget);
    expect(find.text('Amarjyoti0Dev/DlBits'), findsOneWidget);
    expect(find.text('github.com/Amarjyoti0Dev/DlBits'), findsNothing);
  });
}
