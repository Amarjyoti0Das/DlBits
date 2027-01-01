import 'dart:async';
import 'dart:convert';
import 'dart:io';

import '../core/protocol.dart';
import '../core/protocol_gen.dart';
import '../core/timings.dart';
import 'models_config.dart';
import 'models_download.dart';

class ApiException implements Exception {
  ApiException(this.statusCode, this.message);

  final int statusCode;
  final String message;

  @override
  String toString() => message;
}

List<ApiEvent> parseSseLines(Iterable<String> lines) {
  final events = <ApiEvent>[];
  var name = DlBitsProtocol.sseEventMessage;
  final buffer = StringBuffer();
  for (final raw in lines) {
    final line = raw.endsWith('\r') ? raw.substring(0, raw.length - 1) : raw;
    if (line.isEmpty) {
      if (buffer.isNotEmpty) {
        events.add(ApiEvent(event: name, data: _decodeEventData(buffer.toString())));
        buffer.clear();
      }
      name = DlBitsProtocol.sseEventMessage;
      continue;
    }
    if (line.startsWith(':')) {
      continue;
    }
    if (line.startsWith(DlBitsProtocol.sseFieldEvent)) {
      name = line.substring(DlBitsProtocol.sseFieldEvent.length).trim();
    } else if (line.startsWith(DlBitsProtocol.sseFieldData)) {
      if (buffer.isNotEmpty) {
        buffer.write('\n');
      }
      buffer.write(line.substring(DlBitsProtocol.sseFieldData.length).trim());
    }
  }
  if (buffer.isNotEmpty) {
    events.add(ApiEvent(event: name, data: _decodeEventData(buffer.toString())));
  }
  return events;
}

Map<String, dynamic> _decodeEventData(String text) {
  try {
    final decoded = jsonDecode(text);
    return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
  } on FormatException {
    return <String, dynamic>{};
  }
}

class DlBitsClient {
  DlBitsClient(String baseUrl, {this.token = '', HttpClient? httpClient})
      : _root = _normalizeBaseUrl(baseUrl),
        _client = httpClient ?? (HttpClient()..connectionTimeout = connectTimeout);

  final String _root;
  final HttpClient _client;
  final String token;
  bool _closed = false;

  static const Duration connectTimeout = DlBitsTimings.apiConnectTimeout;
  static const Duration probeTimeout = DlBitsTimings.apiProbeTimeout;
  static const Duration addTimeout = DlBitsTimings.apiAddTimeout;
  static const Duration streamIdleTimeout = DlBitsTimings.apiStreamIdleTimeout;

  static String _normalizeBaseUrl(String raw) {
    var value = raw.trim();
    while (value.endsWith('/')) {
      value = value.substring(0, value.length - 1);
    }
    if (value.endsWith(DlBitsProtocol.apiPrefix)) {
      value = value.substring(0, value.length - DlBitsProtocol.apiPrefix.length);
    }
    return value;
  }

  String get baseUrl => _root;

  Uri _uri(String path) => Uri.parse('$_root${DlBitsProtocol.apiPrefix}/$path');

  void _applyHeaders(HttpClientRequest request, {String accept = DlBitsProtocol.mediaTypeJson}) {
    request.headers.set(DlBitsProtocol.headerAccept, accept);
    if (token.isNotEmpty) {
      request.headers.set(DlBitsProtocol.headerAuthorization, '${DlBitsProtocol.authSchemeBearer} $token');
    }
  }

  String _extractErrorMessage(String text, String fallback) {
    var message = text.trim();
    if (message.isNotEmpty) {
      try {
        final decoded = jsonDecode(message);
        if (decoded is Map<String, dynamic>) {
          message = asString(decoded[DlBitsProtocol.keyError], message).trim();
        }
      } on FormatException {
        message = text.trim();
      }
    }
    return message.isNotEmpty ? message : fallback;
  }

  Future<Map<String, dynamic>> _send(
    String method,
    String path, [
    Object? body,
    Duration? timeout,
  ]) async {
    final decoded = await _sendRaw(method, path, body, timeout);
    return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
  }

  Future<List<Map<String, dynamic>>> _sendList(
    String method,
    String path, [
    Object? body,
    Duration? timeout,
  ]) async {
    final decoded = await _sendRaw(method, path, body, timeout);
    if (decoded is List) {
      return decoded.whereType<Map<String, dynamic>>().toList(growable: false);
    }
    return <Map<String, dynamic>>[];
  }

  Future<Object?> _sendRaw(
    String method,
    String path, [
    Object? body,
    Duration? timeout,
  ]) async {
    final effectiveTimeout = timeout ?? connectTimeout;
    final request = await _client.openUrl(method, _uri(path)).timeout(effectiveTimeout);
    _applyHeaders(request);
    if (body != null) {
      request.headers.contentType = ContentType.json;
      request.write(jsonEncode(body));
    }
    final response = await request.close().timeout(effectiveTimeout);
    final text = await response.transform(utf8.decoder).join().timeout(effectiveTimeout);
    if (response.statusCode >= 400) {
      throw ApiException(response.statusCode, _extractErrorMessage(text, DlBitsLabels.requestFailed));
    }
    if (text.trim().isEmpty) {
      return null;
    }
    try {
      return jsonDecode(text);
    } on FormatException {
      throw ApiException(response.statusCode, DlBitsLabels.invalidJsonResponse);
    }
  }

  Future<HealthInfo> health() async {
    return HealthInfo.fromJson(await _send('GET', DlBitsProtocol.routeHealth));
  }

  Future<Snapshot> snapshot() async {
    return Snapshot.fromJson(await _send('GET', DlBitsProtocol.routeSnapshot));
  }

  Future<AppConfig> updateConfig(AppConfig config) async {
    return AppConfig.fromJson(await _send('PUT', DlBitsProtocol.routeConfig, config.toJson()));
  }

  Future<AddResult> add(
    String input, {
    String? dir,
    String engine = AppDefaults.engine,
    MediaOptions? media,
    String? title,
    int? totalBytes,
    String? format,
  }) async {
    final payload = <String, dynamic>{
      DlBitsProtocol.keyInput: input,
      DlBitsProtocol.keyEngine: engine,
    };
    if (dir != null && dir.trim().isNotEmpty) {
      payload[DlBitsProtocol.keyDir] = dir.trim();
    }
    if (media != null) {
      payload[DlBitsProtocol.keyMedia] = media.toJson();
    }
    if (title != null && title.isNotEmpty) {
      payload[DlBitsProtocol.keyTitle] = title;
    }
    if (totalBytes != null && totalBytes > 0) {
      payload[DlBitsProtocol.keyTotalBytes] = totalBytes;
    }
    if (format != null && format.isNotEmpty) {
      payload[DlBitsProtocol.keyFormat] = format;
    }
    return AddResult.fromJson(await _send('POST', DlBitsProtocol.routeDownloads, payload, addTimeout));
  }

  Future<Snapshot> refreshHealth() async {
    return Snapshot.fromJson(await _send('POST', DlBitsProtocol.routeHealthRefresh, null, probeTimeout));
  }

  Future<APIYtDlpUpdateResponse> updateYtDlp() async {
    return APIYtDlpUpdateResponse.fromJson(
      await _send('POST', DlBitsApiSpec.routeYtdlpUpdate, null, DlBitsTimings.apiYtDlpUpdateTimeout),
    );
  }

  Future<ProbeResult> probe(String url) async {
    return ProbeResult.fromJson(await _send('POST', DlBitsProtocol.routeProbe, APIProbeRequest(url: url).toJson(), probeTimeout));
  }

  Future<({String fileName, int size})> probeDirect(String url) async {
    final json = await _send('POST', DlBitsProtocol.routeProbeDirect, APIProbeRequest(url: url).toJson(), probeTimeout);
    return (
      fileName: asString(json[DlBitsProtocol.keyFileName]),
      size: asInt(json[DlBitsProtocol.keySize]),
    );
  }

  Future<void> pause(String id) async {
    await _send('POST', DlBitsApiSpec.downloadActionPath(id, DlBitsProtocol.actionPause));
  }

  Future<void> resume(String id) async {
    await _send('POST', DlBitsApiSpec.downloadActionPath(id, DlBitsProtocol.actionResume));
  }

  Future<void> cancel(String id) async {
    await _send('POST', DlBitsApiSpec.downloadActionPath(id, DlBitsProtocol.actionCancel));
  }

  Future<void> retry(String id) async {
    await _send('POST', DlBitsApiSpec.downloadActionPath(id, DlBitsProtocol.actionRetry));
  }

  Future<void> delete(String id, {bool deleteFiles = false}) async {
    await _send('POST', DlBitsApiSpec.downloadActionPath(id, DlBitsProtocol.actionDelete), APIDeleteRequest(deleteFiles: deleteFiles).toJson());
  }

  Future<void> setPriority(String id, int delta) async {
    await _send('POST', DlBitsApiSpec.downloadActionPath(id, DlBitsProtocol.actionPriority), APIPriorityRequest(delta: delta).toJson());
  }

  Future<void> setJobSpeedLimit(String id, int bytesPerSec) async {
    await _send(
      'POST',
      DlBitsApiSpec.downloadActionPath(id, DlBitsApiSpec.actionSpeedLimit),
      APISpeedLimitRequest(bytesPerSec: bytesPerSec).toJson(),
    );
  }

  Future<List<Map<String, dynamic>>> getRules() {
    return _sendList('GET', DlBitsApiSpec.routeRules);
  }

  Future<List<Map<String, dynamic>>> setRules(List<Map<String, dynamic>> rules) {
    return _sendList('PUT', DlBitsApiSpec.routeRules, rules);
  }

  Future<List<Map<String, dynamic>>> getSchedules() {
    return _sendList('GET', DlBitsApiSpec.routeSchedules);
  }

  Future<List<Map<String, dynamic>>> setSchedules(List<Map<String, dynamic>> schedules) {
    return _sendList('PUT', DlBitsApiSpec.routeSchedules, schedules);
  }

  Future<List<Map<String, dynamic>>> getHooks() {
    return _sendList('GET', DlBitsApiSpec.routeHooks);
  }

  Future<List<Map<String, dynamic>>> setHooks(List<Map<String, dynamic>> hooks) {
    return _sendList('PUT', DlBitsApiSpec.routeHooks, hooks);
  }

  Future<Map<String, dynamic>> probePlaylist(String url) {
    return _send('POST', DlBitsApiSpec.routeProbePlaylist, APIProbeRequest(url: url).toJson(), probeTimeout);
  }

  Future<void> shutdown() async {
    await _send('POST', DlBitsApiSpec.routeShutdown, const <String, dynamic>{});
  }

  Future<int> clear(String scope) async {
    final result = await _send('POST', DlBitsProtocol.routeClear, APIClearRequest(scope: scope).toJson());
    return APIClearResponse.fromJson(result).cleared;
  }

  Future<int> retryAll() async {
    final result = await _send('POST', DlBitsProtocol.routeRetryAll);
    return APIRetryAllResponse.fromJson(result).retried;
  }

  Future<Map<String, dynamic>> themes() {
    return _send('GET', DlBitsProtocol.routeThemes);
  }

  Future<Map<String, dynamic>> classify(String input, {String engine = EngineName.auto}) {
    return _send('POST', DlBitsProtocol.routeClassify, {DlBitsProtocol.keyInput: input, DlBitsProtocol.keyEngine: engine});
  }

  Future<ClassifyResult> classifySource(String input, {String engine = EngineName.auto}) async {
    final result = await classify(input, engine: engine);
    return ClassifyResult.fromJson(result);
  }

  Stream<ApiEvent> events() async* {
    try {
      final request = await _client.getUrl(_uri(DlBitsProtocol.routeEvents)).timeout(connectTimeout);
      _applyHeaders(request, accept: DlBitsProtocol.mediaTypeEventStream);
      final response = await request.close().timeout(connectTimeout);
      if (response.statusCode >= 400) {
        final text = await response.transform(utf8.decoder).join().timeout(connectTimeout);
        throw ApiException(response.statusCode, _extractErrorMessage(text, DlBitsLabels.streamFailed));
      }
      final lines = response
          .transform(utf8.decoder)
          .transform(const LineSplitter())
          .timeout(streamIdleTimeout);
      var pending = <String>[];
      await for (final raw in lines) {
        pending.add(raw);
        if (raw.isEmpty || raw == '\r') {
          final parsed = parseSseLines(pending);
          pending = <String>[];
          for (final event in parsed) {
            yield event;
          }
        }
      }
      if (pending.isNotEmpty) {
        for (final event in parseSseLines(pending)) {
          yield event;
        }
      }
    } on SocketException {
      if (!_closed) rethrow;
    } on HttpException {
      if (!_closed) rethrow;
    } on TimeoutException {
      if (!_closed) rethrow;
    }
  }

  void close() {
    _closed = true;
    _client.close(force: true);
  }
}
