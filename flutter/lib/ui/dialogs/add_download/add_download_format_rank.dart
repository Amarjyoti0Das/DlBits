import '../../../api/models_download.dart';

int _dynamicRangeRank(String raw) {
  final s = raw.trim().toLowerCase();
  if (s.isEmpty || s == 'sdr') {
    return 1;
  }
  if (s == 'hlg') {
    return 2;
  }
  if (s.startsWith('hdr10+') || s == 'hdr10plus') {
    return 4;
  }
  if (s.startsWith('hdr10')) {
    return 3;
  }
  if (s.startsWith('hdr12')) {
    return 5;
  }
  if (s.startsWith('dv') || s.contains('dolby')) {
    return 6;
  }
  if (s.contains('hdr')) {
    return 3;
  }
  return 1;
}

int _vcodecRank(String raw) {
  final s = raw.trim().toLowerCase();
  if (s.isEmpty || s == 'none') {
    return 0;
  }
  if (s.startsWith('av01') || s.startsWith('av1')) {
    return 8;
  }
  if (s.startsWith('vp09.02') || s.startsWith('vp9.2')) {
    return 7;
  }
  if (s.startsWith('vp09') || s.startsWith('vp9')) {
    return 6;
  }
  if (s.startsWith('hev1') ||
      s.startsWith('hvc1') ||
      s.startsWith('hevc') ||
      s.startsWith('h265')) {
    return 5;
  }
  if (s.startsWith('avc1') || s.startsWith('avc') || s.startsWith('h264')) {
    return 4;
  }
  if (s.startsWith('vp8') || s.startsWith('vp08')) {
    return 3;
  }
  return 2;
}

int _acodecRank(String raw) {
  final s = raw.trim().toLowerCase();
  if (s.isEmpty || s == 'none') {
    return 0;
  }
  if (s.startsWith('flac') ||
      s.startsWith('alac') ||
      s.startsWith('wav') ||
      s.startsWith('aiff')) {
    return 10;
  }
  if (s.startsWith('opus')) {
    return 9;
  }
  if (s.startsWith('vorbis')) {
    return 8;
  }
  if (s.startsWith('mp4a') || s.startsWith('aac')) {
    return 7;
  }
  if (s.startsWith('mp3')) {
    return 6;
  }
  if (s.startsWith('ac-4') || s.startsWith('ac4')) {
    return 5;
  }
  if (s.startsWith('ec-3') || s.startsWith('eac3')) {
    return 4;
  }
  if (s.startsWith('ac-3') || s.startsWith('ac3')) {
    return 3;
  }
  if (s.startsWith('dts')) {
    return 2;
  }
  return 1;
}

int _protocolRank(String raw) {
  switch (raw.trim().toLowerCase()) {
    case 'https':
      return 5;
    case 'http':
      return 4;
    case 'm3u8_native':
    case 'm3u8':
      return 3;
    case 'http_dash_segments':
    case 'dash':
      return 2;
    default:
      return 1;
  }
}

int _videoExtRank(String raw) {
  switch (raw.trim().toLowerCase()) {
    case 'mp4':
      return 4;
    case 'webm':
      return 3;
    case 'flv':
    case '3gp':
      return 1;
    default:
      return 2;
  }
}

int _audioExtRank(String raw) {
  switch (raw.trim().toLowerCase()) {
    case 'm4a':
    case 'mp4':
      return 4;
    case 'webm':
    case 'opus':
      return 3;
    case 'mp3':
      return 2;
    default:
      return 1;
  }
}

int compareFormatByYtDlpDefault(
  MediaFormat a,
  MediaFormat b, {
  required bool isVideo,
}) {
  var c = a.languagePreference.compareTo(b.languagePreference);
  if (c != 0) return c;
  c = a.quality.compareTo(b.quality);
  if (c != 0) return c;
  if (isVideo) {
    c = a.height.compareTo(b.height);
    if (c != 0) return c;
    c = a.fps.compareTo(b.fps);
    if (c != 0) return c;
    c = _dynamicRangeRank(a.dynamicRange)
        .compareTo(_dynamicRangeRank(b.dynamicRange));
    if (c != 0) return c;
    c = _vcodecRank(a.vcodec).compareTo(_vcodecRank(b.vcodec));
    if (c != 0) return c;
  }
  c = a.audioChannels.compareTo(b.audioChannels);
  if (c != 0) return c;
  c = _acodecRank(a.acodec).compareTo(_acodecRank(b.acodec));
  if (c != 0) return c;
  c = a.filesize.compareTo(b.filesize);
  if (c != 0) return c;
  c = a.tbr.compareTo(b.tbr);
  if (c != 0) return c;
  c = a.asr.compareTo(b.asr);
  if (c != 0) return c;
  c = _protocolRank(a.protocol).compareTo(_protocolRank(b.protocol));
  if (c != 0) return c;
  if (isVideo) {
    c = _videoExtRank(a.ext).compareTo(_videoExtRank(b.ext));
  } else {
    c = _audioExtRank(a.ext).compareTo(_audioExtRank(b.ext));
  }
  if (c != 0) return c;
  c = a.sourcePreference.compareTo(b.sourcePreference);
  if (c != 0) return c;
  c = a.preference.compareTo(b.preference);
  if (c != 0) return c;
  return a.formatId.compareTo(b.formatId);
}
