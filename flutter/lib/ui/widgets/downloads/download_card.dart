import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../common/inline_error_banner.dart';
import '../common/motion.dart';
import '../status/badges.dart';
import '../status/progress_widgets.dart';
import 'download_card_actions.dart';
import 'download_card_header.dart';
import 'download_dense_row.dart';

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

class DownloadCard extends StatefulWidget {
  const DownloadCard({
    super.key,
    required this.item,
    required this.selected,
    required this.onTap,
    this.onTapSubfiles,
    this.controller,
    this.dense = false,
  });

  final DownloadItem item;
  final bool selected;
  final VoidCallback onTap;
  final VoidCallback? onTapSubfiles;
  final DlBitsController? controller;
  final bool dense;

  @override
  State<DownloadCard> createState() => _DownloadCardState();
}

class _DownloadCardState extends State<DownloadCard> {
  bool _hovered = false;
  bool _focused = false;

  @override
  Widget build(BuildContext context) {
    final item = widget.item;
    final selected = widget.selected;
    final onTap = widget.onTap;
    final dense = widget.dense;
    final ctrl = widget.controller;
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final accent = statusColor(item.status, scheme, semantics);
    if (dense) {
      return RepaintBoundary(
        child: DenseDownloadRow(
          item: item,
          selected: selected,
          onTap: onTap,
          onTapSubfiles: widget.onTapSubfiles,
          controller: ctrl,
          accent: accent,
        ),
      );
    }

    final radius = BorderRadius.circular(DlBitsRadii.card);
    const pad = EdgeInsets.fromLTRB(
      DlBitsSpacing.md + 3,
      DlBitsSpacing.sm + DlBitsSpacing.xxs,
      DlBitsSpacing.md,
      DlBitsSpacing.sm + DlBitsSpacing.xxs,
    );
    const margin = EdgeInsets.symmetric(
      horizontal: DlBitsSpacing.md,
      vertical: DlBitsSpacing.xs,
    );
    final emphasized = selected || _focused;
    final bgColor = selected
        ? scheme.primaryContainer.withValues(alpha: 0.34)
        : (_focused || _hovered
            ? scheme.surfaceContainerHigh
            : scheme.surfaceContainerLow);
    final borderColor = selected
        ? scheme.primary.withValues(alpha: 0.72)
        : (_focused
            ? scheme.primary.withValues(alpha: 0.65)
            : (_hovered
                ? scheme.outline.withValues(alpha: 0.45)
                : semantics.subtleBorder));
    final barColor = selected
        ? scheme.primary
        : (_focused
            ? scheme.primary.withValues(alpha: 0.78)
            : accent.withValues(alpha: item.isActive ? 0.80 : (_hovered ? 0.55 : 0.30)));

    return RepaintBoundary(
      child: MouseRegion(
        onEnter: (_) => setState(() => _hovered = true),
        onExit: (_) => setState(() => _hovered = false),
        child: AnimatedContainer(
          duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
          curve: DlBitsMotion.easeOut,
          margin: margin,
          decoration: BoxDecoration(
            color: bgColor,
            borderRadius: radius,
            border: Border.all(
              color: borderColor,
              width: 1,
            ),
          ),
          clipBehavior: Clip.antiAlias,
          child: Material(
            type: MaterialType.transparency,
            child: InkWell(
              borderRadius: radius,
              hoverColor: Colors.transparent,
              focusColor: scheme.primary.withValues(alpha: 0.06),
              onFocusChange: (hasFocus) {
                if (_focused != hasFocus) {
                  setState(() => _focused = hasFocus);
                }
              },
              onTap: onTap,
              onLongPress: ctrl != null ? () => showDownloadCardActions(context, ctrl, item, onTap) : null,
              onSecondaryTap: ctrl != null ? () => showDownloadCardActions(context, ctrl, item, onTap) : null,
              child: Stack(
                children: [
                  Positioned(
                    left: 0,
                    top: 0,
                    bottom: 0,
                    width: 3,
                    child: AnimatedContainer(
                      duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
                      curve: DlBitsMotion.easeOut,
                      color: barColor,
                    ),
                  ),
                  AnimatedOpacity(
                    duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
                    curve: DlBitsMotion.easeOut,
                    opacity: (emphasized || _hovered || item.isActive) ? 1.0 : 0.90,
                    child: Padding(
                      padding: pad,
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          DownloadCardHeader(
                            item: item,
                            controller: ctrl,
                            accent: accent,
                            dense: dense,
                            onTapSubfiles: widget.onTapSubfiles,
                          ),
                          const SizedBox(height: DlBitsSpacing.sm),
                          _DownloadCardProgress(
                            item: item,
                            accent: accent,
                            dense: dense,
                          ),
                          MergeProgressBanner(
                            visible: item.isMerging,
                            progress: item.mergeProgress,
                          ),
                          _DownloadErrorBanner(message: item.errorMessage),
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

class _DownloadErrorBanner extends StatelessWidget {
  const _DownloadErrorBanner({required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return InlineErrorBanner(
      message: message,
      margin: const EdgeInsets.only(top: DlBitsSpacing.sm),
      padding: const EdgeInsets.symmetric(
        horizontal: DlBitsSpacing.sm,
        vertical: DlBitsSpacing.xs,
      ),
      maxLines: 2,
      backgroundAlpha: 0.65,
      borderAlpha: 0.25,
    );
  }
}

class _DownloadCardProgress extends StatelessWidget {
  const _DownloadCardProgress({
    required this.item,
    required this.accent,
    required this.dense,
  });

  final DownloadItem item;
  final Color accent;
  final bool dense;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final speedText = item.downloadSpeed > 0 ? '\u2193 ${formatSpeed(item.downloadSpeed)}' : '';
    final uploadText = item.uploadSpeed > 0 ? '\u2191 ${formatSpeed(item.uploadSpeed)}' : '';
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
    final showPercent = !(item.status == JobStatus.probing && item.progress <= 0 && item.completedBytes == 0);
    const tabular = [FontFeature.tabularFigures()];

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        DownloadProgressRow(
          barKey: ValueKey<String>('${item.id}:${item.playlistIndex}'),
          progress: item.progress,
          status: item.status,
          showPercent: showPercent,
          percentColor: item.isActive ? accent : scheme.onSurface,
        ),
        const SizedBox(height: DlBitsSpacing.xs),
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
                const SizedBox(width: DlBitsSpacing.sm),
                Flexible(
                  child: Text(
                    transferParts.join(' \u00b7 '),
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
      ],
    );
  }
}
