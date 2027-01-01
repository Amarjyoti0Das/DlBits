import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/source_classifier.dart';
import '../../../state/controller.dart';
import '../../../state/download_list_filter.dart';
import '../../../theme/theme.dart';
import '../../dialogs/add_download/add_download_dialog.dart';
import '../../dialogs/common/command_palette_dialog.dart';
import '../../dialogs/common/clear_downloads_dialog.dart';
import '../../dialogs/common/delete_download_dialog.dart';
import '../../dialogs/common/shortcut_cheatsheet_dialog.dart';
import '../../widgets/common/connection_gate_builder.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/status_widgets.dart';
import '../../widgets/status/telemetry_bar.dart';
import '../settings/settings_screen.dart';
import 'desktop_app_bar.dart';
import 'desktop_downloads_pane.dart';
import 'desktop_rail.dart';

part 'desktop_toolbar.dart';

class DesktopView extends StatefulWidget {
  const DesktopView({super.key, required this.controller});

  final DlBitsController controller;

  @override
  State<DesktopView> createState() => _DesktopViewState();
}

class _DesktopViewState extends State<DesktopView> {
  bool _showInspector = false;
  int _inspectorInitialTab = 0;
  int _inspectorTabRequestId = 0;
  bool _denseMode = true;
  double? _inspectorWidthOverride;
  bool? _railExpandedOverride;
  bool _showSettings = false;
  final _search = TextEditingController();
  final _searchFocus = FocusNode();
  late final ValueNotifier<String?> _selectedId;

  bool _effectiveRailExpanded(BuildContext context) {
    final width = MediaQuery.sizeOf(context).width;
    return _railExpandedOverride ?? (width >= DlBitsBreakpoints.desktopRailAutoCollapse);
  }

  void _toggleRail(BuildContext context) {
    final current = _effectiveRailExpanded(context);
    setState(() => _railExpandedOverride = !current);
  }

  @override
  void initState() {
    super.initState();
    _selectedId = ValueNotifier<String?>(widget.controller.selectedDownload()?.id);
    widget.controller.addListener(_syncControllerFlags);
  }

  @override
  void didUpdateWidget(covariant DesktopView oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller.removeListener(_syncControllerFlags);
      widget.controller.addListener(_syncControllerFlags);
      _syncControllerFlags();
    }
  }

  @override
  void dispose() {
    widget.controller.removeListener(_syncControllerFlags);
    _selectedId.dispose();
    _search.dispose();
    _searchFocus.dispose();
    super.dispose();
  }

  void _syncControllerFlags() {
    _selectedId.value = widget.controller.selectedDownload()?.id;
  }

  void _applyState(VoidCallback fn) => setState(fn);

  void _focusSearch() {
    if (_showSettings) {
      return;
    }
    _searchFocus.requestFocus();
  }

  void _clearSearch() {
    _search.clear();
    widget.controller.setQuery('');
    if (_searchFocus.hasFocus) {
      _searchFocus.unfocus();
    }
  }

  void _submitOmnibox() {
    final text = _search.text.trim();
    if (text.isEmpty) {
      return;
    }
    final detected = classifyInput(text, EngineName.auto);
    if (detected.state == InputState.single || detected.state == InputState.batch) {
      _clearSearch();
      openAddDialog(context, widget.controller, initialInput: text);
    }
  }

  void _moveSelection(List<DownloadItem> items, int delta) {
    if (items.isEmpty) {
      return;
    }
    final currentIdx = items.indexWhere((item) => item.id == widget.controller.selectedId);
    final nextIdx = currentIdx < 0 ? 0 : (currentIdx + delta).clamp(0, items.length - 1);
    widget.controller.select(items[nextIdx].id);
  }

  void _openPalette(BuildContext context, DlBitsController controller) {
    showCommandPalette(
      context,
      controller,
      onAddDownload: () => openAddDialog(context, controller),
      onToggleInspector: () {
        if (!_showSettings) {
          setState(() => _showInspector = !_showInspector);
        }
      },
      onToggleRail: () => _toggleRail(context),
      onToggleSearch: () {
        if (!_showSettings) {
          _focusSearch();
        }
      },
      onOpenSettings: () => setState(() => _showSettings = true),
      onToggleDense: () {
        if (!_showSettings) {
          setState(() => _denseMode = !_denseMode);
        }
      },
    );
  }

  void _handleEscape() {
    if (_showInspector && !_showSettings) {
      setState(() => _showInspector = false);
      return;
    }
    if (widget.controller.selectedIds.isNotEmpty) {
      widget.controller.clearSelection();
      return;
    }
    if (_search.text.isNotEmpty || _searchFocus.hasFocus) {
      _clearSearch();
      return;
    }
    if (_showSettings) {
      setState(() => _showSettings = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final controller = widget.controller;

    return ConnectionGateBuilder(
      controller: controller,
      builder: (context) {
        final semantics = DlBitsSemanticColors.of(context);
        final screenWidth = MediaQuery.sizeOf(context).width;
        final railExpanded = _effectiveRailExpanded(context);
        final canDockInspector = screenWidth >= DlBitsBreakpoints.desktopInspectorDock;
        final inspectorWidth = (_inspectorWidthOverride ??
                (screenWidth * DlBitsBreakpoints.inspectorWidthFactor))
            .clamp(
          DlBitsBreakpoints.inspectorMinWidth,
          DlBitsBreakpoints.inspectorMaxWidth,
        );

        final scaffold = Scaffold(
          appBar: DesktopAppBar(
            controller: controller,
            searchController: _search,
            searchFocusNode: _searchFocus,
            showSettings: _showSettings,
            railExpanded: railExpanded,
            showInspector: _showInspector,
            denseMode: _denseMode,
            onToggleRail: () => _toggleRail(context),
            onToggleDense: () => setState(() => _denseMode = !_denseMode),
            onToggleInspector: () => setState(() => _showInspector = !_showInspector),
            onOpenPalette: () => _openPalette(context, controller),
            onClearSearch: _clearSearch,
            onSubmitOmnibox: _submitOmnibox,
          ),
          bottomNavigationBar: TelemetryBar(
            controller: controller,
            onOpenPalette: () => _openPalette(context, controller),
          ),
          body: Column(
            children: [
              ListenableBuilder(
                listenable: controller,
                builder: (context, _) => ErrorBanner(
                  message: controller.error,
                  onDismiss: controller.clearError,
                ),
              ),
              Expanded(
                child: Row(
                  children: [
                    ListenableBuilder(
                      listenable: controller,
                      builder: (context, _) {
                        final stats = controller.snapshot?.stats ?? const GlobalStats();
                        final allDownloads = controller.snapshot?.downloads ?? const <DownloadItem>[];
                        var aria2Count = 0;
                        var ytDlpCount = 0;
                        for (final d in allDownloads) {
                          final eng = d.engine.toLowerCase();
                          if (eng == 'aria2' || eng == 'aria2c') {
                            aria2Count++;
                          } else if (eng == 'yt-dlp') {
                            ytDlpCount++;
                          }
                        }
                        return WorkstationRail(
                          expanded: railExpanded,
                          selectedTab: controller.tabIndex,
                          showSettings: _showSettings,
                          stats: stats,
                          engineFilter: controller.engineFilter,
                          engineCounts: <String, int>{
                            '': allDownloads.length,
                            'aria2c': aria2Count,
                            'yt-dlp': ytDlpCount,
                          },
                          onSelectEngine: (engine) {
                            if (_showSettings) {
                              setState(() => _showSettings = false);
                            }
                            controller.setEngineFilter(engine);
                          },
                          onSelectTab: (index) {
                            if (_showSettings) {
                              setState(() => _showSettings = false);
                            }
                            controller.setTab(index);
                          },
                          onOpenSettings: () => setState(() => _showSettings = true),
                          onAdd: () => openAddDialog(context, controller),
                          onToggleExpand: () => _toggleRail(context),
                        );
                      },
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
                            : DesktopDownloadsPane(
                                key: const ValueKey<String>('downloads'),
                                controller: controller,
                                selectedIdListenable: _selectedId,
                                showInspector: _showInspector,
                                denseMode: _denseMode,
                                canDockInspector: canDockInspector,
                                inspectorWidth: inspectorWidth,
                                inspectorInitialTab: _inspectorInitialTab,
                                inspectorTabRequestId: _inspectorTabRequestId,
                                onTapSubfiles: (item) {
                                  controller.select(item.id);
                                  setState(() {
                                    _showInspector = true;
                                    _inspectorInitialTab = 1;
                                    _inspectorTabRequestId++;
                                  });
                                },
                                onClearFilter: () {
                                  _clearSearch();
                                  controller.setTab(0);
                                },
                                onDismissOverlay: () => setState(() => _showInspector = false),
                                onToggleDense: () => setState(() => _denseMode = !_denseMode),
                                onToggleInspector: () =>
                                    setState(() => _showInspector = !_showInspector),
                                onResizeInspector: (width) =>
                                    setState(() => _inspectorWidthOverride = width),
                                listHeaderBuilder: (context, items, stats) =>
                                    const SizedBox.shrink(),
                              ),
                      ),
                    ),
                  ],
                ),
              ),
            ],
          ),
        );

        return _wrapShortcuts(context, controller, scaffold);
      },
    );
  }
}
