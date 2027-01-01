import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/ui/dialogs/common/command_palette_actions.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'widget_test_helpers.dart';

void main() {
  testWidgets('buildPaletteActions exposes quick add and contextual actions', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final active = sampleDownloadItem(status: 'active');
    const failed = DownloadItem(
      id: 'aria2:failed',
      source: 'https://example.com/failed.bin',
      sourceKind: 'http',
      engine: 'aria2',
      title: 'failed.bin',
      dir: '/downloads',
      status: 'failed',
      totalBytes: 1000,
      completedBytes: 0,
      downloadSpeed: 0,
      progress: 0,
    );
    controller.snapshot = Snapshot(
      downloads: <DownloadItem>[active, failed],
      stats: const GlobalStats(activeCount: 1, failedCount: 1, completedCount: 1),
    );
    controller.select(active.id);

    late List<PaletteAction> allActions;
    late List<PaletteAction> urlActions;

    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: Builder(
          builder: (context) {
            allActions = buildPaletteActions(
              hostContext: context,
              controller: controller,
              rawQuery: '',
              modKey: 'Ctrl+',
              onAddDownload: () {},
              onToggleInspector: () {},
              onToggleRail: () {},
              onToggleSearch: () {},
              onOpenSettings: () {},
            );
            urlActions = buildPaletteActions(
              hostContext: context,
              controller: controller,
              rawQuery: 'https://example.com/file.zip',
              modKey: 'Ctrl+',
              onAddDownload: () {},
              onToggleInspector: () {},
              onToggleRail: () {},
              onToggleSearch: () {},
              onOpenSettings: () {},
            );
            return const SizedBox.shrink();
          },
        ),
      ),
    ));

    final ids = allActions.map((a) => a.id).toSet();
    expect(ids, containsAll(<String>['add', 'pause_selected', 'retry_all', 'clear_finished', 'theme_cycle']));
    expect(urlActions.first.id, 'quick_add_url');
  });
}
