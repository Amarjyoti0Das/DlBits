import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/core/protocol_gen.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/ui/screens/dashboard/download_details_screen.dart';
import 'package:dlbits/ui/widgets/downloads/inspector_pane.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'widget_test_helpers.dart';

void main() {
  Widget wrapScreen(
    DlBitsController controller,
    DownloadItem item, {
    int initialTab = 0,
  }) {
    return MaterialApp(
      theme: appThemeForPreset('tokyo', Brightness.dark),
      home: DownloadDetailsScreen(
        controller: controller,
        item: item,
        initialTab: initialTab,
      ),
    );
  }

  testWidgets('DownloadDetailsScreen renders unified 3-tab inspector, AppBar actions, and sticky Pause/Cancel', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem(canDeleteFiles: true);
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(wrapScreen(controller, item));

    expect(find.text('Details'), findsOneWidget);
    expect(find.byTooltip('Copy ID'), findsOneWidget);
    expect(find.byTooltip(DlBitsLabels.delete), findsOneWidget);
    expect(find.text(DlBitsLabels.pause), findsOneWidget);
    expect(find.text(DlBitsLabels.cancel), findsOneWidget);
    expect(find.text('Overview'), findsOneWidget);
    expect(find.text('Files'), findsOneWidget);
    expect(find.text('Transfer'), findsNothing);
    expect(find.text(DlBitsLabels.logs), findsNothing);
  });

  testWidgets('DownloadDetailsScreen shows Resume and Cancel for paused download', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem(status: JobStatus.paused);
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(wrapScreen(controller, item));

    expect(find.text(DlBitsLabels.resume), findsOneWidget);
    expect(find.text(DlBitsLabels.cancel), findsOneWidget);
    expect(find.text(DlBitsLabels.pause), findsNothing);
  });

  testWidgets('DownloadDetailsScreen shows Retry and error for failed download', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    const item = DownloadItem(
      id: 'aria2:fail-1',
      source: 'https://example.com/file.bin',
      sourceKind: 'http',
      engine: 'aria2',
      title: 'file.bin',
      dir: '/downloads',
      status: JobStatus.failed,
      errorMessage: 'network timeout',
      logTail: <String>['line one', 'line two'],
    );
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(wrapScreen(controller, item));

    expect(find.text(DlBitsLabels.retry), findsOneWidget);
    expect(find.text(DlBitsLabels.cancel), findsNothing);
    expect(find.text('network timeout'), findsOneWidget);
    expect(find.text(DlBitsLabels.logs), findsNothing);
  });

  testWidgets('DownloadDetailsScreen shows priority controls for queued download', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem(status: JobStatus.queued);
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(wrapScreen(controller, item));

    expect(find.text(DlBitsLabels.pause), findsOneWidget);
    expect(find.byTooltip(DlBitsLabels.moveUp), findsOneWidget);
    expect(find.byTooltip(DlBitsLabels.moveDown), findsOneWidget);
    expect(find.byTooltip(DlBitsLabels.cancel), findsOneWidget);
  });

  testWidgets(
      'DownloadDetailsScreen keeps queued actions usable on narrow screens',
      (tester) async {
    tester.view.physicalSize = const Size(360, 800);
    tester.view.devicePixelRatio = 1;
    addTearDown(() {
      tester.view.resetPhysicalSize();
      tester.view.resetDevicePixelRatio();
    });

    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem(status: JobStatus.queued);
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(wrapScreen(controller, item));

    expect(find.text(DlBitsLabels.pause), findsOneWidget);
    expect(find.byTooltip(DlBitsLabels.cancel), findsOneWidget);
    expect(find.byTooltip('Queue priority'), findsOneWidget);
    await tester.tap(find.byTooltip('Queue priority'));
    await tester.pumpAndSettle();
    expect(find.text(DlBitsLabels.moveUp), findsOneWidget);
    expect(find.text(DlBitsLabels.moveDown), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('DownloadDetailsScreen hides bottom bar for completed download', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem(status: JobStatus.completed);
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(wrapScreen(controller, item));

    expect(find.text(DlBitsLabels.pause), findsNothing);
    expect(find.text(DlBitsLabels.resume), findsNothing);
    expect(find.text(DlBitsLabels.retry), findsNothing);
    expect(find.text(DlBitsLabels.cancel), findsNothing);
    expect(find.text('SIZE'), findsOneWidget);
    expect(find.text('ETA'), findsNothing);
    expect(find.text('DOWNLOAD'), findsOneWidget);
    expect(find.text('UPLOAD'), findsNothing);
  });

  testWidgets('DownloadDetailsScreen keeps torrent Seed and Peer tiles paired when inactive', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    const item = DownloadItem(
      id: 'aria2:tor-1',
      source: 'magnet:?xt=urn:btih:abc',
      sourceKind: 'magnet',
      engine: 'aria2',
      title: 'sample.iso',
      dir: '/downloads/sample',
      status: JobStatus.paused,
    );
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(wrapScreen(controller, item));

    expect(find.text('SIZE'), findsNothing);
    expect(find.text('ETA'), findsNothing);
    expect(find.text('DOWNLOAD'), findsNothing);
    expect(find.text('UPLOAD'), findsOneWidget);
    expect(find.text('SEED'), findsOneWidget);
    expect(find.text('PEER'), findsOneWidget);
  });

  testWidgets('DownloadDetailsScreen initialTab opens Files tab with subfiles and output files', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    const item = DownloadItem(
      id: 'files-1',
      source: 'https://example.com/bundle',
      sourceKind: 'http',
      engine: 'aria2',
      title: 'Bundle',
      dir: '/downloads',
      status: JobStatus.active,
      files: <String>['/downloads/file_0.bin'],
      subfiles: <SubfileItem>[
        SubfileItem(id: 's1', title: 'stream_0.bin', status: JobStatus.active, progress: 40),
        SubfileItem(id: 's2', title: 'stream_1.bin', status: JobStatus.completed, progress: 100),
      ],
    );
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(wrapScreen(controller, item, initialTab: 1));

    expect(find.text('stream_0.bin'), findsOneWidget);
    expect(find.text('stream_1.bin'), findsOneWidget);
    expect(find.text('file_0.bin'), findsOneWidget);
    expect(find.text('/downloads'), findsOneWidget);
  });

  testWidgets('DownloadDetailsScreen supports swiping between tabs', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem();
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(wrapScreen(controller, item));

    expect(find.text(DlBitsLabels.logs), findsNothing);
    await tester.drag(find.byType(PageView), const Offset(-600, 0));
    await tester.pumpAndSettle();
    expect(find.text('No files reported yet.'), findsOneWidget);
  });

  testWidgets('DownloadDetailsScreen pops automatically when selected download is removed', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem();
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Builder(
            builder: (context) => ElevatedButton(
              onPressed: () => openMobileDownloadDetails(context, controller, item),
              child: const Text('Open'),
            ),
          ),
        ),
      ),
    );

    await tester.tap(find.text('Open'));
    await tester.pumpAndSettle();
    expect(find.byType(DownloadDetailsScreen), findsOneWidget);
    expect(find.byType(InspectorPane), findsOneWidget);

    controller.snapshot = const Snapshot(downloads: <DownloadItem>[]);
    controller.notifyListeners();
    await tester.pumpAndSettle();

    expect(find.byType(DownloadDetailsScreen), findsNothing);
    expect(find.text('Open'), findsOneWidget);
    expect(controller.selectedId, isNull);
  });

  testWidgets('openMobileDownloadDetails clears selectedId when popped', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem();
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);

    await tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: Builder(
            builder: (context) => ElevatedButton(
              onPressed: () => openMobileDownloadDetails(context, controller, item),
              child: const Text('Open'),
            ),
          ),
        ),
      ),
    );

    await tester.tap(find.text('Open'));
    await tester.pumpAndSettle();
    expect(controller.selectedId, item.id);

    Navigator.of(tester.element(find.byType(DownloadDetailsScreen))).pop();
    await tester.pumpAndSettle();

    expect(find.byType(DownloadDetailsScreen), findsNothing);
    expect(controller.selectedId, isNull);
  });
}
