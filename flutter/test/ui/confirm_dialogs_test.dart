import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/ui/dialogs/common/delete_download_dialog.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'widget_test_helpers.dart';

void main() {
  testWidgets('confirmDeleteDownload explains when file deletion is unavailable', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem(canDeleteFiles: false);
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

  testWidgets('confirmDeleteDownload shows directory, active warning, and close button', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    final item = sampleDownloadItem(status: 'active', canDeleteFiles: true);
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
}
