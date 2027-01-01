import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../theme/theme.dart';
import '../status/badges.dart';
import 'subfile_indicator.dart';

class InspectorSubfilesSection extends StatelessWidget {
  const InspectorSubfilesSection({super.key, required this.item});

  final DownloadItem item;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    const tabular = [FontFeature.tabularFigures()];
    final doneCount = item.subfiles.where((sf) => sf.status == JobStatus.completed).length;
    final totalCount = item.subfiles.length;
    final allDone = doneCount == totalCount && totalCount > 0;
    final summary = formatSubfileSummary(item.subfiles);

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(DlBitsSpacing.md),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(DlBitsRadii.panel),
        border: Border.all(color: semantics.subtleBorder, width: 1),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Icon(
                Icons.layers_outlined,
                size: DlBitsIconSizes.sm,
                color: allDone ? semantics.success : scheme.primary,
              ),
              const SizedBox(width: DlBitsSpacing.xs + 2),
              Expanded(
                child: Text(
                  summary,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: text.labelLarge?.copyWith(
                    fontWeight: FontWeight.w600,
                    fontFeatures: tabular,
                  ),
                ),
              ),
              const SizedBox(width: DlBitsSpacing.sm),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                decoration: BoxDecoration(
                  color: allDone
                      ? semantics.success.withValues(alpha: 0.16)
                      : scheme.surfaceContainerHighest,
                  borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                ),
                child: Text(
                  '$doneCount/$totalCount done',
                  style: text.labelSmall?.copyWith(
                    color: allDone ? semantics.success : scheme.onSurfaceVariant,
                    fontWeight: FontWeight.w600,
                    fontFeatures: tabular,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: DlBitsSpacing.sm),
          Divider(height: 1, color: semantics.subtleBorder),
          const SizedBox(height: DlBitsSpacing.sm),
          for (var i = 0; i < item.subfiles.length; i++) ...[
            if (i > 0)
              Padding(
                padding: const EdgeInsets.symmetric(
                  vertical: DlBitsSpacing.xs + DlBitsSpacing.xxs,
                ),
                child: Divider(height: 1, color: semantics.subtleBorder),
              ),
            _InspectorSubfileRow(
              subfile: item.subfiles[i],
              scheme: scheme,
              semantics: semantics,
              text: text,
            ),
          ],
        ],
      ),
    );
  }
}

class _InspectorSubfileRow extends StatelessWidget {
  const _InspectorSubfileRow({
    required this.subfile,
    required this.scheme,
    required this.semantics,
    required this.text,
  });

  final SubfileItem subfile;
  final ColorScheme scheme;
  final DlBitsSemanticColors semantics;
  final TextTheme text;

  @override
  Widget build(BuildContext context) {
    const tabular = [FontFeature.tabularFigures()];
    final color = statusColor(subfile.status, scheme, semantics);
    final pct = clampProgress(subfile.progress);
    final meta = <String>[
      if (subfile.totalBytes > 0)
        '${formatBytes(subfile.completedBytes)} / ${formatBytes(subfile.totalBytes)}'
      else if (subfile.completedBytes > 0)
        formatBytes(subfile.completedBytes),
      if (subfile.status == JobStatus.active && subfile.downloadSpeed > 0)
        '\u2193 ${formatSpeed(subfile.downloadSpeed)}',
      if (subfile.status == JobStatus.active && subfile.etaNanos > 0)
        'ETA ${formatEta(subfile.etaNanos)}',
    ];
    final kind = subfile.kind.trim();

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Icon(
              statusIcon(subfile.status),
              size: DlBitsIconSizes.xs,
              color: color,
            ),
            const SizedBox(width: DlBitsSpacing.xs + DlBitsSpacing.xxs),
            Expanded(
              child: Text(
                subfile.title,
                style: text.bodySmall?.copyWith(
                  color: scheme.onSurface,
                  fontWeight: FontWeight.w500,
                ),
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
              ),
            ),
            if (kind.isNotEmpty) ...[
              const SizedBox(width: DlBitsSpacing.xs),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1),
                decoration: BoxDecoration(
                  color: scheme.surfaceContainerHighest,
                  borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                ),
                child: Text(
                  kind,
                  style: DlBitsTextStyles.metaTag(scheme.onSurfaceVariant),
                ),
              ),
            ],
            const SizedBox(width: DlBitsSpacing.sm),
            SizedBox(
              width: 38,
              child: Text(
                '${pct.toStringAsFixed(0)}%',
                textAlign: TextAlign.right,
                maxLines: 1,
                softWrap: false,
                style: text.labelSmall?.copyWith(
                  color: subfile.status == JobStatus.active
                      ? color
                      : scheme.onSurfaceVariant,
                  fontWeight: FontWeight.w600,
                  fontFeatures: tabular,
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: DlBitsSpacing.xs),
        ClipRRect(
          borderRadius: BorderRadius.circular(DlBitsRadii.pill),
          child: LinearProgressIndicator(
            value: pct / 100.0,
            minHeight: 3,
            color: color,
            backgroundColor: semantics.progressTrack,
          ),
        ),
        if (meta.isNotEmpty)
          Padding(
            padding: const EdgeInsets.only(top: DlBitsSpacing.xxs + 1),
            child: Text(
              meta.join(' \u00b7 '),
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: text.labelSmall?.copyWith(
                color: scheme.onSurfaceVariant,
                fontFeatures: tabular,
              ),
            ),
          ),
      ],
    );
  }
}
