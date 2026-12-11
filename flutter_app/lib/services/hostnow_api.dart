import 'dart:convert';
import 'package:http/http.dart' as http;

import '../models/hostnow_models.dart';

abstract class HostNowClient {
  Future<HostState> fetchState();
  Future<void> startSite(String siteId, String mode);
  Future<void> stopSite();
  Future<void> rotateQr();
  Future<void> setFreeze(bool frozen);
  Future<void> deleteSite(String siteId);
  Future<void> revokeSession(String sessionId);
}

/// HTTP client talking strictly to the localhost Go Core Admin API.
/// Matches core/internal/adminui/server.go (X-HostNow-System-Token).
class HttpHostNowClient implements HostNowClient {
  HttpHostNowClient({
    required this.baseUrl,
    required this.adminToken,
    http.Client? httpClient,
  }) : _http = httpClient ?? http.Client();

  static const String systemTokenHeader = 'X-HostNow-System-Token';

  final String baseUrl;
  final String adminToken;
  final http.Client _http;

  Map<String, String> get _headers => {
        'Content-Type': 'application/json',
        if (adminToken.isNotEmpty) systemTokenHeader: adminToken,
      };

  Uri _uri(String path) => Uri.parse('${baseUrl.replaceAll(RegExp(r'/+$'), '')}$path');

  @override
  Future<HostState> fetchState() async {
    final res = await _http.get(_uri('/api/admin/state'), headers: _headers);
    if (res.statusCode < 200 || res.statusCode >= 300) {
      throw Exception('Failed to load state (${res.statusCode})');
    }
    return HostState.fromJson(jsonDecode(res.body) as Map<String, dynamic>);
  }

  @override
  Future<void> startSite(String siteId, String mode) async {
    await _post('/api/admin/start', {'site_id': siteId, 'mode': mode});
  }

  @override
  Future<void> stopSite() async {
    await _post('/api/admin/stop', const {});
  }

  @override
  Future<void> rotateQr() async {
    await _post('/api/admin/rotate', const {});
  }

  @override
  Future<void> setFreeze(bool frozen) async {
    await _post('/api/admin/freeze', {'frozen': frozen});
  }

  @override
  Future<void> deleteSite(String siteId) async {
    final res = await _http.delete(
      _uri('/api/admin/sites/${Uri.encodeComponent(siteId)}'),
      headers: _headers,
    );
    _checkStatus(res);
  }

  @override
  Future<void> revokeSession(String sessionId) async {
    await _post('/api/admin/sessions/kick', {'session_id': sessionId});
  }

  Future<void> _post(String path, Map<String, dynamic> body) async {
    final res = await _http.post(
      _uri(path),
      headers: _headers,
      body: jsonEncode(body),
    );
    _checkStatus(res);
  }

  void _checkStatus(http.Response res) {
    if (res.statusCode < 200 || res.statusCode >= 300) {
      String msg = 'Request failed (${res.statusCode})';
      try {
        final decoded = jsonDecode(res.body);
        if (decoded is Map<String, dynamic> && decoded['error'] is String) {
          msg = decoded['error'] as String;
        }
      } catch (_) {}
      throw Exception(msg);
    }
  }
}
