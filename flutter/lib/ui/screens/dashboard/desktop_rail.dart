import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/status_widgets.dart';

class WorkstationRail extends StatelessWidget {
  const WorkstationRail({
    super.key,
    required this.expanded,
    required this.selectedTab,
    required this.showSettings,
    required this.stats,
    required this.onSelectTab,
    required this.onOpenSettings,
    required this.onAdd,
    required this.onToggleExpand,
    this.engineFilter,
    this.onSelectEngine,
    this.engineCounts = const <String, int>{},
  });

  final bool expanded;
  final int selectedTab;
  final bool showSettings;
  final GlobalStats stats;
  final ValueChanged<int> onSelectTab;
  final VoidCallback onOpenSettings;
  final VoidCallback onAdd;
  final VoidCallback onToggleExpand;
  final String? engineFilter;
  final ValueChanged<String?>? onSelectEngine;
  final Map<String, int> engineCounts;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final width = expanded
        ? DlBitsBreakpoints.navRailExpandedWidth
        : DlBitsBreakpoints.navRailCollapsedWidth;

    return AnimatedContainer(
      duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
      curve: DlBitsMotion.easeOut,
      width: width,
      color: scheme.surfaceContainerLow,
      clipBehavior: Clip.hardEdge,
      child: LayoutBuilder(
        builder: (context, constraints) {
          final showLabels = expanded && constraints.maxWidth >= 156;
          return Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              const SizedBox(height: DlBitsSpacing.xs),
              Expanded(
                child: ListView(
                  padding: const EdgeInsets.symmetric(
                    horizontal: DlBitsSpacing.xs,
                    vertical: DlBitsSpacing.xs,
                  ),
                  children: [
                    for (final (tabId, label, _, icon) in dashboardTabs)
                      _RailItem(
                        icon: icon,
                        label: label,
                        count: tabBadgeCount(tabId, stats),
                        selected: !showSettings && selectedTab == tabId,
                        expanded: showLabels,
                        onTap: () => onSelectTab(tabId),
                      ),
                    if (onSelectEngine != null) ...[
                      const SizedBox(height: DlBitsSpacing.sm),
                      Divider(height: 1, thickness: 1, color: semantics.subtleBorder),
                      const SizedBox(height: DlBitsSpacing.sm),
                      if (showLabels)
                        Padding(
                          padding: const EdgeInsets.symmetric(
                            horizontal: DlBitsSpacing.sm,
                            vertical: DlBitsSpacing.xxs,
                          ),
                          child: Text(
                            'Engine',
                            maxLines: 1,
                            softWrap: false,
                            overflow: TextOverflow.ellipsis,
                            style: Theme.of(context).textTheme.labelSmall?.copyWith(
                                  color: scheme.onSurfaceVariant,
                                  fontWeight: FontWeight.w600,
                                ),
                          ),
                        ),
                      for (final (value, label, icon) in const <(String?, String, IconData)>[
                        (null, 'All', Icons.apps_rounded),
                        ('aria2c', 'aria2c', Icons.bolt_rounded),
                        ('yt-dlp', 'yt-dlp', Icons.play_circle_outline_rounded),
                      ])
                        _RailItem(
                          icon: icon,
                          label: label,
                          count: engineCounts[value ?? ''] ?? 0,
                          selected: !showSettings && engineFilter == value,
                          expanded: showLabels,
                          onTap: () => onSelectEngine!(value),
                        ),
                    ],
                  ],
                ),
              ),
              Divider(height: 1, thickness: 1, color: semantics.subtleBorder),
              Padding(
                padding: const EdgeInsets.symmetric(
                  horizontal: DlBitsSpacing.xs,
                  vertical: DlBitsSpacing.xs,
                ),
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    _RailItem(
                      icon: showSettings ? Icons.settings_rounded : Icons.settings_outlined,
                      label: 'Settings',
                      count: 0,
                      selected: showSettings,
                      expanded: showLabels,
                      onTap: onOpenSettings,
                    ),
                    const SizedBox(height: 2),
                    _RailItem(
                      icon: expanded
                          ? Icons.keyboard_double_arrow_left_rounded
                          : Icons.keyboard_double_arrow_right_rounded,
                      label: 'Collapse',
                      count: 0,
                      selected: false,
                      expanded: showLabels,
                      onTap: onToggleExpand,
                    ),
                  ],
                ),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _RailItem extends StatelessWidget {
  const _RailItem({
    required this.icon,
    required this.label,
    required this.count,
    required this.selected,
    required this.expanded,
    required this.onTap,
  });

  final IconData icon;
  final String label;
  final int count;
  final bool selected;
  final bool expanded;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final fg = selected ? scheme.onSurface : scheme.onSurfaceVariant;
    final iconColor = selected ? scheme.primary : scheme.onSurfaceVariant;

    final row = Container(
      height: 32,
      margin: const EdgeInsets.symmetric(vertical: 1),
      padding: EdgeInsets.symmetric(horizontal: expanded ? DlBitsSpacing.sm : 0),
      decoration: BoxDecoration(
        color: selected ? scheme.primaryContainer.withValues(alpha: 0.36) : Colors.transparent,
        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
      ),
      child: Row(
        mainAxisAlignment: expanded ? MainAxisAlignment.start : MainAxisAlignment.center,
        children: [
          if (expanded)
            Container(
              width: 2.5,
              height: 16,
              margin: const EdgeInsets.only(right: DlBitsSpacing.sm),
              decoration: BoxDecoration(
                color: selected ? scheme.primary : Colors.transparent,
                borderRadius: BorderRadius.circular(DlBitsRadii.pill),
              ),
            ),
          Icon(icon, size: DlBitsIconSizes.md, color: iconColor),
          if (expanded) ...[
            const SizedBox(width: DlBitsSpacing.sm),
            Expanded(
              child: Text(
                label,
                maxLines: 1,
                softWrap: false,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.bodySmall?.copyWith(
                      color: fg,
                      fontWeight: selected ? FontWeight.w600 : FontWeight.w500,
                    ),
              ),
            ),
            if (count > 0 || selected)
              Container(
                constraints: const BoxConstraints(minWidth: 22),
                alignment: Alignment.center,
                padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1),
                decoration: BoxDecoration(
                  color: selected ? scheme.primary.withValues(alpha: 0.14) : Colors.transparent,
                  borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                ),
                child: Text(
                  '$count',
                  maxLines: 1,
                  softWrap: false,
                  style: DlBitsTextStyles.monoKeyCap(
                    selected ? scheme.primary : scheme.onSurfaceVariant,
                  ),
                ),
              ),
          ],
        ],
      ),
    );

    return Tooltip(
      message: expanded ? '' : (count > 0 ? '$label ($count)' : label),
      child: InkWell(
        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
        onTap: onTap,
        child: row,
      ),
    );
  }
}
