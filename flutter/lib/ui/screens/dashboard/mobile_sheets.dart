import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../core/protocol_gen.dart';
import '../../../core/protocol.dart';
import '../../../state/android_runtime.dart';
import '../../../state/controller.dart';
import '../../../state/download_list_filter.dart';
import '../../../theme/theme.dart';
import '../../dialogs/common/clear_downloads_dialog.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/status/engine_status_sheet.dart';

void showMobileMoreOptionsSheet(
  BuildContext context,
  DlBitsController controller,
  GlobalStats stats, {
  required VoidCallback onYtDlpUpdated,
}) {
  final scheme = Theme.of(context).colorScheme;
  final text = Theme.of(context).textTheme;
  showModalBottomSheet<void>(
    context: context,
    showDragHandle: true,
    builder: (sheetCtx) {
      return ListenableBuilder(
        listenable: controller,
        builder: (builderCtx, child) {
          final currentStats = controller.snapshot?.stats ?? stats;
          final health = controller.snapshot?.health;
          final ytDlpAvailable = health?.ytDlpAvailable ?? false;
          final canRetry = currentStats.failedCount > 0;
          final canClearCompleted = currentStats.completedCount > 0;
          final canClearAll = controller.snapshot?.downloads.isNotEmpty ?? false;

          Widget countBadge(int count, Color color) {
            return Container(
              constraints: const BoxConstraints(minWidth: 28),
              alignment: Alignment.center,
              padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
              decoration: BoxDecoration(
                color: color.withValues(alpha: 0.14),
                borderRadius: BorderRadius.circular(DlBitsRadii.pill),
              ),
              child: Text(
                '$count',
                style: text.labelSmall?.copyWith(
                  color: color,
                  fontFeatures: const [FontFeature.tabularFigures()],
                ),
              ),
            );
          }

          Widget sectionLabel(String label) {
            return Padding(
              padding: const EdgeInsets.fromLTRB(16, 8, 16, 4),
              child: Text(
                label,
                style: text.labelSmall?.copyWith(
                  color: scheme.onSurfaceVariant,
                  fontWeight: FontWeight.w600,
                  letterSpacing: 0.4,
                ),
              ),
            );
          }

          final itemShape = RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          );

          return SafeArea(
            child: SingleChildScrollView(
              padding: const EdgeInsets.fromLTRB(12, 0, 12, 16),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  Padding(
                    padding: const EdgeInsets.fromLTRB(
                      DlBitsSpacing.lg,
                      DlBitsSpacing.sm,
                      DlBitsSpacing.sm,
                      DlBitsSpacing.xs,
                    ),
                    child: Row(
                      children: [
                        Text(
                          'Sort',
                          style: text.labelSmall?.copyWith(
                            color: scheme.onSurfaceVariant,
                            fontWeight: FontWeight.w600,
                            letterSpacing: 0.4,
                          ),
                        ),
                        const Spacer(),
                        TextButton.icon(
                          style: TextButton.styleFrom(
                            visualDensity: VisualDensity.compact,
                            padding: const EdgeInsets.symmetric(
                              horizontal: DlBitsSpacing.sm,
                              vertical: DlBitsSpacing.xs,
                            ),
                            tapTargetSize: MaterialTapTargetSize.shrinkWrap,
                          ),
                          onPressed: () {
                            if (controller.hapticFeedback) {
                              HapticFeedback.selectionClick();
                            }
                            controller.toggleSortDirection();
                          },
                          icon: Icon(
                            controller.sortDescending
                                ? Icons.arrow_downward_rounded
                                : Icons.arrow_upward_rounded,
                            size: DlBitsIconSizes.sm,
                          ),
                          label: Text(
                            controller.sortDescending ? 'Desc' : 'Asc',
                          ),
                        ),
                      ],
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.fromLTRB(
                      DlBitsSpacing.md,
                      DlBitsSpacing.xxs,
                      DlBitsSpacing.md,
                      DlBitsSpacing.sm,
                    ),
                    child: _MobileSortGrid(
                      selected: controller.sortField,
                      onSelected: (field) {
                        if (controller.hapticFeedback) {
                          HapticFeedback.selectionClick();
                        }
                        Navigator.of(sheetCtx).pop();
                        controller.setSortField(field);
                      },
                    ),
                  ),
                  Divider(height: 16, color: DlBitsSemanticColors.of(sheetCtx).subtleBorder),
                  sectionLabel('Queue'),
                  ListTile(
                    shape: itemShape,
                    enabled: canRetry,
                    leading: const Icon(Icons.replay_rounded),
                    title: const Text(
                      DlBitsLabels.retryFailed,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                    trailing: canRetry ? countBadge(currentStats.failedCount, scheme.primary) : null,
                    onTap: canRetry
                        ? () async {
                            Navigator.of(sheetCtx).pop();
                            await controller.retryAll();
                          }
                        : null,
                  ),
                  ListTile(
                    shape: itemShape,
                    enabled: canClearCompleted,
                    leading: const Icon(Icons.done_all_rounded),
                    title: const Text(
                      'Clear completed',
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                    trailing: canClearCompleted
                        ? countBadge(currentStats.completedCount, scheme.onSurfaceVariant)
                        : null,
                    onTap: canClearCompleted
                        ? () {
                            Navigator.of(sheetCtx).pop();
                            confirmClearDownloads(
                              context,
                              controller,
                              scope: DlBitsProtocol.clearScopeCompleted,
                            );
                          }
                        : null,
                  ),
                  ListTile(
                    shape: itemShape,
                    enabled: currentStats.failedCount > 0,
                    leading: const Icon(Icons.error_outline_rounded),
                    title: const Text(
                      'Clear failed',
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                    ),
                    trailing: currentStats.failedCount > 0
                        ? countBadge(currentStats.failedCount, scheme.error)
                        : null,
                    onTap: currentStats.failedCount > 0
                        ? () {
                            Navigator.of(sheetCtx).pop();
                            confirmClearDownloads(
                              context,
                              controller,
                              scope: DlBitsProtocol.clearScopeFailed,
                            );
                          }
                        : null,
                  ),
                  ListTile(
                    shape: itemShape,
                    enabled: canClearAll,
                    leading: Icon(
                      Icons.delete_sweep_outlined,
                      color: canClearAll ? scheme.error : null,
                    ),
                    title: Text(
                      'Clear all',
                      maxLines: 1,
                      softWrap: false,
                      overflow: TextOverflow.ellipsis,
                      style: canClearAll ? TextStyle(color: scheme.error) : null,
                    ),
                    onTap: canClearAll
                        ? () {
                            Navigator.of(sheetCtx).pop();
                            confirmClearDownloads(context, controller);
                          }
                        : null,
                  ),
                  Divider(height: 16, color: DlBitsSemanticColors.of(sheetCtx).subtleBorder),
                  sectionLabel('Daemon & tools'),
                  if (health != null)
                    ListTile(
                      shape: itemShape,
                      leading: const Icon(Icons.memory_rounded),
                      title: const Text(
                        'Engines',
                        maxLines: 1,
                        softWrap: false,
                        overflow: TextOverflow.ellipsis,
                      ),
                      onTap: () {
                        Navigator.of(sheetCtx).pop();
                        showEngineStatusSheet(context, health, controller: controller);
                      },
                    ),
                  ListTile(
                    shape: itemShape,
                    leading: const Icon(Icons.refresh_rounded),
                    title: const Text(
                      'Reconnect',
                      maxLines: 1,
                      softWrap: false,
                      overflow: TextOverflow.ellipsis,
                    ),
                    onTap: () async {
                      Navigator.of(sheetCtx).pop();
                      if (controller.hapticFeedback) {
                        HapticFeedback.selectionClick();
                      }
                      await controller.reconnect();
                    },
                  ),
                  if (Platform.isAndroid && ytDlpAvailable)
                    ListTile(
                      shape: itemShape,
                      enabled: !controller.ytDlpUpdating,
                      leading: controller.ytDlpUpdating
                          ? const SizedBox(
                              width: 18,
                              height: 18,
                              child: CircularProgressIndicator(strokeWidth: 2),
                            )
                          : const Icon(Icons.system_update_outlined),
                      title: Text(
                        controller.ytDlpUpdating
                            ? 'Updating yt-dlp...'
                            : DlBitsLabels.updateYtDlp,
                        maxLines: 1,
                        softWrap: false,
                        overflow: TextOverflow.ellipsis,
                      ),
                      onTap: controller.ytDlpUpdating
                          ? null
                          : () async {
                              Navigator.of(sheetCtx).pop();
                              final msg = await controller.updateYtDlp();
                              if (context.mounted) {
                                showAppToast(context, msg);
                              }
                              final lower = msg.toLowerCase();
                              if (lower.contains('updated') ||
                                  lower.contains('up to date')) {
                                onYtDlpUpdated();
                              }
                            },
                    ),
                  if (Platform.isAndroid) ...[
                    Divider(height: 16, color: DlBitsSemanticColors.of(sheetCtx).subtleBorder),
                    ListTile(
                      shape: itemShape,
                      leading: Icon(Icons.power_settings_new_rounded, color: scheme.error),
                      title: Text(
                        'Quit ${DlBitsAppIdentity.appName}',
                        style: TextStyle(color: scheme.error),
                      ),
                      onTap: () {
                        Navigator.of(sheetCtx).pop();
                        AndroidRuntime.quitApp();
                      },
                    ),
                  ],
                ],
              ),
            ),
          );
        },
      );
    },
  );
}

class _MobileSortGrid extends StatelessWidget {
  const _MobileSortGrid({
    required this.selected,
    required this.onSelected,
  });

  final DownloadSortField selected;
  final ValueChanged<DownloadSortField> onSelected;

  IconData _iconFor(DownloadSortField field) => switch (field) {
        DownloadSortField.added => Icons.schedule_rounded,
        DownloadSortField.title => Icons.sort_by_alpha_rounded,
        DownloadSortField.progress => Icons.trending_up_rounded,
        DownloadSortField.speed => Icons.speed_rounded,
        DownloadSortField.size => Icons.data_usage_rounded,
      };

  Widget _tile(BuildContext context, DownloadSortField field) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final isSelected = selected == field;
    final fg = isSelected ? scheme.primary : scheme.onSurface;
    return Material(
      color: isSelected
          ? scheme.primaryContainer.withValues(alpha: 0.65)
          : scheme.surfaceContainer,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
        side: BorderSide(
          color: isSelected
              ? scheme.primary.withValues(alpha: 0.45)
              : semantics.subtleBorder,
          width: 1,
        ),
      ),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () => onSelected(field),
        child: Padding(
          padding: const EdgeInsets.symmetric(
            horizontal: DlBitsSpacing.sm,
            vertical: DlBitsSpacing.sm + DlBitsSpacing.xxs,
          ),
          child: Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(_iconFor(field), size: DlBitsIconSizes.sm, color: fg),
              const SizedBox(width: DlBitsSpacing.xs + DlBitsSpacing.xxs),
              Flexible(
                child: Text(
                  field.label,
                  maxLines: 1,
                  softWrap: false,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.labelMedium?.copyWith(
                        color: fg,
                        fontWeight: isSelected ? FontWeight.w700 : FontWeight.w500,
                      ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _buildRow(BuildContext context, List<DownloadSortField> fields, double gap) {
    return Row(
      children: [
        for (var i = 0; i < fields.length; i++) ...[
          if (i > 0) SizedBox(width: gap),
          Expanded(child: _tile(context, fields[i])),
        ],
      ],
    );
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    const gap = DlBitsSpacing.xs + DlBitsSpacing.xxs;
    final values = DownloadSortField.values;
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(DlBitsSpacing.sm),
      decoration: BoxDecoration(
        color: scheme.surfaceContainerLow,
        borderRadius: BorderRadius.circular(DlBitsRadii.panel),
        border: Border.all(color: semantics.subtleBorder, width: 1),
      ),
      child: LayoutBuilder(
        builder: (context, constraints) {
          if (constraints.maxWidth >= 420) {
            return _buildRow(context, values, gap);
          }
          final firstRow = values.take(3).toList(growable: false);
          final secondRow = values.skip(3).toList(growable: false);
          return Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              _buildRow(context, firstRow, gap),
              if (secondRow.isNotEmpty) ...[
                const SizedBox(height: gap),
                _buildRow(context, secondRow, gap),
              ],
            ],
          );
        },
      ),
    );
  }
}
