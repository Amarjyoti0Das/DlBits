import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/common/clear_downloads_dialog.dart';
import '../../widgets/status/status_widgets.dart';

class DesktopQueueToolbar extends StatelessWidget {
  const DesktopQueueToolbar({
    super.key,
    required this.controller,
    required this.onClearFilter,
  });

  final DlBitsController controller;
  final VoidCallback onClearFilter;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;

    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final stats = controller.snapshot?.stats ?? const GlobalStats();
        final shown = controller.visibleDownloads().length;
        final total = controller.snapshot?.downloads.length ?? 0;
        final hasTabFilter = controller.tabIndex != 0;
        final hasEngineFilter = controller.engineFilter != null && controller.engineFilter!.isNotEmpty;
        final hasQuery = controller.query.trim().isNotEmpty;
        final hasFilters = hasTabFilter || hasEngineFilter || hasQuery;

        final countText = shown == total ? '$shown items' : '$shown / $total';
        final tabLabel = dashboardTabs
            .where((t) => t.$1 == controller.tabIndex)
            .map((t) => t.$2)
            .firstOrNull;

        return Container(
          height: DlBitsBreakpoints.queueToolbarHeight,
          padding: const EdgeInsets.symmetric(horizontal: DlBitsSpacing.md),
          decoration: BoxDecoration(
            color: scheme.surfaceContainerLow,
            border: Border(
              bottom: BorderSide(color: semantics.subtleBorder, width: 1),
            ),
          ),
          child: Row(
            children: [
              Text(
                countText,
                style: text.labelSmall?.copyWith(
                  color: scheme.onSurfaceVariant,
                  fontWeight: FontWeight.w600,
                  fontFeatures: const [FontFeature.tabularFigures()],
                ),
              ),
              if (hasTabFilter && tabLabel != null) ...[
                const SizedBox(width: DlBitsSpacing.xs),
                _FilterChipPill(
                  label: tabLabel,
                  onRemove: () => controller.setTab(0),
                ),
              ],
              if (hasEngineFilter) ...[
                const SizedBox(width: DlBitsSpacing.xs),
                _FilterChipPill(
                  label: controller.engineFilter!,
                  onRemove: () => controller.setEngineFilter(null),
                ),
              ],
              if (hasQuery) ...[
                const SizedBox(width: DlBitsSpacing.xs),
                _FilterChipPill(
                  label: '"${controller.query.trim()}"',
                  onRemove: onClearFilter,
                ),
              ],
              if (hasFilters) ...[
                const SizedBox(width: DlBitsSpacing.xs),
                TextButton(
                  style: TextButton.styleFrom(
                    visualDensity: VisualDensity.compact,
                    padding: const EdgeInsets.symmetric(horizontal: DlBitsSpacing.xs),
                    minimumSize: const Size(0, 24),
                  ),
                  onPressed: () {
                    controller.setTab(0);
                    controller.setEngineFilter(null);
                    onClearFilter();
                  },
                  child: Text(
                    DlBitsLabels.clearFilters,
                    style: text.labelSmall?.copyWith(color: scheme.primary),
                  ),
                ),
              ],
              const Spacer(),
              if (stats.failedCount > 0)
                IconButton(
                  tooltip: DlBitsLabels.retryFailed,
                  visualDensity: VisualDensity.compact,
                  icon: const Icon(Icons.replay_rounded, size: DlBitsIconSizes.md),
                  onPressed: () => controller.retryAll(),
                ),
              if (stats.failedCount > 0 || stats.completedCount > 0)
                IconButton(
                  tooltip: DlBitsLabels.clear,
                  visualDensity: VisualDensity.compact,
                  icon: const Icon(Icons.clear_all_rounded, size: DlBitsIconSizes.md),
                  onPressed: () => confirmClearDownloads(context, controller),
                ),
            ],
          ),
        );
      },
    );
  }
}

class _FilterChipPill extends StatelessWidget {
  const _FilterChipPill({
    required this.label,
    required this.onRemove,
  });

  final String label;
  final VoidCallback onRemove;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Container(
      height: 22,
      padding: const EdgeInsets.only(left: 7, right: 2),
      decoration: BoxDecoration(
        color: scheme.primaryContainer.withValues(alpha: 0.55),
        borderRadius: BorderRadius.circular(DlBitsRadii.badge),
        border: Border.all(
          color: scheme.primary.withValues(alpha: 0.35),
          width: 1,
        ),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            label,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: Theme.of(context).textTheme.labelSmall?.copyWith(
                  color: scheme.onPrimaryContainer,
                  fontWeight: FontWeight.w600,
                ),
          ),
          InkWell(
            borderRadius: BorderRadius.circular(DlBitsRadii.pill),
            onTap: onRemove,
            child: Padding(
              padding: const EdgeInsets.all(2),
              child: Icon(
                Icons.close_rounded,
                size: 12,
                color: scheme.onPrimaryContainer,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
