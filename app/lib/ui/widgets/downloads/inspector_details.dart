part of 'inspector_pane.dart';

extension _InspectorDetailsExt on InspectorPane {
  Widget _buildFilesSection(BuildContext context, DownloadItem item) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text('Files (${item.files.length})', style: text.labelLarge),
        const SizedBox(height: 6),
        Container(
          width: double.infinity,
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
          decoration: BoxDecoration(
            color: scheme.surfaceContainerHighest.withValues(alpha: 0.35),
            borderRadius: BorderRadius.circular(DlBitsRadii.panel),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              for (var i = 0; i < item.files.length; i++) ...[
                if (i > 0) const SizedBox(height: 4),
                Text(
                  item.files[i],
                  style: text.bodySmall?.copyWith(
                    fontFamily: 'monospace',
                    fontFamilyFallback: _monoFallback,
                  ),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
              ],
            ],
          ),
        ),
      ],
    );
  }

  Widget _buildSubfilesSection(BuildContext context, DownloadItem item) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    const tabular = [FontFeature.tabularFigures()];
    return Material(
      color: scheme.surfaceContainerHighest.withValues(alpha: 0.35),
      borderRadius: BorderRadius.circular(DlBitsRadii.panel),
      clipBehavior: Clip.antiAlias,
      child: Theme(
        data: Theme.of(context).copyWith(dividerColor: Colors.transparent),
        child: ExpansionTile(
          dense: true,
          tilePadding: const EdgeInsets.symmetric(horizontal: 10),
          childrenPadding: const EdgeInsets.fromLTRB(10, 0, 10, 10),
          title: Text('Subfiles (${item.subfiles.length})', style: text.labelLarge),
          children: [
            for (var i = 0; i < item.subfiles.length; i++) ...[
              if (i > 0) const SizedBox(height: 8),
              Row(
                children: [
                  Expanded(
                    child: Text(
                      item.subfiles[i].title,
                      style: text.bodySmall,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                  ),
                  const SizedBox(width: 8),
                  Text(
                    '${item.subfiles[i].progress.toStringAsFixed(0)}%',
                    style: text.labelSmall?.copyWith(
                      color: scheme.onSurfaceVariant,
                      fontFeatures: tabular,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 4),
              LinearProgressIndicator(
                value: (item.subfiles[i].progress / 100.0).clamp(0.0, 1.0),
                minHeight: 3,
                borderRadius: BorderRadius.circular(DlBitsRadii.pill),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Widget _buildLogTail(BuildContext context, DownloadItem item) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    const tabular = [FontFeature.tabularFigures()];
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Row(
          children: [
            Text('Log tail', style: text.labelLarge),
            if (item.logTail.isNotEmpty) ...[
              const SizedBox(width: 8),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                decoration: BoxDecoration(
                  color: scheme.surfaceContainerHighest,
                  borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                ),
                child: Text(
                  '${item.logTail.length}',
                  style: text.labelSmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                    fontFeatures: tabular,
                  ),
                ),
              ),
              const Spacer(),
              IconButton(
                tooltip: 'Copy logs',
                visualDensity: VisualDensity.compact,
                padding: EdgeInsets.zero,
                constraints: const BoxConstraints(minWidth: 28, minHeight: 28),
                icon: Icon(Icons.content_copy_rounded, size: 15, color: scheme.onSurfaceVariant),
                onPressed: () => _copyText(
                  context,
                  item.logTail.join('\n'),
                  'Logs copied to clipboard',
                ),
              ),
            ],
          ],
        ),
        const SizedBox(height: 6),
        Container(
          width: double.infinity,
          constraints: const BoxConstraints(minHeight: 88, maxHeight: 240),
          decoration: BoxDecoration(
            color: scheme.surfaceContainerHighest.withValues(alpha: 0.35),
            borderRadius: BorderRadius.circular(DlBitsRadii.panel),
          ),
          child: item.logTail.isEmpty
              ? Padding(
                  padding: const EdgeInsets.all(16),
                  child: Center(
                    child: Text(
                      'No log output yet',
                      style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                    ),
                  ),
                )
              : SizedBox(
                  height: (item.logTail.length * 20.0 + 16.0).clamp(88.0, 240.0),
                  child: ListView.builder(
                    padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 8),
                    itemCount: item.logTail.length,
                    itemBuilder: (context, index) => SelectableText(
                      item.logTail[index],
                      style: text.bodySmall?.copyWith(
                        fontFamily: 'monospace',
                        fontFamilyFallback: _monoFallback,
                        height: 1.4,
                      ),
                    ),
                  ),
                ),
        ),
      ],
    );
  }
}
