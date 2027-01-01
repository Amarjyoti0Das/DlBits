import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../common/motion.dart';
import '../status/badges.dart';
import '../status/progress_widgets.dart';
import 'download_card_actions.dart';
import 'subfile_indicator.dart';

class DenseDownloadRow extends StatefulWidget {
  const DenseDownloadRow({
    super.key,
    required this.item,
    required this.selected,
    required this.onTap,
    this.onTapSubfiles,
    required this.controller,
    required this.accent,
  });

  final DownloadItem item;
  final bool selected;
  final VoidCallback onTap;
  final VoidCallback? onTapSubfiles;
  final DlBitsController? controller;
  final Color accent;

  @override
  State<DenseDownloadRow> createState() => _DenseDownloadRowState();
}

class _DenseDownloadRowState extends State<DenseDownloadRow> {
  bool _hovered = false;
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final item = widget.item;
    final ctrl = widget.controller;
    final accent = widget.accent;
    final selected = widget.selected;
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    final primaryAction = buildDownloadCardPrimaryAction(ctrl, item);
    final pct = clampProgress(item.progress).toStringAsFixed(0);
    final sizeText = item.totalBytes > 0
        ? '${formatBytes(item.completedBytes)} / ${formatBytes(item.totalBytes)}'
        : (item.completedBytes == 0 && (item.status == JobStatus.probing || item.status == JobStatus.queued)
            ? '--'
            : formatBytes(item.completedBytes));
    final speedText = item.downloadSpeed > 0 ? '\u2193 ${formatSpeed(item.downloadSpeed)}' : '';
    final uploadText = item.uploadSpeed > 0 ? '\u2191 ${formatSpeed(item.uploadSpeed)}' : '';
    final etaNanos = item.effectiveEtaNanos;
    final etaText = etaNanos > 0 ? 'ETA ${formatEta(etaNanos)}' : '';
    final metricParts = <String>[
      sizeText,
      if (speedText.isNotEmpty) speedText,
      if (uploadText.isNotEmpty) uploadText,
      if (etaText.isNotEmpty) etaText,
    ];
    final showPercent = !(item.status == JobStatus.probing && item.progress <= 0 && item.completedBytes == 0);
    final emphasized = selected || _focused;
    final bg = selected
        ? scheme.primaryContainer.withValues(alpha: 0.32)
        : (_focused
            ? scheme.surfaceContainerHigh
            : (_hovered ? scheme.onSurface.withValues(alpha: 0.04) : Colors.transparent));
    final leftColor = selected
        ? scheme.primary
        : (_focused
            ? scheme.primary.withValues(alpha: 0.65)
            : Colors.transparent);
    final titleColor = (emphasized || _hovered || item.isActive)
        ? scheme.onSurface
        : scheme.onSurface.withValues(alpha: 0.86);

    return MouseRegion(
      onEnter: (_) => setState(() => _hovered = true),
      onExit: (_) => setState(() => _hovered = false),
      child: InkWell(
        hoverColor: Colors.transparent,
        focusColor: scheme.primary.withValues(alpha: 0.06),
        onFocusChange: (hasFocus) {
          if (_focused != hasFocus) {
            setState(() => _focused = hasFocus);
          }
        },
        onTap: widget.onTap,
        onSecondaryTap: ctrl != null
            ? () => showDownloadCardActions(context, ctrl, item, widget.onTap)
            : null,
        child: AnimatedContainer(
          duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
          curve: DlBitsMotion.easeOut,
          padding: const EdgeInsets.symmetric(
            horizontal: DlBitsSpacing.lg,
            vertical: DlBitsSpacing.sm,
          ),
          decoration: BoxDecoration(
            color: bg,
            border: Border(
              left: BorderSide(
                color: leftColor,
                width: 2,
              ),
              bottom: BorderSide(
                color: semantics.subtleBorder.withValues(alpha: 0.35),
                width: 1,
              ),
            ),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              Row(
                crossAxisAlignment: CrossAxisAlignment.center,
                children: [
                  if (ctrl != null) ...[
                    SizedBox(
                      width: 22,
                      height: 22,
                      child: AnimatedOpacity(
                        duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
                        opacity: (_hovered || emphasized || ctrl.selectedIds.isNotEmpty) ? 1.0 : 0.0,
                        child: Checkbox(
                          value: ctrl.selectedIds.contains(item.id),
                          visualDensity: VisualDensity.compact,
                          materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
                          onChanged: (_) => ctrl.toggleSelect(item.id),
                        ),
                      ),
                    ),
                    const SizedBox(width: DlBitsSpacing.xs),
                  ],
                  Icon(
                    statusIcon(item.status),
                    size: DlBitsIconSizes.sm,
                    color: accent,
                  ),
                  const SizedBox(width: DlBitsSpacing.sm),
                  Expanded(
                    child: Text(
                      item.displayTitle,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: text.bodyMedium?.copyWith(
                        fontWeight: emphasized ? FontWeight.w600 : FontWeight.w500,
                        color: titleColor,
                      ),
                    ),
                  ),
                  if (item.subfiles.length > 1) ...[
                    const SizedBox(width: DlBitsSpacing.sm),
                    SubfileIndicatorPill(
                      subfiles: item.subfiles,
                      onTap: widget.onTapSubfiles,
                    ),
                  ],
                  if (item.engine.isNotEmpty) ...[
                    const SizedBox(width: DlBitsSpacing.sm),
                    EngineTag(engine: item.engine),
                  ],
                  const SizedBox(width: DlBitsSpacing.sm),
                  StatusChip(status: item.status),
                  if (ctrl != null) ...[
                    const SizedBox(width: DlBitsSpacing.xs),
                    SizedBox(
                      width: DlBitsBreakpoints.tableActionSlotWidth,
                      height: 26,
                      child: AnimatedOpacity(
                        duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
                        opacity: (_hovered || emphasized || item.isActive || item.isFailed) ? 1.0 : 0.0,
                        child: primaryAction ??
                            IconButton(
                              tooltip: 'More actions',
                              visualDensity: VisualDensity.compact,
                              padding: EdgeInsets.zero,
                              icon: const Icon(Icons.more_horiz_rounded, size: DlBitsIconSizes.md),
                              onPressed: () =>
                                  showDownloadCardActions(context, ctrl, item, widget.onTap),
                            ),
                      ),
                    ),
                  ],
                ],
              ),
              const SizedBox(height: DlBitsSpacing.xs),
              Row(
                crossAxisAlignment: CrossAxisAlignment.center,
                children: [
                  const SizedBox(width: DlBitsIconSizes.sm + DlBitsSpacing.sm),
                  Expanded(
                    child: DownloadProgressBar(
                      key: ValueKey<String>('${item.id}:${item.playlistIndex}'),
                      progress: item.progress,
                      status: item.status,
                      height: 3,
                    ),
                  ),
                  const SizedBox(width: DlBitsSpacing.md),
                  SizedBox(
                    width: DlBitsBreakpoints.tablePercentWidth,
                    child: Text(
                      showPercent ? '$pct%' : '',
                      textAlign: TextAlign.right,
                      maxLines: 1,
                      softWrap: false,
                      style: DlBitsTextStyles.monoMetric(
                        item.isActive ? accent : scheme.onSurfaceVariant,
                      ),
                    ),
                  ),
                  const SizedBox(width: DlBitsSpacing.md),
                  ConstrainedBox(
                    constraints: const BoxConstraints(
                      minWidth: DlBitsBreakpoints.tableMetricsMinWidth,
                      maxWidth: DlBitsBreakpoints.tableMetricsMaxWidth,
                    ),
                    child: Text(
                      metricParts.join(' \u00b7 '),
                      textAlign: TextAlign.right,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: DlBitsTextStyles.monoMetricSubtle(
                        item.isActive ? accent : scheme.onSurfaceVariant,
                      ),
                    ),
                  ),
                ],
              ),
              MergeProgressBanner(
                visible: item.isMerging,
                progress: item.mergeProgress,
              ),
              if (item.errorMessage.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(
                    top: DlBitsSpacing.xs,
                    left: DlBitsIconSizes.sm + DlBitsSpacing.sm,
                  ),
                  child: Text(
                    item.errorMessage,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: DlBitsTextStyles.subtitleCompact(
                      text.bodySmall,
                      semantics.danger,
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }
}
