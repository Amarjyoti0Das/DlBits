import 'package:flutter/material.dart';

import '../../../api/models_download.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/common/delete_download_dialog.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/downloads/download_card.dart';
import '../../widgets/status/status_widgets.dart';

bool isDashboardFiltered(DlBitsController controller) =>
    controller.tabIndex != 0 || controller.query.trim().isNotEmpty;

class DashboardSearchField extends StatelessWidget {
  const DashboardSearchField({
    super.key,
    required this.controller,
    required this.onChanged,
    this.onClose,
    this.onClear,
    this.pill = false,
  });

  final TextEditingController controller;
  final ValueChanged<String> onChanged;
  final VoidCallback? onClose;
  final VoidCallback? onClear;
  final bool pill;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    if (pill) {
      return TextField(
        controller: controller,
        autofocus: true,
        decoration: InputDecoration(
          hintText: DlBitsLabels.searchHint,
          filled: true,
          fillColor: scheme.surfaceContainerHigh,
          isDense: true,
          contentPadding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
          suffixIcon: onClear != null
              ? ValueListenableBuilder<TextEditingValue>(
                  valueListenable: controller,
                  builder: (_, value, __) {
                    if (value.text.isEmpty) {
                      return const SizedBox.shrink();
                    }
                    return IconButton(
                      tooltip: 'Clear search',
                      visualDensity: VisualDensity.compact,
                      icon: const Icon(Icons.backspace_outlined, size: 17),
                      onPressed: onClear,
                    );
                  },
                )
              : null,
          border: OutlineInputBorder(
            borderRadius: BorderRadius.circular(DlBitsRadii.input),
            borderSide: BorderSide(color: DlBitsSemanticColors.of(context).subtleBorder, width: 1),
          ),
          enabledBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(DlBitsRadii.input),
            borderSide: BorderSide(color: DlBitsSemanticColors.of(context).subtleBorder, width: 1),
          ),
          focusedBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(DlBitsRadii.input),
            borderSide: BorderSide(color: scheme.primary, width: 1.2),
          ),
        ),
        onChanged: onChanged,
      );
    }
    return TextField(
      controller: controller,
      autofocus: true,
      decoration: InputDecoration(
        hintText: DlBitsLabels.searchHint,
        isDense: true,
        prefixIcon: const Icon(Icons.search_rounded),
        suffixIcon: onClose != null
            ? IconButton(
                tooltip: 'Close search (Esc)',
                icon: const Icon(Icons.close_rounded),
                onPressed: onClose,
              )
            : null,
      ),
      onChanged: onChanged,
    );
  }
}

class DownloadsListView extends StatelessWidget {
  const DownloadsListView({
    super.key,
    required this.items,
    required this.controller,
    required this.filtered,
    required this.dense,
    required this.storageKey,
    required this.padding,
    required this.onAdd,
    required this.onTapItem,
    this.onTapSubfiles,
    this.onClearFilter,
    this.onRefresh,
    this.maxWidth,
    this.enableSwipeActions = false,
  });

  final List<DownloadItem> items;
  final DlBitsController controller;
  final bool filtered;
  final bool dense;
  final String storageKey;
  final EdgeInsetsGeometry padding;
  final VoidCallback onAdd;
  final ValueChanged<DownloadItem> onTapItem;
  final ValueChanged<DownloadItem>? onTapSubfiles;
  final VoidCallback? onClearFilter;
  final Future<void> Function()? onRefresh;
  final double? maxWidth;
  final bool enableSwipeActions;

  @override
  Widget build(BuildContext context) {
    if (items.isEmpty) {
      final hasQuery = controller.query.trim().isNotEmpty;
      final tabLabel = switch (controller.tabIndex) {
        1 => DlBitsLabels.tabRunning,
        2 => DlBitsLabels.tabPending,
        3 => DlBitsLabels.tabCompleted,
        4 => DlBitsLabels.tabFailed,
        _ => null,
      };
      return KeyedSubtree(
        key: const ValueKey<String>('empty'),
        child: EmptyDownloadsView(
          filtered: filtered,
          hasQuery: hasQuery,
          tabLabel: tabLabel,
          onAdd: onAdd,
          onClearFilter: filtered ? onClearFilter : null,
        ),
      );
    }
    Widget list = ListView.builder(
      key: PageStorageKey<String>(storageKey),
      addAutomaticKeepAlives: false,
      physics: onRefresh != null ? const AlwaysScrollableScrollPhysics() : null,
      padding: padding,
      itemCount: items.length,
      itemBuilder: (context, index) {
        final item = items[index];
        final isMultiSelected = controller.selectedIds.contains(item.id);
        final scheme = Theme.of(context).colorScheme;
        final semantics = DlBitsSemanticColors.of(context);
        Widget card = DownloadCard(
          key: ValueKey<String>(item.id),
          item: item,
          controller: controller,
          dense: dense,
          selected: controller.selectedId == item.id || isMultiSelected,
          onTap: () {
            if (controller.selectedIds.isNotEmpty) {
              controller.toggleSelect(item.id);
              return;
            }
            onTapItem(item);
          },
          onTapSubfiles: onTapSubfiles != null
              ? () {
                  if (controller.selectedIds.isNotEmpty) {
                    controller.toggleSelect(item.id);
                    return;
                  }
                  onTapSubfiles!(item);
                }
              : null,
        );
        if (!enableSwipeActions) {
          return card;
        }
        return GestureDetector(
          onLongPress: () => controller.toggleSelect(item.id),
          child: Dismissible(
            key: ValueKey<String>('swipe_${item.id}'),
            background: Container(
              alignment: Alignment.centerLeft,
              padding: const EdgeInsets.symmetric(horizontal: DlBitsSpacing.lg),
              color: scheme.primaryContainer,
              child: Icon(
                item.isPaused ? Icons.play_arrow_rounded : Icons.pause_rounded,
                color: scheme.onPrimaryContainer,
              ),
            ),
            secondaryBackground: Container(
              alignment: Alignment.centerRight,
              padding: const EdgeInsets.symmetric(horizontal: DlBitsSpacing.lg),
              color: semantics.danger.withValues(alpha: 0.2),
              child: Icon(
                Icons.delete_outline_rounded,
                color: semantics.danger,
              ),
            ),
            confirmDismiss: (direction) async {
              if (direction == DismissDirection.startToEnd) {
                if (item.isPaused) {
                  await controller.resume(item.id);
                } else if (item.isActive || item.isQueued) {
                  await controller.pause(item.id);
                }
                return false;
              }
              await confirmDeleteDownload(context, controller, item);
              return false;
            },
            child: card,
          ),
        );
      },
    );
    if (onRefresh != null) {
      list = RefreshIndicator(
        onRefresh: onRefresh!,
        child: list,
      );
    }
    if (maxWidth != null) {
      list = Scrollbar(
        child: Align(
          alignment: Alignment.topCenter,
          child: ConstrainedBox(
            constraints: BoxConstraints(maxWidth: maxWidth!),
            child: list,
          ),
        ),
      );
    }
    return KeyedSubtree(
      key: const ValueKey<String>('list'),
      child: list,
    );
  }
}

class DashboardListSwitcher extends StatelessWidget {
  const DashboardListSwitcher({super.key, required this.child});

  final Widget child;

  @override
  Widget build(BuildContext context) {
    return AnimatedStateSwitch(
      duration: DlBitsMotion.fast,
      alignment: Alignment.topCenter,
      child: child,
    );
  }
}
