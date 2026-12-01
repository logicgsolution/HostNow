import 'package:flutter/material.dart';

import 'screens/home_screen.dart';
import 'services/hostnow_api.dart';
import 'theme/hostnow_theme.dart';

const _defaultAdminUrl = String.fromEnvironment(
  'HOSTNOW_ADMIN_URL',
  defaultValue: 'http://127.0.0.1:43123',
);
const _defaultAdminToken = String.fromEnvironment(
  'HOSTNOW_ADMIN_TOKEN',
  defaultValue: '',
);

void main() {
  runApp(const HostNowApp());
}

class HostNowApp extends StatelessWidget {
  const HostNowApp({
    super.key,
    this.client,
    this.pollInterval = const Duration(seconds: 2),
  });

  final HostNowClient? client;
  final Duration? pollInterval;

  @override
  Widget build(BuildContext context) {
    final activeClient = client ??
        HttpHostNowClient(
          baseUrl: _defaultAdminUrl,
          adminToken: _defaultAdminToken,
        );
    return MaterialApp(
      title: 'HostNow',
      debugShowCheckedModeBanner: false,
      theme: buildHostNowTheme(),
      home: HostNowHomeScreen(
        client: activeClient,
        pollInterval: pollInterval,
      ),
    );
  }
}
