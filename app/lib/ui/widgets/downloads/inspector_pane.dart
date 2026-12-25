import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/common/confirm_dialogs.dart';
import '../common/motion.dart';
import '../status/status_widgets.dart';

const _monoFallback = <String>[
  'JetBrains Mono',
  'Fira Code',
  'Roboto Mono',
  'monospace',
];

class InspectorPane extends StatelessWidget {
  const InspectorPane({
    super.key,
    required this.controller,
    required this.item,
  });

  final DlBitsController controller;
  final DownloadItem item;

  Future<void> _act(BuildContext context, Future<bool> Function() action) async {
    if (controller.hapticFeedback) {
      HapticFeedback.selectionClick();
    }
    final ok = await action();
    if (!context.mounted || !ok) {
      return;
    }
    showAppToast(context, 'Updated ${shortId(item.id)}');
  }

  Future<void> _copyText(BuildContext context, String value, String toast) async {
    if (value.isEmpty) {
      return;
    }
    if (controller.hapticFeedback) {
      HapticFeedback.selectionClick();
    }
    await Clipboard.setData(ClipboardData(text: value));
    if (!context.mounted) {
      return;
    }
    showAppToast(context, toast);
  }

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) => _buildPane(context, controller.selectedDownload() ?? item),
    );
  }

  Widget _buildStatTile(
    BuildContext context,
    String label,
    String value, {
    Color? valueColor,
  }) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Container(
      constraints: const BoxConstraints(minWidth: 96),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerHighest.withValues(alpha: 0.45),
        borderRadius: BorderRadius.circular(DlBitsRadii.badge),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            label.toUpperCase(),
            style: text.labelSmall?.copyWith(
              color: scheme.onSurfaceVariant,
              fontSize: 10,
              letterSpacing: 0.5,
              fontWeight: FontWeight.w600,
            ),
          ),
          const SizedBox(height: 1),
          Text(
            value,
            style: text.bodySmall?.copyWith(
              color: valueColor ?? scheme.onSurface,
              fontWeight: FontWeight.w700,
              fontFeatures: const [FontFeature.tabularFigures()],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildInfoRow(
    BuildContext context, {
    required IconData icon,
    required String label,
    required String value,
    required String copyTooltip,
    required String copyToast,
    bool selectable = false,
  }) {
    return CopyableInfoRow(
      icon: icon,
      label: label,
      value: value,
      copyTooltip: copyTooltip,
      selectable: selectable,
      haptic: controller.hapticFeedback,
      onCopied: () {
        if (context.mounted) {
          showAppToast(context, copyToast);
        }
      },
    );
  }

  List<String> _mediaTags(DownloadItem item) {
    if (item.engine != EngineName.ytDlp) {
      return const <String>[];
    }
    final m = item.media;
    return <String>[
      if (m.preset.trim().isNotEmpty) 'Preset: ${m.preset.trim()}',
      if (m.formatId.trim().isNotEmpty) 'Format: ${m.formatId.trim()}',
      if (m.playlist) 'Playlist',
      if (m.audioFormat.trim().isNotEmpty) 'Audio: ${m.audioFormat.trim()}',
      if (m.subtitles) 'Subtitles',
      if (m.useAria2Downloader) 'aria2c',
    ];
  }

  Widget _buildPane(BuildContext context, DownloadItem item) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    const tabular = [FontFeature.tabularFigures()];
    final mediaTags = _mediaTags(item);
    final sizeText = item.totalBytes > 0
        ? '${formatBytes(item.completedBytes)} / ${formatBytes(item.totalBytes)}'
        : formatBytes(item.completedBytes);

    final stats = <Widget>[
      _buildStatTile(context, 'Size', sizeText),
      if (item.downloadSpeed > 0 || item.isActive)
        _buildStatTile(context, 'Download', formatSpeed(item.downloadSpeed), valueColor: semantics.success),
      if (item.uploadSpeed > 0)
        _buildStatTile(context, 'Upload', formatSpeed(item.uploadSpeed), valueColor: semantics.engineAria2),
      if (item.effectiveEtaNanos > 0)
        _buildStatTile(context, 'ETA', formatEta(item.effectiveEtaNanos)),
      if (item.connections > 0)
        _buildStatTile(context, 'Conn', '${item.connections}'),
      if (item.seeders > 0)
        _buildStatTile(context, 'Seed', '${item.seeders}'),
      if (item.peers > 0)
        _buildStatTile(context, 'Peer', '${item.peers}'),
      if (item.playlistCount > 0)
        _buildStatTile(context, 'List', '${item.playlistIndex}/${item.playlistCount}'),
    ];

    return ListView(
      padding: const EdgeInsets.fromLTRB(14, 12, 14, 14),
      children: [
        Text(
          item.displayTitle,
          style: text.titleMedium?.copyWith(fontWeight: FontWeight.w700),
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
        ),
        const SizedBox(height: 6),
        Wrap(
          spacing: 8,
          runSpacing: 6,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            StatusChip(status: item.status),
            EngineTag(engine: item.engine),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
              decoration: BoxDecoration(
                color: scheme.surfaceContainerHighest,
                borderRadius: BorderRadius.circular(DlBitsRadii.badge),
              ),
              child: Text(
                shortId(item.id),
                style: text.labelSmall?.copyWith(
                  color: scheme.onSurfaceVariant,
                  fontFamily: 'monospace',
                  fontFamilyFallback: _monoFallback,
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: 10),
        Row(
          children: [
            Expanded(
              child: DownloadProgressBar(
                progress: item.progress,
                status: item.status,
                height: 8,
              ),
            ),
            const SizedBox(width: 10),
            SizedBox(
              width: 48,
              child: Visibility(
                visible: !(item.status == JobStatus.probing && item.progress <= 0 && item.completedBytes == 0),
                maintainSize: true,
                maintainAnimation: true,
                maintainState: true,
                child: Text(
                  '${clampProgress(item.progress).toStringAsFixed(1)}%',
                  textAlign: TextAlign.right,
                  style: text.labelMedium?.copyWith(
                    color: scheme.onSurface,
                    fontWeight: FontWeight.w700,
                    fontFeatures: tabular,
                  ),
                ),
              ),
            ),
          ],
        ),
        MergeProgressBanner(
          visible: item.isMerging,
          progress: item.mergeProgress,
        ),
        AnimatedReveal(
          visible: item.errorMessage.isNotEmpty,
          duration: DlBitsMotion.fast,
          child: Padding(
            padding: const EdgeInsets.only(top: 10),
            child: Container(
              width: double.infinity,
              padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
              decoration: BoxDecoration(
                color: scheme.errorContainer,
                borderRadius: BorderRadius.circular(DlBitsRadii.tile),
              ),
              child: Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Icon(Icons.error_outline_rounded, size: 16, color: scheme.onErrorContainer),
                  const SizedBox(width: 8),
                  Expanded(
                    child: SelectableText(
                      item.errorMessage,
                      style: text.bodySmall?.copyWith(
                        color: scheme.onErrorContainer,
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
        const SizedBox(height: 10),
        Wrap(
          spacing: 6,
          runSpacing: 6,
          children: [
            if (item.isActive || item.isQueued)
              ActionChip(
                avatar: const Icon(Icons.pause_rounded, size: 16),
                label: const Text('Pause'),
                onPressed: () => _act(context, () => controller.pause(item.id)),
              ),
            if (item.isPaused)
              ActionChip(
                avatar: const Icon(Icons.play_arrow_rounded, size: 16),
                label: const Text('Resume'),
                onPressed: () => _act(context, () => controller.resume(item.id)),
              ),
            if (item.isActive || item.isQueued || item.isPaused)
              ActionChip(
                avatar: const Icon(Icons.stop_circle_outlined, size: 16),
                label: const Text('Cancel'),
                onPressed: () => _act(context, () => controller.cancel(item.id)),
              ),
            if (item.isFailed)
              ActionChip(
                avatar: const Icon(Icons.replay_rounded, size: 16),
                label: const Text('Retry'),
                onPressed: () => _act(context, () => controller.retry(item.id)),
              ),
            if (item.status == JobStatus.queued) ...[
              ActionChip(
                avatar: const Icon(Icons.arrow_upward_rounded, size: 16),
                label: const Text('Up'),
                onPressed: () => _act(context, () => controller.setPriority(item.id, -1)),
              ),
              ActionChip(
                avatar: const Icon(Icons.arrow_downward_rounded, size: 16),
                label: const Text('Down'),
                onPressed: () => _act(context, () => controller.setPriority(item.id, 1)),
              ),
            ],
            ActionChip(
              avatar: Icon(Icons.delete_outline_rounded, size: 16, color: scheme.error),
              label: Text('Delete', style: TextStyle(color: scheme.error)),
              onPressed: () => confirmDeleteDownload(context, controller, item),
            ),
          ],
        ),
        const SizedBox(height: 10),
        Wrap(
          spacing: 8,
          runSpacing: 8,
          children: stats,
        ),
        const SizedBox(height: 10),
        Container(
          width: double.infinity,
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
          decoration: BoxDecoration(
            color: scheme.surfaceContainerHighest.withValues(alpha: 0.35),
            borderRadius: BorderRadius.circular(DlBitsRadii.panel),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              _buildInfoRow(
                context,
                icon: Icons.link_rounded,
                label: 'Source',
                value: item.source,
                copyTooltip: 'Copy URL',
                copyToast: 'Source copied to clipboard',
                selectable: true,
              ),
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 8),
                child: Divider(height: 1, color: semantics.subtleBorder),
              ),
              _buildInfoRow(
                context,
                icon: Icons.folder_outlined,
                label: 'Save to',
                value: item.dir,
                copyTooltip: 'Copy folder path',
                copyToast: 'Folder path copied to clipboard',
              ),
              if (mediaTags.isNotEmpty) ...[
                Padding(
                  padding: const EdgeInsets.symmetric(vertical: 8),
                  child: Divider(height: 1, color: semantics.subtleBorder),
                ),
                Text(
                  'Media',
                  style: text.labelSmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                const SizedBox(height: 6),
                Wrap(
                  spacing: 6,
                  runSpacing: 6,
                  children: [
                    for (final tag in mediaTags) MetaTag(text: tag),
                  ],
                ),
              ],
            ],
          ),
        ),
        if (item.files.isNotEmpty) ...[
          const SizedBox(height: 12),
          Text('Files (${item.files.length})', style: text.labelLarge),
          const SizedBox(height: 6),
          Container(
            width: double.infinity,
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
            decoration: BoxDecoration(
              color: scheme.surfaceContainerHighest.withValues(alpha: 0.35),
              borderRadius: BorderRadius.circular(DlBitsRadii.panel),
            ),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                for (var i = 0; i < item.files.length; i++) ...[
                  if (i > 0) const SizedBox(height: 4),
                  Text(
                    item.files[i],
                    style: text.bodySmall?.copyWith(
                      fontFamily: 'monospace',
                      fontFamilyFallback: _monoFallback,
                    ),
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                  ),
                ],
              ],
            ),
          ),
        ],
        if (item.subfiles.isNotEmpty) ...[
          const SizedBox(height: 12),
          Material(
            color: scheme.surfaceContainerHighest.withValues(alpha: 0.35),
            borderRadius: BorderRadius.circular(DlBitsRadii.panel),
            clipBehavior: Clip.antiAlias,
            child: Theme(
              data: Theme.of(context).copyWith(dividerColor: Colors.transparent),
              child: ExpansionTile(
                dense: true,
                tilePadding: const EdgeInsets.symmetric(horizontal: 10),
                childrenPadding: const EdgeInsets.fromLTRB(10, 0, 10, 10),
                title: Text('Subfiles (${item.subfiles.length})', style: text.labelLarge),
                children: [
                  for (var i = 0; i < item.subfiles.length; i++) ...[
                    if (i > 0) const SizedBox(height: 8),
                    Row(
                      children: [
                        Expanded(
                          child: Text(
                            item.subfiles[i].title,
                            style: text.bodySmall,
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                        const SizedBox(width: 8),
                        Text(
                          '${item.subfiles[i].progress.toStringAsFixed(0)}%',
                          style: text.labelSmall?.copyWith(
                            color: scheme.onSurfaceVariant,
                            fontFeatures: tabular,
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 4),
                    LinearProgressIndicator(
                      value: (item.subfiles[i].progress / 100.0).clamp(0.0, 1.0),
                      minHeight: 3,
                      borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                    ),
                  ],
                ],
              ),
            ),
          ),
        ],
        const SizedBox(height: 12),
        Row(
          children: [
            Text('Log tail', style: text.labelLarge),
            if (item.logTail.isNotEmpty) ...[
              const SizedBox(width: 8),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                decoration: BoxDecoration(
                  color: scheme.surfaceContainerHighest,
                  borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                ),
                child: Text(
                  '${item.logTail.length}',
                  style: text.labelSmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                    fontFeatures: tabular,
                  ),
                ),
              ),
              const Spacer(),
              IconButton(
                tooltip: 'Copy logs',
                visualDensity: VisualDensity.compact,
                padding: EdgeInsets.zero,
                constraints: const BoxConstraints(minWidth: 28, minHeight: 28),
                icon: Icon(Icons.content_copy_rounded, size: 15, color: scheme.onSurfaceVariant),
                onPressed: () => _copyText(
                  context,
                  item.logTail.join('\n'),
                  'Logs copied to clipboard',
                ),
              ),
            ],
          ],
        ),
        const SizedBox(height: 6),
        Container(
          width: double.infinity,
          constraints: const BoxConstraints(minHeight: 88, maxHeight: 240),
          decoration: BoxDecoration(
            color: scheme.surfaceContainerHighest.withValues(alpha: 0.35),
            borderRadius: BorderRadius.circular(DlBitsRadii.panel),
          ),
          child: item.logTail.isEmpty
              ? Padding(
                  padding: const EdgeInsets.all(16),
                  child: Center(
                    child: Text(
                      'No log output yet',
                      style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                    ),
                  ),
                )
              : SizedBox(
                  height: (item.logTail.length * 20.0 + 16.0).clamp(88.0, 240.0),
                  child: ListView.builder(
                    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                    itemCount: item.logTail.length,
                    itemBuilder: (context, index) => SelectableText(
                      item.logTail[index],
                      style: text.bodySmall?.copyWith(
                        fontFamily: 'monospace',
                        fontFamilyFallback: _monoFallback,
                        height: 1.4,
                      ),
                    ),
                  ),
                ),
        ),
      ],
    );
  }
}
