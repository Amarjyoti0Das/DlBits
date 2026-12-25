part of 'mobile_view.dart';

extension _MobileSheetsExt on _MobileViewState {
  void _openMoreOptions(BuildContext context, DlBitsController controller, GlobalStats stats) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    showModalBottomSheet<void>(
      context: context,
      showDragHandle: true,
      builder: (sheetCtx) {
        return ListenableBuilder(
          listenable: controller,
          builder: (context, _) {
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
                    sectionLabel('Queue'),
                    ListTile(
                      shape: itemShape,
                      enabled: canRetry,
                      leading: const Icon(Icons.replay_rounded),
                      title: const Text('Retry failed'),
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
                      title: const Text('Clear completed'),
                      trailing: canClearCompleted
                          ? countBadge(currentStats.completedCount, scheme.onSurfaceVariant)
                          : null,
                      onTap: canClearCompleted
                          ? () {
                              Navigator.of(sheetCtx).pop();
                              confirmClearDownloads(this.context, controller, scope: 'completed');
                            }
                          : null,
                    ),
                    ListTile(
                      shape: itemShape,
                      enabled: currentStats.failedCount > 0,
                      leading: const Icon(Icons.error_outline_rounded),
                      title: const Text('Clear failed'),
                      trailing: currentStats.failedCount > 0
                          ? countBadge(currentStats.failedCount, scheme.error)
                          : null,
                      onTap: currentStats.failedCount > 0
                          ? () {
                              Navigator.of(sheetCtx).pop();
                              confirmClearDownloads(this.context, controller, scope: 'failed');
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
                        style: canClearAll ? TextStyle(color: scheme.error) : null,
                      ),
                      onTap: canClearAll
                          ? () {
                              Navigator.of(sheetCtx).pop();
                              confirmClearDownloads(this.context, controller);
                            }
                          : null,
                    ),
                    Divider(height: 16, color: DlBitsSemanticColors.of(context).subtleBorder),
                    sectionLabel('Daemon & tools'),
                    if (health != null)
                      ListTile(
                        shape: itemShape,
                        leading: const Icon(Icons.memory_rounded),
                        title: const Text('Engines'),
                        onTap: () {
                          Navigator.of(sheetCtx).pop();
                          showEngineDetailsSheet(this.context, health, controller: controller);
                        },
                      ),
                    ListTile(
                      shape: itemShape,
                      leading: const Icon(Icons.refresh_rounded),
                      title: const Text('Reconnect'),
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
                        leading: const Icon(Icons.system_update_outlined),
                        title: const Text('Update yt-dlp'),
                        onTap: () async {
                          Navigator.of(sheetCtx).pop();
                          final updated = await promptUpdateYtDlp(this.context, controller);
                          if (updated && mounted) {
                            _applyState(() => _dismissUpdatePrompt = true);
                          }
                        },
                      ),
                    if (Platform.isAndroid) ...[
                      Divider(height: 16, color: DlBitsSemanticColors.of(context).subtleBorder),
                      ListTile(
                        shape: itemShape,
                        leading: Icon(Icons.power_settings_new_rounded, color: scheme.error),
                        title: Text('Quit DlBits', style: TextStyle(color: scheme.error)),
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

  void _openInspector(DownloadItem item) {
    if (widget.controller.hapticFeedback) {
      HapticFeedback.selectionClick();
    }
    widget.controller.select(item.id);
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      showDragHandle: true,
      builder: (sheetContext) {
        return ListenableBuilder(
          listenable: widget.controller,
          builder: (context, _) {
            final current = widget.controller.selectedDownload();
            if (current == null) {
              WidgetsBinding.instance.addPostFrameCallback((_) {
                if (sheetContext.mounted && ModalRoute.of(sheetContext)?.isCurrent == true) {
                  Navigator.of(sheetContext).pop();
                }
              });
              return const SizedBox.shrink();
            }
            return SizedBox(
              height: MediaQuery.of(context).size.height * 0.78,
              child: InspectorPane(controller: widget.controller, item: current),
            );
          },
        );
      },
    );
  }
}
