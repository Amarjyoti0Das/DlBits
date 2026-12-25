import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../state/android_runtime.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/add_download/add_download_dialog.dart';
import '../../dialogs/common/confirm_dialogs.dart';
import '../../dialogs/common/ytdlp_update_dialog.dart';
import '../../widgets/status/engine_status_sheet.dart';
import '../../widgets/downloads/inspector_pane.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/status_widgets.dart';
import '../connect/connection_screen.dart';
import '../settings/settings_screen.dart';
import '../connect/startup_screen.dart';
import 'dashboard_shared.dart';

part 'mobile_sheets.dart';

class MobileView extends StatefulWidget {
  const MobileView({super.key, required this.controller});

  final DlBitsController controller;

  @override
  State<MobileView> createState() => _MobileViewState();
}

class _MobileViewState extends State<MobileView> {
  final _search = TextEditingController();
  bool _showSearch = false;
  bool _showSettings = false;
  bool _dismissUpdatePrompt = false;
  bool _shownStartupUpdateDialog = false;

  @override
  void initState() {
    super.initState();
    _search.text = widget.controller.query;
    _showSearch = widget.controller.query.isNotEmpty;
  }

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

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final scheme = Theme.of(context).colorScheme;
        final stats = controller.snapshot?.stats ?? const GlobalStats();
        final items = controller.visibleDownloads();
        final filtered = controller.tabIndex != 0 || controller.query.trim().isNotEmpty;
        final showAddFab = !_showSettings && (items.isNotEmpty || filtered);

        if (controller.status == ConnectionStatus.connected && controller.pendingSharedInput != null) {
          WidgetsBinding.instance.addPostFrameCallback((_) {
            if (!mounted) {
              return;
            }
            final shared = controller.takePendingSharedInput();
            if (shared != null && shared.isNotEmpty) {
              openAddDialog(context, controller, initialInput: shared);
            }
          });
        }

        final ytDlpHealth = controller.snapshot?.health;
        final ytDlpMsg = ytDlpHealth?.ytDlpMessage ?? '';
        final needsYtDlpUpdate =
            !controller.ytDlpUpdated || (ytDlpHealth?.ytDlpOutdated ?? false) || isYtDlpOutdated(ytDlpMsg);
        if (!_showSettings) {
          if (Platform.isAndroid &&
              controller.mode == ConnectionMode.localManaged &&
              !_shownStartupUpdateDialog &&
              needsYtDlpUpdate &&
              controller.status == ConnectionStatus.connected &&
              (controller.snapshot?.health.ytDlpAvailable ?? false)) {
            _shownStartupUpdateDialog = true;
            WidgetsBinding.instance.addPostFrameCallback((_) {
              if (mounted && needsYtDlpUpdate) {
                promptUpdateYtDlp(context, controller, startup: true).then((updated) {
                  if (updated && mounted) {
                    setState(() => _dismissUpdatePrompt = true);
                  }
                });
              }
            });
          }

          if (controller.status != ConnectionStatus.connected && controller.snapshot == null) {
            if (controller.status == ConnectionStatus.connecting) {
              return StartupScreen(
                controller: controller,
                onOpenSettings: () => openSettingsScreen(context, controller),
              );
            }
            return Scaffold(
              appBar: AppBar(
                title: const Text('DlBits'),
                actions: [
                  IconButton(
                    tooltip: 'Settings',
                    icon: const Icon(Icons.settings_outlined),
                    onPressed: () => openSettingsScreen(context, controller),
                  ),
                ],
              ),
              body: ConnectionScreen(controller: controller),
            );
          }
        }

        final showUpdateBanner = Platform.isAndroid &&
            !_dismissUpdatePrompt &&
            needsYtDlpUpdate &&
            (controller.snapshot?.health.ytDlpAvailable ?? false);
        final reducedMotion = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
        final fabDuration = reducedMotion ? Duration.zero : DlBitsMotion.fast;

        final hasActiveTasks = stats.activeCount > 0 || stats.queuedCount > 0;
        final scaffold = Scaffold(
          backgroundColor: scheme.surface,
          appBar: AppBar(
            title: AnimatedStateSwitch(
              duration: DlBitsMotion.fast,
              alignment: Alignment.centerLeft,
              child: _showSettings
                  ? const Text('Settings', key: ValueKey<String>('title_settings'))
                  : _showSearch
                      ? KeyedSubtree(
                          key: const ValueKey<String>('title_search'),
                          child: DashboardSearchField(
                            controller: _search,
                            pill: true,
                            onClear: () {
                              _search.clear();
                              controller.setQuery('');
                              setState(() {});
                            },
                            onChanged: controller.setQuery,
                          ),
                        )
                      : AppTitleButton(
                          key: const ValueKey<String>('title_downloads'),
                          health: controller.snapshot?.health,
                          controller: controller,
                        ),
            ),
            actions: _showSettings
                ? const []
                : [
                    IconButton(
                      tooltip: _showSearch ? 'Close search' : 'Search',
                      icon: AnimatedStateSwitch(
                        duration: DlBitsMotion.fast,
                        child: Icon(
                          _showSearch ? Icons.close_rounded : Icons.search_rounded,
                          key: ValueKey<bool>(_showSearch),
                        ),
                      ),
                      onPressed: _toggleSearch,
                    ),
                    IconButton(
                      tooltip: 'More options',
                      icon: const Icon(Icons.more_vert_rounded),
                      onPressed: () => _openMoreOptions(context, controller, stats),
                    ),
                  ],
          ),
          body: AnimatedStateSwitch(
            duration: DlBitsMotion.normal,
            alignment: Alignment.topCenter,
            child: _showSettings
                ? KeyedSubtree(
                    key: const ValueKey<String>('mobile_settings'),
                    child: SettingsScreen(
                      controller: controller,
                      embedded: true,
                      onClose: () => setState(() => _showSettings = false),
                    ),
                  )
                : KeyedSubtree(
                    key: const ValueKey<String>('mobile_downloads'),
                    child: Column(
                      children: [
                        ErrorBanner(
                          message: controller.error,
                          onDismiss: controller.clearError,
                        ),
                        Container(
                          decoration: BoxDecoration(
                            color: scheme.surface,
                            border: Border(
                              bottom: BorderSide(
                                color: DlBitsSemanticColors.of(context).subtleBorder,
                                width: 1,
                              ),
                            ),
                          ),
                          padding: const EdgeInsets.only(top: 6, bottom: 6),
                          child: FilterChipStrip(
                            selectedTab: controller.tabIndex,
                            onSelected: (tab) {
                              if (controller.hapticFeedback) {
                                HapticFeedback.selectionClick();
                              }
                              controller.setTab(tab);
                            },
                            stats: stats,
                          ),
                        ),
                        AnimatedReveal(
                          visible: showUpdateBanner,
                          duration: DlBitsMotion.normal,
                          child: Padding(
                            padding: const EdgeInsets.fromLTRB(12, 2, 12, 2),
                            child: Card(
                              color: scheme.secondaryContainer.withValues(alpha: 0.65),
                              child: Padding(
                                padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
                                child: Row(
                                  children: [
                                    const Icon(Icons.system_update_outlined, size: 18),
                                    const SizedBox(width: 8),
                                    const Expanded(
                                      child: Text(
                                        'Update yt-dlp for latest site fixes',
                                        overflow: TextOverflow.ellipsis,
                                      ),
                                    ),
                                    TextButton(
                                      onPressed: () async {
                                        final updated = await promptUpdateYtDlp(context, controller);
                                        if (updated && mounted) {
                                          setState(() => _dismissUpdatePrompt = true);
                                        }
                                      },
                                      child: const Text('Update yt-dlp'),
                                    ),
                                    IconButton(
                                      visualDensity: VisualDensity.compact,
                                      icon: const Icon(Icons.close, size: 18),
                                      onPressed: () => setState(() => _dismissUpdatePrompt = true),
                                    ),
                                  ],
                                ),
                              ),
                            ),
                          ),
                        ),
                        Expanded(
                          child: DashboardListSwitcher(
                            child: DownloadsListView(
                              items: items,
                              controller: controller,
                              filtered: filtered,
                              dense: controller.compactCards,
                              storageKey: 'mobile_downloads_list',
                              padding: const EdgeInsets.only(
                                bottom: 84,
                                top: 6,
                              ),
                              onAdd: () => openAddDialog(context, controller),
                              onTapItem: _openInspector,
                              onRefresh: () async {
                                await controller.reconnect();
                              },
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
          ),
          floatingActionButton: IgnorePointer(
            ignoring: !showAddFab,
            child: AnimatedScale(
              scale: showAddFab ? 1.0 : 0.8,
              duration: fabDuration,
              curve: DlBitsMotion.easeOut,
              child: AnimatedOpacity(
                opacity: showAddFab ? 1.0 : 0.0,
                duration: fabDuration,
                curve: DlBitsMotion.easeOut,
                child: FloatingActionButton(
                  tooltip: 'Add download',
                  onPressed: () => openAddDialog(context, controller),
                  child: const Icon(Icons.add_rounded),
                ),
              ),
            ),
          ),
          bottomNavigationBar: DecoratedBox(
            decoration: BoxDecoration(
              border: Border(
                top: BorderSide(
                  color: DlBitsSemanticColors.of(context).subtleBorder,
                  width: 1,
                ),
              ),
            ),
            child: NavigationBar(
              selectedIndex: _showSettings ? 1 : 0,
              onDestinationSelected: (index) {
                if (controller.hapticFeedback) {
                  HapticFeedback.selectionClick();
                }
                setState(() => _showSettings = index == 1);
              },
              destinations: const [
                NavigationDestination(
                  icon: Icon(Icons.download_outlined),
                  selectedIcon: Icon(Icons.download_rounded),
                  label: 'Downloads',
                ),
                NavigationDestination(
                  icon: Icon(Icons.settings_outlined),
                  selectedIcon: Icon(Icons.settings_rounded),
                  label: 'Settings',
                ),
              ],
            ),
          ),
        );

        return PopScope(
          canPop: !Platform.isAndroid || _showSettings || !hasActiveTasks,
          onPopInvokedWithResult: (didPop, _) {
            if (!didPop && Platform.isAndroid && !_showSettings && hasActiveTasks) {
              AndroidRuntime.moveToBackground();
            }
          },
          child: scaffold,
        );
      },
    );
  }
}
