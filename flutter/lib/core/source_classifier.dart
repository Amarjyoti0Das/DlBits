import '../api/models_config.dart';

enum InputState { empty, invalid, batch, single }

class DetectedSource {
  const DetectedSource({
    required this.state,
    this.kind = '',
    this.engine = EngineName.auto,
    this.entryCount = 0,
    this.isRemoteTorrent = false,
    this.isPlaylistUrl = false,
    this.error = '',
  });

  final InputState state;
  final String kind;
  final String engine;
  final int entryCount;
  final bool isRemoteTorrent;
  final bool isPlaylistUrl;
  final String error;

  bool get isTorrentOrMagnet => kind == 'torrent' || kind == 'magnet' || isRemoteTorrent;
  bool get isMedia => state == InputState.single && engine == EngineName.ytDlp;
  bool get isAria2 => state == InputState.single && engine == EngineName.aria2;
  bool get canRename => state == InputState.single;
}

String _normalizeServerKind(String rawKind, String entry) {
  switch (rawKind) {
    case 'http':
      if (entry.toLowerCase().contains('.torrent')) {
        final uri = Uri.tryParse(entry);
        if (uri != null && _pathExtension(uri.path) == '.torrent') {
          return 'torrent';
        }
      }
      return 'http';
    default:
      return rawKind;
  }
}

DetectedSource detectedSourceFromServer(ClassifyResult result, String rawInput) {
  final trimmed = rawInput.trim();
  if (trimmed.isEmpty) {
    return const DetectedSource(state: InputState.empty);
  }
  if (!result.valid) {
    return DetectedSource(
      state: InputState.invalid,
      error: result.error.isNotEmpty ? result.error : 'Invalid source',
    );
  }
  if (result.isBatch) {
    return DetectedSource(
      state: InputState.batch,
      entryCount: result.items.isNotEmpty ? result.items.length : parseBatchLines(trimmed).length,
    );
  }
  final entry = result.items.isNotEmpty ? result.items.first : trimmed;
  final uri = Uri.tryParse(entry);
  final kind = _normalizeServerKind(result.sourceKind, entry);
  final isRemoteTorrent = kind == 'torrent' &&
      (entry.toLowerCase().startsWith('http://') || entry.toLowerCase().startsWith('https://'));
  final isPlaylistUrl = result.engine == EngineName.ytDlp && uri != null && hasPlaylistSignal(uri);
  return DetectedSource(
    state: InputState.single,
    kind: kind,
    engine: result.engine.isNotEmpty ? result.engine : EngineName.aria2,
    entryCount: 1,
    isRemoteTorrent: isRemoteTorrent,
    isPlaylistUrl: isPlaylistUrl,
  );
}

const Set<String> _directFileExts = <String>{
  '.iso',
  '.img',
  '.qcow2',
  '.vhd',
  '.vhdx',
  '.zip',
  '.tar',
  '.gz',
  '.tgz',
  '.xz',
  '.bz2',
  '.zst',
  '.7z',
  '.rar',
  '.deb',
  '.rpm',
  '.exe',
  '.msi',
  '.dmg',
  '.pkg',
  '.apk',
  '.aab',
  '.ipa',
  '.appimage',
  '.whl',
  '.gguf',
  '.safetensors',
  '.onnx',
  '.pdf',
  '.epub',
  '.mobi',
  '.cbz',
  '.cbr',
  '.doc',
  '.docx',
  '.xls',
  '.xlsx',
  '.ppt',
  '.pptx',
  '.csv',
  '.json',
  '.xml',
  '.txt',
  '.bin',
  '.mp4',
  '.mkv',
  '.webm',
  '.mov',
  '.avi',
  '.flv',
  '.mp3',
  '.flac',
  '.wav',
  '.ogg',
  '.opus',
  '.m4a',
  '.aac',
  '.torrent',
  '.meta4',
  '.metalink',
};

const Set<String> _streamingManifestExts = <String>{
  '.m3u8',
  '.mpd',
};

const Set<String> _mediaDomains = <String>{
  'youtube.com',
  'youtu.be',
  'vimeo.com',
  'twitch.tv',
  'soundcloud.com',
  'tiktok.com',
  'instagram.com',
  'facebook.com',
  'fb.watch',
  'threads.net',
  'x.com',
  'twitter.com',
  'reddit.com',
  'v.redd.it',
  'bilibili.com',
  'dailymotion.com',
  'bandcamp.com',
  'rumble.com',
  'odysee.com',
  'kick.com',
  'streamable.com',
  'peertube.tv',
  'nicovideo.jp',
  'mixcloud.com',
  'loom.com',
  'pinterest.com',
  'linkedin.com',
  'vk.com',
};

List<String> parseBatchLines(String raw) {
  return raw
      .split(RegExp(r'\r?\n'))
      .map((line) => line.trim())
      .where((line) => line.isNotEmpty)
      .toList();
}

bool isBatchFilePath(String entry) {
  final lower = entry.trim().toLowerCase();
  if (lower.contains('://') || lower.startsWith('magnet:')) {
    return false;
  }
  return lower.endsWith('.txt');
}

bool isMediaHost(String host) {
  var h = host.toLowerCase();
  if (h.endsWith('.')) {
    h = h.substring(0, h.length - 1);
  }
  while (h.isNotEmpty) {
    if (_mediaDomains.contains(h)) {
      return true;
    }
    final dot = h.indexOf('.');
    if (dot < 0) {
      return false;
    }
    h = h.substring(dot + 1);
  }
  return false;
}

String _pathExtension(String p) {
  final slash = p.lastIndexOf('/');
  final name = slash >= 0 ? p.substring(slash + 1) : p;
  final dot = name.lastIndexOf('.');
  if (dot <= 0) {
    return '';
  }
  return name.substring(dot).toLowerCase();
}

String suggestedFileName(String raw) {
  final uri = Uri.tryParse(raw.trim());
  if (uri == null || uri.host.isEmpty || uri.pathSegments.isEmpty) {
    return '';
  }
  final last = uri.pathSegments.last.trim();
  if (last.isEmpty) {
    return '';
  }
  switch (last.toLowerCase()) {
    case 'watch':
    case 'playlist':
    case 'video':
    case 'index.html':
    case 'index.php':
      return '';
  }
  return last;
}

bool hasPlaylistSignal(Uri uri) {
  if (uri.path.toLowerCase().contains('/playlist')) {
    return true;
  }
  final listParam = uri.queryParameters['list']?.trim() ?? '';
  return listParam.isNotEmpty;
}

bool _hasControlChar(String s) {
  for (final code in s.codeUnits) {
    if (code < 0x20 || code == 0x7f || (code >= 0x80 && code <= 0x9f)) {
      return true;
    }
  }
  return false;
}

bool _hasFileStemWithExt(String lower, String ext) {
  if (!lower.endsWith(ext)) {
    return false;
  }
  final slash = lower.lastIndexOf(RegExp(r'[/\\]'));
  final base = slash >= 0 ? lower.substring(slash + 1) : lower;
  return base.length > ext.length;
}

DetectedSource classifyInput(String raw, String engineOverride) {
  final trimmed = raw.trim();
  if (trimmed.isEmpty) {
    return const DetectedSource(state: InputState.empty);
  }
  if (_hasControlChar(trimmed.replaceAll('\n', '').replaceAll('\r', ''))) {
    return const DetectedSource(
      state: InputState.invalid,
      error: 'Input contains invalid control characters',
    );
  }
  final lines = parseBatchLines(trimmed);
  if (lines.isEmpty) {
    return const DetectedSource(state: InputState.empty);
  }
  if (lines.length > 1) {
    return DetectedSource(state: InputState.batch, entryCount: lines.length);
  }
  final entry = lines.first;
  if (isBatchFilePath(entry)) {
    return const DetectedSource(state: InputState.batch, kind: 'batch_file', entryCount: 1);
  }
  final lower = entry.toLowerCase();
  if (lower.startsWith('magnet:?')) {
    if (engineOverride == EngineName.ytDlp) {
      return const DetectedSource(
        state: InputState.invalid,
        error: 'Magnet links require aria2',
      );
    }
    return const DetectedSource(
      state: InputState.single,
      kind: 'magnet',
      engine: EngineName.aria2,
    );
  }
  if (lower.startsWith('http://') || lower.startsWith('https://') || lower.startsWith('ftp://')) {
    final uri = Uri.tryParse(entry);
    if (uri == null || uri.host.isEmpty) {
      return const DetectedSource(
        state: InputState.invalid,
        error: 'Invalid URL',
      );
    }
    final scheme = uri.scheme.toLowerCase();
    final ext = _pathExtension(uri.path);
    final isTorrent = ext == '.torrent';
    if (engineOverride == EngineName.aria2) {
      return DetectedSource(
        state: InputState.single,
        kind: isTorrent ? 'torrent' : 'http',
        engine: EngineName.aria2,
        isRemoteTorrent: isTorrent,
      );
    }
    if (engineOverride == EngineName.ytDlp) {
      if (scheme == 'ftp') {
        return const DetectedSource(
          state: InputState.invalid,
          error: 'FTP URLs require aria2',
        );
      }
      return DetectedSource(
        state: InputState.single,
        kind: 'media',
        engine: EngineName.ytDlp,
        isPlaylistUrl: hasPlaylistSignal(uri),
      );
    }
    if (_streamingManifestExts.contains(ext) && scheme != 'ftp') {
      return DetectedSource(
        state: InputState.single,
        kind: 'media',
        engine: EngineName.ytDlp,
        isPlaylistUrl: hasPlaylistSignal(uri),
      );
    }
    if (_directFileExts.contains(ext)) {
      return DetectedSource(
        state: InputState.single,
        kind: isTorrent ? 'torrent' : 'http',
        engine: EngineName.aria2,
        isRemoteTorrent: isTorrent,
      );
    }
    if (isMediaHost(uri.host)) {
      return DetectedSource(
        state: InputState.single,
        kind: 'media',
        engine: EngineName.ytDlp,
        isPlaylistUrl: hasPlaylistSignal(uri),
      );
    }
    return const DetectedSource(
      state: InputState.single,
      kind: 'http',
      engine: EngineName.aria2,
    );
  }
  if (_hasFileStemWithExt(lower, '.torrent')) {
    if (engineOverride == EngineName.ytDlp) {
      return const DetectedSource(
        state: InputState.invalid,
        error: 'Torrent files require aria2',
      );
    }
    return const DetectedSource(
      state: InputState.single,
      kind: 'torrent',
      engine: EngineName.aria2,
    );
  }
  if (_hasFileStemWithExt(lower, '.meta4') || _hasFileStemWithExt(lower, '.metalink')) {
    if (engineOverride == EngineName.ytDlp) {
      return const DetectedSource(
        state: InputState.invalid,
        error: 'Metalink files require aria2',
      );
    }
    return const DetectedSource(
      state: InputState.single,
      kind: 'metalink',
      engine: EngineName.aria2,
    );
  }
  return const DetectedSource(
    state: InputState.invalid,
    error: 'Enter an http/https/ftp URL, magnet link, or .torrent/.meta4/.metalink file',
  );
}
