class HostState {
  const HostState({
    required this.status,
    required this.sites,
    required this.logs,
    required this.sessions,
    this.active,
    this.lastError = '',
  });

  final String status; // offline, starting, online, stopping, tunnel-down
  final List<SiteItem> sites;
  final List<LogEntry> logs;
  final List<GuestSession> sessions;
  final ActiveHost? active;
  final String lastError;

  bool get isOnline => status == 'online' || status == 'tunnel-down';
  bool get isBusy => status == 'starting' || status == 'stopping';

  factory HostState.fromJson(Map<String, dynamic> json) {
    final rawStatus =
        (json['host_status'] as String?) ?? (json['status'] as String?) ?? 'offline';
    return HostState(
      status: rawStatus.toLowerCase(),
      sites: (json['sites'] as List<dynamic>? ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(SiteItem.fromJson)
          .toList(),
      logs: (json['logs'] as List<dynamic>? ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(LogEntry.fromJson)
          .toList(),
      sessions: (json['sessions'] as List<dynamic>? ?? const [])
          .whereType<Map<String, dynamic>>()
          .map(GuestSession.fromJson)
          .toList(),
      active: json['active'] is Map<String, dynamic>
          ? ActiveHost.fromJson(json['active'] as Map<String, dynamic>)
          : null,
      lastError: json['last_error'] as String? ?? '',
    );
  }
}

class SiteItem {
  const SiteItem({
    required this.id,
    required this.name,
    required this.version,
    required this.state,
    this.maxGuests = 100,
    this.hasAdmin = false,
  });

  final String id;
  final String name;
  final String version;
  final String state; // ready, needs_recovery
  final int maxGuests;
  final bool hasAdmin;

  bool get needsRecovery => state == 'needs_recovery';

  factory SiteItem.fromJson(Map<String, dynamic> json) {
    final siteId = (json['site_id'] as String?) ?? (json['id'] as String?) ?? '';
    return SiteItem(
      id: siteId,
      name: (json['name'] as String?) ?? siteId,
      version: json['version'] as String? ?? '1.0.0',
      state: (json['status'] as String?) ?? (json['state'] as String?) ?? 'ready',
      maxGuests:
          ((json['max_sessions'] as num?) ?? (json['max_guests'] as num?))?.toInt() ?? 100,
      hasAdmin: json['has_admin'] as bool? ?? json['has_gm'] as bool? ?? false,
    );
  }
}

class ActiveHost {
  const ActiveHost({
    required this.siteId,
    required this.siteName,
    required this.mode,
    required this.runId,
    required this.joinUrl,
    this.localJoinUrl = '',
    this.adminUrl = '',
    this.activeGuests = 0,
    this.maxGuests = 100,
    this.frozen = false,
    this.storeFull = false,
    this.qrRevision = 1,
  });

  final String siteId;
  final String siteName;
  final String mode; // lan | tunnel
  final String runId;
  final String joinUrl;
  final String localJoinUrl;
  final String adminUrl;
  final int activeGuests;
  final int maxGuests;
  final bool frozen;
  final bool storeFull;
  final int qrRevision;

  bool get hasAdmin => adminUrl.isNotEmpty;

  factory ActiveHost.fromJson(Map<String, dynamic> json) {
    String adminUrl = (json['admin_url'] as String?) ?? (json['gm_url'] as String?) ?? '';
    if (adminUrl.isEmpty && json['game_master'] is Map<String, dynamic>) {
      adminUrl = (json['game_master'] as Map<String, dynamic>)['url'] as String? ?? '';
    }
    return ActiveHost(
      siteId: json['site_id'] as String? ?? '',
      siteName: json['site_name'] as String? ?? '',
      mode: json['mode'] as String? ?? 'lan',
      runId: json['run_id'] as String? ?? '',
      joinUrl: json['join_url'] as String? ?? '',
      localJoinUrl: json['local_join_url'] as String? ?? '',
      adminUrl: adminUrl,
      activeGuests: (json['active_guests'] as num?)?.toInt() ?? 0,
      maxGuests:
          ((json['max_sessions'] as num?) ?? (json['max_guests'] as num?))?.toInt() ?? 100,
      frozen: json['frozen'] as bool? ?? false,
      storeFull: json['store_full'] as bool? ?? false,
      qrRevision: (json['qr_revision'] as num?)?.toInt() ?? 1,
    );
  }
}

class GuestSession {
  const GuestSession({
    required this.id,
    required this.ip,
    this.connected = true,
  });

  final String id;
  final String ip;
  final bool connected;

  factory GuestSession.fromJson(Map<String, dynamic> json) {
    return GuestSession(
      id: (json['session_id'] as String?) ?? (json['id'] as String?) ?? '',
      ip: json['ip'] as String? ?? '',
      connected: json['connected'] as bool? ?? true,
    );
  }
}

class LogEntry {
  const LogEntry({
    required this.time,
    required this.message,
  });

  final String time;
  final String message;

  factory LogEntry.fromJson(Map<String, dynamic> json) {
    return LogEntry(
      time: json['time'] as String? ?? '',
      message: json['message'] as String? ?? '',
    );
  }
}
