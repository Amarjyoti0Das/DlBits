import 'package:flutter/material.dart';

import '../../../core/protocol_gen.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/dialog_header.dart';

Future<void> showShortcutCheatsheetDialog(BuildContext context) {
  return showDialog<void>(
    context: context,
    builder: (context) => const ShortcutCheatsheetDialog(),
  );
}

class ShortcutCheatsheetDialog extends StatelessWidget {
  const ShortcutCheatsheetDialog({super.key});

  static const _groups = <({String title, List<(String, String)> items})>[
    (
      title: 'Navigation',
      items: [
        ('J / K', 'Move selection down / up'),
        ('G / Shift+G', 'Jump to top / bottom (Home / End)'),
        ('1 - 5 / H / L', 'Switch or cycle queue status tabs'),
        ('/ or Ctrl+F', 'Focus Omnibox search'),
        ('O / Shift+O', 'Cycle sort field / reverse direction'),
        ('F', 'Cycle engine filter (All / aria2c / yt-dlp)'),
      ],
    ),
    (
      title: 'Downloads',
      items: [
        ('N or Ctrl+N', 'Add download'),
        ('Ctrl+V', 'Paste URL from clipboard'),
        ('Space / Ctrl+A', 'Toggle select / select all visible'),
        ('P / C', 'Pause-resume / cancel selected'),
        ('R / Shift+R', 'Retry selected / retry all failed'),
        ('D / Del / Shift+D', 'Delete selected / clear finished'),
        ('Shift+K / Shift+J', 'Move priority up / down'),
      ],
    ),
    (
      title: 'Workspace',
      items: [
        ('I / Ctrl+I', 'Toggle inspector pane'),
        ('[ / Ctrl+B', 'Toggle navigation rail'),
        ('Shift+V', 'Toggle Dense / Pro 2-line rows'),
        ('T', 'Cycle color theme'),
        (', / Ctrl+,', 'Open Settings'),
        ('Ctrl+K', 'Toggle Command Palette'),
        ('Ctrl+R', 'Reconnect / Refresh'),
        ('?', 'Show keyboard shortcuts'),
        ('Esc', 'Clear selection / search / close dialog'),
      ],
    ),
  ];

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;

    return Dialog(
      insetPadding: const EdgeInsets.all(DlBitsSpacing.xl),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: DlBitsBreakpoints.commandPaletteMaxWidth),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(
                DlBitsSpacing.lg,
                DlBitsSpacing.md,
                DlBitsSpacing.sm,
                DlBitsSpacing.sm,
              ),
              child: DlBitsDialogTitle(
                icon: Icons.keyboard_rounded,
                title: DlBitsLabels.shortcuts,
                onClose: () => Navigator.of(context).pop(),
              ),
            ),
            Divider(height: 1, thickness: 1, color: semantics.subtleBorder),
            Flexible(
              child: SingleChildScrollView(
                padding: const EdgeInsets.all(DlBitsSpacing.lg),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    for (var i = 0; i < _groups.length; i++) ...[
                      if (i > 0) const SizedBox(height: DlBitsSpacing.md),
                      Text(
                        _groups[i].title.toUpperCase(),
                        style: DlBitsTextStyles.inspectorStatLabel(
                          text.labelSmall,
                          scheme.onSurfaceVariant,
                        ),
                      ),
                      const SizedBox(height: DlBitsSpacing.xs),
                      for (final (keys, desc) in _groups[i].items)
                        Padding(
                          padding: const EdgeInsets.symmetric(vertical: 4),
                          child: Row(
                            children: [
                              Expanded(
                                child: Text(
                                  desc,
                                  style: text.bodySmall?.copyWith(color: scheme.onSurface),
                                ),
                              ),
                              const SizedBox(width: DlBitsSpacing.md),
                              Container(
                                padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                                decoration: BoxDecoration(
                                  color: scheme.surfaceContainerHigh,
                                  borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                                  border: Border.all(color: semantics.subtleBorder, width: 1),
                                ),
                                child: Text(
                                  keys,
                                  style: DlBitsTextStyles.monoKeyCap(scheme.onSurfaceVariant),
                                ),
                              ),
                            ],
                          ),
                        ),
                    ],
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
