import 'package:flutter/material.dart';

import '../../../theme/theme.dart';
import 'motion.dart';

class InlineOptionSelector<T> extends StatefulWidget {
  const InlineOptionSelector({
    super.key,
    required this.value,
    required this.options,
    required this.onChanged,
    this.enabled = true,
    this.placeholder = '',
    this.maxListHeight = 240,
  });

  final T value;
  final List<(T, String)> options;
  final ValueChanged<T> onChanged;
  final bool enabled;
  final String placeholder;
  final double maxListHeight;

  @override
  State<InlineOptionSelector<T>> createState() => InlineOptionSelectorState<T>();
}

class InlineOptionSelectorState<T> extends State<InlineOptionSelector<T>> {
  bool _expanded = false;

  @override
  void didUpdateWidget(covariant InlineOptionSelector<T> oldWidget) {
    super.didUpdateWidget(oldWidget);
    if ((!widget.enabled || widget.options.isEmpty) && _expanded) {
      _expanded = false;
    }
  }

  String _currentLabel() {
    if (widget.options.isEmpty) {
      return widget.placeholder;
    }
    for (final (optionValue, label) in widget.options) {
      if (optionValue == widget.value) {
        return label;
      }
    }
    return widget.placeholder.isNotEmpty ? widget.placeholder : widget.options.first.$2;
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    final duration = DlBitsMotion.resolve(context, DlBitsMotion.fast);
    final interactive = widget.enabled && widget.options.isNotEmpty;
    final expanded = interactive && _expanded;

    final radius = BorderRadius.circular(DlBitsRadii.panel);
    return Material(
      color: interactive
          ? scheme.surfaceContainerHighest.withValues(alpha: 0.65)
          : scheme.surfaceContainerHighest.withValues(alpha: 0.35),
      shape: RoundedRectangleBorder(
        borderRadius: radius,
        side: BorderSide(
          color: expanded ? scheme.primary.withValues(alpha: 0.6) : semantics.subtleBorder,
          width: expanded ? 1.4 : 1,
        ),
      ),
      clipBehavior: Clip.antiAlias,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          InkWell(
            borderRadius: expanded
                ? const BorderRadius.vertical(top: Radius.circular(DlBitsRadii.panel))
                : radius,
            onTap: interactive ? () => setState(() => _expanded = !_expanded) : null,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 13),
              child: Row(
                children: [
                  Expanded(
                    child: Text(
                      _currentLabel(),
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: text.bodyMedium?.copyWith(
                        color: interactive
                            ? scheme.onSurface
                            : scheme.onSurfaceVariant.withValues(alpha: 0.65),
                        fontWeight: FontWeight.w600,
                      ),
                    ),
                  ),
                  AnimatedRotation(
                    turns: expanded ? 0.5 : 0.0,
                    duration: duration,
                    curve: DlBitsMotion.easeOut,
                    child: Icon(
                      Icons.keyboard_arrow_down_rounded,
                      size: 22,
                      color: interactive
                          ? scheme.onSurfaceVariant
                          : scheme.onSurfaceVariant.withValues(alpha: 0.4),
                    ),
                  ),
                ],
              ),
            ),
          ),
          AnimatedSize(
            duration: duration,
            curve: DlBitsMotion.standard,
            alignment: Alignment.topCenter,
            child: expanded
                ? Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      Divider(height: 1, color: semantics.subtleBorder),
                      ConstrainedBox(
                        constraints: BoxConstraints(maxHeight: widget.maxListHeight),
                        child: SingleChildScrollView(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              for (final (optionValue, label) in widget.options)
                                InkWell(
                                  onTap: () {
                                    setState(() => _expanded = false);
                                    widget.onChanged(optionValue);
                                  },
                                  child: Container(
                                    padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 11),
                                    color: optionValue == widget.value
                                        ? scheme.primaryContainer.withValues(alpha: 0.55)
                                        : Colors.transparent,
                                    child: Row(
                                      children: [
                                        Expanded(
                                          child: Text(
                                            label,
                                            maxLines: 1,
                                            overflow: TextOverflow.ellipsis,
                                            style: text.bodyMedium?.copyWith(
                                              color: optionValue == widget.value
                                                  ? scheme.primary
                                                  : scheme.onSurface,
                                              fontWeight: optionValue == widget.value
                                                  ? FontWeight.w700
                                                  : FontWeight.w500,
                                            ),
                                          ),
                                        ),
                                        if (optionValue == widget.value)
                                          Icon(Icons.check_rounded, size: 18, color: scheme.primary),
                                      ],
                                    ),
                                  ),
                                ),
                            ],
                          ),
                        ),
                      ),
                    ],
                  )
                : const SizedBox.shrink(),
          ),
        ],
      ),
    );
  }
}
