import '../core/format.dart';
import 'models_config.dart';

class DownloadItem {
  const DownloadItem({
    required this.id,
    required this.source,
    required this.sourceKind,
    required this.engine,
    required this.title,
    required this.dir,
    required this.status,
    this.externalId = '',
    this.files = const <String>[],
    this.subfiles = const <SubfileItem>[],
    this.totalBytes = 0,
    this.completedBytes = 0,
    this.downloadSpeed = 0,
    this.uploadSpeed = 0,
    this.etaNanos = 0,
    this.connections = 0,
    this.seeders = 0,
    this.peers = 0,
    this.progress = 0,
    this.isMerging = false,
    this.mergeProgress,
    this.playlistIndex = 0,
    this.playlistCount = 0,
    this.errorMessage = '',
    this.addedAt,
    this.updatedAt,
    this.logTail = const <String>[],
    this.canDeleteFiles = false,
    this.format = '',
    this.media = const MediaOptions(),
  });

  final String id;
  final String externalId;
  final String source;
  final String sourceKind;
  final String engine;
  final String title;
  final String dir;
  final List<String> files;
  final List<SubfileItem> subfiles;
  final int totalBytes;
  final int completedBytes;
  final int downloadSpeed;
  final int uploadSpeed;
  final int etaNanos;
  final int connections;
  final int seeders;
  final int peers;
  final double progress;
  final bool isMerging;
  final double? mergeProgress;
  final int playlistIndex;
  final int playlistCount;
  final String status;
  final String errorMessage;
  final DateTime? addedAt;
  final DateTime? updatedAt;
  final List<String> logTail;
  final bool canDeleteFiles;
  final String format;
  final MediaOptions media;

  bool get isPaused => status == JobStatus.paused;
  bool get isActive => status == JobStatus.active || status == JobStatus.probing;
  bool get isQueued => status == JobStatus.queued;
  bool get isCompleted => status == JobStatus.completed;
  bool get isFailed => status == JobStatus.failed || status == JobStatus.canceled;

  String get displayTitle => title.isNotEmpty ? title : source;

  int get effectiveEtaNanos {
    if (!isActive) {
      return 0;
    }
    if (etaNanos > 0) {
      return etaNanos;
    }
    if (totalBytes > completedBytes && downloadSpeed > 0) {
      final secs = (totalBytes - completedBytes) / downloadSpeed;
      const maxSecs = 365 * 24 * 3600.0;
      final clamped = secs > maxSecs ? maxSecs : secs;
      return (clamped * 1000000000).round();
    }
    return 0;
  }

  DownloadItem copyWith({List<String>? logTail}) {
    return DownloadItem(
      id: id,
      externalId: externalId,
      source: source,
      sourceKind: sourceKind,
      engine: engine,
      title: title,
      dir: dir,
      files: files,
      subfiles: subfiles,
      totalBytes: totalBytes,
      completedBytes: completedBytes,
      downloadSpeed: downloadSpeed,
      uploadSpeed: uploadSpeed,
      etaNanos: etaNanos,
      connections: connections,
      seeders: seeders,
      peers: peers,
      progress: progress,
      isMerging: isMerging,
      mergeProgress: mergeProgress,
      playlistIndex: playlistIndex,
      playlistCount: playlistCount,
      status: status,
      errorMessage: errorMessage,
      addedAt: addedAt,
      updatedAt: updatedAt,
      logTail: logTail ?? this.logTail,
      canDeleteFiles: canDeleteFiles,
      format: format,
      media: media,
    );
  }

  factory DownloadItem.fromJson(Map<String, dynamic> json) {
    final rawSubfiles = json['subfiles'];
    final subfiles = <SubfileItem>[];
    if (rawSubfiles is List) {
      for (final entry in rawSubfiles) {
        if (entry is Map) {
          subfiles.add(SubfileItem.fromJson(Map<String, dynamic>.from(entry)));
        }
      }
    }
    final rawMergeProgress = json['merge_progress'];
    return DownloadItem(
      id: asString(json['id']),
      externalId: asString(json['external_id']),
      source: asString(json['source']),
      sourceKind: asString(json['source_kind']),
      engine: asString(json['engine']),
      title: asString(json['title']),
      dir: asString(json['dir']),
      files: asStringList(json['files']),
      subfiles: subfiles,
      totalBytes: asInt(json['total_bytes']),
      completedBytes: asInt(json['completed_bytes']),
      downloadSpeed: asInt(json['download_speed']),
      uploadSpeed: asInt(json['upload_speed']),
      etaNanos: asInt(json['eta']),
      connections: asInt(json['connections']),
      seeders: asInt(json['seeders']),
      peers: asInt(json['peers']),
      progress: asDouble(json['progress']),
      isMerging: asBool(json['is_merging']),
      mergeProgress: rawMergeProgress == null ? null : asDouble(rawMergeProgress),
      playlistIndex: asInt(json['playlist_index']),
      playlistCount: asInt(json['playlist_count']),
      status: asString(json['status'], JobStatus.queued),
      errorMessage: asString(json['error_message']),
      addedAt: DateTime.tryParse(asString(json['added_at'])),
      updatedAt: DateTime.tryParse(asString(json['updated_at'])),
      logTail: asStringList(json['log_tail']),
      canDeleteFiles: asBool(json['can_delete_files']),
      format: asString(json['format']),
      media: MediaOptions.fromJson(asMap(json['media'])),
    );
  }
}

class MediaFormat {
  MediaFormat({
    required this.formatId,
    required this.ext,
    required this.resolution,
    this.width = 0,
    this.height = 0,
    this.fps = 0,
    this.filesize = 0,
    this.filesizeApprox = false,
    this.tbr = 0,
    this.vcodec = '',
    this.acodec = '',
    this.formatNote = '',
    this.language = '',
    this.languagePreference = 0,
    this.quality = 0,
    this.dynamicRange = '',
    this.audioChannels = 0,
    this.asr = 0,
    this.protocol = '',
    this.sourcePreference = 0,
    this.preference = 0,
    this.hasDrm = false,
  });

  final String formatId;
  final String ext;
  final String resolution;
  final int width;
  final int height;
  final double fps;
  final int filesize;
  final bool filesizeApprox;
  final double tbr;
  final String vcodec;
  final String acodec;
  final String formatNote;
  final String language;
  final int languagePreference;
  final double quality;
  final String dynamicRange;
  final double audioChannels;
  final int asr;
  final String protocol;
  final int sourcePreference;
  final int preference;
  final bool hasDrm;

  factory MediaFormat.fromJson(Map<String, dynamic> json) {
    return MediaFormat(
      formatId: asString(json['format_id']),
      ext: asString(json['ext']),
      resolution: asString(json['resolution']),
      width: asInt(json['width']),
      height: asInt(json['height']),
      fps: asDouble(json['fps']),
      filesize: asInt(json['filesize']),
      filesizeApprox: asBool(json['filesize_approx']),
      tbr: asDouble(json['tbr']),
      vcodec: asString(json['vcodec']),
      acodec: asString(json['acodec']),
      formatNote: asString(json['format_note']),
      language: asString(json['language']),
      languagePreference: asInt(json['language_preference']),
      quality: asDouble(json['quality']),
      dynamicRange: asString(json['dynamic_range']),
      audioChannels: asDouble(json['audio_channels']),
      asr: asInt(json['asr']),
      protocol: asString(json['protocol']),
      sourcePreference: asInt(json['source_preference']),
      preference: asInt(json['preference']),
      hasDrm: asBool(json['has_drm']),
    );
  }

  bool get hasVideo => (vcodec.isNotEmpty && vcodec.toLowerCase() != 'none') || height > 0;
  bool get hasAudio => acodec.isNotEmpty && acodec.toLowerCase() != 'none';
  bool get isVideoOnly => hasVideo && !hasAudio;
  bool get isAudioOnly => !hasVideo && hasAudio;
  bool get isCombined => hasVideo && hasAudio;

  String get label {
    final parts = <String>[formatId];
    if (resolution.isNotEmpty) {
      parts.add(resolution);
    }
    if (ext.isNotEmpty) {
      parts.add(ext);
    }
    if (tbr > 0) {
      parts.add('${tbr.round()}k');
    }
    if (filesize > 0) {
      final sizeLabel = formatBytes(filesize);
      parts.add(filesizeApprox ? '~$sizeLabel' : sizeLabel);
    }
    if (formatNote.isNotEmpty) {
      parts.add(formatNote);
    }
    if (isCombined) {
      parts.add('(video+audio)');
    } else if (isVideoOnly) {
      parts.add('(video only)');
    } else if (isAudioOnly) {
      parts.add('(audio only)');
    }
    return parts.join(' ');
  }
}

class ProbeResult {
  const ProbeResult({
    this.title = '',
    this.ext = '',
    this.webpageUrl = '',
    this.isPlaylist = false,
    this.entryCount = 0,
    this.formats = const <MediaFormat>[],
  });

  final String title;
  final String ext;
  final String webpageUrl;
  final bool isPlaylist;
  final int entryCount;
  final List<MediaFormat> formats;

  factory ProbeResult.fromJson(Map<String, dynamic> json) {
    return ProbeResult(
      title: asString(json['title']),
      ext: asString(json['ext']),
      webpageUrl: asString(json['webpage_url']),
      isPlaylist: asBool(json['is_playlist']),
      entryCount: asInt(json['entry_count']),
      formats: asList(json['formats']).map((e) => MediaFormat.fromJson(asMap(e))).toList(),
    );
  }
}

class AddResult {
  const AddResult({this.downloads = const <DownloadItem>[], this.error = ''});

  final List<DownloadItem> downloads;
  final String error;

  factory AddResult.fromJson(Map<String, dynamic> json) {
    return AddResult(
      downloads: asList(json['downloads']).map((e) => DownloadItem.fromJson(asMap(e))).toList(),
      error: asString(json['error']),
    );
  }
}

class Snapshot {
  const Snapshot({
    this.downloads = const <DownloadItem>[],
    this.stats = const GlobalStats(),
    this.health = const EngineHealth(),
    this.config = const AppConfig(downloadDir: ''),
  });

  final List<DownloadItem> downloads;
  final GlobalStats stats;
  final EngineHealth health;
  final AppConfig config;

  DownloadItem? find(String id) {
    for (final item in downloads) {
      if (item.id == id) {
        return item;
      }
    }
    return null;
  }

  Snapshot copyWith({List<DownloadItem>? downloads}) {
    return Snapshot(
      downloads: downloads ?? this.downloads,
      stats: stats,
      health: health,
      config: config,
    );
  }

  factory Snapshot.fromJson(Map<String, dynamic> json) {
    return Snapshot(
      downloads: asList(json['downloads']).map((e) => DownloadItem.fromJson(asMap(e))).toList(),
      stats: GlobalStats.fromJson(asMap(json['stats'])),
      health: EngineHealth.fromJson(asMap(json['health'])),
      config: AppConfig.fromJson(asMap(json['config'])),
    );
  }
}

class ApiEvent {
  ApiEvent({required this.event, required this.data});

  final String event;
  final Map<String, dynamic> data;
}

class SubfileItem {
  const SubfileItem({
    required this.id,
    required this.title,
    this.kind = '',
    this.totalBytes = 0,
    this.completedBytes = 0,
    this.downloadSpeed = 0,
    this.etaNanos = 0,
    this.progress = 0,
    this.status = JobStatus.queued,
  });

  final String id;
  final String title;
  final String kind;
  final int totalBytes;
  final int completedBytes;
  final int downloadSpeed;
  final int etaNanos;
  final double progress;
  final String status;

  factory SubfileItem.fromJson(Map<String, dynamic> json) {
    return SubfileItem(
      id: asString(json['id']),
      title: asString(json['title']),
      kind: asString(json['kind']),
      totalBytes: asInt(json['total_bytes']),
      completedBytes: asInt(json['completed_bytes']),
      downloadSpeed: asInt(json['download_speed']),
      etaNanos: asInt(json['eta']),
      progress: asDouble(json['progress']),
      status: asString(json['status'], JobStatus.queued),
    );
  }
}
