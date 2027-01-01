import 'dart:async';
import 'dart:convert';

import 'package:dlbits/api/client.dart';
import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/core/protocol.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/state/download_list_filter.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/api_harness.dart';

void main() {
  test('controller applies SSE snapshot health and incremental log events',
      () async {
    final payload = <String, dynamic>{
      'status': 'ok',
      'version': '0.1.0',
      'downloads': [downloadPayload(logTail: const <String>['line 1'])],
      'stats': const <String, dynamic>{'active_count': 1},
      'health': const <String, dynamic>{'aria2_available': true},
      'config': const <String, dynamic>{'download_dir': '/downloads'},
    };

    final server = await FakeApiServer.start((request, recorded, api) async {
      if (request.uri.path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeEvents}') {
        await api.openSse(request);
        return;
      }
      await api.respondJson(request, payload);
    });
    addTearDown(server.close);

    final controller = createController(server);
    await controller.connectRemote(server.url);
    expect(controller.status, ConnectionStatus.connected);
    expect(controller.snapshot!.downloads.single.logTail, ['line 1']);

    await server.pushSse(
      'event: job.log\ndata: ${jsonEncode(<String, dynamic>{'job_id': 'aria2:abc', 'payload': <String, dynamic>{'id': 'aria2:abc', 'lines': ['line 2']}})}\n\n',
    );
    await waitForController(
      controller,
      () => controller.snapshot!.downloads.single.logTail.length == 2,
      description: 'first log append',
    );
    expect(controller.snapshot!.downloads.single.logTail, ['line 1', 'line 2']);

    await server.pushSse(
      'event: job.log\ndata: ${jsonEncode(<String, dynamic>{'job_id': 'aria2:abc', 'payload': <String, dynamic>{'id': 'aria2:abc', 'lines': ['line 2']}})}\n\n',
    );
    await waitForController(
      controller,
      () => controller.snapshot!.downloads.single.logTail.length == 3,
      description: 'second log append',
    );
    expect(controller.snapshot!.downloads.single.logTail, [
      'line 1',
      'line 2',
      'line 2',
    ]);

    final next = <String, dynamic>{
      ...payload,
      'downloads': [
        <String, dynamic>{
          ...payload['downloads'][0] as Map<String, dynamic>,
          'log_tail': const <String>['line 1', 'line 2', 'line 2', 'line 3'],
        },
      ],
      'health': const <String, dynamic>{
        'aria2_available': false,
        'ffmpeg_available': true,
      },
    };
    await server.pushSse('event: snapshot\ndata: ${jsonEncode(next)}\n\n');
    await waitForController(
      controller,
      () => controller.snapshot!.health.ffmpegAvailable,
      description: 'snapshot health update',
    );
    expect(controller.snapshot!.downloads.single.logTail.last, 'line 3');
  });

  test('controller caps appended log tail at maxLogTailLines', () async {
    final server = await FakeApiServer.start(serveApiDefaults);
    addTearDown(server.close);
    final controller = createController(server);
    await controller.connectRemote(server.url);

    final lines = List<String>.generate(60, (index) => 'line $index');
    await server.pushSse(
      'event: job.log\ndata: ${jsonEncode(<String, dynamic>{'job_id': 'aria2:abc', 'payload': <String, dynamic>{'id': 'aria2:abc', 'lines': lines}})}\n\n',
    );
    await waitForController(
      controller,
      () =>
          controller.snapshot!.downloads.first.logTail.length ==
          DlBitsController.maxLogTailLines,
      description: 'log tail cap',
    );
    final tail = controller.snapshot!.downloads.first.logTail;
    expect(tail.first, 'line 10');
    expect(tail.last, 'line 59');
  });

  test('visibleDownloads and selectedDownload reflect tab and query', () async {
    final server = await FakeApiServer.start(serveApiDefaults);
    addTearDown(server.close);
    final controller = createController(server);
    await controller.connectRemote(server.url);

    expect(
      controller.visibleDownloads().map((e) => e.id),
      ['aria2:abc', 'ytdlp:done'],
    );
    controller.setTab(1);
    expect(controller.visibleDownloads().map((e) => e.id), ['aria2:abc']);
    controller.setTab(3);
    expect(controller.visibleDownloads().map((e) => e.id), ['ytdlp:done']);
    controller.setQuery('B.ZIP');
    expect(controller.visibleDownloads().single.id, 'ytdlp:done');
    controller.setQuery('missing');
    expect(controller.visibleDownloads(), isEmpty);

    controller.setTab(0);
    controller.setQuery('example.com');
    expect(controller.visibleDownloads(), hasLength(2));
    controller.setQuery('');

    controller.select('aria2:abc');
    expect(controller.selectedDownload()?.id, 'aria2:abc');
    controller.select('unknown');
    expect(controller.selectedDownload(), isNull);
    controller.select(null);
    expect(controller.selectedDownload(), isNull);

    final active = DownloadItem.fromJson(<String, dynamic>{
      'id': 'a',
      'status': 'active',
    });
    final failed = DownloadItem.fromJson(<String, dynamic>{
      'id': 'f',
      'status': 'failed',
    });
    expect(controller.matchesTab(0, active), isTrue);
    expect(controller.matchesTab(1, active), isTrue);
    expect(controller.matchesTab(2, active), isFalse);
    expect(controller.matchesTab(3, active), isFalse);
    expect(controller.matchesTab(4, active), isFalse);
    expect(controller.matchesTab(4, failed), isTrue);
    expect(controller.matchesTab(9, active), isFalse);
    expect(controller.matchesTab(9, failed), isTrue);
  });

  test('run reports disconnected state and refreshes snapshot after actions',
      () async {
    final server = await FakeApiServer.start((request, recorded, api) async {
      if (request.uri.path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/aria2%3Aabc/${DlBitsProtocol.actionPause}') {
        await api.respondJson(request, const <String, dynamic>{});
        return;
      }
      await serveApiDefaults(request, recorded, api);
    });
    addTearDown(server.close);
    final controller = createController(server);

    expect(await controller.pause('aria2:abc'), isFalse);
    expect(controller.error, 'not connected');

    await controller.connectRemote(server.url);
    expect(controller.error, isNull);
    expect(await controller.pause('aria2:abc'), isTrue);
    expect(controller.error, isNull);
    expect(server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeSnapshot}'), hasLength(2));

    final failed = await controller.run<int>(
      (client) async => throw ApiException(500, 'boom'),
    );
    expect(failed, isNull);
    expect(controller.error, 'boom');
  });

  test('connectRemote trims URL carries token and rejects empty URL',
      () async {
    final server = await FakeApiServer.start(serveApiDefaults);
    addTearDown(server.close);
    final controller = createController(server);

    await controller.connectRemote('   ');
    expect(controller.status, ConnectionStatus.disconnected);
    expect(controller.error, 'server URL cannot be empty');

    await controller.connectRemote('  ${server.url}  ', token: 'secret');
    expect(controller.status, ConnectionStatus.connected);
    expect(controller.url, server.url);
    expect(controller.token, 'secret');
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeHealth}', method: 'GET').single
          .header(DlBitsProtocol.headerAuthorization),
      '${DlBitsProtocol.authSchemeBearer} secret',
    );
  });

  test('connectRemote treats 401 as a permanent auth failure', () async {
    final server = await FakeApiServer.start((request, recorded, api) async {
      await api.respondJson(
        request,
        const <String, dynamic>{'error': 'unauthorized'},
        statusCode: 401,
      );
    });
    addTearDown(server.close);
    final controller = createController(server);

    await controller.connectRemote(server.url, token: 'bad');
    expect(controller.status, ConnectionStatus.disconnected);
    expect(controller.error, 'connect failed: unauthorized');
    expect(controller.url, server.url);
  });

  test('connectRemote resumes paused and retries failed interrupted jobs',
      () async {
    var snapshotCalls = 0;
    final server = await FakeApiServer.start((request, recorded, api) async {
      if (request.uri.path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeEvents}') {
        await api.openSse(request);
        return;
      }
      if (request.uri.path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/ytdlp%3Apaused/${DlBitsProtocol.actionResume}' ||
          request.uri.path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/aria2%3Afailed/${DlBitsProtocol.actionRetry}') {
        await api.respondJson(request, const <String, dynamic>{'ok': true});
        return;
      }
      if (request.uri.path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeSnapshot}') {
        snapshotCalls++;
        final statusAfter = snapshotCalls > 1 ? 'active' : null;
        await api.respondJson(request, <String, dynamic>{
          'downloads': [
            downloadPayload(
              id: 'ytdlp:paused',
              status: statusAfter ?? 'paused',
            ),
            downloadPayload(
              id: 'aria2:failed',
              status: statusAfter ?? 'failed',
            ),
            downloadPayload(
              id: 'ytdlp:manual-pause',
              status: 'paused',
            ),
          ],
          'stats': <String, dynamic>{'active_count': snapshotCalls > 1 ? 2 : 0},
          'health': const <String, dynamic>{'aria2_available': true},
          'config': const <String, dynamic>{'download_dir': '/downloads'},
        });
        return;
      }
      await serveApiDefaults(request, recorded, api);
    });
    addTearDown(server.close);

    final controller = createController(server);
    await controller.connectRemote(
      server.url,
      mode: ConnectionMode.localManaged,
      resumeJobIds: const <String>['ytdlp:paused', 'aria2:failed'],
    );

    expect(controller.status, ConnectionStatus.connected);
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/ytdlp%3Apaused/${DlBitsProtocol.actionResume}', method: 'POST'),
      hasLength(1),
    );
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/aria2%3Afailed/${DlBitsProtocol.actionRetry}', method: 'POST'),
      hasLength(1),
    );
    expect(
      server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeDownloads}/ytdlp%3Amanual-pause/${DlBitsProtocol.actionResume}',
          method: 'POST'),
      isEmpty,
    );
    expect(controller.snapshot!.find('ytdlp:paused')?.status, 'active');
    expect(controller.snapshot!.find('aria2:failed')?.status, 'active');
    expect(controller.snapshot!.find('ytdlp:manual-pause')?.status, 'paused');
  });

  test('run ignores stale completion after dispose', () async {
    final gate = Completer<void>();
    final server = await FakeApiServer.start((request, recorded, api) async {
      if (request.uri.path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeEvents}') {
        await api.openSse(request);
        return;
      }
      await serveApiDefaults(request, recorded, api);
    });
    addTearDown(server.close);

    final controller = DlBitsController(
      clientFactory: (url, {String token = ''}) =>
          DlBitsClient(url, token: token),
    );
    await controller.connectRemote(server.url);
    await server.waitForRequest('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeEvents}');
    final pending = controller.run<bool>((_) async {
      await gate.future;
      throw StateError('late error');
    });
    controller.dispose();
    gate.complete();
    final result = await pending;
    expect(result, isNull);
    expect(controller.error, isNull);
  });

  test('DlBitsController sorts visibleDownloads by field and direction', () {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    controller.snapshot = Snapshot(downloads: const <DownloadItem>[
      DownloadItem(
        id: 'a',
        source: 'https://example.com/z',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'Zeta',
        dir: '/downloads',
        progress: 20,
        downloadSpeed: 100,
        totalBytes: 500,
        status: JobStatus.active,
      ),
      DownloadItem(
        id: 'b',
        source: 'https://example.com/a',
        sourceKind: 'http',
        engine: 'aria2',
        title: 'Alpha',
        dir: '/downloads',
        progress: 80,
        downloadSpeed: 500,
        totalBytes: 100,
        status: JobStatus.active,
      ),
    ]);

    controller.setSortField(DownloadSortField.title);
    expect(controller.visibleDownloads().map((e) => e.id).toList(), <String>['b', 'a']);
    controller.toggleSortDirection();
    expect(controller.visibleDownloads().map((e) => e.id).toList(), <String>['a', 'b']);

    controller.setSortField(DownloadSortField.progress);
    expect(controller.visibleDownloads().map((e) => e.id).toList(), <String>['b', 'a']);
    controller.setSortField(DownloadSortField.size);
    expect(controller.visibleDownloads().map((e) => e.id).toList(), <String>['a', 'b']);
  });
}
