import 'dart:io';

import 'package:dlbits/api/client.dart';
import 'package:dlbits/core/protocol.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/api_harness.dart';

Future<void> handleAuth(
  HttpRequest request,
  RecordedRequest recorded,
  FakeApiServer server,
) async {
  if (recorded.header(DlBitsProtocol.headerAuthorization) != '${DlBitsProtocol.authSchemeBearer} secret') {
    if (request.uri.path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeEvents}') {
      await server.respondText(request, 'unauthorized', statusCode: 401);
    } else {
      await server.respondJson(
        request,
        const <String, dynamic>{DlBitsProtocol.keyError: 'unauthorized'},
        statusCode: 401,
      );
    }
    return;
  }
  if (request.uri.path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeEvents}') {
    request.response.write('event: snapshot\ndata: {"status":"ok"}\n\n');
    await request.response.close();
    return;
  }
  await server.respondJson(request, healthPayload());
}

void main() {
  test('sends Bearer token on JSON requests and the SSE stream', () async {
    final server = await FakeApiServer.start(handleAuth);
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl, token: 'secret');
    addTearDown(client.close);

    await client.health();
    await client.snapshot();
    await client.add('https://example.com/a.bin');
    final events = await client.events().toList();

    expect(server.requests, hasLength(4));
    expect(
      server.requests.every((entry) => entry.header(DlBitsProtocol.headerAuthorization) == '${DlBitsProtocol.authSchemeBearer} secret'),
      isTrue,
    );
    expect(
      server.requests.take(3).every((entry) => entry.header(DlBitsProtocol.headerAccept) == DlBitsProtocol.mediaTypeJson),
      isTrue,
    );
    expect(server.requests.last.header(DlBitsProtocol.headerAccept), DlBitsProtocol.mediaTypeEventStream);
    expect(events.single.event, DlBitsProtocol.sseEventSnapshot);
    expect(events.single.data['status'], 'ok');
  });

  test('omits Authorization header when token is empty', () async {
    final server = await FakeApiServer.start((request, recorded, api) async {
      await api.respondJson(request, healthPayload());
    });
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);

    final health = await client.health();
    expect(health.status, 'ok');
    final request = server.route('${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeHealth}', method: 'GET').single;
    expect(request.header(DlBitsProtocol.headerAuthorization), isNull);
    expect(request.header(DlBitsProtocol.headerAccept), DlBitsProtocol.mediaTypeJson);
  });

  test('surfaces 401 errors for JSON requests and the SSE stream', () async {
    final server = await FakeApiServer.start(handleAuth);
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl, token: 'wrong');
    addTearDown(client.close);

    await expectLater(
      client.health(),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 401)
            .having((e) => e.toString(), 'message', 'unauthorized'),
      ),
    );
    await expectLater(
      client.events().toList(),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 401)
            .having((e) => e.message, 'message', 'unauthorized'),
      ),
    );
    expect(server.requests, hasLength(2));
  });
}
