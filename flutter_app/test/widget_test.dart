import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:hostnow_app/main.dart';
import 'package:hostnow_app/models/hostnow_models.dart';
import 'package:hostnow_app/services/hostnow_api.dart';

class _FakeHostNowClient implements HostNowClient {
  _FakeHostNowClient({HostState? initial})
      : state = initial ??
            const HostState(
              status: 'offline',
              sites: [
                SiteItem(
                  id: 'party-quiz',
                  name: 'Party Quiz',
                  version: '1.1.0',
                  state: 'ready',
                  maxGuests: 150,
                  hasAdmin: true,
                ),
                SiteItem(
                  id: 'event-survey',
                  name: 'Event Feedback Survey',
                  version: '1.0.0',
                  state: 'needs_recovery',
                  maxGuests: 300,
                ),
              ],
              logs: [],
              sessions: [],
            );

  HostState state;
  String? startedSiteId;
  String? startedMode;
  bool stopped = false;
  bool rotated = false;
  bool? frozenSet;

  @override
  Future<HostState> fetchState() async => state;

  @override
  Future<void> startSite(String siteId, String mode) async {
    startedSiteId = siteId;
    startedMode = mode;
    state = HostState(
      status: 'online',
      sites: state.sites,
      logs: const [LogEntry(time: '12:00:00', message: 'Host started')],
      sessions: const [GuestSession(id: 'guest-01', ip: '192.168.1.42')],
      active: ActiveHost(
        siteId: siteId,
        siteName: 'Party Quiz',
        mode: mode,
        runId: 'run_test123',
        joinUrl: 'http://192.168.1.10:8080/join?t=abc',
        localJoinUrl: 'http://127.0.0.1:8080/join?t=abc',
        adminUrl: 'http://127.0.0.1:8081/',
        activeGuests: 1,
        maxGuests: 150,
      ),
    );
  }

  @override
  Future<void> stopSite() async {
    stopped = true;
    state = HostState(
      status: 'offline',
      sites: state.sites,
      logs: state.logs,
      sessions: const [],
    );
  }

  @override
  Future<void> rotateQr() async => rotated = true;

  @override
  Future<void> setFreeze(bool frozen) async => frozenSet = frozen;

  @override
  Future<void> deleteSite(String siteId) async {}

  @override
  Future<void> revokeSession(String sessionId) async {}
}

void main() {
  testWidgets('Offline library -> Start -> Online Hero QR & Stop confirm flow',
      (WidgetTester tester) async {
    final fake = _FakeHostNowClient();
    await tester.pumpWidget(HostNowApp(client: fake, pollInterval: null));
    await tester.pumpAndSettle();

    // Offline My Sites Library
    expect(find.text('HostNow'), findsWidgets);
    expect(find.text('Party Quiz'), findsOneWidget);
    expect(find.text('Event Feedback Survey'), findsOneWidget);
    expect(find.text('Needs Recovery'), findsOneWidget);

    // Language switch EN -> TH -> EN
    await tester.tap(find.text('EN / ไทย'));
    await tester.pumpAndSettle();
    expect(find.text('โหมดการเชื่อมต่อ'), findsOneWidget);
    await tester.tap(find.text('ไทย / EN'));
    await tester.pumpAndSettle();

    // Select Cloudflare mode and Start hosting
    await tester.tap(find.text('Cloudflare (4G/5G)'));
    await tester.pumpAndSettle();
    await tester.tap(find.widgetWithIcon(FilledButton, Icons.play_arrow_rounded));
    await tester.pumpAndSettle();

    expect(fake.startedSiteId, 'party-quiz');
    expect(fake.startedMode, 'tunnel');

    // Online Hero QR View with dual role buttons (App Admin + Open as Guest)
    expect(find.text('ONLINE'), findsOneWidget);
    expect(find.text('App Admin'), findsOneWidget);
    expect(find.text('Open as Guest'), findsOneWidget);

    // Tap Stop -> shows confirm dialog because activeGuests == 1
    await tester.tap(find.text('Stop'));
    await tester.pumpAndSettle();
    expect(find.text('Stop HostNow?'), findsOneWidget);

    await tester.tap(find.text('Stop Host'));
    await tester.pumpAndSettle();
    expect(fake.stopped, isTrue);
    expect(find.text('OFFLINE'), findsOneWidget);
  });
}
