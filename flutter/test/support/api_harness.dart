import 'dart:async';
import 'dart:collection';
import 'dart:convert';
import 'dart:io';
import 'dart:ui' show Size;

import 'package:dlbits/api/client.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/core/protocol.dart';
import 'package:dlbits/state/controller.dart';
import 'package:flutter_test/flutter_test.dart';

class RecordedRequest {
  RecordedRequest({
    required this.method,
    required this.uri,
    required this.headers,
    required this.body,
  });

  final String method;
  final Uri uri;
  final HttpHeaders headers;
  final String body;

  Map<String, dynamic> get jsonBody {
    final decoded = jsonDecode(body);
    return decoded is Map<String, dynamic> ? decoded : <String, dynamic>{};
  }

  String? header(String name) => headers.value(name);
}

typedef ApiHandler = Future<void> Function(
  HttpRequest request,
  RecordedRequest recorded,
  FakeApiServer server,
);

class FakeApiServer {
  FakeApiServer._(this._server, this._handler)
      : url = 'http://127.0.0.1:${_server.port}' {
    _server.listen(_handleRequest);
  }

  static Future<FakeApiServer> start(ApiHandler handler) async {
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    return FakeApiServer._(server, handler);
  }

  final HttpServer _server;
  final ApiHandler _handler;
  final StreamController<RecordedRequest> _requests =
      StreamController<RecordedRequest>.broadcast();
  final List<RecordedRequest> requests = <RecordedRequest>[];
  final List<_SseConnection> _sseConnections = <_SseConnection>[];
  final String url;

  String get baseUrl => '$url${DlBitsProtocol.apiPrefix}';

  List<RecordedRequest> route(String path, {String? method}) {
    return requests
        .where((entry) =>
            entry.uri.path == path &&
            (method == null || entry.method == method))
        .toList(growable: false);
  }

  Future<RecordedRequest> waitForRequest(
    String path, {
    String? method,
    int after = 0,
  }) {
    for (final entry in requests.skip(after)) {
      if (entry.uri.path == path && (method == null || entry.method == method)) {
        return Future<RecordedRequest>.value(entry);
      }
    }
    final completer = Completer<RecordedRequest>();
    late StreamSubscription<RecordedRequest> subscription;
    subscription = _requests.stream.listen((entry) {
      if (entry.uri.path == path && (method == null || entry.method == method)) {
        subscription.cancel();
        if (!completer.isCompleted) {
          completer.complete(entry);
        }
      }
    });
    return completer.future.timeout(
      const Duration(seconds: 5),
      onTimeout: () {
        subscription.cancel();
        fail('no request for $path');
      },
    );
  }

  Future<void> respondJson(
    HttpRequest request,
    Object payload, {
    int statusCode = 200,
  }) async {
    request.response.statusCode = statusCode;
    request.response.headers.contentType = ContentType.json;
    request.response.write(jsonEncode(payload));
    await request.response.close();
  }

  Future<void> respondText(
    HttpRequest request,
    String text, {
    int statusCode = 200,
  }) async {
    request.response.statusCode = statusCode;
    request.response.write(text);
    await request.response.close();
  }

  Future<void> openSse(HttpRequest request) async {
    final connection = _SseConnection(request.response);
    _sseConnections.add(connection);
    await connection.run();
  }

  Future<_SseConnection> _waitForSse(int connectionIndex) async {
    final deadline = DateTime.now().add(const Duration(seconds: 5));
    while (_sseConnections.length <= connectionIndex) {
      if (DateTime.now().isAfter(deadline)) {
        throw StateError('timed out waiting for SSE connection $connectionIndex');
      }
      await Future<void>.delayed(const Duration(milliseconds: 10));
    }
    return _sseConnections[connectionIndex];
  }

  Future<void> pushSse(String chunk, {int connectionIndex = 0}) async {
    final connection = await _waitForSse(connectionIndex);
    await connection.ready;
    await connection.push(chunk);
  }

  Future<void> finishSse({int connectionIndex = 0}) async {
    final connection = await _waitForSse(connectionIndex);
    connection.finish();
    await connection.finished;
  }

  Future<void> close() async {
    for (final connection in _sseConnections) {
      connection.finish();
    }
    await _server.close(force: true);
    await _requests.close();
  }

  Future<void> _handleRequest(HttpRequest request) async {
    final body = request.method == 'GET' || request.method == 'HEAD'
        ? ''
        : await utf8.decoder.bind(request).join();
    final recorded = RecordedRequest(
      method: request.method,
      uri: request.uri,
      headers: request.headers,
      body: body,
    );
    requests.add(recorded);
    _requests.add(recorded);
    await _handler(request, recorded, this);
  }
}

class _SseChunk {
  _SseChunk(this.text, this.done);

  final String text;
  final Completer<void> done;
}

class _SseConnection {
  _SseConnection(this._response) {
    ready = _ready.future;
    finished = _finished.future;
  }

  final HttpResponse _response;
  final StreamController<_SseChunk> _chunks = StreamController<_SseChunk>();
  final Completer<void> _ready = Completer<void>();
  final Completer<void> _finished = Completer<void>();
  late final Future<void> ready;
  late final Future<void> finished;

  Future<void> run() async {
    _response.bufferOutput = false;
    _response.headers.contentType =
        ContentType('text', 'event-stream', charset: 'utf-8');
    await _response.flush();
    if (!_ready.isCompleted) {
      _ready.complete();
    }
    await for (final chunk in _chunks.stream) {
      _response.write(chunk.text);
      await _response.flush();
      if (!chunk.done.isCompleted) {
        chunk.done.complete();
      }
    }
    try {
      await _response.close();
    } catch (_) {
      return;
    } finally {
      if (!_finished.isCompleted) {
        _finished.complete();
      }
    }
  }

  Future<void> push(String text) {
    final done = Completer<void>();
    if (_chunks.isClosed) {
      done.completeError(StateError('SSE connection closed'));
      return done.future;
    }
    _chunks.add(_SseChunk(text, done));
    return done.future;
  }

  void finish() {
    if (!_chunks.isClosed) {
      _chunks.close();
    }
  }
}

class EventCollector {
  EventCollector(this._stream) {
    _subscription = _stream.listen(
      (event) {
        if (_waiters.isEmpty) {
          _events.add(event);
        } else {
          _waiters.removeFirst().complete(event);
        }
      },
      onError: (Object error, StackTrace stackTrace) {
        if (_waiters.isEmpty) {
          _errors.add(_StreamError(error, stackTrace));
        } else {
          _waiters.removeFirst().completeError(error, stackTrace);
        }
      },
      onDone: () {
        _done = true;
        while (_waiters.isNotEmpty) {
          _waiters.removeFirst().completeError(StateError('stream closed'));
        }
      },
    );
  }

  final Stream<ApiEvent> _stream;
  late final StreamSubscription<ApiEvent> _subscription;
  final Queue<ApiEvent> _events = Queue<ApiEvent>();
  final Queue<Completer<ApiEvent>> _waiters = Queue<Completer<ApiEvent>>();
  final Queue<_StreamError> _errors = Queue<_StreamError>();
  bool _done = false;

  Future<ApiEvent> next() {
    if (_events.isNotEmpty) {
      return Future<ApiEvent>.value(_events.removeFirst());
    }
    if (_errors.isNotEmpty) {
      final error = _errors.removeFirst();
      return Future<ApiEvent>.error(error.error, error.stackTrace);
    }
    if (_done) {
      return Future<ApiEvent>.error(StateError('stream closed'));
    }
    final waiter = Completer<ApiEvent>();
    _waiters.add(waiter);
    return waiter.future;
  }

  Future<void> close() => _subscription.cancel();
}

class _StreamError {
  _StreamError(this.error, this.stackTrace);

  final Object error;
  final StackTrace stackTrace;
}

Future<void> waitForController(
  DlBitsController controller,
  bool Function() predicate, {
  String description = 'controller state',
}) async {
  if (predicate()) {
    return;
  }
  final done = Completer<void>();
  void listener() {
    if (predicate() && !done.isCompleted) {
      done.complete();
    }
  }

  controller.addListener(listener);
  try {
    await done.future.timeout(
      const Duration(seconds: 5),
      onTimeout: () => fail('$description did not update'),
    );
  } finally {
    controller.removeListener(listener);
  }
}

DlBitsController createController(FakeApiServer server, {String token = ''}) {
  final controller = DlBitsController(
    clientFactory: (url, {String token = ''}) => DlBitsClient(url, token: token),
  );
  addTearDown(controller.dispose);
  return controller;
}

void setSurfaceSize(WidgetTester tester, Size size) {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1.0;
  addTearDown(() {
    tester.view.resetPhysicalSize();
    tester.view.resetDevicePixelRatio();
  });
}

Future<DlBitsController> connectController(
  FakeApiServer server, {
  String token = '',
}) async {
  final controller = createController(server, token: token);
  await controller.connectRemote(server.url, token: token);
  expect(controller.status, ConnectionStatus.connected);
  return controller;
}

Map<String, dynamic> healthPayload() => <String, dynamic>{
  'status': 'ok',
  'program': 'dlbits',
  'version': '0.1.0',
  'api_version': 1,
  'auth_required': false,
  'bind': '127.0.0.1:7654',
};

Map<String, dynamic> downloadPayload({
  String id = 'aria2:abc',
  String title = 'a.bin',
  String status = 'active',
  double progress = 25.0,
  int totalBytes = 2048,
  int completedBytes = 512,
  int downloadSpeed = 1024,
  int etaNanos = 65000000000,
  List<String> logTail = const <String>['line 1'],
  bool canDeleteFiles = true,
}) {
  return <String, dynamic>{
    'id': id,
    'external_id': 'ext-1',
    'source': 'https://example.com/a.bin',
    'source_kind': 'http',
    'engine': 'aria2',
    'title': title,
    'dir': '/downloads',
    'files': const <String>['/downloads/a.bin'],
    'total_bytes': totalBytes,
    'completed_bytes': completedBytes,
    'download_speed': downloadSpeed,
    'eta': etaNanos,
    'progress': progress,
    'status': status,
    'log_tail': logTail,
    'can_delete_files': canDeleteFiles,
    'media': const <String, dynamic>{'preset': 'best'},
  };
}

Map<String, dynamic> snapshotPayload() => <String, dynamic>{
  'downloads': [
    downloadPayload(),
    downloadPayload(
      id: 'ytdlp:done',
      title: 'b.zip',
      status: 'completed',
      progress: 100.0,
      downloadSpeed: 0,
      etaNanos: 0,
      logTail: const <String>[],
      canDeleteFiles: false,
    ),
  ],
  'stats': <String, dynamic>{
    'active_count': 1,
    'queued_count': 1,
    'completed_count': 1,
    'failed_count': 0,
    'download_speed': 2048,
  },
  'health': <String, dynamic>{
    'aria2_available': true,
    'ytdlp_available': true,
    'ffmpeg_available': false,
  },
  'config': <String, dynamic>{
    'download_dir': '/downloads',
    'max_concurrent_downloads': 3,
    'aria2_split': 8,
    'aria2_max_conn_per_server': 8,
    'ytdlp_audio_format': 'mp3',
    'theme': 'auto',
  },
};

Future<void> serveApiDefaults(
  HttpRequest request,
  RecordedRequest recorded,
  FakeApiServer server,
) async {
  final path = request.uri.path;
  if (path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeEvents}') {
    await server.openSse(request);
    return;
  }
  if (path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeHealth}') {
    await server.respondJson(request, healthPayload());
    return;
  }
  if (path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeSnapshot}') {
    await server.respondJson(request, snapshotPayload());
    return;
  }
  await server.respondJson(request, <String, dynamic>{});
}
