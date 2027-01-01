import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../theme/theme.dart';

String formatSubfileSummary(List<SubfileItem> subfiles) {
  final total = subfiles.length;
  final allStreams = subfiles.every(
    (sf) => sf.kind == 'video' || sf.kind == 'audio' || sf.kind == 'subtitle',
  );
  final noun = allStreams ? 'streams' : 'files';
  final doneCount = subfiles.where((sf) => sf.status == JobStatus.completed).length;
  if (doneCount > 0 && doneCount < total) {
    return '$doneCount/$total $noun';
  }
  return '$total $noun';
}

class SubfileIndicatorPill extends StatelessWidget {
  const SubfileIndicatorPill({
    super.key,
    required this.subfiles,
    this.onTap,
  });

  final List<SubfileItem> subfiles;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    if (subfiles.length <= 1) {
      return const SizedBox.shrink();
    }
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final allDone = subfiles.every((sf) => sf.status == JobStatus.completed);
    final fg = allDone ? semantics.success : scheme.onSurfaceVariant;
    final bg = allDone
        ? semantics.success.withValues(alpha: 0.14)
        : scheme.surfaceContainerHighest.withValues(alpha: 0.78);
    final borderColor = allDone
        ? semantics.success.withValues(alpha: 0.28)
        : semantics.subtleBorder;
    final label = formatSubfileSummary(subfiles);
    final pill = Container(
      padding: const EdgeInsets.symmetric(
        horizontal: DlBitsSpacing.xs + 3,
        vertical: 3,
      ),
      decoration: BoxDecoration(
        color: bg,
        borderRadius: BorderRadius.circular(DlBitsRadii.badge),
        border: Border.all(color: borderColor, width: 1),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(
            Icons.layers_outlined,
            size: DlBitsIconSizes.xs,
            color: fg,
          ),
          const SizedBox(width: DlBitsSpacing.xs),
          Text(
            label,
            maxLines: 1,
            softWrap: false,
            style: DlBitsTextStyles.metaTag(fg).copyWith(
              fontWeight: FontWeight.w600,
              fontFeatures: const [FontFeature.tabularFigures()],
            ),
          ),
        ],
      ),
    );
    if (onTap == null) {
      return pill;
    }
    return Material(
      type: MaterialType.transparency,
      child: InkWell(
        borderRadius: BorderRadius.circular(DlBitsRadii.badge),
        onTap: onTap,
        child: Tooltip(
          message: 'View $label',
          child: pill,
        ),
      ),
    );
  }
}
