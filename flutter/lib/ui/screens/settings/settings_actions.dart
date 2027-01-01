import 'package:flutter/material.dart';

import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/dialog_header.dart';
import '../../widgets/common/labeled_field.dart';
import 'settings_form_controller.dart';

String themeModeLabel(ThemeMode mode) {
  return switch (mode) {
    ThemeMode.system => 'System',
    ThemeMode.light => 'Light',
    ThemeMode.dark => 'Dark',
  };
}

String externalAria2Notice(DlBitsController controller) {
  final raw = (controller.snapshot?.config.externalRpcUrl ?? '').trim();
  final uri = Uri.tryParse(raw);
  final host = (uri != null && uri.host.isNotEmpty) ? uri.host : raw;
  if (host.isNotEmpty) {
    return 'External aria2 @ $host: global options read-only, RPC fixed.';
  }
  return 'External aria2: global options read-only, RPC fixed.';
}

class SettingsExternalNotice extends StatelessWidget {
  const SettingsExternalNotice({
    super.key,
    required this.controller,
  });

  final DlBitsController controller;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Container(
      margin: const EdgeInsets.only(bottom: 12),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: scheme.secondaryContainer.withValues(alpha: 0.7),
        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
        border: Border.all(color: scheme.outlineVariant, width: 1),
      ),
      child: Row(
        children: [
          Icon(Icons.info_outline_rounded, size: 18, color: scheme.onSecondaryContainer),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              externalAria2Notice(controller),
              style: text.bodySmall?.copyWith(
                color: scheme.onSecondaryContainer,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

Future<void> showRemoteServerSetupDialog(
  BuildContext context, {
  required DlBitsController controller,
  required SettingsFormController form,
  required VoidCallback onClose,
}) async {
  final saved = await showDialog<bool>(
    context: context,
    builder: (dialogCtx) => AlertDialog(
      insetPadding: DlBitsDialogMetrics.insetPadding,
      titlePadding: DlBitsDialogMetrics.titlePadding,
      contentPadding: DlBitsDialogMetrics.contentPadding,
      actionsPadding: DlBitsDialogMetrics.actionsPadding,
      title: DlBitsDialogTitle(
        icon: Icons.dns_outlined,
        title: 'Use Remote Server',
        onClose: () => Navigator.of(dialogCtx).pop(false),
      ),
      content: SizedBox(
        width: 420,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            LabeledField(
              label: 'Server URL',
              child: TextField(
                controller: form.serverUrl,
                decoration: const InputDecoration(
                  hintText: 'http://192.168.1.10:8080',
                ),
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: 'Token',
              child: TextField(
                controller: form.serverToken,
                obscureText: true,
                decoration: const InputDecoration(
                  hintText: 'Optional',
                ),
              ),
            ),
          ],
        ),
      ),
      actions: [
        DlBitsDialogActions(
          cancelLabel: 'Cancel',
          onCancel: () => Navigator.of(dialogCtx).pop(false),
          confirmLabel: 'Connect',
          onConfirm: () => Navigator.of(dialogCtx).pop(true),
        ),
      ],
    ),
  );
  if (!context.mounted) return;
  final url = form.serverUrl.text.trim();
  if (saved == true && url.isNotEmpty) {
    final token = form.serverToken.text.trim();
    onClose();
    controller.connectRemote(url, token: token);
  } else if (saved == true && controller.mode == ConnectionMode.remote) {
    controller.connectLocalManaged();
    form.notifyPreferenceChanged();
  }
}

Future<bool> confirmSettingsReset(
  BuildContext context, {
  required String title,
  required String message,
}) async {
  final confirmed = await showDialog<bool>(
    context: context,
    builder: (dialogCtx) => AlertDialog(
      insetPadding: DlBitsDialogMetrics.insetPadding,
      titlePadding: DlBitsDialogMetrics.titlePadding,
      contentPadding: DlBitsDialogMetrics.contentPadding,
      actionsPadding: DlBitsDialogMetrics.actionsPadding,
      title: DlBitsDialogTitle(
        icon: Icons.restart_alt_rounded,
        title: title,
        onClose: () => Navigator.of(dialogCtx).pop(false),
      ),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: DlBitsBreakpoints.confirmDialogMaxWidth),
        child: Text(
          message,
          style: Theme.of(dialogCtx).textTheme.bodyMedium?.copyWith(
                color: Theme.of(dialogCtx).colorScheme.onSurfaceVariant,
              ),
        ),
      ),
      actions: <Widget>[
        DlBitsDialogActions(
          cancelLabel: 'Cancel',
          onCancel: () => Navigator.of(dialogCtx).pop(false),
          confirmLabel: 'Reset',
          onConfirm: () => Navigator.of(dialogCtx).pop(true),
        ),
      ],
    ),
  );
  return confirmed == true;
}
