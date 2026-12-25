import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../common/motion.dart';

const List<(int, String, String, IconData)> dashboardTabs = <(int, String, String, IconData)>[
  (0, 'All Tasks', 'All', Icons.list_rounded),
  (1, 'Running', 'Run', Icons.downloading_rounded),
  (2, 'Pending', 'Pend', Icons.schedule_rounded),
  (3, 'Completed', 'Done', Icons.check_circle_outline_rounded),
  (4, 'Failed', 'Fail', Icons.error_outline_rounded),
];

class CopyableInfoRow extends StatelessWidget {
  const CopyableInfoRow({
    super.key,
    required this.icon,
    required this.value,
    required this.copyTooltip,
    required this.onCopied,
    this.label,
    this.selectable = false,
    this.monospace = false,
    this.haptic = false,
  });

  final IconData icon;
  final String? label;
  final String value;
  final String copyTooltip;
  final VoidCallback onCopied;
  final bool selectable;
  final bool monospace;
  final bool haptic;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final valueStyle = text.bodySmall?.copyWith(
      color: label != null ? scheme.onSurface : scheme.onSurfaceVariant,
      fontFamily: monospace ? 'monospace' : null,
    );
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: const EdgeInsets.only(top: 2),
          child: Icon(icon, size: 15, color: scheme.onSurfaceVariant),
        ),
        const SizedBox(width: 8),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (label != null) ...[
                Text(
                  label!,
                  style: text.labelSmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                const SizedBox(height: 1),
              ],
              if (selectable)
                SelectableText(value, style: valueStyle, maxLines: 2)
              else
                Text(value, style: valueStyle, maxLines: 2, overflow: TextOverflow.ellipsis),
            ],
          ),
        ),
        if (value.isNotEmpty)
          IconButton(
            tooltip: copyTooltip,
            visualDensity: VisualDensity.compact,
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(minWidth: 28, minHeight: 28),
            icon: Icon(Icons.content_copy_rounded, size: 15, color: scheme.onSurfaceVariant),
            onPressed: () async {
              if (haptic) {
                HapticFeedback.selectionClick();
              }
              await Clipboard.setData(ClipboardData(text: value));
              if (!context.mounted) {
                return;
              }
              onCopied();
            },
          ),
      ],
    );
  }
}

int tabBadgeCount(int tab, GlobalStats? stats) {
  if (stats == null) return 0;
  switch (tab) {
    case 1:
      return stats.activeCount;
    case 2:
      return stats.queuedCount;
    case 3:
      return stats.completedCount;
    case 4:
      return stats.failedCount;
    default:
      return 0;
  }
}

class FilterChipStrip extends StatelessWidget {
  const FilterChipStrip({
    super.key,
    required this.selectedTab,
    required this.onSelected,
    this.stats,
  });

  final int selectedTab;
  final ValueChanged<int> onSelected;
  final GlobalStats? stats;

  @override
  Widget build(BuildContext context) {
    final s = stats;
    final scheme = Theme.of(context).colorScheme;
    return SizedBox(
      height: 50,
      child: ListView.separated(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
        itemCount: dashboardTabs.length,
        separatorBuilder: (_, __) => const SizedBox(width: 8),
        itemBuilder: (context, index) {
          final (tab, label, _, _) = dashboardTabs[index];
          final count = tabBadgeCount(tab, s);
          final selected = selectedTab == tab;
          final text = count > 0 ? '$label ($count)' : label;
          return ChoiceChip(
            showCheckmark: false,
            visualDensity: VisualDensity.compact,
            side: BorderSide(
              color: selected ? scheme.primary.withValues(alpha: 0.45) : scheme.outlineVariant.withValues(alpha: 0.45),
              width: 1,
            ),
            label: Text(text),
            selected: selected,
            onSelected: (_) => onSelected(tab),
          );
        },
      ),
    );
  }
}

class EmptyDownloadsView extends StatelessWidget {
  const EmptyDownloadsView({
    super.key,
    required this.filtered,
    required this.onAdd,
    this.onClearFilter,
  });

  final bool filtered;
  final VoidCallback onAdd;
  final VoidCallback? onClearFilter;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(28),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 360),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 76,
                height: 76,
                decoration: BoxDecoration(
                  color: scheme.primaryContainer.withValues(alpha: 0.45),
                  shape: BoxShape.circle,
                  border: Border.all(
                    color: scheme.primary.withValues(alpha: 0.2),
                    width: 1,
                  ),
                ),
                child: Icon(
                  filtered ? Icons.filter_list_off_rounded : Icons.download_for_offline_outlined,
                  size: 36,
                  color: scheme.primary,
                ),
              ),
              const SizedBox(height: 16),
              Text(
                filtered ? 'No matching downloads' : 'No downloads yet',
                style: text.titleMedium?.copyWith(fontWeight: FontWeight.w700),
              ),
              const SizedBox(height: 6),
              Text(
                filtered
                    ? 'Try clearing your search or switching status filter.'
                    : 'Paste a URL, magnet link, or media link to get started.',
                textAlign: TextAlign.center,
                style: text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant),
              ),
              const SizedBox(height: 20),
              if (filtered && onClearFilter != null)
                OutlinedButton.icon(
                  onPressed: onClearFilter,
                  icon: const Icon(Icons.clear_all_rounded),
                  label: const Text('Clear filters'),
                )
              else
                FilledButton.icon(
                  onPressed: onAdd,
                  icon: const Icon(Icons.add_rounded),
                  label: const Text('Add download'),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class ErrorBanner extends StatelessWidget {
  const ErrorBanner({
    super.key,
    required this.message,
    required this.onDismiss,
  });

  final String? message;
  final VoidCallback onDismiss;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return AnimatedReveal(
      visible: message != null,
      duration: DlBitsMotion.fast,
      child: Container(
        width: double.infinity,
        color: scheme.errorContainer,
        padding: const EdgeInsets.fromLTRB(16, 4, 8, 4),
        child: Row(
          children: [
            Icon(Icons.error_outline_rounded, size: 18, color: scheme.onErrorContainer),
            const SizedBox(width: 8),
            Expanded(
              child: Text(
                message ?? '',
                style: TextStyle(color: scheme.onErrorContainer),
              ),
            ),
            IconButton(
              tooltip: 'Dismiss error',
              visualDensity: VisualDensity.compact,
              icon: Icon(Icons.close_rounded, size: 18, color: scheme.onErrorContainer),
              onPressed: onDismiss,
            ),
          ],
        ),
      ),
    );
  }
}
