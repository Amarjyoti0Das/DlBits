part of 'add_download_dialog.dart';

extension _AddDownloadMetadataExt on _AddDownloadDialogState {
  Widget _buildBadge(DetectedSource detected) {
    final theme = Theme.of(context);
    final scheme = theme.colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    switch (detected.state) {
      case InputState.empty:
        return const SizedBox.shrink();
      case InputState.invalid:
        return Container(
          margin: const EdgeInsets.only(bottom: 12),
          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
          decoration: BoxDecoration(
            color: scheme.errorContainer,
            borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          ),
          child: Row(
            children: [
              Icon(Icons.error_outline_rounded, size: 16, color: scheme.onErrorContainer),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  detected.error,
                  style: theme.textTheme.bodySmall?.copyWith(color: scheme.onErrorContainer),
                ),
              ),
            ],
          ),
        );
      case InputState.batch:
        final label = detected.kind == 'batch_file'
            ? 'Batch file (.txt)'
            : 'Batch · ${detected.entryCount} entries';
        return Padding(
          padding: const EdgeInsets.only(bottom: 12),
          child: _DetectionPill(
            icon: Icons.playlist_add_rounded,
            label: label,
            color: scheme.primary,
          ),
        );
      case InputState.single:
        final isYtDlp = detected.engine == EngineName.ytDlp;
        final color = isYtDlp ? semantics.engineYtDlp : semantics.engineAria2;
        final engineLabel = isYtDlp ? 'yt-dlp' : 'aria2c';
        final icon = isYtDlp
            ? Icons.movie_outlined
            : (detected.isTorrentOrMagnet ? Icons.hub_outlined : Icons.download_rounded);
        return Padding(
          padding: const EdgeInsets.only(bottom: 12),
          child: _DetectionPill(
            icon: icon,
            label: '$engineLabel · ${detected.kind}',
            color: color,
          ),
        );
    }
  }

  Widget _buildMetadataCard(BuildContext context, DetectedSource detected) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    final url = _input.text.trim();

    if (_probing) {
      return Container(
        margin: const EdgeInsets.only(top: 12),
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
        decoration: BoxDecoration(
          color: scheme.surfaceContainerLow,
          borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          border: Border.all(color: semantics.subtleBorder, width: 1),
        ),
        child: Row(
          children: [
            const SizedBox(
              width: 16,
              height: 16,
              child: CircularProgressIndicator(strokeWidth: 2),
            ),
            const SizedBox(width: 10),
            Expanded(
              child: Text(
                'Fetching file name, size, and format...',
                style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
              ),
            ),
          ],
        ),
      );
    }

    if (_probe != null && detected.isMedia) {
      final probe = _probe!;
      final size = _estimatedProbeSize(probe);
      final formatSummary = probe.isPlaylist
          ? 'Playlist · ${probe.entryCount} items'
          : [
              if (probe.ext.isNotEmpty) probe.ext.toUpperCase(),
              if (probe.formats.isNotEmpty) '${probe.formats.length} formats',
            ].join(' · ');
      return Container(
        margin: const EdgeInsets.only(top: 10),
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: scheme.surfaceContainerLow,
          borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          border: Border.all(color: semantics.engineYtDlp.withValues(alpha: 0.35), width: 1),
        ),
        child: Row(
          children: [
            Container(
              width: 36,
              height: 36,
              decoration: BoxDecoration(
                color: semantics.engineYtDlp.withValues(alpha: 0.14),
                borderRadius: BorderRadius.circular(DlBitsRadii.badge),
              ),
              child: Icon(Icons.movie_outlined, size: 19, color: semantics.engineYtDlp),
            ),
            const SizedBox(width: 10),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    probe.title.isNotEmpty ? probe.title : 'Media detected',
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: text.titleSmall,
                  ),
                  const SizedBox(height: 2),
                  Text(
                    [
                      if (formatSummary.isNotEmpty) formatSummary,
                      if (size > 0) formatBytes(size),
                    ].join(' · '),
                    style: text.bodySmall?.copyWith(
                      color: scheme.onSurfaceVariant,
                      fontFeatures: const [FontFeature.tabularFigures()],
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      );
    }

    if (_directMeta != null && detected.isAria2) {
      final meta = _directMeta!;
      return Container(
        margin: const EdgeInsets.only(top: 10),
        padding: const EdgeInsets.all(12),
        decoration: BoxDecoration(
          color: scheme.surfaceContainerLow,
          borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          border: Border.all(color: semantics.engineAria2.withValues(alpha: 0.35), width: 1),
        ),
        child: Row(
          children: [
            Container(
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
            const SizedBox(width: 10),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    meta.fileName.isNotEmpty ? meta.fileName : 'File ready',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: text.titleSmall,
                  ),
                  const SizedBox(height: 2),
                  Text(
                    [
                      meta.sizeBytes > 0 ? formatBytes(meta.sizeBytes) : 'Unknown size',
                      if (meta.contentType.isNotEmpty) meta.contentType,
                    ].join(' · '),
                    style: text.bodySmall?.copyWith(
                      color: scheme.onSurfaceVariant,
                      fontFeatures: const [FontFeature.tabularFigures()],
                    ),
                  ),
                ],
              ),
            ),
          ],
        ),
      );
    }

    if (_probeError != null && _needsPreFetch(detected)) {
      return Container(
        margin: const EdgeInsets.only(top: 12),
        padding: const EdgeInsets.fromLTRB(12, 8, 8, 8),
        decoration: BoxDecoration(
          color: scheme.secondaryContainer.withValues(alpha: 0.65),
          borderRadius: BorderRadius.circular(DlBitsRadii.tile),
        ),
        child: Row(
          children: [
            Icon(Icons.info_outline_rounded, size: 16, color: scheme.onSecondaryContainer),
            const SizedBox(width: 8),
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
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(DlBitsRadii.pill),
        border: Border.all(color: color.withValues(alpha: 0.28), width: 1),
      ),
      child: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(icon, size: 15, color: color),
          const SizedBox(width: 6),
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
