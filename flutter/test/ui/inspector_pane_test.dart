import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/core/format.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/ui/widgets/downloads/inspector_pane.dart';
import 'package:dlbits/ui/widgets/status/progress_widgets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'widget_test_helpers.dart';

class _SeededController extends DlBitsController {
  final Map<String, List<int>> _seeded = <String, List<int>>{};

  void seedSpeedHistory(String id, List<int> samples) {
    _seeded[id] = samples;
  }

  @override
  List<int> speedHistoryFor(String id) => _seeded[id] ?? super.speedHistoryFor(id);
}

void main() {
  testWidgets('InspectorPane renders action chips and log tail', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem(canDeleteFiles: true);
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: Center(
          child: SizedBox(
            height: 600,
            width: 400,
            child: InspectorPane(controller: controller, item: item),
          ),
        ),
      ),
    ));

    expect(
      find.byWidgetPredicate(
        (widget) => widget is SelectableText && widget.data == 'https://example.com/file.bin',
      ),
      findsOneWidget,
    );
    expect(find.text('Pause'), findsOneWidget);
    expect(find.text('Cancel'), findsOneWidget);
    expect(find.text('Delete'), findsOneWidget);
    expect(find.text('Delete files'), findsNothing);
    expect(find.text('Overview'), findsOneWidget);
    expect(find.text('Files'), findsOneWidget);
    expect(find.text('Logs'), findsNothing);
  });

  testWidgets('InspectorPane shows queued priority controls', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem(status: 'queued');
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: Center(
          child: SizedBox(
            height: 600,
            width: 400,
            child: InspectorPane(controller: controller, item: item),
          ),
        ),
      ),
    ));

    expect(find.text('Up'), findsOneWidget);
    expect(find.text('Down'), findsOneWidget);
    expect(find.text('Pause'), findsOneWidget);
    expect(find.text('Cancel'), findsOneWidget);
    expect(find.text('Delete files'), findsNothing);
  });

  testWidgets('InspectorPane renders subfiles and output files together in Files tab', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = DownloadItem(
      id: 'sub-1',
      source: 'https://example.com/bundle',
      sourceKind: 'torrent',
      engine: 'aria2',
      title: 'Bundle',
      dir: '/downloads',
      status: JobStatus.active,
      files: const <String>['/downloads/bundle/part1.bin'],
      subfiles: const <SubfileItem>[
        SubfileItem(id: 'f1', title: 'part1.bin', progress: 50, status: JobStatus.active),
        SubfileItem(id: 'f2', title: 'part2.bin', progress: 100, status: JobStatus.completed),
      ],
    );
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: SizedBox(
          height: 600,
          width: 420,
          child: InspectorPane(controller: controller, item: item),
        ),
      ),
    ));

    expect(find.text('Transfer'), findsNothing);
    await tester.tap(find.text('Files'));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.text('1/2 files'), findsOneWidget);
    expect(find.text('1/2 done'), findsOneWidget);
    expect(find.text('part1.bin'), findsNWidgets(2));
    expect(find.text('part2.bin'), findsOneWidget);
    expect(find.text('Output files'), findsOneWidget);
    expect(find.text('/downloads/bundle'), findsOneWidget);
    expect(find.byTooltip('Copy path'), findsOneWidget);
  });

  testWidgets('InspectorPane shows enriched metadata, sparkline peak/avg, and subfile ETA', (tester) async {
    final controller = _SeededController();
    addTearDown(controller.dispose);
    final added = DateTime(2024, 5, 1, 10, 0, 0);
    final updated = DateTime(2024, 5, 1, 10, 2, 5);
    final item = DownloadItem(
      id: 'aria2:rich-1',
      externalId: 'gid-998877',
      source: 'https://example.com/movie.mkv',
      sourceKind: 'http',
      engine: 'aria2',
      title: 'movie.mkv',
      dir: '/downloads/movies',
      format: '1080p mkv',
      status: JobStatus.active,
      totalBytes: 10240,
      completedBytes: 5120,
      downloadSpeed: 2048,
      etaNanos: 5000000000,
      progress: 50,
      addedAt: added,
      updatedAt: updated,
      subfiles: const <SubfileItem>[
        SubfileItem(
          id: 'sf1',
          title: 'stream.mkv',
          status: JobStatus.active,
          progress: 50,
          downloadSpeed: 2048,
          etaNanos: 12000000000,
        ),
      ],
      logTail: const <String>[
        'INFO starting download',
        'WARN slow mirror detected',
        'ERROR retry failed once',
      ],
    );
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);
    controller.seedSpeedHistory(item.id, <int>[1024, 2048, 3072]);

    await tester.pumpWidget(MaterialApp(
      theme: appThemeForPreset('tokyo', Brightness.dark),
      home: Scaffold(
        body: SizedBox(
          width: 400,
          height: 800,
          child: InspectorPane(controller: controller, item: item),
        ),
      ),
    ));

    expect(find.text('1080p mkv'), findsOneWidget);
    expect(find.text('http'), findsOneWidget);
    expect(find.text('gid-998877'), findsOneWidget);
    expect(find.text('2024-05-01 10:00:00'), findsOneWidget);
    expect(find.text('2m 05s'), findsOneWidget);
    expect(find.textContaining('Peak 3.0 KiB/s'), findsOneWidget);
    expect(find.textContaining('Avg 2.0 KiB/s'), findsOneWidget);

    await tester.tap(find.text('Files'));
    await tester.pumpAndSettle();
    expect(find.textContaining('ETA 12s'), findsOneWidget);
    expect(find.text('Logs'), findsNothing);
    expect(tester.takeException(), isNull);
  });

  testWidgets('InspectorPane Delete opens confirmation dialog', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem(canDeleteFiles: true);
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);

    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: Center(
          child: SizedBox(
            height: 600,
            width: 400,
            child: InspectorPane(controller: controller, item: item),
          ),
        ),
      ),
    ));

    await tester.tap(find.text('Delete'));
    await tester.pumpAndSettle();
    expect(find.text('Delete download?'), findsOneWidget);
    expect(find.text('Also delete files from disk'), findsOneWidget);
    expect(find.text('Remove'), findsOneWidget);
    expect(find.text('Only removes the entry from your list.'), findsOneWidget);

    await tester.tap(find.text('Also delete files from disk'));
    await tester.pumpAndSettle();
    expect(find.text('Delete files'), findsOneWidget);
    expect(
      find.text('Permanently removes downloaded data. This cannot be undone.'),
      findsOneWidget,
    );
  });

  testWidgets('InspectorPane progress bar does not shift across task lifecycle transitions', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final states = <DownloadItem>[
      const DownloadItem(
        id: 'aria2:i1',
        source: 'https://example.com/archive.tar.gz',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'archive.tar.gz',
        dir: '/downloads',
        status: 'probing',
        totalBytes: 0,
        completedBytes: 0,
        progress: 0,
      ),
      const DownloadItem(
        id: 'aria2:i1',
        source: 'https://example.com/archive.tar.gz',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'archive.tar.gz',
        dir: '/downloads',
        status: 'active',
        totalBytes: 8192,
        completedBytes: 450,
        downloadSpeed: 1024,
        progress: 5.5,
      ),
      const DownloadItem(
        id: 'aria2:i1',
        source: 'https://example.com/archive.tar.gz',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'archive.tar.gz',
        dir: '/downloads',
        status: 'active',
        totalBytes: 8192,
        completedBytes: 4096,
        downloadSpeed: 2048,
        progress: 50.0,
      ),
      const DownloadItem(
        id: 'aria2:i1',
        source: 'https://example.com/archive.tar.gz',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'archive.tar.gz',
        dir: '/downloads',
        status: 'completed',
        totalBytes: 8192,
        completedBytes: 8192,
        progress: 100.0,
      ),
    ];

    Rect? expectedBarRect;
    for (final item in states) {
      controller.selectedId = item.id;
      controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
      await tester.pumpWidget(MaterialApp(
        home: Scaffold(
          body: SizedBox(
            width: 360,
            height: 640,
            child: InspectorPane(controller: controller, item: item),
          ),
        ),
      ));
      await tester.pump(const Duration(milliseconds: 300));
      final barRect = tester.getRect(find.byType(DownloadProgressBar));
      if (expectedBarRect == null) {
        expectedBarRect = barRect;
      } else {
        expect(barRect.left, expectedBarRect.left, reason: 'inspector bar left shifted on ${item.status} (${item.progress}%)');
        expect(barRect.right, expectedBarRect.right, reason: 'inspector bar right shifted on ${item.status} (${item.progress}%)');
        expect(barRect.width, expectedBarRect.width, reason: 'inspector bar width shifted on ${item.status} (${item.progress}%)');
      }
      expect(tester.takeException(), isNull);
    }
  });

  testWidgets('InspectorPane colors upload speed with semantic warning token', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = const DownloadItem(
      id: 'aria2:ul1',
      source: 'https://example.com/torrent',
      sourceKind: 'magnet',
      engine: 'aria2',
      title: 'seeding.iso',
      dir: '/downloads',
      status: JobStatus.active,
      totalBytes: 1024,
      completedBytes: 1024,
      uploadSpeed: 2048,
      progress: 100,
    );
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);
    controller.select(item.id);
    final theme = appThemeForPreset('tokyo', Brightness.dark);
    final expectedColor = theme.extension<DlBitsSemanticColors>()!.warning;

    await tester.pumpWidget(MaterialApp(
      theme: theme,
      home: Scaffold(
        body: SizedBox(
          width: 360,
          height: 640,
          child: InspectorPane(controller: controller, item: item),
        ),
      ),
    ));

    final uploadValue = tester.widget<Text>(find.text(formatSpeed(2048)));
    expect(uploadValue.style?.color, expectedColor);
  });
}
