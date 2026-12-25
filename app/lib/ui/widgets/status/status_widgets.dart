import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../core/format.dart';
import '../../../theme/theme.dart';
import '../common/motion.dart';

const List<(int, String, String, IconData)> dashboardTabs = <(int, String, String, IconData)>[
  (0, 'All Tasks', 'All', Icons.list_rounded),
  (1, 'Running', 'Run', Icons.downloading_rounded),
  (2, 'Pending', 'Pend', Icons.schedule_rounded),
  (3, 'Completed', 'Done', Icons.check_circle_outline_rounded),
  (4, 'Failed', 'Fail', Icons.error_outline_rounded),
];

Color statusColor(String status, ColorScheme scheme, [DlBitsSemanticColors? semantics]) {
  switch (status) {
    case JobStatus.active:
    case JobStatus.probing:
      return scheme.primary;
    case JobStatus.queued:
      return scheme.onSurfaceVariant;
    case JobStatus.paused:
      return semantics?.paused ?? scheme.tertiary;
    case JobStatus.completed:
      return semantics?.success ?? scheme.primary;
    case JobStatus.failed:
      return semantics?.danger ?? scheme.error;
    case JobStatus.canceled:
      return scheme.onSurfaceVariant;
    default:
      return scheme.onSurfaceVariant;
  }
}

class StatusChip extends StatelessWidget {
  const StatusChip({super.key, required this.status});

  final String status;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final color = statusColor(status, scheme, semantics);
    return AnimatedContainer(
      duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
      curve: DlBitsMotion.easeOut,
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.16),
        borderRadius: BorderRadius.circular(DlBitsRadii.pill),
        border: Border.all(color: color.withValues(alpha: 0.28), width: 1),
      ),
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
        child: AnimatedStateSwitch(
          duration: DlBitsMotion.fast,
          child: Row(
            key: ValueKey<String>(status),
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 6,
                height: 6,
                decoration: BoxDecoration(
                  color: color,
                  shape: BoxShape.circle,
                ),
              ),
              const SizedBox(width: 5),
              Text(
                status.toUpperCase(),
                style: TextStyle(
                  color: color,
                  fontSize: 10.5,
                  fontWeight: FontWeight.w700,
                  letterSpacing: 0.35,
                  height: 1.0,
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class CopyableInfoRow extends StatelessWidget {
  const CopyableInfoRow({
    super.key,
    required this.icon,
    required this.value,
    required this.copyTooltip,
    required this.onCopied,
    this.label,
    this.selectable = false,
    this.monospace = false,
    this.haptic = false,
  });

  final IconData icon;
  final String? label;
  final String value;
  final String copyTooltip;
  final VoidCallback onCopied;
  final bool selectable;
  final bool monospace;
  final bool haptic;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final valueStyle = text.bodySmall?.copyWith(
      color: label != null ? scheme.onSurface : scheme.onSurfaceVariant,
      fontFamily: monospace ? 'monospace' : null,
    );
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: const EdgeInsets.only(top: 2),
          child: Icon(icon, size: 15, color: scheme.onSurfaceVariant),
        ),
        const SizedBox(width: 8),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (label != null) ...[
                Text(
                  label!,
                  style: text.labelSmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                    fontWeight: FontWeight.w600,
                  ),
                ),
                const SizedBox(height: 1),
              ],
              if (selectable)
                SelectableText(value, style: valueStyle, maxLines: 2)
              else
                Text(value, style: valueStyle, maxLines: 2, overflow: TextOverflow.ellipsis),
            ],
          ),
        ),
        if (value.isNotEmpty)
          IconButton(
            tooltip: copyTooltip,
            visualDensity: VisualDensity.compact,
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(minWidth: 28, minHeight: 28),
            icon: Icon(Icons.content_copy_rounded, size: 15, color: scheme.onSurfaceVariant),
            onPressed: () async {
              if (haptic) {
                HapticFeedback.selectionClick();
              }
              await Clipboard.setData(ClipboardData(text: value));
              if (!context.mounted) {
                return;
              }
              onCopied();
            },
          ),
      ],
    );
  }
}

class MetaTag extends StatelessWidget {
  const MetaTag({super.key, required this.text});

  final String text;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 3.5),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerHighest.withValues(alpha: 0.75),
        borderRadius: BorderRadius.circular(DlBitsRadii.pill),
      ),
      child: Text(
        text,
        style: TextStyle(
          color: scheme.onSurfaceVariant,
          fontSize: 10.5,
          fontWeight: FontWeight.w600,
          fontFeatures: const [FontFeature.tabularFigures()],
          height: 1.0,
        ),
      ),
    );
  }
}

class EngineTag extends StatelessWidget {
  const EngineTag({super.key, required this.engine});

  final String engine;

  @override
  Widget build(BuildContext context) {
    if (engine.isEmpty) {
      return const SizedBox.shrink();
    }
    final semantics = DlBitsSemanticColors.of(context);
    final color = engine == EngineName.ytDlp ? semantics.engineYtDlp : semantics.engineAria2;
    final label = engine == EngineName.aria2 ? 'aria2c' : (engine == EngineName.ytDlp ? 'yt-dlp' : engine);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 3.5),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(DlBitsRadii.pill),
        border: Border.all(color: color.withValues(alpha: 0.28), width: 1),
      ),
      child: Text(
        label,
        style: TextStyle(
          color: color,
          fontSize: 11.5,
          fontWeight: FontWeight.w600,
          letterSpacing: 0.2,
        ),
      ),
    );
  }
}

class MergeProgressBanner extends StatelessWidget {
  const MergeProgressBanner({
    super.key,
    required this.visible,
    this.progress,
  });

  final bool visible;
  final double? progress;

  @override
  Widget build(BuildContext context) {
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    return AnimatedReveal(
      visible: visible,
      duration: DlBitsMotion.fast,
      child: Container(
        width: double.infinity,
        margin: const EdgeInsets.only(top: 10),
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
        decoration: BoxDecoration(
          color: semantics.engineYtDlp.withValues(alpha: 0.12),
          borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          border: Border.all(
            color: semantics.engineYtDlp.withValues(alpha: 0.28),
            width: 1,
          ),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Icon(Icons.call_merge_rounded, size: 16, color: semantics.engineYtDlp),
                const SizedBox(width: 6),
                Expanded(
                  child: Text(
                    progress != null ? 'Merging audio & video' : 'Merging audio & video...',
                    style: text.labelMedium?.copyWith(color: semantics.engineYtDlp),
                  ),
                ),
                if (progress != null)
                  Text(
                    '${progress!.round()}%',
                    style: text.labelMedium?.copyWith(
                      color: semantics.engineYtDlp,
                      fontFeatures: const [FontFeature.tabularFigures()],
                    ),
                  ),
              ],
            ),
            const SizedBox(height: 6),
            ClipRRect(
              borderRadius: BorderRadius.circular(DlBitsRadii.pill),
              child: LinearProgressIndicator(
                minHeight: 6,
                value: progress != null ? (progress! / 100.0).clamp(0.0, 1.0) : null,
                color: semantics.engineYtDlp,
                backgroundColor: semantics.progressTrack,
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class DownloadProgress extends StatelessWidget {
  const DownloadProgress({super.key, required this.progress, this.status});

  final double progress;
  final String? status;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final valueColor = status != null ? statusColor(status!, scheme, semantics) : scheme.primary;
    return LinearProgressIndicator(
      value: clampProgress(progress) / 100.0,
      minHeight: 9,
      color: valueColor,
      backgroundColor: semantics.progressTrack,
      borderRadius: BorderRadius.circular(DlBitsRadii.pill),
    );
  }
}

class DownloadProgressBar extends StatefulWidget {
  const DownloadProgressBar({
    super.key,
    required this.progress,
    this.status,
    this.height = 8,
  });

  final double progress;
  final String? status;
  final double height;

  @override
  State<DownloadProgressBar> createState() => _DownloadProgressBarState();
}

class _DownloadProgressBarState extends State<DownloadProgressBar> {
  double _displayProgress = 0.0;

  @override
  void initState() {
    super.initState();
    _displayProgress = (clampProgress(widget.progress) / 100.0).clamp(0.0, 1.0);
  }

  @override
  void didUpdateWidget(covariant DownloadProgressBar oldWidget) {
    super.didUpdateWidget(oldWidget);
    final next = (clampProgress(widget.progress) / 100.0).clamp(0.0, 1.0);
    if (widget.status == JobStatus.active &&
        oldWidget.status == JobStatus.active &&
        next < _displayProgress) {
      return;
    }
    _displayProgress = next;
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final isDark = Theme.of(context).brightness == Brightness.dark;
    final valueColor = widget.status != null
        ? statusColor(widget.status!, scheme, semantics)
        : scheme.primary;
    final isActive = widget.status == JobStatus.active;
    final indeterminate = widget.status == JobStatus.probing ||
        (isActive && _displayProgress <= 0.0);
    final inProgressActive = isActive && _displayProgress > 0.0 && _displayProgress < 1.0;
    final radius = BorderRadius.circular(DlBitsRadii.pill);
    final fillHighlight = Color.lerp(valueColor, scheme.onPrimary, isDark ? 0.30 : 0.22) ?? valueColor;
    final pctLabel = indeterminate ? 'Indeterminate' : '${(_displayProgress * 100).round()}%';

    return Semantics(
      label: 'Download progress',
      value: pctLabel,
      child: DecoratedBox(
        decoration: BoxDecoration(
          borderRadius: radius,
          border: Border.all(
            color: semantics.subtleBorder.withValues(alpha: isDark ? 0.5 : 0.65),
            width: 0.75,
          ),
        ),
        child: ClipRRect(
          borderRadius: radius,
          child: SizedBox(
            height: widget.height,
            width: double.infinity,
            child: indeterminate
                ? LinearProgressIndicator(
                    minHeight: widget.height,
                    color: valueColor,
                    backgroundColor: semantics.progressTrack,
                  )
                : ColoredBox(
                    color: semantics.progressTrack,
                    child: TweenAnimationBuilder<double>(
                      tween: Tween<double>(end: _displayProgress),
                      duration: DlBitsMotion.resolve(context, DlBitsMotion.progress),
                      curve: DlBitsMotion.easeOut,
                      builder: (context, value, child) {
                        final clamped = value.clamp(0.0, 1.0);
                        final factor = clamped > 0.0 && clamped < 0.02 ? 0.02 : clamped;
                        return Align(
                          alignment: Alignment.centerLeft,
                          child: FractionallySizedBox(
                            widthFactor: factor,
                            heightFactor: 1.0,
                            child: child,
                          ),
                        );
                      },
                      child: AnimatedContainer(
                        duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
                        curve: DlBitsMotion.easeOut,
                        decoration: BoxDecoration(
                          borderRadius: radius,
                          color: inProgressActive ? null : valueColor,
                          gradient: inProgressActive
                              ? LinearGradient(
                                  colors: <Color>[valueColor, fillHighlight],
                                )
                              : null,
                          boxShadow: inProgressActive
                              ? <BoxShadow>[
                                  BoxShadow(
                                    color: valueColor.withValues(alpha: isDark ? 0.38 : 0.24),
                                    blurRadius: 6,
                                  ),
                                ]
                              : null,
                        ),
                      ),
                    ),
                  ),
          ),
        ),
      ),
    );
  }
}

IconData statusIcon(String status) {
  switch (status) {
    case JobStatus.active:
    case JobStatus.probing:
      return Icons.downloading_rounded;
    case JobStatus.queued:
      return Icons.schedule_rounded;
    case JobStatus.paused:
      return Icons.pause_circle_outline_rounded;
    case JobStatus.completed:
      return Icons.check_circle_outline_rounded;
    case JobStatus.failed:
      return Icons.error_outline_rounded;
    default:
      return Icons.cancel_outlined;
  }
}


int tabBadgeCount(int tab, GlobalStats? stats) {
  if (stats == null) return 0;
  switch (tab) {
    case 1:
      return stats.activeCount;
    case 2:
      return stats.queuedCount;
    case 3:
      return stats.completedCount;
    case 4:
      return stats.failedCount;
    default:
      return 0;
  }
}

class FilterChipStrip extends StatelessWidget {
  const FilterChipStrip({
    super.key,
    required this.selectedTab,
    required this.onSelected,
    this.stats,
  });

  final int selectedTab;
  final ValueChanged<int> onSelected;
  final GlobalStats? stats;

  @override
  Widget build(BuildContext context) {
    final s = stats;
    final scheme = Theme.of(context).colorScheme;
    return SizedBox(
      height: 50,
      child: ListView.separated(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
        itemCount: dashboardTabs.length,
        separatorBuilder: (_, __) => const SizedBox(width: 8),
        itemBuilder: (context, index) {
          final (tab, label, _, _) = dashboardTabs[index];
          final count = tabBadgeCount(tab, s);
          final selected = selectedTab == tab;
          final text = count > 0 ? '$label ($count)' : label;
          return ChoiceChip(
            showCheckmark: false,
            visualDensity: VisualDensity.compact,
            side: BorderSide(
              color: selected ? scheme.primary.withValues(alpha: 0.45) : scheme.outlineVariant.withValues(alpha: 0.45),
              width: 1,
            ),
            label: Text(text),
            selected: selected,
            onSelected: (_) => onSelected(tab),
          );
        },
      ),
    );
  }
}

class EmptyDownloadsView extends StatelessWidget {
  const EmptyDownloadsView({
    super.key,
    required this.filtered,
    required this.onAdd,
    this.onClearFilter,
  });

  final bool filtered;
  final VoidCallback onAdd;
  final VoidCallback? onClearFilter;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(28),
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 360),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Container(
                width: 76,
                height: 76,
                decoration: BoxDecoration(
                  color: scheme.primaryContainer.withValues(alpha: 0.45),
                  shape: BoxShape.circle,
                  border: Border.all(
                    color: scheme.primary.withValues(alpha: 0.2),
                    width: 1,
                  ),
                ),
                child: Icon(
                  filtered ? Icons.filter_list_off_rounded : Icons.download_for_offline_outlined,
                  size: 36,
                  color: scheme.primary,
                ),
              ),
              const SizedBox(height: 16),
              Text(
                filtered ? 'No matching downloads' : 'No downloads yet',
                style: text.titleMedium?.copyWith(fontWeight: FontWeight.w700),
              ),
              const SizedBox(height: 6),
              Text(
                filtered
                    ? 'Try clearing your search or switching status filter.'
                    : 'Paste a URL, magnet link, or media link to get started.',
                textAlign: TextAlign.center,
                style: text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant),
              ),
              const SizedBox(height: 20),
              if (filtered && onClearFilter != null)
                OutlinedButton.icon(
                  onPressed: onClearFilter,
                  icon: const Icon(Icons.clear_all_rounded),
                  label: const Text('Clear filters'),
                )
              else
                FilledButton.icon(
                  onPressed: onAdd,
                  icon: const Icon(Icons.add_rounded),
                  label: const Text('Add download'),
                ),
            ],
          ),
        ),
      ),
    );
  }
}

class ErrorBanner extends StatelessWidget {
  const ErrorBanner({
    super.key,
    required this.message,
    required this.onDismiss,
  });

  final String? message;
  final VoidCallback onDismiss;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return AnimatedReveal(
      visible: message != null,
      duration: DlBitsMotion.fast,
      child: Container(
        width: double.infinity,
        color: scheme.errorContainer,
        padding: const EdgeInsets.fromLTRB(16, 4, 8, 4),
        child: Row(
          children: [
            Icon(Icons.error_outline_rounded, size: 18, color: scheme.onErrorContainer),
            const SizedBox(width: 8),
            Expanded(
              child: Text(
                message ?? '',
                style: TextStyle(color: scheme.onErrorContainer),
              ),
            ),
            IconButton(
              tooltip: 'Dismiss error',
              visualDensity: VisualDensity.compact,
              icon: Icon(Icons.close_rounded, size: 18, color: scheme.onErrorContainer),
              onPressed: onDismiss,
            ),
          ],
        ),
      ),
    );
  }
}

class SpeedMeters extends StatelessWidget {
  const SpeedMeters({
    super.key,
    required this.downloadSpeed,
    required this.uploadSpeed,
    this.compact = false,
  });

  final int downloadSpeed;
  final int uploadSpeed;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        _SpeedPill(
          icon: '↓',
          speed: downloadSpeed,
          activeColor: scheme.primary,
          activeBg: scheme.primaryContainer.withValues(alpha: 0.72),
          compact: compact,
        ),
        SizedBox(width: compact ? 4 : 6),
        _SpeedPill(
          icon: '↑',
          speed: uploadSpeed,
          activeColor: semantics.success,
          activeBg: semantics.success.withValues(alpha: 0.16),
          compact: compact,
        ),
      ],
    );
  }
}

class _SpeedPill extends StatelessWidget {
  const _SpeedPill({
    required this.icon,
    required this.speed,
    required this.activeColor,
    required this.activeBg,
    this.compact = false,
  });

  final String icon;
  final int speed;
  final Color activeColor;
  final Color activeBg;
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final active = speed > 0;
    final baseStyle = compact
        ? Theme.of(context).textTheme.labelSmall
        : Theme.of(context).textTheme.labelMedium;
    return Container(
      constraints: BoxConstraints(minWidth: compact ? 74 : 92),
      alignment: Alignment.center,
      padding: EdgeInsets.symmetric(horizontal: compact ? 7 : 10, vertical: compact ? 3 : 4),
      decoration: BoxDecoration(
        color: active ? activeBg : scheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(DlBitsRadii.pill),
      ),
      child: Text(
        '$icon ${formatSpeed(speed)}',
        style: baseStyle?.copyWith(
          color: active ? activeColor : scheme.onSurfaceVariant,
          fontWeight: FontWeight.w700,
          fontFeatures: const [FontFeature.tabularFigures()],
        ),
      ),
    );
  }
}
