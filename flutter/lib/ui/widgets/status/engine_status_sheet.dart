import 'dart:io';

import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../state/controller.dart';
import '../../../core/protocol.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';

void showEngineStatusSheet(
  BuildContext context,
  EngineHealth current, {
  DlBitsController? controller,
}) {
  showModalBottomSheet<void>(
    context: context,
    showDragHandle: true,
    builder: (sheetCtx) {
      final scheme = Theme.of(sheetCtx).colorScheme;
      final text = Theme.of(sheetCtx).textTheme;
      return SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(12, 0, 12, 16),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(8, 0, 8, 8),
                child: Text(
                  'Engines',
                  style: text.titleSmall?.copyWith(fontWeight: FontWeight.w700),
                ),
              ),
              ListTile(
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                leading: Icon(
                  current.aria2Available ? Icons.check_circle_rounded : Icons.error_rounded,
                  color: current.aria2Available ? scheme.primary : scheme.error,
                ),
                title: const Text('aria2c'),
                subtitle: Text(
                  current.aria2Message.isNotEmpty
                      ? current.aria2Message
                      : (current.aria2Available ? 'Ready' : 'Unavailable'),
                ),
              ),
              ListTile(
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                leading: Icon(
                  current.ytDlpAvailable ? Icons.check_circle_rounded : Icons.error_rounded,
                  color: current.ytDlpAvailable ? scheme.primary : scheme.error,
                ),
                title: const Text('yt-dlp'),
                subtitle: Text(
                  current.ytDlpMessage.isNotEmpty
                      ? current.ytDlpMessage
                      : (current.ytDlpAvailable ? 'Ready' : 'Unavailable'),
                ),
              ),
              ListTile(
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                leading: Icon(
                  current.ffmpegAvailable ? Icons.check_circle_rounded : Icons.warning_amber_rounded,
                  color: current.ffmpegAvailable ? scheme.primary : scheme.onSurfaceVariant,
                ),
                title: const Text('ffmpeg'),
                subtitle: Text(
                  current.ffmpegMessage.isNotEmpty
                      ? current.ffmpegMessage
                      : (current.ffmpegAvailable ? 'Ready' : 'Unavailable (optional)'),
                ),
              ),
              if (current.historyWarning.isNotEmpty) ...[
                const SizedBox(height: 8),
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 8),
                  child: Container(
                    padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
                    decoration: BoxDecoration(
                      color: scheme.errorContainer,
                      borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                    ),
                    child: Text(
                      current.historyWarning,
                      style: text.bodySmall?.copyWith(color: scheme.onErrorContainer),
                    ),
                  ),
                ),
              ],
              if (controller != null) ...[
                const SizedBox(height: 12),
                Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 8),
                  child: Wrap(
                    spacing: 8,
                    runSpacing: 8,
                    children: [
                      OutlinedButton.icon(
                        onPressed: controller.status == ConnectionStatus.connected
                            ? () async {
                                Navigator.of(sheetCtx).pop();
                                await controller.refreshHealth();
                              }
                            : null,
                        icon: const Icon(Icons.refresh_rounded),
                        label: const Text('Refresh health'),
                      ),
                      if ((!Platform.isAndroid &&
                              controller.status == ConnectionStatus.connected) ||
                          (Platform.isAndroid &&
                              controller.mode == ConnectionMode.localManaged))
                        FilledButton.tonalIcon(
                          onPressed: controller.ytDlpUpdating
                              ? null
                              : () async {
                                  Navigator.of(sheetCtx).pop();
                                  final msg = await controller.updateYtDlp();
                                  if (context.mounted) {
                                    showAppToast(context, msg);
                                  }
                                },
                          icon: controller.ytDlpUpdating
                              ? const SizedBox(
                                  width: 14,
                                  height: 14,
                                  child: CircularProgressIndicator(strokeWidth: 2),
                                )
                              : const Icon(Icons.system_update_outlined),
                          label: Text(
                            controller.ytDlpUpdating ? 'Updating yt-dlp...' : 'Update yt-dlp',
                          ),
                        ),
                    ],
                  ),
                ),
              ],
            ],
          ),
        ),
      );
    },
  );
}

class AppTitleButton extends StatelessWidget {
  const AppTitleButton({
    super.key,
    required this.health,
    this.controller,
  });

  final EngineHealth? health;
  final DlBitsController? controller;

  @override
  Widget build(BuildContext context) {
    final current = health;
    final ctrl = controller;
    final scheme = Theme.of(context).colorScheme;
    final connected = ctrl == null || ctrl.status == ConnectionStatus.connected;
    final hasError = !connected ||
        current == null ||
        !current.aria2Available ||
        !current.ytDlpAvailable ||
        current.historyWarning.isNotEmpty;

    return InkWell(
      borderRadius: BorderRadius.circular(DlBitsRadii.badge),
      onTap: current != null
          ? () => showEngineStatusSheet(context, current, controller: ctrl)
          : null,
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 4),
        child: Text(
          hasError ? '${DlBitsAppIdentity.appName}!' : DlBitsAppIdentity.appName,
          style: hasError ? TextStyle(color: scheme.error) : null,
        ),
      ),
    );
  }
}
