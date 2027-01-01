import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import 'add_download_format_rank.dart';

class ResolvedQuality {
  const ResolvedQuality({
    this.format = '',
    this.resolution = '',
    this.totalBytes = 0,
    this.isApprox = false,
    this.label = '',
  });

  final String format;
  final String resolution;
  final int totalBytes;
  final bool isApprox;
  final String label;
}

int _presetMaxHeight(String preset) {
  switch (preset) {
    case MediaPreset.best:
    case MediaPreset.p2160:
      return MediaPreset.bestMaxHeight;
    case MediaPreset.p1440:
      return 1440;
    case MediaPreset.p1080:
      return 1080;
    case MediaPreset.p720:
      return 720;
    case MediaPreset.p480:
      return 480;
    case MediaPreset.p360:
      return 360;
    case MediaPreset.p240:
      return 240;
    case MediaPreset.p144:
      return 144;
    default:
      return MediaPreset.bestMaxHeight;
  }
}

bool _betterAudioFormat(MediaFormat candidate, MediaFormat current) {
  return compareFormatByYtDlpDefault(candidate, current, isVideo: false) > 0;
}

MediaFormat? _bestAudioFormat(List<MediaFormat> formats) {
  MediaFormat? best;
  for (final f in formats) {
    if (f.hasDrm || !f.isAudioOnly) {
      continue;
    }
    if (best == null || _betterAudioFormat(f, best)) {
      best = f;
    }
  }
  if (best != null) {
    return best;
  }
  for (final f in formats) {
    if (f.hasDrm || !f.hasAudio) {
      continue;
    }
    if (best == null || _betterAudioFormat(f, best)) {
      best = f;
    }
  }
  return best;
}

bool _betterVideoFormat(MediaFormat candidate, MediaFormat current) {
  return compareFormatByYtDlpDefault(candidate, current, isVideo: true) > 0;
}

bool _audioMatchesTarget(String ext, String acodec, String target) {
  final t = target.trim().toLowerCase();
  final e = ext.trim().toLowerCase();
  final a = acodec.trim().toLowerCase();
  if (t.isEmpty) {
    return true;
  }
  if (e == t) {
    return true;
  }
  return a.startsWith(t);
}

String _mergedContainerExt(String videoExt, String audioExt) {
  final v = videoExt.trim().toLowerCase();
  final a = audioExt.trim().toLowerCase();
  if (v.isEmpty && a.isEmpty) {
    return '';
  }
  if (v.isEmpty) {
    return a.toUpperCase();
  }
  if (a.isEmpty) {
    return v.toUpperCase();
  }
  if (v == 'mp4' && (a == 'm4a' || a == 'mp4')) {
    return 'MP4';
  }
  if (v == 'webm' && (a == 'webm' || a == 'opus')) {
    return 'WEBM';
  }
  return 'MKV';
}

String _buildQualityLabel(String resolution, String format) {
  if (resolution.isNotEmpty && format.isNotEmpty) {
    return '$resolution \u00b7 $format';
  }
  if (resolution.isNotEmpty) {
    return resolution;
  }
  return format;
}

ResolvedQuality resolvePresetQuality(
  ProbeResult probe, {
  required String preset,
  String videoFormatId = '',
  String audioFormatId = '',
  String audioFormat = '',
}) {
  final effectivePreset = preset.isEmpty ? MediaPreset.best : preset;
  if (effectivePreset == MediaPreset.audio) {
    final target = audioFormat.trim().isEmpty
        ? AppDefaults.audioFormat
        : audioFormat.trim().toLowerCase();
    final fmtLabel = target.toUpperCase();
    final audio = _bestAudioFormat(probe.formats);
    final size = audio != null && audio.filesize > 0 ? audio.filesize : 0;
    final isApprox = audio != null &&
        size > 0 &&
        (audio.filesizeApprox ||
            !_audioMatchesTarget(audio.ext, audio.acodec, target));
    return ResolvedQuality(
      format: fmtLabel,
      totalBytes: size,
      isApprox: isApprox,
      label: fmtLabel,
    );
  }

  if (effectivePreset == MediaPreset.custom) {
    final rawIds = resolveCustomFormatId(videoFormatId, audioFormatId);
    if (rawIds.isEmpty) {
      return const ResolvedQuality();
    }
    var totalBytes = 0;
    var isApprox = false;
    var parts = 0;
    var allPartsMatched = true;
    var sizeKnown = true;
    var videoExt = '';
    var audioExt = '';
    var res = '';
    var matched = false;
    for (final part in rawIds.split('+')) {
      final id = part.trim();
      if (id.isEmpty) {
        continue;
      }
      parts++;
      var found = false;
      for (final f in probe.formats) {
        if (f.formatId != id) {
          continue;
        }
        found = true;
        matched = true;
        if (f.filesize > 0) {
          totalBytes += f.filesize;
          if (f.filesizeApprox) {
            isApprox = true;
          }
        } else {
          sizeKnown = false;
        }
        if (f.hasVideo) {
          if (videoExt.isEmpty) {
            videoExt = f.ext;
          }
          if (res.isEmpty && f.height > 0) {
            res = '${f.height}p';
          }
        }
        if (f.hasAudio && audioExt.isEmpty) {
          audioExt = f.ext;
        }
        break;
      }
      if (!found) {
        allPartsMatched = false;
      }
    }
    if (!matched || parts == 0) {
      return const ResolvedQuality();
    }
    if (!sizeKnown || !allPartsMatched) {
      totalBytes = 0;
      isApprox = false;
    }
    final outFmt = _mergedContainerExt(videoExt, audioExt);
    return ResolvedQuality(
      format: outFmt,
      resolution: res,
      totalBytes: totalBytes,
      isApprox: isApprox,
      label: _buildQualityLabel(res, outFmt),
    );
  }

  final maxH = _presetMaxHeight(effectivePreset);
  MediaFormat? video;
  MediaFormat? fallback;
  for (final f in probe.formats) {
    if (f.hasDrm || !f.hasVideo) {
      continue;
    }
    if (fallback == null || _betterVideoFormat(f, fallback)) {
      fallback = f;
    }
    if (f.height > 0 && f.height <= maxH) {
      if (video == null || _betterVideoFormat(f, video)) {
        video = f;
      }
    }
  }
  video ??= fallback;
  if (video == null) {
    final audio = _bestAudioFormat(probe.formats);
    if (audio != null) {
      final outFmt = audio.ext.trim().toUpperCase();
      return ResolvedQuality(
        format: outFmt,
        totalBytes: audio.filesize > 0 ? audio.filesize : 0,
        isApprox: audio.filesize > 0 && audio.filesizeApprox,
        label: outFmt,
      );
    }
    return const ResolvedQuality();
  }

  var totalBytes = video.filesize > 0 ? video.filesize : 0;
  var isApprox = video.filesize > 0 && video.filesizeApprox;
  var audioExt = '';
  if (video.hasAudio) {
    audioExt = video.ext;
  } else {
    final audio = _bestAudioFormat(probe.formats);
    if (audio != null) {
      audioExt = audio.ext;
      if (video.filesize <= 0 || audio.filesize <= 0) {
        totalBytes = 0;
        isApprox = false;
      } else {
        totalBytes += audio.filesize;
        if (audio.filesizeApprox) {
          isApprox = true;
        }
      }
    }
    if (video.filesize <= 0) {
      totalBytes = 0;
      isApprox = false;
    }
  }
  final res = video.height > 0 ? '${video.height}p' : '';
  final outFmt = _mergedContainerExt(video.ext, audioExt);
  return ResolvedQuality(
    format: outFmt,
    resolution: res,
    totalBytes: totalBytes,
    isApprox: isApprox,
    label: _buildQualityLabel(res, outFmt),
  );
}

String formatQualityOptionLabel(
  String preset,
  ProbeResult? probe, {
  required String bestLabel,
  String audioFormat = '',
}) {
  final base = switch (preset) {
    MediaPreset.best => bestLabel,
    MediaPreset.audio => 'Audio',
    MediaPreset.custom => 'Custom',
    _ => preset,
  };
  if (probe == null || preset == MediaPreset.custom) {
    return base;
  }
  final resolved = resolvePresetQuality(
    probe,
    preset: preset,
    audioFormat: audioFormat,
  );
  final details = <String>[
    base,
    if (resolved.format.isNotEmpty) resolved.format,
    if (resolved.totalBytes > 0)
      resolved.isApprox
          ? '~${formatBytes(resolved.totalBytes)}'
          : formatBytes(resolved.totalBytes),
  ];
  return details.join(' \u00b7 ');
}

int estimatedProbeSize(
  ProbeResult probe, {
  required String preset,
  required String videoFormatId,
  required String audioFormatId,
  String audioFormat = '',
}) {
  return resolvePresetQuality(
    probe,
    preset: preset,
    videoFormatId: videoFormatId,
    audioFormatId: audioFormatId,
    audioFormat: audioFormat,
  ).totalBytes;
}

String bestPresetResolution(ProbeResult? probe) {
  if (probe == null || probe.formats.isEmpty) {
    return '';
  }
  var bestCapped = 0;
  var bestAny = 0;
  for (final f in probe.formats) {
    if (f.hasDrm || !f.hasVideo || f.height <= 0) {
      continue;
    }
    if (f.height > bestAny) {
      bestAny = f.height;
    }
    if (f.height <= MediaPreset.bestMaxHeight && f.height > bestCapped) {
      bestCapped = f.height;
    }
  }
  final h = bestCapped > 0 ? bestCapped : bestAny;
  if (h <= 0) {
    return '';
  }
  return '${h}p';
}

String resolveCustomFormatId(String videoFormatId, String audioFormatId) {
  final videoId = videoFormatId.trim();
  final audioId = audioFormatId.trim();
  if (videoId.isNotEmpty && audioId.isNotEmpty) {
    return '$videoId+$audioId';
  }
  if (videoId.isNotEmpty) {
    return videoId;
  }
  return audioId;
}

List<String> availableQualityPresets(ProbeResult? probe) {
  if (probe == null || probe.formats.isEmpty) {
    return const <String>[];
  }
  final heights = <int>{};
  var hasAudio = false;
  for (final f in probe.formats) {
    if (f.hasVideo && f.height > 0) {
      heights.add(f.height);
    }
    if (f.isAudioOnly || (f.acodec.isNotEmpty && f.acodec != 'none')) {
      hasAudio = true;
    }
  }
  const tiers = <(int, String)>[
    (2160, MediaPreset.p2160),
    (1440, MediaPreset.p1440),
    (1080, MediaPreset.p1080),
    (720, MediaPreset.p720),
    (480, MediaPreset.p480),
    (360, MediaPreset.p360),
    (240, MediaPreset.p240),
    (144, MediaPreset.p144),
  ];
  return <String>[
    MediaPreset.best,
    for (final (tierH, tierPreset) in tiers)
      if (heights.contains(tierH)) tierPreset,
    if (hasAudio) MediaPreset.audio,
    MediaPreset.custom,
  ];
}
