import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/common/delete_download_dialog.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/downloads/inspector_pane.dart';

Future<void> openMobileDownloadDetails(
  BuildContext context,
  DlBitsController controller,
  DownloadItem item, {
  int initialTab = 0,
}) async {
  if (controller.hapticFeedback) {
    HapticFeedback.selectionClick();
  }
  controller.select(item.id);
  await Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (_) => DownloadDetailsScreen(
        controller: controller,
        item: item,
        initialTab: initialTab,
      ),
    ),
  );
  if (controller.selectedId == item.id) {
    controller.select(null);
  }
}

class DownloadDetailsScreen extends StatefulWidget {
  const DownloadDetailsScreen({
    super.key,
    required this.controller,
    required this.item,
    this.initialTab = 0,
  });

  final DlBitsController controller;
  final DownloadItem item;
  final int initialTab;

  @override
  State<DownloadDetailsScreen> createState() => _DownloadDetailsScreenState();
}

class _DownloadDetailsScreenState extends State<DownloadDetailsScreen> {
  bool _popping = false;

  DlBitsController get controller => widget.controller;
  DownloadItem get item => widget.item;

  DownloadItem? _findCurrent() {
    final downloads = controller.snapshot?.downloads;
    if (downloads == null) {
      return null;
    }
    for (final dl in downloads) {
      if (dl.id == item.id) {
        return dl;
      }
    }
    return null;
  }

  Future<void> _act(
    BuildContext context,
    String id,
    Future<bool> Function() action,
  ) async {
    if (controller.hapticFeedback) {
      HapticFeedback.selectionClick();
    }
    final ok = await action();
    if (!context.mounted || !ok) {
      return;
    }
    showAppToast(context, 'Updated ${shortId(id)}');
  }

  Future<void> _copyText(
    BuildContext context,
    String value,
    String toast,
  ) async {
    if (value.isEmpty) {
      return;
    }
    if (controller.hapticFeedback) {
      HapticFeedback.selectionClick();
    }
    await Clipboard.setData(ClipboardData(text: value));
    if (!context.mounted) {
      return;
    }
    showAppToast(context, toast);
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return ListenableBuilder(
      listenable: controller,
      builder: (context, _) {
        final current = _findCurrent();
        if (current == null) {
          if (!_popping) {
            _popping = true;
            WidgetsBinding.instance.addPostFrameCallback((_) {
              if (mounted && ModalRoute.of(context)?.isCurrent == true) {
                Navigator.of(context).pop();
              }
            });
          }
          return const Scaffold(body: SizedBox.shrink());
        }
        final hasBottomBar = current.isActive ||
            current.isQueued ||
            current.isPaused ||
            current.isFailed;
        return Scaffold(
          backgroundColor: scheme.surface,
          appBar: AppBar(
            title: const Text('Details'),
            actions: [
              IconButton(
                tooltip: 'Copy ID',
                icon: const Icon(Icons.tag_rounded),
                onPressed: () => _copyText(
                  context,
                  current.id,
                  'ID copied to clipboard',
                ),
              ),
              IconButton(
                tooltip: DlBitsLabels.delete,
                icon: Icon(
                  Icons.delete_outline_rounded,
                  color: scheme.error,
                ),
                onPressed: () => confirmDeleteDownload(
                  context,
                  controller,
                  current,
                ),
              ),
            ],
          ),
          body: InspectorPane(
            controller: controller,
            item: current,
            initialTab: widget.initialTab,
            showHeaderActions: false,
          ),
          bottomNavigationBar: hasBottomBar
              ? _DownloadDetailsBottomBar(
                  item: current,
                  controller: controller,
                  onAction: (action) => _act(context, current.id, action),
                )
              : null,
        );
      },
    );
  }
}

class _DownloadDetailsBottomBar extends StatelessWidget {
  const _DownloadDetailsBottomBar({
    required this.item,
    required this.controller,
    required this.onAction,
  });

  final DownloadItem item;
  final DlBitsController controller;
  final Future<void> Function(Future<bool> Function() action) onAction;

  Widget _buildCancelAction({required bool compact}) {
    if (compact || item.isQueued) {
      return IconButton.outlined(
        tooltip: DlBitsLabels.cancel,
        onPressed: () => onAction(() => controller.cancel(item.id)),
        icon: const Icon(Icons.stop_circle_outlined),
      );
    }
    return OutlinedButton.icon(
      onPressed: () => onAction(() => controller.cancel(item.id)),
      icon: const Icon(Icons.stop_circle_outlined),
      label: const Text(DlBitsLabels.cancel),
    );
  }

  Widget _buildPriorityAction({required bool compact}) {
    if (compact) {
      return PopupMenuButton<int>(
        tooltip: 'Queue priority',
        icon: const Icon(Icons.swap_vert_rounded),
        onSelected: (priority) => onAction(
          () => controller.setPriority(item.id, priority),
        ),
        itemBuilder: (context) => [
          const PopupMenuItem<int>(
            value: -1,
            child: Text(DlBitsLabels.moveUp),
          ),
          const PopupMenuItem<int>(
            value: 1,
            child: Text(DlBitsLabels.moveDown),
          ),
        ],
      );
    }
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        IconButton.outlined(
          tooltip: DlBitsLabels.moveUp,
          onPressed: () => onAction(
            () => controller.setPriority(item.id, -1),
          ),
          icon: const Icon(Icons.arrow_upward_rounded),
        ),
        const SizedBox(width: DlBitsSpacing.xs),
        IconButton.outlined(
          tooltip: DlBitsLabels.moveDown,
          onPressed: () => onAction(
            () => controller.setPriority(item.id, 1),
          ),
          icon: const Icon(Icons.arrow_downward_rounded),
        ),
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final isQueued = item.isQueued;
    final canPause = item.isActive || item.isQueued;
    final canCancel = item.isActive || item.isQueued || item.isPaused;

    Widget? primary;
    if (canPause) {
      primary = FilledButton.icon(
        onPressed: () => onAction(() => controller.pause(item.id)),
        icon: const Icon(Icons.pause_rounded),
        label: const Text(DlBitsLabels.pause),
      );
    } else if (item.isPaused) {
      primary = FilledButton.icon(
        onPressed: () => onAction(() => controller.resume(item.id)),
        icon: const Icon(Icons.play_arrow_rounded),
        label: const Text(DlBitsLabels.resume),
      );
    } else if (item.isFailed) {
      primary = FilledButton.icon(
        onPressed: () => onAction(() => controller.retry(item.id)),
        icon: const Icon(Icons.replay_rounded),
        label: const Text(DlBitsLabels.retry),
      );
    }

    return DecoratedBox(
      decoration: BoxDecoration(
        color: scheme.surfaceContainerLow,
        border: Border(
          top: BorderSide(color: semantics.subtleBorder, width: 1),
        ),
      ),
      child: SafeArea(
        top: false,
        child: Padding(
          padding: const EdgeInsets.symmetric(
            horizontal: DlBitsSpacing.lg,
            vertical: DlBitsSpacing.md,
          ),
          child: LayoutBuilder(
            builder: (context, constraints) {
              final compact = constraints.maxWidth <
                  DlBitsBreakpoints.detailsCompactActions;
              return Row(
                children: [
                  if (primary != null) Expanded(child: primary),
                  if (canCancel) ...[
                    const SizedBox(width: DlBitsSpacing.sm),
                    _buildCancelAction(compact: compact),
                  ],
                  if (isQueued) ...[
                    SizedBox(
                        width: compact ? DlBitsSpacing.xs : DlBitsSpacing.sm),
                    _buildPriorityAction(compact: compact),
                  ],
                ],
              );
            },
          ),
        ),
      ),
    );
  }
}
