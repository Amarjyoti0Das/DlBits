import 'package:flutter/material.dart';

import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../state/download_list_filter.dart';
import '../../../theme/theme.dart';
import '../../dialogs/add_download/add_download_dialog.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/engine_status_sheet.dart';
import 'desktop_shortcuts.dart';

class DesktopAppBar extends StatelessWidget implements PreferredSizeWidget {
  const DesktopAppBar({
    super.key,
    required this.controller,
    required this.searchController,
    required this.searchFocusNode,
    required this.showSettings,
    required this.railExpanded,
    required this.showInspector,
    required this.denseMode,
    required this.onToggleRail,
    required this.onToggleDense,
    required this.onToggleInspector,
    required this.onOpenPalette,
    required this.onClearSearch,
    required this.onSubmitOmnibox,
  });

  final DlBitsController controller;
  final TextEditingController searchController;
  final FocusNode searchFocusNode;
  final bool showSettings;
  final bool railExpanded;
  final bool showInspector;
  final bool denseMode;
  final VoidCallback onToggleRail;
  final VoidCallback onToggleDense;
  final VoidCallback onToggleInspector;
  final VoidCallback onOpenPalette;
  final VoidCallback onClearSearch;
  final VoidCallback onSubmitOmnibox;

  @override
  Size get preferredSize =>
      const Size.fromHeight(DlBitsBreakpoints.unifiedHeaderHeight + 1);

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    return AppBar(
      toolbarHeight: DlBitsBreakpoints.unifiedHeaderHeight,
      titleSpacing: DlBitsSpacing.sm,
      title: AnimatedStateSwitch(
        duration: DlBitsMotion.fast,
        alignment: Alignment.centerLeft,
        child: showSettings
            ? const Padding(
                key: ValueKey<bool>(true),
                padding: EdgeInsets.only(left: DlBitsSpacing.sm),
                child: Text('Settings'),
              )
            : Row(
                key: const ValueKey<bool>(false),
                children: [
                  IconButton(
                    tooltip: 'Toggle sidebar (Ctrl+B / [)',
                    visualDensity: VisualDensity.compact,
                    icon: Icon(
                      railExpanded ? Icons.dock_rounded : Icons.menu_rounded,
                      size: DlBitsIconSizes.lg,
                    ),
                    onPressed: onToggleRail,
                  ),
                  const SizedBox(width: DlBitsSpacing.xs),
                  ListenableBuilder(
                    listenable: controller,
                    builder: (context, _) => AppTitleButton(
                      health: controller.snapshot?.health,
                      controller: controller,
                    ),
                  ),
                  const SizedBox(width: DlBitsSpacing.lg),
                  Expanded(
                    child: Align(
                      alignment: Alignment.center,
                      child: ConstrainedBox(
                        constraints: const BoxConstraints(maxWidth: 560),
                        child: WorkstationOmnibox(
                          controller: searchController,
                          focusNode: searchFocusNode,
                          onChanged: controller.setQuery,
                          onClear: onClearSearch,
                          onSubmit: onSubmitOmnibox,
                          onOpenPalette: onOpenPalette,
                        ),
                      ),
                    ),
                  ),
                  const SizedBox(width: DlBitsSpacing.sm),
                ],
              ),
      ),
      bottom: PreferredSize(
        preferredSize: const Size.fromHeight(1),
        child: Divider(height: 1, thickness: 1, color: semantics.subtleBorder),
      ),
      actions: showSettings
          ? const []
          : [
              PopupMenuButton<DownloadSortField>(
                tooltip: 'Sort by',
                initialValue: controller.sortField,
                onSelected: controller.setSortField,
                icon: Icon(
                  Icons.sort_rounded,
                  size: DlBitsIconSizes.md,
                  color: scheme.onSurfaceVariant,
                ),
                itemBuilder: (_) => [
                  for (final field in DownloadSortField.values)
                    PopupMenuItem<DownloadSortField>(
                      value: field,
                      child: Row(
                        children: [
                          Icon(
                            field == controller.sortField
                                ? Icons.check_rounded
                                : Icons.space_bar_rounded,
                            size: DlBitsIconSizes.sm,
                            color: field == controller.sortField
                                ? scheme.primary
                                : Colors.transparent,
                          ),
                          const SizedBox(width: DlBitsSpacing.sm),
                          Text(field.label),
                        ],
                      ),
                    ),
                ],
              ),
              IconButton(
                tooltip: denseMode
                    ? 'Switch to card rows (Shift+V)'
                    : 'Switch to compact rows (Shift+V)',
                visualDensity: VisualDensity.compact,
                icon: Icon(
                  denseMode ? Icons.view_agenda_outlined : Icons.table_rows_outlined,
                  size: DlBitsIconSizes.md,
                ),
                onPressed: onToggleDense,
              ),
              IconButton(
                tooltip: 'Toggle inspector (Ctrl+I)',
                visualDensity: VisualDensity.compact,
                icon: Icon(
                  showInspector ? Icons.view_sidebar : Icons.view_sidebar_outlined,
                  size: DlBitsIconSizes.md,
                ),
                onPressed: onToggleInspector,
              ),
              const SizedBox(width: DlBitsSpacing.xs),
              Tooltip(
                message: '${DlBitsLabels.addDownload} (Ctrl+N / a)',
                child: FilledButton.icon(
                  style: FilledButton.styleFrom(
                    visualDensity: VisualDensity.compact,
                    padding: const EdgeInsets.symmetric(
                      horizontal: DlBitsSpacing.md,
                      vertical: DlBitsSpacing.xs,
                    ),
                  ),
                  onPressed: () => openAddDialog(context, controller),
                  icon: const Icon(Icons.add_rounded, size: DlBitsIconSizes.md),
                  label: const Text('Add'),
                ),
              ),
              const SizedBox(width: DlBitsSpacing.md),
            ],
    );
  }
}
