import 'dart:math' as math;

import 'package:flutter/material.dart';

class SpeedSparkline extends StatelessWidget {
  const SpeedSparkline({
    super.key,
    required this.samples,
    this.width = 72,
    this.height = 20,
    this.color,
  });

  final List<int> samples;
  final double width;
  final double height;
  final Color? color;

  @override
  Widget build(BuildContext context) {
    final stroke = color ?? Theme.of(context).colorScheme.primary;
    return RepaintBoundary(
      child: SizedBox(
        width: width,
        height: height,
        child: CustomPaint(
          painter: _SparklinePainter(samples: samples, color: stroke),
        ),
      ),
    );
  }
}

class _SparklinePainter extends CustomPainter {
  const _SparklinePainter({required this.samples, required this.color});

  final List<int> samples;
  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    if (size.width <= 0 || size.height <= 0) {
      return;
    }
    final basePaint = Paint()
      ..color = color.withValues(alpha: 0.22)
      ..strokeWidth = 1
      ..style = PaintingStyle.stroke;
    canvas.drawLine(
      Offset(0, size.height - 1),
      Offset(size.width, size.height - 1),
      basePaint,
    );
    if (samples.length < 2) {
      return;
    }
    var maxVal = 0;
    for (final v in samples) {
      if (v > maxVal) {
        maxVal = v;
      }
    }
    if (maxVal <= 0) {
      return;
    }
    final linePath = Path();
    final fillPath = Path();
    final step = size.width / math.max(1, samples.length - 1);
    for (var i = 0; i < samples.length; i++) {
      final ratio = (samples[i].clamp(0, maxVal)) / maxVal;
      final x = i * step;
      final y = size.height - 2 - (ratio * (size.height - 4));
      if (i == 0) {
        linePath.moveTo(x, y);
        fillPath.moveTo(x, size.height - 1);
        fillPath.lineTo(x, y);
      } else {
        linePath.lineTo(x, y);
        fillPath.lineTo(x, y);
      }
    }
    fillPath.lineTo(size.width, size.height - 1);
    fillPath.close();

    final fillPaint = Paint()
      ..color = color.withValues(alpha: 0.16)
      ..style = PaintingStyle.fill;
    final linePaint = Paint()
      ..color = color
      ..strokeWidth = 1.5
      ..strokeJoin = StrokeJoin.round
      ..strokeCap = StrokeCap.round
      ..style = PaintingStyle.stroke;

    canvas.drawPath(fillPath, fillPaint);
    canvas.drawPath(linePath, linePaint);
  }

  @override
  bool shouldRepaint(covariant _SparklinePainter oldDelegate) {
    if (oldDelegate.color != color || oldDelegate.samples.length != samples.length) {
      return true;
    }
    for (var i = 0; i < samples.length; i++) {
      if (oldDelegate.samples[i] != samples[i]) {
        return true;
      }
    }
    return false;
  }
}
