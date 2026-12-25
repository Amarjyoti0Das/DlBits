import 'dart:async';
import 'dart:convert';
import 'dart:io';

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
  var name = 'message';
  final buffer = StringBuffer();
  for (final raw in lines) {
    final line = raw.endsWith('\r') ? raw.substring(0, raw.length - 1) : raw;
    if (line.isEmpty) {
      if (buffer.isNotEmpty) {
        events.add(ApiEvent(event: name, data: _decodeEventData(buffer.toString())));
        buffer.clear();
      }
      name = 'message';
      continue;
    }
    if (line.startsWith(':')) {
      continue;
    }
    if (line.startsWith('event:')) {
      name = line.substring(6).trim();
    } else if (line.startsWith('data:')) {
      if (buffer.isNotEmpty) {
        buffer.write('\n');
      }
      buffer.write(line.substring(5).trim());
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

  static const Duration connectTimeout = Duration(seconds: 10);
  static const Duration probeTimeout = Duration(seconds: 35);
  static const Duration addTimeout = Duration(seconds: 35);
  static const Duration streamIdleTimeout = Duration(seconds: 45);

  static String _normalizeBaseUrl(String raw) {
    var value = raw.trim();
    while (value.endsWith('/')) {
      value = value.substring(0, value.length - 1);
    }
    if (value.endsWith('/api/v1')) {
      value = value.substring(0, value.length - '/api/v1'.length);
    }
    return value;
  }

  String get baseUrl => _root;

  Uri _uri(String path) => Uri.parse('$_root/api/v1/$path');

  String _segment(String id) => Uri.encodeComponent(id);

  void _applyHeaders(HttpClientRequest request, {String accept = 'application/json'}) {
    request.headers.set('Accept', accept);
    if (token.isNotEmpty) {
      request.headers.set('Authorization', 'Bearer $token');
    }
  }

  String _extractErrorMessage(String text, String fallback) {
    var message = text.trim();
    if (message.isNotEmpty) {
      try {
        final decoded = jsonDecode(message);
        if (decoded is Map<String, dynamic>) {
          message = asString(decoded['error'], message).trim();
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
      throw ApiException(response.statusCode, _extractErrorMessage(text, 'request failed'));
    }
    if (text.trim().isEmpty) {
      return <String, dynamic>{};
    }
    try {
      final decoded = jsonDecode(text);
      return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
    } on FormatException {
      throw ApiException(response.statusCode, 'invalid JSON response');
    }
  }

  Future<HealthInfo> health() async {
    return HealthInfo.fromJson(await _send('GET', 'health'));
  }

  Future<Snapshot> snapshot() async {
    return Snapshot.fromJson(await _send('GET', 'snapshot'));
  }

  Future<AppConfig> updateConfig(AppConfig config) async {
    return AppConfig.fromJson(await _send('PUT', 'config', config.toJson()));
  }

  Future<AddResult> add(
    String input, {
    String? dir,
    String engine = AppDefaults.engine,
    MediaOptions? media,
  }) async {
    final payload = <String, dynamic>{
      'input': input,
      'engine': engine,
    };
    if (dir != null && dir.trim().isNotEmpty) {
      payload['dir'] = dir.trim();
    }
    if (media != null) {
      payload['media'] = media.toJson();
    }
    return AddResult.fromJson(await _send('POST', 'downloads', payload, addTimeout));
  }

  Future<Snapshot> refreshHealth() async {
    return Snapshot.fromJson(await _send('POST', 'health/refresh', null, probeTimeout));
  }

  Future<ProbeResult> probe(String url) async {
    return ProbeResult.fromJson(await _send('POST', 'probe', {'url': url}, probeTimeout));
  }

  Future<({String fileName, int size})> probeDirect(String url) async {
    final json = await _send('POST', 'probe-direct', {'url': url}, probeTimeout);
    return (
      fileName: asString(json['file_name']),
      size: asInt(json['size']),
    );
  }

  Future<void> pause(String id) async {
    await _send('POST', 'downloads/${_segment(id)}/pause');
  }

  Future<void> resume(String id) async {
    await _send('POST', 'downloads/${_segment(id)}/resume');
  }

  Future<void> cancel(String id) async {
    await _send('POST', 'downloads/${_segment(id)}/cancel');
  }

  Future<void> retry(String id) async {
    await _send('POST', 'downloads/${_segment(id)}/retry');
  }

  Future<void> delete(String id, {bool deleteFiles = false}) async {
    await _send('POST', 'downloads/${_segment(id)}/delete', {'delete_files': deleteFiles});
  }

  Future<void> setPriority(String id, int delta) async {
    await _send('POST', 'downloads/${_segment(id)}/priority', {'delta': delta});
  }

  Future<int> clear(String scope) async {
    final result = await _send('POST', 'clear', {'scope': scope});
    return asInt(result['cleared']);
  }

  Future<int> retryAll() async {
    final result = await _send('POST', 'retry-all');
    return asInt(result['retried']);
  }

  Future<Map<String, dynamic>> themes() {
    return _send('GET', 'themes');
  }

  Future<Map<String, dynamic>> classify(String input, {String engine = EngineName.auto}) {
    return _send('POST', 'classify', {'input': input, 'engine': engine});
  }

  Future<ClassifyResult> classifySource(String input, {String engine = EngineName.auto}) async {
    final result = await classify(input, engine: engine);
    return ClassifyResult.fromJson(result);
  }

  Stream<ApiEvent> events() async* {
    try {
      final request = await _client.getUrl(_uri('events')).timeout(connectTimeout);
      _applyHeaders(request, accept: 'text/event-stream');
      final response = await request.close().timeout(connectTimeout);
      if (response.statusCode >= 400) {
        final text = await response.transform(utf8.decoder).join().timeout(connectTimeout);
        throw ApiException(response.statusCode, _extractErrorMessage(text, 'stream failed'));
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
