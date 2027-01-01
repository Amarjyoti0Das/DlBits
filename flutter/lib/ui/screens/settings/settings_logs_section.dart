import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../core/format.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';
import 'settings_widgets.dart';

class SettingsLogsSection extends StatefulWidget {
  const SettingsLogsSection({
    super.key,
    required this.controller,
  });

  final DlBitsController controller;

  @override
  State<SettingsLogsSection> createState() => _SettingsLogsSectionState();
}

class _SettingsLogsSectionState extends State<SettingsLogsSection> {
  final TextEditingController _search = TextEditingController();
  String _query = '';

  @override
  void dispose() {
    _search.dispose();
    super.dispose();
  }

  String _formatTimestamp(DateTime ts) {
    final h = ts.hour.toString().padLeft(2, '0');
    final m = ts.minute.toString().padLeft(2, '0');
    final s = ts.second.toString().padLeft(2, '0');
    return '$h:$m:$s';
  }

  String _formatLine(GlobalLogEntry entry) {
    final id = shortId(entry.jobId);
    final stamp = _formatTimestamp(entry.timestamp);
    return '$stamp [$id] ${entry.message}';
  }

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final subtle = DlBitsSemanticColors.of(context).subtleBorder;

    return ListenableBuilder(
      listenable: widget.controller,
      builder: (context, _) {
        final all = widget.controller.globalLogs;
        final needle = _query.trim().toLowerCase();
        final filtered = needle.isEmpty
            ? all
            : all
                .where(
                  (entry) =>
                      entry.message.toLowerCase().contains(needle) ||
                      entry.jobTitle.toLowerCase().contains(needle) ||
                      entry.jobId.toLowerCase().contains(needle),
                )
                .toList();

        return SettingsCard(
          children: [
            Row(
              children: [
                Text(DlBitsLabels.logs, style: text.titleSmall),
                const SizedBox(width: DlBitsSpacing.sm),
                Text(
                  needle.isEmpty
                      ? '${all.length}'
                      : '${filtered.length}/${all.length}',
                  style: text.labelMedium?.copyWith(
                    color: scheme.onSurfaceVariant,
                    fontFeatures: const [FontFeature.tabularFigures()],
                  ),
                ),
                const Spacer(),
                TextButton.icon(
                  onPressed: filtered.isEmpty
                      ? null
                      : () async {
                          final joined = filtered.map(_formatLine).join('\n');
                          await Clipboard.setData(ClipboardData(text: joined));
                          if (!context.mounted) {
                            return;
                          }
                          showAppToast(context, 'Logs copied');
                        },
                  icon: const Icon(Icons.content_copy_rounded, size: DlBitsIconSizes.xs),
                  label: const Text('Copy'),
                ),
                TextButton.icon(
                  onPressed: all.isEmpty
                      ? null
                      : () {
                          widget.controller.clearGlobalLogs();
                          showAppToast(context, 'Logs cleared');
                        },
                  icon: const Icon(Icons.delete_outline_rounded, size: DlBitsIconSizes.xs),
                  label: const Text('Clear'),
                ),
              ],
            ),
            const SizedBox(height: DlBitsSpacing.sm),
            TextField(
              controller: _search,
              onChanged: (value) => setState(() => _query = value),
              decoration: InputDecoration(
                isDense: true,
                hintText: 'Filter logs by message, title, or ID',
                prefixIcon: const Icon(Icons.search_rounded, size: DlBitsIconSizes.sm),
                suffixIcon: _query.isEmpty
                    ? null
                    : IconButton(
                        tooltip: 'Clear filter',
                        icon: const Icon(Icons.close_rounded, size: DlBitsIconSizes.xs),
                        onPressed: () {
                          _search.clear();
                          setState(() => _query = '');
                        },
                      ),
              ),
            ),
            const SizedBox(height: DlBitsSpacing.md),
            Container(
              constraints: const BoxConstraints(minHeight: 220, maxHeight: 460),
              decoration: BoxDecoration(
                color: scheme.surfaceContainerLowest,
                borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                border: Border.all(color: subtle),
              ),
              child: filtered.isEmpty
                  ? Center(
                      child: Padding(
                        padding: const EdgeInsets.all(DlBitsSpacing.lg),
                        child: Text(
                          all.isEmpty ? 'No logs recorded yet.' : 'No matching log entries.',
                          style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                        ),
                      ),
                    )
                  : ListView.builder(
                      padding: const EdgeInsets.all(DlBitsSpacing.sm),
                      itemCount: filtered.length,
                      reverse: true,
                      itemBuilder: (context, index) {
                        final entry = filtered[filtered.length - 1 - index];
                        return Padding(
                          padding: const EdgeInsets.symmetric(vertical: 2),
                          child: SelectableText(
                            _formatLine(entry),
                            style: text.bodySmall?.copyWith(
                              color: scheme.onSurface,
                              fontFamily: 'monospace',
                              fontFamilyFallback: DlBitsTextStyles.monoFallback,
                              fontFeatures: const [FontFeature.tabularFigures()],
                            ),
                          ),
                        );
                      },
                    ),
            ),
          ],
        );
      },
    );
  }
}
