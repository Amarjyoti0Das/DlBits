import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../core/protocol_gen.dart';
import '../../../core/source_classifier.dart';
import '../../../theme/theme.dart';
import '../../widgets/status/badges.dart';

class WorkstationOmnibox extends StatelessWidget {
  const WorkstationOmnibox({
    super.key,
    required this.controller,
    required this.focusNode,
    required this.onChanged,
    required this.onClear,
    required this.onSubmit,
    required this.onOpenPalette,
  });

  final TextEditingController controller;
  final FocusNode focusNode;
  final ValueChanged<String> onChanged;
  final VoidCallback onClear;
  final VoidCallback onSubmit;
  final VoidCallback onOpenPalette;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    return ValueListenableBuilder<TextEditingValue>(
      valueListenable: controller,
      builder: (context, value, _) {
        final raw = value.text.trim();
        final detected = raw.isEmpty ? null : classifyInput(raw, EngineName.auto);
        final isBatch = detected != null && detected.state == InputState.batch;
        final isSingleAdd = detected != null && detected.state == InputState.single;
        final isAddable = isBatch || isSingleAdd;
        final batchCount = isBatch ? detected.entryCount : 0;
        final modeLabel = isBatch
            ? 'Batch ($batchCount)'
            : (isSingleAdd ? 'Add URL' : 'Filter');
        return SizedBox(
          height: DlBitsBreakpoints.omniboxHeight,
          child: TextField(
            controller: controller,
            focusNode: focusNode,
            onChanged: onChanged,
            onSubmitted: (_) => onSubmit(),
            textAlignVertical: TextAlignVertical.center,
            style: Theme.of(context).textTheme.bodySmall,
            decoration: InputDecoration(
              isDense: true,
              filled: true,
              fillColor: scheme.surfaceContainerLow,
              hintText: DlBitsLabels.searchHint,
              hintStyle: Theme.of(context).textTheme.bodySmall?.copyWith(
                    color: scheme.onSurfaceVariant,
                  ),
              contentPadding: const EdgeInsets.symmetric(horizontal: DlBitsSpacing.sm),
              prefixIcon: Icon(
                isAddable ? Icons.link_rounded : Icons.search_rounded,
                size: DlBitsIconSizes.md,
                color: isAddable ? scheme.primary : scheme.onSurfaceVariant,
              ),
              prefixIconConstraints: const BoxConstraints(minWidth: 32, minHeight: 32),
              suffixIconConstraints: const BoxConstraints(minHeight: 28),
              suffixIcon: Padding(
                padding: const EdgeInsets.only(right: DlBitsSpacing.xs),
                child: Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    if (raw.isNotEmpty) ...[
                      OmniboxModeBadge(
                        label: modeLabel,
                        isAddMode: isAddable,
                      ),
                      const SizedBox(width: DlBitsSpacing.xs),
                    ],
                    if (isAddable)
                      Padding(
                        padding: const EdgeInsets.only(right: 2),
                        child: TextButton.icon(
                          style: TextButton.styleFrom(
                            visualDensity: VisualDensity.compact,
                            backgroundColor: scheme.primaryContainer,
                            foregroundColor: scheme.onPrimaryContainer,
                            padding: const EdgeInsets.symmetric(
                              horizontal: DlBitsSpacing.sm,
                              vertical: 0,
                            ),
                            minimumSize: const Size(0, 24),
                            shape: RoundedRectangleBorder(
                              borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                            ),
                          ),
                          onPressed: onSubmit,
                          icon: const Icon(Icons.add_rounded, size: DlBitsIconSizes.sm),
                          label: const Text('Add'),
                        ),
                      ),
                    if (raw.isNotEmpty)
                      IconButton(
                        tooltip: 'Clear (Esc)',
                        visualDensity: VisualDensity.compact,
                        padding: EdgeInsets.zero,
                        constraints: const BoxConstraints(minWidth: 24, minHeight: 24),
                        icon: const Icon(Icons.close_rounded, size: DlBitsIconSizes.sm),
                        onPressed: onClear,
                      )
                    else
                      InkWell(
                        borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                        onTap: onOpenPalette,
                        child: Container(
                          padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                          decoration: BoxDecoration(
                            color: scheme.surfaceContainerHigh,
                            borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                            border: Border.all(color: semantics.subtleBorder, width: 1),
                          ),
                          child: Text(
                            'Ctrl+K',
                            style: DlBitsTextStyles.monoKeyCap(scheme.onSurfaceVariant),
                          ),
                        ),
                      ),
                  ],
                ),
              ),
              border: OutlineInputBorder(
                borderRadius: BorderRadius.circular(DlBitsRadii.input),
                borderSide: BorderSide(color: semantics.subtleBorder, width: 1),
              ),
              enabledBorder: OutlineInputBorder(
                borderRadius: BorderRadius.circular(DlBitsRadii.input),
                borderSide: BorderSide(color: semantics.subtleBorder, width: 1),
              ),
              focusedBorder: OutlineInputBorder(
                borderRadius: BorderRadius.circular(DlBitsRadii.input),
                borderSide: BorderSide(color: scheme.primary, width: 1.2),
              ),
            ),
          ),
        );
      },
    );
  }
}
