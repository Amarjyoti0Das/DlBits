import 'package:flutter/material.dart';

import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../core/protocol_gen.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/labeled_field.dart';
import '../../widgets/common/option_selector.dart';

class FormatPickerSection extends StatelessWidget {
  const FormatPickerSection({
    super.key,
    required this.probe,
    required this.videoFormatId,
    required this.audioFormatId,
    required this.onVideoChanged,
    required this.onAudioChanged,
    required this.onQuickSelect8k,
  });

  final ProbeResult probe;
  final String videoFormatId;
  final String audioFormatId;
  final ValueChanged<String> onVideoChanged;
  final ValueChanged<String> onAudioChanged;
  final void Function(MediaFormat format, List<MediaFormat> audios) onQuickSelect8k;

  @override
  Widget build(BuildContext context) {
    final videos = probe.formats.where((f) => f.hasVideo).toList();
    final audios = probe.formats.where((f) => f.isAudioOnly).toList();
    final format8k = videos
        .where((f) => f.height >= 4320 || f.width >= 7680)
        .firstOrNull;
    final videoValue = videos.any((f) => f.formatId == videoFormatId) ? videoFormatId : '';
    final audioValue = audios.any((f) => f.formatId == audioFormatId) ? audioFormatId : '';
    final selectedVideo = videos.where((f) => f.formatId == videoValue).firstOrNull;
    final audioNoneLabel = selectedVideo != null && selectedVideo.isCombined
        ? 'Included in video'
        : 'None (video only)';

    final bestVideo = videos.isNotEmpty ? videos.first : null;
    final bestAudio = audios.isNotEmpty ? audios.first : null;

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (bestVideo != null || bestAudio != null || format8k != null) ...[
          Wrap(
            spacing: DlBitsSpacing.sm,
            runSpacing: DlBitsSpacing.xs + DlBitsSpacing.xxs,
            children: [
              if (bestVideo != null)
                ChoiceChip(
                  avatar: const Icon(Icons.movie_outlined, size: DlBitsIconSizes.md),
                  label: const Text('Best Video'),
                  selected: videoValue == bestVideo.formatId,
                  onSelected: (_) {
                    onVideoChanged(bestVideo.formatId);
                    if (!bestVideo.isCombined && bestAudio != null) {
                      onAudioChanged(bestAudio.formatId);
                    }
                  },
                ),
              if (bestAudio != null)
                ChoiceChip(
                  avatar: const Icon(Icons.audiotrack_rounded, size: DlBitsIconSizes.md),
                  label: const Text('Audio Only'),
                  selected: videoValue.isEmpty && audioValue == bestAudio.formatId,
                  onSelected: (_) {
                    onVideoChanged('');
                    onAudioChanged(bestAudio.formatId);
                  },
                ),
              if (format8k != null)
                ChoiceChip(
                  avatar: const Icon(Icons.high_quality_rounded, size: DlBitsIconSizes.md),
                  label: Text(
                    format8k.filesize > 0
                        ? '4320p \u00b7 ${format8k.filesizeApprox ? '~' : ''}${formatBytes(format8k.filesize)}'
                        : '4320p',
                  ),
                  selected: videoValue == format8k.formatId,
                  onSelected: (_) => onQuickSelect8k(format8k, audios),
                ),
            ],
          ),
          const SizedBox(height: DlBitsSpacing.md),
        ],
        if (videos.isNotEmpty) ...[
          LabeledField(
            label: 'Video format',
            child: InlineOptionSelector<String>(
              value: videoValue,
              options: [
                ('', 'None (audio only)'),
                for (final format in videos) (format.formatId, format.label),
              ],
              onChanged: onVideoChanged,
            ),
          ),
          const SizedBox(height: DlBitsSpacing.md),
        ],
        if (audios.isNotEmpty)
          LabeledField(
            label: DlBitsLabels.audioFormat,
            child: InlineOptionSelector<String>(
              value: audioValue,
              options: [
                ('', audioNoneLabel),
                for (final format in audios) (format.formatId, format.label),
              ],
              onChanged: onAudioChanged,
            ),
          ),
        if (videos.isEmpty && audios.isEmpty)
          Text(
            'No downloadable video or audio formats found.',
            style: Theme.of(context).textTheme.bodySmall,
          ),
      ],
    );
  }
}
