import 'dart:convert';
import 'dart:io';
import 'package:flutter_test/flutter_test.dart';
import 'package:hostnow_app/services/hostnow_api.dart';

void main() {
  test('HttpHostNowClient matches Go Core Admin API header, routes, and payload',
      () async {
    const expectedToken = 'test-system-token-123';
    final recorded = <String>[];

    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    addTearDown(() => server.close(force: true));

    server.listen((HttpRequest req) async {
      final token = req.headers.value('X-HostNow-System-Token');
      if (token != expectedToken) {
        req.response
          ..statusCode = HttpStatus.forbidden
          ..write(jsonEncode({'error': 'invalid System Control Token'}));
        await req.response.close();
        return;
      }

      recorded.add('${req.method} ${req.uri.path}');
      req.response.headers.contentType = ContentType.json;

      if (req.method == 'GET' && req.uri.path == '/api/admin/state') {
        req.response.write(jsonEncode({
          'host_status': 'online',
          'sites': [
            {
              'site_id': 'party-quiz',
              'name': 'Party Quiz',
              'version': '1.2.0',
              'status': 'ready',
              'max_sessions': 150,
            }
          ],
          'active': {
            'site_id': 'party-quiz',
            'site_name': 'Party Quiz',
            'run_id': 'run_abc',
            'mode': 'lan',
            'join_url': 'http://192.168.1.5:8080/join?t=xyz',
            'local_join_url': 'http://127.0.0.1:8080/join?t=xyz',
            'active_guests': 2,
            'max_sessions': 150,
            'frozen': false,
            'store_full': true,
            'qr_revision': 3,
          },
          'sessions': [
            {'session_id': 'sess-1', 'ip': '192.168.1.20', 'connected': true}
          ],
          'logs': [
            {'time': '10:00:00', 'message': 'Started'}
          ],
        }));
      } else {
        req.response.write(jsonEncode({'ok': true}));
      }
      await req.response.close();
    });

    final client = HttpHostNowClient(
      baseUrl: 'http://127.0.0.1:${server.port}',
      adminToken: expectedToken,
    );

    final state = await client.fetchState();
    expect(state.status, 'online');
    expect(state.sites.single.id, 'party-quiz');
    expect(state.sites.single.maxGuests, 150);
    expect(state.active?.storeFull, isTrue);
    expect(state.sessions.single.id, 'sess-1');

    await client.startSite('party-quiz', 'lan');
    await client.rotateQr();
    await client.setFreeze(true);
    await client.revokeSession('sess-1');
    await client.deleteSite('party-quiz');
    await client.stopSite();

    expect(recorded, [
      'GET /api/admin/state',
      'POST /api/admin/start',
      'POST /api/admin/rotate',
      'POST /api/admin/freeze',
      'POST /api/admin/sessions/kick',
      'DELETE /api/admin/sites/party-quiz',
      'POST /api/admin/stop',
    ]);
  });
}
