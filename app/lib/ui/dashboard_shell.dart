import 'dart:async';

import 'package:file_picker/file_picker.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:url_launcher/url_launcher.dart';

import '../api/gen/models.dart';
import '../core/format.dart';
import '../state/downloads_provider.dart';
import '../state/ui_prefs_provider.dart';

/// Unified adaptive shell preserving search, tab, sort, and dialog state
/// across desktop/tablet/mobile breakpoints (fixing v1's 900px state cliff).
class DashboardShell extends ConsumerStatefulWidget {
  const DashboardShell({super.key});

  @override
  ConsumerState<DashboardShell> createState() => _DashboardShellState();
}

class _DashboardShellState extends ConsumerState<DashboardShell> {
  int _tab = 0;
  String _query = '';
  final _searchCtrl = TextEditingController();
  final Set<String> _selectedIds = {};

  @override
  void initState() {
    super.initState();
    Future.microtask(() async {
      await ref.read(uiPrefsProvider.notifier).load();
      final prefs = ref.read(uiPrefsProvider);
      if (prefs.connectionMode == ConnectionMode.remote && prefs.remoteUrl.isNotEmpty) {
        await ref.read(downloadsProvider.notifier).connectRemote(prefs.remoteUrl, prefs.remoteToken);
      } else {
        await ref.read(downloadsProvider.notifier).connectLocal();
      }
    });
  }

  @override
  void dispose() {
    _searchCtrl.dispose();
    super.dispose();
  }

  Future<void> _openAddDialog() async {
    final inputCtrl = TextEditingController();
    final dirCtrl = TextEditingController();
    String engine = 'auto';
    String preset = 'best';
    Classification? preview;
    Timer? debounce;

    await showDialog<void>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) => AlertDialog(
          title: const Text('Add Download'),
          content: SizedBox(
            width: 480,
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextField(
                    controller: inputCtrl,
                    maxLines: 3,
                    minLines: 1,
                    decoration: InputDecoration(
                      labelText: 'URL, magnet, torrent, or .txt batch file',
                      suffixIcon: IconButton(
                        icon: const Icon(Icons.file_open),
                        tooltip: 'Pick .torrent / .txt file',
                        onPressed: () async {
                          final res = await FilePicker.pickFiles(
                            type: FileType.custom,
                            allowedExtensions: ['torrent', 'meta4', 'metalink', 'txt'],
                          );
                          if (res.isNotEmpty && res.single.path != null) {
                            inputCtrl.text = res.single.path!;
                            setDialogState(() {});
                          }
                        },
                      ),
                    ),
                    onChanged: (val) {
                      debounce?.cancel();
                      debounce = Timer(const Duration(milliseconds: 220), () async {
                        final cli = ref.read(downloadsProvider.notifier).client;
                        if (cli == null || val.trim().isEmpty) return;
                        try {
                          final cls = await cli.classify(val, engine: engine);
                          setDialogState(() => preview = cls);
                        } catch (_) {}
                      });
                    },
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: dirCtrl,
                    decoration: InputDecoration(
                      labelText: 'Download directory (optional)',
                      suffixIcon: IconButton(
                        icon: const Icon(Icons.folder_open),
                        onPressed: () async {
                          final path = await FilePicker.getDirectoryPath();
                          if (path != null) {
                            dirCtrl.text = path;
                            setDialogState(() {});
                          }
                        },
                      ),
                    ),
                  ),
                  const SizedBox(height: 12),
                  Row(
                    children: [
                      Expanded(
                        child: DropdownButtonFormField<String>(
                          value: engine,
                          decoration: const InputDecoration(labelText: 'Engine'),
                          items: const [
                            DropdownMenuItem(value: 'auto', child: Text('Auto')),
                            DropdownMenuItem(value: 'aria2', child: Text('aria2')),
                            DropdownMenuItem(value: 'builtin', child: Text('Built-in HTTP')),
                            DropdownMenuItem(value: 'ytdlp', child: Text('yt-dlp')),
                          ],
                          onChanged: (v) => setDialogState(() => engine = v ?? 'auto'),
                        ),
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: DropdownButtonFormField<String>(
                          value: preset,
                          decoration: const InputDecoration(labelText: 'Quality'),
                          items: const [
                            DropdownMenuItem(value: 'best', child: Text('Best')),
                            DropdownMenuItem(value: '2160p', child: Text('2160p')),
                            DropdownMenuItem(value: '1080p', child: Text('1080p')),
                            DropdownMenuItem(value: '720p', child: Text('720p')),
                            DropdownMenuItem(value: 'audio', child: Text('Audio')),
                          ],
                          onChanged: (v) => setDialogState(() => preset = v ?? 'best'),
                        ),
                      ),
                    ],
                  ),
                  if (preview != null) ...[
                    const SizedBox(height: 10),
                    Text(
                      preview!.valid
                          ? 'Detected: ${preview!.sourceKind} (${preview!.engine})'
                          : preview!.error,
                      style: TextStyle(
                        color: preview!.valid ? Colors.green : Theme.of(ctx).colorScheme.error,
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ),
          actions: [
            TextButton(onPressed: () => Navigator.pop(ctx), child: const Text('Cancel')),
            FilledButton(
              onPressed: () async {
                final text = inputCtrl.text.trim();
                if (text.isEmpty) return;
                await ref.read(downloadsProvider.notifier).addJobs({
                  'input': text,
                  'dir': dirCtrl.text.trim(),
                  'engine': engine,
                  'preset': preset,
                });
                if (ctx.mounted) Navigator.pop(ctx);
              },
              child: const Text('Add'),
            ),
          ],
        ),
      ),
    );
    debounce?.cancel();
    inputCtrl.dispose();
    dirCtrl.dispose();
  }

  void _showContextMenu(BuildContext context, Offset globalPos, Job job) {
    final notifier = ref.read(downloadsProvider.notifier);
    showMenu<String>(
      context: context,
      position: RelativeRect.fromLTRB(globalPos.dx, globalPos.dy, globalPos.dx, globalPos.dy),
      items: [
        if (job.status == 'paused')
          const PopupMenuItem(value: 'resume', child: Text('Resume'))
        else if (job.status == 'active' || job.status == 'queued')
          const PopupMenuItem(value: 'pause', child: Text('Pause')),
        if (job.status == 'failed' || job.status == 'canceled')
          const PopupMenuItem(value: 'retry', child: Text('Retry')),
        const PopupMenuItem(value: 'open_dir', child: Text('Reveal in folder')),
        const PopupMenuItem(value: 'delete', child: Text('Remove')),
      ],
    ).then((choice) async {
      switch (choice) {
        case 'resume':
          await notifier.resume(job.id);
        case 'pause':
          await notifier.pause(job.id);
        case 'retry':
          await notifier.retry(job.id);
        case 'open_dir':
          if (job.spec.dir.isNotEmpty) {
            await launchUrl(Uri.directory(job.spec.dir));
          }
        case 'delete':
          await notifier.deleteJob(job.id);
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final stats = ref.watch(downloadsProvider.select((s) => s.stats));
    final prefs = ref.watch(uiPrefsProvider);
    final jobs = ref.watch(filteredJobsProvider((tab: _tab, query: _query)));
    final tabs = stats.tabs;

    final destinations = [
      NavigationRailDestination(icon: Badge(label: Text('${tabs.all}'), child: const Icon(Icons.list)), label: const Text('All')),
      NavigationRailDestination(icon: Badge(label: Text('${tabs.running}'), child: const Icon(Icons.downloading)), label: const Text('Running')),
      NavigationRailDestination(icon: Badge(label: Text('${tabs.pending}'), child: const Icon(Icons.schedule)), label: const Text('Pending')),
      NavigationRailDestination(icon: Badge(label: Text('${tabs.completed}'), child: const Icon(Icons.check_circle)), label: const Text('Done')),
      NavigationRailDestination(icon: Badge(label: Text('${tabs.failed}'), child: const Icon(Icons.error)), label: const Text('Failed')),
    ];

    final listView = Column(
      children: [
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
          child: Row(
            children: [
              Expanded(
                child: TextField(
                  controller: _searchCtrl,
                  decoration: const InputDecoration(
                    prefixIcon: Icon(Icons.search),
                    hintText: 'Search downloads...',
                    isDense: true,
                    border: OutlineInputBorder(),
                  ),
                  onChanged: (v) => setState(() => _query = v),
                ),
              ),
              const SizedBox(width: 8),
              PopupMenuButton<SortField>(
                tooltip: 'Sort by',
                icon: const Icon(Icons.sort),
                onSelected: (f) => ref.read(uiPrefsProvider.notifier).update(prefs.copyWith(sortField: f)),
                itemBuilder: (_) => SortField.values
                    .map((f) => PopupMenuItem(value: f, child: Text('Sort: ${f.name}')))
                    .toList(),
              ),
              IconButton(
                tooltip: 'Toggle sort direction',
                icon: Icon(prefs.sortDescending ? Icons.arrow_downward : Icons.arrow_upward),
                onPressed: () => ref.read(uiPrefsProvider.notifier).update(
                      prefs.copyWith(sortDescending: !prefs.sortDescending),
                    ),
              ),
              IconButton(
                tooltip: 'Compact cards',
                icon: Icon(prefs.compactCards ? Icons.view_headline : Icons.view_agenda),
                onPressed: () => ref.read(uiPrefsProvider.notifier).update(
                      prefs.copyWith(compactCards: !prefs.compactCards),
                    ),
              ),
            ],
          ),
        ),
        if (_selectedIds.isNotEmpty)
          MaterialBanner(
            content: Text('${_selectedIds.length} selected'),
            actions: [
              TextButton(
                onPressed: () async {
                  for (final id in _selectedIds) {
                    await ref.read(downloadsProvider.notifier).pause(id);
                  }
                  setState(_selectedIds.clear);
                },
                child: const Text('Pause'),
              ),
              TextButton(
                onPressed: () async {
                  for (final id in _selectedIds) {
                    await ref.read(downloadsProvider.notifier).deleteJob(id);
                  }
                  setState(_selectedIds.clear);
                },
                child: const Text('Remove'),
              ),
              TextButton(onPressed: () => setState(_selectedIds.clear), child: const Text('Clear')),
            ],
          ),
        Expanded(
          child: jobs.isEmpty
              ? const Center(child: Text('No downloads here.'))
              : ListView.builder(
                  itemCount: jobs.length,
                  itemBuilder: (ctx, idx) {
                    final job = jobs[idx];
                    return GestureDetector(
                      onSecondaryTapDown: (d) => _showContextMenu(ctx, d.globalPosition, job),
                      child: Card(
                        margin: EdgeInsets.symmetric(horizontal: 12, vertical: prefs.compactCards ? 2 : 6),
                        child: ListTile(
                          dense: prefs.compactCards,
                          leading: Checkbox(
                            value: _selectedIds.contains(job.id),
                            onChanged: (v) => setState(() {
                              if (v == true) {
                                _selectedIds.add(job.id);
                              } else {
                                _selectedIds.remove(job.id);
                              }
                            }),
                          ),
                          title: Text(job.title.isEmpty ? job.id : job.title, maxLines: 1, overflow: TextOverflow.ellipsis),
                          subtitle: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text('${job.status} • ${job.spec.engine} • ${formatSpeed(job.progress.downloadSpeed)} • ETA ${formatEta(job.progress.etaSeconds)}'),
                              if (!prefs.compactCards)
                                LinearProgressIndicator(value: (job.progress.progress / 100).clamp(0.0, 1.0)),
                            ],
                          ),
                          trailing: IconButton(
                            icon: Icon(job.status == 'paused' ? Icons.play_arrow : Icons.pause),
                            onPressed: () {
                              if (job.status == 'paused') {
                                ref.read(downloadsProvider.notifier).resume(job.id);
                              } else {
                                ref.read(downloadsProvider.notifier).pause(job.id);
                              }
                            },
                          ),
                        ),
                      ),
                    );
                  },
                ),
        ),
      ],
    );

    return LayoutBuilder(
      builder: (ctx, constraints) {
        final wide = constraints.maxWidth >= 900;
        return Scaffold(
          appBar: AppBar(
            title: Text(
              prefs.showSpeedMeters
                  ? 'DlBits  •  ↓ ${formatSpeed(stats.downloadSpeed)}  ↑ ${formatSpeed(stats.uploadSpeed)}'
                  : 'DlBits',
            ),
            actions: [
              IconButton(
                tooltip: 'Retry failed',
                icon: const Icon(Icons.refresh),
                onPressed: tabs.failed > 0 ? () => ref.read(downloadsProvider.notifier).retryAll() : null,
              ),
              IconButton(
                tooltip: 'Clear completed',
                icon: const Icon(Icons.cleaning_services),
                onPressed: tabs.completed > 0 ? () => ref.read(downloadsProvider.notifier).clearFinished('completed') : null,
              ),
            ],
          ),
          floatingActionButton: FloatingActionButton.extended(
            onPressed: _openAddDialog,
            icon: const Icon(Icons.add),
            label: const Text('Add'),
          ),
          body: wide
              ? Row(
                  children: [
                    NavigationRail(
                      selectedIndex: _tab,
                      onDestinationSelected: (i) => setState(() => _tab = i),
                      labelType: NavigationRailLabelType.all,
                      destinations: destinations,
                    ),
                    const VerticalDivider(width: 1),
                    Expanded(child: listView),
                  ],
                )
              : listView,
          bottomNavigationBar: wide
              ? null
              : NavigationBar(
                  selectedIndex: _tab,
                  onDestinationSelected: (i) => setState(() => _tab = i),
                  destinations: const [
                    NavigationDestination(icon: Icon(Icons.list), label: 'All'),
                    NavigationDestination(icon: Icon(Icons.downloading), label: 'Running'),
                    NavigationDestination(icon: Icon(Icons.schedule), label: 'Pending'),
                    NavigationDestination(icon: Icon(Icons.check_circle), label: 'Done'),
                    NavigationDestination(icon: Icon(Icons.error), label: 'Failed'),
                  ],
                ),
        );
      },
    );
  }
}
