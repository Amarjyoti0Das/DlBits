import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/ui/screens/dashboard/adaptive_scaffold.dart';
import 'package:dlbits/ui/screens/dashboard/desktop_view.dart';
import 'package:dlbits/ui/screens/dashboard/mobile_view.dart';
import 'package:dlbits/ui/screens/settings/settings_screen.dart';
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
    expect(find.text('1 active · 0 queued'), findsOneWidget);
  });

  testWidgets('AdaptiveScaffold picks MobileView on narrow screens', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, AdaptiveScaffold(controller: controller), const Size(420, 800));

    expect(find.byType(MobileView), findsOneWidget);
    expect(find.byType(DesktopView), findsNothing);
    expect(find.text('file.bin'), findsOneWidget);
  });

  testWidgets('DesktopView toggles search and inspector panes', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, DesktopView(controller: controller), const Size(1200, 800));

    expect(find.byType(TextField), findsNothing);
    expect(find.text('Log tail'), findsOneWidget);

    await tester.tap(find.byTooltip('Search'));
    await tester.pump();
    final searchField = tester.widget<TextField>(find.byType(TextField));
    expect(searchField.decoration?.hintText, 'Search title, URL, ID, engine');

    await tester.enterText(find.byType(TextField), 'file');
    expect(controller.query, 'file');

    await tester.tap(find.byTooltip('Inspector'));
    await tester.pumpAndSettle();
    expect(find.text('Log tail'), findsNothing);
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
    expect(find.byType(NavigationRail), findsOneWidget);
    expect(find.text('Save'), findsNothing);
  });

  testWidgets('MobileView shows Settings inline as a page', (tester) async {
    final controller = connectedController();
    addTearDown(controller.dispose);
    await pumpWithSize(tester, MobileView(controller: controller), const Size(420, 800));

    await tester.tap(find.text('Settings'));
    await tester.pump();

    expect(find.byType(SettingsScreen), findsOneWidget);
    expect(find.byType(NavigationBar), findsOneWidget);
    expect(find.text('Save'), findsNothing);

    await tester.tap(find.text('Downloads'));
    await tester.pumpAndSettle();

    expect(find.byType(SettingsScreen), findsNothing);
    expect(find.text('file.bin'), findsOneWidget);
  });
}
