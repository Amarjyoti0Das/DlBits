import 'package:flutter/material.dart';

import '../../../theme/theme.dart';
import 'motion.dart';

class InlineErrorBanner extends StatelessWidget {
  const InlineErrorBanner({
    super.key,
    required this.message,
    this.margin = EdgeInsets.zero,
    this.padding = const EdgeInsets.symmetric(
      horizontal: DlBitsSpacing.sm,
      vertical: DlBitsSpacing.xs,
    ),
    this.selectable = false,
    this.maxLines,
    this.backgroundAlpha = 1.0,
    this.borderAlpha = 0.0,
    this.iconSize = DlBitsIconSizes.xs,
  });

  final String message;
  final EdgeInsetsGeometry margin;
  final EdgeInsetsGeometry padding;
  final bool selectable;
  final int? maxLines;
  final double backgroundAlpha;
  final double borderAlpha;
  final double iconSize;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final style = text.bodySmall?.copyWith(
      color: scheme.onErrorContainer,
      fontWeight: FontWeight.w600,
    );
    return AnimatedReveal(
      visible: message.isNotEmpty,
      duration: DlBitsMotion.fast,
      child: Container(
        width: double.infinity,
        margin: margin,
        padding: padding,
        decoration: BoxDecoration(
          color: backgroundAlpha < 1.0
              ? scheme.errorContainer.withValues(alpha: backgroundAlpha)
              : scheme.errorContainer,
          borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          border: borderAlpha > 0.0
              ? Border.all(color: scheme.error.withValues(alpha: borderAlpha))
              : null,
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Padding(
              padding: const EdgeInsets.only(top: 1),
              child: Icon(
                Icons.error_outline_rounded,
                size: iconSize,
                color: scheme.onErrorContainer,
              ),
            ),
            const SizedBox(width: DlBitsSpacing.sm),
            Expanded(
              child: selectable
                  ? SelectableText(message, style: style)
                  : Text(
                      message,
                      maxLines: maxLines,
                      overflow: maxLines != null ? TextOverflow.ellipsis : null,
                      style: style,
                    ),
            ),
          ],
        ),
      ),
    );
  }
}
