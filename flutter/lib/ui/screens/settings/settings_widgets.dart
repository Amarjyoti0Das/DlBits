import 'package:flutter/material.dart';

import '../../../theme/theme.dart';
import '../../widgets/common/motion.dart';

class PortfolioBrandIcon extends StatelessWidget {
  const PortfolioBrandIcon({super.key, this.size = 18});

  final double size;

  @override
  Widget build(BuildContext context) {
    final dark = Theme.of(context).brightness == Brightness.dark;
    return SizedBox(
      width: size,
      height: size,
      child: CustomPaint(painter: _PortfolioLogoPainter(dark: dark)),
    );
  }
}

class _PortfolioLogoPainter extends CustomPainter {
  const _PortfolioLogoPainter({required this.dark});

  final bool dark;

  @override
  void paint(Canvas canvas, Size size) {
    final sx = size.width / 64.0;
    final sy = size.height / 64.0;
    canvas.save();
    canvas.scale(sx, sy);

    final bgColor = dark ? DlBitsBrandColors.darkBackground : DlBitsBrandColors.lightBackground;
    final fgColor = dark ? DlBitsBrandColors.darkForeground : DlBitsBrandColors.lightForeground;
    final frameAlpha = dark ? 0.18 : 0.16;
    final cursorColor = dark ? DlBitsBrandColors.darkAccent : DlBitsBrandColors.lightAccent;

    canvas.drawRRect(
      RRect.fromRectAndRadius(const Rect.fromLTWH(0, 0, 64, 64), const Radius.circular(14)),
      Paint()..color = bgColor,
    );
    canvas.drawRRect(
      RRect.fromRectAndRadius(const Rect.fromLTWH(2, 2, 60, 60), const Radius.circular(12)),
      Paint()
        ..color = fgColor.withValues(alpha: frameAlpha)
        ..style = PaintingStyle.stroke
        ..strokeWidth = 2,
    );

    final promptPath = Path()
      ..moveTo(14, 19)
      ..lineTo(25, 32)
      ..lineTo(14, 45);
    canvas.drawPath(
      promptPath,
      Paint()
        ..color = fgColor
        ..style = PaintingStyle.stroke
        ..strokeWidth = 6
        ..strokeCap = StrokeCap.round
        ..strokeJoin = StrokeJoin.round,
    );
    canvas.drawLine(
      const Offset(36, 45),
      const Offset(50, 45),
      Paint()
        ..color = cursorColor
        ..strokeWidth = 6
        ..strokeCap = StrokeCap.round,
    );
    canvas.restore();
  }

  @override
  bool shouldRepaint(covariant _PortfolioLogoPainter oldDelegate) => oldDelegate.dark != dark;
}

class GitHubBrandIcon extends StatelessWidget {
  const GitHubBrandIcon({super.key, this.size = 18, required this.color});

  final double size;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      width: size,
      height: size,
      child: CustomPaint(painter: _GitHubMarkPainter(color: color)),
    );
  }
}

class _GitHubMarkPainter extends CustomPainter {
  const _GitHubMarkPainter({required this.color});

  final Color color;

  @override
  void paint(Canvas canvas, Size size) {
    canvas.save();
    canvas.scale(size.width / 24.0, size.height / 24.0);
    final path = Path()
      ..moveTo(12, 2)
      ..cubicTo(6.477, 2, 2, 6.484, 2, 12.017)
      ..cubicTo(2, 16.442, 4.865, 20.197, 8.839, 21.521)
      ..cubicTo(9.339, 21.613, 9.521, 21.304, 9.521, 21.038)
      ..cubicTo(9.521, 20.801, 9.513, 20.17, 9.508, 19.334)
      ..cubicTo(6.726, 19.939, 6.139, 17.991, 6.139, 17.991)
      ..cubicTo(5.685, 16.834, 5.029, 16.526, 5.029, 16.526)
      ..cubicTo(4.121, 15.905, 5.098, 15.918, 5.098, 15.918)
      ..cubicTo(6.101, 15.988, 6.629, 16.95, 6.629, 16.95)
      ..cubicTo(7.521, 18.481, 8.97, 18.039, 9.541, 17.782)
      ..cubicTo(9.632, 17.135, 9.889, 16.693, 10.175, 16.443)
      ..cubicTo(7.954, 16.191, 5.62, 15.331, 5.62, 11.494)
      ..cubicTo(5.62, 10.4, 6.01, 9.506, 6.649, 8.805)
      ..cubicTo(6.546, 8.552, 6.203, 7.533, 6.747, 6.155)
      ..cubicTo(6.747, 6.155, 7.587, 5.886, 9.497, 7.181)
      ..cubicTo(10.295, 6.959, 11.15, 6.848, 12, 6.844)
      ..cubicTo(12.85, 6.848, 13.705, 6.959, 14.505, 7.181)
      ..cubicTo(16.413, 5.886, 17.251, 6.155, 17.251, 6.155)
      ..cubicTo(17.797, 7.533, 17.454, 8.552, 17.351, 8.805)
      ..cubicTo(17.991, 9.506, 18.38, 10.4, 18.38, 11.494)
      ..cubicTo(18.38, 15.341, 16.042, 16.188, 13.815, 16.435)
      ..cubicTo(14.172, 16.743, 14.491, 17.351, 14.491, 18.282)
      ..cubicTo(14.491, 19.616, 14.479, 20.692, 14.479, 21.038)
      ..cubicTo(14.479, 21.307, 14.659, 21.619, 15.166, 21.52)
      ..cubicTo(19.138, 20.194, 22, 16.44, 22, 12.017)
      ..cubicTo(22, 6.484, 17.522, 2, 12, 2)
      ..close();
    canvas.drawPath(path, Paint()..color = color);
    canvas.restore();
  }

  @override
  bool shouldRepaint(covariant _GitHubMarkPainter oldDelegate) => oldDelegate.color != color;
}

class ThemePresetTile extends StatelessWidget {
  const ThemePresetTile({
    super.key,
    required this.name,
    required this.swatches,
    required this.selected,
    required this.onTap,
    this.surfaceColor,
    this.elevatedColor,
  });

  final String name;
  final List<Color> swatches;
  final bool selected;
  final VoidCallback onTap;
  final Color? surfaceColor;
  final Color? elevatedColor;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    final radius = BorderRadius.circular(DlBitsRadii.panel);
    final previewSurface = surfaceColor ?? scheme.surface;
    final previewElevated = elevatedColor ?? scheme.surfaceContainerHigh;
    final accent = swatches.isNotEmpty ? swatches.first : scheme.primary;
    return AnimatedContainer(
      duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
      curve: DlBitsMotion.easeOut,
      decoration: BoxDecoration(
        color: selected
            ? scheme.primaryContainer.withValues(alpha: 0.45)
            : scheme.surfaceContainerHighest.withValues(alpha: 0.35),
        borderRadius: radius,
        border: Border.all(
          color: selected ? scheme.primary : semantics.subtleBorder,
          width: selected ? 1.8 : 1,
        ),
      ),
      clipBehavior: Clip.antiAlias,
      child: Material(
        type: MaterialType.transparency,
        child: InkWell(
          borderRadius: radius,
          onTap: onTap,
          child: Padding(
            padding: const EdgeInsets.all(9),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisAlignment: MainAxisAlignment.spaceBetween,
              children: [
                Container(
                  height: 44,
                  padding: const EdgeInsets.all(6),
                  decoration: BoxDecoration(
                    color: previewSurface,
                    borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                    border: Border.all(color: semantics.subtleBorder, width: 1),
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    mainAxisAlignment: MainAxisAlignment.spaceBetween,
                    children: [
                      Container(
                        height: 14,
                        padding: const EdgeInsets.symmetric(horizontal: 5),
                        decoration: BoxDecoration(
                          color: previewElevated,
                          borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                        ),
                        child: Row(
                          children: [
                            Container(
                              width: 18,
                              height: 4,
                              decoration: BoxDecoration(
                                color: accent,
                                borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                              ),
                            ),
                            const Spacer(),
                            Container(
                              width: 6,
                              height: 6,
                              decoration: BoxDecoration(
                                color: accent.withValues(alpha: 0.85),
                                shape: BoxShape.circle,
                              ),
                            ),
                          ],
                        ),
                      ),
                      ClipRRect(
                        borderRadius: BorderRadius.circular(DlBitsRadii.badge),
                        child: SizedBox(
                          height: 10,
                          child: Row(
                            crossAxisAlignment: CrossAxisAlignment.stretch,
                            children: [
                              for (final color in swatches)
                                Expanded(
                                  child: ColoredBox(color: color),
                                ),
                            ],
                          ),
                        ),
                      ),
                    ],
                  ),
                ),
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        name,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: text.labelLarge?.copyWith(
                          color: selected ? scheme.primary : scheme.onSurface,
                          fontWeight: selected ? FontWeight.w700 : FontWeight.w600,
                        ),
                      ),
                    ),
                    if (selected)
                      Icon(
                        Icons.check_circle_rounded,
                        size: 16,
                        color: scheme.primary,
                      ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class ResponsiveFieldPair extends StatelessWidget {
  const ResponsiveFieldPair({
    super.key,
    required this.first,
    required this.second,
    this.breakpoint = 520,
    this.spacing = 16,
  });

  final Widget first;
  final Widget second;
  final double breakpoint;
  final double spacing;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth >= breakpoint) {
          return Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(child: first),
              SizedBox(width: spacing),
              Expanded(child: second),
            ],
          );
        }
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            first,
            SizedBox(height: spacing),
            second,
          ],
        );
      },
    );
  }
}

class SettingsCard extends StatelessWidget {
  const SettingsCard({
    super.key,
    required this.children,
    this.padding = const EdgeInsets.all(16),
  });

  final List<Widget> children;
  final EdgeInsetsGeometry padding;

  @override
  Widget build(BuildContext context) {
    return Card(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: padding,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: children,
        ),
      ),
    );
  }
}

class NumericStepperField extends StatelessWidget {
  const NumericStepperField({
    super.key,
    required this.controller,
    required this.min,
    required this.max,
    required this.onDecrement,
    required this.onIncrement,
    this.enabled = true,
    this.errorText,
  });

  final TextEditingController controller;
  final int min;
  final int max;
  final bool enabled;
  final String? errorText;
  final VoidCallback onDecrement;
  final VoidCallback onIncrement;

  @override
  Widget build(BuildContext context) {
    final parsed = int.tryParse(controller.text.trim());
    final canDecrement = enabled && (parsed == null || parsed > min);
    final canIncrement = enabled && (parsed == null || parsed < max);
    final text = Theme.of(context).textTheme;

    return TextField(
      controller: controller,
      enabled: enabled,
      keyboardType: TextInputType.number,
      style: text.bodyMedium?.copyWith(
        fontFeatures: const <FontFeature>[FontFeature.tabularFigures()],
      ),
      decoration: InputDecoration(
        errorText: errorText,
        suffixIcon: Row(
          mainAxisSize: MainAxisSize.min,
          children: <Widget>[
            IconButton(
              tooltip: 'Decrease',
              visualDensity: VisualDensity.compact,
              constraints: const BoxConstraints(minWidth: 32, minHeight: 32),
              icon: const Icon(Icons.remove_rounded, size: DlBitsIconSizes.md),
              onPressed: canDecrement ? onDecrement : null,
            ),
            IconButton(
              tooltip: 'Increase',
              visualDensity: VisualDensity.compact,
              constraints: const BoxConstraints(minWidth: 32, minHeight: 32),
              icon: const Icon(Icons.add_rounded, size: DlBitsIconSizes.md),
              onPressed: canIncrement ? onIncrement : null,
            ),
          ],
        ),
      ),
    );
  }
}

class SpeedLimitField extends StatelessWidget {
  const SpeedLimitField({
    super.key,
    required this.controller,
    required this.hintText,
    required this.onSelectPreset,
    this.enabled = true,
    this.errorText,
  });

  final TextEditingController controller;
  final bool enabled;
  final String? errorText;
  final String hintText;
  final ValueChanged<String> onSelectPreset;

  static const List<(String, String)> _presets = <(String, String)>[
    ('Unlimited', '0'),
    ('1M', '1M'),
    ('5M', '5M'),
    ('10M', '10M'),
    ('25M', '25M'),
  ];

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final semantics = DlBitsSemanticColors.of(context);
    final text = Theme.of(context).textTheme;
    final raw = controller.text.trim();
    final current = raw.isEmpty ? '0' : raw.toUpperCase();
    final canClear = enabled && raw.isNotEmpty && raw != '0';

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: <Widget>[
        TextField(
          controller: controller,
          enabled: enabled,
          style: text.bodyMedium?.copyWith(
            fontFeatures: const <FontFeature>[FontFeature.tabularFigures()],
          ),
          decoration: InputDecoration(
            hintText: hintText,
            errorText: errorText,
            suffixIcon: canClear
                ? IconButton(
                    tooltip: 'Set unlimited',
                    icon: const Icon(Icons.close_rounded, size: DlBitsIconSizes.md),
                    onPressed: () => onSelectPreset('0'),
                  )
                : null,
          ),
        ),
        if (enabled) ...[
          const SizedBox(height: DlBitsSpacing.sm),
          Wrap(
            spacing: DlBitsSpacing.sm,
            runSpacing: DlBitsSpacing.xs + DlBitsSpacing.xxs,
            children: <Widget>[
              for (final preset in _presets)
                Material(
                  color: current == preset.$2
                      ? scheme.primaryContainer.withValues(alpha: 0.65)
                      : scheme.surfaceContainer,
                  shape: RoundedRectangleBorder(
                    borderRadius: BorderRadius.circular(DlBitsRadii.tile),
                    side: BorderSide(
                      color: current == preset.$2
                          ? scheme.primary.withValues(alpha: 0.45)
                          : semantics.subtleBorder,
                      width: 1,
                    ),
                  ),
                  clipBehavior: Clip.antiAlias,
                  child: InkWell(
                    onTap: () => onSelectPreset(preset.$2),
                    child: Padding(
                      padding: const EdgeInsets.symmetric(
                        horizontal: DlBitsSpacing.md,
                        vertical: DlBitsSpacing.xs + DlBitsSpacing.xxs,
                      ),
                      child: Text(
                        preset.$1,
                        style: text.labelMedium?.copyWith(
                          color: current == preset.$2 ? scheme.primary : scheme.onSurface,
                          fontWeight: current == preset.$2 ? FontWeight.w700 : FontWeight.w500,
                          fontFeatures: const <FontFeature>[FontFeature.tabularFigures()],
                        ),
                      ),
                    ),
                  ),
                ),
            ],
          ),
        ],
      ],
    );
  }
}

class SettingsSectionFooter extends StatelessWidget {
  const SettingsSectionFooter({
    super.key,
    required this.label,
    required this.onReset,
  });

  final String label;
  final VoidCallback? onReset;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(top: DlBitsSpacing.md),
      child: Align(
        alignment: Alignment.centerLeft,
        child: TextButton.icon(
          onPressed: onReset,
          icon: const Icon(Icons.restart_alt_rounded, size: DlBitsIconSizes.md),
          label: Text(label),
        ),
      ),
    );
  }
}
