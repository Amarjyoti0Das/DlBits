import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/add_download/add_download_dialog.dart';
import '../../widgets/common/motion.dart';
import 'dashboard_shared.dart';
import 'desktop_inspector_layout.dart';
import 'desktop_queue_toolbar.dart';
import 'desktop_ytdlp_banner.dart';
import '../../widgets/downloads/download_table_header.dart';

class DesktopDownloadsPane extends StatelessWidget {
  const DesktopDownloadsPane({
    super.key,
    required this.controller,
    required this.selectedIdListenable,
    required this.showInspector,
    required this.denseMode,
    required this.canDockInspector,
    required this.inspectorWidth,
    required this.inspectorInitialTab,
    required this.inspectorTabRequestId,
    required this.onTapSubfiles,
    required this.onClearFilter,
    required this.onDismissOverlay,
    required this.onToggleDense,
    required this.onToggleInspector,
    this.onResizeInspector,
    required this.listHeaderBuilder,
  });

  final DlBitsController controller;
  final ValueNotifier<String?> selectedIdListenable;
  final bool showInspector;
  final bool denseMode;
  final bool canDockInspector;
  final double inspectorWidth;
  final int inspectorInitialTab;
  final int inspectorTabRequestId;
  final ValueChanged<DownloadItem> onTapSubfiles;
  final VoidCallback onClearFilter;
  final VoidCallback onDismissOverlay;
  final VoidCallback onToggleDense;
  final VoidCallback onToggleInspector;
  final ValueChanged<double>? onResizeInspector;
  final Widget Function(BuildContext context, List<DownloadItem> items, GlobalStats stats) listHeaderBuilder;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    return ValueListenableBuilder<String?>(
      valueListenable: selectedIdListenable,
      builder: (context, selectedId, _) {
        final selected = selectedId != null ? controller.selectedDownload() : null;
        final listColumn = Column(
          children: [
            ListenableBuilder(
              listenable: controller,
              builder: (context, _) {
                final items = controller.visibleDownloads();
                final stats = controller.snapshot?.stats ?? const GlobalStats();
                return listHeaderBuilder(context, items, stats);
              },
            ),
            DesktopYtDlpBanner(controller: controller),
            ListenableBuilder(
              listenable: controller,
              builder: (context, _) {
                final count = controller.selectedIds.length;
                return AnimatedReveal(
                  visible: count > 0,
                  duration: DlBitsMotion.fast,
                  child: Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: DlBitsSpacing.lg,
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
                        const SizedBox(width: DlBitsSpacing.md),
                        TextButton.icon(
                          style: TextButton.styleFrom(visualDensity: VisualDensity.compact),
                          onPressed: () => controller.pauseSelected(),
                          icon: const Icon(Icons.pause_rounded, size: DlBitsIconSizes.sm),
                          label: const Text('Pause'),
                        ),
                        TextButton.icon(
                          style: TextButton.styleFrom(visualDensity: VisualDensity.compact),
                          onPressed: () => controller.resumeSelected(),
                          icon: const Icon(Icons.play_arrow_rounded, size: DlBitsIconSizes.sm),
                          label: const Text('Resume'),
                        ),
                        TextButton.icon(
                          style: TextButton.styleFrom(
                            visualDensity: VisualDensity.compact,
                            foregroundColor: semantics.danger,
                          ),
                          onPressed: () => controller.deleteSelected(),
                          icon: const Icon(Icons.delete_outline_rounded, size: DlBitsIconSizes.sm),
                          label: const Text('Delete'),
                        ),
                        const Spacer(),
                        TextButton(
                          style: TextButton.styleFrom(visualDensity: VisualDensity.compact),
                          onPressed: controller.clearSelection,
                          child: const Text('Clear'),
                        ),
                      ],
                    ),
                  ),
                );
              },
            ),
            if (denseMode)
              ListenableBuilder(
                listenable: controller,
                builder: (context, _) {
                  if (controller.visibleDownloads().isEmpty) {
                    return const SizedBox.shrink();
                  }
                  return DownloadTableHeader(
                    sortField: controller.sortField,
                    descending: controller.sortDescending,
                    onSelectSort: (field) {
                      if (controller.sortField == field) {
                        controller.toggleSortDirection();
                      } else {
                        controller.setSortField(field);
                      }
                    },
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
                      dense: denseMode,
                      storageKey: 'desktop_downloads_list',
                      padding: denseMode
                          ? EdgeInsets.zero
                          : const EdgeInsets.all(DlBitsSpacing.md),
                      maxWidth: null,
                      onAdd: () => openAddDialog(context, controller),
                      onTapItem: (item) => controller.select(item.id),
                      onTapSubfiles: onTapSubfiles,
                      onClearFilter: onClearFilter,
                    ),
                  );
                },
              ),
            ),
          ],
        );
        return Column(
          children: [
            ListenableBuilder(
              listenable: controller,
              builder: (context, _) {
                final hasTabFilter = controller.tabIndex != 0;
                final hasEngineFilter = controller.engineFilter != null &&
                    controller.engineFilter!.isNotEmpty;
                final hasQuery = controller.query.trim().isNotEmpty;
                final hasFilters = hasTabFilter || hasEngineFilter || hasQuery;
                final stats = controller.snapshot?.stats ?? const GlobalStats();
                final hasBulk = stats.failedCount > 0 || stats.completedCount > 0;
                final showToolbar = hasFilters || hasBulk;
                return AnimatedReveal(
                  visible: showToolbar,
                  duration: DlBitsMotion.fast,
                  child: DesktopQueueToolbar(
                    controller: controller,
                    onClearFilter: onClearFilter,
                  ),
                );
              },
            ),
            Expanded(
              child: DesktopDownloadsBody(
                controller: controller,
                selected: selected,
                showInspector: showInspector,
                canDockInspector: canDockInspector,
                inspectorWidth: inspectorWidth,
                inspectorInitialTab: inspectorInitialTab,
                inspectorTabRequestId: inspectorTabRequestId,
                listColumn: listColumn,
                onDismissOverlay: onDismissOverlay,
                onResizeInspector: onResizeInspector,
              ),
            ),
          ],
        );
      },
    );
  }
}
