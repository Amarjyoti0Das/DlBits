import 'dart:io';

import 'package:dlbits/api/client.dart';
import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/core/protocol.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/api_harness.dart';

Future<void> handleRequests(
  HttpRequest request,
  RecordedRequest recorded,
  FakeApiServer server,
) async {
  const prefix = DlBitsProtocol.apiPrefix;
  final path = request.uri.path;
  if (path == '$prefix/${DlBitsProtocol.routeHealth}') {
    await server.respondJson(request, healthPayload());
  } else if (path == '$prefix/${DlBitsProtocol.routeSnapshot}') {
    await server.respondJson(request, <String, dynamic>{
      'downloads': [downloadPayload()],
      'stats': const <String, dynamic>{'active_count': 1},
    });
  } else if (path == '$prefix/${DlBitsProtocol.routeConfig}' && request.method == 'PUT') {
    await server.respondJson(request, recorded.jsonBody);
  } else if (path == '$prefix/${DlBitsProtocol.routeDownloads}' && request.method == 'POST') {
    await server.respondJson(request, <String, dynamic>{
      'downloads': [
        <String, dynamic>{
          'id': 'aria2:new',
          'source': recorded.jsonBody[DlBitsProtocol.keyInput],
          'status': 'queued',
        },
      ],
    });
  } else if (path == '$prefix/${DlBitsProtocol.routeProbe}' && request.method == 'POST') {
    final url = asString(recorded.jsonBody['url']);
    if (url == 'plain-error') {
      await server.respondText(request, 'upstream failed', statusCode: 502);
    } else if (url == 'empty-error') {
      await server.respondText(request, '', statusCode: 500);
    } else if (url == 'array-error') {
      await server.respondJson(request, const <String>['bad'], statusCode: 400);
    } else {
      await server.respondJson(request, <String, dynamic>{
        'title': 'Sample',
        'is_playlist': false,
        'formats': [
          <String, dynamic>{
            'format_id': '137',
            'ext': 'mp4',
            'resolution': '1080p',
            'height': 1080,
          },
        ],
      });
    }
  } else if (path == '$prefix/${DlBitsProtocol.routeClear}') {
    await server.respondJson(request, const <String, dynamic>{DlBitsProtocol.keyCleared: 2});
  } else if (path == '$prefix/${DlBitsProtocol.routeRetryAll}') {
    await server.respondJson(request, const <String, dynamic>{DlBitsProtocol.keyRetried: 1});
  } else if (path == '$prefix/${DlBitsProtocol.routeDownloads}/aria2%3Aremote/${DlBitsProtocol.actionDelete}') {
    await server.respondJson(
      request,
      const <String, dynamic>{
        DlBitsProtocol.keyError: 'cannot delete files for remote external aria2 job',
      },
      statusCode: 403,
    );
  } else if (path == '$prefix/${DlBitsProtocol.routeDownloads}/aria2%3Aabc/${DlBitsProtocol.actionPause}') {
    await server.respondText(request, '');
  } else if (path == '$prefix/${DlBitsProtocol.routeDownloads}/aria2%3Aabc/${DlBitsProtocol.actionCancel}') {
    await server.respondJson(request, const <String>['ignored']);
  } else if (path == '$prefix/${DlBitsProtocol.routeDownloads}/aria2%3Aplain/${DlBitsProtocol.actionRetry}') {
    await server.respondText(request, 'retry unavailable', statusCode: 502);
  } else if (path.startsWith('$prefix/${DlBitsProtocol.routeDownloads}/')) {
    await server.respondJson(request, const <String, dynamic>{});
  } else {
    await server.respondJson(
      request,
      const <String, dynamic>{'error': 'not found'},
      statusCode: 404,
    );
  }
}

void main() {
  test('normalizes base URLs and prefixes apiPrefix', () async {
    final server = await FakeApiServer.start(handleRequests);
    addTearDown(server.close);

    final client = DlBitsClient('${server.baseUrl}///');
    addTearDown(client.close);
    expect(client.baseUrl, server.url);

    final health = await client.health();
    expect(health.version, '0.1.0');
    expect(health.authRequired, isFalse);
    expect(server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeHealth}', method: 'GET'), hasLength(1));
    expect(
      server.requests.single.header(DlBitsProtocol.headerAccept),
      DlBitsProtocol.mediaTypeJson,
    );

    final nested = DlBitsClient(' ${server.baseUrl} ');
    addTearDown(nested.close);
    expect(nested.baseUrl, server.url);
  });

  test('health and snapshot parse typed fields', () async {
    final server = await FakeApiServer.start(handleRequests);
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);

    final health = await client.health();
    expect(health.status, 'ok');
    expect(health.program, 'dlbits');
    expect(health.version, '0.1.0');
    expect(health.apiVersion, 1);
    expect(health.authRequired, isFalse);
    expect(health.bind, '127.0.0.1:7654');

    final snapshot = await client.snapshot();
    expect(snapshot.downloads.length, 1);
    expect(snapshot.downloads.first.canDeleteFiles, isTrue);
    expect(snapshot.downloads.first.etaNanos, 65000000000);
    expect(snapshot.stats.activeCount, 1);
  });

  test('add sends trimmed dir engine and serialized media options', () async {
    final server = await FakeApiServer.start(handleRequests);
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);

    final result = await client.add(
      'https://example.com/a.bin',
      dir: ' /downloads ',
      engine: 'ytdlp',
      media: const MediaOptions(
        preset: 'custom',
        formatId: '137',
        playlist: true,
        subtitles: true,
      ),
    );
    expect(result.downloads.single.id, 'aria2:new');
    expect(result.downloads.single.source, 'https://example.com/a.bin');

    final request = server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}', method: 'POST').single;
    expect(request.headers.contentType?.mimeType, DlBitsProtocol.mediaTypeJson);
    expect(request.jsonBody, <String, dynamic>{
      DlBitsProtocol.keyInput: 'https://example.com/a.bin',
      DlBitsProtocol.keyEngine: 'ytdlp',
      DlBitsProtocol.keyDir: '/downloads',
      DlBitsProtocol.keyMedia: <String, dynamic>{
        'preset': 'custom',
        'format_id': '137',
        'playlist': true,
        'subtitles': true,
      },
    });

    await client.add('https://example.com/a.bin');
    final minimal = server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}', method: 'POST').last;
    expect(minimal.jsonBody.containsKey(DlBitsProtocol.keyDir), isFalse);
    expect(minimal.jsonBody.containsKey(DlBitsProtocol.keyMedia), isFalse);
  });

  test('config probe clear and retryAll parse results', () async {
    final server = await FakeApiServer.start(handleRequests);
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);

    const config = AppConfig(downloadDir: '/downloads', aria2Split: 4);
    final saved = await client.updateConfig(config);
    expect(saved.downloadDir, '/downloads');
    expect(saved.aria2Split, 4);
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeConfig}', method: 'PUT').single.jsonBody,
      config.toJson(),
    );

    final probe = await client.probe('https://example.com/watch');
    expect(probe.title, 'Sample');
    expect(probe.formats.single.label, '137 1080p mp4 (video only)');
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeProbe}', method: 'POST').single.jsonBody,
      <String, dynamic>{DlBitsProtocol.keyUrl: 'https://example.com/watch'},
    );

    expect(await client.clear(DlBitsProtocol.clearScopeAll), 2);
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeClear}', method: 'POST').single.jsonBody,
      const <String, dynamic>{DlBitsProtocol.keyScope: DlBitsProtocol.clearScopeAll},
    );
    expect(await client.retryAll(), 1);
    expect(server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeRetryAll}', method: 'POST'), hasLength(1));
  });

  test('action endpoints encode ids and send expected bodies', () async {
    final server = await FakeApiServer.start(handleRequests);
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);

    await client.pause('aria2:abc');
    await client.resume('aria2:abc');
    await client.cancel('aria2:abc');
    await client.retry('aria2:abc');
    await client.setPriority('aria2:abc', -1);
    await client.delete('aria2:abc', deleteFiles: true);

    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/aria2%3Aabc/${DlBitsProtocol.actionPause}', method: 'POST'),
      hasLength(1),
    );
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/aria2%3Aabc/${DlBitsProtocol.actionResume}', method: 'POST'),
      hasLength(1),
    );
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/aria2%3Aabc/${DlBitsProtocol.actionCancel}', method: 'POST'),
      hasLength(1),
    );
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/aria2%3Aabc/${DlBitsProtocol.actionRetry}', method: 'POST'),
      hasLength(1),
    );
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/aria2%3Aabc/${DlBitsProtocol.actionPriority}', method: 'POST').single
          .jsonBody,
      const <String, dynamic>{DlBitsProtocol.keyDelta: -1},
    );
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/aria2%3Aabc/${DlBitsProtocol.actionDelete}', method: 'POST').single
          .jsonBody,
      const <String, dynamic>{DlBitsProtocol.keyDeleteFiles: true},
    );
  });

  test('ApiException extracts JSON error and falls back for other bodies',
      () async {
    final server = await FakeApiServer.start(handleRequests);
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);

    await expectLater(
      client.delete('aria2:remote', deleteFiles: true),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 403)
            .having(
              (e) => e.message,
              'message',
              'cannot delete files for remote external aria2 job',
            ),
      ),
    );
    try {
      await client.delete('aria2:remote', deleteFiles: true);
      fail('expected ApiException');
    } on ApiException catch (e) {
      expect(e.toString(), 'cannot delete files for remote external aria2 job');
    }

    await expectLater(
      client.probe('plain-error'),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 502)
            .having((e) => e.message, 'message', 'upstream failed'),
      ),
    );
    await expectLater(
      client.probe('empty-error'),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 500)
            .having((e) => e.message, 'message', 'request failed'),
      ),
    );
    await expectLater(
      client.probe('array-error'),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 400)
            .having((e) => e.message, 'message', '["bad"]'),
      ),
    );
    await expectLater(
      client.retry('aria2:plain'),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 502)
            .having((e) => e.message, 'message', 'retry unavailable'),
      ),
    );
  });

  test('probe and add timeouts exceed connectTimeout', () {
    expect(DlBitsClient.probeTimeout, greaterThan(DlBitsClient.connectTimeout));
    expect(DlBitsClient.addTimeout, greaterThan(DlBitsClient.connectTimeout));
  });
}
