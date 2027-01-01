import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/status_widgets.dart';

bool needsYtDlpUpdate(DlBitsController controller) {
  return controller.ytDlpUpdateAvailable || controller.ytDlpUpdating;
}

class MobileBannersStrip extends StatelessWidget {
  const MobileBannersStrip({
    super.key,
    required this.controller,
    required this.dismissUpdatePrompt,
    required this.onDismissUpdatePrompt,
  });

  final DlBitsController controller;
  final bool dismissUpdatePrompt;
  final VoidCallback onDismissUpdatePrompt;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);

    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final stats = controller.snapshot?.stats ?? const GlobalStats();
        final showUpdateBanner = Platform.isAndroid &&
            !dismissUpdatePrompt &&
            needsYtDlpUpdate(controller);
        return Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Container(
              decoration: BoxDecoration(
                color: scheme.surface,
                border: Border(
                  bottom: BorderSide(
                    color: semantics.subtleBorder,
                    width: 1,
                  ),
                ),
              ),
              padding: const EdgeInsets.symmetric(
                vertical: DlBitsSpacing.xs + DlBitsSpacing.xxs,
              ),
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
              child: _YtDlpUpdateBanner(
                controller: controller,
                onDismiss: onDismissUpdatePrompt,
              ),
            ),
          ],
        );
      },
    );
  }
}

class _YtDlpUpdateBanner extends StatelessWidget {
  const _YtDlpUpdateBanner({
    required this.controller,
    required this.onDismiss,
  });

  final DlBitsController controller;
  final VoidCallback onDismiss;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final updating = controller.ytDlpUpdating;
    final latestVersion = controller.ytDlpLatestVersion;
    final message = updating
        ? 'Updating yt-dlp...'
        : latestVersion.isNotEmpty
            ? 'yt-dlp $latestVersion available'
            : 'yt-dlp update available';
    return Padding(
      padding: const EdgeInsets.symmetric(
        horizontal: DlBitsSpacing.md,
        vertical: DlBitsSpacing.xxs,
      ),
      child: Card(
        color: scheme.secondaryContainer.withValues(alpha: 0.65),
        child: Padding(
          padding: const EdgeInsets.symmetric(
            horizontal: DlBitsSpacing.md,
            vertical: DlBitsSpacing.xs + DlBitsSpacing.xxs,
          ),
          child: Row(
            children: [
              if (updating)
                const SizedBox(
                  width: DlBitsIconSizes.md,
                  height: DlBitsIconSizes.md,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              else
                const Icon(Icons.system_update_outlined, size: DlBitsIconSizes.md),
              const SizedBox(width: DlBitsSpacing.sm),
              Expanded(
                child: Text(
                  message,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
              TextButton(
                onPressed: updating
                    ? null
                    : () async {
                        final msg = await controller.updateYtDlp();
                        if (context.mounted) {
                          showAppToast(context, msg);
                          final lower = msg.toLowerCase();
                          if (lower.contains('updated') ||
                              lower.contains('up to date')) {
                            onDismiss();
                          }
                        }
                      },
                child: Text(updating ? 'Updating...' : DlBitsLabels.updateYtDlp),
              ),
              if (!updating)
                IconButton(
                  tooltip: 'Dismiss',
                  visualDensity: VisualDensity.compact,
                  icon: const Icon(Icons.close, size: DlBitsIconSizes.md),
                  onPressed: onDismiss,
                ),
            ],
          ),
        ),
      ),
    );
  }
}
