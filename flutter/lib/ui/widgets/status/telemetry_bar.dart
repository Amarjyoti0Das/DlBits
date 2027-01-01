import 'dart:io';

import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../core/format.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import 'engine_status_sheet.dart';

class TelemetryBar extends StatelessWidget {
  const TelemetryBar({
    super.key,
    required this.controller,
    required this.onOpenPalette,
  });

  final DlBitsController controller;
  final VoidCallback onOpenPalette;

  String _hostLabel(DlBitsController controller) {
    if (controller.mode == ConnectionMode.localManaged) {
      return 'Local Daemon';
    }
    final uri = Uri.tryParse(controller.url);
    if (uri != null && uri.host.isNotEmpty) {
      return uri.hasPort ? '${uri.host}:${uri.port}' : uri.host;
    }
    return 'Remote';
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final shortcutLabel = Platform.isMacOS ? '\u2318K' : 'Ctrl+K';

    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final health = controller.snapshot?.health ?? const EngineHealth();
        final stats = controller.snapshot?.stats ?? const GlobalStats();
        final connected = controller.status == ConnectionStatus.connected;
        final connColor = connected ? semantics.success : semantics.danger;

        return Container(
          height: DlBitsBreakpoints.telemetryBarHeight,
          padding: const EdgeInsets.symmetric(horizontal: DlBitsSpacing.md),
          decoration: BoxDecoration(
            color: scheme.surfaceContainerLow,
            border: Border(
              top: BorderSide(color: semantics.subtleBorder, width: 1),
            ),
          ),
          child: Row(
            children: [
              Tooltip(
                message: connected ? 'Connected' : 'Disconnected',
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    Container(
                      width: 6,
                      height: 6,
                      decoration: BoxDecoration(
                        color: connColor,
                        shape: BoxShape.circle,
                      ),
                    ),
                    const SizedBox(width: 6),
                    Text(
                      _hostLabel(controller),
                      style: DlBitsTextStyles.monoMetricSubtle(scheme.onSurfaceVariant),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: DlBitsSpacing.md),
              SizedBox(
                height: 14,
                child: VerticalDivider(width: 1, thickness: 1, color: semantics.subtleBorder),
              ),
              const SizedBox(width: DlBitsSpacing.sm),
              _EnginePill(
                label: 'aria2c',
                available: health.aria2Available,
                color: semantics.engineAria2,
                onTap: () => showEngineStatusSheet(context, health, controller: controller),
              ),
              const SizedBox(width: 6),
              _EnginePill(
                label: 'yt-dlp',
                available: health.ytDlpAvailable,
                color: semantics.engineYtDlp,
                onTap: () => showEngineStatusSheet(context, health, controller: controller),
              ),
              const SizedBox(width: 6),
              _EnginePill(
                label: 'ffmpeg',
                available: health.ffmpegAvailable,
                color: semantics.success,
                optional: true,
                onTap: () => showEngineStatusSheet(context, health, controller: controller),
              ),
              const Spacer(),
              if (stats.activeCount > 0 || stats.queuedCount > 0 || stats.failedCount > 0) ...[
                Text(
                  '${stats.activeCount}R \u00b7 ${stats.queuedCount}Q'
                  '${stats.failedCount > 0 ? ' \u00b7 ${stats.failedCount}F' : ''}',
                  style: DlBitsTextStyles.monoMetric(
                    stats.failedCount > 0 ? semantics.danger : scheme.onSurfaceVariant,
                  ),
                ),
                const SizedBox(width: DlBitsSpacing.md),
              ],
              if (controller.showSpeedMeters) ...[
                SizedBox(
                  width: 82,
                  child: Text(
                    '\u2193 ${formatSpeed(stats.downloadSpeed)}',
                    textAlign: TextAlign.right,
                    maxLines: 1,
                    overflow: TextOverflow.clip,
                    style: DlBitsTextStyles.monoMetric(
                      stats.downloadSpeed > 0 ? semantics.success : scheme.onSurfaceVariant,
                    ),
                  ),
                ),
                const SizedBox(width: DlBitsSpacing.sm),
                SizedBox(
                  width: 78,
                  child: Text(
                    '\u2191 ${formatSpeed(stats.uploadSpeed)}',
                    textAlign: TextAlign.right,
                    maxLines: 1,
                    overflow: TextOverflow.clip,
                    style: DlBitsTextStyles.monoMetric(
                      stats.uploadSpeed > 0 ? semantics.engineAria2 : scheme.onSurfaceVariant,
                    ),
                  ),
                ),
                const SizedBox(width: DlBitsSpacing.md),
              ],
              InkWell(
                borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                onTap: onOpenPalette,
                child: Container(
                  padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                  decoration: BoxDecoration(
                    color: scheme.surfaceContainerHigh,
                    borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                    border: Border.all(color: semantics.subtleBorder, width: 1),
                  ),
                  child: Text(
                    '$shortcutLabel Commands',
                    style: DlBitsTextStyles.monoKeyCap(scheme.onSurfaceVariant),
                  ),
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}

class _EnginePill extends StatelessWidget {
  const _EnginePill({
    required this.label,
    required this.available,
    required this.color,
    required this.onTap,
    this.optional = false,
  });

  final String label;
  final bool available;
  final Color color;
  final VoidCallback onTap;
  final bool optional;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final dotColor = available
        ? color
        : (optional ? scheme.onSurfaceVariant.withValues(alpha: 0.5) : semantics.danger);
    return InkWell(
      borderRadius: BorderRadius.circular(DlBitsRadii.badge),
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 2),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              width: 5,
              height: 5,
              decoration: BoxDecoration(
                color: dotColor,
                shape: BoxShape.circle,
              ),
            ),
            const SizedBox(width: 4),
            Text(
              label,
              style: DlBitsTextStyles.monoMetricSubtle(
                available ? scheme.onSurfaceVariant : scheme.onSurfaceVariant.withValues(alpha: 0.65),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
