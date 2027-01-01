part of 'add_download_dialog.dart';

extension _AddDownloadMetadata on _AddDownloadDialogState {
  Widget _buildBadge(DetectedSource detected) {
    final theme = Theme.of(context);
    final scheme = theme.colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    switch (detected.state) {
      case InputState.empty:
        return const SizedBox.shrink();
      case InputState.invalid:
        return Container(
          padding: const EdgeInsets.symmetric(
            horizontal: DlBitsSpacing.md,
            vertical: DlBitsSpacing.sm,
          ),
          decoration: BoxDecoration(
            color: scheme.errorContainer,
            borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          ),
          child: Row(
            children: [
              Icon(
                Icons.error_outline_rounded,
                size: DlBitsIconSizes.sm,
                color: scheme.onErrorContainer,
              ),
              const SizedBox(width: DlBitsSpacing.sm),
              Expanded(
                child: Text(
                  detected.error,
                  style: theme.textTheme.bodySmall?.copyWith(
                    color: scheme.onErrorContainer,
                    fontWeight: FontWeight.w500,
                  ),
                ),
              ),
            ],
          ),
        );
      case InputState.batch:
        final label = detected.kind == 'batch_file'
            ? 'Batch file (.txt)'
            : 'Batch \u00b7 ${detected.entryCount} entries';
        return _DetectionPill(
          icon: Icons.playlist_add_rounded,
          label: label,
          color: scheme.primary,
        );
      case InputState.single:
        final isYtDlp = detected.engine == EngineName.ytDlp;
        final color = isYtDlp ? semantics.engineYtDlp : semantics.engineAria2;
        final engineLabel = isYtDlp ? 'yt-dlp' : 'aria2c';
        final icon = isYtDlp
            ? Icons.movie_outlined
            : (detected.isTorrentOrMagnet ? Icons.hub_outlined : Icons.download_rounded);
        return _DetectionPill(
          icon: icon,
          label: '$engineLabel \u00b7 ${detected.kind}',
          color: color,
        );
    }
  }

  Widget _buildMetadataCard(BuildContext context, DetectedSource detected) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    final url = _input.text.trim();

    if (_probing) {
      return _MetadataCardShell(
        borderColor: semantics.subtleBorder,
        leading: Container(
          width: 36,
          height: 36,
          alignment: Alignment.center,
          decoration: BoxDecoration(
            color: scheme.surfaceContainerHighest,
            borderRadius: BorderRadius.circular(DlBitsRadii.badge),
          ),
          child: const SizedBox(
            width: 16,
            height: 16,
            child: CircularProgressIndicator(strokeWidth: 2),
          ),
        ),
        title: 'Fetching metadata...',
        subtitle: 'File name, size, and format',
        muted: true,
      );
    }

    if (_probe != null && detected.isMedia) {
      final probe = _probe!;
      final resolved = _resolvedProbeQuality(probe);
      final metaParts = probe.isPlaylist
          ? <String>['Playlist \u00b7 ${probe.entryCount} items']
          : <String>[
              if (resolved.label.isNotEmpty)
                resolved.label
              else ...<String>[
                if (probe.ext.isNotEmpty) probe.ext.toUpperCase(),
                if (probe.formats.isNotEmpty) '${probe.formats.length} formats',
              ],
              if (resolved.totalBytes > 0)
                resolved.isApprox
                    ? '~${formatBytes(resolved.totalBytes)}'
                    : formatBytes(resolved.totalBytes),
            ];
      return _MetadataCardShell(
        borderColor: semantics.engineYtDlp.withValues(alpha: 0.35),
        leading: Container(
          width: 36,
          height: 36,
          decoration: BoxDecoration(
            color: semantics.engineYtDlp.withValues(alpha: 0.14),
            borderRadius: BorderRadius.circular(DlBitsRadii.badge),
          ),
          child: Icon(Icons.movie_outlined, size: 19, color: semantics.engineYtDlp),
        ),
        title: probe.title.isNotEmpty ? probe.title : 'Media detected',
        subtitle: metaParts.join(' \u00b7 '),
        maxTitleLines: 2,
      );
    }

    if (_directMeta != null && detected.isAria2) {
      final meta = _directMeta!;
      return _MetadataCardShell(
        borderColor: semantics.engineAria2.withValues(alpha: 0.35),
        leading: Container(
          width: 36,
          height: 36,
          decoration: BoxDecoration(
            color: semantics.engineAria2.withValues(alpha: 0.14),
            borderRadius: BorderRadius.circular(DlBitsRadii.badge),
          ),
          child: Icon(
            detected.isTorrentOrMagnet ? Icons.hub_outlined : Icons.insert_drive_file_outlined,
            size: 19,
            color: semantics.engineAria2,
          ),
        ),
        title: meta.fileName.isNotEmpty ? meta.fileName : 'File ready',
        subtitle: [
          meta.sizeBytes > 0 ? formatBytes(meta.sizeBytes) : 'Unknown size',
          if (meta.contentType.isNotEmpty) meta.contentType,
        ].join(' \u00b7 '),
      );
    }

    if (_probeError != null && _needsPreFetch(detected)) {
      return Container(
        margin: const EdgeInsets.only(top: DlBitsSpacing.sm),
        padding: const EdgeInsets.fromLTRB(
          DlBitsSpacing.md,
          DlBitsSpacing.sm,
          DlBitsSpacing.sm,
          DlBitsSpacing.sm,
        ),
        decoration: BoxDecoration(
          color: scheme.secondaryContainer.withValues(alpha: 0.65),
          borderRadius: BorderRadius.circular(DlBitsRadii.tile),
        ),
        child: Row(
          children: [
            Icon(
              Icons.info_outline_rounded,
              size: DlBitsIconSizes.sm,
              color: scheme.onSecondaryContainer,
            ),
            const SizedBox(width: DlBitsSpacing.sm),
            Expanded(
              child: Text(
                _probeError!,
                style: text.bodySmall?.copyWith(color: scheme.onSecondaryContainer),
              ),
            ),
            TextButton(
              onPressed: () => _runPreFetch(url, detected),
              child: const Text('Retry'),
            ),
          ],
        ),
      );
    }

    return const SizedBox.shrink();
  }
}

class _MetadataCardShell extends StatelessWidget {
  const _MetadataCardShell({
    required this.borderColor,
    required this.leading,
    required this.title,
    required this.subtitle,
    this.maxTitleLines = 1,
    this.muted = false,
  });

  final Color borderColor;
  final Widget leading;
  final String title;
  final String subtitle;
  final int maxTitleLines;
  final bool muted;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Container(
      margin: const EdgeInsets.only(top: DlBitsSpacing.sm),
      padding: const EdgeInsets.all(DlBitsSpacing.md),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
        border: Border.all(color: borderColor, width: 1),
      ),
      child: Row(
        children: [
          leading,
          const SizedBox(width: DlBitsSpacing.md),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  maxLines: maxTitleLines,
                  overflow: TextOverflow.ellipsis,
                  style: text.titleSmall?.copyWith(
                    color: muted ? scheme.onSurfaceVariant : scheme.onSurface,
                  ),
                ),
                if (subtitle.isNotEmpty) ...[
                  const SizedBox(height: DlBitsSpacing.xxs),
                  Text(
                    subtitle,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: text.bodySmall?.copyWith(
                      color: scheme.onSurfaceVariant,
                      fontFeatures: const [FontFeature.tabularFigures()],
                    ),
                  ),
                ],
              ],
            ),
          ),
        ],
      ),
    );
  }
}

class _DetectionPill extends StatelessWidget {
  const _DetectionPill({
    required this.icon,
    required this.label,
    required this.color,
  });

  final IconData icon;
  final String label;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(
        horizontal: DlBitsSpacing.md,
        vertical: DlBitsSpacing.xs,
      ),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(DlBitsRadii.pill),
        border: Border.all(color: color.withValues(alpha: 0.28), width: 1),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: DlBitsIconSizes.xs, color: color),
          const SizedBox(width: DlBitsSpacing.xs + DlBitsSpacing.xxs),
          Text(
            label,
            style: Theme.of(context).textTheme.labelMedium?.copyWith(
                  color: color,
                  fontWeight: FontWeight.w600,
                ),
          ),
        ],
      ),
    );
  }
}
