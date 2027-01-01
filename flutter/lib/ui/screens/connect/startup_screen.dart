import 'dart:async';

import 'package:flutter/material.dart';

import '../../../core/protocol.dart';
import '../../../core/timings.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';

class StartupScreen extends StatefulWidget {
  const StartupScreen({
    super.key,
    required this.controller,
    this.onOpenSettings,
    this.onRetry,
  });

  final DlBitsController controller;
  final VoidCallback? onOpenSettings;
  final VoidCallback? onRetry;

  static const Duration slowStartDelay = DlBitsTimings.serveStartupTimeout;

  @override
  State<StartupScreen> createState() => _StartupScreenState();
}

class _StartupScreenState extends State<StartupScreen> {
  Timer? _slowStartTimer;
  bool _isSlowStart = false;

  @override
  void initState() {
    super.initState();
    _startSlowStartTimer();
  }

  void _startSlowStartTimer() {
    _slowStartTimer?.cancel();
    _slowStartTimer = Timer(StartupScreen.slowStartDelay, () {
      if (mounted) {
        setState(() => _isSlowStart = true);
      }
    });
  }

  void _handleRetry() {
    if (_isSlowStart) {
      setState(() => _isSlowStart = false);
    }
    _startSlowStartTimer();
    final callback = widget.onRetry;
    if (callback != null) {
      callback();
    } else {
      unawaited(widget.controller.reconnect());
    }
  }

  @override
  void dispose() {
    _slowStartTimer?.cancel();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final bgColor = scheme.surface;
    final accentColor = scheme.primary;
    final fgColor = scheme.onSurface;
    final trackColor = fgColor.withValues(alpha: 0.14);
    final entranceDuration = DlBitsMotion.resolve(context, DlBitsMotion.normal);

    return Scaffold(
      backgroundColor: bgColor,
      body: SafeArea(
        child: Center(
          child: Padding(
            padding: const EdgeInsets.symmetric(horizontal: 32),
            child: TweenAnimationBuilder<double>(
              tween: Tween<double>(begin: 0.96, end: 1.0),
              duration: entranceDuration,
              curve: DlBitsMotion.easeOut,
              builder: (context, scale, child) => Transform.scale(
                scale: scale,
                child: child,
              ),
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  _DlBitsLogo(size: 72),
                  const SizedBox(height: 18),
                  Text(
                    DlBitsAppIdentity.appName,
                    style: text.headlineSmall?.copyWith(
                      color: fgColor,
                      fontWeight: FontWeight.w700,
                      letterSpacing: -0.4,
                    ),
                  ),
                  const SizedBox(height: 22),
                  ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: DlBitsBreakpoints.startupLogoWidth),
                    child: ClipRRect(
                      borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                      child: LinearProgressIndicator(
                        minHeight: 3,
                        color: accentColor,
                        backgroundColor: trackColor,
                      ),
                    ),
                  ),
                  AnimatedReveal(
                    visible: _isSlowStart,
                    duration: DlBitsMotion.fast,
                    child: Padding(
                      padding: const EdgeInsets.only(top: 24),
                      child: Column(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          Text(
                            'Taking longer than usual',
                            textAlign: TextAlign.center,
                            style: text.bodySmall?.copyWith(
                              color: scheme.onSurfaceVariant,
                            ),
                          ),
                          const SizedBox(height: 8),
                          Wrap(
                            spacing: 8,
                            alignment: WrapAlignment.center,
                            children: [
                              FilledButton.tonalIcon(
                                onPressed: _handleRetry,
                                icon: const Icon(Icons.refresh_rounded, size: 17),
                                label: const Text('Retry'),
                              ),
                              if (widget.onOpenSettings != null)
                                TextButton.icon(
                                  onPressed: widget.onOpenSettings,
                                  icon: const Icon(Icons.settings_outlined, size: 17),
                                  label: const Text('Settings'),
                                ),
                            ],
                          ),
                        ],
                      ),
                    ),
                  ),
                ],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

class _DlBitsLogo extends StatelessWidget {
  const _DlBitsLogo({required this.size});

  final double size;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final dark = Theme.of(context).brightness == Brightness.dark;
    final frameAlpha = dark ? 0.18 : 0.16;
    return CustomPaint(
      size: Size.square(size),
      painter: DlBitsLogoPainter(
        backgroundColor: scheme.surface,
        foregroundColor: scheme.onSurface,
        frameColor: scheme.onSurface.withValues(alpha: frameAlpha),
      ),
    );
  }
}

@visibleForTesting
class DlBitsLogoPainter extends CustomPainter {
  const DlBitsLogoPainter({
    required this.backgroundColor,
    required this.foregroundColor,
    required this.frameColor,
  });

  final Color backgroundColor;
  final Color foregroundColor;
  final Color frameColor;

  @override
  void paint(Canvas canvas, Size size) {
    final s = size.width / 512.0;
    canvas.save();
    canvas.scale(s, s);

    canvas.drawRRect(
      RRect.fromRectAndRadius(
        const Rect.fromLTWH(0, 0, 512, 512),
        const Radius.circular(112),
      ),
      Paint()..color = backgroundColor,
    );
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        const Rect.fromLTWH(16, 16, 480, 480),
        const Radius.circular(96),
      ),
      Paint()
        ..color = frameColor
        ..style = PaintingStyle.stroke
        ..strokeWidth = 16,
    );

    final fgPaint = Paint()..color = foregroundColor;
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        const Rect.fromLTWH(190, 106, 52, 140),
        const Radius.circular(16),
      ),
      fgPaint,
    );
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        const Rect.fromLTWH(270, 106, 52, 56),
        const Radius.circular(16),
      ),
      fgPaint,
    );
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        const Rect.fromLTWH(270, 190, 52, 56),
        const Radius.circular(16),
      ),
      fgPaint,
    );

    final chevron = Path()
      ..moveTo(144, 268)
      ..lineTo(256, 380)
      ..lineTo(368, 268);
    canvas.drawPath(
      chevron,
      Paint()
        ..color = foregroundColor
        ..style = PaintingStyle.stroke
        ..strokeWidth = 56
        ..strokeCap = StrokeCap.round
        ..strokeJoin = StrokeJoin.round,
    );

    canvas.restore();
  }

  @override
  bool shouldRepaint(covariant DlBitsLogoPainter oldDelegate) =>
      oldDelegate.backgroundColor != backgroundColor ||
      oldDelegate.foregroundColor != foregroundColor ||
      oldDelegate.frameColor != frameColor;
}
