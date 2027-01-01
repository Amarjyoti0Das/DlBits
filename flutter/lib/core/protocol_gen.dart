abstract final class DlBitsApiSpec {
  static const String openApiVersion = '3.1.0';
  static const String specVersion = '1.0.0';
  static const String apiPrefix = '/api/v1';
  static const String routeClassify = 'classify';
  static const String routeClear = 'clear';
  static const String routeConfig = 'config';
  static const String routeDownloads = 'downloads';
  static const String routeEvents = 'events';
  static const String routeHealth = 'health';
  static const String routeHealthRefresh = 'health/refresh';
  static const String routeHooks = 'hooks';
  static const String routeNotificationsStream = 'notifications/stream';
  static const String routeProbe = 'probe';
  static const String routeProbeDirect = 'probe-direct';
  static const String routeProbePlaylist = 'probe-playlist';
  static const String routeRetryAll = 'retry-all';
  static const String routeRules = 'rules';
  static const String routeSchedules = 'schedules';
  static const String routeShutdown = 'shutdown';
  static const String routeSnapshot = 'snapshot';
  static const String routeThemes = 'themes';
  static const String routeYtdlpUpdate = 'ytdlp/update';
  static const String actionCancel = 'cancel';
  static const String actionDelete = 'delete';
  static const String actionPause = 'pause';
  static const String actionPriority = 'priority';
  static const String actionResume = 'resume';
  static const String actionRetry = 'retry';
  static const String actionSpeedLimit = 'speed-limit';
  static const String clearScopeAll = 'all';
  static const String clearScopeCompleted = 'completed';
  static const String clearScopeFailed = 'failed';
  static const String sseEventConfigUpdated = 'config.updated';
  static const String sseEventHealthUpdated = 'health.updated';
  static const String sseEventJobAdded = 'job.added';
  static const String sseEventJobLog = 'job.log';
  static const String sseEventJobRemoved = 'job.removed';
  static const String sseEventJobUpdated = 'job.updated';
  static const String sseEventNotification = 'notification';
  static const String sseEventSnapshot = 'snapshot';
  static const String sseEventStatsUpdated = 'stats.updated';

  static const Map<String, String> routes = <String, String>{
    'classify': 'classify',
    'clear': 'clear',
    'config': 'config',
    'downloads': 'downloads',
    'events': 'events',
    'health': 'health',
    'healthRefresh': 'health/refresh',
    'hooks': 'hooks',
    'notificationsStream': 'notifications/stream',
    'probe': 'probe',
    'probeDirect': 'probe-direct',
    'probePlaylist': 'probe-playlist',
    'retryAll': 'retry-all',
    'rules': 'rules',
    'schedules': 'schedules',
    'shutdown': 'shutdown',
    'snapshot': 'snapshot',
    'themes': 'themes',
    'ytdlpUpdate': 'ytdlp/update',
  };
  static const Map<String, String> actions = <String, String>{
    'cancel': 'cancel',
    'delete': 'delete',
    'pause': 'pause',
    'priority': 'priority',
    'resume': 'resume',
    'retry': 'retry',
    'speedLimit': 'speed-limit',
  };
  static const Map<String, String> clearScopes = <String, String>{
    'all': 'all',
    'completed': 'completed',
    'failed': 'failed',
  };
  static const Map<String, String> sseEvents = <String, String>{
    'configUpdated': 'config.updated',
    'healthUpdated': 'health.updated',
    'jobAdded': 'job.added',
    'jobLog': 'job.log',
    'jobRemoved': 'job.removed',
    'jobUpdated': 'job.updated',
    'notification': 'notification',
    'snapshot': 'snapshot',
    'statsUpdated': 'stats.updated',
  };

  static String downloadActionPath(String id, String action) =>
      '$routeDownloads/${Uri.encodeComponent(id)}/$action';
}

abstract final class DlBitsLabels {
  static const String activity = 'Activity';
  static const String addDownload = 'Add Download';
  static const String all = 'All';
  static const String audioFormat = 'Audio format';
  static const String cancel = 'Cancel';
  static const String clear = 'Clear';
  static const String clearFilters = 'Clear filters';
  static const String connectionsPerServer = 'Connections per server';
  static const String cookiesFile = 'Cookies file';
  static const String delete = 'Delete';
  static const String downloadSpeedLimit = 'Download speed limit';
  static const String dropToAdd = 'Drop URL, magnet, or .torrent to add';
  static const String externalRpcSecret = 'External RPC secret';
  static const String externalRpcUrl = 'External RPC URL';
  static const String fetchFormats = 'Fetch formats';
  static const String fetchingFormats = 'Fetching formats...';
  static const String fileName = 'File name';
  static const String folderName = 'Folder name';
  static const String invalidJsonResponse = 'invalid JSON response';
  static const String logs = 'Logs';
  static const String merging = 'Merging audio and video';
  static const String moveDown = 'Move Down';
  static const String moveUp = 'Move Up';
  static const String noMatching = 'No matching downloads';
  static const String parallelDownloads = 'Parallel downloads';
  static const String pasteClipboard = 'Paste URL';
  static const String pause = 'Pause';
  static const String proxyUrl = 'Proxy URL';
  static const String quality = 'Quality';
  static const String refreshHealth = 'Refresh health';
  static const String requestFailed = 'request failed';
  static const String resume = 'Resume';
  static const String retry = 'Retry';
  static const String retryFailed = 'Retry Failed';
  static const String saveFolder = 'Save folder';
  static const String saveTo = 'Save to';
  static const String searchHint = 'Search title, URL, ID, status, engine';
  static const String shortcuts = 'Shortcuts';
  static const String source = 'Source';
  static const String splitsPerDownload = 'Splits per download';
  static const String streamClosed = 'stream closed';
  static const String streamFailed = 'stream failed';
  static const String subtitles = 'Subtitles';
  static const String tabAll = 'All Tasks';
  static const String tabCompleted = 'Completed';
  static const String tabFailed = 'Failed';
  static const String tabPending = 'Pending';
  static const String tabRunning = 'Running';
  static const String updateYtDlp = 'Update yt-dlp';
  static const String uploadSpeedLimit = 'Upload speed limit';
  static const String useAria2ForYtDlp = 'Use aria2c for yt-dlp';
  static const String userAgent = 'User-Agent';
  static const String videoFormat = 'Video format';
}

abstract final class DlBitsLimits {
  static const int maxAria2ConnPerServerLimit = 16;
  static const int maxAria2SplitLimit = 64;
  static const int maxConcurrentDownloadsLimit = 32;
  static const int ytDlpMaxAgeDays = 45;
}

class APIClearRequest {
  const APIClearRequest({
    required this.scope,
  });

  final String scope;

  factory APIClearRequest.fromJson(Map<String, dynamic> json) {
    return APIClearRequest(
      scope: json['scope'] as String? ?? '',
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'scope': scope,
      };
}

class APIClearResponse {
  const APIClearResponse({
    required this.cleared,
  });

  final int cleared;

  factory APIClearResponse.fromJson(Map<String, dynamic> json) {
    return APIClearResponse(
      cleared: (json['cleared'] as num?)?.toInt() ?? 0,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'cleared': cleared,
      };
}

class APIDeleteRequest {
  const APIDeleteRequest({
    required this.deleteFiles,
  });

  final bool deleteFiles;

  factory APIDeleteRequest.fromJson(Map<String, dynamic> json) {
    return APIDeleteRequest(
      deleteFiles: json['delete_files'] as bool? ?? false,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'delete_files': deleteFiles,
      };
}

class APIErrorResponse {
  const APIErrorResponse({
    required this.code,
    required this.error,
    required this.field,
  });

  final String code;
  final String error;
  final String field;

  factory APIErrorResponse.fromJson(Map<String, dynamic> json) {
    return APIErrorResponse(
      code: json['code'] as String? ?? '',
      error: json['error'] as String? ?? '',
      field: json['field'] as String? ?? '',
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'code': code,
        'error': error,
        'field': field,
      };
}

class APIHealthResponse {
  const APIHealthResponse({
    required this.activeMerges,
    required this.apiVersion,
    required this.authRequired,
    required this.bind,
    required this.hasActiveJobs,
    required this.managed,
    required this.pid,
    required this.program,
    required this.status,
    required this.uptimeSeconds,
    required this.version,
  });

  final int activeMerges;
  final int apiVersion;
  final bool authRequired;
  final String bind;
  final bool hasActiveJobs;
  final bool managed;
  final int pid;
  final String program;
  final String status;
  final int uptimeSeconds;
  final String version;

  factory APIHealthResponse.fromJson(Map<String, dynamic> json) {
    return APIHealthResponse(
      activeMerges: (json['active_merges'] as num?)?.toInt() ?? 0,
      apiVersion: (json['api_version'] as num?)?.toInt() ?? 0,
      authRequired: json['auth_required'] as bool? ?? false,
      bind: json['bind'] as String? ?? '',
      hasActiveJobs: json['has_active_jobs'] as bool? ?? false,
      managed: json['managed'] as bool? ?? false,
      pid: (json['pid'] as num?)?.toInt() ?? 0,
      program: json['program'] as String? ?? '',
      status: json['status'] as String? ?? '',
      uptimeSeconds: (json['uptime_seconds'] as num?)?.toInt() ?? 0,
      version: json['version'] as String? ?? '',
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'active_merges': activeMerges,
        'api_version': apiVersion,
        'auth_required': authRequired,
        'bind': bind,
        'has_active_jobs': hasActiveJobs,
        'managed': managed,
        'pid': pid,
        'program': program,
        'status': status,
        'uptime_seconds': uptimeSeconds,
        'version': version,
      };
}

class APINotificationSummary {
  const APINotificationSummary({
    required this.activeCount,
    required this.progressPercent,
    required this.summaryBody,
    required this.summaryTitle,
    required this.totalSpeedText,
  });

  final int activeCount;
  final int progressPercent;
  final String summaryBody;
  final String summaryTitle;
  final String totalSpeedText;

  factory APINotificationSummary.fromJson(Map<String, dynamic> json) {
    return APINotificationSummary(
      activeCount: (json['active_count'] as num?)?.toInt() ?? 0,
      progressPercent: (json['progress_percent'] as num?)?.toInt() ?? 0,
      summaryBody: json['summary_body'] as String? ?? '',
      summaryTitle: json['summary_title'] as String? ?? '',
      totalSpeedText: json['total_speed_text'] as String? ?? '',
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'active_count': activeCount,
        'progress_percent': progressPercent,
        'summary_body': summaryBody,
        'summary_title': summaryTitle,
        'total_speed_text': totalSpeedText,
      };
}

class APIPriorityRequest {
  const APIPriorityRequest({
    required this.delta,
  });

  final int delta;

  factory APIPriorityRequest.fromJson(Map<String, dynamic> json) {
    return APIPriorityRequest(
      delta: (json['delta'] as num?)?.toInt() ?? 0,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'delta': delta,
      };
}

class APIProbeRequest {
  const APIProbeRequest({
    required this.url,
  });

  final String url;

  factory APIProbeRequest.fromJson(Map<String, dynamic> json) {
    return APIProbeRequest(
      url: json['url'] as String? ?? '',
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'url': url,
      };
}

class APIRetryAllResponse {
  const APIRetryAllResponse({
    required this.retried,
  });

  final int retried;

  factory APIRetryAllResponse.fromJson(Map<String, dynamic> json) {
    return APIRetryAllResponse(
      retried: (json['retried'] as num?)?.toInt() ?? 0,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'retried': retried,
      };
}

class APISpeedLimitRequest {
  const APISpeedLimitRequest({
    required this.bytesPerSec,
  });

  final int bytesPerSec;

  factory APISpeedLimitRequest.fromJson(Map<String, dynamic> json) {
    return APISpeedLimitRequest(
      bytesPerSec: (json['bytes_per_sec'] as num?)?.toInt() ?? 0,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'bytes_per_sec': bytesPerSec,
      };
}

class APIYtDlpUpdateResponse {
  const APIYtDlpUpdateResponse({
    required this.message,
    required this.updated,
    required this.version,
  });

  final String message;
  final bool updated;
  final String version;

  factory APIYtDlpUpdateResponse.fromJson(Map<String, dynamic> json) {
    return APIYtDlpUpdateResponse(
      message: json['message'] as String? ?? '',
      updated: json['updated'] as bool? ?? false,
      version: json['version'] as String? ?? '',
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
        'message': message,
        'updated': updated,
        'version': version,
      };
}
