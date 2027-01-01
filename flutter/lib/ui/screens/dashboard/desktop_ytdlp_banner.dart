import 'package:flutter/material.dart';

import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';

class DesktopYtDlpBanner extends StatefulWidget {
  const DesktopYtDlpBanner({super.key, required this.controller});

  final DlBitsController controller;

  @override
  State<DesktopYtDlpBanner> createState() => _DesktopYtDlpBannerState();
}

class _DesktopYtDlpBannerState extends State<DesktopYtDlpBanner> {
  bool _dismissed = false;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return ListenableBuilder(
      listenable: widget.controller,
      builder: (context, _) {
        final updating = widget.controller.ytDlpUpdating;
        final available = widget.controller.ytDlpUpdateAvailable && !_dismissed;
        if (!updating && !available) {
          return const SizedBox.shrink();
        }
        final latestVersion = widget.controller.ytDlpLatestVersion;
        final message = updating
            ? 'Updating yt-dlp...'
            : latestVersion.isNotEmpty
                ? 'yt-dlp $latestVersion available'
                : 'yt-dlp update available';
        return Container(
          padding: const EdgeInsets.symmetric(
            horizontal: DlBitsSpacing.lg,
            vertical: DlBitsSpacing.xs,
          ),
          decoration: BoxDecoration(
            color: scheme.secondaryContainer.withValues(alpha: 0.55),
            border: Border(
              bottom: BorderSide(
                color: scheme.outlineVariant,
                width: 1,
              ),
            ),
          ),
          child: Row(
            children: [
              if (updating)
                const SizedBox(
                  width: DlBitsIconSizes.sm,
                  height: DlBitsIconSizes.sm,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              else
                const Icon(Icons.system_update_outlined, size: DlBitsIconSizes.sm),
              const SizedBox(width: DlBitsSpacing.sm),
              Expanded(
                child: Text(
                  message,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.labelMedium,
                ),
              ),
              TextButton(
                style: TextButton.styleFrom(visualDensity: VisualDensity.compact),
                onPressed: updating
                    ? null
                    : () async {
                        final msg = await widget.controller.updateYtDlp();
                        if (!context.mounted) {
                          return;
                        }
                        showAppToast(context, msg);
                        final lower = msg.toLowerCase();
                        if (lower.contains('updated') || lower.contains('up to date')) {
                          setState(() => _dismissed = true);
                        }
                      },
                child: Text(updating ? 'Updating...' : DlBitsLabels.updateYtDlp),
              ),
              if (!updating)
                IconButton(
                  tooltip: 'Dismiss',
                  visualDensity: VisualDensity.compact,
                  icon: const Icon(Icons.close, size: DlBitsIconSizes.sm),
                  onPressed: () => setState(() => _dismissed = true),
                ),
            ],
          ),
        );
      },
    );
  }
}
