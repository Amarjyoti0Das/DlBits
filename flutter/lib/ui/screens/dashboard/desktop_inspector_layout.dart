import 'package:flutter/material.dart';

import '../../../api/models_download.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/downloads/inspector_pane.dart';

class DesktopDownloadsBody extends StatelessWidget {
  const DesktopDownloadsBody({
    super.key,
    required this.controller,
    required this.selected,
    required this.showInspector,
    required this.canDockInspector,
    required this.inspectorWidth,
    required this.listColumn,
    required this.onDismissOverlay,
    this.onResizeInspector,
    this.inspectorInitialTab = 0,
    this.inspectorTabRequestId = 0,
  });

  final DlBitsController controller;
  final DownloadItem? selected;
  final bool showInspector;
  final bool canDockInspector;
  final double inspectorWidth;
  final Widget listColumn;
  final VoidCallback onDismissOverlay;
  final ValueChanged<double>? onResizeInspector;
  final int inspectorInitialTab;
  final int inspectorTabRequestId;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final showPanel = showInspector && selected != null;

    final inspectorContent = SizedBox(
      width: inspectorWidth,
      child: ColoredBox(
        color: scheme.surfaceContainerLow,
        child: AnimatedStateSwitch(
          duration: DlBitsMotion.fast,
          alignment: Alignment.topCenter,
          child: selected != null
              ? InspectorPane(
                  key: ValueKey<String>(selected!.id),
                  controller: controller,
                  item: selected!,
                  initialTab: inspectorInitialTab,
                  tabRequestId: inspectorTabRequestId,
                )
              : const SizedBox.shrink(),
        ),
      ),
    );

    final reducedMotion = MediaQuery.maybeDisableAnimationsOf(context) ?? false;
    final slideDuration = reducedMotion ? Duration.zero : DlBitsMotion.normal;

    return Stack(
      children: [
        listColumn,
        if (showPanel)
          Positioned.fill(
            child: GestureDetector(
              onTap: onDismissOverlay,
              child: ColoredBox(
                color: scheme.scrim.withValues(alpha: canDockInspector ? 0.14 : 0.24),
              ),
            ),
          ),
        Positioned(
          top: 0,
          bottom: 0,
          right: 0,
          child: Offstage(
            offstage: !showPanel,
            child: IgnorePointer(
              ignoring: !showPanel,
              child: AnimatedSlide(
                offset: showPanel ? Offset.zero : const Offset(1.0, 0.0),
                duration: slideDuration,
                curve: DlBitsMotion.easeOut,
                child: DecoratedBox(
                  decoration: BoxDecoration(
                    color: scheme.surfaceContainerLow,
                    border: Border(
                      left: BorderSide(
                        color: semantics.subtleBorder,
                        width: 1,
                      ),
                    ),
                  ),
                  child: Row(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      if (canDockInspector && onResizeInspector != null)
                        MouseRegion(
                          cursor: SystemMouseCursors.resizeColumn,
                          child: GestureDetector(
                            behavior: HitTestBehavior.translucent,
                            onHorizontalDragUpdate: (details) => onResizeInspector!(
                              (inspectorWidth - details.delta.dx).clamp(
                                DlBitsBreakpoints.inspectorMinWidth,
                                DlBitsBreakpoints.inspectorMaxWidth,
                              ),
                            ),
                            child: const SizedBox(width: 5),
                          ),
                        ),
                      inspectorContent,
                    ],
                  ),
                ),
              ),
            ),
          ),
        ),
      ],
    );
  }
}
