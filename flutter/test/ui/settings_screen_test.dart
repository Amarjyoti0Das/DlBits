import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/ui/screens/settings/settings_screen.dart';
import 'package:dlbits/ui/screens/settings/settings_search.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

DlBitsController _buildController() {
  return DlBitsController()
    ..health = const HealthInfo(
      status: 'ok',
      program: AppDefaults.programName,
      version: '0.2.0',
      apiVersion: 1,
      authRequired: false,
      bind: '127.0.0.1:7654',
    )
    ..snapshot = const Snapshot(
      downloads: <DownloadItem>[],
      stats: GlobalStats(),
      health: EngineHealth(
        aria2Available: true,
        aria2Message: 'ok',
        ytDlpAvailable: true,
        ytDlpMessage: 'ok',
        ffmpegAvailable: true,
        ffmpegMessage: 'ok',
      ),
      config: AppConfig(
        downloadDir: '/downloads',
        maxConcurrentDownloads: 3,
        aria2Split: 8,
        aria2MaxConnPerServer: 8,
        globalDownloadLimit: '0',
        globalUploadLimit: '0',
      ),
    );
}

void main() {
  testWidgets('desktop search filters settings and jumps to matching section', (tester) async {
    tester.view.physicalSize = const Size(1280, 800);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(() {
      tester.view.resetPhysicalSize();
      tester.view.resetDevicePixelRatio();
    });

    final controller = _buildController();
    addTearDown(controller.dispose);

    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: SettingsScreen(controller: controller),
      ),
    );
    await tester.pump();

    await tester.enterText(find.byType(SettingsSearchField), 'compact');
    await tester.pump();

    expect(find.text('Compact download cards'), findsOneWidget);
    await tester.tap(find.text('Compact download cards'));
    await tester.pumpAndSettle();

    expect(find.text('Theme mode'), findsOneWidget);
    expect(find.text('Compact download cards'), findsOneWidget);
    expect(controller.compactCards, isFalse);

    await tester.tap(find.text('Compact download cards'));
    await tester.pump();
    expect(controller.compactCards, isTrue);
    expect(tester.takeException(), isNull);
  });

  testWidgets('mobile search filters settings and opens About section', (tester) async {
    tester.view.physicalSize = const Size(390, 844);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(() {
      tester.view.resetPhysicalSize();
      tester.view.resetDevicePixelRatio();
    });

    final controller = _buildController();
    addTearDown(controller.dispose);

    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: SettingsScreen(controller: controller),
      ),
    );
    await tester.pump();

    await tester.enterText(find.byType(SettingsSearchField), 'release');
    await tester.pump();

    expect(find.text('About & Updates'), findsOneWidget);
    await tester.tap(find.text('About & Updates'));
    await tester.pumpAndSettle();

    expect(find.text('Built by Amarjyoti Das'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('stepper, speed limit chips, and discard work on desktop', (tester) async {
    tester.view.physicalSize = const Size(1280, 800);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(() {
      tester.view.resetPhysicalSize();
      tester.view.resetDevicePixelRatio();
    });

    final controller = _buildController();
    addTearDown(controller.dispose);

    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: SettingsScreen(controller: controller),
      ),
    );
    await tester.pump();

    await tester.tap(find.byTooltip('Increase').first);
    await tester.pump();

    expect(find.text('4'), findsOneWidget);
    expect(find.text('Discard'), findsOneWidget);

    await tester.tap(find.text('Discard'));
    await tester.pump();
    expect(find.text('3'), findsOneWidget);

    await tester.tap(find.text('Network & Engine'));
    await tester.pumpAndSettle();

    await tester.tap(find.text('5M').first);
    await tester.pump();
    expect(find.text('5M'), findsWidgets);
    expect(find.text('Discard'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });
}
