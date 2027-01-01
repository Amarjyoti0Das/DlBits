import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/android_runtime.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/labeled_field.dart';
import '../../widgets/common/motion.dart';
import 'settings_actions.dart';
import 'settings_form_controller.dart';
import 'settings_widgets.dart';

class SettingsServerSection extends StatelessWidget {
  const SettingsServerSection({
    super.key,
    required this.controller,
    required this.form,
    required this.onClose,
  });

  final DlBitsController controller;
  final SettingsFormController form;
  final VoidCallback onClose;

  Widget _engineTile(BuildContext context, String name, bool ok, String msg) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final color = ok ? semantics.success : scheme.error;
    final statusText = msg.trim().isNotEmpty ? msg.trim() : (ok ? 'Ready' : 'Unavailable');
    final tip = '$name: $statusText';

    return Tooltip(
      message: tip,
      child: Container(
        padding: const EdgeInsets.symmetric(
          horizontal: DlBitsSpacing.md,
          vertical: DlBitsSpacing.sm,
        ),
        decoration: BoxDecoration(
          color: scheme.surfaceContainerHighest.withValues(alpha: 0.35),
          borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          border: Border.all(color: semantics.subtleBorder, width: 1),
        ),
        child: Row(
          children: [
            Icon(
              ok ? Icons.check_circle_rounded : Icons.error_outline_rounded,
              size: DlBitsIconSizes.sm,
              color: color,
            ),
            const SizedBox(width: DlBitsSpacing.sm),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    name,
                    maxLines: 1,
                    softWrap: false,
                    overflow: TextOverflow.ellipsis,
                    style: text.labelMedium?.copyWith(
                      color: scheme.onSurface,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  Text(
                    statusText,
                    maxLines: 1,
                    softWrap: false,
                    overflow: TextOverflow.ellipsis,
                    style: text.bodySmall?.copyWith(
                      color: ok ? scheme.onSurfaceVariant : scheme.error,
                      fontFeatures: const [FontFeature.tabularFigures()],
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _actionRow(
    BuildContext context, {
    required IconData icon,
    required String title,
    required String subtitle,
    required String buttonLabel,
    required VoidCallback onPressed,
  }) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    return Row(
      children: [
        Icon(icon, size: DlBitsIconSizes.md, color: scheme.onSurfaceVariant),
        const SizedBox(width: DlBitsSpacing.md),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(title, style: text.bodyMedium?.copyWith(fontWeight: FontWeight.w600)),
              Text(subtitle, style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant)),
            ],
          ),
        ),
        const SizedBox(width: DlBitsSpacing.sm),
        OutlinedButton(onPressed: onPressed, child: Text(buttonLabel)),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final subtle = semantics.subtleBorder;
    final health = controller.health;
    final bind = health?.bind ?? '';
    final engines = controller.snapshot?.health;
    final isRemote = controller.mode == ConnectionMode.remote;
    final statusColor = isRemote ? scheme.primary : semantics.success;

    Future<void> openRemoteSetup() {
      return showRemoteServerSetupDialog(
        context,
        controller: controller,
        form: form,
        onClose: onClose,
      );
    }

    Future<void> reconnect() async {
      form.cancelAutoSave();
      if (form.computeDirty()) {
        await form.save(silent: true);
      }
      if (!context.mounted) {
        return;
      }
      controller.reconnect();
      showAppToast(context, 'Reconnecting...');
    }

    final secretHelper = form.clearExternalRpcSecret
        ? 'Will clear saved secret on save'
        : form.initial.externalRpcSecretSet
            ? 'Secret saved. Leave blank to keep.'
            : null;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SettingsCard(
          children: [
            Row(
              children: [
                Container(
                  width: 36,
                  height: 36,
                  decoration: BoxDecoration(
                    color: scheme.primaryContainer.withValues(alpha: 0.55),
                    borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                    border: Border.all(color: scheme.primary.withValues(alpha: 0.2), width: 1),
                  ),
                  child: Icon(
                    isRemote ? Icons.cloud_done_rounded : Icons.dns_rounded,
                    size: DlBitsIconSizes.md,
                    color: scheme.primary,
                  ),
                ),
                const SizedBox(width: DlBitsSpacing.md),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text('Server', style: text.titleSmall),
                      const SizedBox(height: DlBitsSpacing.xxs),
                      Text(
                        isRemote && controller.url.isNotEmpty
                            ? controller.url
                            : 'Managed background service',
                        maxLines: 1,
                        softWrap: false,
                        overflow: TextOverflow.ellipsis,
                        style: text.bodySmall?.copyWith(
                          color: scheme.onSurfaceVariant,
                          fontFamily: isRemote ? 'monospace' : null,
                          fontFamilyFallback: isRemote ? DlBitsTextStyles.monoFallback : null,
                        ),
                      ),
                    ],
                  ),
                ),
                const SizedBox(width: DlBitsSpacing.sm),
                Container(
                  padding: const EdgeInsets.symmetric(
                    horizontal: DlBitsSpacing.sm,
                    vertical: DlBitsSpacing.xs,
                  ),
                  decoration: BoxDecoration(
                    color: statusColor.withValues(alpha: 0.12),
                    borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                    border: Border.all(color: statusColor.withValues(alpha: 0.28), width: 1),
                  ),
                  child: Text(
                    isRemote ? 'Remote' : 'Local daemon',
                    maxLines: 1,
                    softWrap: false,
                    style: text.labelSmall?.copyWith(
                      color: statusColor,
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                ),
              ],
            ),
            const SizedBox(height: DlBitsSpacing.md),
            Divider(height: 1, color: subtle),
            const SizedBox(height: DlBitsSpacing.md),
            Text(
              'ENGINES',
              style: text.labelSmall?.copyWith(
                color: scheme.onSurfaceVariant,
                fontWeight: FontWeight.w700,
                letterSpacing: 0.6,
              ),
            ),
            const SizedBox(height: DlBitsSpacing.sm),
            LayoutBuilder(
              builder: (context, constraints) {
                final tiles = [
                  _engineTile(
                    context,
                    'aria2c',
                    engines?.aria2Available ?? false,
                    engines?.aria2Message ?? '',
                  ),
                  _engineTile(
                    context,
                    'yt-dlp',
                    engines?.ytDlpAvailable ?? false,
                    engines?.ytDlpMessage ?? '',
                  ),
                  _engineTile(
                    context,
                    'ffmpeg',
                    engines?.ffmpegAvailable ?? false,
                    engines?.ffmpegMessage ?? '',
                  ),
                ];
                if (constraints.maxWidth >= 420) {
                  return Row(
                    children: [
                      Expanded(child: tiles[0]),
                      const SizedBox(width: DlBitsSpacing.sm),
                      Expanded(child: tiles[1]),
                      const SizedBox(width: DlBitsSpacing.sm),
                      Expanded(child: tiles[2]),
                    ],
                  );
                }
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    tiles[0],
                    const SizedBox(height: DlBitsSpacing.sm),
                    tiles[1],
                    const SizedBox(height: DlBitsSpacing.sm),
                    tiles[2],
                  ],
                );
              },
            ),
            if (bind.isNotEmpty) ...[
              const SizedBox(height: DlBitsSpacing.md),
              Divider(height: 1, color: subtle),
              const SizedBox(height: DlBitsSpacing.sm),
              Row(
                children: [
                  Text('Bind', style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant)),
                  const SizedBox(width: DlBitsSpacing.sm),
                  Expanded(
                    child: Text(
                      bind,
                      textAlign: TextAlign.end,
                      maxLines: 1,
                      softWrap: false,
                      overflow: TextOverflow.ellipsis,
                      style: text.bodySmall?.copyWith(
                        color: scheme.onSurface,
                        fontFamily: 'monospace',
                        fontFamilyFallback: DlBitsTextStyles.monoFallback,
                        fontFeatures: const [FontFeature.tabularFigures()],
                      ),
                    ),
                  ),
                  const SizedBox(width: DlBitsSpacing.xs),
                  IconButton(
                    tooltip: 'Copy bind address',
                    visualDensity: VisualDensity.compact,
                    padding: EdgeInsets.zero,
                    constraints: const BoxConstraints(minWidth: 28, minHeight: 28),
                    icon: Icon(
                      Icons.content_copy_rounded,
                      size: DlBitsIconSizes.xs,
                      color: scheme.onSurfaceVariant,
                    ),
                    onPressed: () async {
                      if (controller.hapticFeedback) {
                        HapticFeedback.selectionClick();
                      }
                      await Clipboard.setData(ClipboardData(text: bind));
                      if (!context.mounted) {
                        return;
                      }
                      showAppToast(context, 'Bind address copied');
                    },
                  ),
                ],
              ),
            ],
            const SizedBox(height: DlBitsSpacing.md),
            Divider(height: 1, color: subtle),
            const SizedBox(height: DlBitsSpacing.md),
            Wrap(
              spacing: DlBitsSpacing.sm,
              runSpacing: DlBitsSpacing.sm,
              crossAxisAlignment: WrapCrossAlignment.center,
              children: [
                if (isRemote) ...[
                  FilledButton.icon(
                    onPressed: () {
                      onClose();
                      controller.connectLocalManaged();
                    },
                    icon: const Icon(Icons.dns_rounded, size: DlBitsIconSizes.sm),
                    label: const Text('Use Local'),
                  ),
                  OutlinedButton.icon(
                    onPressed: openRemoteSetup,
                    icon: const Icon(Icons.edit_outlined, size: DlBitsIconSizes.sm),
                    label: const Text('Edit Remote'),
                  ),
                ] else
                  FilledButton.tonalIcon(
                    onPressed: openRemoteSetup,
                    icon: const Icon(Icons.cloud_outlined, size: DlBitsIconSizes.sm),
                    label: const Text('Connect Remote'),
                  ),
                OutlinedButton.icon(
                  onPressed: reconnect,
                  icon: const Icon(Icons.refresh_rounded, size: DlBitsIconSizes.sm),
                  label: const Text('Reconnect'),
                ),
              ],
            ),
          ],
        ),
        const SizedBox(height: DlBitsSpacing.md),
        SettingsCard(
          children: [
            Text('External aria2c', style: text.titleSmall),
            const SizedBox(height: DlBitsSpacing.xxs),
            Text(
              'Leave blank to use the built-in aria2c.',
              style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
            ),
            const SizedBox(height: DlBitsSpacing.md),
            LabeledField(
              label: DlBitsLabels.externalRpcUrl,
              child: TextField(
                controller: form.externalRpcUrl,
                decoration: InputDecoration(
                  hintText: 'http://127.0.0.1:6800/jsonrpc',
                  errorText: form.externalRpcUrlError,
                ),
              ),
            ),
            const SizedBox(height: DlBitsSpacing.md),
            LabeledField(
              label: DlBitsLabels.externalRpcSecret,
              helper: secretHelper,
              child: TextField(
                controller: form.externalRpcSecret,
                obscureText: true,
                onChanged: (value) {
                  if (value.trim().isNotEmpty && form.clearExternalRpcSecret) {
                    form.setClearExternalRpcSecret(false);
                  }
                },
                decoration: InputDecoration(
                  hintText: form.clearExternalRpcSecret
                      ? 'Will clear on save'
                      : form.initial.externalRpcSecretSet
                          ? 'Saved'
                          : 'Optional',
                  suffixIcon: (form.initial.externalRpcSecretSet && !form.clearExternalRpcSecret)
                      ? IconButton(
                          tooltip: 'Clear saved RPC secret',
                          icon: const Icon(Icons.close_rounded, size: DlBitsIconSizes.sm),
                          onPressed: () {
                            form.externalRpcSecret.clear();
                            form.setClearExternalRpcSecret(true, saveImmediately: true);
                          },
                        )
                      : null,
                ),
              ),
            ),
          ],
        ),
        const SizedBox(height: DlBitsSpacing.md),
        SettingsCard(
          children: [
            Text('System', style: text.titleSmall),
            const SizedBox(height: DlBitsSpacing.md),
            if (Platform.isAndroid) ...[
              _actionRow(
                context,
                icon: Icons.battery_saver_rounded,
                title: 'Unrestricted battery',
                subtitle: 'Keep background downloads running',
                buttonLabel: 'Allow',
                onPressed: () async {
                  final alreadyExempt = await AndroidRuntime.requestBatteryExemption();
                  if (!context.mounted) {
                    return;
                  }
                  if (alreadyExempt) {
                    showAppToast(context, 'Already unrestricted');
                  }
                },
              ),
              const SizedBox(height: DlBitsSpacing.md),
              Divider(height: 1, color: subtle),
              const SizedBox(height: DlBitsSpacing.md),
            ],
            _actionRow(
              context,
              icon: Icons.restart_alt_rounded,
              title: 'Reset UI preferences',
              subtitle: 'Restore defaults and toggles',
              buttonLabel: 'Reset',
              onPressed: () async {
                final confirmed = await confirmSettingsReset(
                  context,
                  title: 'Reset UI preferences?',
                  message: 'Restore default theme, layout, and feedback toggles?',
                );
                if (!confirmed || !context.mounted) {
                  return;
                }
                controller.setThemeMode(ThemeMode.system);
                controller.setCompactCards(false);
                controller.setShowSpeedMeters(true);
                controller.setHapticFeedback(true);
                controller.setConfirmBeforeClear(true);
                controller.setDefaultEngine(AppDefaults.engine);
                controller.setDefaultQualityPreset(AppDefaults.preset);
                form.notifyPreferenceChanged();
                showAppToast(context, 'UI preferences reset');
              },
            ),
          ],
        ),
      ],
    );
  }
}
