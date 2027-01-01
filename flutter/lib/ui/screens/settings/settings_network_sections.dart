import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/labeled_field.dart';
import '../../widgets/common/motion.dart';
import 'settings_actions.dart';
import 'settings_form_controller.dart';
import 'settings_widgets.dart';

class SettingsNetworkSection extends StatelessWidget {
  const SettingsNetworkSection({
    super.key,
    required this.controller,
    required this.form,
    required this.externalAria2,
  });

  final DlBitsController controller;
  final SettingsFormController form;
  final bool externalAria2;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    const uaPresets = <(String, String)>[
      ('Default', ''),
      ('Chrome', 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'),
      ('Firefox', 'Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0'),
      ('Mobile', 'Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36'),
    ];
    final currentUA = form.userAgent.text.trim();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (externalAria2) SettingsExternalNotice(controller: controller),
        SettingsCard(
          children: [
            Text('Segmented Downloads (aria2c)', style: text.titleSmall),
            const SizedBox(height: 14),
            ResponsiveFieldPair(
              first: LabeledField(
                label: DlBitsLabels.splitsPerDownload,
                helper: externalAria2
                    ? 'Read-only with external aria2c RPC.'
                    : '1 to ${AppDefaults.maxAria2SplitLimit} segments per file.',
                child: NumericStepperField(
                  controller: form.split,
                  min: 1,
                  max: AppDefaults.maxAria2SplitLimit,
                  enabled: !externalAria2,
                  errorText: form.splitError,
                  onDecrement: () => form.stepNumericField(
                    form.split,
                    delta: -1,
                    min: 1,
                    max: AppDefaults.maxAria2SplitLimit,
                  ),
                  onIncrement: () => form.stepNumericField(
                    form.split,
                    delta: 1,
                    min: 1,
                    max: AppDefaults.maxAria2SplitLimit,
                  ),
                ),
              ),
              second: LabeledField(
                label: DlBitsLabels.connectionsPerServer,
                helper: externalAria2
                    ? 'Read-only with external aria2c RPC.'
                    : '1 to ${AppDefaults.maxAria2ConnPerServerLimit} parallel connections per host.',
                child: NumericStepperField(
                  controller: form.maxConn,
                  min: 1,
                  max: AppDefaults.maxAria2ConnPerServerLimit,
                  enabled: !externalAria2,
                  errorText: form.maxConnError,
                  onDecrement: () => form.stepNumericField(
                    form.maxConn,
                    delta: -1,
                    min: 1,
                    max: AppDefaults.maxAria2ConnPerServerLimit,
                  ),
                  onIncrement: () => form.stepNumericField(
                    form.maxConn,
                    delta: 1,
                    min: 1,
                    max: AppDefaults.maxAria2ConnPerServerLimit,
                  ),
                ),
              ),
            ),
            const SizedBox(height: 10),
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: externalAria2 ? null : form.resetTuningDefaults,
                icon: const Icon(Icons.restart_alt_rounded, size: 18),
                label: const Text('Reset tuning defaults'),
              ),
            ),
          ],
        ),
        const SizedBox(height: 12),
        SettingsCard(
          children: [
            Text('Bandwidth Limits', style: text.titleSmall),
            const SizedBox(height: 14),
            ResponsiveFieldPair(
              first: LabeledField(
                label: DlBitsLabels.downloadSpeedLimit,
                helper: externalAria2
                    ? 'Read-only with external aria2c RPC.'
                    : 'Use 0 for unlimited, or values like 5M / 500K.',
                child: SpeedLimitField(
                  controller: form.downLimit,
                  enabled: !externalAria2,
                  hintText: 'e.g. 5M or 0',
                  errorText: form.downLimitError,
                  onSelectPreset: (value) => form.setSpeedLimit(download: true, value: value),
                ),
              ),
              second: LabeledField(
                label: DlBitsLabels.uploadSpeedLimit,
                helper: externalAria2
                    ? 'Read-only with external aria2c RPC.'
                    : 'Use 0 for unlimited, or values like 2M / 250K.',
                child: SpeedLimitField(
                  controller: form.upLimit,
                  enabled: !externalAria2,
                  hintText: 'e.g. 2M or 0',
                  errorText: form.upLimitError,
                  onSelectPreset: (value) => form.setSpeedLimit(download: false, value: value),
                ),
              ),
            ),
            const SizedBox(height: 10),
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: externalAria2 ? null : form.clearSpeedLimits,
                icon: const Icon(Icons.speed_rounded, size: 18),
                label: const Text('Clear speed limits'),
              ),
            ),
          ],
        ),
        const SizedBox(height: 12),
        SettingsCard(
          children: [
            Text('Proxy & Headers', style: text.titleSmall),
            const SizedBox(height: 14),
            LabeledField(
              label: DlBitsLabels.proxyUrl,
              helper: externalAria2
                  ? 'Read-only with external aria2c RPC.'
                  : 'Supports http, https, socks4, socks4a, socks5, socks5h.',
              child: TextField(
                controller: form.proxy,
                enabled: !externalAria2,
                decoration: InputDecoration(
                  hintText: 'http://127.0.0.1:8080',
                  suffixIcon: !externalAria2 && form.proxy.text.isNotEmpty
                      ? IconButton(
                          tooltip: 'Clear proxy',
                          icon: const Icon(Icons.close_rounded, size: 18),
                          onPressed: form.clearProxy,
                        )
                      : null,
                ),
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: DlBitsLabels.userAgent,
              helper: externalAria2
                  ? 'Read-only with external aria2c RPC.'
                  : 'Optional custom HTTP User-Agent header for requests.',
              child: TextField(
                controller: form.userAgent,
                enabled: !externalAria2,
                decoration: InputDecoration(
                  hintText: 'Leave empty for engine default',
                  suffixIcon: !externalAria2 && form.userAgent.text.isNotEmpty
                      ? IconButton(
                          tooltip: 'Clear User-Agent',
                          icon: const Icon(Icons.close_rounded, size: 18),
                          onPressed: form.clearUserAgent,
                        )
                      : null,
                ),
              ),
            ),
            if (!externalAria2) ...[
              const SizedBox(height: 10),
              Wrap(
                spacing: DlBitsSpacing.sm,
                runSpacing: DlBitsSpacing.xs + DlBitsSpacing.xxs,
                children: [
                  for (final preset in uaPresets)
                    Builder(
                      builder: (context) {
                        final scheme = Theme.of(context).colorScheme;
                        final semantics = DlBitsSemanticColors.of(context);
                        final selected = currentUA == preset.$2;
                        return Material(
                          color: selected
                              ? scheme.primaryContainer.withValues(alpha: 0.65)
                              : scheme.surfaceContainer,
                          shape: RoundedRectangleBorder(
                            borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                            side: BorderSide(
                              color: selected
                                  ? scheme.primary.withValues(alpha: 0.45)
                                  : semantics.subtleBorder,
                              width: 1,
                            ),
                          ),
                          clipBehavior: Clip.antiAlias,
                          child: InkWell(
                            onTap: () => form.setUserAgent(preset.$2),
                            child: Padding(
                              padding: const EdgeInsets.symmetric(
                                horizontal: DlBitsSpacing.md,
                                vertical: DlBitsSpacing.xs + DlBitsSpacing.xxs,
                              ),
                              child: Text(
                                preset.$1,
                                style: Theme.of(context).textTheme.labelMedium?.copyWith(
                                      color: selected ? scheme.primary : scheme.onSurface,
                                      fontWeight: selected ? FontWeight.w700 : FontWeight.w500,
                                    ),
                              ),
                            ),
                          ),
                        );
                      },
                    ),
                ],
              ),
            ],
          ],
        ),
        SettingsSectionFooter(
          label: 'Reset network defaults',
          onReset: externalAria2
              ? null
              : () async {
                  final confirmed = await confirmSettingsReset(
                    context,
                    title: 'Reset network defaults?',
                    message:
                        'Restores aria2c splits, connections, clears speed limits, proxy, and User-Agent.',
                  );
                  if (!confirmed || !context.mounted) {
                    return;
                  }
                  form.resetNetworkDefaults();
                  showAppToast(context, 'Network defaults restored');
                },
        ),
      ],
    );
  }
}
