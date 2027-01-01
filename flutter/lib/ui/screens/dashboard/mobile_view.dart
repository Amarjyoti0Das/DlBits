import 'dart:io';

import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../state/android_runtime.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/add_download/add_download_dialog.dart';
import '../../widgets/common/connection_gate_builder.dart';
import '../../widgets/common/motion.dart';
import '../settings/settings_screen.dart';
import 'mobile_app_bar.dart';
import 'mobile_downloads_body.dart';

class MobileView extends StatefulWidget {
  const MobileView({super.key, required this.controller});

  final DlBitsController controller;

  @override
  State<MobileView> createState() => _MobileViewState();
}

class _MobileViewState extends State<MobileView> {
  final _search = TextEditingController();
  late final ValueNotifier<bool> _hasActiveTasks;
  bool _showSearch = false;
  bool _showSettings = false;
  bool _dismissUpdatePrompt = false;
  bool _sharedInputCallbackScheduled = false;

  @override
  void initState() {
    super.initState();
    _search.text = widget.controller.query;
    _showSearch = widget.controller.query.isNotEmpty;
    final stats = widget.controller.snapshot?.stats ?? const GlobalStats();
    _hasActiveTasks = ValueNotifier<bool>(stats.activeCount > 0 || stats.queuedCount > 0);
    widget.controller.addListener(_handleControllerEffects);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) {
        _handleControllerEffects();
      }
    });
  }

  @override
  void didUpdateWidget(covariant MobileView oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller.removeListener(_handleControllerEffects);
      widget.controller.addListener(_handleControllerEffects);
      _handleControllerEffects();
    }
  }

  @override
  void dispose() {
    widget.controller.removeListener(_handleControllerEffects);
    _hasActiveTasks.dispose();
    _search.dispose();
    super.dispose();
  }

  void _handleControllerEffects() {
    if (!mounted) {
      return;
    }
    final controller = widget.controller;
    final stats = controller.snapshot?.stats ?? const GlobalStats();
    _hasActiveTasks.value = stats.activeCount > 0 || stats.queuedCount > 0;

    if (controller.status == ConnectionStatus.connected &&
        controller.pendingSharedInput != null &&
        !_sharedInputCallbackScheduled) {
      _sharedInputCallbackScheduled = true;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        _sharedInputCallbackScheduled = false;
        if (!mounted) {
          return;
        }
        final shared = controller.takePendingSharedInput();
        if (shared != null && shared.isNotEmpty) {
          openAddDialog(context, controller, initialInput: shared);
        }
      });
    }
  }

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

    return ConnectionGateBuilder(
      controller: controller,
      suppressGate: _showSettings,
      builder: (context) {
        final scheme = Theme.of(context).colorScheme;
        final semantics = DlBitsSemanticColors.of(context);
        final reducedMotion = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
        final fabDuration = reducedMotion ? Duration.zero : DlBitsMotion.fast;

        final scaffold = Scaffold(
          backgroundColor: scheme.surface,
          appBar: MobileAppBar(
            controller: controller,
            searchController: _search,
            showSettings: _showSettings,
            showSearch: _showSearch,
            onToggleSearch: _toggleSearch,
            onClearSearch: () {
              _search.clear();
              controller.setQuery('');
              setState(() {});
            },
            onYtDlpUpdated: () {
              if (mounted) {
                setState(() => _dismissUpdatePrompt = true);
              }
            },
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
                : MobileDownloadsBody(
                    key: const ValueKey<String>('mobile_downloads'),
                    controller: controller,
                    dismissUpdatePrompt: _dismissUpdatePrompt,
                    onDismissUpdatePrompt: () {
                      if (mounted) {
                        setState(() => _dismissUpdatePrompt = true);
                      }
                    },
                    onClearFilter: () {
                      _search.clear();
                      setState(() => _showSearch = false);
                      controller.setQuery('');
                      controller.setTab(0);
                    },
                  ),
          ),
          floatingActionButton: _showSettings
              ? null
              : MobileAddFab(
                  controller: controller,
                  duration: fabDuration,
                ),
          bottomNavigationBar: ListenableBuilder(
            listenable: controller,
            builder: (context, _) {
              final stats = controller.snapshot?.stats ?? const GlobalStats();
              final currentNav = _showSettings ? 1 : 0;
              return DecoratedBox(
                decoration: BoxDecoration(
                  border: Border(
                    top: BorderSide(
                      color: semantics.subtleBorder,
                      width: 1,
                    ),
                  ),
                ),
                child: NavigationBar(
                  selectedIndex: currentNav,
                  onDestinationSelected: (index) {
                    triggerMobileSelectionHaptic(controller);
                    setState(() => _showSettings = index == 1);
                  },
                  destinations: [
                    NavigationDestination(
                      icon: mobileTabBadgeIcon(Icons.download_outlined, stats.activeCount),
                      selectedIcon: mobileTabBadgeIcon(Icons.download_rounded, stats.activeCount),
                      label: 'Downloads',
                    ),
                    const NavigationDestination(
                      icon: Icon(Icons.settings_outlined),
                      selectedIcon: Icon(Icons.settings_rounded),
                      label: 'Settings',
                    ),
                  ],
                ),
              );
            },
          ),
        );

        return ValueListenableBuilder<bool>(
          valueListenable: _hasActiveTasks,
          builder: (context, hasActiveTasks, child) => PopScope(
            canPop: !Platform.isAndroid || _showSettings || !hasActiveTasks,
            onPopInvokedWithResult: (didPop, _) {
              if (!didPop && Platform.isAndroid && !_showSettings && hasActiveTasks) {
                AndroidRuntime.moveToBackground();
              }
            },
            child: child!,
          ),
          child: scaffold,
        );
      },
    );
  }
}
