import 'package:flutter/material.dart';

import '../../../core/protocol_gen.dart';
import '../../../core/protocol.dart';
import '../../../state/controller.dart';
import '../../widgets/common/dialog_header.dart';

Future<void> confirmClearDownloads(
  BuildContext context,
  DlBitsController controller, {
  String? scope,
}) async {
  if (!controller.confirmBeforeClear) {
    await controller.clear(scope ?? DlBitsProtocol.clearScopeAll);
    return;
  }
  final confirmed = await showDialog<String>(
    context: context,
    builder: (_) => _ClearDownloadsDialog(initialScope: scope),
  );
  if (confirmed != null) {
    await controller.clear(confirmed);
  }
}

class _ClearDownloadsDialog extends StatefulWidget {
  const _ClearDownloadsDialog({this.initialScope});

  final String? initialScope;

  @override
  State<_ClearDownloadsDialog> createState() => _ClearDownloadsDialogState();
}

class _ClearDownloadsDialogState extends State<_ClearDownloadsDialog> {
  late String _selectedScope;

  @override
  void initState() {
    super.initState();
    _selectedScope = widget.initialScope ?? DlBitsProtocol.clearScopeAll;
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final (title, description, buttonLabel) = switch (_selectedScope) {
      DlBitsProtocol.clearScopeCompleted => (
          'Clear completed downloads?',
          'Removes completed entries from the list. Downloaded files on disk are kept.',
          'Clear Completed',
        ),
      DlBitsProtocol.clearScopeFailed => (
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
        onClose: () => Navigator.of(context).pop(),
      ),
      content: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Text(
            description,
            style: text.bodyMedium?.copyWith(
              color: scheme.onSurfaceVariant,
              height: 1.35,
            ),
          ),
          if (widget.initialScope == null) ...[
            const SizedBox(height: 14),
            SegmentedButton<String>(
              segments: const [
                ButtonSegment<String>(
                  value: DlBitsProtocol.clearScopeCompleted,
                  label: Text(DlBitsLabels.tabCompleted),
                ),
                ButtonSegment<String>(
                  value: DlBitsProtocol.clearScopeFailed,
                  label: Text(DlBitsLabels.tabFailed),
                ),
                ButtonSegment<String>(
                  value: DlBitsProtocol.clearScopeAll,
                  label: Text(DlBitsLabels.all),
                ),
              ],
              selected: <String>{_selectedScope},
              onSelectionChanged: (next) =>
                  setState(() => _selectedScope = next.first),
            ),
          ],
        ],
      ),
      actions: [
        DlBitsDialogActions(
          cancelLabel: DlBitsLabels.cancel,
          onCancel: () => Navigator.of(context).pop(),
          confirmLabel: buttonLabel,
          onConfirm: () => Navigator.of(context).pop(_selectedScope),
          confirmIcon: Icons.clear_all_rounded,
          destructive: true,
        ),
      ],
    );
  }
}
