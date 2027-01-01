import 'package:flutter/material.dart';

import 'theme_presets.dart';

abstract final class DlBitsRadii {
  static const double card = 10;
  static const double dialog = 14;
  static const double sheet = 18;
  static const double input = 8;
  static const double panel = 10;
  static const double tile = 8;
  static const double badge = 6;
  static const double pill = 999;
}

abstract final class DlBitsSpacing {
  static const double xxs = 2;
  static const double xs = 4;
  static const double sm = 8;
  static const double md = 12;
  static const double lg = 16;
  static const double xl = 20;
  static const double xxl = 24;
}

abstract final class DlBitsIconSizes {
  static const double xxs = 13;
  static const double xs = 15;
  static const double sm = 16;
  static const double md = 18;
  static const double lg = 20;
  static const double xl = 22;
  static const double xxl = 24;
  static const double nav = 26;
}

abstract final class DlBitsBreakpoints {
  static const double desktopScaffold = 900;
  static const double desktopInspectorDock = 1100;
  static const double desktopRailAutoCollapse = 1150;
  static const double detailsCompactActions = 480;
  static const double aboutCardCompact = 320;
  static const double progressBarHeight = 4;
  static const double settingsTwoPane = 820;
  static const double settingsGridWide = 720;
  static const double settingsGridMedium = 500;
  static const double desktopListMaxWidth = 980;
  static const double desktopSidebarWidth = 216;
  static const double batchBarMaxWidth = 520;
  static const double proRowMinHeight = 64;
  static const double settingsMaxWidth = 760;
  static const double settingsPaneMaxWidth = 640;
  static const double addDialogMaxWidth = 520;
  static const double connectionMaxWidth = 460;
  static const double confirmDialogMaxWidth = 400;
  static const double statusMaxWidth = 360;
  static const double startupLogoWidth = 168;
  static const double inspectorWidthFactor = 0.34;
  static const double inspectorDefaultWidth = 340;
  static const double inspectorMinWidth = 280;
  static const double inspectorMaxWidth = 560;
  static const double navRailCollapsedWidth = 60;
  static const double navRailExpandedWidth = 216;
  static const double unifiedHeaderHeight = 48;
  static const double telemetryBarHeight = 28;
  static const double queueToolbarHeight = 36;
  static const double omniboxHeight = 34;
  static const double drawerWidth = 380;
  static const double drawerMinWidth = 320;
  static const double drawerMaxWidth = 520;
  static const double tableHeaderHeight = 30;
  static const double denseRowHeight = 38;
  static const double commandPaletteMaxWidth = 560;
  static const double tablePercentWidth = 38;
  static const double tableMetricsMinWidth = 160;
  static const double tableMetricsMaxWidth = 260;
  static const double tableActionSlotWidth = 34;
}

abstract final class DlBitsBrandColors {
  static const Color darkBackground = Color(0xFF0C0D10);
  static const Color lightBackground = Color(0xFFF7F6F2);
  static const Color darkForeground = Color(0xFFEDECE8);
  static const Color lightForeground = Color(0xFF121316);
  static const Color darkAccent = Color(0xFFE05A3F);
  static const Color lightAccent = Color(0xFFB83F27);
}

const List<String> _defaultThemePresets = <String>[
  'auto',
  'tokyo',
  'catppuccin',
  'nord',
  'gruvbox',
  'dracula',
  'rosepine',
  'kanagawa',
  'everforest',
  'solarized',
  'onedark',
  'mono',
];

List<String> get themePresets =>
    remoteThemeOrder.isNotEmpty ? remoteThemeOrder : _defaultThemePresets;

@immutable
class DlBitsSemanticColors extends ThemeExtension<DlBitsSemanticColors> {
  const DlBitsSemanticColors({
    required this.success,
    required this.warning,
    required this.paused,
    required this.danger,
    required this.engineAria2,
    required this.engineYtDlp,
    required this.progressTrack,
    required this.subtleBorder,
  });

  final Color success;
  final Color warning;
  final Color paused;
  final Color danger;
  final Color engineAria2;
  final Color engineYtDlp;
  final Color progressTrack;
  final Color subtleBorder;

  static DlBitsSemanticColors of(BuildContext context) {
    final ext = Theme.of(context).extension<DlBitsSemanticColors>();
    if (ext != null) {
      return ext;
    }
    final scheme = Theme.of(context).colorScheme;
    final tokens = tokensForPreset('tokyo', scheme.brightness);
    return DlBitsSemanticColors(
      success: tokens.success,
      warning: tokens.warning,
      paused: tokens.amber,
      danger: scheme.error,
      engineAria2: tokens.blue,
      engineYtDlp: scheme.secondary,
      progressTrack: scheme.secondaryContainer.withValues(alpha: 0.65),
      subtleBorder: scheme.outlineVariant.withValues(alpha: 0.45),
    );
  }

  @override
  DlBitsSemanticColors copyWith({
    Color? success,
    Color? warning,
    Color? paused,
    Color? danger,
    Color? engineAria2,
    Color? engineYtDlp,
    Color? progressTrack,
    Color? subtleBorder,
  }) {
    return DlBitsSemanticColors(
      success: success ?? this.success,
      warning: warning ?? this.warning,
      paused: paused ?? this.paused,
      danger: danger ?? this.danger,
      engineAria2: engineAria2 ?? this.engineAria2,
      engineYtDlp: engineYtDlp ?? this.engineYtDlp,
      progressTrack: progressTrack ?? this.progressTrack,
      subtleBorder: subtleBorder ?? this.subtleBorder,
    );
  }

  @override
  DlBitsSemanticColors lerp(ThemeExtension<DlBitsSemanticColors>? other, double t) {
    if (other is! DlBitsSemanticColors) {
      return this;
    }
    return DlBitsSemanticColors(
      success: Color.lerp(success, other.success, t) ?? success,
      warning: Color.lerp(warning, other.warning, t) ?? warning,
      paused: Color.lerp(paused, other.paused, t) ?? paused,
      danger: Color.lerp(danger, other.danger, t) ?? danger,
      engineAria2: Color.lerp(engineAria2, other.engineAria2, t) ?? engineAria2,
      engineYtDlp: Color.lerp(engineYtDlp, other.engineYtDlp, t) ?? engineYtDlp,
      progressTrack: Color.lerp(progressTrack, other.progressTrack, t) ?? progressTrack,
      subtleBorder: Color.lerp(subtleBorder, other.subtleBorder, t) ?? subtleBorder,
    );
  }
}

List<Color> themeSwatchColors(
  String preset,
  Brightness brightness, {
  Color? systemSeed,
}) {
  return themePreviewColors(preset, brightness, systemSeed: systemSeed).accents;
}

({Color surface, Color elevated, List<Color> accents}) themePreviewColors(
  String preset,
  Brightness brightness, {
  Color? systemSeed,
}) {
  if (preset == 'auto' && systemSeed != null) {
    final scheme = ColorScheme.fromSeed(seedColor: systemSeed, brightness: brightness);
    final tokens = tokensForPreset('tokyo', brightness);
    return (
      surface: scheme.surface,
      elevated: scheme.surfaceContainerHigh,
      accents: <Color>[scheme.primary, scheme.secondary, tokens.success, tokens.warning],
    );
  }
  final t = tokensForPreset(preset, brightness);
  return (
    surface: t.surface,
    elevated: t.elevated,
    accents: <Color>[t.primary, t.secondary, t.success, t.warning],
  );
}
