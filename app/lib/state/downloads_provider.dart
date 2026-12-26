import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../api/gen/client.dart';
import '../api/gen/models.dart';
import 'daemon_launcher_provider.dart';
import 'ui_prefs_provider.dart';

class DownloadsState {
  const DownloadsState({
    this.connected = false,
    this.connecting = false,
    this.error = '',
    this.lastSeq = 0,
    this.jobs = const {},
    this.pendingIds = const {},
    this.stats = const GlobalStats(),
    this.health = const EngineHealth(),
    this.config = const {},
    this.logsByJob = const {},
  });

  final bool connected;
  final bool connecting;
  final String error;
  final int lastSeq;
  final Map<String, Job> jobs;
  final Set<String> pendingIds;
  final GlobalStats stats;
  final EngineHealth health;
  final Map<String, dynamic> config;
  final Map<String, List<LogEntry>> logsByJob;

  DownloadsState copyWith({
    bool? connected,
    bool? connecting,
    String? error,
    int? lastSeq,
    Map<String, Job>? jobs,
    Set<String>? pendingIds,
    GlobalStats? stats,
    EngineHealth? health,
    Map<String, dynamic>? config,
    Map<String, List<LogEntry>>? logsByJob,
  }) =>
      DownloadsState(
        connected: connected ?? this.connected,
        connecting: connecting ?? this.connecting,
        error: error ?? this.error,
        lastSeq: lastSeq ?? this.lastSeq,
        jobs: jobs ?? this.jobs,
        pendingIds: pendingIds ?? this.pendingIds,
        stats: stats ?? this.stats,
        health: health ?? this.health,
        config: config ?? this.config,
        logsByJob: logsByJob ?? this.logsByJob,
      );
}

class DownloadsNotifier extends Notifier<DownloadsState> {
  DlBitsApiClient? _client;
  StreamSubscription<DeltaEvent>? _sseSub;

  @override
  DownloadsState build() {
    ref.onDispose(() {
      _sseSub?.cancel();
      _client?.close();
    });
    return const DownloadsState();
  }

  DlBitsApiClient? get client => _client;

  Future<void> connectLocal() async {
    state = state.copyWith(connecting: true, error: '');
    final endpoint = await ref.read(daemonLauncherProvider).discoverOrStart();
    if (endpoint == null) {
      state = state.copyWith(
        connecting: false,
        connected: false,
        error: 'Could not find or start local dlbits daemon.',
      );
      return;
    }
    await _attach(endpoint.url, endpoint.token);
  }

  Future<void> connectRemote(String url, String token) async {
    state = state.copyWith(connecting: true, error: '');
    await _attach(url, token);
  }

  Future<void> _attach(String url, String token) async {
    await _sseSub?.cancel();
    _client?.close();
    final cli = DlBitsApiClient(baseUrl: url, token: token);
    _client = cli;
    try {
      await cli.health();
      state = state.copyWith(connected: true, connecting: false, error: '');
      _sseSub = cli.events(lastEventId: state.lastSeq).listen(
            applyDelta,
            onError: (Object err) {
              state = state.copyWith(connected: false, error: err.toString());
            },
          );
    } catch (err) {
      state = state.copyWith(
        connected: false,
        connecting: false,
        error: err.toString(),
      );
    }
  }

  void applyDelta(DeltaEvent ev) {
    final nextSeq = ev.seq > state.lastSeq ? ev.seq : state.lastSeq;
    switch (ev.kind) {
      case 'snapshot':
        final snap = ev.snapshot;
        if (snap == null) return;
        final map = <String, Job>{for (final j in snap.jobs) j.id: j};
        state = state.copyWith(
          lastSeq: snap.seq,
          jobs: map,
          stats: snap.stats,
          health: snap.health,
          config: snap.config,
        );
      case 'job.added':
      case 'job.updated':
        final job = ev.job;
        if (job == null) return;
        final next = Map<String, Job>.from(state.jobs)..[job.id] = job;
        final pending = Set<String>.from(state.pendingIds)..remove(job.id);
        state = state.copyWith(lastSeq: nextSeq, jobs: next, pendingIds: pending);
      case 'job.removed':
        final next = Map<String, Job>.from(state.jobs)..remove(ev.jobId);
        final logs = Map<String, List<LogEntry>>.from(state.logsByJob)
          ..remove(ev.jobId);
        state = state.copyWith(lastSeq: nextSeq, jobs: next, logsByJob: logs);
      case 'job.log':
        final entry = ev.log;
        if (entry == null) return;
        final logs = Map<String, List<LogEntry>>.from(state.logsByJob);
        final existing = List<LogEntry>.from(logs[ev.jobId] ?? const []);
        existing.add(entry);
        if (existing.length > 200) {
          existing.removeRange(0, existing.length - 200);
        }
        logs[ev.jobId] = existing;
        state = state.copyWith(lastSeq: nextSeq, logsByJob: logs);
      case 'stats.updated':
        if (ev.stats != null) {
          state = state.copyWith(lastSeq: nextSeq, stats: ev.stats);
        }
      case 'health.updated':
        if (ev.health != null) {
          state = state.copyWith(lastSeq: nextSeq, health: ev.health);
        }
      case 'config.updated':
        if (ev.config != null) {
          state = state.copyWith(lastSeq: nextSeq, config: ev.config);
        }
    }
  }

  Future<void> _optimisticAction(String id, Future<void> Function(DlBitsApiClient) fn) async {
    final cli = _client;
    if (cli == null) return;
    state = state.copyWith(
      pendingIds: Set<String>.from(state.pendingIds)..add(id),
      error: '',
    );
    try {
      await fn(cli);
    } catch (err) {
      state = state.copyWith(error: err.toString());
    } finally {
      state = state.copyWith(
        pendingIds: Set<String>.from(state.pendingIds)..remove(id),
      );
    }
  }

  Future<void> addJobs(Map<String, dynamic> payload) async {
    final cli = _client;
    if (cli == null) return;
    try {
      await cli.addJobs(payload);
    } catch (err) {
      state = state.copyWith(error: err.toString());
    }
  }

  Future<void> pause(String id) => _optimisticAction(id, (c) => c.pauseJob(id));
  Future<void> resume(String id) => _optimisticAction(id, (c) => c.resumeJob(id));
  Future<void> cancel(String id) => _optimisticAction(id, (c) => c.cancelJob(id));
  Future<void> retry(String id) => _optimisticAction(id, (c) => c.retryJob(id));
  Future<void> deleteJob(String id, {bool deleteFiles = false}) =>
      _optimisticAction(id, (c) => c.deleteJob(id, deleteFiles: deleteFiles));

  Future<void> clearFinished(String scope) async {
    final cli = _client;
    if (cli == null) return;
    try {
      await cli.clearJobs(scope);
    } catch (err) {
      state = state.copyWith(error: err.toString());
    }
  }

  Future<void> retryAll() async {
    final cli = _client;
    if (cli == null) return;
    try {
      await cli.retryAll();
    } catch (err) {
      state = state.copyWith(error: err.toString());
    }
  }

  Future<void> patchConfig(Map<String, dynamic> patch) async {
    final cli = _client;
    if (cli == null) return;
    try {
      await cli.patchConfig(patch);
    } catch (err) {
      state = state.copyWith(error: err.toString());
    }
  }

}

final downloadsProvider = NotifierProvider<DownloadsNotifier, DownloadsState>(
  DownloadsNotifier.new,
);

/// Granular selector returning a sorted/filtered job list for the dashboard.
final filteredJobsProvider = Provider.family<List<Job>, ({int tab, String query})>((ref, args) {
  final jobs = ref.watch(downloadsProvider.select((s) => s.jobs));
  final prefs = ref.watch(uiPrefsProvider);
  final q = args.query.trim().toLowerCase();
  final list = jobs.values.where((j) {
    final tabMatch = switch (args.tab) {
      1 => j.status == 'active' || j.status == 'probing',
      2 => j.status == 'queued' || j.status == 'paused',
      3 => j.status == 'completed',
      4 => j.status == 'failed' || j.status == 'canceled',
      _ => true,
    };
    if (!tabMatch) return false;
    if (q.isEmpty) return true;
    return '${j.title} ${j.spec.source} ${j.id} ${j.spec.engine}'.toLowerCase().contains(q);
  }).toList();

  list.sort((a, b) {
    final cmp = switch (prefs.sortField) {
      SortField.title => a.title.toLowerCase().compareTo(b.title.toLowerCase()),
      SortField.progress => a.progress.progress.compareTo(b.progress.progress),
      SortField.speed => a.progress.downloadSpeed.compareTo(b.progress.downloadSpeed),
      SortField.size => a.progress.totalBytes.compareTo(b.progress.totalBytes),
      SortField.added => b.priority != a.priority
          ? b.priority.compareTo(a.priority)
          : a.addedAt.compareTo(b.addedAt),
    };
    return prefs.sortDescending ? -cmp : cmp;
  });
  return list;
});
