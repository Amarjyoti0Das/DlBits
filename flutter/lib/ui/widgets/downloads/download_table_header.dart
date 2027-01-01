import 'package:flutter/material.dart';

import '../../../state/download_list_filter.dart';
import '../../../theme/theme.dart';

class DownloadTableHeader extends StatelessWidget {
  const DownloadTableHeader({
    super.key,
    required this.sortField,
    required this.descending,
    required this.onSelectSort,
  });

  final DownloadSortField sortField;
  final bool descending;
  final ValueChanged<DownloadSortField> onSelectSort;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final labelStyle = Theme.of(context).textTheme.labelSmall?.copyWith(
          color: scheme.onSurfaceVariant,
          fontWeight: FontWeight.w600,
          letterSpacing: 0.4,
        );

    return Container(
      height: DlBitsBreakpoints.tableHeaderHeight,
      padding: const EdgeInsets.symmetric(horizontal: DlBitsSpacing.lg),
      decoration: BoxDecoration(
        border: Border(
          bottom: BorderSide(
            color: semantics.subtleBorder.withValues(alpha: 0.7),
            width: 1,
          ),
        ),
      ),
      child: Row(
        children: [
          const SizedBox(width: 22 + DlBitsSpacing.xs + DlBitsIconSizes.sm + DlBitsSpacing.sm),
          Expanded(
            child: _SortableHeaderCell(
              label: 'TITLE',
              field: DownloadSortField.title,
              activeField: sortField,
              descending: descending,
              onTap: () => onSelectSort(DownloadSortField.title),
            ),
          ),
          const SizedBox(width: DlBitsSpacing.sm),
          SizedBox(
            width: 56,
            child: Text('ENGINE', textAlign: TextAlign.right, style: labelStyle),
          ),
          const SizedBox(width: DlBitsSpacing.md),
          SizedBox(
            width: DlBitsBreakpoints.tablePercentWidth,
            child: _SortableHeaderCell(
              label: 'PCT',
              field: DownloadSortField.progress,
              activeField: sortField,
              descending: descending,
              alignRight: true,
              onTap: () => onSelectSort(DownloadSortField.progress),
            ),
          ),
          const SizedBox(width: DlBitsSpacing.md),
          SizedBox(
            width: DlBitsBreakpoints.tableMetricsMinWidth,
            child: _SortableHeaderCell(
              label: 'SIZE / SPEED',
              field: DownloadSortField.speed,
              activeField: sortField,
              descending: descending,
              alignRight: true,
              onTap: () => onSelectSort(DownloadSortField.speed),
            ),
          ),
          const SizedBox(width: DlBitsSpacing.xs + DlBitsBreakpoints.tableActionSlotWidth),
        ],
      ),
    );
  }
}

class _SortableHeaderCell extends StatelessWidget {
  const _SortableHeaderCell({
    required this.label,
    required this.field,
    required this.activeField,
    required this.descending,
    required this.onTap,
    this.alignRight = false,
  });

  final String label;
  final DownloadSortField field;
  final DownloadSortField activeField;
  final bool descending;
  final VoidCallback onTap;
  final bool alignRight;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final active = field == activeField;
    final color = active ? scheme.primary : scheme.onSurfaceVariant;
    final content = Row(
      mainAxisSize: MainAxisSize.min,
      mainAxisAlignment: alignRight ? MainAxisAlignment.end : MainAxisAlignment.start,
      children: [
        Flexible(
          child: Text(
            label,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.labelSmall?.copyWith(
                  color: color,
                  fontWeight: active ? FontWeight.w700 : FontWeight.w600,
                  letterSpacing: 0.4,
                ),
          ),
        ),
        if (active) ...[
          const SizedBox(width: 2),
          Icon(
            descending ? Icons.arrow_downward_rounded : Icons.arrow_upward_rounded,
            size: 12,
            color: color,
          ),
        ],
      ],
    );
    return InkWell(
      borderRadius: BorderRadius.circular(DlBitsRadii.badge),
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 2),
        child: alignRight
            ? Align(alignment: Alignment.centerRight, child: content)
            : Align(alignment: Alignment.centerLeft, child: content),
      ),
    );
  }
}
