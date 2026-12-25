import 'package:flutter/material.dart';

import '../../../state/android_runtime.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/dialog_header.dart';
import '../../widgets/common/motion.dart';

Future<bool> promptUpdateYtDlp(
  BuildContext context,
  DlBitsController controller, {
  bool startup = false,
}) async {
  final channel = startup ? YtDlpChannels.stable : controller.ytDlpChannel;
  final confirmed = await showDialog<bool>(
    context: context,
    barrierDismissible: !startup,
    builder: (dialogCtx) {
      return AlertDialog(
        insetPadding: DlBitsDialogMetrics.insetPadding,
        titlePadding: DlBitsDialogMetrics.titlePadding,
        contentPadding: DlBitsDialogMetrics.contentPadding,
        actionsPadding: DlBitsDialogMetrics.actionsPadding,
        title: DlBitsDialogTitle(
          icon: Icons.system_update_rounded,
          title: startup ? 'Update yt-dlp recommended' : 'Update yt-dlp',
          onClose: startup ? null : () => Navigator.of(dialogCtx).pop(false),
        ),
        content: Text(
          startup
              ? 'The bundled yt-dlp version is outdated and downloads may fail until you update to the latest stable release.'
              : 'Update yt-dlp to the latest $channel release?',
        ),
        actions: [
          DlBitsDialogActions(
            cancelLabel: startup ? 'Later' : 'Cancel',
            onCancel: () => Navigator.of(dialogCtx).pop(false),
            confirmLabel: 'Update',
            onConfirm: () => Navigator.of(dialogCtx).pop(true),
          ),
        ],
      );
    },
  );
  if (confirmed != true || !context.mounted) {
    return false;
  }
  if (startup && controller.ytDlpChannel != YtDlpChannels.stable) {
    await controller.setYtDlpChannel(YtDlpChannels.stable);
    if (!context.mounted) {
      return false;
    }
  }
  final navigator = Navigator.of(context, rootNavigator: true);
  var progressOpen = true;
  showDialog<void>(
    context: context,
    barrierDismissible: false,
    useRootNavigator: true,
    builder: (progressCtx) {
      return PopScope(
        canPop: false,
        child: AlertDialog(
          insetPadding: DlBitsDialogMetrics.insetPadding,
          titlePadding: DlBitsDialogMetrics.titlePadding,
          contentPadding: const EdgeInsets.fromLTRB(20, 14, 20, 20),
          title: DlBitsDialogTitle(
            icon: Icons.downloading_rounded,
            title: 'Updating yt-dlp ($channel)',
          ),
          content: const Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('Downloading the latest release. Please keep the app open.'),
              SizedBox(height: 16),
              ClipRRect(
                borderRadius: BorderRadius.all(Radius.circular(DlBitsRadii.pill)),
                child: LinearProgressIndicator(minHeight: 7),
              ),
            ],
          ),
        ),
      );
    },
  ).whenComplete(() => progressOpen = false);

  String msg;
  try {
    msg = await controller.updateYtDlp(nightly: channel == YtDlpChannels.nightly);
  } finally {
    if (progressOpen && navigator.mounted) {
      navigator.pop();
    }
  }
  if (context.mounted) {
    showAppToast(context, msg);
  }
  return msg.toLowerCase().contains('updated') || msg.toLowerCase().contains('up to date');
}
