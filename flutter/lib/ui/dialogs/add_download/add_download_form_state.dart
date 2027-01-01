import 'dart:io';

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
  ].join(' \u00b7 ');
  return DirectMetadata(
    fileName: dn.isNotEmpty ? dn : 'Magnet link',
    sizeBytes: xl,
    contentType: details,
  );
}

Future<DirectMetadata?> loadLocalTorrentMetadata(String path) async {
  try {
    final file = File(path);
    final stat = await file.stat();
    if (stat.type != FileSystemEntityType.file) {
      return null;
    }
    final name = path.split(Platform.pathSeparator).last;
    return DirectMetadata(
      fileName: name,
      sizeBytes: 0,
      contentType: 'application/x-bittorrent',
    );
  } catch (_) {
    return null;
  }
}
