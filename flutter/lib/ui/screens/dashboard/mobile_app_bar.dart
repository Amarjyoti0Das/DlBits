import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../core/format.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/engine_status_sheet.dart';
import 'dashboard_shared.dart';
import 'mobile_sheets.dart';

class MobileAppBar extends StatelessWidget implements PreferredSizeWidget {
  const MobileAppBar({
    super.key,
    required this.controller,
    required this.searchController,
    required this.showSettings,
    required this.showSearch,
    required this.onToggleSearch,
    required this.onClearSearch,
    required this.onYtDlpUpdated,
  });

  final DlBitsController controller;
  final TextEditingController searchController;
  final bool showSettings;
  final bool showSearch;
  final VoidCallback onToggleSearch;
  final VoidCallback onClearSearch;
  final VoidCallback onYtDlpUpdated;

  @override
  Size get preferredSize => const Size.fromHeight(kToolbarHeight);

  @override
  Widget build(BuildContext context) {
    return AppBar(
      title: AnimatedStateSwitch(
        duration: DlBitsMotion.fast,
        alignment: Alignment.centerLeft,
        child: showSettings
            ? const Text('Settings', key: ValueKey<String>('title_settings'))
            : showSearch
                ? KeyedSubtree(
                    key: const ValueKey<String>('title_search'),
                    child: DashboardSearchField(
                      controller: searchController,
                      pill: true,
                      onClear: onClearSearch,
                      onChanged: controller.setQuery,
                    ),
                  )
                : ListenableBuilder(
                    key: const ValueKey<String>('title_downloads'),
                    listenable: controller,
                    builder: (context, _) {
                      final stats = controller.snapshot?.stats ?? const GlobalStats();
                      final showSpeed = controller.showSpeedMeters &&
                          (stats.downloadSpeed > 0 ||
                              stats.uploadSpeed > 0 ||
                              stats.activeCount > 0);
                      return Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          AppTitleButton(
                            health: controller.snapshot?.health,
                            controller: controller,
                          ),
                          if (showSpeed) ...[
                            const SizedBox(width: DlBitsSpacing.sm),
                            Flexible(
                              child: _AppBarSpeedPill(
                                downloadSpeed: stats.downloadSpeed,
                                uploadSpeed: stats.uploadSpeed,
                              ),
                            ),
                          ],
                        ],
                      );
                    },
                  ),
      ),
      actions: showSettings
          ? const []
          : [
              IconButton(
                tooltip: showSearch ? 'Close search' : 'Search',
                icon: AnimatedStateSwitch(
                  duration: DlBitsMotion.fast,
                  child: Icon(
                    showSearch ? Icons.close_rounded : Icons.search_rounded,
                    key: ValueKey<bool>(showSearch),
                  ),
                ),
                onPressed: onToggleSearch,
              ),
              IconButton(
                tooltip: 'More options',
                icon: const Icon(Icons.more_vert_rounded),
                onPressed: () => showMobileMoreOptionsSheet(
                  context,
                  controller,
                  controller.snapshot?.stats ?? const GlobalStats(),
                  onYtDlpUpdated: onYtDlpUpdated,
                ),
              ),
            ],
    );
  }
}

class _AppBarSpeedPill extends StatelessWidget {
  const _AppBarSpeedPill({
    required this.downloadSpeed,
    required this.uploadSpeed,
  });

  final int downloadSpeed;
  final int uploadSpeed;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final isUploading = uploadSpeed > 0;
    final active = downloadSpeed > 0 || isUploading;
    final label = isUploading
        ? '\u2193 ${formatSpeed(downloadSpeed)} \u00b7 \u2191 ${formatSpeed(uploadSpeed)}'
        : '\u2193 ${formatSpeed(downloadSpeed)}';
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: DlBitsSpacing.sm,
        vertical: DlBitsSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: active
            ? scheme.primaryContainer.withValues(alpha: 0.72)
            : scheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(DlBitsRadii.pill),
        border: Border.all(color: semantics.subtleBorder, width: 1),
      ),
      child: Text(
        label,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: Theme.of(context).textTheme.labelSmall?.copyWith(
              color: active ? scheme.primary : scheme.onSurfaceVariant,
              fontWeight: FontWeight.w700,
              fontFeatures: const [FontFeature.tabularFigures()],
            ),
      ),
    );
  }
}

Widget mobileTabBadgeIcon(IconData icon, int count) {
  if (count <= 0) {
    return Icon(icon);
  }
  return Badge(
    label: Text(
      '$count',
      style: const TextStyle(fontFeatures: [FontFeature.tabularFigures()]),
    ),
    child: Icon(icon),
  );
}

void triggerMobileSelectionHaptic(DlBitsController controller) {
  if (controller.hapticFeedback) {
    HapticFeedback.selectionClick();
  }
}
