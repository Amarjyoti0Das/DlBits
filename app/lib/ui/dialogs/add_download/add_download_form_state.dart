import 'dart:io';

import '../../../api/models_download.dart';
import '../../../api/models_config.dart';
import '../../../core/source_classifier.dart';

class DirectMetadata {
  const DirectMetadata({
    this.fileName = '',
    this.sizeBytes = 0,
    this.contentType = '',
  });

  final String fileName;
  final int sizeBytes;
  final String contentType;
}

bool needsSourcePreFetch(DetectedSource detected, {required bool playlist}) {
  if (detected.state != InputState.single) {
    return false;
  }
  if (detected.kind == 'metalink') {
    return false;
  }
  if (detected.isMedia) {
    return true;
  }
  if (detected.isTorrentOrMagnet) {
    return true;
  }
  return detected.isAria2 && detected.kind == 'http';
}

DirectMetadata? parseMagnetMetadata(String rawUrl) {
  final uri = Uri.tryParse(rawUrl);
  if (uri == null || uri.scheme.toLowerCase() != 'magnet') {
    return null;
  }
  final dn = uri.queryParameters['dn']?.trim() ?? '';
  final xlRaw = uri.queryParameters['xl']?.trim() ?? '';
  final xl = int.tryParse(xlRaw) ?? 0;
  final xt = uri.queryParameters['xt']?.trim() ?? '';
  final trackers = uri.queryParametersAll['tr']?.length ?? 0;
  final hash = xt.contains(':') ? xt.split(':').last : xt;
  final shortHash = hash.length > 10 ? '${hash.substring(0, 10)}...' : hash;
  final details = <String>[
    'Magnet',
    if (shortHash.isNotEmpty) shortHash,
    if (trackers > 0) '$trackers ${trackers == 1 ? 'tracker' : 'trackers'}',
  ].join(' · ');
  return DirectMetadata(
    fileName: dn.isNotEmpty ? dn : 'Magnet link',
    sizeBytes: xl,
    contentType: details,
  );
}

Future<DirectMetadata?> fetchLocalTorrentMetadata(String path) async {
  try {
    final file = File(path);
    final stat = await file.stat();
    if (stat.type != FileSystemEntityType.file) {
      return null;
    }
    final name = path.split(Platform.pathSeparator).last;
    return DirectMetadata(
      fileName: name,
      sizeBytes: stat.size,
      contentType: 'application/x-bittorrent',
    );
  } catch (_) {
    return null;
  }
}

String parseContentDispositionFileName(String? header) {
  if (header == null || header.isEmpty) {
    return '';
  }
  final utf8Match = RegExp(r"filename\*=UTF-8''([^;]+)", caseSensitive: false).firstMatch(header);
  if (utf8Match != null) {
    final raw = utf8Match.group(1)?.trim() ?? '';
    if (raw.isNotEmpty) {
      try {
        return Uri.decodeComponent(raw);
      } catch (_) {
        return raw;
      }
    }
  }
  final plainMatch = RegExp(r'filename="?([^";]+)"?', caseSensitive: false).firstMatch(header);
  return plainMatch?.group(1)?.trim() ?? '';
}

Future<DirectMetadata?> fetchDirectMetadata(String rawUrl) async {
  final uri = Uri.tryParse(rawUrl);
  if (uri == null || (uri.scheme != 'http' && uri.scheme != 'https')) {
    return null;
  }
  final client = HttpClient()..connectionTimeout = const Duration(seconds: 4);
  try {
    final req = await client.headUrl(uri).timeout(const Duration(seconds: 4));
    req.followRedirects = true;
    final res = await req.close().timeout(const Duration(seconds: 4));
    final length = res.contentLength > 0 ? res.contentLength : 0;
    final mime = res.headers.contentType?.mimeType ?? '';
    final cdName = parseContentDispositionFileName(res.headers.value('content-disposition'));
    final name = cdName.isNotEmpty ? cdName : suggestedFileName(rawUrl);
    await res.drain<void>().timeout(const Duration(seconds: 2));
    return DirectMetadata(
      fileName: name,
      sizeBytes: length,
      contentType: mime,
    );
  } catch (_) {
    return null;
  } finally {
    client.close(force: true);
  }
}

int estimatedProbeSize(
  ProbeResult probe, {
  required String preset,
  required String videoFormatId,
  required String audioFormatId,
}) {
  final videoId = videoFormatId.trim();
  final audioId = audioFormatId.trim();
  if (preset == MediaPreset.custom && (videoId.isNotEmpty || audioId.isNotEmpty)) {
    var total = 0;
    for (final f in probe.formats) {
      if (f.formatId == videoId || f.formatId == audioId) {
        total += f.filesize;
      }
    }
    if (total > 0) {
      return total;
    }
  }
  var best = 0;
  for (final f in probe.formats) {
    if (f.filesize > best) {
      best = f.filesize;
    }
  }
  return best;
}

String bestPresetResolution(ProbeResult? probe) {
  if (probe == null || probe.formats.isEmpty) {
    return '';
  }
  var bestCapped = 0;
  var bestAny = 0;
  for (final f in probe.formats) {
    if (!f.hasVideo || f.height <= 0) {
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
