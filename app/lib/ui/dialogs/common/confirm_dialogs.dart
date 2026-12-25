import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/dialog_header.dart';
import '../../widgets/common/motion.dart';

Future<void> confirmDeleteDownload(
  BuildContext context,
  DlBitsController controller,
  DownloadItem item,
) async {
  var deleteFiles = false;
  final confirmed = await showDialog<bool>(
    context: context,
    builder: (dialogCtx) => StatefulBuilder(
      builder: (dialogCtx, setState) {
        final theme = Theme.of(dialogCtx);
        final scheme = theme.colorScheme;
        final text = theme.textTheme;
        final semantic = DlBitsSemanticColors.of(dialogCtx);
        final sizeText = item.totalBytes > 0
            ? formatBytes(item.totalBytes)
            : (item.completedBytes > 0 ? formatBytes(item.completedBytes) : '');
        final fileIcon = item.files.length > 1
            ? Icons.folder_copy_outlined
            : (item.engine == EngineName.ytDlp
                ? Icons.video_file_outlined
                : Icons.insert_drive_file_outlined);

        void toggleDeleteFiles(bool next) {
          if (controller.hapticFeedback) {
            HapticFeedback.selectionClick();
          }
          setState(() => deleteFiles = next);
        }

        Widget metaPill(String label) {
          return Container(
            padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
            decoration: BoxDecoration(
              color: scheme.surfaceContainerHigh,
              borderRadius: BorderRadius.circular(DlBitsRadii.pill),
            ),
            child: Text(
              label,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: text.labelSmall?.copyWith(
                color: scheme.onSurfaceVariant,
                fontWeight: FontWeight.w600,
                fontFeatures: const [FontFeature.tabularFigures()],
              ),
            ),
          );
        }

        return AlertDialog(
          insetPadding: DlBitsDialogMetrics.insetPadding,
          titlePadding: DlBitsDialogMetrics.titlePadding,
          contentPadding: DlBitsDialogMetrics.contentPadding,
          actionsPadding: DlBitsDialogMetrics.actionsPadding,
          title: DlBitsDialogTitle(
            icon: deleteFiles
                ? Icons.delete_forever_rounded
                : Icons.delete_outline_rounded,
            title: 'Delete download?',
            destructive: deleteFiles,
            onClose: () => Navigator.of(dialogCtx).pop(false),
          ),
          content: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 400),
            child: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Container(
                    padding: const EdgeInsets.all(14),
                    decoration: BoxDecoration(
                      color: scheme.surfaceContainerHighest.withValues(alpha: 0.45),
                      borderRadius: BorderRadius.circular(DlBitsRadii.panel),
                      border: Border.all(color: semantic.subtleBorder),
                    ),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Container(
                          width: 34,
                          height: 34,
                          decoration: BoxDecoration(
                            color: scheme.surfaceContainerHigh,
                            borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                          ),
                          child: Icon(fileIcon, size: 18, color: scheme.onSurfaceVariant),
                        ),
                        const SizedBox(width: 12),
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                item.displayTitle,
                                maxLines: 2,
                                overflow: TextOverflow.ellipsis,
                                style: text.titleSmall?.copyWith(
                                  fontWeight: FontWeight.w600,
                                  height: 1.25,
                                ),
                              ),
                              if (item.dir.isNotEmpty) ...[
                                const SizedBox(height: 6),
                                Row(
                                  children: [
                                    Icon(
                                      Icons.folder_outlined,
                                      size: 13,
                                      color: scheme.onSurfaceVariant,
                                    ),
                                    const SizedBox(width: 5),
                                    Expanded(
                                      child: Text(
                                        item.dir,
                                        maxLines: 1,
                                        overflow: TextOverflow.ellipsis,
                                        style: text.labelSmall?.copyWith(
                                          color: scheme.onSurfaceVariant,
                                        ),
                                      ),
                                    ),
                                  ],
                                ),
                              ],
                              const SizedBox(height: 8),
                              Wrap(
                                spacing: 6,
                                runSpacing: 6,
                                children: [
                                  metaPill(item.status.toUpperCase()),
                                  if (sizeText.isNotEmpty) metaPill(sizeText),
                                  if (item.files.length > 1)
                                    metaPill('${item.files.length} files'),
                                ],
                              ),
                            ],
                          ),
                        ),
                      ],
                    ),
                  ),
                  if (item.isActive) ...[
                    const SizedBox(height: 10),
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
                      decoration: BoxDecoration(
                        color: semantic.warning.withValues(alpha: 0.14),
                        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                        border: Border.all(
                          color: semantic.warning.withValues(alpha: 0.35),
                        ),
                      ),
                      child: Row(
                        children: [
                          Icon(
                            Icons.warning_amber_rounded,
                            size: 17,
                            color: semantic.warning,
                          ),
                          const SizedBox(width: 8),
                          Expanded(
                            child: Text(
                              'Active download will be canceled first.',
                              style: text.bodySmall?.copyWith(
                                color: semantic.warning,
                                fontWeight: FontWeight.w600,
                              ),
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                  const SizedBox(height: 12),
                if (item.canDeleteFiles)
                  Material(
                    color: deleteFiles
                        ? scheme.errorContainer.withValues(alpha: 0.4)
                        : Colors.transparent,
                    borderRadius: BorderRadius.circular(DlBitsRadii.panel),
                    child: InkWell(
                      borderRadius: BorderRadius.circular(DlBitsRadii.panel),
                      onTap: () => toggleDeleteFiles(!deleteFiles),
                      child: AnimatedContainer(
                        duration: DlBitsMotion.resolve(dialogCtx, DlBitsMotion.fast),
                        curve: DlBitsMotion.standard,
                        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 12),
                        decoration: BoxDecoration(
                          borderRadius: BorderRadius.circular(DlBitsRadii.panel),
                          border: Border.all(
                            color: deleteFiles
                                ? scheme.error.withValues(alpha: 0.65)
                                : semantic.subtleBorder,
                            width: deleteFiles ? 1.2 : 1,
                          ),
                        ),
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.center,
                          children: [
                            Checkbox(
                              value: deleteFiles,
                              activeColor: scheme.error,
                              checkColor: scheme.onError,
                              visualDensity: VisualDensity.compact,
                              materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
                              onChanged: (value) => toggleDeleteFiles(value ?? false),
                            ),
                            const SizedBox(width: 8),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    'Also delete files from disk',
                                    style: text.bodyMedium?.copyWith(
                                      fontWeight: FontWeight.w600,
                                      color: deleteFiles
                                          ? scheme.error
                                          : scheme.onSurface,
                                    ),
                                  ),
                                  const SizedBox(height: 2),
                                  Text(
                                    deleteFiles
                                        ? 'Permanently removes downloaded data. This cannot be undone.'
                                        : 'Only removes the entry from your list.',
                                    style: text.bodySmall?.copyWith(
                                      color: deleteFiles
                                          ? scheme.onErrorContainer
                                          : scheme.onSurfaceVariant,
                                      height: 1.3,
                                    ),
                                  ),
                                ],
                              ),
                            ),
                          ],
                        ),
                      ),
                    ),
                  )
                else
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
                    decoration: BoxDecoration(
                      color: scheme.surfaceContainerHighest.withValues(alpha: 0.35),
                      borderRadius: BorderRadius.circular(DlBitsRadii.panel),
                      border: Border.all(color: semantic.subtleBorder),
                    ),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.center,
                      children: [
                        Icon(
                          Icons.info_outline_rounded,
                          size: 18,
                          color: scheme.onSurfaceVariant,
                        ),
                        const SizedBox(width: 10),
                        Expanded(
                          child: Text(
                            'Removes the entry from your list. Deleting files from disk is unavailable for this download.',
                            style: text.bodySmall?.copyWith(
                              color: scheme.onSurfaceVariant,
                              height: 1.35,
                            ),
                          ),
                        ),
                      ],
                    ),
                  ),
              ],
            ),
            ),
          ),
          actions: [
            DlBitsDialogActions(
              cancelLabel: 'Cancel',
              onCancel: () => Navigator.of(dialogCtx).pop(false),
              confirmLabel: deleteFiles ? 'Delete files' : 'Remove',
              onConfirm: () => Navigator.of(dialogCtx).pop(true),
              confirmIcon: deleteFiles
                  ? Icons.delete_forever_rounded
                  : Icons.delete_outline_rounded,
              destructive: deleteFiles,
            ),
          ],
        );
      },
    ),
  );
  if (confirmed == true) {
    await controller.delete(item.id, deleteFiles: item.canDeleteFiles && deleteFiles);
  }
}

Future<void> confirmClearDownloads(
  BuildContext context,
  DlBitsController controller, {
  String? scope,
}) async {
  if (!controller.confirmBeforeClear) {
    await controller.clear(scope ?? 'all');
    return;
  }
  final scheme = Theme.of(context).colorScheme;
  final text = Theme.of(context).textTheme;
  var selectedScope = scope ?? 'all';
  final confirmed = await showDialog<String>(
    context: context,
    builder: (dialogCtx) => StatefulBuilder(
      builder: (ctx, setState) {
        final (title, description, buttonLabel) = switch (selectedScope) {
          'completed' => (
              'Clear completed downloads?',
              'Removes completed entries from the list. Downloaded files on disk are kept.',
              'Clear Completed',
            ),
          'failed' => (
              'Clear failed downloads?',
              'Removes failed and canceled entries from the list. Downloaded files on disk are kept.',
              'Clear Failed',
            ),
          _ => (
              'Clear all finished downloads?',
              'Removes completed and failed entries from the list. Downloaded files on disk are kept.',
              'Clear All',
            ),
        };
        return AlertDialog(
          insetPadding: DlBitsDialogMetrics.insetPadding,
          titlePadding: DlBitsDialogMetrics.titlePadding,
          contentPadding: DlBitsDialogMetrics.contentPadding,
          actionsPadding: DlBitsDialogMetrics.actionsPadding,
          title: DlBitsDialogTitle(
            icon: Icons.cleaning_services_rounded,
            title: title,
            destructive: true,
            onClose: () => Navigator.of(dialogCtx).pop(),
          ),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Text(
                description,
                style: text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant, height: 1.35),
              ),
              if (scope == null) ...[
                const SizedBox(height: 14),
                SegmentedButton<String>(
                  segments: const [
                    ButtonSegment<String>(value: 'completed', label: Text('Done')),
                    ButtonSegment<String>(value: 'failed', label: Text('Failed')),
                    ButtonSegment<String>(value: 'all', label: Text('All')),
                  ],
                  selected: <String>{selectedScope},
                  onSelectionChanged: (next) => setState(() => selectedScope = next.first),
                ),
              ],
            ],
          ),
          actions: [
            DlBitsDialogActions(
              cancelLabel: 'Cancel',
              onCancel: () => Navigator.of(dialogCtx).pop(),
              confirmLabel: buttonLabel,
              onConfirm: () => Navigator.of(dialogCtx).pop(selectedScope),
              confirmIcon: Icons.clear_all_rounded,
              destructive: true,
            ),
          ],
        );
      },
    ),
  );
  if (confirmed != null) {
    await controller.clear(confirmed);
  }
}
