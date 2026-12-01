import 'dart:math' as math;
import 'package:flutter/material.dart';

class HostNowColors {
  static const bg = Color(0xFF0B1220);
  static const surface = Color(0xFF121C2E);
  static const surfaceElevated = Color(0xFF1A2740);
  static const border = Color(0xFF263654);
  static const text = Color(0xFFF1F5F9);
  static const muted = Color(0xFF94A3B8);
  static const accent = Color(0xFF22D3EE);
  static const live = Color(0xFF10B981);
  static const warning = Color(0xFFF59E0B);
  static const danger = Color(0xFFEF4444);
}

ThemeData buildHostNowTheme() {
  return ThemeData(
    useMaterial3: true,
    brightness: Brightness.dark,
    scaffoldBackgroundColor: HostNowColors.bg,
    colorScheme: const ColorScheme.dark(
      primary: HostNowColors.accent,
      secondary: HostNowColors.live,
      surface: HostNowColors.surface,
      error: HostNowColors.danger,
      onPrimary: Color(0xFF06131F),
      onSurface: HostNowColors.text,
    ),
    cardTheme: CardThemeData(
      color: HostNowColors.surface,
      elevation: 0,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(18),
        side: const BorderSide(color: HostNowColors.border),
      ),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: HostNowColors.surface,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(20),
        side: const BorderSide(color: HostNowColors.border),
      ),
    ),
  );
}

/// HostNow Live Signal "H" brand mark (Option A).
class HostNowLogo extends StatelessWidget {
  const HostNowLogo({super.key, this.size = 38});

  final double size;

  @override
  Widget build(BuildContext context) {
    return CustomPaint(
      size: Size.square(size),
      painter: _HostNowLogoPainter(),
    );
  }
}

class _HostNowLogoPainter extends CustomPainter {
  @override
  void paint(Canvas canvas, Size size) {
    final s = size.width;
    final bgRect = RRect.fromRectAndRadius(
      Offset.zero & size,
      Radius.circular(s * 0.24),
    );
    canvas.drawRRect(
      bgRect,
      Paint()..color = const Color(0xFF0E1B30),
    );
    canvas.drawRRect(
      bgRect,
      Paint()
        ..color = HostNowColors.border
        ..style = PaintingStyle.stroke
        ..strokeWidth = s * 0.035,
    );

    final hPaint = Paint()
      ..shader = const LinearGradient(
        begin: Alignment.topLeft,
        end: Alignment.bottomRight,
        colors: [HostNowColors.accent, HostNowColors.live],
      ).createShader(Offset.zero & size);

    // Left vertical pillar of H
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        Rect.fromLTWH(s * 0.24, s * 0.22, s * 0.14, s * 0.56),
        Radius.circular(s * 0.04),
      ),
      hPaint,
    );
    // Right vertical pillar of H
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        Rect.fromLTWH(s * 0.60, s * 0.22, s * 0.14, s * 0.56),
        Radius.circular(s * 0.04),
      ),
      hPaint,
    );
    // Center crossbar
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        Rect.fromLTWH(s * 0.34, s * 0.44, s * 0.30, s * 0.12),
        Radius.circular(s * 0.03),
      ),
      hPaint,
    );

    // Live broadcast signal arcs on top-right
    final arcPaint = Paint()
      ..color = HostNowColors.live
      ..style = PaintingStyle.stroke
      ..strokeWidth = s * 0.055
      ..strokeCap = StrokeCap.round;

    canvas.drawArc(
      Rect.fromCircle(center: Offset(s * 0.67, s * 0.30), radius: s * 0.14),
      -math.pi * 0.45,
      math.pi * 0.42,
      false,
      arcPaint,
    );
    canvas.drawArc(
      Rect.fromCircle(center: Offset(s * 0.67, s * 0.30), radius: s * 0.24),
      -math.pi * 0.45,
      math.pi * 0.42,
      false,
      arcPaint..color = HostNowColors.live.withValues(alpha: 0.65),
    );
  }

  @override
  bool shouldRepaint(covariant CustomPainter oldDelegate) => false;
}
