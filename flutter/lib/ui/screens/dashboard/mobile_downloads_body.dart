import 'package:flutter/material.dart';

import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/add_download/add_download_dialog.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/status_widgets.dart';
import 'dashboard_shared.dart';
import 'download_details_screen.dart';
import 'mobile_banners.dart';

class MobileDownloadsBody extends StatelessWidget {
  const MobileDownloadsBody({
    super.key,
    required this.controller,
    required this.dismissUpdatePrompt,
    required this.onDismissUpdatePrompt,
    required this.onClearFilter,
  });

  final DlBitsController controller;
  final bool dismissUpdatePrompt;
  final VoidCallback onDismissUpdatePrompt;
  final VoidCallback onClearFilter;

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        ListenableBuilder(
          listenable: controller,
          builder: (context, _) => ErrorBanner(
            message: controller.error,
            onDismiss: controller.clearError,
          ),
        ),
        MobileBannersStrip(
          controller: controller,
          dismissUpdatePrompt: dismissUpdatePrompt,
          onDismissUpdatePrompt: onDismissUpdatePrompt,
        ),
        ListenableBuilder(
          listenable: controller,
          builder: (context, _) {
            final count = controller.selectedIds.length;
            if (count == 0) {
              return const SizedBox.shrink();
            }
            final scheme = Theme.of(context).colorScheme;
            final semantics = DlBitsSemanticColors.of(context);
            return Container(
              padding: const EdgeInsets.symmetric(
                horizontal: DlBitsSpacing.md,
                vertical: DlBitsSpacing.xs,
              ),
              decoration: BoxDecoration(
                color: scheme.primaryContainer.withValues(alpha: 0.45),
                border: Border(
                  bottom: BorderSide(
                    color: scheme.primary.withValues(alpha: 0.35),
                    width: 1,
                  ),
                ),
              ),
              child: Row(
                children: [
                  Text(
                    '$count selected',
                    style: Theme.of(context).textTheme.labelMedium?.copyWith(
                          fontWeight: FontWeight.w700,
                          color: scheme.onPrimaryContainer,
                        ),
                  ),
                  const Spacer(),
                  IconButton(
                    tooltip: 'Pause selected',
                    visualDensity: VisualDensity.compact,
                    icon: const Icon(Icons.pause_rounded, size: DlBitsIconSizes.md),
                    onPressed: () => controller.pauseSelected(),
                  ),
                  IconButton(
                    tooltip: 'Resume selected',
                    visualDensity: VisualDensity.compact,
                    icon: const Icon(Icons.play_arrow_rounded, size: DlBitsIconSizes.md),
                    onPressed: () => controller.resumeSelected(),
                  ),
                  IconButton(
                    tooltip: 'Delete selected',
                    visualDensity: VisualDensity.compact,
                    icon: Icon(
                      Icons.delete_outline_rounded,
                      size: DlBitsIconSizes.md,
                      color: semantics.danger,
                    ),
                    onPressed: () => controller.deleteSelected(),
                  ),
                  IconButton(
                    tooltip: 'Clear selection',
                    visualDensity: VisualDensity.compact,
                    icon: const Icon(Icons.close_rounded, size: DlBitsIconSizes.md),
                    onPressed: controller.clearSelection,
                  ),
                ],
              ),
            );
          },
        ),
        Expanded(
          child: ListenableBuilder(
            listenable: controller,
            builder: (context, _) {
              final items = controller.visibleDownloads();
              final filtered = isDashboardFiltered(controller);
              return DashboardListSwitcher(
                child: DownloadsListView(
                  items: items,
                  controller: controller,
                  filtered: filtered,
                  dense: controller.compactCards,
                  enableSwipeActions: true,
                  storageKey: 'mobile_downloads_list',
                  padding: const EdgeInsets.only(
                    bottom: 84,
                    top: DlBitsSpacing.xs + DlBitsSpacing.xxs,
                  ),
                  onAdd: () => openAddDialog(context, controller),
                  onTapItem: (item) => openMobileDownloadDetails(context, controller, item),
                  onTapSubfiles: (item) => openMobileDownloadDetails(
                    context,
                    controller,
                    item,
                    initialTab: 1,
                  ),
                  onRefresh: () async {
                    await controller.reconnect();
                  },
                  onClearFilter: onClearFilter,
                ),
              );
            },
          ),
        ),
      ],
    );
  }
}

class MobileAddFab extends StatelessWidget {
  const MobileAddFab({
    super.key,
    required this.controller,
    required this.duration,
  });

  final DlBitsController controller;
  final Duration duration;

  @override
  Widget build(BuildContext context) {
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final items = controller.visibleDownloads();
        final filtered = isDashboardFiltered(controller);
        final showAddFab = items.isNotEmpty || filtered;
        return IgnorePointer(
          ignoring: !showAddFab,
          child: AnimatedScale(
            scale: showAddFab ? 1.0 : 0.8,
            duration: duration,
            curve: DlBitsMotion.easeOut,
            child: AnimatedOpacity(
              opacity: showAddFab ? 1.0 : 0.0,
              duration: duration,
              curve: DlBitsMotion.easeOut,
              child: FloatingActionButton(
                tooltip: DlBitsLabels.addDownload,
                onPressed: () => openAddDialog(context, controller),
                child: const Icon(Icons.add_rounded),
              ),
            ),
          ),
        );
      },
    );
  }
}
