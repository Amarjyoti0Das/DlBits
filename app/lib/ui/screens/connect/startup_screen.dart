import 'dart:async';

import 'package:flutter/material.dart';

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

  static const Duration slowStartDelay = Duration(seconds: 10);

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
    final dark = Theme.of(context).brightness == Brightness.dark;
    final bgColor = dark ? DlBitsBrandColors.darkBackground : DlBitsBrandColors.lightBackground;
    final accentColor = dark ? DlBitsBrandColors.darkAccent : DlBitsBrandColors.lightAccent;
    final fgColor = dark ? DlBitsBrandColors.darkForeground : DlBitsBrandColors.lightForeground;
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
                  _DlBitsLogo(size: 72, dark: dark),
                  const SizedBox(height: 18),
                  Text(
                    'DlBits',
                    style: text.headlineSmall?.copyWith(
                      color: fgColor,
                      fontWeight: FontWeight.w700,
                      letterSpacing: -0.4,
                    ),
                  ),
                  const SizedBox(height: 22),
                  ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 168),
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
                              TextButton.icon(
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
  const _DlBitsLogo({required this.size, required this.dark});

  final double size;
  final bool dark;

  @override
  Widget build(BuildContext context) {
    return CustomPaint(
      size: Size.square(size),
      painter: _DlBitsLogoPainter(dark: dark),
    );
  }
}

class _DlBitsLogoPainter extends CustomPainter {
  const _DlBitsLogoPainter({required this.dark});

  final bool dark;

  @override
  void paint(Canvas canvas, Size size) {
    final s = size.width / 512.0;
    canvas.save();
    canvas.scale(s, s);

    final bgColor = dark ? DlBitsBrandColors.darkBackground : DlBitsBrandColors.lightBackground;
    final fgColor = dark ? DlBitsBrandColors.darkForeground : DlBitsBrandColors.lightForeground;
    final frameAlpha = dark ? 0.18 : 0.16;
    final accentColor = dark ? DlBitsBrandColors.darkAccent : DlBitsBrandColors.lightAccent;

    canvas.drawRRect(
      RRect.fromRectAndRadius(
        const Rect.fromLTWH(0, 0, 512, 512),
        const Radius.circular(112),
      ),
      Paint()..color = bgColor,
    );
    canvas.drawRRect(
      RRect.fromRectAndRadius(
        const Rect.fromLTWH(16, 16, 480, 480),
        const Radius.circular(96),
      ),
      Paint()
        ..color = fgColor.withValues(alpha: frameAlpha)
        ..style = PaintingStyle.stroke
        ..strokeWidth = 16,
    );

    canvas.drawRRect(
      RRect.fromRectAndRadius(
        const Rect.fromLTWH(220, 108, 72, 72),
        const Radius.circular(16),
      ),
      Paint()..color = fgColor,
    );

    final chevron = Path()
      ..moveTo(162, 218)
      ..lineTo(256, 308)
      ..lineTo(350, 218);
    canvas.drawPath(
      chevron,
      Paint()
        ..color = fgColor
        ..style = PaintingStyle.stroke
        ..strokeWidth = 46
        ..strokeCap = StrokeCap.round
        ..strokeJoin = StrokeJoin.round,
    );

    canvas.drawRRect(
      RRect.fromRectAndRadius(
        const Rect.fromLTWH(152, 360, 208, 44),
        const Radius.circular(22),
      ),
      Paint()..color = accentColor,
    );

    canvas.restore();
  }

  @override
  bool shouldRepaint(covariant _DlBitsLogoPainter oldDelegate) => oldDelegate.dark != dark;
}
