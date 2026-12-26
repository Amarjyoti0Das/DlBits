import 'package:dlbits/api/gen/models.dart';
import 'package:dlbits/state/downloads_provider.dart';
import 'package:dlbits/ui/dashboard_shell.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('DeltaEvent snapshot updates server-driven tab counts', () {
    final container = ProviderContainer();
    addTearDown(container.dispose);

    final notifier = container.read(downloadsProvider.notifier);
    notifier.applyDelta(
      const DeltaEvent(
        seq: 1,
        kind: 'snapshot',
        snapshot: DaemonSnapshot(
          seq: 1,
          jobs: [
            Job(id: 'j1', title: 'paused.iso', status: 'paused'),
            Job(id: 'j2', title: 'canceled.mp4', status: 'canceled'),
          ],
          stats: GlobalStats(
            pausedCount: 1,
            canceledCount: 1,
            tabs: TabCounts(all: 2, pending: 1, failed: 1),
          ),
        ),
      ),
    );

    final state = container.read(downloadsProvider);
    expect(state.stats.tabs.pending, 1);
    expect(state.stats.tabs.failed, 1);
    final pending = container.read(filteredJobsProvider((tab: 2, query: '')));
    expect(pending.map((j) => j.id), ['j1']);
  });

  testWidgets('DashboardShell preserves search state across resize', (tester) async {
    tester.view.physicalSize = const Size(1200, 800);
    tester.view.devicePixelRatio = 1.0;
    addTearDown(tester.view.reset);

    await tester.pumpWidget(
      const ProviderScope(child: MaterialApp(home: DashboardShell())),
    );
    await tester.enterText(find.byType(TextField), 'ubuntu');
    await tester.pump();

    tester.view.physicalSize = const Size(500, 800);
    await tester.pumpAndSettle();

    expect(find.text('ubuntu'), findsOneWidget);
  });
}
