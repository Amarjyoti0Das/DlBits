import 'package:flutter/material.dart';

const List<String> sansFontFallback = <String>['Inter', 'Roboto', 'Noto Sans', 'sans-serif'];

abstract final class DlBitsTextStyles {
  static const List<String> monoFallback = <String>[
    'JetBrains Mono',
    'Fira Code',
    'Roboto Mono',
    'monospace',
  ];

  static TextStyle statusChip(Color color) => TextStyle(
        color: color,
        fontSize: 10.5,
        fontWeight: FontWeight.w700,
        letterSpacing: 0.35,
        height: 1.0,
      );

  static TextStyle metaTag(Color color) => TextStyle(
        color: color,
        fontSize: 10.5,
        fontWeight: FontWeight.w600,
        fontFeatures: const [FontFeature.tabularFigures()],
        height: 1.0,
      );

  static TextStyle engineTag(Color color) => TextStyle(
        color: color,
        fontSize: 11.5,
        fontWeight: FontWeight.w600,
        letterSpacing: 0.2,
      );

  static TextStyle inspectorStatLabel(TextStyle? base, Color color) =>
      (base ?? const TextStyle()).copyWith(
        color: color,
        fontSize: 10,
        letterSpacing: 0.5,
        fontWeight: FontWeight.w600,
      );

  static TextStyle monoMetric(
    Color color, {
    double fontSize = 10.5,
    FontWeight fontWeight = FontWeight.w600,
  }) =>
      TextStyle(
        color: color,
        fontSize: fontSize,
        fontWeight: fontWeight,
        fontFamilyFallback: monoFallback,
        fontFeatures: const [FontFeature.tabularFigures()],
        height: 1.2,
      );

  static TextStyle monoMetricSubtle(Color color) => monoMetric(
        color,
        fontSize: 10.5,
        fontWeight: FontWeight.w500,
      );

  static TextStyle monoMetricMedium(Color color) => monoMetric(
        color,
        fontSize: 12,
        fontWeight: FontWeight.w700,
      );

  static TextStyle monoKeyCap(Color color) => monoMetric(
        color,
        fontSize: 10,
        fontWeight: FontWeight.w600,
      );

  static TextStyle subtitleCompact(TextStyle? base, Color color) =>
      (base ?? const TextStyle()).copyWith(
        color: color,
        fontSize: 11.5,
      );
}

TextTheme buildTextTheme(ColorScheme scheme, bool dark) {
  final baseText =
      (dark ? Typography.material2021().white : Typography.material2021().black).apply(
    bodyColor: scheme.onSurface,
    displayColor: scheme.onSurface,
    fontFamilyFallback: sansFontFallback,
  );
  return baseText.copyWith(
    headlineSmall: baseText.headlineSmall?.copyWith(
      fontSize: 24,
      fontWeight: FontWeight.w800,
      letterSpacing: -0.4,
      height: 1.24,
    ),
    titleLarge: baseText.titleLarge?.copyWith(
      fontSize: 20,
      fontWeight: FontWeight.w700,
      letterSpacing: -0.3,
      height: 1.28,
    ),
    titleMedium: baseText.titleMedium?.copyWith(
      fontSize: 17,
      fontWeight: FontWeight.w700,
      letterSpacing: -0.2,
      height: 1.32,
    ),
    titleSmall: baseText.titleSmall?.copyWith(
      fontSize: 14,
      fontWeight: FontWeight.w700,
      letterSpacing: -0.1,
      height: 1.32,
    ),
    bodyLarge: baseText.bodyLarge?.copyWith(
      fontSize: 14,
      fontWeight: FontWeight.w500,
      letterSpacing: 0.0,
      height: 1.4,
    ),
    bodyMedium: baseText.bodyMedium?.copyWith(
      fontSize: 13,
      fontWeight: FontWeight.w500,
      letterSpacing: 0.0,
      height: 1.38,
    ),
    bodySmall: baseText.bodySmall?.copyWith(
      fontSize: 12,
      fontWeight: FontWeight.w500,
      letterSpacing: 0.05,
      height: 1.34,
    ),
    labelLarge: baseText.labelLarge?.copyWith(
      fontSize: 12.5,
      fontWeight: FontWeight.w600,
      letterSpacing: 0.05,
    ),
    labelMedium: baseText.labelMedium?.copyWith(
      fontSize: 11.5,
      fontWeight: FontWeight.w600,
      letterSpacing: 0.1,
    ),
    labelSmall: baseText.labelSmall?.copyWith(
      fontSize: 10.5,
      fontWeight: FontWeight.w600,
      letterSpacing: 0.15,
    ),
  );
}
