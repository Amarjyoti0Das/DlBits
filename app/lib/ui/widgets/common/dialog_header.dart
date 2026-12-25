import 'package:flutter/material.dart';

import '../../../theme/theme.dart';
import 'motion.dart';

abstract final class DlBitsDialogMetrics {
  static const EdgeInsets insetPadding = EdgeInsets.symmetric(horizontal: 20, vertical: 24);
  static const EdgeInsets titlePadding = EdgeInsets.fromLTRB(20, 18, 12, 0);
  static const EdgeInsets contentPadding = EdgeInsets.fromLTRB(20, 14, 20, 4);
  static const EdgeInsets actionsPadding = EdgeInsets.fromLTRB(20, 16, 20, 18);
}

class DlBitsDialogTitle extends StatelessWidget {
  const DlBitsDialogTitle({
    super.key,
    required this.icon,
    required this.title,
    this.destructive = false,
    this.onClose,
    this.trailingPadding = 8,
  });

  final IconData icon;
  final String title;
  final bool destructive;
  final VoidCallback? onClose;
  final double trailingPadding;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final scheme = theme.colorScheme;
    final text = theme.textTheme;
    final accent = destructive ? scheme.error : scheme.primary;
    final badgeBg = destructive ? scheme.errorContainer : scheme.primaryContainer;

    return Row(
      children: [
        AnimatedContainer(
          duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
          curve: DlBitsMotion.standard,
          width: 40,
          height: 40,
          decoration: BoxDecoration(
            color: badgeBg,
            borderRadius: BorderRadius.circular(DlBitsRadii.tile),
            border: Border.all(
              color: accent.withValues(alpha: 0.25),
              width: 1,
            ),
          ),
          child: Icon(icon, size: 20, color: accent),
        ),
        const SizedBox(width: 12),
        Expanded(
          child: Text(
            title,
            style: text.titleMedium?.copyWith(fontWeight: FontWeight.w700),
          ),
        ),
        if (onClose != null)
          IconButton(
            tooltip: 'Close',
            visualDensity: VisualDensity.compact,
            icon: const Icon(Icons.close_rounded, size: 20),
            onPressed: onClose,
          )
        else
          SizedBox(width: trailingPadding),
      ],
    );
  }
}

class DlBitsDialogActions extends StatelessWidget {
  const DlBitsDialogActions({
    super.key,
    required this.cancelLabel,
    required this.onCancel,
    required this.confirmLabel,
    required this.onConfirm,
    this.confirmIcon,
    this.destructive = false,
    this.busy = false,
  });

  final String cancelLabel;
  final VoidCallback? onCancel;
  final String confirmLabel;
  final VoidCallback? onConfirm;
  final IconData? confirmIcon;
  final bool destructive;
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final style = destructive
        ? FilledButton.styleFrom(
            backgroundColor: scheme.error,
            foregroundColor: scheme.onError,
          )
        : null;

    Widget confirmButton;
    if (busy) {
      confirmButton = FilledButton.icon(
        style: style,
        onPressed: null,
        icon: const SizedBox(
          width: 14,
          height: 14,
          child: CircularProgressIndicator(strokeWidth: 2),
        ),
        label: Text(confirmLabel),
      );
    } else if (confirmIcon != null) {
      confirmButton = FilledButton.icon(
        style: style,
        onPressed: onConfirm,
        icon: Icon(confirmIcon, size: 18),
        label: Text(confirmLabel),
      );
    } else {
      confirmButton = FilledButton(
        style: style,
        onPressed: onConfirm,
        child: Text(confirmLabel),
      );
    }

    return Row(
      children: [
        Expanded(
          child: OutlinedButton(
            onPressed: onCancel,
            child: Text(cancelLabel),
          ),
        ),
        const SizedBox(width: 10),
        Expanded(child: confirmButton),
      ],
    );
  }
}
