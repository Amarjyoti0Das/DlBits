import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/add_download/add_download_dialog.dart';
import '../../dialogs/common/confirm_dialogs.dart';
import '../../widgets/status/engine_status_sheet.dart';
import '../../widgets/downloads/inspector_pane.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/progress_widgets.dart';
import '../../widgets/status/status_widgets.dart';
import '../connect/connection_screen.dart';
import '../settings/settings_screen.dart';
import '../connect/startup_screen.dart';
import 'dashboard_shared.dart';

part 'desktop_toolbar.dart';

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

  void _applyState(VoidCallback fn) => setState(fn);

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
                                          _buildListHeader(context, controller, items, stats),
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
                                              child: DashboardSearchField(
                                                controller: _search,
                                                onClose: _toggleSearch,
                                                onChanged: controller.setQuery,
                                              ),
                                            ),
                                          ),
                                          Expanded(
                                            child: DashboardListSwitcher(
                                              child: DownloadsListView(
                                                items: items,
                                                controller: controller,
                                                filtered: filtered,
                                                dense: true,
                                                storageKey: 'desktop_downloads_list',
                                                padding: const EdgeInsets.symmetric(vertical: 10),
                                                maxWidth: 980,
                                                onAdd: () => openAddDialog(context, controller),
                                                onTapItem: (item) => controller.select(item.id),
                                                onClearFilter: () {
                                                  _search.clear();
                                                  setState(() => _showSearch = false);
                                                  controller.setQuery('');
                                                  controller.setTab(0);
                                                },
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

        return _wrapShortcuts(context, controller, items, scaffold);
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
