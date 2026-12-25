import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/add_download/add_download_dialog.dart';
import '../../dialogs/common/confirm_dialogs.dart';
import '../../widgets/downloads/download_card.dart';
import '../../widgets/status/engine_status_sheet.dart';
import '../../widgets/downloads/inspector_pane.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/status_widgets.dart';
import '../connect/connection_screen.dart';
import '../settings/settings_screen.dart';
import '../connect/startup_screen.dart';

class DesktopView extends StatefulWidget {
  const DesktopView({super.key, required this.controller});

  final DlBitsController controller;

  @override
  State<DesktopView> createState() => _DesktopViewState();
}

class _DesktopViewState extends State<DesktopView> {
  bool _showInspector = true;
  bool _showSearch = false;
  bool _showSettings = false;
  final _search = TextEditingController();

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  void _toggleSearch() {
    if (_showSearch) {
      _search.clear();
      widget.controller.setQuery('');
    }
    setState(() => _showSearch = !_showSearch);
  }

  void _moveSelection(List<DownloadItem> items, int delta) {
    if (items.isEmpty) {
      return;
    }
    final currentIdx = items.indexWhere((item) => item.id == widget.controller.selectedId);
    final nextIdx = currentIdx < 0 ? 0 : (currentIdx + delta).clamp(0, items.length - 1);
    widget.controller.select(items[nextIdx].id);
  }

  void _handleEscape() {
    if (_showSearch) {
      _toggleSearch();
      return;
    }
    if (_showSettings) {
      setState(() => _showSettings = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final scheme = Theme.of(context).colorScheme;
        final semantics = DlBitsSemanticColors.of(context);
        final items = controller.visibleDownloads();
        final stats = controller.snapshot?.stats ?? const GlobalStats();
        final selected = controller.selectedDownload();
        final filtered = controller.tabIndex != 0 || controller.query.trim().isNotEmpty;
        final showAddButton = items.isNotEmpty || filtered;

        if (controller.status != ConnectionStatus.connected && controller.snapshot == null) {
          if (controller.status == ConnectionStatus.connecting) {
            return StartupScreen(
              controller: controller,
              onOpenSettings: () => openSettingsScreen(context, controller),
            );
          }
          return Scaffold(
            appBar: AppBar(title: const Text('DlBits')),
            body: ConnectionScreen(controller: controller),
          );
        }

        final scaffold = Scaffold(
          appBar: AppBar(
            title: AnimatedStateSwitch(
              duration: DlBitsMotion.fast,
              alignment: Alignment.centerLeft,
              child: _showSettings
                  ? const Text('Settings', key: ValueKey<bool>(true))
                  : AppTitleButton(
                      key: const ValueKey<bool>(false),
                      health: controller.snapshot?.health,
                      controller: controller,
                    ),
            ),
            bottom: PreferredSize(
              preferredSize: const Size.fromHeight(1),
              child: Divider(height: 1, thickness: 1, color: semantics.subtleBorder),
            ),
            actions: _showSettings
                ? const []
                : [
                    if (controller.showSpeedMeters) ...[
                      SpeedMeters(
                        downloadSpeed: stats.downloadSpeed,
                        uploadSpeed: stats.uploadSpeed,
                      ),
                      const SizedBox(width: 8),
                      SizedBox(
                        height: 22,
                        child: VerticalDivider(width: 1, thickness: 1, color: semantics.subtleBorder),
                      ),
                      const SizedBox(width: 4),
                    ],
                    IconButton(
                      tooltip: 'Search',
                      icon: Icon(_showSearch ? Icons.close_rounded : Icons.search_rounded),
                      onPressed: _toggleSearch,
                    ),
                    IconButton(
                      tooltip: 'Inspector',
                      icon: Icon(_showInspector ? Icons.view_sidebar : Icons.view_agenda_outlined),
                      onPressed: () => setState(() => _showInspector = !_showInspector),
                    ),
                    IconButton(
                      tooltip: 'Refresh',
                      icon: const Icon(Icons.refresh_rounded),
                      onPressed: () => controller.reconnect(),
                    ),
                    if (showAddButton) ...[
                      const SizedBox(width: 4),
                      FilledButton.icon(
                        style: FilledButton.styleFrom(
                          visualDensity: VisualDensity.compact,
                          padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 8),
                        ),
                        onPressed: () => openAddDialog(context, controller),
                        icon: const Icon(Icons.add_rounded, size: 18),
                        label: const Text('Add'),
                      ),
                    ],
                    const SizedBox(width: 12),
                  ],
          ),
          body: Column(
            children: [
              ErrorBanner(
                message: controller.error,
                onDismiss: controller.clearError,
              ),
              Expanded(
                child: Row(
                  children: [
                    NavigationRail(
                      backgroundColor: scheme.surfaceContainerLow,
                      minWidth: 78,
                      groupAlignment: -0.92,
                      selectedIndex: _showSettings ? 5 : controller.tabIndex,
                      onDestinationSelected: (index) {
                        if (index == 5) {
                          setState(() => _showSettings = true);
                          return;
                        }
                        if (_showSettings) {
                          setState(() => _showSettings = false);
                        }
                        controller.setTab(index);
                      },
                      labelType: NavigationRailLabelType.all,
                      leading: Padding(
                        padding: const EdgeInsets.only(top: 10, bottom: 16),
                        child: Container(
                          width: 42,
                          height: 42,
                          decoration: BoxDecoration(
                            color: scheme.primaryContainer,
                            borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                            border: Border.all(
                              color: scheme.primary.withValues(alpha: 0.25),
                              width: 1,
                            ),
                          ),
                          child: Icon(
                            Icons.download_for_offline_rounded,
                            size: 24,
                            color: scheme.primary,
                          ),
                        ),
                      ),
                      destinations: [
                        for (final (tabId, label, _, icon) in dashboardTabs)
                          NavigationRailDestination(
                            icon: _RailBadgedIcon(
                              icon: icon,
                              count: tabBadgeCount(tabId, stats),
                            ),
                            selectedIcon: _RailBadgedIcon(
                              icon: icon,
                              count: tabBadgeCount(tabId, stats),
                              selected: true,
                            ),
                            label: Text(label),
                          ),
                        const NavigationRailDestination(
                          icon: Icon(Icons.settings_outlined),
                          selectedIcon: Icon(Icons.settings_rounded),
                          label: Text('Settings'),
                        ),
                      ],
                    ),
                    VerticalDivider(width: 1, color: semantics.subtleBorder),
                    Expanded(
                      child: AnimatedStateSwitch(
                        duration: DlBitsMotion.normal,
                        alignment: Alignment.topCenter,
                        child: _showSettings
                            ? KeyedSubtree(
                                key: const ValueKey<String>('settings'),
                                child: SettingsScreen(
                                  controller: controller,
                                  embedded: true,
                                  onClose: () => setState(() => _showSettings = false),
                                ),
                              )
                            : KeyedSubtree(
                                key: const ValueKey<String>('downloads'),
                                child: Row(
                                  children: [
                                    Expanded(
                                      child: Column(
                                        children: [
                                          Container(
                                            padding: const EdgeInsets.fromLTRB(18, 11, 18, 11),
                                            decoration: BoxDecoration(
                                              color: scheme.surface,
                                              border: Border(
                                                bottom: BorderSide(color: semantics.subtleBorder, width: 1),
                                              ),
                                            ),
                                            child: Row(
                                              children: [
                                                Expanded(
                                                  child: Row(
                                                    children: [
                                                      Text(
                                                        dashboardTabs[controller.tabIndex.clamp(0, dashboardTabs.length - 1)].$2,
                                                        style: Theme.of(context).textTheme.titleSmall?.copyWith(
                                                              fontWeight: FontWeight.w700,
                                                            ),
                                                      ),
                                                      const SizedBox(width: 8),
                                                      Container(
                                                        constraints: const BoxConstraints(minWidth: 28),
                                                        alignment: Alignment.center,
                                                        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                                                        decoration: BoxDecoration(
                                                          color: scheme.surfaceContainerHigh,
                                                          borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                                                        ),
                                                        child: Text(
                                                          '${items.length}',
                                                          style: Theme.of(context).textTheme.labelSmall?.copyWith(
                                                                color: scheme.onSurfaceVariant,
                                                                fontFeatures: const [FontFeature.tabularFigures()],
                                                              ),
                                                        ),
                                                      ),
                                                      if (stats.activeCount > 0 || stats.queuedCount > 0) ...[
                                                        const SizedBox(width: 10),
                                                        Flexible(
                                                          child: Text(
                                                            '${stats.activeCount} active · ${stats.queuedCount} queued',
                                                            maxLines: 1,
                                                            overflow: TextOverflow.ellipsis,
                                                            style: Theme.of(context).textTheme.labelMedium?.copyWith(
                                                                  color: scheme.onSurfaceVariant,
                                                                  fontFeatures: const [FontFeature.tabularFigures()],
                                                                ),
                                                          ),
                                                        ),
                                                      ],
                                                    ],
                                                  ),
                                                ),
                                                const SizedBox(width: 12),
                                                Wrap(
                                                  spacing: 8,
                                                  runSpacing: 6,
                                                  crossAxisAlignment: WrapCrossAlignment.center,
                                                  children: [
                                                    OutlinedButton.icon(
                                                      style: OutlinedButton.styleFrom(
                                                        visualDensity: VisualDensity.compact,
                                                      ),
                                                      onPressed: stats.failedCount > 0 ? () => controller.retryAll() : null,
                                                      icon: const Icon(Icons.replay_rounded, size: 17),
                                                      label: const Text('Retry Failed'),
                                                    ),
                                                    OutlinedButton.icon(
                                                      style: OutlinedButton.styleFrom(
                                                        visualDensity: VisualDensity.compact,
                                                      ),
                                                      onPressed: (stats.completedCount + stats.failedCount) > 0
                                                          ? () => confirmClearDownloads(context, controller)
                                                          : null,
                                                      icon: const Icon(Icons.clear_all_rounded, size: 17),
                                                      label: const Text('Clear'),
                                                    ),
                                                  ],
                                                ),
                                              ],
                                            ),
                                          ),
                                          AnimatedReveal(
                                            visible: _showSearch,
                                            duration: DlBitsMotion.fast,
                                            child: Container(
                                              padding: const EdgeInsets.fromLTRB(16, 10, 16, 10),
                                              decoration: BoxDecoration(
                                                color: scheme.surfaceContainerLow,
                                                border: Border(
                                                  bottom: BorderSide(color: semantics.subtleBorder, width: 1),
                                                ),
                                              ),
                                              child: TextField(
                                                controller: _search,
                                                autofocus: true,
                                                decoration: InputDecoration(
                                                  hintText: 'Search title, URL, ID, engine',
                                                  isDense: true,
                                                  prefixIcon: const Icon(Icons.search_rounded),
                                                  suffixIcon: IconButton(
                                                    icon: const Icon(Icons.close_rounded),
                                                    onPressed: _toggleSearch,
                                                  ),
                                                ),
                                                onChanged: controller.setQuery,
                                              ),
                                            ),
                                          ),
                                          Expanded(
                                            child: AnimatedStateSwitch(
                                              duration: DlBitsMotion.fast,
                                              alignment: Alignment.topCenter,
                                              child: items.isEmpty
                                                  ? KeyedSubtree(
                                                      key: const ValueKey<String>('empty'),
                                                      child: EmptyDownloadsView(
                                                        filtered: filtered,
                                                        onAdd: () => openAddDialog(context, controller),
                                                        onClearFilter: filtered
                                                            ? () {
                                                                _search.clear();
                                                                setState(() => _showSearch = false);
                                                                controller.setQuery('');
                                                                controller.setTab(0);
                                                              }
                                                            : null,
                                                      ),
                                                    )
                                                  : KeyedSubtree(
                                                      key: const ValueKey<String>('list'),
                                                      child: Align(
                                                        alignment: Alignment.topCenter,
                                                        child: ConstrainedBox(
                                                          constraints: const BoxConstraints(maxWidth: 980),
                                                          child: ListView.builder(
                                                            key: const PageStorageKey<String>('desktop_downloads_list'),
                                                            addAutomaticKeepAlives: false,
                                                            padding: const EdgeInsets.symmetric(vertical: 10),
                                                            itemCount: items.length,
                                                            itemBuilder: (context, index) {
                                                              final item = items[index];
                                                              return DownloadCard(
                                                                key: ValueKey<String>(item.id),
                                                                item: item,
                                                                controller: controller,
                                                                dense: true,
                                                                selected: controller.selectedId == item.id,
                                                                onTap: () => controller.select(item.id),
                                                              );
                                                            },
                                                          ),
                                                        ),
                                                      ),
                                                    ),
                                            ),
                                          ),
                                        ],
                                      ),
                                    ),
                                    AnimatedReveal(
                                      visible: _showInspector && selected != null,
                                      duration: DlBitsMotion.normal,
                                      alignment: Alignment.centerLeft,
                                      child: Row(
                                        mainAxisSize: MainAxisSize.min,
                                        children: [
                                          VerticalDivider(width: 1, color: semantics.subtleBorder),
                                          SizedBox(
                                            width: 360,
                                            child: ColoredBox(
                                              color: scheme.surfaceContainerLow,
                                              child: AnimatedStateSwitch(
                                                duration: DlBitsMotion.fast,
                                                alignment: Alignment.topCenter,
                                                child: selected != null
                                                    ? InspectorPane(
                                                        key: ValueKey<String>(selected.id),
                                                        controller: controller,
                                                        item: selected,
                                                      )
                                                    : const SizedBox.shrink(),
                                              ),
                                            ),
                                          ),
                                        ],
                                      ),
                                    ),
                                  ],
                                ),
                              ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        );

        return CallbackShortcuts(
          bindings: <ShortcutActivator, VoidCallback>{
            const SingleActivator(LogicalKeyboardKey.keyF, control: true): () {
              if (!_showSettings && !_showSearch) {
                setState(() => _showSearch = true);
              }
            },
            const SingleActivator(LogicalKeyboardKey.keyF, meta: true): () {
              if (!_showSettings && !_showSearch) {
                setState(() => _showSearch = true);
              }
            },
            const SingleActivator(LogicalKeyboardKey.keyN, control: true): () {
              openAddDialog(context, controller);
            },
            const SingleActivator(LogicalKeyboardKey.keyN, meta: true): () {
              openAddDialog(context, controller);
            },
            const SingleActivator(LogicalKeyboardKey.keyI, control: true): () {
              if (!_showSettings) {
                setState(() => _showInspector = !_showInspector);
              }
            },
            const SingleActivator(LogicalKeyboardKey.keyI, meta: true): () {
              if (!_showSettings) {
                setState(() => _showInspector = !_showInspector);
              }
            },
            const SingleActivator(LogicalKeyboardKey.keyR, control: true): () {
              controller.reconnect();
            },
            const SingleActivator(LogicalKeyboardKey.keyR, meta: true): () {
              controller.reconnect();
            },
            const SingleActivator(LogicalKeyboardKey.arrowDown, alt: true): () {
              if (!_showSettings) {
                _moveSelection(items, 1);
              }
            },
            const SingleActivator(LogicalKeyboardKey.arrowUp, alt: true): () {
              if (!_showSettings) {
                _moveSelection(items, -1);
              }
            },
            const SingleActivator(LogicalKeyboardKey.escape): _handleEscape,
          },
          child: Focus(
            autofocus: true,
            child: scaffold,
          ),
        );
      },
    );
  }
}

class _RailBadgedIcon extends StatelessWidget {
  const _RailBadgedIcon({
    required this.icon,
    required this.count,
    this.selected = false,
  });

  final IconData icon;
  final int count;
  final bool selected;

  @override
  Widget build(BuildContext context) {
    if (count <= 0) {
      return Icon(icon);
    }
    final scheme = Theme.of(context).colorScheme;
    return Badge.count(
      count: count,
      backgroundColor: selected ? scheme.primary : scheme.surfaceContainerHigh,
      textColor: selected ? scheme.onPrimary : scheme.onSurfaceVariant,
      child: Icon(icon),
    );
  }
}
