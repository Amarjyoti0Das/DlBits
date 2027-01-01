import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../common/inline_error_banner.dart';
import '../common/motion.dart';
import '../status/badges.dart';
import '../status/progress_widgets.dart';

class InspectorHeader extends StatelessWidget {
  const InspectorHeader({
    super.key,
    required this.item,
    this.maxTitleLines = 2,
    this.haptic = false,
  });

  final DownloadItem item;
  final int maxTitleLines;
  final bool haptic;

  Future<void> _copyId(BuildContext context) async {
    if (item.id.isEmpty) {
      return;
    }
    if (haptic) {
      HapticFeedback.selectionClick();
    }
    await Clipboard.setData(ClipboardData(text: item.id));
    if (!context.mounted) {
      return;
    }
    showAppToast(context, 'ID copied to clipboard');
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(
          item.displayTitle,
          style: text.titleMedium?.copyWith(fontWeight: FontWeight.w700),
          maxLines: maxTitleLines,
          overflow: TextOverflow.ellipsis,
        ),
        const SizedBox(height: DlBitsSpacing.xs + DlBitsSpacing.xxs),
        Wrap(
          spacing: DlBitsSpacing.sm,
          runSpacing: DlBitsSpacing.xs + DlBitsSpacing.xxs,
          crossAxisAlignment: WrapCrossAlignment.center,
          children: [
            StatusChip(status: item.status),
            EngineTag(engine: item.engine),
            Tooltip(
              message: 'Tap to copy ID',
              child: InkWell(
                borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                onTap: () => _copyId(context),
                child: Container(
                  padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                  decoration: BoxDecoration(
                    color: scheme.surfaceContainerHigh,
                    borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                  ),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(
                        '#${shortId(item.id)}',
                        style: text.labelSmall?.copyWith(
                          color: scheme.onSurfaceVariant,
                          fontFamily: 'monospace',
                          fontFamilyFallback: DlBitsTextStyles.monoFallback,
                        ),
                      ),
                      const SizedBox(width: DlBitsSpacing.xxs + 1),
                      Icon(
                        Icons.content_copy_rounded,
                        size: 11,
                        color: scheme.onSurfaceVariant,
                      ),
                    ],
                  ),
                ),
              ),
            ),
          ],
        ),
      ],
    );
  }
}

class InspectorProgressSection extends StatelessWidget {
  const InspectorProgressSection({super.key, required this.item});

  final DownloadItem item;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    const tabular = [FontFeature.tabularFigures()];
    final hasBytes = item.totalBytes > 0 || item.completedBytes > 0;
    final etaNanos = item.effectiveEtaNanos;
    final showEta = item.isActive && etaNanos > 0;
    final sizeSummary = item.totalBytes > 0
        ? '${formatBytes(item.completedBytes)} / ${formatBytes(item.totalBytes)}'
        : formatBytes(item.completedBytes);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        DownloadProgressRow(
          barKey: ValueKey<String>('${item.id}:${item.playlistIndex}'),
          progress: item.progress,
          status: item.status,
          showPercent: !(item.status == JobStatus.probing &&
              item.progress <= 0 &&
              item.completedBytes == 0),
          fractionDigits: 1,
          percentWidth: 48,
        ),
        if (hasBytes || showEta) ...[
          const SizedBox(height: DlBitsSpacing.xs),
          Row(
            children: [
              if (hasBytes)
                Expanded(
                  child: Text(
                    sizeSummary,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: text.labelSmall?.copyWith(
                      color: scheme.onSurfaceVariant,
                      fontFeatures: tabular,
                    ),
                  ),
                )
              else
                const Spacer(),
              if (showEta)
                Text(
                  'ETA ${formatEta(etaNanos)}',
                  maxLines: 1,
                  softWrap: false,
                  style: text.labelSmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                    fontFeatures: tabular,
                  ),
                ),
            ],
          ),
        ],
        MergeProgressBanner(
          visible: item.isMerging,
          progress: item.mergeProgress,
        ),
        InlineErrorBanner(
          message: item.errorMessage,
          margin: const EdgeInsets.only(top: 10),
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
          selectable: true,
          iconSize: 16,
        ),
      ],
    );
  }
}

class InspectorActionsBar extends StatelessWidget {
  const InspectorActionsBar({
    super.key,
    required this.item,
    required this.controller,
    required this.onAction,
    required this.onDelete,
  });

  final DownloadItem item;
  final DlBitsController controller;
  final Future<void> Function(Future<bool> Function() action) onAction;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Wrap(
      spacing: DlBitsSpacing.xs,
      runSpacing: DlBitsSpacing.xs,
      children: [
        if (item.isActive || item.isQueued)
          ActionChip(
            avatar: const Icon(Icons.pause_rounded, size: DlBitsIconSizes.sm),
            label: const Text(DlBitsLabels.pause),
            onPressed: () => onAction(() => controller.pause(item.id)),
          ),
        if (item.isPaused)
          ActionChip(
            avatar: const Icon(Icons.play_arrow_rounded, size: DlBitsIconSizes.sm),
            label: const Text(DlBitsLabels.resume),
            onPressed: () => onAction(() => controller.resume(item.id)),
          ),
        if (item.isActive || item.isQueued || item.isPaused)
          ActionChip(
            avatar: const Icon(Icons.stop_circle_outlined, size: DlBitsIconSizes.sm),
            label: const Text(DlBitsLabels.cancel),
            onPressed: () => onAction(() => controller.cancel(item.id)),
          ),
        if (item.isFailed)
          ActionChip(
            avatar: const Icon(Icons.replay_rounded, size: DlBitsIconSizes.sm),
            label: const Text(DlBitsLabels.retry),
            onPressed: () => onAction(() => controller.retry(item.id)),
          ),
        if (item.status == JobStatus.queued) ...[
          ActionChip(
            tooltip: 'Move up in queue',
            avatar: const Icon(Icons.arrow_upward_rounded, size: DlBitsIconSizes.sm),
            label: const Text('Up'),
            onPressed: () => onAction(() => controller.setPriority(item.id, -1)),
          ),
          ActionChip(
            tooltip: 'Move down in queue',
            avatar: const Icon(Icons.arrow_downward_rounded, size: DlBitsIconSizes.sm),
            label: const Text('Down'),
            onPressed: () => onAction(() => controller.setPriority(item.id, 1)),
          ),
        ],
        ActionChip(
          avatar: Icon(Icons.delete_outline_rounded, size: DlBitsIconSizes.sm, color: scheme.error),
          label: Text(DlBitsLabels.delete, style: TextStyle(color: scheme.error)),
          onPressed: onDelete,
        ),
      ],
    );
  }
}

class InspectorStatsGrid extends StatelessWidget {
  const InspectorStatsGrid({
    super.key,
    required this.item,
    this.twoColumn = false,
  });

  final DownloadItem item;
  final bool twoColumn;

  Widget _statTile(
    BuildContext context,
    String label,
    String value, {
    Color? valueColor,
  }) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    return Container(
      constraints: const BoxConstraints(minWidth: 96),
      padding: EdgeInsets.symmetric(
        horizontal: twoColumn ? DlBitsSpacing.md : DlBitsSpacing.sm,
        vertical: twoColumn ? DlBitsSpacing.sm : DlBitsSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
        border: Border.all(color: semantics.subtleBorder, width: 1),
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            label.toUpperCase(),
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: DlBitsTextStyles.inspectorStatLabel(text.labelSmall, scheme.onSurfaceVariant),
          ),
          const SizedBox(height: 2),
          Text(
            value,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: DlBitsTextStyles.monoMetricMedium(
              valueColor ?? scheme.onSurface,
            ),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final sizeText = item.totalBytes > 0
        ? '${formatBytes(item.completedBytes)} / ${formatBytes(item.totalBytes)}'
        : formatBytes(item.completedBytes);
    final isTorrent = item.sourceKind == 'torrent' ||
        item.sourceKind == 'magnet' ||
        item.seeders > 0 ||
        item.peers > 0;
    final etaNanos = item.effectiveEtaNanos;

    final stats = <Widget>[
      if (item.totalBytes > 0 || item.completedBytes > 0)
        _statTile(context, 'Size', sizeText),
      if (etaNanos > 0 || item.isActive)
        _statTile(
          context,
          'ETA',
          etaNanos > 0 ? formatEta(etaNanos) : '--',
          valueColor: etaNanos > 0 ? scheme.onSurface : scheme.onSurfaceVariant,
        ),
      if (item.downloadSpeed > 0 || item.isActive)
        _statTile(
          context,
          'Download',
          formatSpeed(item.downloadSpeed),
          valueColor: item.downloadSpeed > 0 ? semantics.success : scheme.onSurfaceVariant,
        ),
      if (item.uploadSpeed > 0 || isTorrent)
        _statTile(
          context,
          'Upload',
          formatSpeed(item.uploadSpeed),
          valueColor: item.uploadSpeed > 0 ? semantics.warning : scheme.onSurfaceVariant,
        ),
      if (isTorrent) ...[
        _statTile(
          context,
          'Seed',
          '${item.seeders}',
          valueColor: item.seeders > 0 ? scheme.onSurface : scheme.onSurfaceVariant,
        ),
        _statTile(
          context,
          'Peer',
          '${item.peers}',
          valueColor: item.peers > 0 ? scheme.onSurface : scheme.onSurfaceVariant,
        ),
      ],
      if (item.connections > 0)
        _statTile(context, 'Conn', '${item.connections}'),
      if (item.playlistCount > 0)
        _statTile(context, 'List', '${item.playlistIndex}/${item.playlistCount}'),
    ];
    if (!twoColumn) {
      return Wrap(spacing: DlBitsSpacing.sm, runSpacing: DlBitsSpacing.sm, children: stats);
    }
    final rows = <Widget>[];
    for (var i = 0; i < stats.length; i += 2) {
      if (i > 0) {
        rows.add(const SizedBox(height: DlBitsSpacing.sm));
      }
      final hasSecond = i + 1 < stats.length;
      rows.add(
        Row(
          children: [
            Expanded(child: stats[i]),
            if (hasSecond) ...[
              const SizedBox(width: DlBitsSpacing.sm),
              Expanded(child: stats[i + 1]),
            ],
          ],
        ),
      );
    }
    return Column(crossAxisAlignment: CrossAxisAlignment.stretch, children: rows);
  }
}
