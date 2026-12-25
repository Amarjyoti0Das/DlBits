part of 'download_card.dart';

extension _DownloadCardActionsExt on DownloadCard {
  void _showActions(BuildContext context, DlBitsController ctrl) {
    if (ctrl.hapticFeedback) {
      HapticFeedback.mediumImpact();
    }
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    showModalBottomSheet<void>(
      context: context,
      showDragHandle: true,
      builder: (sheetCtx) => SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(12, 0, 12, 12),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Padding(
                padding: const EdgeInsets.fromLTRB(8, 0, 8, 8),
                child: Text(
                  item.displayTitle,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: text.titleSmall,
                ),
              ),
              ListTile(
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                leading: const Icon(Icons.info_outline_rounded),
                title: const Text('Inspect / Logs'),
                onTap: () {
                  Navigator.of(sheetCtx).pop();
                  onTap();
                },
              ),
              if (item.isActive)
                ListTile(
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                  leading: const Icon(Icons.pause_rounded),
                  title: const Text('Pause'),
                  onTap: () {
                    Navigator.of(sheetCtx).pop();
                    ctrl.pause(item.id);
                  },
                ),
              if (item.isPaused)
                ListTile(
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                  leading: const Icon(Icons.play_arrow_rounded),
                  title: const Text('Resume'),
                  onTap: () {
                    Navigator.of(sheetCtx).pop();
                    ctrl.resume(item.id);
                  },
                ),
              if (item.isFailed)
                ListTile(
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                  leading: const Icon(Icons.replay_rounded),
                  title: const Text('Retry'),
                  onTap: () {
                    Navigator.of(sheetCtx).pop();
                    ctrl.retry(item.id);
                  },
                ),
              if (item.isActive || item.isQueued || item.isPaused)
                ListTile(
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                  leading: const Icon(Icons.stop_circle_outlined),
                  title: const Text('Cancel'),
                  onTap: () {
                    Navigator.of(sheetCtx).pop();
                    ctrl.cancel(item.id);
                  },
                ),
              if (item.isQueued) ...[
                ListTile(
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                  leading: const Icon(Icons.arrow_upward_rounded),
                  title: const Text('Move Up'),
                  onTap: () {
                    Navigator.of(sheetCtx).pop();
                    ctrl.setPriority(item.id, -1);
                  },
                ),
                ListTile(
                  shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                  leading: const Icon(Icons.arrow_downward_rounded),
                  title: const Text('Move Down'),
                  onTap: () {
                    Navigator.of(sheetCtx).pop();
                    ctrl.setPriority(item.id, 1);
                  },
                ),
              ],
              Divider(height: 12, color: DlBitsSemanticColors.of(sheetCtx).subtleBorder),
              ListTile(
                shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
                leading: Icon(Icons.delete_outline_rounded, color: scheme.error),
                title: Text('Delete', style: TextStyle(color: scheme.error)),
                onTap: () {
                  Navigator.of(sheetCtx).pop();
                  confirmDeleteDownload(context, ctrl, item);
                },
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget? _buildPrimaryAction(BuildContext context, DlBitsController? ctrl) {
    if (ctrl == null) {
      return null;
    }
    if (item.isActive || item.isQueued) {
      return IconButton(
        tooltip: 'Pause',
        visualDensity: VisualDensity.compact,
        icon: const Icon(Icons.pause_rounded, size: 19),
        onPressed: () {
          if (ctrl.hapticFeedback) {
            HapticFeedback.selectionClick();
          }
          ctrl.pause(item.id);
        },
      );
    }
    if (item.isPaused) {
      return IconButton(
        tooltip: 'Resume',
        visualDensity: VisualDensity.compact,
        icon: const Icon(Icons.play_arrow_rounded, size: 20),
        onPressed: () {
          if (ctrl.hapticFeedback) {
            HapticFeedback.selectionClick();
          }
          ctrl.resume(item.id);
        },
      );
    }
    if (item.isFailed) {
      return IconButton(
        tooltip: 'Retry',
        visualDensity: VisualDensity.compact,
        icon: const Icon(Icons.replay_rounded, size: 19),
        onPressed: () {
          if (ctrl.hapticFeedback) {
            HapticFeedback.selectionClick();
          }
          ctrl.retry(item.id);
        },
      );
    }
    return null;
  }
}
