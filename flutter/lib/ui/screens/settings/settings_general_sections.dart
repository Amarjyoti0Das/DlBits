import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/android_runtime.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../../theme/theme_presets.dart';
import '../../widgets/common/labeled_field.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/common/option_selector.dart';
import 'settings_actions.dart';
import 'settings_form_controller.dart';
import 'settings_widgets.dart';

class SettingsDownloadsSection extends StatelessWidget {
  const SettingsDownloadsSection({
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
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (externalAria2) SettingsExternalNotice(controller: controller),
        SettingsCard(
          children: [
            Text('Storage & Queue', style: text.titleSmall),
            const SizedBox(height: 14),
            LabeledField(
              label: DlBitsLabels.saveFolder,
              helper: 'Default folder where new downloads are saved.',
              child: TextField(
                controller: form.dir,
                decoration: InputDecoration(
                  hintText: '/path/to/downloads',
                  errorText: form.dirError,
                  suffixIcon: IconButton(
                    tooltip: 'Copy path',
                    icon: const Icon(Icons.content_copy_rounded, size: 18),
                    onPressed: () async {
                      final path = form.dir.text.trim();
                      if (path.isEmpty) {
                        return;
                      }
                      await Clipboard.setData(ClipboardData(text: path));
                      if (!context.mounted) {
                        return;
                      }
                      showAppToast(context, 'Download path copied');
                    },
                  ),
                ),
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: DlBitsLabels.parallelDownloads,
              helper: '1 to ${AppDefaults.maxConcurrentDownloadsLimit} simultaneous downloads.',
              child: NumericStepperField(
                controller: form.maxConcurrent,
                min: 1,
                max: AppDefaults.maxConcurrentDownloadsLimit,
                errorText: form.maxConcurrentError,
                onDecrement: () => form.stepNumericField(
                  form.maxConcurrent,
                  delta: -1,
                  min: 1,
                  max: AppDefaults.maxConcurrentDownloadsLimit,
                ),
                onIncrement: () => form.stepNumericField(
                  form.maxConcurrent,
                  delta: 1,
                  min: 1,
                  max: AppDefaults.maxConcurrentDownloadsLimit,
                ),
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: 'Default engine',
              helper: 'Initial engine selection in the Add Download dialog.',
              child: InlineOptionSelector<String>(
                value: controller.defaultEngine,
                options: const <(String, String)>[
                  (EngineName.auto, 'Auto'),
                  (EngineName.aria2, 'aria2c'),
                  (EngineName.ytDlp, 'yt-dlp'),
                ],
                onChanged: (value) {
                  controller.setDefaultEngine(value);
                  form.notifyPreferenceChanged();
                },
              ),
            ),
            const SizedBox(height: 10),
            Divider(height: 1, color: DlBitsSemanticColors.of(context).subtleBorder),
            const SizedBox(height: 4),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: controller.confirmBeforeClear,
              onChanged: (value) {
                controller.setConfirmBeforeClear(value);
                form.notifyPreferenceChanged();
              },
              title: const Text('Confirm before Clear All'),
              subtitle: const Text('Ask for confirmation before clearing finished items'),
            ),
          ],
        ),
        SettingsSectionFooter(
          label: 'Reset downloads defaults',
          onReset: () async {
            final confirmed = await confirmSettingsReset(
              context,
              title: 'Reset downloads defaults?',
              message:
                  'Restores parallel downloads, default engine, and Clear All confirmation. Your save folder is kept.',
            );
            if (!confirmed || !context.mounted) {
              return;
            }
            form.resetDownloadsDefaults();
            showAppToast(context, 'Downloads defaults restored');
          },
        ),
      ],
    );
  }
}

class SettingsMediaSection extends StatelessWidget {
  const SettingsMediaSection({
    super.key,
    required this.controller,
    required this.form,
  });

  final DlBitsController controller;
  final SettingsFormController form;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SettingsCard(
          children: [
            Text('Default Formats', style: text.titleSmall),
            const SizedBox(height: 14),
            LabeledField(
              label: 'Default quality preset',
              helper: 'Initial quality selected for new media downloads.',
              child: InlineOptionSelector<String>(
                value: controller.defaultQualityPreset,
                options: const <(String, String)>[
                  (MediaPreset.best, 'Best'),
                  (MediaPreset.p2160, '2160p'),
                  (MediaPreset.p1440, '1440p'),
                  (MediaPreset.p1080, '1080p'),
                  (MediaPreset.p720, '720p'),
                  (MediaPreset.p480, '480p'),
                  (MediaPreset.p360, '360p'),
                  (MediaPreset.p240, '240p'),
                  (MediaPreset.p144, '144p'),
                  (MediaPreset.audio, 'Audio'),
                ],
                onChanged: (value) {
                  controller.setDefaultQualityPreset(value);
                  form.notifyPreferenceChanged();
                },
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: DlBitsLabels.videoFormat,
              helper: 'Container format used when merging video and audio streams.',
              child: InlineOptionSelector<String>(
                value: form.videoFormat,
                options: VideoFormats.all.map((fmt) => (fmt, fmt)).toList(),
                onChanged: form.setVideoFormat,
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: DlBitsLabels.audioFormat,
              helper: 'Format used for audio-only media extraction.',
              child: InlineOptionSelector<String>(
                value: form.audioFormat,
                options: AudioFormats.all.map((fmt) => (fmt, fmt)).toList(),
                onChanged: form.setAudioFormat,
              ),
            ),
          ],
        ),
        const SizedBox(height: 12),
        SettingsCard(
          children: [
            Text('Extraction & Engine', style: text.titleSmall),
            const SizedBox(height: 14),
            LabeledField(
              label: DlBitsLabels.cookiesFile,
              helper: 'Optional path to a Netscape-format cookies.txt file.',
              child: TextField(
                controller: form.cookies,
                decoration: InputDecoration(
                  hintText: '/path/to/cookies.txt',
                  suffixIcon: form.cookies.text.isNotEmpty
                      ? IconButton(
                          tooltip: 'Clear cookies path',
                          icon: const Icon(Icons.close_rounded, size: DlBitsIconSizes.md),
                          onPressed: form.clearCookies,
                        )
                      : null,
                ),
              ),
            ),
            const SizedBox(height: 12),
            Divider(height: 1, color: DlBitsSemanticColors.of(context).subtleBorder),
            const SizedBox(height: 4),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: form.subtitles,
              onChanged: form.setSubtitles,
              title: const Text(DlBitsLabels.subtitles),
              subtitle: const Text('Fetch available subtitles when supported'),
            ),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: form.useAria2,
              onChanged: form.setUseAria2,
              title: const Text(DlBitsLabels.useAria2ForYtDlp),
              subtitle: const Text('Accelerate segmented downloads with aria2c'),
            ),
          ],
        ),
        if (Platform.isAndroid) ...[
          const SizedBox(height: 12),
          SettingsCard(
            children: [
              LabeledField(
                label: 'yt-dlp channel',
                child: InlineOptionSelector<String>(
                  value: controller.ytDlpChannel,
                  options: const <(String, String)>[
                    (YtDlpChannels.stable, 'Stable'),
                    (YtDlpChannels.nightly, 'Nightly'),
                  ],
                  onChanged: (next) async {
                    if (next == controller.ytDlpChannel) {
                      return;
                    }
                    await controller.setYtDlpChannel(next);
                    if (!context.mounted) {
                      return;
                    }
                    form.notifyPreferenceChanged();
                    showAppToast(context, 'Switched yt-dlp channel to $next');
                  },
                ),
              ),
              const SizedBox(height: 12),
              ListenableBuilder(
                listenable: controller,
                builder: (context, _) {
                  final updating = controller.ytDlpUpdating;
                  return OutlinedButton.icon(
                    onPressed: updating
                        ? null
                        : () async {
                            final msg = await controller.updateYtDlp();
                            if (context.mounted) {
                              showAppToast(context, msg);
                            }
                          },
                    icon: updating
                        ? const SizedBox(
                            width: 14,
                            height: 14,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(Icons.system_update_outlined),
                    label: Text(
                      updating
                          ? 'Updating yt-dlp...'
                          : 'Update yt-dlp (${controller.ytDlpChannel})',
                    ),
                  );
                },
              ),
            ],
          ),
        ],
        SettingsSectionFooter(
          label: 'Reset media defaults',
          onReset: () async {
            final confirmed = await confirmSettingsReset(
              context,
              title: 'Reset media defaults?',
              message:
                  'Restores default quality, video/audio formats, subtitles, aria2c integration, and clears cookies path.',
            );
            if (!confirmed || !context.mounted) {
              return;
            }
            form.resetMediaDefaults();
            showAppToast(context, 'Media defaults restored');
          },
        ),
      ],
    );
  }
}

class SettingsAppearanceSection extends StatelessWidget {
  const SettingsAppearanceSection({
    super.key,
    required this.controller,
    required this.form,
  });

  final DlBitsController controller;
  final SettingsFormController form;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SettingsCard(
          children: [
            LabeledField(
              label: 'Theme mode',
              helper: 'Follow the OS or pin light/dark mode for this session.',
              child: SegmentedButton<ThemeMode>(
                segments: const [
                  ButtonSegment<ThemeMode>(
                    value: ThemeMode.system,
                    icon: Icon(Icons.brightness_auto_rounded, size: 17),
                    label: Text('System'),
                  ),
                  ButtonSegment<ThemeMode>(
                    value: ThemeMode.light,
                    icon: Icon(Icons.light_mode_rounded, size: 17),
                    label: Text('Light'),
                  ),
                  ButtonSegment<ThemeMode>(
                    value: ThemeMode.dark,
                    icon: Icon(Icons.dark_mode_rounded, size: 17),
                    label: Text('Dark'),
                  ),
                ],
                selected: <ThemeMode>{controller.themeMode},
                onSelectionChanged: (selection) {
                  controller.setThemeMode(selection.first);
                  form.notifyPreferenceChanged();
                },
              ),
            ),
            const SizedBox(height: 10),
            Divider(height: 1, color: DlBitsSemanticColors.of(context).subtleBorder),
            const SizedBox(height: 4),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: controller.compactCards,
              onChanged: (value) {
                controller.setCompactCards(value);
                form.notifyPreferenceChanged();
              },
              title: const Text('Compact download cards'),
              subtitle: const Text('Use denser spacing for download list items'),
            ),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: controller.showSpeedMeters,
              onChanged: (value) {
                controller.setShowSpeedMeters(value);
                form.notifyPreferenceChanged();
              },
              title: const Text('Show speed meters'),
              subtitle: const Text('Display live download and upload speeds in the header'),
            ),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: controller.hapticFeedback,
              onChanged: (value) {
                controller.setHapticFeedback(value);
                form.notifyPreferenceChanged();
              },
              title: const Text('Haptic feedback'),
              subtitle: const Text('Tactile response on mobile tabs and quick actions'),
            ),
          ],
        ),
        const SizedBox(height: 12),
        SettingsCard(
          children: [
            Row(
              children: [
                Expanded(child: Text('Color Theme', style: text.titleSmall)),
                Text(
                  themeDisplayNameFor(form.theme),
                  style: text.labelMedium?.copyWith(color: scheme.primary),
                ),
              ],
            ),
            const SizedBox(height: 4),
            Text(
              'Tap a palette to preview and apply instantly.',
              style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
            ),
            const SizedBox(height: 14),
            LayoutBuilder(
              builder: (context, constraints) {
                final columns = constraints.maxWidth >= DlBitsBreakpoints.settingsGridWide
                    ? 4
                    : constraints.maxWidth >= DlBitsBreakpoints.settingsGridMedium
                        ? 3
                        : 2;
                return GridView.builder(
                  shrinkWrap: true,
                  physics: const NeverScrollableScrollPhysics(),
                  gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
                    crossAxisCount: columns,
                    mainAxisSpacing: 10,
                    crossAxisSpacing: 10,
                    mainAxisExtent: 98,
                  ),
                  itemCount: themePresets.length,
                  itemBuilder: (context, index) {
                    final name = themePresets[index];
                    final selected = form.theme == name;
                    final preview = themePreviewColors(
                      name,
                      Theme.of(context).brightness,
                      systemSeed: controller.systemAccentColor,
                    );
                    return ThemePresetTile(
                      name: themeDisplayNameFor(name),
                      swatches: preview.accents,
                      surfaceColor: preview.surface,
                      elevatedColor: preview.elevated,
                      selected: selected,
                      onTap: () {
                        if (controller.hapticFeedback) {
                          HapticFeedback.selectionClick();
                        }
                        form.setTheme(name);
                      },
                    );
                  },
                );
              },
            ),
          ],
        ),
        SettingsSectionFooter(
          label: 'Reset appearance defaults',
          onReset: () async {
            final confirmed = await confirmSettingsReset(
              context,
              title: 'Reset appearance defaults?',
              message:
                  'Restores theme mode, color palette, compact cards, speed meters, and haptic feedback.',
            );
            if (!confirmed || !context.mounted) {
              return;
            }
            form.resetAppearanceDefaults();
            showAppToast(context, 'Appearance defaults restored');
          },
        ),
      ],
    );
  }
}
