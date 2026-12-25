import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../core/format.dart';
import '../../../theme/theme.dart';
import '../common/motion.dart';
import 'badges.dart';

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
