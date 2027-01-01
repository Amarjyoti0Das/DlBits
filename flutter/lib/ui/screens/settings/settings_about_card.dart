import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../core/protocol.dart';
import '../../../state/android_runtime.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';
import 'settings_release_check.dart';
import 'settings_widgets.dart';

class SettingsAboutCard extends StatefulWidget {
  const SettingsAboutCard({
    super.key,
    required this.controller,
    this.fetchLatestRelease,
  });

  final DlBitsController controller;
  final Future<String> Function()? fetchLatestRelease;

  @override
  State<SettingsAboutCard> createState() => _SettingsAboutCardState();
}

enum _ReleaseCheckState { checking, current, updateAvailable, unavailable }

class _SettingsAboutCardState extends State<SettingsAboutCard> {
  _ReleaseCheckState _releaseState = _ReleaseCheckState.checking;
  String _latestTag = '';

  @override
  void initState() {
    super.initState();
    _checkLatestRelease();
  }

  Future<void> _checkLatestRelease() async {
    setState(() => _releaseState = _ReleaseCheckState.checking);
    try {
      final latestTag =
          await (widget.fetchLatestRelease ?? fetchLatestDlBitsReleaseTag)();
      final currentVersion = widget.controller.health?.version.trim() ?? '';
      final comparison = currentVersion.isEmpty
          ? null
          : compareReleaseTags(currentVersion, latestTag);
      if (!mounted) {
        return;
      }
      setState(() {
        _latestTag = latestTag;
        _releaseState = comparison != null && comparison < 0
            ? _ReleaseCheckState.updateAvailable
            : _ReleaseCheckState.current;
      });
    } on Exception catch (error) {
      debugPrint('failed to check latest DlBits release: $error');
      if (!mounted) {
        return;
      }
      setState(() => _releaseState = _ReleaseCheckState.unavailable);
    }
  }

  Future<void> _openUrl(
    BuildContext context,
    String url,
    String openErrorMessage,
  ) async {
    if (widget.controller.hapticFeedback) {
      HapticFeedback.selectionClick();
    }
    final opened = await AndroidRuntime.openExternalUrl(url);
    if (opened || !context.mounted) {
      return;
    }
    await Clipboard.setData(ClipboardData(text: url));
    if (!context.mounted) {
      return;
    }
    showAppToast(context, openErrorMessage);
  }

  Widget _updateRow(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final semantics = DlBitsSemanticColors.of(context);

    final isChecking = _releaseState == _ReleaseCheckState.checking;
    final isCurrent = _releaseState == _ReleaseCheckState.current;
    final isUpdate = _releaseState == _ReleaseCheckState.updateAvailable;

    final statusColor = switch (_releaseState) {
      _ReleaseCheckState.checking => scheme.onSurfaceVariant,
      _ReleaseCheckState.current => semantics.success,
      _ReleaseCheckState.updateAvailable => scheme.primary,
      _ReleaseCheckState.unavailable => scheme.error,
    };

    final statusIcon = switch (_releaseState) {
      _ReleaseCheckState.checking => Icons.sync_rounded,
      _ReleaseCheckState.current => Icons.check_circle_rounded,
      _ReleaseCheckState.updateAvailable => Icons.system_update_alt_rounded,
      _ReleaseCheckState.unavailable => Icons.error_outline_rounded,
    };

    final statusTitle = switch (_releaseState) {
      _ReleaseCheckState.checking => 'Checking for updates',
      _ReleaseCheckState.current =>
        widget.controller.health?.version.trim().isEmpty ?? true
            ? 'Latest: $_latestTag'
            : 'Up to date',
      _ReleaseCheckState.updateAvailable => 'Update available: $_latestTag',
      _ReleaseCheckState.unavailable => 'Update check failed',
    };

    final statusSubtitle = switch (_releaseState) {
      _ReleaseCheckState.checking => 'GitHub Releases',
      _ReleaseCheckState.current =>
        _latestTag.isNotEmpty ? 'Latest release $_latestTag' : 'GitHub Releases',
      _ReleaseCheckState.updateAvailable => 'New version on GitHub Releases',
      _ReleaseCheckState.unavailable => 'Could not reach GitHub Releases',
    };

    final releasesUrl = '${DlBitsAppIdentity.repoUrl}/releases/latest';

    return Row(
      children: [
        Container(
          width: 36,
          height: 36,
          decoration: BoxDecoration(
            color: statusColor.withValues(alpha: 0.12),
            borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          ),
          child: Center(
            child: isChecking
                ? SizedBox(
                    width: DlBitsIconSizes.sm,
                    height: DlBitsIconSizes.sm,
                    child: CircularProgressIndicator(
                      strokeWidth: 2,
                      color: statusColor,
                    ),
                  )
                : Icon(
                    statusIcon,
                    size: DlBitsIconSizes.md,
                    color: statusColor,
                  ),
          ),
        ),
        const SizedBox(width: DlBitsSpacing.md),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                statusTitle,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: text.bodyMedium?.copyWith(
                  fontWeight: FontWeight.w600,
                  color: scheme.onSurface,
                ),
              ),
              Text(
                statusSubtitle,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: text.bodySmall?.copyWith(
                  color: scheme.onSurfaceVariant,
                  fontFeatures: const [FontFeature.tabularFigures()],
                ),
              ),
            ],
          ),
        ),
        const SizedBox(width: DlBitsSpacing.sm),
        if (isUpdate) ...[
          IconButton(
            tooltip: 'Check again',
            visualDensity: VisualDensity.compact,
            onPressed: _checkLatestRelease,
            icon: Icon(
              Icons.refresh_rounded,
              size: DlBitsIconSizes.sm,
              color: scheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(width: DlBitsSpacing.xs),
          FilledButton.icon(
            onPressed: () => _openUrl(
              context,
              releasesUrl,
              'Could not open browser; release link copied',
            ),
            icon: const Icon(Icons.open_in_new_rounded, size: DlBitsIconSizes.xs),
            label: const Text('Update'),
          ),
        ] else
          OutlinedButton.icon(
            onPressed: isChecking ? null : _checkLatestRelease,
            icon: Icon(
              isCurrent ? Icons.refresh_rounded : Icons.sync_problem_rounded,
              size: DlBitsIconSizes.xs,
            ),
            label: Text(
              isChecking
                  ? 'Checking'
                  : isCurrent
                      ? 'Check'
                      : 'Retry',
            ),
          ),
      ],
    );
  }

  Widget _linkTile({
    required BuildContext context,
    required Widget icon,
    required String label,
    required String url,
    required String copyToastMessage,
    required String openErrorMessage,
  }) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final semantics = DlBitsSemanticColors.of(context);

    Future<void> copyUrl() async {
      await Clipboard.setData(ClipboardData(text: url));
      if (!context.mounted) {
        return;
      }
      showAppToast(context, copyToastMessage);
    }

    return Tooltip(
      message: 'Tap to open \u00b7 Long-press to copy',
      child: Material(
        color: scheme.surfaceContainerHighest.withValues(alpha: 0.38),
        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          onTap: () => _openUrl(context, url, openErrorMessage),
          onLongPress: () async {
            if (widget.controller.hapticFeedback) {
              HapticFeedback.selectionClick();
            }
            await copyUrl();
          },
          child: Container(
            padding: const EdgeInsets.symmetric(
              horizontal: DlBitsSpacing.md,
              vertical: DlBitsSpacing.sm + DlBitsSpacing.xxs,
            ),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(DlBitsRadii.tile),
              border: Border.all(color: semantics.subtleBorder, width: 1),
            ),
            child: Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: [
                icon,
                const SizedBox(width: DlBitsSpacing.xs + DlBitsSpacing.xxs),
                Flexible(
                  child: Text(
                    label,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: text.labelMedium?.copyWith(
                      color: scheme.onSurface,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                const SizedBox(width: DlBitsSpacing.xs),
                Icon(
                  Icons.open_in_new_rounded,
                  size: DlBitsIconSizes.xs,
                  color: scheme.onSurfaceVariant.withValues(alpha: 0.65),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    const portfolioUrl = DlBitsAppIdentity.developerUrl;
    const repoUrl = DlBitsAppIdentity.repoUrl;
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final semantics = DlBitsSemanticColors.of(context);
    final rawVersion = widget.controller.health?.version.trim() ?? '';
    final versionLabel = rawVersion.isEmpty
        ? ''
        : (rawVersion.startsWith('v') || rawVersion.startsWith('V')
            ? rawVersion
            : 'v$rawVersion');

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SettingsCard(
          children: [
            Row(
              children: [
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        DlBitsAppIdentity.appName,
                        style: text.titleMedium?.copyWith(fontWeight: FontWeight.w700),
                      ),
                      const SizedBox(height: DlBitsSpacing.xxs),
                      Text(
                        'Multi-engine download manager',
                        style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                      ),
                    ],
                  ),
                ),
                if (versionLabel.isNotEmpty)
                  Container(
                    padding: const EdgeInsets.symmetric(
                      horizontal: DlBitsSpacing.sm,
                      vertical: DlBitsSpacing.xs,
                    ),
                    decoration: BoxDecoration(
                      color: scheme.primaryContainer.withValues(alpha: 0.7),
                      borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                      border: Border.all(
                        color: scheme.primary.withValues(alpha: 0.22),
                      ),
                    ),
                    child: Text(
                      versionLabel,
                      style: text.labelMedium?.copyWith(
                        color: scheme.onPrimaryContainer,
                        fontWeight: FontWeight.w700,
                        fontFeatures: const [FontFeature.tabularFigures()],
                      ),
                    ),
                  ),
              ],
            ),
            const SizedBox(height: DlBitsSpacing.md),
            Divider(height: 1, color: semantics.subtleBorder),
            const SizedBox(height: DlBitsSpacing.md),
            _updateRow(context),
          ],
        ),
        const SizedBox(height: DlBitsSpacing.md),
        SettingsCard(
          children: [
            Row(
              children: [
                Container(
                  width: 52,
                  height: 52,
                  padding: const EdgeInsets.all(DlBitsSpacing.xxs),
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    border: Border.all(
                      color: scheme.primary.withValues(alpha: 0.3),
                      width: 1.5,
                    ),
                  ),
                  child: ClipOval(
                    child: Image.asset(
                      'assets/avatar.png',
                      width: 52,
                      height: 52,
                      fit: BoxFit.cover,
                      errorBuilder: (context, error, stackTrace) => ColoredBox(
                        color: scheme.surfaceContainerHighest,
                        child: Icon(
                          Icons.person_rounded,
                          color: scheme.onSurfaceVariant,
                          size: DlBitsIconSizes.lg,
                        ),
                      ),
                    ),
                  ),
                ),
                const SizedBox(width: DlBitsSpacing.md),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        'Built by Amarjyoti Das',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: text.titleSmall?.copyWith(fontWeight: FontWeight.w700),
                      ),
                      const SizedBox(height: DlBitsSpacing.xxs),
                      Text(
                        'GPL-3.0-or-later \u00b7 Open source',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                      ),
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: DlBitsSpacing.md),
            Row(
              children: [
                Expanded(
                  child: _linkTile(
                    context: context,
                    icon: const PortfolioBrandIcon(size: DlBitsIconSizes.sm),
                    label: 'Portfolio',
                    url: portfolioUrl,
                    copyToastMessage: 'Portfolio link copied',
                    openErrorMessage: 'Could not open browser; link copied',
                  ),
                ),
                const SizedBox(width: DlBitsSpacing.sm),
                Expanded(
                  child: _linkTile(
                    context: context,
                    icon: GitHubBrandIcon(size: DlBitsIconSizes.sm, color: scheme.onSurface),
                    label: 'GitHub',
                    url: repoUrl,
                    copyToastMessage: 'Repository link copied',
                    openErrorMessage: 'Could not open browser; link copied',
                  ),
                ),
              ],
            ),
          ],
        ),
      ],
    );
  }
}
