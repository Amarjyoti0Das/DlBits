part of 'desktop_view.dart';

extension _DesktopToolbarExt on _DesktopViewState {
  Widget _buildListHeader(
    BuildContext context,
    DlBitsController controller,
    List<DownloadItem> items,
    GlobalStats stats,
  ) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    return Container(
      padding: const EdgeInsets.fromLTRB(18, 11, 18, 11),
      decoration: BoxDecoration(
        color: scheme.surface,
        border: Border(
          bottom: BorderSide(color: semantics.subtleBorder, width: 1),
        ),
      ),
      child: Row(
        children: [
          Expanded(
            child: Row(
              children: [
                Text(
                  dashboardTabs[controller.tabIndex.clamp(0, dashboardTabs.length - 1)].$2,
                  style: Theme.of(context).textTheme.titleSmall?.copyWith(
                        fontWeight: FontWeight.w700,
                      ),
                ),
                const SizedBox(width: 8),
                Container(
                  constraints: const BoxConstraints(minWidth: 28),
                  alignment: Alignment.center,
                  padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
                  decoration: BoxDecoration(
                    color: scheme.surfaceContainerHigh,
                    borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                  ),
                  child: Text(
                    '${items.length}',
                    style: Theme.of(context).textTheme.labelSmall?.copyWith(
                          color: scheme.onSurfaceVariant,
                          fontFeatures: const [FontFeature.tabularFigures()],
                        ),
                  ),
                ),
                if (stats.activeCount > 0 || stats.queuedCount > 0) ...[
                  const SizedBox(width: 10),
                  Flexible(
                    child: Text(
                      '${stats.activeCount} active · ${stats.queuedCount} queued',
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.labelMedium?.copyWith(
                            color: scheme.onSurfaceVariant,
                            fontFeatures: const [FontFeature.tabularFigures()],
                          ),
                    ),
                  ),
                ],
              ],
            ),
          ),
          const SizedBox(width: 12),
          Wrap(
            spacing: 8,
            runSpacing: 6,
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              OutlinedButton.icon(
                style: OutlinedButton.styleFrom(
                  visualDensity: VisualDensity.compact,
                ),
                onPressed: stats.failedCount > 0 ? () => controller.retryAll() : null,
                icon: const Icon(Icons.replay_rounded, size: 17),
                label: const Text('Retry Failed'),
              ),
              OutlinedButton.icon(
                style: OutlinedButton.styleFrom(
                  visualDensity: VisualDensity.compact,
                ),
                onPressed: (stats.completedCount + stats.failedCount) > 0
                    ? () => confirmClearDownloads(context, controller)
                    : null,
                icon: const Icon(Icons.clear_all_rounded, size: 17),
                label: const Text('Clear'),
              ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _wrapShortcuts(
    BuildContext context,
    DlBitsController controller,
    List<DownloadItem> items,
    Widget child,
  ) {
    return CallbackShortcuts(
      bindings: <ShortcutActivator, VoidCallback>{
        const SingleActivator(LogicalKeyboardKey.keyF, control: true): () {
          if (!_showSettings && !_showSearch) {
            _applyState(() => _showSearch = true);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyF, meta: true): () {
          if (!_showSettings && !_showSearch) {
            _applyState(() => _showSearch = true);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyN, control: true): () {
          openAddDialog(context, controller);
        },
        const SingleActivator(LogicalKeyboardKey.keyN, meta: true): () {
          openAddDialog(context, controller);
        },
        const SingleActivator(LogicalKeyboardKey.keyI, control: true): () {
          if (!_showSettings) {
            _applyState(() => _showInspector = !_showInspector);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyI, meta: true): () {
          if (!_showSettings) {
            _applyState(() => _showInspector = !_showInspector);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyR, control: true): () {
          controller.reconnect();
        },
        const SingleActivator(LogicalKeyboardKey.keyR, meta: true): () {
          controller.reconnect();
        },
        const SingleActivator(LogicalKeyboardKey.arrowDown, alt: true): () {
          if (!_showSettings) {
            _moveSelection(items, 1);
          }
        },
        const SingleActivator(LogicalKeyboardKey.arrowUp, alt: true): () {
          if (!_showSettings) {
            _moveSelection(items, -1);
          }
        },
        const SingleActivator(LogicalKeyboardKey.escape): _handleEscape,
      },
      child: Focus(
        autofocus: true,
        child: child,
      ),
    );
  }
}
