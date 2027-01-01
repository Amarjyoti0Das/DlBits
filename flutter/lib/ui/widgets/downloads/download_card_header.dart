import 'package:flutter/material.dart';

import '../../../api/models_download.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../common/motion.dart';
import '../status/badges.dart';
import 'download_card_actions.dart';
import 'subfile_indicator.dart';

class DownloadCardHeader extends StatelessWidget {
  const DownloadCardHeader({
    super.key,
    required this.item,
    required this.controller,
    required this.accent,
    required this.dense,
    this.onTapSubfiles,
  });

  final DownloadItem item;
  final DlBitsController? controller;
  final Color accent;
  final bool dense;
  final VoidCallback? onTapSubfiles;

  @override
  Widget build(BuildContext context) {
    final text = Theme.of(context).textTheme;
    final iconBoxSize = dense ? 36.0 : 38.0;
    final primaryAction = buildDownloadCardPrimaryAction(controller, item);
    final extraMeta = <String>[
      if (item.format.isNotEmpty) item.format,
      if (item.playlistCount > 0) '${item.playlistIndex}/${item.playlistCount}',
      if (item.seeders > 0 || item.peers > 0)
        '${item.seeders}S \u00b7 ${item.peers}P'
      else if (item.isActive && item.connections > 0)
        '${item.connections} conn',
    ];

    return Row(
      crossAxisAlignment: CrossAxisAlignment.center,
      children: [
        AnimatedContainer(
          duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
          curve: DlBitsMotion.easeOut,
          width: iconBoxSize,
          height: iconBoxSize,
          decoration: BoxDecoration(
            color: accent.withValues(alpha: 0.14),
            borderRadius: BorderRadius.circular(dense ? DlBitsRadii.tile : DlBitsRadii.badge),
            border: Border.all(
              color: accent.withValues(alpha: 0.25),
              width: 1,
            ),
          ),
          child: AnimatedStateSwitch(
            duration: DlBitsMotion.fast,
            child: Icon(
              statusIcon(item.status),
              key: ValueKey<String>(item.status),
              size: dense ? DlBitsIconSizes.lg : DlBitsIconSizes.xl,
              color: accent,
            ),
          ),
        ),
        SizedBox(width: dense ? DlBitsSpacing.sm + DlBitsSpacing.xxs : DlBitsSpacing.md),
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                item.displayTitle,
                maxLines: dense ? 1 : 2,
                overflow: TextOverflow.ellipsis,
                style: text.titleSmall?.copyWith(
                  height: 1.24,
                  fontWeight: FontWeight.w600,
                ),
              ),
              const SizedBox(height: DlBitsSpacing.xs + 1),
              Wrap(
                spacing: DlBitsSpacing.xs + DlBitsSpacing.xxs,
                runSpacing: DlBitsSpacing.xs,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  StatusChip(status: item.status),
                  if (item.engine.isNotEmpty) EngineTag(engine: item.engine),
                  if (item.subfiles.length > 1)
                    SubfileIndicatorPill(
                      subfiles: item.subfiles,
                      onTap: onTapSubfiles,
                    ),
                  for (final meta in extraMeta) MetaTag(text: meta),
                ],
              ),
            ],
          ),
        ),
        if (controller != null) ...[
          const SizedBox(width: DlBitsSpacing.xs),
          SizedBox(
            width: 40,
            height: 40,
            child: Center(
              child: AnimatedStateSwitch(
                duration: DlBitsMotion.fast,
                child: primaryAction != null
                    ? KeyedSubtree(
                        key: ValueKey<String>('action_${item.status}'),
                        child: primaryAction,
                      )
                    : const SizedBox.shrink(key: ValueKey<String>('action_none')),
              ),
            ),
          ),
        ],
      ],
    );
  }
}
