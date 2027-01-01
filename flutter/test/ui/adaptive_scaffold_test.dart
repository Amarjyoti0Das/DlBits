import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/ui/screens/dashboard/adaptive_scaffold.dart';
import 'package:dlbits/ui/screens/dashboard/desktop_view.dart';
import 'package:dlbits/ui/screens/dashboard/mobile_view.dart';
import 'package:dlbits/ui/screens/settings/settings_screen.dart';
import 'package:dlbits/ui/widgets/status/status_widgets.dart';
import 'package:dlbits/ui/widgets/status/telemetry_bar.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/api_harness.dart';

DlBitsController connectedController() {
  final controller = DlBitsController();
  final item = DownloadItem(
    id: 'aria2:abc',
    source: 'https://example.com/file.bin',
    sourceKind: 'http',
    engine: 'aria2',
    title: 'file.bin',
    dir: '/downloads',
    status: 'active',
    progress: 50,
    totalBytes: 1000,
    completedBytes: 500,
  );
  controller.status = ConnectionStatus.connected;
  controller.snapshot = Snapshot(
    downloads: <DownloadItem>[item],
    stats: const GlobalStats(activeCount: 1),
  );
  controller.select(item.id);
  return controller;
}

Future<void> pumpWithSize(WidgetTester tester, Widget widget, Size size) async {
  setSurfaceSize(tester, size);
  await tester.pumpWidget(MaterialApp(home: widget));
}

void main() {
  testWidgets('AdaptiveScaffold picks DesktopView on wide screens', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, AdaptiveScaffold(controller: controller), const Size(1200, 800));

    expect(find.byType(DesktopView), findsOneWidget);
    expect(find.byType(MobileView), findsNothing);
    expect(find.byType(TelemetryBar), findsOneWidget);
    expect(find.text('1R \u00b7 0Q'), findsOneWidget);
    expect(find.text('1 running \u00b7 0 pending'), findsNothing);
  });

  testWidgets('AdaptiveScaffold picks MobileView on narrow screens', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, AdaptiveScaffold(controller: controller), const Size(420, 800));

    expect(find.byType(MobileView), findsOneWidget);
    expect(find.byType(DesktopView), findsNothing);
    expect(find.byType(FilterChipStrip), findsOneWidget);
    expect(find.text('file.bin'), findsOneWidget);
    expect(find.text('1 running \u00b7 0 pending'), findsNothing);
  });

  testWidgets('DesktopView omnibox filters, detects URLs, and toggles inspector', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, DesktopView(controller: controller), const Size(1200, 800));

    final omnibox = find.byType(TextField);
    expect(omnibox, findsOneWidget);
    expect(find.text('Overview'), findsNothing);
    expect(find.text('Logs'), findsNothing);
    final searchField = tester.widget<TextField>(omnibox);
    expect(searchField.decoration?.hintText, 'Search title, URL, ID, status, engine');

    await tester.enterText(omnibox, 'file');
    expect(controller.query, 'file');

    await tester.enterText(omnibox, 'https://example.com/archive.zip');
    await tester.pump();
    expect(find.descendant(of: omnibox, matching: find.text('Add')), findsOneWidget);

    await tester.tap(find.byTooltip('Toggle inspector (Ctrl+I)'));
    await tester.pumpAndSettle();
    expect(find.text('Overview'), findsOneWidget);

    await tester.tap(find.byTooltip('Toggle inspector (Ctrl+I)'));
    await tester.pumpAndSettle();
    expect(find.text('Overview'), findsNothing);
  });

  testWidgets('MobileView search updates controller query', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, MobileView(controller: controller), const Size(420, 800));

    await tester.tap(find.byTooltip('Search'));
    await tester.pump();
    await tester.enterText(find.byType(TextField).first, 'file');
    expect(controller.query, 'file');
    expect(find.text('file.bin'), findsWidgets);
  });

  testWidgets('DesktopView shows Settings inline as a page', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, DesktopView(controller: controller), const Size(1200, 800));

    await tester.tap(find.text('Settings'));
    await tester.pump();

    expect(find.byType(SettingsScreen), findsOneWidget);
    expect(find.byType(TelemetryBar), findsOneWidget);
    expect(find.text('Save'), findsNothing);
  });

  testWidgets('MobileView shows Settings inline and uses 2-destination nav with one filter strip', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, MobileView(controller: controller), const Size(420, 800));

    expect(find.byType(NavigationDestination), findsNWidgets(2));
    expect(find.byType(FilterChipStrip), findsOneWidget);
    expect(find.byType(ChoiceChip), findsNWidgets(3));

    await tester.tap(
      find.descendant(
        of: find.byType(NavigationBar),
        matching: find.text('Settings'),
      ),
    );
    await tester.pump();

    expect(find.byType(SettingsScreen), findsOneWidget);
    expect(find.byType(NavigationBar), findsOneWidget);
    expect(find.text('Save'), findsNothing);

    await tester.tap(
      find.descendant(
        of: find.byType(NavigationBar),
        matching: find.text('Downloads'),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.byType(SettingsScreen), findsNothing);
    expect(find.text('file.bin'), findsOneWidget);

    await tester.tap(find.byType(ChoiceChip).at(1));
    await tester.pump();
    expect(controller.tabIndex, 1);
  });

  testWidgets('Disconnected DesktopView exposes Settings via ConnectionGate', (tester) async {
    final controller = DlBitsController();
    controller.status = ConnectionStatus.disconnected;
    addTearDown(controller.dispose);
    await pumpWithSize(tester, DesktopView(controller: controller), const Size(1200, 800));

    expect(find.byTooltip('Settings'), findsOneWidget);
  });

  testWidgets('DesktopView collapsible rail exposes Add and collapses', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, DesktopView(controller: controller), const Size(1200, 800));

    expect(find.text('Add'), findsOneWidget);
    expect(find.text('Collapse'), findsOneWidget);

    await tester.tap(find.byTooltip('Toggle sidebar (Ctrl+B / [)'));
    await tester.pumpAndSettle();
    expect(find.text('Collapse'), findsNothing);
  });

  testWidgets('DesktopView opens Command Palette from TelemetryBar and filters', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, DesktopView(controller: controller), const Size(1200, 800));

    await tester.tap(find.textContaining('Commands'));
    await tester.pumpAndSettle();

    final paletteField = find.descendant(
      of: find.byType(Dialog),
      matching: find.byType(TextField),
    );
    expect(paletteField, findsOneWidget);
    expect(
      tester.widget<TextField>(paletteField).decoration?.hintText,
      'Type a command or paste a URL...',
    );

    await tester.enterText(paletteField, 'https://example.com/archive.zip');
    await tester.pump();
    expect(find.text('Route to aria2c'), findsOneWidget);

    await tester.tap(find.text('ESC'));
    await tester.pumpAndSettle();
  });

  testWidgets('DesktopView auto-collapses rail and overlays inspector at medium width', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, DesktopView(controller: controller), const Size(950, 800));
    await tester.pumpAndSettle();

    expect(find.text('Collapse'), findsNothing);
    expect(find.text('Overview'), findsNothing);
    expect(find.text('Logs'), findsNothing);

    await tester.tap(find.byTooltip('Toggle sidebar (Ctrl+B / [)'));
    await tester.pumpAndSettle();
    expect(find.text('Collapse'), findsOneWidget);

    await tester.tap(find.byTooltip('Toggle inspector (Ctrl+I)'));
    await tester.pumpAndSettle();
    expect(find.text('Overview'), findsOneWidget);

    await tester.tap(find.byTooltip('Toggle inspector (Ctrl+I)'));
    await tester.pumpAndSettle();
    expect(find.text('Overview'), findsNothing);
  });
}
