import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../core/format.dart';
import '../../../core/protocol_gen.dart';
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
                    progress != null ? DlBitsLabels.merging : '${DlBitsLabels.merging}...',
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

class DownloadProgressRow extends StatelessWidget {
  const DownloadProgressRow({
    super.key,
    required this.barKey,
    required this.progress,
    required this.status,
    required this.showPercent,
    this.fractionDigits = 0,
    this.percentWidth = 44,
    this.percentColor,
  });

  final Key barKey;
  final double progress;
  final String status;
  final bool showPercent;
  final int fractionDigits;
  final double percentWidth;
  final Color? percentColor;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final pct = clampProgress(progress).toStringAsFixed(fractionDigits);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.center,
      children: [
        Expanded(
          child: DownloadProgressBar(
            key: barKey,
            progress: progress,
            status: status,
            height: DlBitsBreakpoints.progressBarHeight,
          ),
        ),
        const SizedBox(width: DlBitsSpacing.sm),
        SizedBox(
          width: percentWidth,
          child: Visibility(
            visible: showPercent,
            maintainSize: true,
            maintainAnimation: true,
            maintainState: true,
            child: Text(
              '$pct%',
              maxLines: 1,
              softWrap: false,
              textAlign: TextAlign.right,
              style: text.labelMedium?.copyWith(
                color: percentColor ?? scheme.onSurface,
                fontWeight: FontWeight.w700,
                fontFeatures: const [FontFeature.tabularFigures()],
              ),
            ),
          ),
        ),
      ],
    );
  }
}

class DownloadProgressBar extends StatelessWidget {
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
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final isDark = Theme.of(context).brightness == Brightness.dark;
    final displayProgress = (clampProgress(progress) / 100.0).clamp(0.0, 1.0);
    final valueColor = status != null
        ? statusColor(status!, scheme, semantics)
        : scheme.primary;
    final isActive = status == JobStatus.active;
    final indeterminate = status == JobStatus.probing ||
        (isActive && displayProgress <= 0.0);
    final inProgressActive = isActive && displayProgress > 0.0 && displayProgress < 1.0;
    final radius = BorderRadius.circular(DlBitsRadii.pill);
    final fillHighlight = Color.lerp(valueColor, scheme.onPrimary, isDark ? 0.30 : 0.22) ?? valueColor;
    final pctLabel = indeterminate ? 'Indeterminate' : '${(displayProgress * 100).round()}%';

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
            height: height,
            width: double.infinity,
            child: indeterminate
                ? LinearProgressIndicator(
                    minHeight: height,
                    color: valueColor,
                    backgroundColor: semantics.progressTrack,
                  )
                : ColoredBox(
                    color: semantics.progressTrack,
                    child: TweenAnimationBuilder<double>(
                      tween: Tween<double>(end: displayProgress),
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
