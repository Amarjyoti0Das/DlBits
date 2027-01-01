import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../core/protocol_gen.dart';
import '../../../theme/theme.dart';
import '../common/motion.dart';
import '../status/badges.dart';
import '../status/status_widgets.dart';

class InspectorMetadataSection extends StatelessWidget {
  const InspectorMetadataSection({
    super.key,
    required this.item,
    required this.haptic,
  });

  final DownloadItem item;
  final bool haptic;

  List<String> _mediaTags() {
    if (item.engine != EngineName.ytDlp) {
      return const <String>[];
    }
    final m = item.media;
    return <String>[
      if (m.preset.trim().isNotEmpty) 'Preset: ${m.preset.trim()}',
      if (m.formatId.trim().isNotEmpty) 'Format: ${m.formatId.trim()}',
      if (m.playlist) 'Playlist',
      if (m.audioFormat.trim().isNotEmpty) 'Audio: ${m.audioFormat.trim()}',
      if (m.subtitles) DlBitsLabels.subtitles,
      if (m.useAria2Downloader) 'aria2c',
    ];
  }

  Widget _infoRow(
    BuildContext context, {
    required IconData icon,
    required String label,
    required String value,
    required String copyTooltip,
    required String copyToast,
    bool selectable = false,
    bool monospace = false,
  }) {
    return CopyableInfoRow(
      icon: icon,
      label: label,
      value: value,
      copyTooltip: copyTooltip,
      selectable: selectable,
      monospace: monospace,
      haptic: haptic,
      onCopied: () {
        if (context.mounted) {
          showAppToast(context, copyToast);
        }
      },
    );
  }

  Widget _kvRow(
    BuildContext context, {
    required IconData icon,
    required String label,
    required String value,
    bool monospace = false,
  }) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: const EdgeInsets.only(top: 2),
          child: Icon(icon, size: 15, color: scheme.onSurfaceVariant),
        ),
        const SizedBox(width: DlBitsSpacing.sm),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                label,
                style: text.labelSmall?.copyWith(
                  color: scheme.onSurfaceVariant,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: 1),
              Text(
                value,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
                style: text.bodySmall?.copyWith(
                  color: scheme.onSurface,
                  fontFamily: monospace ? 'monospace' : null,
                  fontFamilyFallback: monospace ? DlBitsTextStyles.monoFallback : null,
                  fontFeatures: const [FontFeature.tabularFigures()],
                ),
              ),
            ],
          ),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    final mediaTags = _mediaTags();
    final formatVal = item.format.trim();
    final sourceKindVal = item.sourceKind.trim();
    final externalIdVal = item.externalId.trim();
    final addedAt = item.addedAt;
    final updatedAt = item.updatedAt;
    final hasDuration = addedAt != null && updatedAt != null && updatedAt.isAfter(addedAt);
    final durationText = hasDuration ? formatDuration(updatedAt.difference(addedAt)) : '';

    final rows = <Widget>[
      _infoRow(
        context,
        icon: Icons.link_rounded,
        label: DlBitsLabels.source,
        value: item.source,
        copyTooltip: 'Copy URL',
        copyToast: 'Source copied to clipboard',
        selectable: true,
      ),
      _infoRow(
        context,
        icon: Icons.folder_outlined,
        label: DlBitsLabels.saveTo,
        value: item.dir,
        copyTooltip: 'Copy folder path',
        copyToast: 'Folder path copied to clipboard',
      ),
      if (formatVal.isNotEmpty)
        _kvRow(
          context,
          icon: Icons.tune_rounded,
          label: 'Format',
          value: formatVal,
        ),
      if (sourceKindVal.isNotEmpty)
        _kvRow(
          context,
          icon: Icons.category_outlined,
          label: 'Source kind',
          value: sourceKindVal,
        ),
      if (externalIdVal.isNotEmpty)
        _infoRow(
          context,
          icon: Icons.fingerprint_rounded,
          label: 'External ID',
          value: externalIdVal,
          copyTooltip: 'Copy External ID',
          copyToast: 'External ID copied to clipboard',
          monospace: true,
        ),
      if (addedAt != null)
        _kvRow(
          context,
          icon: Icons.schedule_rounded,
          label: 'Added',
          value: formatTimestamp(addedAt),
        ),
      if (updatedAt != null)
        _kvRow(
          context,
          icon: Icons.update_rounded,
          label: 'Updated',
          value: formatTimestamp(updatedAt),
        ),
      if (durationText.isNotEmpty && durationText != '--')
        _kvRow(
          context,
          icon: Icons.timer_outlined,
          label: 'Duration',
          value: durationText,
        ),
    ];

    return Container(
      width: double.infinity,
      padding: const EdgeInsets.symmetric(
        horizontal: DlBitsSpacing.md,
        vertical: DlBitsSpacing.sm + 2,
      ),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(DlBitsRadii.panel),
        border: Border.all(color: semantics.subtleBorder, width: 1),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          for (var i = 0; i < rows.length; i++) ...[
            if (i > 0)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: DlBitsSpacing.sm),
                child: Divider(height: 1, color: semantics.subtleBorder),
              ),
            rows[i],
          ],
          if (mediaTags.isNotEmpty) ...[
            Padding(
              padding: const EdgeInsets.symmetric(vertical: DlBitsSpacing.sm),
              child: Divider(height: 1, color: semantics.subtleBorder),
            ),
            Text(
              'Media',
              style: text.labelSmall?.copyWith(
                color: scheme.onSurfaceVariant,
                fontWeight: FontWeight.w600,
              ),
            ),
            const SizedBox(height: DlBitsSpacing.xs),
            Wrap(
              spacing: DlBitsSpacing.xs,
              runSpacing: DlBitsSpacing.xs,
              children: [
                for (final tag in mediaTags) MetaTag(text: tag),
              ],
            ),
          ],
        ],
      ),
    );
  }
}
