import '../core/protocol.dart';

abstract final class AppDefaults {
  static const String programName = DlBitsAppIdentity.binaryName;
  static const String defaultRemoteUrl = 'http://127.0.0.1:7654';
  static const String theme = 'auto';
  static const String audioFormat = AudioFormats.mp3;
  static const String videoFormat = VideoFormats.mp4;
  static const String engine = EngineName.auto;
  static const String preset = MediaPreset.best;
  static const int maxConcurrentDownloads = 3;
  static const int aria2Split = 8;
  static const int aria2MaxConnPerServer = 8;
  static const String globalLimit = '0';
  static const bool ytDlpUseAria2 = true;
  static const int maxConcurrentDownloadsLimit = 32;
  static const int maxAria2SplitLimit = 64;
  static const int maxAria2ConnPerServerLimit = 16;
  static const int ytDlpMaxAgeDays = 45;
}

abstract final class AudioFormats {
  static const String mp3 = 'mp3';
  static const String opus = 'opus';
  static const String m4a = 'm4a';
  static const List<String> all = <String>[mp3, opus, m4a];
}

abstract final class VideoFormats {
  static const String mp4 = 'mp4';
  static const String mkv = 'mkv';
  static const String webm = 'webm';
  static const List<String> all = <String>[mp4, mkv, webm];
}

abstract final class JobStatus {
  static const String queued = 'queued';
  static const String probing = 'probing';
  static const String active = 'active';
  static const String paused = 'paused';
  static const String completed = 'completed';
  static const String failed = 'failed';
  static const String canceled = 'canceled';
}

abstract final class EngineName {
  static const String auto = 'auto';
  static const String aria2 = 'aria2';
  static const String ytDlp = 'ytdlp';
}

abstract final class MediaPreset {
  static const String best = 'best';
  static const int bestMaxHeight = 2160;
  static const String p2160 = '2160p';
  static const String p1440 = '1440p';
  static const String p1080 = '1080p';
  static const String p720 = '720p';
  static const String p480 = '480p';
  static const String p360 = '360p';
  static const String p240 = '240p';
  static const String p144 = '144p';
  static const String audio = 'audio';
  static const String custom = 'custom';
}

Map<String, dynamic> asMap(dynamic value) {
  return value is Map<String, dynamic> ? value : <String, dynamic>{};
}

List<dynamic> asList(dynamic value) {
  return value is List ? value : <dynamic>[];
}

List<String> asStringList(dynamic value) {
  return asList(value).whereType<String>().toList(growable: true);
}

String asString(dynamic value, [String fallback = '']) {
  return value is String ? value : fallback;
}

int asInt(dynamic value, [int fallback = 0]) {
  if (value is int) {
    return value;
  }
  if (value is num) {
    return value.toInt();
  }
  return fallback;
}

double asDouble(dynamic value, [double fallback = 0]) {
  if (value is num) {
    return value.toDouble();
  }
  return fallback;
}

bool asBool(dynamic value, [bool fallback = false]) {
  return value is bool ? value : fallback;
}

class HealthInfo {
  const HealthInfo({
    required this.status,
    required this.program,
    required this.version,
    required this.apiVersion,
    required this.authRequired,
    required this.bind,
  });

  final String status;
  final String program;
  final String version;
  final int apiVersion;
  final bool authRequired;
  final String bind;

  factory HealthInfo.fromJson(Map<String, dynamic> json) {
    return HealthInfo(
      status: asString(json['status']),
      program: asString(json['program'], AppDefaults.programName),
      version: asString(json['version']),
      apiVersion: asInt(json['api_version'], 1),
      authRequired: asBool(json['auth_required']),
      bind: asString(json['bind']),
    );
  }
}

class GlobalStats {
  const GlobalStats({
    this.downloadSpeed = 0,
    this.uploadSpeed = 0,
    this.activeCount = 0,
    this.queuedCount = 0,
    this.completedCount = 0,
    this.failedCount = 0,
  });

  final int downloadSpeed;
  final int uploadSpeed;
  final int activeCount;
  final int queuedCount;
  final int completedCount;
  final int failedCount;

  factory GlobalStats.fromJson(Map<String, dynamic> json) {
    return GlobalStats(
      downloadSpeed: asInt(json['download_speed']),
      uploadSpeed: asInt(json['upload_speed']),
      activeCount: asInt(json['active_count']),
      queuedCount: asInt(json['queued_count']),
      completedCount: asInt(json['completed_count']),
      failedCount: asInt(json['failed_count']),
    );
  }
}

class EngineHealth {
  const EngineHealth({
    this.aria2Available = false,
    this.aria2External = false,
    this.aria2Message = '',
    this.ytDlpAvailable = false,
    this.ytDlpMessage = '',
    this.ytDlpOutdated = false,
    this.ytDlpUpdateAvailable = false,
    this.ytDlpLatestVersion = '',
    this.ytDlpUpdating = false,
    this.ffmpegAvailable = false,
    this.ffmpegMessage = '',
    this.historyWarning = '',
  });

  final bool aria2Available;
  final bool aria2External;
  final String aria2Message;
  final bool ytDlpAvailable;
  final String ytDlpMessage;
  final bool ytDlpOutdated;
  final bool ytDlpUpdateAvailable;
  final String ytDlpLatestVersion;
  final bool ytDlpUpdating;
  final bool ffmpegAvailable;
  final String ffmpegMessage;
  final String historyWarning;

  factory EngineHealth.fromJson(Map<String, dynamic> json) {
    return EngineHealth(
      aria2Available: asBool(json['aria2_available']),
      aria2External: asBool(json['aria2_external']),
      aria2Message: asString(json['aria2_message']),
      ytDlpAvailable: asBool(json['ytdlp_available']),
      ytDlpMessage: asString(json['ytdlp_message']),
      ytDlpOutdated: asBool(json['ytdlp_outdated']),
      ytDlpUpdateAvailable: asBool(json['ytdlp_update_available']),
      ytDlpLatestVersion: asString(json['ytdlp_latest_version']),
      ytDlpUpdating: asBool(json['ytdlp_updating']),
      ffmpegAvailable: asBool(json['ffmpeg_available']),
      ffmpegMessage: asString(json['ffmpeg_message']),
      historyWarning: asString(json['history_warning']),
    );
  }
}

class AppConfig {
  const AppConfig({
    required this.downloadDir,
    this.maxConcurrentDownloads = AppDefaults.maxConcurrentDownloads,
    this.aria2Split = AppDefaults.aria2Split,
    this.aria2MaxConnPerServer = AppDefaults.aria2MaxConnPerServer,
    this.globalDownloadLimit = AppDefaults.globalLimit,
    this.globalUploadLimit = AppDefaults.globalLimit,
    this.userAgent = '',
    this.proxyUrl = '',
    this.externalRpcUrl = '',
    this.externalRpcSecret = '',
    this.externalRpcSecretSet = false,
    this.clearExternalRpcSecret = false,
    this.ytDlpUseAria2 = AppDefaults.ytDlpUseAria2,
    this.ytDlpAudioFormat = AppDefaults.audioFormat,
    this.ytDlpVideoFormat = AppDefaults.videoFormat,
    this.ytDlpSubtitles = false,
    this.ytDlpCookiesFile = '',
    this.theme = AppDefaults.theme,
  });

  final String downloadDir;
  final int maxConcurrentDownloads;
  final int aria2Split;
  final int aria2MaxConnPerServer;
  final String globalDownloadLimit;
  final String globalUploadLimit;
  final String userAgent;
  final String proxyUrl;
  final String externalRpcUrl;
  final String externalRpcSecret;
  final bool externalRpcSecretSet;
  final bool clearExternalRpcSecret;
  final bool ytDlpUseAria2;
  final String ytDlpAudioFormat;
  final String ytDlpVideoFormat;
  final bool ytDlpSubtitles;
  final String ytDlpCookiesFile;
  final String theme;

  factory AppConfig.fromJson(Map<String, dynamic> json) {
    final secret = asString(json['external_rpc_secret']);
    return AppConfig(
      downloadDir: asString(json['download_dir']),
      maxConcurrentDownloads: asInt(json['max_concurrent_downloads'], AppDefaults.maxConcurrentDownloads),
      aria2Split: asInt(json['aria2_split'], AppDefaults.aria2Split),
      aria2MaxConnPerServer: asInt(json['aria2_max_conn_per_server'], AppDefaults.aria2MaxConnPerServer),
      globalDownloadLimit: asString(json['global_download_limit'], AppDefaults.globalLimit),
      globalUploadLimit: asString(json['global_upload_limit'], AppDefaults.globalLimit),
      userAgent: asString(json['user_agent']),
      proxyUrl: asString(json['proxy_url']),
      externalRpcUrl: asString(json['external_rpc_url']),
      externalRpcSecret: secret,
      externalRpcSecretSet: asBool(json['external_rpc_secret_set'], secret.isNotEmpty),
      ytDlpUseAria2: asBool(json['yt_dlp_use_aria2'], true),
      ytDlpAudioFormat: asString(json['yt_dlp_audio_format'], AppDefaults.audioFormat),
      ytDlpVideoFormat: asString(json['yt_dlp_video_format'], AppDefaults.videoFormat),
      ytDlpSubtitles: asBool(json['yt_dlp_subtitles']),
      ytDlpCookiesFile: asString(json['yt_dlp_cookies_file']),
      theme: asString(json['theme'], AppDefaults.theme),
    );
  }

  Map<String, dynamic> toJson() {
    return <String, dynamic>{
      'download_dir': downloadDir,
      'max_concurrent_downloads': maxConcurrentDownloads,
      'aria2_split': aria2Split,
      'aria2_max_conn_per_server': aria2MaxConnPerServer,
      'global_download_limit': globalDownloadLimit,
      'global_upload_limit': globalUploadLimit,
      'user_agent': userAgent,
      'proxy_url': proxyUrl,
      'external_rpc_url': externalRpcUrl,
      'external_rpc_secret': externalRpcSecret,
      if (clearExternalRpcSecret) 'clear_external_rpc_secret': true,
      'yt_dlp_use_aria2': ytDlpUseAria2,
      'yt_dlp_audio_format': ytDlpAudioFormat,
      'yt_dlp_video_format': ytDlpVideoFormat,
      'yt_dlp_subtitles': ytDlpSubtitles,
      'yt_dlp_cookies_file': ytDlpCookiesFile,
      'theme': theme,
    };
  }
}

class MediaOptions {
  const MediaOptions({
    this.preset = AppDefaults.preset,
    this.formatId = '',
    this.playlist = false,
    this.audioFormat = '',
    this.videoFormat = '',
    this.subtitles = false,
    this.useAria2Downloader = false,
    this.cookiesFile = '',
    this.outputName = '',
  });

  final String preset;
  final String formatId;
  final bool playlist;
  final String audioFormat;
  final String videoFormat;
  final bool subtitles;
  final bool useAria2Downloader;
  final String cookiesFile;
  final String outputName;

  factory MediaOptions.fromJson(Map<String, dynamic> json) {
    return MediaOptions(
      preset: asString(json['preset'], AppDefaults.preset),
      formatId: asString(json['format_id']),
      playlist: asBool(json['playlist']),
      audioFormat: asString(json['audio_format']),
      videoFormat: asString(json['video_format']),
      subtitles: asBool(json['subtitles']),
      useAria2Downloader: asBool(json['use_aria2_downloader']),
      cookiesFile: asString(json['cookies_file']),
      outputName: asString(json['output_name']),
    );
  }

  Map<String, dynamic> toJson() {
    return <String, dynamic>{
      'preset': preset,
      if (formatId.isNotEmpty) 'format_id': formatId,
      if (playlist) 'playlist': true,
      if (audioFormat.isNotEmpty) 'audio_format': audioFormat,
      if (videoFormat.isNotEmpty) 'video_format': videoFormat,
      if (subtitles) 'subtitles': true,
      if (useAria2Downloader) 'use_aria2_downloader': true,
      if (cookiesFile.isNotEmpty) 'cookies_file': cookiesFile,
      if (outputName.isNotEmpty) 'output_name': outputName,
    };
  }
}

class ClassifyResult {
  const ClassifyResult({
    required this.valid,
    this.isBatch = false,
    this.items = const <String>[],
    this.sourceKind = '',
    this.engine = '',
    this.suggestedName = '',
    this.error = '',
  });

  final bool valid;
  final bool isBatch;
  final List<String> items;
  final String sourceKind;
  final String engine;
  final String suggestedName;
  final String error;

  factory ClassifyResult.fromJson(Map<String, dynamic> json) {
    final rawItems = json['items'];
    final items = rawItems is List
        ? rawItems.map((e) => e?.toString() ?? '').where((e) => e.isNotEmpty).toList()
        : const <String>[];
    return ClassifyResult(
      valid: asBool(json['valid']),
      isBatch: asBool(json['is_batch']),
      items: items,
      sourceKind: asString(json['source_kind']),
      engine: asString(json['engine']),
      suggestedName: asString(json['suggested_name']),
      error: asString(json['error']),
    );
  }
}

