import 'dart:convert';

import 'package:dlbits/api/client.dart';
import 'package:dlbits/api/models_config.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/api_harness.dart';

void main() {
  group('parseSseLines', () {
    test('ignores comments and retry fields and keeps multiline data', () {
      final events = parseSseLines([
        ': keepalive',
        'retry: 1000',
        'event: snapshot',
        'data: {"a":1}',
        '',
        'event: log',
        'data: {"text":',
        'data: "first\\nsecond"}',
        '',
      ]);
      expect(events.length, 2);
      expect(events.first.event, 'snapshot');
      expect(events.first.data['a'], 1);
      expect(events.last.event, 'log');
      expect(events.last.data['text'], 'first\nsecond');
    });

    test('flushes a trailing event terminated by EOF', () {
      final events = parseSseLines([
        'event: log',
        'data: {"id":"aria2:abc","lines":["last"]}',
      ]);
      expect(events.length, 1);
      expect(events.single.event, 'log');
      expect(asStringList(events.single.data['lines']), ['last']);
    });

    test('strips CRLF endings and resets event name to message', () {
      final events = parseSseLines([
        'event: log\r',
        'data: {"id":"a"}\r',
        '\r',
        'data: {"id":"b"}',
        '',
      ]);
      expect(events.map((e) => e.event), ['log', 'message']);
      expect(events.first.data['id'], 'a');
      expect(events.last.data['id'], 'b');
    });

    test('turns malformed or non-object JSON into empty data', () {
      final events = parseSseLines([
        'event: snapshot',
        'data: not json',
        '',
        'event: snapshot',
        'data: [1, 2, 3]',
        '',
        'event: log',
        'data:    {"ok": true}   ',
        '',
      ]);
      expect(events.map((e) => e.event), ['snapshot', 'snapshot', 'log']);
      expect(events[0].data, isEmpty);
      expect(events[1].data, isEmpty);
      expect(events[2].data['ok'], isTrue);
    });

    test('does not emit empty events for comments and blank lines', () {
      expect(
        parseSseLines([': heartbeat', '', 'event: log', '', '']),
        isEmpty,
      );
    });
  });

  test('client.events yields streamed snapshot log and EOF events', () async {
    final server = await FakeApiServer.start((request, recorded, api) async {
      await api.openSse(request);
    });
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);
    final collector = EventCollector(client.events());
    addTearDown(collector.close);

    final snapshot = <String, dynamic>{
      'downloads': [downloadPayload()],
      'stats': const <String, dynamic>{'active_count': 1, 'download_speed': 2048},
      'health': const <String, dynamic>{'aria2_available': true},
      'config': const <String, dynamic>{'download_dir': '/downloads'},
    };
    await server.pushSse('event: snapshot\ndata: ${jsonEncode(snapshot)}\n\n');
    final first = await collector.next();
    expect(first.event, 'snapshot');
    expect(asInt(asMap(first.data['stats'])['active_count']), 1);
    expect(asBool(asMap(first.data['health'])['aria2_available']), isTrue);

    await server.pushSse(
      ': keepalive\r\nevent: log\r\ndata: ${jsonEncode(<String, dynamic>{'id': 'aria2:abc', 'lines': ['line 2']})}\r\n\r\n',
    );
    final second = await collector.next();
    expect(second.event, 'log');
    expect(asStringList(second.data['lines']), ['line 2']);

    await server.pushSse('event: log\ndata: {"id":"aria2:abc","lines":["tail"]}');
    await server.finishSse();
    final third = await collector.next();
    expect(third.event, 'log');
    expect(asStringList(third.data['lines']), ['tail']);
    await expectLater(collector.next(), throwsA(isA<StateError>()));
  });

  test('client.events resets pending buffer between consecutive SSE events', () async {
    final server = await FakeApiServer.start((request, recorded, api) async {
      await api.openSse(request);
    });
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);
    final collector = EventCollector(client.events());
    addTearDown(collector.close);

    await server.pushSse(
      'event: snapshot\ndata: {"downloads":[]}\n\n'
      ': keepalive\n\n'
      'event: log\ndata: {"id":"aria2:abc","lines":["one"]}\n\n'
      'event: log\ndata: {"id":"aria2:abc","lines":["two"]}\n\n',
    );
    final events = [await collector.next(), await collector.next(), await collector.next()];
    await server.finishSse();
    expect(events.map((e) => e.event), ['snapshot', 'log', 'log']);
    expect(asStringList(events[1].data['lines']), ['one']);
    expect(asStringList(events[2].data['lines']), ['two']);
  });

  test('client.events throws ApiException for failed stream handshake', () async {
    final server = await FakeApiServer.start((request, recorded, api) async {
      await api.respondText(request, 'stream unavailable', statusCode: 503);
    });
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);

    await expectLater(
      client.events().toList(),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 503)
            .having((e) => e.message, 'message', 'stream unavailable'),
      ),
    );
  });
}
