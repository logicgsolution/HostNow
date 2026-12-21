import 'dart:async';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:qr_flutter/qr_flutter.dart';

import '../models/hostnow_models.dart';
import '../services/hostnow_api.dart';
import '../theme/hostnow_theme.dart';

class HostNowHomeScreen extends StatefulWidget {
  const HostNowHomeScreen({
    super.key,
    required this.client,
    this.pollInterval = const Duration(seconds: 2),
    this.onOpenExternalUrl,
  });

  final HostNowClient client;
  final Duration? pollInterval;
  final Future<void> Function(String url)? onOpenExternalUrl;

  @override
  State<HostNowHomeScreen> createState() => _HostNowHomeScreenState();
}

class _HostNowHomeScreenState extends State<HostNowHomeScreen> {
  HostState? _state;
  String? _selectedSiteId;
  String _mode = 'lan'; // lan | tunnel
  String _lang = 'en'; // en | th
  bool _loading = true;
  bool _busyAction = false;
  String? _error;
  Timer? _pollTimer;

  String t(String en, String th) => _lang == 'th' ? th : en;

  @override
  void initState() {
    super.initState();
    _refresh();
    if (widget.pollInterval != null) {
      _pollTimer = Timer.periodic(widget.pollInterval!, (_) => _refresh(silent: true));
    }
  }

  @override
  void dispose() {
    _pollTimer?.cancel();
    super.dispose();
  }

  Future<void> _refresh({bool silent = false}) async {
    if (!silent) {
      setState(() {
        _loading = true;
        _error = null;
      });
    }
    try {
      final next = await widget.client.fetchState();
      if (!mounted) return;
      setState(() {
        _state = next;
        _loading = false;
        _error = null;
        if (_selectedSiteId == null ||
            !next.sites.any((s) => s.id == _selectedSiteId)) {
          _selectedSiteId = next.sites.isNotEmpty ? next.sites.first.id : null;
        }
      });
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _loading = false;
        _error = err.toString().replaceFirst('Exception: ', '');
      });
    }
  }

  Future<void> _runAction(Future<void> Function() action, {String? successMsg}) async {
    if (_busyAction) return;
    setState(() => _busyAction = true);
    try {
      await action();
      await _refresh(silent: true);
      if (mounted && successMsg != null) {
        _showSnack(successMsg);
      }
    } catch (err) {
      if (mounted) {
        _showSnack(err.toString().replaceFirst('Exception: ', ''));
      }
    } finally {
      if (mounted) setState(() => _busyAction = false);
    }
  }

  void _showSnack(String message) {
    ScaffoldMessenger.of(context)
      ..hideCurrentSnackBar()
      ..showSnackBar(
        SnackBar(
          content: Text(message),
          behavior: SnackBarBehavior.floating,
          backgroundColor: HostNowColors.surfaceElevated,
        ),
      );
  }

  Future<void> _copyText(String value, String label) async {
    await Clipboard.setData(ClipboardData(text: value));
    if (mounted) _showSnack(label);
  }

  Future<void> _openUrl(String url, String roleLabel) async {
    if (widget.onOpenExternalUrl != null) {
      await widget.onOpenExternalUrl!(url);
      return;
    }
    await _copyText(url, '$roleLabel: $url');
  }

  Future<void> _confirmStop(ActiveHost active) async {
    if (active.activeGuests > 0) {
      final ok = await showDialog<bool>(
        context: context,
        builder: (ctx) => AlertDialog(
          title: Text(t('Stop HostNow?', 'หยุดโฮสต์ HostNow?')),
          content: Text(
            t(
              '${active.activeGuests} guest(s) are currently connected. Stopping will disconnect everyone and end this run.',
              'มีผู้เข้าร่วมเชื่อมต่ออยู่ ${active.activeGuests} คน การหยุดจะตัดการเชื่อมต่อทุกคนและจบรอบนี้',
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(ctx, false),
              child: Text(t('Cancel', 'ยกเลิก')),
            ),
            FilledButton(
              style: FilledButton.styleFrom(backgroundColor: HostNowColors.danger),
              onPressed: () => Navigator.pop(ctx, true),
              child: Text(t('Stop Host', 'หยุดโฮสต์')),
            ),
          ],
        ),
      );
      if (ok != true) return;
    }
    await _runAction(
      () => widget.client.stopSite(),
      successMsg: t('Host stopped.', 'หยุดโฮสต์แล้ว'),
    );
  }

  Future<void> _confirmDelete(SiteItem site) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(t('Delete Mini App?', 'ลบ Mini App นี้?')),
        content: Text(
          t(
            'Remove "${site.name}" and its local data (store.db)? This cannot be undone.',
            'ลบ "${site.name}" พร้อมข้อมูลทั้งหมด (store.db)? การดำเนินการนี้ไม่สามารถย้อนกลับได้',
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(t('Cancel', 'ยกเลิก')),
          ),
          FilledButton(
            style: FilledButton.styleFrom(backgroundColor: HostNowColors.danger),
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(t('Delete', 'ลบ')),
          ),
        ],
      ),
    );
    if (ok != true) return;
    await _runAction(
      () => widget.client.deleteSite(site.id),
      successMsg: t('Deleted ${site.name}.', 'ลบ ${site.name} แล้ว'),
    );
  }

  void _showFullscreenQr(ActiveHost active) {
    showDialog<void>(
      context: context,
      barrierColor: Colors.black.withValues(alpha: 0.92),
      builder: (ctx) => Dialog(
        backgroundColor: Colors.transparent,
        insetPadding: const EdgeInsets.all(20),
        child: GestureDetector(
          onTap: () => Navigator.pop(ctx),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                active.siteName,
                style: const TextStyle(
                  fontSize: 20,
                  fontWeight: FontWeight.w700,
                  color: HostNowColors.text,
                ),
              ),
              const SizedBox(height: 16),
              Container(
                padding: const EdgeInsets.all(20),
                decoration: BoxDecoration(
                  color: Colors.white,
                  borderRadius: BorderRadius.circular(24),
                ),
                child: QrImageView(
                  data: active.joinUrl,
                  size: 280,
                  backgroundColor: Colors.white,
                ),
              ),
              const SizedBox(height: 14),
              Text(
                active.joinUrl,
                textAlign: TextAlign.center,
                style: const TextStyle(color: HostNowColors.accent, fontSize: 13),
              ),
              const SizedBox(height: 16),
              OutlinedButton(
                onPressed: () => Navigator.pop(ctx),
                child: Text(t('Close', 'ปิด')),
              ),
            ],
          ),
        ),
      ),
    );
  }

  void _showSessionsSheet(HostState state) {
    showModalBottomSheet<void>(
      context: context,
      backgroundColor: HostNowColors.surface,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(22)),
      ),
      builder: (ctx) => Padding(
        padding: const EdgeInsets.fromLTRB(20, 16, 20, 24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              t('Active Guests (${state.sessions.length})',
                  'ผู้เข้าร่วมที่เชื่อมต่อ (${state.sessions.length})'),
              style: const TextStyle(fontSize: 17, fontWeight: FontWeight.w700),
            ),
            const SizedBox(height: 12),
            if (state.sessions.isEmpty)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 18),
                child: Text(
                  t('No guests connected yet.', 'ยังไม่มีผู้เข้าร่วมเชื่อมต่อ'),
                  style: const TextStyle(color: HostNowColors.muted),
                ),
              )
            else
              Flexible(
                child: ListView.separated(
                  shrinkWrap: true,
                  itemCount: state.sessions.length,
                  separatorBuilder: (_, _) => const Divider(height: 1, color: HostNowColors.border),
                  itemBuilder: (_, idx) {
                    final s = state.sessions[idx];
                    return ListTile(
                      contentPadding: EdgeInsets.zero,
                      leading: Icon(
                        Icons.circle,
                        size: 10,
                        color: s.connected ? HostNowColors.live : HostNowColors.muted,
                      ),
                      title: Text(s.id, style: const TextStyle(fontSize: 14)),
                      subtitle: Text(s.ip, style: const TextStyle(color: HostNowColors.muted, fontSize: 12)),
                      trailing: TextButton(
                        onPressed: () {
                          Navigator.pop(ctx);
                          _runAction(
                            () => widget.client.revokeSession(s.id),
                            successMsg: t('Removed session ${s.id}.', 'ยกเลิกเซสชัน ${s.id} แล้ว'),
                          );
                        },
                        child: Text(
                          t('Kick', 'นำออก'),
                          style: const TextStyle(color: HostNowColors.danger),
                        ),
                      ),
                    );
                  },
                ),
              ),
          ],
        ),
      ),
    );
  }

  void _showSupportDialog() {
    showDialog<void>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(t('Support HostNow', 'สนับสนุนผู้พัฒนา HostNow')),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              t(
                'HostNow is free & open-source by Logic G solution.',
                'HostNow พัฒนาและแจกฟรีโดยช่อง YouTube Logic G solution',
              ),
              style: const TextStyle(color: HostNowColors.muted, fontSize: 13),
            ),
            const SizedBox(height: 12),
            ListTile(
              contentPadding: EdgeInsets.zero,
              leading: const Icon(Icons.play_circle_fill, color: Color(0xFFF87171)),
              title: const Text('YouTube · Logic G solution'),
              subtitle: const Text('youtube.com/@LogicGsolution', style: TextStyle(fontSize: 12)),
              onTap: () {
                Navigator.pop(ctx);
                _openUrl('https://www.youtube.com/@LogicGsolution', 'YouTube');
              },
            ),
            ListTile(
              contentPadding: EdgeInsets.zero,
              leading: const Icon(Icons.star_rounded, color: Color(0xFFFBBF24)),
              title: Text(t('Star HostNow on GitHub', 'กดดาว ⭐ บน GitHub')),
              subtitle: const Text('github.com/logicgsolution/HostNow', style: TextStyle(fontSize: 12)),
              onTap: () {
                Navigator.pop(ctx);
                _openUrl('https://github.com/logicgsolution/HostNow', 'GitHub');
              },
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(t('Close', 'ปิด')),
          ),
        ],
      ),
    );
  }

  void _showLogsSheet(HostState state) {
    showModalBottomSheet<void>(
      context: context,
      backgroundColor: HostNowColors.surface,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(22)),
      ),
      builder: (ctx) => Padding(
        padding: const EdgeInsets.fromLTRB(20, 16, 20, 24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              t('Host Activity Logs', 'บันทึกการทำงานของโฮสต์'),
              style: const TextStyle(fontSize: 17, fontWeight: FontWeight.w700),
            ),
            const SizedBox(height: 12),
            if (state.logs.isEmpty)
              Text(
                t('No events recorded yet.', 'ยังไม่มีบันทึกกิจกรรม'),
                style: const TextStyle(color: HostNowColors.muted),
              )
            else
              Flexible(
                child: ListView.builder(
                  shrinkWrap: true,
                  itemCount: state.logs.length,
                  itemBuilder: (_, idx) {
                    final log = state.logs[idx];
                    return Padding(
                      padding: const EdgeInsets.symmetric(vertical: 4),
                      child: Text(
                        '[${log.time}] ${log.message}',
                        style: const TextStyle(fontSize: 12.5, color: HostNowColors.muted),
                      ),
                    );
                  },
                ),
              ),
          ],
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final state = _state;
    final active = state?.active;
    final isOnline = state != null && state.isOnline && active != null;

    return Scaffold(
      body: SafeArea(
        child: Column(
          children: [
            _buildTopBar(state),
            if (_error != null)
              Container(
                width: double.infinity,
                margin: const EdgeInsets.fromLTRB(16, 4, 16, 8),
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: HostNowColors.danger.withValues(alpha: 0.16),
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(color: HostNowColors.danger.withValues(alpha: 0.4)),
                ),
                child: Row(
                  children: [
                    const Icon(Icons.error_outline, color: HostNowColors.danger, size: 18),
                    const SizedBox(width: 8),
                    Expanded(
                      child: Text(_error!, style: const TextStyle(fontSize: 13)),
                    ),
                    TextButton(
                      onPressed: _refresh,
                      child: Text(t('Retry', 'ลองใหม่')),
                    ),
                  ],
                ),
              ),
            Expanded(
              child: _loading && state == null
                  ? const Center(child: CircularProgressIndicator())
                  : LayoutBuilder(
                      builder: (context, constraints) {
                        if (isOnline) {
                          return _buildOnlineView(
                            state,
                            active,
                            wide: constraints.maxWidth >= 840,
                          );
                        }
                        return _buildOfflineView(state);
                      },
                    ),
            ),
          ],
        ),
      ),
      bottomNavigationBar: state == null
          ? null
          : SafeArea(
              top: false,
              child: isOnline
                  ? _buildOnlineBottomBar(active)
                  : _buildOfflineBottomBar(state),
            ),
    );
  }

  Widget _buildTopBar(HostState? state) {
    final status = state?.status ?? 'offline';
    final Color pillColor;
    final String pillText;
    switch (status) {
      case 'online':
        pillColor = HostNowColors.live;
        pillText = t('ONLINE', 'ออนไลน์');
      case 'tunnel-down':
        pillColor = HostNowColors.warning;
        pillText = t('RECONNECTING', 'กำลังต่อใหม่');
      case 'starting':
        pillColor = HostNowColors.accent;
        pillText = t('STARTING', 'กำลังเปิด');
      default:
        pillColor = HostNowColors.muted;
        pillText = t('OFFLINE', 'ออฟไลน์');
    }

    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 8),
      child: Row(
        children: [
          const HostNowLogo(size: 38),
          const SizedBox(width: 10),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text(
                  'HostNow',
                  style: TextStyle(fontSize: 17, fontWeight: FontWeight.w800),
                ),
                Text(
                  state?.active?.siteName ??
                      t('Choose a Mini App to host', 'เลือก Mini App ที่ต้องการเปิดโฮสต์'),
                  overflow: TextOverflow.ellipsis,
                  style: const TextStyle(fontSize: 12, color: HostNowColors.muted),
                ),
              ],
            ),
          ),
          if (status == 'offline')
            IconButton(
              icon: const Icon(Icons.favorite_border, size: 19, color: Color(0xFFFDA4AF)),
              tooltip: t('Support Logic G solution', 'สนับสนุน Logic G solution'),
              onPressed: _showSupportDialog,
            ),
          OutlinedButton(
            style: OutlinedButton.styleFrom(
              padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
              minimumSize: Size.zero,
              side: const BorderSide(color: HostNowColors.border),
            ),
            onPressed: () => setState(() => _lang = _lang == 'en' ? 'th' : 'en'),
            child: Text(_lang == 'en' ? 'EN / ไทย' : 'ไทย / EN', style: const TextStyle(fontSize: 12)),
          ),
          const SizedBox(width: 8),
          Container(
            padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 5),
            decoration: BoxDecoration(
              color: pillColor.withValues(alpha: 0.16),
              borderRadius: BorderRadius.circular(999),
              border: Border.all(color: pillColor.withValues(alpha: 0.45)),
            ),
            child: Text(
              pillText,
              style: TextStyle(
                color: pillColor,
                fontSize: 11,
                fontWeight: FontWeight.w700,
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildOfflineView(HostState? state) {
    final sites = state?.sites ?? const <SiteItem>[];
    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 8, 16, 16),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(14),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  t('CONNECTION MODE', 'โหมดการเชื่อมต่อ'),
                  style: const TextStyle(
                    fontSize: 11.5,
                    fontWeight: FontWeight.w700,
                    letterSpacing: 0.6,
                    color: HostNowColors.muted,
                  ),
                ),
                const SizedBox(height: 10),
                Row(
                  children: [
                    Expanded(
                      child: _modeChip(
                        value: 'lan',
                        icon: Icons.wifi,
                        label: t('LAN (Wi-Fi)', 'LAN (Wi-Fi)'),
                      ),
                    ),
                    const SizedBox(width: 8),
                    Expanded(
                      child: _modeChip(
                        value: 'tunnel',
                        icon: Icons.public,
                        label: t('Cloudflare (4G/5G)', 'Cloudflare (4G/5G)'),
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 14),
        Row(
          children: [
            Text(
              t('INSTALLED MINI APPS (${sites.length})',
                  'Mini Apps ที่ติดตั้งแล้ว (${sites.length})'),
              style: const TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w700,
                letterSpacing: 0.5,
                color: HostNowColors.muted,
              ),
            ),
            const Spacer(),
            IconButton(
              icon: const Icon(Icons.refresh, size: 18),
              tooltip: t('Refresh', 'รีเฟรช'),
              onPressed: _refresh,
            ),
          ],
        ),
        if (sites.isEmpty)
          Card(
            child: Padding(
              padding: const EdgeInsets.all(24),
              child: Text(
                t('No Mini Apps installed yet.', 'ยังไม่มี Mini App ที่ติดตั้ง'),
                textAlign: TextAlign.center,
                style: const TextStyle(color: HostNowColors.muted),
              ),
            ),
          )
        else
          ...sites.map((site) {
            final selected = site.id == _selectedSiteId;
            return Card(
              margin: const EdgeInsets.only(bottom: 10),
              shape: RoundedRectangleBorder(
                borderRadius: BorderRadius.circular(16),
                side: BorderSide(
                  color: selected ? HostNowColors.accent : HostNowColors.border,
                  width: selected ? 1.5 : 1,
                ),
              ),
              child: InkWell(
                borderRadius: BorderRadius.circular(16),
                onTap: () => setState(() => _selectedSiteId = site.id),
                child: Padding(
                  padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 12),
                  child: Row(
                    children: [
                      Icon(
                        selected
                            ? Icons.radio_button_checked
                            : Icons.radio_button_off,
                        color: selected ? HostNowColors.accent : HostNowColors.muted,
                      ),
                      const SizedBox(width: 12),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              site.name,
                              style: const TextStyle(
                                fontSize: 15,
                                fontWeight: FontWeight.w700,
                              ),
                            ),
                            const SizedBox(height: 4),
                            Wrap(
                              spacing: 6,
                              runSpacing: 4,
                              children: [
                                _metaPill('v${site.version}'),
                                _metaPill(t('Max ${site.maxGuests} guests',
                                    'สูงสุด ${site.maxGuests} คน')),
                                if (site.hasAdmin)
                                  _metaPill(t('App Admin', 'มีหน้า Admin'),
                                      color: HostNowColors.accent),
                                if (site.needsRecovery)
                                  _metaPill(t('Needs Recovery', 'ต้องกู้คืน'),
                                      color: HostNowColors.warning),
                              ],
                            ),
                          ],
                        ),
                      ),
                      IconButton(
                        icon: const Icon(Icons.delete_outline, color: HostNowColors.muted),
                        tooltip: t('Delete Mini App', 'ลบ Mini App'),
                        onPressed: () => _confirmDelete(site),
                      ),
                    ],
                  ),
                ),
              ),
            );
          }),
      ],
    );
  }

  Widget _modeChip({
    required String value,
    required IconData icon,
    required String label,
  }) {
    final active = _mode == value;
    return InkWell(
      borderRadius: BorderRadius.circular(12),
      onTap: () => setState(() => _mode = value),
      child: Container(
        padding: const EdgeInsets.symmetric(vertical: 11, horizontal: 10),
        decoration: BoxDecoration(
          color: active ? HostNowColors.surfaceElevated : HostNowColors.bg,
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: active ? HostNowColors.accent : HostNowColors.border,
          ),
        ),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            Icon(icon, size: 16, color: active ? HostNowColors.accent : HostNowColors.muted),
            const SizedBox(width: 6),
            Flexible(
              child: Text(
                label,
                overflow: TextOverflow.ellipsis,
                style: TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                  color: active ? HostNowColors.text : HostNowColors.muted,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }

  Widget _metaPill(String label, {Color color = HostNowColors.muted}) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.14),
        borderRadius: BorderRadius.circular(6),
      ),
      child: Text(
        label,
        style: TextStyle(fontSize: 11, color: color, fontWeight: FontWeight.w600),
      ),
    );
  }

  Widget _buildOnlineView(HostState state, ActiveHost active, {required bool wide}) {
    final statusCard = Card(
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Row(
          children: [
            const Icon(Icons.circle, size: 12, color: HostNowColors.live),
            const SizedBox(width: 10),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    active.siteName,
                    style: const TextStyle(fontSize: 15.5, fontWeight: FontWeight.w700),
                  ),
                  Text(
                    '${active.mode == 'tunnel' ? 'Cloudflare Tunnel' : 'LAN Direct'} · ${active.runId}',
                    style: const TextStyle(fontSize: 12, color: HostNowColors.muted),
                  ),
                ],
              ),
            ),
            InkWell(
              borderRadius: BorderRadius.circular(12),
              onTap: () => _showSessionsSheet(state),
              child: Container(
                padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
                decoration: BoxDecoration(
                  color: HostNowColors.bg,
                  borderRadius: BorderRadius.circular(12),
                  border: Border.all(color: HostNowColors.border),
                ),
                child: Column(
                  children: [
                    Text(
                      '${active.activeGuests}',
                      style: const TextStyle(
                        fontSize: 18,
                        fontWeight: FontWeight.w800,
                        color: HostNowColors.live,
                      ),
                    ),
                    Text(
                      '/ ${active.maxGuests}',
                      style: const TextStyle(fontSize: 11, color: HostNowColors.muted),
                    ),
                  ],
                ),
              ),
            ),
          ],
        ),
      ),
    );

    final qrCard = Card(
      child: Padding(
        padding: const EdgeInsets.all(18),
        child: Column(
          children: [
            if (active.joinUrl.isEmpty)
              Padding(
                padding: const EdgeInsets.symmetric(vertical: 48),
                child: Text(
                  t('Waiting for public URL…', 'กำลังรอรับลิงก์สาธารณะ…'),
                  style: const TextStyle(color: HostNowColors.warning),
                ),
              )
            else
              GestureDetector(
                onTap: () => _showFullscreenQr(active),
                child: Container(
                  padding: const EdgeInsets.all(14),
                  decoration: BoxDecoration(
                    color: Colors.white,
                    borderRadius: BorderRadius.circular(18),
                  ),
                  child: QrImageView(
                    data: active.joinUrl,
                    size: 210,
                    backgroundColor: Colors.white,
                  ),
                ),
              ),
            const SizedBox(height: 10),
            Text(
              t('Tap QR to expand fullscreen', 'แตะที่ QR เพื่อขยายเต็มจอ'),
              style: const TextStyle(fontSize: 12, color: HostNowColors.muted),
            ),
          ],
        ),
      ),
    );

    final actionsSection = Column(
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
            child: Row(
              children: [
                Expanded(
                  child: Text(
                    active.joinUrl.isEmpty ? '—' : active.joinUrl,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(color: HostNowColors.accent, fontSize: 13),
                  ),
                ),
                TextButton.icon(
                  onPressed: active.joinUrl.isEmpty
                      ? null
                      : () => _copyText(active.joinUrl, t('Join link copied.', 'คัดลอกลิงก์แล้ว')),
                  icon: const Icon(Icons.copy, size: 15),
                  label: Text(t('Copy', 'คัดลอก')),
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 10),
        Row(
          children: [
            if (active.hasAdmin) ...[
              Expanded(
                child: FilledButton.tonalIcon(
                  onPressed: () => _openUrl(active.adminUrl, t('App Admin', 'หน้าควบคุม Admin')),
                  icon: const Icon(Icons.admin_panel_settings_outlined, size: 18),
                  label: Text(t('App Admin', 'หน้า Admin')),
                ),
              ),
              const SizedBox(width: 8),
            ],
            Expanded(
              child: OutlinedButton.icon(
                onPressed: active.joinUrl.isEmpty
                    ? null
                    : () => _openUrl(
                          active.localJoinUrl.isNotEmpty
                              ? active.localJoinUrl
                              : active.joinUrl,
                          t('Open as Guest', 'เข้าแบบคนทั่วไป'),
                        ),
                icon: const Icon(Icons.public, size: 18),
                label: Text(t('Open as Guest', 'เข้าแบบคนทั่วไป')),
              ),
            ),
            const SizedBox(width: 8),
            IconButton.outlined(
              onPressed: () => _showLogsSheet(state),
              icon: const Icon(Icons.list_alt, size: 18),
              tooltip: t('Details & Logs', 'รายละเอียดและบันทึก'),
            ),
          ],
        ),
      ],
    );

    if (wide) {
      return Padding(
        padding: const EdgeInsets.all(16),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: ListView(
                children: [statusCard, const SizedBox(height: 12), actionsSection],
              ),
            ),
            const SizedBox(width: 16),
            Expanded(child: SingleChildScrollView(child: qrCard)),
          ],
        ),
      );
    }

    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 6, 16, 16),
      children: [
        statusCard,
        const SizedBox(height: 10),
        qrCard,
        const SizedBox(height: 10),
        actionsSection,
      ],
    );
  }

  Widget _buildOfflineBottomBar(HostState state) {
    final canStart = _selectedSiteId != null && !state.isBusy && !_busyAction;
    return Container(
      padding: const EdgeInsets.fromLTRB(16, 10, 16, 14),
      decoration: const BoxDecoration(
        color: HostNowColors.surface,
        border: Border(top: BorderSide(color: HostNowColors.border)),
      ),
      child: Row(
        children: [
          Expanded(
            flex: 2,
            child: FilledButton.icon(
              style: FilledButton.styleFrom(
                padding: const EdgeInsets.symmetric(vertical: 14),
                backgroundColor: HostNowColors.accent,
                foregroundColor: const Color(0xFF06131F),
              ),
              onPressed: canStart
                  ? () => _runAction(
                        () => widget.client.startSite(_selectedSiteId!, _mode),
                        successMsg: t('HostNow is live!', 'เปิดโฮสต์สำเร็จแล้ว'),
                      )
                  : null,
              icon: const Icon(Icons.play_arrow_rounded),
              label: Text(
                state.isBusy
                    ? t('Starting…', 'กำลังเปิด…')
                    : t('HostNow', 'เปิดโฮสต์'),
                style: const TextStyle(fontWeight: FontWeight.w800, fontSize: 15),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildOnlineBottomBar(ActiveHost active) {
    return Container(
      padding: const EdgeInsets.fromLTRB(12, 8, 12, 12),
      decoration: const BoxDecoration(
        color: HostNowColors.surface,
        border: Border(top: BorderSide(color: HostNowColors.border)),
      ),
      child: Row(
        children: [
          _bottomAction(
            icon: Icons.qr_code_2,
            label: t('Rotate QR', 'เปลี่ยน QR'),
            onTap: _busyAction
                ? null
                : () => _runAction(
                      () => widget.client.rotateQr(),
                      successMsg: t('QR code rotated.', 'สร้าง QR ใหม่แล้ว'),
                    ),
          ),
          _bottomAction(
            icon: Icons.copy,
            label: t('Copy', 'คัดลอก'),
            onTap: active.joinUrl.isEmpty
                ? null
                : () => _copyText(active.joinUrl, t('Join link copied.', 'คัดลอกลิงก์แล้ว')),
          ),
          _bottomAction(
            icon: active.frozen ? Icons.play_circle_outline : Icons.ac_unit,
            label: active.frozen ? t('Unfreeze', 'ปลดล็อก') : t('Freeze', 'แช่แข็ง'),
            highlight: active.frozen ? HostNowColors.warning : null,
            onTap: _busyAction
                ? null
                : () => _runAction(
                      () => widget.client.setFreeze(!active.frozen),
                      successMsg: active.frozen
                          ? t('Unfrozen.', 'ปลดล็อกแล้ว')
                          : t('Room frozen.', 'ล็อกการรับข้อมูลแล้ว'),
                    ),
          ),
          _bottomAction(
            icon: Icons.stop_rounded,
            label: t('Stop', 'หยุด'),
            highlight: HostNowColors.danger,
            onTap: _busyAction ? null : () => _confirmStop(active),
          ),
        ],
      ),
    );
  }

  Widget _bottomAction({
    required IconData icon,
    required String label,
    required VoidCallback? onTap,
    Color? highlight,
  }) {
    final color = highlight ?? HostNowColors.text;
    return Expanded(
      child: Padding(
        padding: const EdgeInsets.symmetric(horizontal: 4),
        child: InkWell(
          borderRadius: BorderRadius.circular(12),
          onTap: onTap,
          child: Container(
            padding: const EdgeInsets.symmetric(vertical: 10),
            decoration: BoxDecoration(
              color: highlight != null
                  ? highlight.withValues(alpha: 0.16)
                  : HostNowColors.surfaceElevated,
              borderRadius: BorderRadius.circular(12),
              border: Border.all(
                color: highlight != null
                    ? highlight.withValues(alpha: 0.45)
                    : HostNowColors.border,
              ),
            ),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                Icon(icon, size: 18, color: color),
                const SizedBox(height: 3),
                Text(
                  label,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(fontSize: 11.5, fontWeight: FontWeight.w600, color: color),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
