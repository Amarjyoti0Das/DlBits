import 'package:flutter/material.dart';

import '../../../api/models_download.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/downloads/download_card.dart';
import '../../widgets/status/status_widgets.dart';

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
          hintText: 'Search title, URL, ID, engine',
          filled: true,
          fillColor: scheme.surfaceContainerHigh,
          isDense: true,
          contentPadding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
          suffixIcon: controller.text.isNotEmpty && onClear != null
              ? IconButton(
                  tooltip: 'Clear search',
                  visualDensity: VisualDensity.compact,
                  icon: const Icon(Icons.backspace_outlined, size: 17),
                  onPressed: onClear,
                )
              : null,
          border: OutlineInputBorder(
            borderRadius: BorderRadius.circular(DlBitsRadii.pill),
            borderSide: BorderSide.none,
          ),
          enabledBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(DlBitsRadii.pill),
            borderSide: BorderSide.none,
          ),
          focusedBorder: OutlineInputBorder(
            borderRadius: BorderRadius.circular(DlBitsRadii.pill),
            borderSide: BorderSide(color: scheme.primary, width: 1.5),
          ),
        ),
        onChanged: onChanged,
      );
    }
    return TextField(
      controller: controller,
      autofocus: true,
      decoration: InputDecoration(
        hintText: 'Search title, URL, ID, engine',
        isDense: true,
        prefixIcon: const Icon(Icons.search_rounded),
        suffixIcon: onClose != null
            ? IconButton(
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
    this.onClearFilter,
    this.onRefresh,
    this.maxWidth,
  });

  final List<DownloadItem> items;
  final DlBitsController controller;
  final bool filtered;
  final bool dense;
  final String storageKey;
  final EdgeInsetsGeometry padding;
  final VoidCallback onAdd;
  final ValueChanged<DownloadItem> onTapItem;
  final VoidCallback? onClearFilter;
  final Future<void> Function()? onRefresh;
  final double? maxWidth;

  @override
  Widget build(BuildContext context) {
    if (items.isEmpty) {
      return KeyedSubtree(
        key: const ValueKey<String>('empty'),
        child: EmptyDownloadsView(
          filtered: filtered,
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
        return DownloadCard(
          key: ValueKey<String>(item.id),
          item: item,
          controller: controller,
          dense: dense,
          selected: controller.selectedId == item.id,
          onTap: () => onTapItem(item),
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
      list = Align(
        alignment: Alignment.topCenter,
        child: ConstrainedBox(
          constraints: BoxConstraints(maxWidth: maxWidth!),
          child: list,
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
