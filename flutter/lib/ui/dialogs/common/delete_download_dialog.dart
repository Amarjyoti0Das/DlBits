import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/dialog_header.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/badges.dart';

Future<void> confirmDeleteDownload(
  BuildContext context,
  DlBitsController controller,
  DownloadItem item,
) async {
  final deleteFiles = await showDialog<bool>(
    context: context,
    builder: (_) => _DeleteDownloadDialog(
      item: item,
      hapticFeedback: controller.hapticFeedback,
    ),
  );
  if (deleteFiles != null) {
    await controller.delete(
      item.id,
      deleteFiles: item.canDeleteFiles && deleteFiles,
    );
  }
}

class _DeleteDownloadDialog extends StatefulWidget {
  const _DeleteDownloadDialog({
    required this.item,
    required this.hapticFeedback,
  });

  final DownloadItem item;
  final bool hapticFeedback;

  @override
  State<_DeleteDownloadDialog> createState() => _DeleteDownloadDialogState();
}

class _DeleteDownloadDialogState extends State<_DeleteDownloadDialog> {
  bool _deleteFiles = false;

  void _toggleDeleteFiles(bool next) {
    if (widget.hapticFeedback) {
      HapticFeedback.selectionClick();
    }
    setState(() => _deleteFiles = next);
  }

  Widget _buildTargetCard(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final semantic = DlBitsSemanticColors.of(context);
    final item = widget.item;
    final sizeText = item.totalBytes > 0
        ? formatBytes(item.totalBytes)
        : (item.completedBytes > 0 ? formatBytes(item.completedBytes) : '');
    final fileIcon = item.files.length > 1
        ? Icons.folder_copy_outlined
        : (item.engine == EngineName.ytDlp
            ? Icons.video_file_outlined
            : Icons.insert_drive_file_outlined);

    return Container(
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
                    MetaTag(text: item.status.toUpperCase()),
                    if (sizeText.isNotEmpty) MetaTag(text: sizeText),
                    if (item.files.length > 1)
                      MetaTag(text: '${item.files.length} files'),
                  ],
                ),
              ],
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildActiveWarning(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final semantic = DlBitsSemanticColors.of(context);
    return Container(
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
          Icon(Icons.warning_amber_rounded, size: 17, color: semantic.warning),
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
    );
  }

  Widget _buildDeleteFilesOption(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final semantic = DlBitsSemanticColors.of(context);
    if (!widget.item.canDeleteFiles) {
      return Container(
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
      );
    }

    return Material(
      color: _deleteFiles
          ? scheme.errorContainer.withValues(alpha: 0.4)
          : Colors.transparent,
      borderRadius: BorderRadius.circular(DlBitsRadii.panel),
      child: InkWell(
        borderRadius: BorderRadius.circular(DlBitsRadii.panel),
        onTap: () => _toggleDeleteFiles(!_deleteFiles),
        child: AnimatedContainer(
          duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
          curve: DlBitsMotion.standard,
          padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 12),
          decoration: BoxDecoration(
            borderRadius: BorderRadius.circular(DlBitsRadii.panel),
            border: Border.all(
              color: _deleteFiles
                  ? scheme.error.withValues(alpha: 0.65)
                  : semantic.subtleBorder,
              width: _deleteFiles ? 1.2 : 1,
            ),
          ),
          child: Row(
            crossAxisAlignment: CrossAxisAlignment.center,
            children: [
              Checkbox(
                value: _deleteFiles,
                activeColor: scheme.error,
                checkColor: scheme.onError,
                visualDensity: VisualDensity.compact,
                materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
                onChanged: (value) => _toggleDeleteFiles(value ?? false),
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
                        color: _deleteFiles ? scheme.error : scheme.onSurface,
                      ),
                    ),
                    const SizedBox(height: 2),
                    Text(
                      _deleteFiles
                          ? 'Permanently removes downloaded data. This cannot be undone.'
                          : 'Only removes the entry from your list.',
                      style: text.bodySmall?.copyWith(
                        color: _deleteFiles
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
    );
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      insetPadding: DlBitsDialogMetrics.insetPadding,
      titlePadding: DlBitsDialogMetrics.titlePadding,
      contentPadding: DlBitsDialogMetrics.contentPadding,
      actionsPadding: DlBitsDialogMetrics.actionsPadding,
      title: DlBitsDialogTitle(
        icon: _deleteFiles
            ? Icons.delete_forever_rounded
            : Icons.delete_outline_rounded,
        title: 'Delete download?',
        destructive: _deleteFiles,
        onClose: () => Navigator.of(context).pop(),
      ),
      content: ConstrainedBox(
        constraints: const BoxConstraints(
          maxWidth: DlBitsBreakpoints.confirmDialogMaxWidth,
        ),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _buildTargetCard(context),
              if (widget.item.isActive) ...[
                const SizedBox(height: 10),
                _buildActiveWarning(context),
              ],
              const SizedBox(height: 12),
              _buildDeleteFilesOption(context),
            ],
          ),
        ),
      ),
      actions: [
        DlBitsDialogActions(
          cancelLabel: DlBitsLabels.cancel,
          onCancel: () => Navigator.of(context).pop(),
          confirmLabel: _deleteFiles ? 'Delete files' : 'Remove',
          onConfirm: () => Navigator.of(context).pop(_deleteFiles),
          confirmIcon: _deleteFiles
              ? Icons.delete_forever_rounded
              : Icons.delete_outline_rounded,
          destructive: _deleteFiles,
        ),
      ],
    );
  }
}
