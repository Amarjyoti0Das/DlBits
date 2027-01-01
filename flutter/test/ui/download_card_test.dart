import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/ui/widgets/downloads/download_card.dart';
import 'package:dlbits/ui/widgets/status/badges.dart';
import 'package:dlbits/ui/widgets/status/progress_widgets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'widget_test_helpers.dart';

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

  testWidgets('DownloadProgressBar shows indeterminate state and reflects backend progress', (tester) async {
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
    expect(tester.getSemantics(find.byType(DownloadProgressBar)).value, '40%');
  });

  testWidgets('DownloadCard resets progress bar when playlist index advances', (tester) async {
    await tester.pumpWidget(wrapWithMaterial(DownloadCard(
      item: const DownloadItem(
        id: 'ytdlp:pl1',
        source: 'https://example.com/playlist?list=1',
        sourceKind: 'media',
        engine: 'ytdlp',
        title: 'Track 1',
        dir: '/downloads',
        status: JobStatus.active,
        progress: 90,
        playlistIndex: 1,
        playlistCount: 3,
      ),
      selected: false,
      onTap: () {},
    )));
    await tester.pump(const Duration(milliseconds: 300));
    expect(tester.getSemantics(find.byType(DownloadProgressBar)).value, '90%');

    await tester.pumpWidget(wrapWithMaterial(DownloadCard(
      item: const DownloadItem(
        id: 'ytdlp:pl1',
        source: 'https://example.com/playlist?list=1',
        sourceKind: 'media',
        engine: 'ytdlp',
        title: 'Track 2',
        dir: '/downloads',
        status: JobStatus.active,
        progress: 15,
        playlistIndex: 2,
        playlistCount: 3,
      ),
      selected: false,
      onTap: () {},
    )));
    await tester.pump(const Duration(milliseconds: 300));
    expect(tester.getSemantics(find.byType(DownloadProgressBar)).value, '15%');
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

  testWidgets('DownloadCard shows title, status, and responds to taps', (tester) async {
    var taps = 0;
    await tester.pumpWidget(wrapWithMaterial(DownloadCard(
      item: sampleDownloadItem(),
      selected: false,
      onTap: () => taps++,
    )));
    expect(find.text('file.bin'), findsOneWidget);
    expect(find.text('ACTIVE'), findsOneWidget);
    await tester.tap(find.byType(DownloadCard));
    expect(taps, 1);
  });

  testWidgets('DownloadCard dense mode renders engine tag and inline action', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    await tester.pumpWidget(wrapWithMaterial(DownloadCard(
      item: sampleDownloadItem(status: 'active'),
      controller: controller,
      dense: true,
      selected: true,
      onTap: () {},
    )));
    expect(find.text('aria2c'), findsOneWidget);
    expect(find.byTooltip('Pause'), findsOneWidget);
  });

  testWidgets('DownloadCard shows pre-filled format tag and total size while queued', (tester) async {
    await tester.pumpWidget(wrapWithMaterial(DownloadCard(
      item: const DownloadItem(
        id: 'ytdlp-pre1',
        source: 'https://youtube.com/watch?v=pre1',
        sourceKind: 'media',
        engine: 'ytdlp',
        title: 'Preprobed Title',
        dir: '/downloads',
        status: JobStatus.queued,
        totalBytes: 1024 * 1024,
        format: '1080p \u00b7 MP4',
      ),
      selected: false,
      onTap: () {},
    )));
    expect(find.text('Preprobed Title'), findsOneWidget);
    expect(find.text('1080p \u00b7 MP4'), findsOneWidget);
    expect(find.text('0 B / 1.0 MiB'), findsOneWidget);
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

  testWidgets('DownloadCard shows subtle subfile indicator pill and invokes onTapSubfiles without tapping card', (tester) async {
    var cardTaps = 0;
    var subfileTaps = 0;
    const item = DownloadItem(
      id: 'ytdlp:s1',
      source: 'https://example.com/watch?v=1',
      sourceKind: 'media',
      engine: 'yt-dlp',
      title: 'Sample Video',
      dir: '/downloads',
      status: 'active',
      totalBytes: 4096,
      completedBytes: 2048,
      progress: 50,
      subfiles: [
        SubfileItem(
          id: 'video',
          title: 'Video stream',
          kind: 'video',
          totalBytes: 3072,
          completedBytes: 1536,
          downloadSpeed: 512,
          progress: 50,
          status: 'active',
        ),
        SubfileItem(
          id: 'audio',
          title: 'Audio stream',
          kind: 'audio',
          totalBytes: 1024,
          completedBytes: 1024,
          progress: 100,
          status: 'completed',
        ),
      ],
    );

    await tester.pumpWidget(wrapWithMaterial(Center(
      child: SizedBox(
        width: 420,
        child: DownloadCard(
          item: item,
          selected: false,
          onTap: () => cardTaps++,
          onTapSubfiles: () => subfileTaps++,
        ),
      ),
    )));

    expect(find.text('1/2 streams'), findsOneWidget);
    expect(find.text('Video stream'), findsNothing);
    expect(find.text('Audio stream'), findsNothing);
    expect(cardTaps, 0);
    expect(subfileTaps, 0);

    await tester.tap(find.text('1/2 streams'));
    await tester.pump();
    expect(subfileTaps, 1);
    expect(cardTaps, 0);
    expect(tester.takeException(), isNull);
  });

  testWidgets('DownloadCard hides subfiles tree when fewer than two subfiles', (tester) async {
    const item = DownloadItem(
      id: 'ytdlp:s2',
      source: 'https://example.com/watch?v=2',
      sourceKind: 'media',
      engine: 'yt-dlp',
      title: 'Single Stream',
      dir: '/downloads',
      status: 'active',
      subfiles: [
        SubfileItem(
          id: 'video',
          title: 'Only stream',
          kind: 'video',
          progress: 25,
          status: 'active',
        ),
      ],
    );

    await tester.pumpWidget(wrapWithMaterial(Center(
      child: SizedBox(
        width: 420,
        child: DownloadCard(
          item: item,
          selected: false,
          onTap: () {},
        ),
      ),
    )));

    expect(find.textContaining('streams'), findsNothing);
    expect(find.textContaining('files'), findsNothing);
    expect(find.text('Only stream'), findsNothing);
    expect(tester.takeException(), isNull);
  });
}
