import 'protocol_gen.dart';

abstract final class DlBitsAppIdentity {
  static const String appName = 'DlBits';
  static const String binaryName = 'dlbits';
  static const String alias = 'dlb';
  static const String packageId = 'dev.amarjyoti.dlbits';
  static const String repo = 'Amarjyoti0Das/DlBits';
  static const String repoUrl = 'https://github.com/Amarjyoti0Das/DlBits';
  static const String developerUrl = 'https://amarjyoti.dev/';
  static const String runtimeChannelName = 'dev.amarjyoti.dlbits/runtime';

  static const String methodOpenUrl = 'openUrl';
  static const String methodMoveTaskToBack = 'moveTaskToBack';
  static const String methodEnsureLocalServer = 'ensureLocalServer';
  static const String methodQuitApp = 'quitApp';
  static const String methodSetBackgroundService = 'setBackgroundService';
  static const String methodRequestBatteryExemption = 'requestBatteryExemption';
  static const String methodShowToast = 'showToast';
  static const String methodSyncThemeAppearance = 'syncThemeAppearance';
  static const String methodGetThemeAppearance = 'getThemeAppearance';
  static const String methodGetPaths = 'getPaths';
  static const String methodCheckYtDlpUpdate = 'checkYtDlpUpdate';
  static const String methodUpdateYtDlp = 'updateYtDlp';
  static const String methodGetSystemAccentColor = 'getSystemAccentColor';
  static const String methodOnSharedInput = 'onSharedInput';
  static const String methodConsumeSharedInput = 'consumeSharedInput';
}

abstract final class DlBitsProtocol {
  static const String apiPrefix = DlBitsApiSpec.apiPrefix;

  static const String routeHealth = DlBitsApiSpec.routeHealth;
  static const String routeHealthRefresh = DlBitsApiSpec.routeHealthRefresh;
  static const String routeThemes = DlBitsApiSpec.routeThemes;
  static const String routeClassify = DlBitsApiSpec.routeClassify;
  static const String routeSnapshot = DlBitsApiSpec.routeSnapshot;
  static const String routeEvents = DlBitsApiSpec.routeEvents;
  static const String routeNotificationsStream =
      DlBitsApiSpec.routeNotificationsStream;
  static const String routeConfig = DlBitsApiSpec.routeConfig;
  static const String routeDownloads = DlBitsApiSpec.routeDownloads;
  static const String routeProbe = DlBitsApiSpec.routeProbe;
  static const String routeProbeDirect = DlBitsApiSpec.routeProbeDirect;
  static const String routeRetryAll = DlBitsApiSpec.routeRetryAll;
  static const String routeClear = DlBitsApiSpec.routeClear;
  static const String routeShutdown = DlBitsApiSpec.routeShutdown;
  static const String routeRules = DlBitsApiSpec.routeRules;
  static const String routeSchedules = DlBitsApiSpec.routeSchedules;
  static const String routeHooks = DlBitsApiSpec.routeHooks;
  static const String routeProbePlaylist = DlBitsApiSpec.routeProbePlaylist;

  static const String actionPause = DlBitsApiSpec.actionPause;
  static const String actionResume = DlBitsApiSpec.actionResume;
  static const String actionCancel = DlBitsApiSpec.actionCancel;
  static const String actionRetry = DlBitsApiSpec.actionRetry;
  static const String actionDelete = DlBitsApiSpec.actionDelete;
  static const String actionPriority = DlBitsApiSpec.actionPriority;
  static const String actionSpeedLimit = DlBitsApiSpec.actionSpeedLimit;

  static const String headerAuthorization = 'Authorization';
  static const String headerAccept = 'Accept';
  static const String headerContentType = 'Content-Type';
  static const String headerCacheControl = 'Cache-Control';
  static const String headerXContentTypeOptions = 'X-Content-Type-Options';
  static const String headerWWWAuthenticate = 'WWW-Authenticate';
  static const String headerUserAgent = 'User-Agent';

  static const String authSchemeBearer = 'Bearer';
  static const String mediaTypeJson = 'application/json';
  static const String mediaTypeJsonUtf8 = 'application/json; charset=utf-8';
  static const String mediaTypeEventStream = 'text/event-stream';
  static const String cacheControlNoStore = 'no-store';
  static const String cacheControlNoCacheNoStore = 'no-cache, no-store';
  static const String contentTypeOptionsNoSniff = 'nosniff';

  static const String sseEventSnapshot = DlBitsApiSpec.sseEventSnapshot;
  static const String sseEventNotification = DlBitsApiSpec.sseEventNotification;
  static const String sseEventJobAdded = DlBitsApiSpec.sseEventJobAdded;
  static const String sseEventJobUpdated = DlBitsApiSpec.sseEventJobUpdated;
  static const String sseEventJobRemoved = DlBitsApiSpec.sseEventJobRemoved;
  static const String sseEventJobLog = DlBitsApiSpec.sseEventJobLog;
  static const String sseEventConfigUpdated =
      DlBitsApiSpec.sseEventConfigUpdated;
  static const String sseEventHealthUpdated =
      DlBitsApiSpec.sseEventHealthUpdated;
  static const String sseEventStatsUpdated = DlBitsApiSpec.sseEventStatsUpdated;
  static const String sseEventMessage = 'message';
  static const String sseFieldEvent = 'event:';
  static const String sseFieldData = 'data:';

  static const String clearScopeCompleted = DlBitsApiSpec.clearScopeCompleted;
  static const String clearScopeFailed = DlBitsApiSpec.clearScopeFailed;
  static const String clearScopeAll = DlBitsApiSpec.clearScopeAll;

  static const String defaultHost = '127.0.0.1';
  static const String loopbackLocalhost = 'localhost';
  static const int defaultPort = 7654;
  static const String defaultExternalRpcUrl = 'http://127.0.0.1:6800/jsonrpc';

  static const String keyError = 'error';
  static const String keyInput = 'input';
  static const String keyEngine = 'engine';
  static const String keyDir = 'dir';
  static const String keyMedia = 'media';
  static const String keyUrl = 'url';
  static const String keyFileName = 'file_name';
  static const String keySize = 'size';
  static const String keyTitle = 'title';
  static const String keyTotalBytes = 'total_bytes';
  static const String keyFormat = 'format';
  static const String keyDeleteFiles = 'delete_files';
  static const String keyDelta = 'delta';
  static const String keyScope = 'scope';
  static const String keyCleared = 'cleared';
  static const String keyRetried = 'retried';
  static const String keyId = 'id';
  static const String keyLines = 'lines';
}
