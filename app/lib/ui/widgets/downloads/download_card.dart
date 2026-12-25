import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/common/confirm_dialogs.dart';
import '../common/motion.dart';
import '../status/badges.dart';
import '../status/progress_widgets.dart';

part 'download_card_actions.dart';

String downloadStartupInfo(DownloadItem item) {
  switch (item.status) {
    case JobStatus.probing:
      return item.sourceKind == 'magnet' ? 'Fetching metadata...' : 'Preparing...';
    case JobStatus.active:
      if (item.downloadSpeed == 0 && item.completedBytes == 0 && !item.isMerging) {
        if (item.sourceKind == 'magnet' || item.sourceKind == 'torrent') {
          return 'Finding peers...';
        }
        return 'Connecting...';
      }
      return '';
    case JobStatus.queued:
      return 'Queued';
    default:
      return '';
  }
}

class DownloadCard extends StatelessWidget {
  const DownloadCard({
    super.key,
    required this.item,
    required this.selected,
    required this.onTap,
    this.controller,
    this.dense = false,
  });

  final DownloadItem item;
  final bool selected;
  final VoidCallback onTap;
  final DlBitsController? controller;
  final bool dense;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    final accent = statusColor(item.status, scheme, semantics);
    final pct = clampProgress(item.progress).toStringAsFixed(0);
    final ctrl = controller;
    final radius = BorderRadius.circular(dense ? DlBitsRadii.panel : DlBitsRadii.card);
    final primaryAction = _buildPrimaryAction(context, ctrl);
    final iconSize = dense ? 36.0 : 38.0;
    final pad = dense
        ? const EdgeInsets.symmetric(horizontal: 12, vertical: 10)
        : const EdgeInsets.symmetric(horizontal: 14, vertical: 12);
    final margin = dense
        ? const EdgeInsets.symmetric(horizontal: 14, vertical: 4)
        : const EdgeInsets.symmetric(horizontal: 14, vertical: 5);

    final speedText = item.downloadSpeed > 0 ? '↓ ${formatSpeed(item.downloadSpeed)}' : '';
    final uploadText = item.uploadSpeed > 0 ? '↑ ${formatSpeed(item.uploadSpeed)}' : '';
    final effectiveEta = item.effectiveEtaNanos;
    final etaText = effectiveEta > 0 ? 'ETA ${formatEta(effectiveEta)}' : '';
    final sizeText = item.totalBytes > 0
        ? '${formatBytes(item.completedBytes)} / ${formatBytes(item.totalBytes)}'
        : (item.completedBytes == 0 && (item.status == JobStatus.probing || item.status == JobStatus.queued)
            ? '--'
            : formatBytes(item.completedBytes));
    final transferParts = <String>[
      if (speedText.isNotEmpty) speedText,
      if (uploadText.isNotEmpty) uploadText,
      if (etaText.isNotEmpty) etaText,
    ];
    final extraMeta = <String>[
      if (item.playlistCount > 0) '${item.playlistIndex}/${item.playlistCount}',
      if (item.seeders > 0 || item.peers > 0)
        '${item.seeders}S · ${item.peers}P'
      else if (item.isActive && item.connections > 0)
        '${item.connections} conn',
    ];
    final showPercent = !(item.status == JobStatus.probing && item.progress <= 0 && item.completedBytes == 0);
    const tabular = [FontFeature.tabularFigures()];

    return RepaintBoundary(
      child: AnimatedContainer(
        duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
        curve: DlBitsMotion.easeOut,
        margin: margin,
        decoration: BoxDecoration(
          color: selected ? scheme.primaryContainer.withValues(alpha: 0.45) : scheme.surfaceContainerLow,
          borderRadius: radius,
          border: Border.all(
            color: selected ? scheme.primary.withValues(alpha: 0.65) : semantics.subtleBorder,
            width: selected ? 1.4 : 1.0,
          ),
        ),
        clipBehavior: Clip.antiAlias,
        child: Material(
          type: MaterialType.transparency,
          child: InkWell(
            borderRadius: radius,
            hoverColor: scheme.onSurface.withValues(alpha: 0.04),
            onTap: onTap,
            onLongPress: ctrl != null ? () => _showActions(context, ctrl) : null,
            onSecondaryTap: ctrl != null ? () => _showActions(context, ctrl) : null,
            child: Padding(
              padding: pad,
              child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  crossAxisAlignment: CrossAxisAlignment.center,
                  children: [
                    AnimatedContainer(
                      duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
                      curve: DlBitsMotion.easeOut,
                      width: iconSize,
                      height: iconSize,
                      decoration: BoxDecoration(
                        color: accent.withValues(alpha: 0.14),
                        borderRadius: BorderRadius.circular(dense ? DlBitsRadii.tile : DlBitsRadii.badge),
                        border: Border.all(
                          color: accent.withValues(alpha: 0.25),
                          width: 1,
                        ),
                      ),
                      child: AnimatedStateSwitch(
                        duration: DlBitsMotion.fast,
                        child: Icon(
                          statusIcon(item.status),
                          key: ValueKey<String>(item.status),
                          size: dense ? 20 : 22,
                          color: accent,
                        ),
                      ),
                    ),
                    SizedBox(width: dense ? 10 : 12),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            item.displayTitle,
                            maxLines: dense ? 1 : 2,
                            overflow: TextOverflow.ellipsis,
                            style: text.titleSmall?.copyWith(
                              height: 1.24,
                              fontWeight: FontWeight.w600,
                            ),
                          ),
                          const SizedBox(height: 5),
                          Wrap(
                            spacing: 6,
                            runSpacing: 4,
                            crossAxisAlignment: WrapCrossAlignment.center,
                            children: [
                              StatusChip(status: item.status),
                              if (item.engine.isNotEmpty) EngineTag(engine: item.engine),
                              for (final meta in extraMeta) MetaTag(text: meta),
                            ],
                          ),
                        ],
                      ),
                    ),
                    if (ctrl != null) ...[
                      const SizedBox(width: 4),
                      SizedBox(
                        width: 40,
                        height: 40,
                        child: Center(
                          child: AnimatedStateSwitch(
                            duration: DlBitsMotion.fast,
                            child: primaryAction != null
                                ? KeyedSubtree(
                                    key: ValueKey<String>('action_${item.status}'),
                                    child: primaryAction,
                                  )
                                : const SizedBox.shrink(key: ValueKey<String>('action_none')),
                          ),
                        ),
                      ),
                    ],
                  ],
                ),
                SizedBox(height: dense ? 8 : 10),
                Row(
                  crossAxisAlignment: CrossAxisAlignment.center,
                  children: [
                    Expanded(
                      child: DownloadProgressBar(
                        progress: item.progress,
                        status: item.status,
                        height: dense ? 6 : 8,
                      ),
                    ),
                    const SizedBox(width: 10),
                    SizedBox(
                      width: 38,
                      child: Visibility(
                        visible: showPercent,
                        maintainSize: true,
                        maintainAnimation: true,
                        maintainState: true,
                        child: Text(
                          '$pct%',
                          textAlign: TextAlign.right,
                          style: text.labelMedium?.copyWith(
                            color: item.isActive ? accent : scheme.onSurface,
                            fontWeight: FontWeight.w700,
                            fontFeatures: tabular,
                          ),
                        ),
                      ),
                    ),
                  ],
                ),
                SizedBox(height: dense ? 5 : 6),
                ConstrainedBox(
                  constraints: const BoxConstraints(minHeight: 18),
                  child: Row(
                    mainAxisAlignment: MainAxisAlignment.spaceBetween,
                    crossAxisAlignment: CrossAxisAlignment.center,
                    children: [
                      Flexible(
                        child: Text(
                          sizeText,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          textAlign: TextAlign.left,
                          style: text.bodySmall?.copyWith(
                            color: scheme.onSurfaceVariant,
                            fontWeight: FontWeight.w600,
                            fontFeatures: tabular,
                          ),
                        ),
                      ),
                      if (transferParts.isNotEmpty) ...[
                        const SizedBox(width: 10),
                        Flexible(
                          child: Text(
                            transferParts.join(' · '),
                            maxLines: 1,
                            overflow: TextOverflow.ellipsis,
                            textAlign: TextAlign.right,
                            style: text.labelMedium?.copyWith(
                              color: item.isActive ? accent : scheme.onSurfaceVariant,
                              fontWeight: FontWeight.w600,
                              fontFeatures: tabular,
                            ),
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
                MergeProgressBanner(
                  visible: item.isMerging,
                  progress: item.mergeProgress,
                ),
                AnimatedReveal(
                  visible: item.errorMessage.isNotEmpty,
                  duration: DlBitsMotion.fast,
                  child: Container(
                    width: double.infinity,
                    margin: const EdgeInsets.only(top: 10),
                    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 7),
                    decoration: BoxDecoration(
                      color: scheme.errorContainer.withValues(alpha: 0.65),
                      borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                    ),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Padding(
                          padding: const EdgeInsets.only(top: 1),
                          child: Icon(Icons.error_outline_rounded, size: 14, color: scheme.onErrorContainer),
                        ),
                        const SizedBox(width: 6),
                        Expanded(
                          child: Text(
                            item.errorMessage,
                            maxLines: 2,
                            overflow: TextOverflow.ellipsis,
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
              ],
            ),
          ),
        ),
      ),
    ),
    );
  }
}

