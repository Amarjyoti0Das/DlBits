import 'package:dlbits/api/client.dart';
import 'package:dlbits/core/protocol.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/api_harness.dart';

void main() {
  test('events parses JSON error payloads on failed handshake', () async {
    final server = await FakeApiServer.start((request, recorded, api) async {
      await api.respondJson(
        request,
        const <String, dynamic>{'error': 'unauthorized'},
        statusCode: 401,
      );
    });
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);

    await expectLater(
      client.events().toList(),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 401)
            .having((e) => e.message, 'message', 'unauthorized'),
      ),
    );
  });

  test('events falls back to default message on empty error body', () async {
    final server = await FakeApiServer.start((request, recorded, api) async {
      await api.respondText(request, '   ', statusCode: 503);
    });
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);

    await expectLater(
      client.events().toList(),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 503)
            .having((e) => e.message, 'message', 'stream failed'),
      ),
    );
  });

  test('requests parse JSON error payloads and trim plain text errors', () async {
    final server = await FakeApiServer.start((request, recorded, api) async {
      if (request.uri.path == '${DlBitsProtocol.apiPrefix}/${DlBitsProtocol.routeHealth}') {
        await api.respondJson(
          request,
          const <String, dynamic>{'error': 'bad token'},
          statusCode: 403,
        );
      } else {
        await api.respondText(request, '  gateway timeout  \n', statusCode: 504);
      }
    });
    addTearDown(server.close);
    final client = DlBitsClient(server.baseUrl);
    addTearDown(client.close);

    await expectLater(
      client.health(),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 403)
            .having((e) => e.message, 'message', 'bad token'),
      ),
    );

    await expectLater(
      client.snapshot(),
      throwsA(
        isA<ApiException>()
            .having((e) => e.statusCode, 'statusCode', 504)
            .having((e) => e.message, 'message', 'gateway timeout'),
      ),
    );
  });
}
