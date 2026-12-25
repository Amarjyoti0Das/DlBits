import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/theme/theme_presets.dart';
import 'package:dlbits/ui/dialogs/common/confirm_dialogs.dart';
import 'package:dlbits/ui/widgets/downloads/download_card.dart';
import 'package:dlbits/ui/widgets/downloads/inspector_pane.dart';
import 'package:dlbits/ui/widgets/status/badges.dart';
import 'package:dlbits/ui/widgets/status/progress_widgets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

DownloadItem sampleItem({
  String status = 'active',
  double progress = 42.5,
  bool canDeleteFiles = false,
  List<String> logTail = const <String>['line one', 'line two'],
}) {
  return DownloadItem(
    id: 'aria2:abc',
    source: 'https://example.com/file.bin',
    sourceKind: 'http',
    engine: 'aria2',
    title: 'file.bin',
    dir: '/downloads',
    status: status,
    totalBytes: 1000,
    completedBytes: 425,
    downloadSpeed: 1024,
    progress: progress,
    canDeleteFiles: canDeleteFiles,
    logTail: logTail,
  );
}

Widget wrapWithMaterial(Widget child) {
  return MaterialApp(home: Scaffold(body: child));
}

void main() {
  testWidgets('StatusChip renders uppercase status', (tester) async {
    await tester.pumpWidget(wrapWithMaterial(const StatusChip(status: 'active')));
    expect(find.text('ACTIVE'), findsOneWidget);
    expect(find.byType(StatusChip), findsOneWidget);
  });

  testWidgets('DownloadProgress clamps out of range values', (tester) async {
    await tester.pumpWidget(wrapWithMaterial(const DownloadProgress(progress: 150)));
    LinearProgressIndicator high = tester.widget<LinearProgressIndicator>(find.byType(LinearProgressIndicator));
    expect(high.value, 1.0);

    await tester.pumpWidget(wrapWithMaterial(const DownloadProgress(progress: -10)));
    high = tester.widget<LinearProgressIndicator>(find.byType(LinearProgressIndicator));
    expect(high.value, 0.0);

    await tester.pumpWidget(wrapWithMaterial(const DownloadProgress(progress: 42.5)));
    high = tester.widget<LinearProgressIndicator>(find.byType(LinearProgressIndicator));
    expect(high.value, closeTo(0.425, 0.0001));
  });

  testWidgets('DownloadProgressBar shows indeterminate state and guards active regression', (tester) async {
    await tester.pumpWidget(wrapWithMaterial(
      const DownloadProgressBar(progress: 0, status: JobStatus.probing),
    ));
    expect(find.byType(LinearProgressIndicator), findsOneWidget);

    await tester.pumpWidget(wrapWithMaterial(
      const DownloadProgressBar(progress: 0, status: JobStatus.active),
    ));
    expect(find.byType(LinearProgressIndicator), findsOneWidget);

    await tester.pumpWidget(wrapWithMaterial(
      const DownloadProgressBar(progress: 60, status: JobStatus.active),
    ));
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.byType(LinearProgressIndicator), findsNothing);
    expect(tester.getSemantics(find.byType(DownloadProgressBar)).value, '60%');

    await tester.pumpWidget(wrapWithMaterial(
      const DownloadProgressBar(progress: 40, status: JobStatus.active),
    ));
    expect(tester.getSemantics(find.byType(DownloadProgressBar)).value, '60%');
  });

  testWidgets('DownloadCard shows title, status, and responds to taps', (tester) async {
    var taps = 0;
    await tester.pumpWidget(wrapWithMaterial(DownloadCard(
      item: sampleItem(),
      selected: false,
      onTap: () => taps++,
    )));
    expect(find.text('file.bin'), findsOneWidget);
    expect(find.text('ACTIVE'), findsOneWidget);
    await tester.tap(find.byType(DownloadCard));
    expect(taps, 1);
  });

  testWidgets('InspectorPane renders action chips and log tail', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleItem(canDeleteFiles: true);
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
    expect(find.text('line one'), findsOneWidget);
    expect(find.text('line two'), findsOneWidget);
  });

  testWidgets('InspectorPane shows queued priority controls', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleItem(status: 'queued');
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

  testWidgets('InspectorPane renders collapsible subfiles section', (tester) async {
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

    expect(find.text('Subfiles (2)'), findsOneWidget);
    await tester.tap(find.text('Subfiles (2)'));
    await tester.pump();
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.text('part1.bin'), findsOneWidget);
    expect(find.text('part2.bin'), findsOneWidget);
  });

  test('DlBitsController sorts visibleDownloads by field and direction', () {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    controller.snapshot = Snapshot(downloads: const <DownloadItem>[
      DownloadItem(
        id: 'a',
        source: 'https://example.com/z',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'Zeta',
        dir: '/downloads',
        progress: 20,
        downloadSpeed: 100,
        totalBytes: 500,
        status: JobStatus.active,
      ),
      DownloadItem(
        id: 'b',
        source: 'https://example.com/a',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'Alpha',
        dir: '/downloads',
        progress: 80,
        downloadSpeed: 500,
        totalBytes: 100,
        status: JobStatus.active,
      ),
    ]);

    controller.setSortField(DownloadSortField.title);
    expect(controller.visibleDownloads().map((e) => e.id).toList(), <String>['b', 'a']);
    controller.toggleSortDirection();
    expect(controller.visibleDownloads().map((e) => e.id).toList(), <String>['a', 'b']);

    controller.setSortField(DownloadSortField.progress);
    expect(controller.visibleDownloads().map((e) => e.id).toList(), <String>['b', 'a']);
    controller.setSortField(DownloadSortField.size);
    expect(controller.visibleDownloads().map((e) => e.id).toList(), <String>['a', 'b']);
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

  testWidgets('DownloadCard dense mode renders engine tag and inline action', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    await tester.pumpWidget(wrapWithMaterial(DownloadCard(
      item: sampleItem(status: 'active'),
      controller: controller,
      dense: true,
      selected: true,
      onTap: () {},
    )));
    expect(find.text('aria2c'), findsOneWidget);
    expect(find.byTooltip('Pause'), findsOneWidget);
  });

  testWidgets('InspectorPane Delete opens confirmation dialog', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleItem(canDeleteFiles: true);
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

  testWidgets('confirmDeleteDownload explains when file deletion is unavailable', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleItem(canDeleteFiles: false);
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);

    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: Builder(
          builder: (context) => TextButton(
            onPressed: () => confirmDeleteDownload(context, controller, item),
            child: const Text('Open'),
          ),
        ),
      ),
    ));

    await tester.tap(find.text('Open'));
    await tester.pumpAndSettle();
    expect(find.text('Delete download?'), findsOneWidget);
    expect(find.text('Also delete files from disk'), findsNothing);
    expect(
      find.text(
        'Removes the entry from your list. Deleting files from disk is unavailable for this download.',
      ),
      findsOneWidget,
    );
    expect(find.text('Remove'), findsOneWidget);
  });

  test('downloadStartupInfo returns concise status labels', () {
    DownloadItem makeItem({
      required String status,
      String sourceKind = 'http',
      int completedBytes = 0,
      bool isMerging = false,
    }) {
      return DownloadItem(
        id: 'id-1',
        source: 'https://example.com/item',
        sourceKind: sourceKind,
        engine: 'aria2',
        title: 'Item',
        dir: '/downloads',
        status: status,
        completedBytes: completedBytes,
        isMerging: isMerging,
      );
    }

    expect(downloadStartupInfo(makeItem(status: 'probing', sourceKind: 'magnet')), 'Fetching metadata...');
    expect(downloadStartupInfo(makeItem(status: 'probing', sourceKind: 'media')), 'Preparing...');
    expect(downloadStartupInfo(makeItem(status: 'active', sourceKind: 'torrent')), 'Finding peers...');
    expect(downloadStartupInfo(makeItem(status: 'active', sourceKind: 'http')), 'Connecting...');
    expect(downloadStartupInfo(makeItem(status: 'queued')), 'Queued');
    expect(downloadStartupInfo(makeItem(status: 'active', completedBytes: 128)), '');
    expect(downloadStartupInfo(makeItem(status: 'active', isMerging: true)), '');
  });

  testWidgets('DownloadCard hides secondary status text when transfer has not started', (tester) async {
    const magnet = DownloadItem(
      id: 'aria2:m1',
      source: 'magnet:?xt=urn:btih:abc',
      sourceKind: 'magnet',
      engine: 'aria2',
      title: 'Linux ISO',
      dir: '/downloads',
      status: 'probing',
    );
    await tester.pumpWidget(wrapWithMaterial(DownloadCard(
      item: magnet,
      selected: false,
      onTap: () {},
    )));
    expect(find.text('--'), findsOneWidget);
    expect(find.text('Fetching metadata...'), findsNothing);
    expect(find.text('Calculating size'), findsNothing);
  });

  testWidgets('confirmDeleteDownload shows directory, active warning, and close button', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleItem(status: 'active', canDeleteFiles: true);
    controller.snapshot = Snapshot(downloads: <DownloadItem>[item]);

    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: Builder(
          builder: (context) => TextButton(
            onPressed: () => confirmDeleteDownload(context, controller, item),
            child: const Text('Open'),
          ),
        ),
      ),
    ));

    await tester.tap(find.text('Open'));
    await tester.pumpAndSettle();
    expect(find.text('/downloads'), findsOneWidget);
    expect(find.text('Active download will be canceled first.'), findsOneWidget);
    expect(find.byTooltip('Close'), findsOneWidget);

    await tester.tap(find.byTooltip('Close'));
    await tester.pumpAndSettle();
    expect(find.text('Delete download?'), findsNothing);
  });

  testWidgets('DownloadCard avoids duplicate queued text and shows remaining bytes when paused', (tester) async {
    const queued = DownloadItem(
      id: 'aria2:q1',
      source: 'https://example.com/q.iso',
      sourceKind: 'http',
      engine: 'aria2',
      title: 'q.iso',
      dir: '/downloads',
      status: 'queued',
    );
    await tester.pumpWidget(wrapWithMaterial(DownloadCard(
      item: queued,
      selected: false,
      onTap: () {},
    )));
    expect(find.text('QUEUED'), findsOneWidget);
    expect(find.text('Queued'), findsNothing);

    const paused = DownloadItem(
      id: 'aria2:p1',
      source: 'https://example.com/p.iso',
      sourceKind: 'http',
      engine: 'aria2',
      title: 'p.iso',
      dir: '/downloads',
      status: 'paused',
      totalBytes: 2048,
      completedBytes: 1024,
      progress: 50,
    );
    await tester.pumpWidget(wrapWithMaterial(DownloadCard(
      item: paused,
      selected: false,
      onTap: () {},
    )));
    expect(find.text('1.0 KiB remaining'), findsNothing);
    expect(find.text('1.0 KiB / 2.0 KiB'), findsOneWidget);
  });

  testWidgets('DownloadCard wraps tags cleanly on narrow mobile width', (tester) async {
    const torrent = DownloadItem(
      id: 'aria2:t1',
      source: 'magnet:?xt=urn:btih:def',
      sourceKind: 'magnet',
      engine: 'aria2',
      title: 'Very Long Linux Distribution ISO Image 2026',
      dir: '/downloads',
      status: 'active',
      totalBytes: 4096,
      completedBytes: 2048,
      progress: 50,
      seeders: 12,
      peers: 34,
      playlistIndex: 1,
      playlistCount: 4,
    );
    await tester.pumpWidget(wrapWithMaterial(Center(
      child: SizedBox(
        width: 280,
        child: DownloadCard(
          item: torrent,
          selected: false,
          onTap: () {},
        ),
      ),
    )));
    expect(find.text('50%'), findsOneWidget);
    expect(tester.takeException(), isNull);
  });

  testWidgets('DownloadCard keeps size left aligned and speed right aligned', (tester) async {
    const active = DownloadItem(
      id: 'aria2:a1',
      source: 'https://example.com/file.iso',
      sourceKind: 'http',
      engine: 'aria2',
      title: 'file.iso',
      dir: '/downloads',
      status: 'active',
      totalBytes: 4096,
      completedBytes: 2048,
      progress: 50,
      downloadSpeed: 1024,
    );
    await tester.pumpWidget(wrapWithMaterial(Center(
      child: SizedBox(
        width: 420,
        child: DownloadCard(
          item: active,
          selected: false,
          onTap: () {},
        ),
      ),
    )));
    final cardRect = tester.getRect(find.byType(DownloadCard));
    final sizeRect = tester.getRect(find.text('2.0 KiB / 4.0 KiB'));
    final speedRect = tester.getRect(find.textContaining('1.0 KiB/s'));
    expect(sizeRect.left, lessThan(speedRect.left));
    expect(sizeRect.right, lessThanOrEqualTo(speedRect.left));
    expect(sizeRect.left - cardRect.left, lessThan(48));
    expect(cardRect.right - speedRect.right, lessThan(48));
    expect(tester.takeException(), isNull);
  });

  testWidgets('DownloadCard layout does not shift across task lifecycle transitions', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final states = <DownloadItem>[
      const DownloadItem(
        id: 'aria2:l1',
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
        id: 'aria2:l1',
        source: 'https://example.com/archive.tar.gz',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'archive.tar.gz',
        dir: '/downloads',
        status: 'queued',
        totalBytes: 0,
        completedBytes: 0,
        progress: 0,
      ),
      const DownloadItem(
        id: 'aria2:l1',
        source: 'https://example.com/archive.tar.gz',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'archive.tar.gz',
        dir: '/downloads',
        status: 'active',
        totalBytes: 8192,
        completedBytes: 4096,
        downloadSpeed: 2048,
        etaNanos: 2000000000,
        progress: 50,
      ),
      const DownloadItem(
        id: 'aria2:l1',
        source: 'https://example.com/archive.tar.gz',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'archive.tar.gz',
        dir: '/downloads',
        status: 'paused',
        totalBytes: 8192,
        completedBytes: 4096,
        progress: 50,
      ),
      const DownloadItem(
        id: 'aria2:l1',
        source: 'https://example.com/archive.tar.gz',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'archive.tar.gz',
        dir: '/downloads',
        status: 'completed',
        totalBytes: 8192,
        completedBytes: 8192,
        progress: 100,
      ),
    ];

    Rect? expectedBarRect;
    double? expectedCardHeight;
    for (final item in states) {
      await tester.pumpWidget(wrapWithMaterial(Center(
        child: SizedBox(
          width: 420,
          child: DownloadCard(
            item: item,
            selected: false,
            controller: controller,
            onTap: () {},
          ),
        ),
      )));
      await tester.pump(const Duration(milliseconds: 300));
      final barRect = tester.getRect(find.byType(DownloadProgressBar));
      final cardHeight = tester.getRect(find.byType(DownloadCard)).height;
      if (expectedBarRect == null) {
        expectedBarRect = barRect;
        expectedCardHeight = cardHeight;
      } else {
        expect(barRect.left, expectedBarRect.left, reason: 'bar left shifted on ${item.status}');
        expect(barRect.right, expectedBarRect.right, reason: 'bar right shifted on ${item.status}');
        expect(barRect.width, expectedBarRect.width, reason: 'bar width shifted on ${item.status}');
        expect(cardHeight, expectedCardHeight, reason: 'card height shifted on ${item.status}');
      }
      expect(tester.takeException(), isNull);
    }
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
}
