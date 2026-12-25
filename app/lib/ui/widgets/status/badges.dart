import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../theme/theme.dart';
import '../common/motion.dart';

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
