import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import 'command_palette_actions.dart';

Future<void> showCommandPalette(
  BuildContext context,
  DlBitsController controller, {
  required VoidCallback onAddDownload,
  required VoidCallback onToggleInspector,
  required VoidCallback onToggleRail,
  required VoidCallback onToggleSearch,
  required VoidCallback onOpenSettings,
  VoidCallback? onToggleDense,
}) {
  return showDialog<void>(
    context: context,
    barrierColor: Colors.black.withValues(alpha: 0.48),
    builder: (dialogCtx) => _CommandPaletteDialog(
      controller: controller,
      hostContext: context,
      onAddDownload: onAddDownload,
      onToggleInspector: onToggleInspector,
      onToggleRail: onToggleRail,
      onToggleSearch: onToggleSearch,
      onOpenSettings: onOpenSettings,
      onToggleDense: onToggleDense,
    ),
  );
}

class _CommandPaletteDialog extends StatefulWidget {
  const _CommandPaletteDialog({
    required this.controller,
    required this.hostContext,
    required this.onAddDownload,
    required this.onToggleInspector,
    required this.onToggleRail,
    required this.onToggleSearch,
    required this.onOpenSettings,
    this.onToggleDense,
  });

  final DlBitsController controller;
  final BuildContext hostContext;
  final VoidCallback onAddDownload;
  final VoidCallback onToggleInspector;
  final VoidCallback onToggleRail;
  final VoidCallback onToggleSearch;
  final VoidCallback onOpenSettings;
  final VoidCallback? onToggleDense;

  @override
  State<_CommandPaletteDialog> createState() => _CommandPaletteDialogState();
}

class _CommandPaletteDialogState extends State<_CommandPaletteDialog> {
  final _queryCtrl = TextEditingController();
  final _scrollCtrl = ScrollController();
  final _focusNode = FocusNode();
  int _activeIndex = 0;

  String get _mod => Platform.isMacOS ? '\u2318' : 'Ctrl+';

  @override
  void dispose() {
    _queryCtrl.dispose();
    _scrollCtrl.dispose();
    _focusNode.dispose();
    super.dispose();
  }

  void _execute(PaletteAction action) {
    Navigator.of(context).pop();
    action.onRun();
  }

  void _move(int delta, int count) {
    if (count == 0) {
      return;
    }
    final next = (_activeIndex + delta).clamp(0, count - 1);
    setState(() {
      _activeIndex = next;
    });
    if (_scrollCtrl.hasClients) {
      const approxItemHeight = 48.0;
      final viewport = _scrollCtrl.position.viewportDimension;
      final itemTop = next * approxItemHeight;
      final itemBottom = itemTop + approxItemHeight;
      final current = _scrollCtrl.offset;
      if (itemTop < current) {
        _scrollCtrl.jumpTo(itemTop.clamp(0.0, _scrollCtrl.position.maxScrollExtent));
      } else if (itemBottom > current + viewport) {
        _scrollCtrl.jumpTo((itemBottom - viewport).clamp(0.0, _scrollCtrl.position.maxScrollExtent));
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    final actions = buildPaletteActions(
      hostContext: widget.hostContext,
      controller: widget.controller,
      rawQuery: _queryCtrl.text,
      modKey: _mod,
      onAddDownload: widget.onAddDownload,
      onToggleInspector: widget.onToggleInspector,
      onToggleRail: widget.onToggleRail,
      onToggleSearch: widget.onToggleSearch,
      onOpenSettings: widget.onOpenSettings,
      onToggleDense: widget.onToggleDense,
    );
    final activeIdx = actions.isEmpty ? 0 : _activeIndex.clamp(0, actions.length - 1);

    return Dialog(
      insetPadding: const EdgeInsets.symmetric(horizontal: 24, vertical: 64),
      alignment: Alignment.topCenter,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.dialog),
        side: BorderSide(color: semantics.subtleBorder, width: 1),
      ),
      clipBehavior: Clip.antiAlias,
      child: ConstrainedBox(
        constraints: const BoxConstraints(
          maxWidth: DlBitsBreakpoints.commandPaletteMaxWidth,
          maxHeight: 440,
        ),
        child: CallbackShortcuts(
          bindings: <ShortcutActivator, VoidCallback>{
            const SingleActivator(LogicalKeyboardKey.arrowDown): () => _move(1, actions.length),
            const SingleActivator(LogicalKeyboardKey.arrowUp): () => _move(-1, actions.length),
            const SingleActivator(LogicalKeyboardKey.enter): () {
              if (actions.isNotEmpty) {
                _execute(actions[activeIdx]);
              }
            },
            const SingleActivator(LogicalKeyboardKey.escape): () => Navigator.of(context).pop(),
          },
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: DlBitsSpacing.md,
                  vertical: DlBitsSpacing.xs,
                ),
                decoration: BoxDecoration(
                  color: scheme.surfaceContainerLow,
                  border: Border(
                    bottom: BorderSide(color: semantics.subtleBorder, width: 1),
                  ),
                ),
                child: Row(
                  children: [
                    Icon(
                      Icons.terminal_rounded,
                      size: DlBitsIconSizes.md,
                      color: scheme.onSurfaceVariant,
                    ),
                    const SizedBox(width: DlBitsSpacing.sm),
                    Expanded(
                      child: TextField(
                        controller: _queryCtrl,
                        focusNode: _focusNode,
                        autofocus: true,
                        style: text.bodyMedium,
                        decoration: const InputDecoration(
                          hintText: 'Type a command or paste a URL...',
                          filled: false,
                          border: InputBorder.none,
                          enabledBorder: InputBorder.none,
                          focusedBorder: InputBorder.none,
                          isDense: true,
                          contentPadding: EdgeInsets.symmetric(vertical: 10),
                        ),
                        onChanged: (_) => setState(() => _activeIndex = 0),
                      ),
                    ),
                    Container(
                      padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                      decoration: BoxDecoration(
                        color: scheme.surfaceContainerHigh,
                        borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                        border: Border.all(color: semantics.subtleBorder, width: 1),
                      ),
                      child: Text(
                        'ESC',
                        style: DlBitsTextStyles.monoKeyCap(scheme.onSurfaceVariant),
                      ),
                    ),
                  ],
                ),
              ),
              Flexible(
                child: actions.isEmpty
                    ? Padding(
                        padding: const EdgeInsets.all(DlBitsSpacing.xxl),
                        child: Center(
                          child: Text(
                            'No matching commands',
                            style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                          ),
                        ),
                      )
                    : ListView.builder(
                        controller: _scrollCtrl,
                        shrinkWrap: true,
                        padding: const EdgeInsets.symmetric(vertical: DlBitsSpacing.xs),
                        itemCount: actions.length,
                        itemBuilder: (context, index) {
                          final action = actions[index];
                          final showGroup = index == 0 || actions[index - 1].group != action.group;
                          return _PaletteActionTile(
                            action: action,
                            showGroup: showGroup,
                            isSelected: index == activeIdx,
                            onTap: () => _execute(action),
                            onHover: (hovering) {
                              if (hovering && _activeIndex != index) {
                                setState(() => _activeIndex = index);
                              }
                            },
                          );
                        },
                      ),
              ),
              Container(
                padding: const EdgeInsets.symmetric(
                  horizontal: DlBitsSpacing.md,
                  vertical: DlBitsSpacing.xs + 2,
                ),
                decoration: BoxDecoration(
                  color: scheme.surface,
                  border: Border(
                    top: BorderSide(color: semantics.subtleBorder, width: 1),
                  ),
                ),
                child: Row(
                  children: [
                    Text(
                      '\u2191\u2193 Navigate',
                      style: DlBitsTextStyles.monoMetricSubtle(scheme.onSurfaceVariant),
                    ),
                    const SizedBox(width: DlBitsSpacing.md),
                    Text(
                      '\u21b5 Run',
                      style: DlBitsTextStyles.monoMetricSubtle(scheme.onSurfaceVariant),
                    ),
                    const Spacer(),
                    Text(
                      '${actions.length} commands',
                      style: DlBitsTextStyles.monoMetricSubtle(scheme.onSurfaceVariant),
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
}

class _PaletteActionTile extends StatelessWidget {
  const _PaletteActionTile({
    required this.action,
    required this.showGroup,
    required this.isSelected,
    required this.onTap,
    required this.onHover,
  });

  final PaletteAction action;
  final bool showGroup;
  final bool isSelected;
  final VoidCallback onTap;
  final ValueChanged<bool> onHover;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (showGroup)
          Padding(
            padding: const EdgeInsets.fromLTRB(
              DlBitsSpacing.md,
              DlBitsSpacing.sm,
              DlBitsSpacing.md,
              DlBitsSpacing.xs,
            ),
            child: Text(
              action.group.toUpperCase(),
              style: DlBitsTextStyles.inspectorStatLabel(
                text.labelSmall,
                scheme.onSurfaceVariant,
              ),
            ),
          ),
        InkWell(
          onTap: onTap,
          onHover: onHover,
          child: Container(
            padding: const EdgeInsets.symmetric(
              horizontal: DlBitsSpacing.md,
              vertical: DlBitsSpacing.sm,
            ),
            decoration: BoxDecoration(
              color: isSelected
                  ? scheme.primaryContainer.withValues(alpha: 0.45)
                  : Colors.transparent,
              border: Border(
                left: BorderSide(
                  color: isSelected ? scheme.primary : Colors.transparent,
                  width: 2,
                ),
              ),
            ),
            child: Row(
              children: [
                Icon(
                  action.icon,
                  size: DlBitsIconSizes.md,
                  color: isSelected ? scheme.primary : scheme.onSurfaceVariant,
                ),
                const SizedBox(width: DlBitsSpacing.sm + 2),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(
                        action.label,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: text.bodyMedium?.copyWith(
                          color: scheme.onSurface,
                          fontWeight: isSelected ? FontWeight.w600 : FontWeight.w500,
                        ),
                      ),
                      if (action.subtitle.isNotEmpty)
                        Text(
                          action.subtitle,
                          maxLines: 1,
                          overflow: TextOverflow.ellipsis,
                          style: DlBitsTextStyles.subtitleCompact(
                            text.bodySmall,
                            scheme.onSurfaceVariant,
                          ),
                        ),
                    ],
                  ),
                ),
                if (action.shortcut.isNotEmpty) ...[
                  const SizedBox(width: DlBitsSpacing.sm),
                  Container(
                    padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                    decoration: BoxDecoration(
                      color: scheme.surfaceContainerHigh,
                      borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                      border: Border.all(color: semantics.subtleBorder, width: 1),
                    ),
                    child: Text(
                      action.shortcut,
                      style: DlBitsTextStyles.monoKeyCap(scheme.onSurfaceVariant),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ],
    );
  }
}
