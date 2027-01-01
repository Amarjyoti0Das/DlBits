import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/common/delete_download_dialog.dart';
import '../common/motion.dart';
import '../status/sparkline.dart';
import 'inspector_files_section.dart';
import 'inspector_metadata_section.dart';
import 'inspector_sections.dart';
import 'inspector_subfiles_section.dart';

class InspectorPane extends StatefulWidget {
  const InspectorPane({
    super.key,
    required this.controller,
    required this.item,
    this.initialTab = 0,
    this.tabRequestId = 0,
    this.showHeaderActions = true,
  });

  final DlBitsController controller;
  final DownloadItem item;
  final int initialTab;
  final int tabRequestId;
  final bool showHeaderActions;

  @override
  State<InspectorPane> createState() => _InspectorPaneState();
}

class _InspectorPaneState extends State<InspectorPane> {
  static const List<IconData> _tabIcons = <IconData>[
    Icons.info_outline_rounded,
    Icons.folder_outlined,
    Icons.show_chart_rounded,
  ];
  static const List<String> _tabs = <String>['Overview', 'Files', DlBitsLabels.activity];
  late int _tabIndex;
  late final PageController _pageController;

  @override
  void initState() {
    super.initState();
    _tabIndex = widget.initialTab.clamp(0, _tabs.length - 1);
    _pageController = PageController(initialPage: _tabIndex);
  }

  @override
  void dispose() {
    _pageController.dispose();
    super.dispose();
  }

  @override
  void didUpdateWidget(covariant InspectorPane oldWidget) {
    super.didUpdateWidget(oldWidget);
    final shouldJump = oldWidget.tabRequestId != widget.tabRequestId ||
        (oldWidget.item.id != widget.item.id &&
            oldWidget.initialTab != widget.initialTab);
    if (shouldJump) {
      final nextTab = widget.initialTab.clamp(0, _tabs.length - 1);
      _tabIndex = nextTab;
      if (_pageController.hasClients) {
        _pageController.jumpToPage(nextTab);
      }
    }
  }

  void _selectTab(int index) {
    final next = index.clamp(0, _tabs.length - 1);
    if (_tabIndex == next) {
      return;
    }
    setState(() => _tabIndex = next);
    if (_pageController.hasClients) {
      final duration = DlBitsMotion.resolve(context, DlBitsMotion.fast);
      if (duration == Duration.zero) {
        _pageController.jumpToPage(next);
      } else {
        _pageController.animateToPage(
          next,
          duration: duration,
          curve: DlBitsMotion.easeOut,
        );
      }
    }
  }

  Future<void> _act(BuildContext context, String id, Future<bool> Function() action) async {
    if (widget.controller.hapticFeedback) {
      HapticFeedback.selectionClick();
    }
    final ok = await action();
    if (!context.mounted || !ok) {
      return;
    }
    showAppToast(context, 'Updated ${shortId(id)}');
  }

  int _tabBadgeCount(DownloadItem current, int index) {
    if (index == 1) {
      return current.subfiles.isNotEmpty ? current.subfiles.length : current.files.length;
    }
    return 0;
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    return ListenableBuilder(
      listenable: widget.controller,
      builder: (context, _) {
        final current = widget.controller.snapshot?.find(widget.item.id) ??
            widget.controller.selectedDownload() ??
            widget.item;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(
                DlBitsSpacing.md,
                DlBitsSpacing.md,
                DlBitsSpacing.md,
                DlBitsSpacing.sm,
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  InspectorHeader(
                    item: current,
                    maxTitleLines: widget.showHeaderActions ? 2 : 3,
                    haptic: widget.controller.hapticFeedback,
                  ),
                  const SizedBox(height: DlBitsSpacing.sm),
                  InspectorProgressSection(item: current),
                  if (widget.showHeaderActions) ...[
                    const SizedBox(height: DlBitsSpacing.sm),
                    InspectorActionsBar(
                      item: current,
                      controller: widget.controller,
                      onAction: (action) => _act(context, current.id, action),
                      onDelete: () => confirmDeleteDownload(context, widget.controller, current),
                    ),
                  ],
                ],
              ),
            ),
            Container(
              padding: const EdgeInsets.symmetric(
                horizontal: DlBitsSpacing.md,
                vertical: DlBitsSpacing.xs,
              ),
              decoration: BoxDecoration(
                color: scheme.surfaceContainerLow,
                border: Border(
                  top: BorderSide(color: semantics.subtleBorder, width: 1),
                  bottom: BorderSide(color: semantics.subtleBorder, width: 1),
                ),
              ),
              child: Container(
                padding: const EdgeInsets.all(2),
                decoration: BoxDecoration(
                  color: scheme.surfaceContainerHigh,
                  borderRadius: BorderRadius.circular(DlBitsRadii.badge + 2),
                ),
                child: Row(
                  children: [
                    for (var i = 0; i < _tabs.length; i++) ...[
                      Expanded(
                        child: _InspectorTabButton(
                          icon: _tabIcons[i],
                          label: _tabs[i],
                          count: _tabBadgeCount(current, i),
                          selected: _tabIndex == i,
                          onTap: () => _selectTab(i),
                        ),
                      ),
                      if (i < _tabs.length - 1) const SizedBox(width: 2),
                    ],
                  ],
                ),
              ),
            ),
            Expanded(
              child: PageView(
                controller: _pageController,
                onPageChanged: (index) {
                  if (_tabIndex != index) {
                    setState(() => _tabIndex = index);
                  }
                },
                children: [
                  for (var i = 0; i < _tabs.length; i++)
                    ListView(
                      key: ValueKey<String>('${current.id}_tab_$i'),
                      padding: const EdgeInsets.all(DlBitsSpacing.md),
                      children: _buildTabContent(context, current, i),
                    ),
                ],
              ),
            ),
          ],
        );
      },
    );
  }

  List<Widget> _buildTabContent(BuildContext context, DownloadItem current, int tabIndex) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    switch (tabIndex) {
      case 2:
        final itemHistory = widget.controller.speedHistoryFor(current.id);
        final samples = itemHistory.isNotEmpty ? itemHistory : widget.controller.speedHistory;
        final logs = current.logTail;
        return [
          _InspectorSparklineCard(
            samples: samples,
            downloadSpeed: current.downloadSpeed,
            uploadSpeed: current.uploadSpeed,
          ),
          const SizedBox(height: DlBitsSpacing.md),
          if (logs.isEmpty)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: DlBitsSpacing.md),
              child: Center(
                child: Text(
                  'No activity logged yet.',
                  style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                ),
              ),
            )
          else
            Container(
              padding: const EdgeInsets.all(DlBitsSpacing.sm),
              decoration: BoxDecoration(
                color: scheme.surfaceContainerLow,
                borderRadius: BorderRadius.circular(DlBitsRadii.panel),
                border: Border.all(
                  color: DlBitsSemanticColors.of(context).subtleBorder,
                  width: 1,
                ),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  for (final line in logs.reversed.take(40))
                    Padding(
                      padding: const EdgeInsets.symmetric(vertical: 2),
                      child: Text(
                        line,
                        style: DlBitsTextStyles.monoMetricSubtle(scheme.onSurfaceVariant),
                      ),
                    ),
                ],
              ),
            ),
        ];
      case 1:
        if (current.subfiles.isEmpty && current.files.isEmpty) {
          return [
            Padding(
              padding: const EdgeInsets.symmetric(vertical: DlBitsSpacing.lg),
              child: Center(
                child: Text(
                  'No files reported yet.',
                  style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                ),
              ),
            ),
          ];
        }
        return [
          if (current.subfiles.isNotEmpty) InspectorSubfilesSection(item: current),
          if (current.subfiles.isNotEmpty && current.files.isNotEmpty)
            const SizedBox(height: DlBitsSpacing.md),
          if (current.files.isNotEmpty)
            InspectorFilesSection(
              item: current,
              haptic: widget.controller.hapticFeedback,
            ),
        ];
      default:
        final itemHistory = widget.controller.speedHistoryFor(current.id);
        final samples = itemHistory.isNotEmpty ? itemHistory : widget.controller.speedHistory;
        final showSparkline = current.isActive || samples.any((s) => s > 0);
        return [
          if (showSparkline) ...[
            _InspectorSparklineCard(
              samples: samples,
              downloadSpeed: current.downloadSpeed,
              uploadSpeed: current.uploadSpeed,
            ),
            const SizedBox(height: DlBitsSpacing.md),
          ],
          InspectorStatsGrid(item: current, twoColumn: true),
          const SizedBox(height: DlBitsSpacing.md),
          InspectorMetadataSection(
            item: current,
            haptic: widget.controller.hapticFeedback,
          ),
        ];
    }
  }
}

class _InspectorTabButton extends StatelessWidget {
  const _InspectorTabButton({
    required this.icon,
    required this.label,
    required this.count,
    required this.selected,
    required this.onTap,
  });

  final IconData icon;
  final String label;
  final int count;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return InkWell(
      borderRadius: BorderRadius.circular(DlBitsRadii.badge),
      onTap: onTap,
      child: AnimatedContainer(
        constraints: const BoxConstraints(minHeight: 38),
        duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
        curve: DlBitsMotion.easeOut,
        alignment: Alignment.center,
        padding: const EdgeInsets.symmetric(horizontal: DlBitsSpacing.xs),
        decoration: BoxDecoration(
          color: selected ? scheme.surface : Colors.transparent,
          borderRadius: BorderRadius.circular(DlBitsRadii.badge),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(
              icon,
              size: DlBitsIconSizes.xs,
              color: selected ? scheme.primary : scheme.onSurfaceVariant,
            ),
            const SizedBox(width: DlBitsSpacing.xxs),
            Flexible(
              child: Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: text.labelSmall?.copyWith(
                  fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
                  color: selected ? scheme.onSurface : scheme.onSurfaceVariant,
                ),
              ),
            ),
            if (count > 0) ...[
              const SizedBox(width: DlBitsSpacing.xs),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1),
                decoration: BoxDecoration(
                  color: selected
                      ? scheme.primary.withValues(alpha: 0.14)
                      : scheme.surfaceContainerHighest,
                  borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                ),
                child: Text(
                  '$count',
                  style: DlBitsTextStyles.metaTag(
                    selected ? scheme.primary : scheme.onSurfaceVariant,
                  ).copyWith(
                    fontWeight: FontWeight.w600,
                    fontFeatures: const [FontFeature.tabularFigures()],
                  ),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _InspectorSparklineCard extends StatelessWidget {
  const _InspectorSparklineCard({
    required this.samples,
    required this.downloadSpeed,
    required this.uploadSpeed,
  });

  final List<int> samples;
  final int downloadSpeed;
  final int uploadSpeed;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    var peakSpeed = 0;
    var positiveSum = 0;
    var positiveCount = 0;
    for (final sample in samples) {
      if (sample > peakSpeed) {
        peakSpeed = sample;
      }
      if (sample > 0) {
        positiveSum += sample;
        positiveCount++;
      }
    }
    final avgSpeed = positiveCount > 0 ? positiveSum ~/ positiveCount : 0;

    return Container(
      padding: const EdgeInsets.all(DlBitsSpacing.md),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(DlBitsRadii.panel),
        border: Border.all(color: semantics.subtleBorder, width: 1),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Text(
                'ACTIVITY',
                style: DlBitsTextStyles.inspectorStatLabel(
                  text.labelSmall,
                  scheme.onSurfaceVariant,
                ),
              ),
              const Spacer(),
              Text(
                '\u2193 ${formatSpeed(downloadSpeed)}',
                style: DlBitsTextStyles.monoMetricSubtle(
                  downloadSpeed > 0 ? semantics.success : scheme.onSurfaceVariant,
                ),
              ),
              if (uploadSpeed > 0) ...[
                const SizedBox(width: DlBitsSpacing.sm),
                Text(
                  '\u2191 ${formatSpeed(uploadSpeed)}',
                  style: DlBitsTextStyles.monoMetricSubtle(semantics.warning),
                ),
              ],
            ],
          ),
          const SizedBox(height: DlBitsSpacing.sm),
          LayoutBuilder(
            builder: (context, constraints) => SpeedSparkline(
              samples: samples,
              width: constraints.maxWidth,
              height: 36,
              color: downloadSpeed > 0 ? semantics.success : scheme.primary,
            ),
          ),
          if (peakSpeed > 0) ...[
            const SizedBox(height: DlBitsSpacing.xs),
            Text(
              'Peak ${formatSpeed(peakSpeed)} \u00b7 Avg ${formatSpeed(avgSpeed)}',
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: text.labelSmall?.copyWith(
                color: scheme.onSurfaceVariant,
                fontFeatures: const [FontFeature.tabularFigures()],
              ),
            ),
          ],
        ],
      ),
    );
  }
}
