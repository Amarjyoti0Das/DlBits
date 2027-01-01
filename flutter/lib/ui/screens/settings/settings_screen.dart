import 'package:flutter/material.dart';

import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/inline_error_banner.dart';
import '../../widgets/common/motion.dart';
import 'settings_about_card.dart';
import 'settings_form_controller.dart';
import 'settings_general_sections.dart';
import 'settings_hub.dart';
import 'settings_logs_section.dart';
import 'settings_section_meta.dart';
import 'settings_network_sections.dart';
import 'settings_server_section.dart';

void openSettingsScreen(BuildContext context, DlBitsController controller) {
  Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (context) => SettingsScreen(controller: controller),
    ),
  );
}

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({
    super.key,
    required this.controller,
    this.embedded = false,
    this.onClose,
  });

  final DlBitsController controller;
  final bool embedded;
  final VoidCallback? onClose;

  @override
  State<SettingsScreen> createState() => SettingsScreenState();
}

class SettingsScreenState extends State<SettingsScreen> {
  SettingsSection _desktopSection = SettingsSection.downloads;
  SettingsSection? _mobileSection;
  late final SettingsFormController _form;

  @override
  void initState() {
    super.initState();
    _form = SettingsFormController(widget.controller)
      ..onMessage = _showMessage
      ..onSavedClose = () {
        if (!mounted) {
          return;
        }
        if (widget.embedded) {
          _showMessage('Settings saved');
        } else {
          Navigator.of(context).pop();
        }
      };
  }

  @override
  void dispose() {
    _form.onMessage = null;
    _form.onSavedClose = null;
    _form.dispose();
    super.dispose();
  }

  void _close() {
    widget.controller.setPreviewTheme(null);
    if (widget.embedded) {
      widget.onClose?.call();
    } else {
      Navigator.of(context).pop();
    }
  }

  void _showMessage(String message) {
    if (!mounted) {
      return;
    }
    showAppToast(context, message);
  }

  Widget _buildSectionContent(SettingsSection section) {
    final externalAria2 = _form.isExternalAria2;
    return switch (section) {
      SettingsSection.downloads => SettingsDownloadsSection(
          controller: widget.controller,
          form: _form,
          externalAria2: externalAria2,
        ),
      SettingsSection.network => SettingsNetworkSection(
          controller: widget.controller,
          form: _form,
          externalAria2: externalAria2,
        ),
      SettingsSection.media => SettingsMediaSection(
          controller: widget.controller,
          form: _form,
        ),
      SettingsSection.appearance => SettingsAppearanceSection(
          controller: widget.controller,
          form: _form,
        ),
      SettingsSection.system => SettingsServerSection(
          controller: widget.controller,
          form: _form,
          onClose: _close,
        ),
      SettingsSection.logs => SettingsLogsSection(
          controller: widget.controller,
        ),
      SettingsSection.about => SettingsAboutCard(
          controller: widget.controller,
        ),
    };
  }

  Widget _buildStatusPill(String? validationError) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final semantics = DlBitsSemanticColors.of(context);

    Widget content;
    if (_form.saving) {
      content = _statusPillContainer(
        key: const ValueKey<String>('saving'),
        bg: scheme.surfaceContainerHigh,
        border: semantics.subtleBorder,
        fg: scheme.onSurfaceVariant,
        leading: const SizedBox(
          width: 12,
          height: 12,
          child: CircularProgressIndicator(strokeWidth: 1.8),
        ),
        label: 'Saving...',
        textStyle: text.labelSmall,
      );
    } else if (validationError != null) {
      content = _statusPillContainer(
        key: const ValueKey<String>('invalid'),
        bg: scheme.errorContainer.withValues(alpha: 0.75),
        border: scheme.error.withValues(alpha: 0.35),
        fg: scheme.onErrorContainer,
        leading: Icon(Icons.error_outline_rounded, size: 14, color: scheme.onErrorContainer),
        label: 'Invalid',
        textStyle: text.labelSmall,
      );
    } else if (_form.dirty) {
      content = _statusPillContainer(
        key: const ValueKey<String>('unsaved'),
        bg: scheme.surfaceContainerHighest.withValues(alpha: 0.65),
        border: semantics.subtleBorder,
        fg: scheme.onSurfaceVariant,
        leading: Icon(Icons.edit_outlined, size: 13, color: scheme.onSurfaceVariant),
        label: 'Unsaved',
        textStyle: text.labelSmall,
      );
    } else if (_form.justSaved) {
      content = _statusPillContainer(
        key: const ValueKey<String>('saved'),
        bg: semantics.success.withValues(alpha: 0.14),
        border: semantics.success.withValues(alpha: 0.35),
        fg: semantics.success,
        leading: Icon(Icons.check_circle_rounded, size: 14, color: semantics.success),
        label: 'Saved',
        textStyle: text.labelSmall,
      );
    } else {
      content = const SizedBox(key: ValueKey<String>('idle'), height: 24);
    }

    return SizedBox(
      height: 24,
      child: AnimatedSwitcher(
        duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
        switchInCurve: DlBitsMotion.easeOut,
        switchOutCurve: DlBitsMotion.easeIn,
        child: content,
      ),
    );
  }

  Widget _statusPillContainer({
    required Key key,
    required Color bg,
    required Color border,
    required Color fg,
    required Widget leading,
    required String label,
    required TextStyle? textStyle,
  }) {
    return Container(
      key: key,
      height: 24,
      padding: const EdgeInsets.symmetric(horizontal: 9),
      decoration: BoxDecoration(
        color: bg,
        borderRadius: BorderRadius.circular(DlBitsRadii.badge),
        border: Border.all(color: border, width: 1),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          leading,
          const SizedBox(width: 5),
          Text(
            label,
            style: textStyle?.copyWith(
              color: fg,
              fontWeight: FontWeight.w600,
              height: 1.0,
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildValidationBanner(String validationError) {
    return InlineErrorBanner(
      message: validationError,
      margin: const EdgeInsets.only(bottom: 12),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      backgroundAlpha: 0.7,
      borderAlpha: 0.25,
      iconSize: 18,
    );
  }

  Widget _buildSectionHeader({
    required SettingsSection section,
    required String? validationError,
    required bool compact,
    Widget? leading,
  }) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final iconBoxSize = compact ? 32.0 : 38.0;
    final iconSize = compact ? 18.0 : 20.0;
    return Padding(
      padding: EdgeInsets.only(bottom: compact ? 10 : 14),
      child: Row(
        children: [
          if (leading != null) ...[
            leading,
            const SizedBox(width: 4),
          ],
          Container(
            width: iconBoxSize,
            height: iconBoxSize,
            decoration: BoxDecoration(
              color: scheme.primaryContainer,
              borderRadius: BorderRadius.circular(DlBitsRadii.tile),
              border: Border.all(
                color: scheme.primary.withValues(alpha: 0.22),
                width: 1,
              ),
            ),
            child: Icon(section.icon, size: iconSize, color: scheme.primary),
          ),
          SizedBox(width: compact ? 10 : 12),
          Expanded(
            child: compact
                ? Text(section.title, style: text.titleMedium)
                : Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        section.title,
                        style: text.titleLarge?.copyWith(fontWeight: FontWeight.w700),
                      ),
                      const SizedBox(height: 2),
                      Text(
                        section.description,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                      ),
                    ],
                  ),
          ),
          SizedBox(width: compact ? 8 : 12),
          if (_form.dirty || validationError != null) ...[
            TextButton(
              onPressed: _form.saving ? null : _form.discardChanges,
              style: TextButton.styleFrom(
                visualDensity: VisualDensity.compact,
                padding: const EdgeInsets.symmetric(horizontal: DlBitsSpacing.sm),
                minimumSize: const Size(0, 28),
              ),
              child: const Text('Discard'),
            ),
            const SizedBox(width: DlBitsSpacing.xs),
          ],
          _buildStatusPill(validationError),
        ],
      ),
    );
  }

  Widget _buildDesktopPane(SettingsSection section) {
    final semantics = DlBitsSemanticColors.of(context);
    final validationError = _form.dirty ? _form.validationError() : null;
    return ListView(
      padding: const EdgeInsets.fromLTRB(24, 20, 24, 36),
      children: [
        _buildSectionHeader(
          section: section,
          validationError: validationError,
          compact: false,
        ),
        Divider(height: 1, color: semantics.subtleBorder),
        const SizedBox(height: 16),
        if (validationError != null) _buildValidationBanner(validationError),
        _buildSectionContent(section),
      ],
    );
  }

  Widget _buildDesktopLayout() {
    final semantics = DlBitsSemanticColors.of(context);
    return Row(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SettingsDesktopSidebar(
          controller: widget.controller,
          form: _form,
          selected: _desktopSection,
          embedded: widget.embedded,
          onSelect: (section) => setState(() => _desktopSection = section),
        ),
        VerticalDivider(width: 1, color: semantics.subtleBorder),
        Expanded(
          child: Align(
            alignment: Alignment.topCenter,
            child: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: DlBitsBreakpoints.settingsMaxWidth),
              child: AnimatedSwitcher(
                duration: DlBitsMotion.resolve(context, DlBitsMotion.normal),
                switchInCurve: DlBitsMotion.easeOut,
                switchOutCurve: DlBitsMotion.easeIn,
                child: KeyedSubtree(
                  key: ValueKey<SettingsSection>(_desktopSection),
                  child: _buildDesktopPane(_desktopSection),
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }

  Widget _buildSubPage(SettingsSection section) {
    final semantics = DlBitsSemanticColors.of(context);
    final validationError = _form.dirty ? _form.validationError() : null;
    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 4, 16, 32),
      children: [
        _buildSectionHeader(
          section: section,
          validationError: validationError,
          compact: true,
          leading: IconButton(
            tooltip: 'Back to settings',
            onPressed: () => setState(() => _mobileSection = null),
            icon: const Icon(Icons.arrow_back_rounded),
          ),
        ),
        Divider(height: 1, color: semantics.subtleBorder),
        const SizedBox(height: 12),
        if (validationError != null) _buildValidationBanner(validationError),
        _buildSectionContent(section),
      ],
    );
  }

  Widget _buildBody(BuildContext context) {
    return ListenableBuilder(
      listenable: _form,
      builder: (context, _) {
        return LayoutBuilder(
          builder: (context, constraints) {
            if (constraints.maxWidth >= DlBitsBreakpoints.settingsTwoPane) {
              return _buildDesktopLayout();
            }
            final section = _mobileSection;
            return PopScope(
              canPop: section == null,
              onPopInvokedWithResult: (didPop, _) {
                if (!didPop && section != null) {
                  setState(() => _mobileSection = null);
                }
              },
              child: Align(
                alignment: Alignment.topCenter,
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: DlBitsBreakpoints.settingsPaneMaxWidth),
                  child: AnimatedSwitcher(
                    duration: DlBitsMotion.resolve(context, DlBitsMotion.normal),
                    switchInCurve: DlBitsMotion.easeOut,
                    switchOutCurve: DlBitsMotion.easeIn,
                    child: KeyedSubtree(
                      key: ValueKey<SettingsSection?>(section),
                      child: section == null
                          ? SettingsHubView(
                              controller: widget.controller,
                              form: _form,
                              onSelect: (next) => setState(() => _mobileSection = next),
                            )
                          : _buildSubPage(section),
                    ),
                  ),
                ),
              ),
            );
          },
        );
      },
    );
  }

  @override
  Widget build(BuildContext context) {
    if (widget.embedded) {
      return _buildBody(context);
    }

    return Scaffold(
      appBar: AppBar(
        title: const Text('Settings'),
      ),
      body: _buildBody(context),
    );
  }
}
