import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../theme/theme.dart';
import '../common/motion.dart';

class InspectorFilesSection extends StatelessWidget {
  const InspectorFilesSection({
    super.key,
    required this.item,
    this.collapsible = false,
    this.initiallyExpanded = true,
    this.haptic = false,
  });

  final DownloadItem item;
  final bool collapsible;
  final bool initiallyExpanded;
  final bool haptic;

  Future<void> _copyPath(BuildContext context, String path) async {
    if (path.isEmpty) {
      return;
    }
    if (haptic) {
      HapticFeedback.selectionClick();
    }
    await Clipboard.setData(ClipboardData(text: path));
    if (!context.mounted) {
      return;
    }
    showAppToast(context, 'Path copied to clipboard');
  }

  Widget _buildFileList(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        for (var i = 0; i < item.files.length; i++) ...[
          if (i > 0)
            Padding(
              padding: const EdgeInsets.symmetric(vertical: DlBitsSpacing.xs + 2),
              child: Divider(height: 1, color: semantics.subtleBorder),
            ),
          Builder(
            builder: (context) {
              final rawPath = item.files[i];
              final parts = splitFilePath(rawPath);
              return Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Padding(
                    padding: const EdgeInsets.only(top: 2),
                    child: Icon(
                      Icons.insert_drive_file_outlined,
                      size: DlBitsIconSizes.xs,
                      color: scheme.onSurfaceVariant,
                    ),
                  ),
                  const SizedBox(width: DlBitsSpacing.sm),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        SelectableText(
                          parts.name,
                          style: text.bodySmall?.copyWith(
                            fontWeight: FontWeight.w600,
                            color: scheme.onSurface,
                            height: 1.3,
                          ),
                        ),
                        if (parts.dir.isNotEmpty) ...[
                          const SizedBox(height: 2),
                          SelectableText(
                            parts.dir,
                            style: text.labelSmall?.copyWith(
                              color: scheme.onSurfaceVariant,
                              fontFamily: 'monospace',
                              fontFamilyFallback: DlBitsTextStyles.monoFallback,
                              height: 1.3,
                            ),
                          ),
                        ],
                      ],
                    ),
                  ),
                  const SizedBox(width: DlBitsSpacing.xs),
                  IconButton(
                    tooltip: 'Copy path',
                    visualDensity: VisualDensity.compact,
                    padding: EdgeInsets.zero,
                    constraints: const BoxConstraints(minWidth: 28, minHeight: 28),
                    icon: Icon(
                      Icons.content_copy_rounded,
                      size: DlBitsIconSizes.xs + 1,
                      color: scheme.onSurfaceVariant,
                    ),
                    onPressed: () => _copyPath(context, rawPath),
                  ),
                ],
              );
            },
          ),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    if (collapsible) {
      return Material(
        color: scheme.surfaceContainerHigh,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(DlBitsRadii.panel),
          side: BorderSide(color: semantics.subtleBorder, width: 1),
        ),
        clipBehavior: Clip.antiAlias,
        child: Theme(
          data: Theme.of(context).copyWith(dividerColor: Colors.transparent),
          child: ExpansionTile(
            initiallyExpanded: initiallyExpanded,
            dense: true,
            tilePadding: const EdgeInsets.symmetric(horizontal: DlBitsSpacing.md),
            childrenPadding: const EdgeInsets.fromLTRB(
              DlBitsSpacing.md,
              0,
              DlBitsSpacing.md,
              DlBitsSpacing.md,
            ),
            title: Text('Output files (${item.files.length})', style: text.labelLarge),
            children: [
              SizedBox(width: double.infinity, child: _buildFileList(context)),
            ],
          ),
        ),
      );
    }
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(DlBitsSpacing.md),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerHigh,
        borderRadius: BorderRadius.circular(DlBitsRadii.panel),
        border: Border.all(color: semantics.subtleBorder, width: 1),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Icon(
                Icons.folder_copy_outlined,
                size: DlBitsIconSizes.sm,
                color: scheme.onSurfaceVariant,
              ),
              const SizedBox(width: DlBitsSpacing.xs + 2),
              Text(
                'Output files',
                style: text.labelLarge?.copyWith(fontWeight: FontWeight.w600),
              ),
              const Spacer(),
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                decoration: BoxDecoration(
                  color: scheme.surfaceContainerHighest,
                  borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                ),
                child: Text(
                  '${item.files.length}',
                  style: text.labelSmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                    fontFeatures: const [FontFeature.tabularFigures()],
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: DlBitsSpacing.sm),
          Divider(height: 1, color: semantics.subtleBorder),
          const SizedBox(height: DlBitsSpacing.sm),
          _buildFileList(context),
        ],
      ),
    );
  }
}
