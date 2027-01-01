import 'package:flutter/material.dart';

import '../../../core/protocol_gen.dart';
import '../../../core/source_classifier.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/status/status_widgets.dart';
import '../add_download/add_download_dialog.dart';
import 'clear_downloads_dialog.dart';
import 'shortcut_cheatsheet_dialog.dart';

class PaletteAction {
  const PaletteAction({
    required this.id,
    required this.group,
    required this.label,
    required this.icon,
    required this.onRun,
    this.shortcut = '',
    this.subtitle = '',
    this.searchTerms = '',
  });

  final String id;
  final String group;
  final String label;
  final IconData icon;
  final VoidCallback onRun;
  final String shortcut;
  final String subtitle;
  final String searchTerms;

  bool matches(String query) {
    if (query.isEmpty) {
      return true;
    }
    final q = query.toLowerCase();
    return label.toLowerCase().contains(q) ||
        group.toLowerCase().contains(q) ||
        subtitle.toLowerCase().contains(q) ||
        searchTerms.toLowerCase().contains(q);
  }
}

List<PaletteAction> buildPaletteActions({
  required BuildContext hostContext,
  required DlBitsController controller,
  required String rawQuery,
  required String modKey,
  required VoidCallback onAddDownload,
  required VoidCallback onToggleInspector,
  required VoidCallback onToggleRail,
  required VoidCallback onToggleSearch,
  required VoidCallback onOpenSettings,
  VoidCallback? onToggleDense,
}) {
  final trimmed = rawQuery.trim();
  final selected = controller.selectedDownload();
  final stats = controller.snapshot?.stats;
  final hasFinished = ((stats?.completedCount ?? 0) + (stats?.failedCount ?? 0)) > 0;
  final hasFailed = (stats?.failedCount ?? 0) > 0;

  final base = <PaletteAction>[
    PaletteAction(
      id: 'add',
      group: 'Actions',
      label: DlBitsLabels.addDownload,
      icon: Icons.add_rounded,
      shortcut: 'N / ${modKey}N',
      searchTerms: 'new url magnet torrent paste',
      onRun: onAddDownload,
    ),
    if (selected != null && (selected.isActive || selected.isQueued))
      PaletteAction(
        id: 'pause_selected',
        group: 'Actions',
        label: '${DlBitsLabels.pause} Selected',
        subtitle: selected.displayTitle,
        icon: Icons.pause_rounded,
        shortcut: 'P',
        onRun: () => controller.pause(selected.id),
      ),
    if (selected != null && selected.isPaused)
      PaletteAction(
        id: 'resume_selected',
        group: 'Actions',
        label: '${DlBitsLabels.resume} Selected',
        subtitle: selected.displayTitle,
        icon: Icons.play_arrow_rounded,
        shortcut: 'P',
        onRun: () => controller.resume(selected.id),
      ),
    if (selected != null && selected.isFailed)
      PaletteAction(
        id: 'retry_selected',
        group: 'Actions',
        label: '${DlBitsLabels.retry} Selected',
        subtitle: selected.displayTitle,
        icon: Icons.replay_rounded,
        shortcut: 'R',
        onRun: () => controller.retry(selected.id),
      ),
    if (hasFailed)
      PaletteAction(
        id: 'retry_all',
        group: 'Actions',
        label: DlBitsLabels.retryFailed,
        icon: Icons.replay_circle_filled_outlined,
        shortcut: 'Shift+R',
        searchTerms: 'retry all failed errors',
        onRun: () => controller.retryAll(),
      ),
    if (hasFinished)
      PaletteAction(
        id: 'clear_finished',
        group: 'Actions',
        label: '${DlBitsLabels.clear} Finished Downloads',
        icon: Icons.clear_all_rounded,
        shortcut: 'Shift+D',
        searchTerms: 'clean remove completed failed',
        onRun: () => confirmClearDownloads(hostContext, controller),
      ),
    if (selected != null) ...[
      PaletteAction(
        id: 'prio_up',
        group: 'Actions',
        label: 'Move Priority Up',
        subtitle: selected.displayTitle,
        icon: Icons.arrow_upward_rounded,
        shortcut: 'Shift+K',
        searchTerms: 'queue priority higher up',
        onRun: () => controller.setPriority(selected.id, -1),
      ),
      PaletteAction(
        id: 'prio_down',
        group: 'Actions',
        label: 'Move Priority Down',
        subtitle: selected.displayTitle,
        icon: Icons.arrow_downward_rounded,
        shortcut: 'Shift+J',
        searchTerms: 'queue priority lower down',
        onRun: () => controller.setPriority(selected.id, 1),
      ),
    ],
    PaletteAction(
      id: 'toggle_search',
      group: 'View',
      label: 'Toggle Search',
      icon: Icons.search_rounded,
      shortcut: '${modKey}F',
      onRun: onToggleSearch,
    ),
    PaletteAction(
      id: 'toggle_inspector',
      group: 'View',
      label: 'Toggle Inspector Pane',
      icon: Icons.view_sidebar_outlined,
      shortcut: '${modKey}I',
      searchTerms: 'details panel sidebar right',
      onRun: onToggleInspector,
    ),
    PaletteAction(
      id: 'toggle_rail',
      group: 'View',
      label: 'Toggle Navigation Rail',
      icon: Icons.dock_rounded,
      shortcut: '${modKey}B',
      searchTerms: 'collapse expand sidebar left',
      onRun: onToggleRail,
    ),
    if (onToggleDense != null)
      PaletteAction(
        id: 'toggle_density',
        group: 'View',
        label: 'Toggle Row Density (Pro / Dense)',
        icon: Icons.view_agenda_outlined,
        shortcut: 'Shift+V',
        searchTerms: 'layout compact dense pro two line',
        onRun: onToggleDense,
      ),
    PaletteAction(
      id: 'cycle_engine_filter',
      group: 'View',
      label: 'Cycle Engine Filter',
      subtitle: controller.engineFilter ?? 'All engines',
      icon: Icons.filter_alt_outlined,
      shortcut: 'f',
      searchTerms: 'engine aria2c yt-dlp filter',
      onRun: () {
        final next = switch (controller.engineFilter) {
          null => 'aria2c',
          'aria2c' => 'yt-dlp',
          _ => null,
        };
        controller.setEngineFilter(next);
      },
    ),
    PaletteAction(
      id: 'select_all',
      group: 'Actions',
      label: 'Select All Visible',
      icon: Icons.select_all_rounded,
      shortcut: '${modKey}A',
      searchTerms: 'multi select batch all',
      onRun: controller.selectAllVisible,
    ),
    PaletteAction(
      id: 'refresh',
      group: 'Actions',
      label: 'Reconnect / Refresh',
      icon: Icons.refresh_rounded,
      shortcut: '${modKey}R',
      onRun: () => controller.reconnect(),
    ),
    PaletteAction(
      id: 'settings',
      group: 'Navigation',
      label: 'Open Settings',
      icon: Icons.settings_outlined,
      shortcut: '$modKey,',
      searchTerms: 'preferences config theme',
      onRun: onOpenSettings,
    ),
    for (final (tabId, label, _, icon) in dashboardTabs)
      PaletteAction(
        id: 'tab_$tabId',
        group: 'Navigation',
        label: 'View $label',
        icon: icon,
        shortcut: '${tabId + 1}',
        searchTerms: 'tab filter switch',
        onRun: () => controller.setTab(tabId),
      ),
    PaletteAction(
      id: 'shortcuts',
      group: 'Navigation',
      label: DlBitsLabels.shortcuts,
      icon: Icons.keyboard_rounded,
      shortcut: '?',
      searchTerms: 'keys keybindings cheatsheet help',
      onRun: () => showShortcutCheatsheetDialog(hostContext),
    ),
    PaletteAction(
      id: 'theme_cycle',
      group: 'Appearance',
      label: 'Cycle Theme Preset',
      subtitle: 'Current: ${controller.effectiveTheme}',
      icon: Icons.palette_outlined,
      searchTerms: 'dark light color preset',
      onRun: () {
        final idx = themePresets.indexOf(controller.effectiveTheme);
        final next = themePresets[(idx + 1) % themePresets.length];
        controller.setPreviewTheme(next);
      },
    ),
  ];

  final filtered = base.where((a) => a.matches(trimmed)).toList();

  if (trimmed.isNotEmpty) {
    final q = trimmed.toLowerCase();
    final downloads = controller.snapshot?.downloads ?? const [];
    var added = 0;
    for (final dl in downloads) {
      if (dl.displayTitle.toLowerCase().contains(q) ||
          dl.source.toLowerCase().contains(q) ||
          dl.id.toLowerCase().contains(q)) {
        filtered.add(
          PaletteAction(
            id: 'jump_${dl.id}',
            group: 'Downloads',
            label: dl.displayTitle,
            subtitle: '${dl.engine} - ${dl.status}',
            icon: Icons.arrow_forward_rounded,
            onRun: () {
              controller.setTab(0);
              controller.setEngineFilter(null);
              controller.select(dl.id);
            },
          ),
        );
        added++;
        if (added >= 6) {
          break;
        }
      }
    }
  }

  if (trimmed.isNotEmpty) {
    final detected = classifyInput(trimmed, controller.defaultEngine);
    if (detected.state == InputState.single || detected.state == InputState.batch) {
      filtered.insert(
        0,
        PaletteAction(
          id: 'quick_add_url',
          group: 'Quick Add',
          label: 'Add "$trimmed"',
          subtitle: detected.isMedia
              ? 'Route to yt-dlp'
              : (detected.state == InputState.batch
                  ? 'Batch (${detected.entryCount} items)'
                  : 'Route to aria2c'),
          icon: Icons.download_rounded,
          shortcut: '\u21b5',
          onRun: () => openAddDialog(hostContext, controller, initialInput: trimmed),
        ),
      );
    }
  }

  return filtered;
}
