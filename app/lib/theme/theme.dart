import 'package:flutter/material.dart';

import '../core/timings.dart';
import 'theme_presets.dart';

abstract final class DlBitsRadii {
  static const double card = 18;
  static const double dialog = 22;
  static const double sheet = 26;
  static const double input = 14;
  static const double panel = 14;
  static const double tile = 10;
  static const double badge = 10;
  static const double pill = 999;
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
      subtleBorder: scheme.outlineVariant.withValues(alpha: 0.35),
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
  if (preset == 'auto' && systemSeed != null) {
    final scheme = ColorScheme.fromSeed(seedColor: systemSeed, brightness: brightness);
    final tokens = tokensForPreset('tokyo', brightness);
    return <Color>[scheme.primary, scheme.secondary, tokens.success, tokens.warning];
  }
  final t = tokensForPreset(preset, brightness);
  return <Color>[t.primary, t.secondary, t.success, t.warning];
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

ThemeData appThemeForPreset(
  String preset,
  Brightness brightness, {
  Color? systemSeed,
}) {
  final dark = brightness == Brightness.dark;
  final tokens = tokensForPreset(preset, brightness);
  final ColorScheme scheme;
  if (preset == 'auto' && systemSeed != null) {
    scheme = ColorScheme.fromSeed(
      seedColor: systemSeed,
      brightness: brightness,
    );
  } else {
    final base = ColorScheme.fromSeed(
      seedColor: tokens.primary,
      brightness: brightness,
    );
    scheme = base.copyWith(
      primary: tokens.primary,
      onPrimary: tokens.onPrimary,
      primaryContainer: tokens.primary.withValues(alpha: dark ? 0.22 : 0.14),
      onPrimaryContainer: dark ? tokens.text : tokens.primary,
      secondary: tokens.secondary,
      secondaryContainer: tokens.elevated,
      onSecondaryContainer: tokens.text,
      error: tokens.danger,
      errorContainer: tokens.danger.withValues(alpha: dark ? 0.22 : 0.12),
      onErrorContainer: dark ? tokens.danger : tokens.danger,
      surface: tokens.surface,
      onSurface: tokens.text,
      onSurfaceVariant: tokens.muted,
      outline: tokens.muted,
      outlineVariant: tokens.border,
      surfaceContainerLow: tokens.elevated,
      surfaceContainer: tokens.elevated,
      surfaceContainerHigh: tokens.surfaceHigh,
      surfaceContainerHighest: tokens.surfaceHigh,
    );
  }

  final semantics = DlBitsSemanticColors(
    success: tokens.success,
    warning: tokens.warning,
    paused: tokens.amber,
    danger: tokens.danger,
    engineAria2: tokens.blue,
    engineYtDlp: tokens.secondary,
    progressTrack: scheme.outlineVariant.withValues(alpha: dark ? 0.42 : 0.5),
    subtleBorder: scheme.outlineVariant.withValues(
      alpha: dark ? 0.30 : 0.42,
    ),
  );
  final outline = semantics.subtleBorder;
  const sansFallback = <String>['Inter', 'Roboto', 'Noto Sans', 'sans-serif'];
  final baseText = (dark ? Typography.material2021().white : Typography.material2021().black).apply(
    bodyColor: scheme.onSurface,
    displayColor: scheme.onSurface,
    fontFamilyFallback: sansFallback,
  );
  final softText = baseText.copyWith(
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
      fontSize: 15,
      fontWeight: FontWeight.w700,
      letterSpacing: -0.1,
      height: 1.34,
    ),
    bodyLarge: baseText.bodyLarge?.copyWith(
      fontSize: 15,
      fontWeight: FontWeight.w500,
      letterSpacing: 0.0,
      height: 1.42,
    ),
    bodyMedium: baseText.bodyMedium?.copyWith(
      fontSize: 14,
      fontWeight: FontWeight.w500,
      letterSpacing: 0.05,
      height: 1.4,
    ),
    bodySmall: baseText.bodySmall?.copyWith(
      fontSize: 12.5,
      fontWeight: FontWeight.w500,
      letterSpacing: 0.1,
      height: 1.36,
    ),
    labelLarge: baseText.labelLarge?.copyWith(
      fontSize: 13.5,
      fontWeight: FontWeight.w700,
      letterSpacing: 0.05,
    ),
    labelMedium: baseText.labelMedium?.copyWith(
      fontSize: 12,
      fontWeight: FontWeight.w700,
      letterSpacing: 0.15,
    ),
    labelSmall: baseText.labelSmall?.copyWith(
      fontSize: 11,
      fontWeight: FontWeight.w700,
      letterSpacing: 0.2,
    ),
  );
  return ThemeData(
    useMaterial3: true,
    colorScheme: scheme,
    extensions: <ThemeExtension<dynamic>>[semantics],
    textTheme: softText,
    scaffoldBackgroundColor: scheme.surface,
    pageTransitionsTheme: const PageTransitionsTheme(
      builders: <TargetPlatform, PageTransitionsBuilder>{
        TargetPlatform.android: FadeForwardsPageTransitionsBuilder(),
        TargetPlatform.linux: FadeForwardsPageTransitionsBuilder(),
        TargetPlatform.windows: FadeForwardsPageTransitionsBuilder(),
        TargetPlatform.macOS: FadeForwardsPageTransitionsBuilder(),
        TargetPlatform.iOS: FadeForwardsPageTransitionsBuilder(),
      },
    ),
    dividerTheme: DividerThemeData(
      color: outline,
      thickness: 1,
      space: 1,
    ),
    iconTheme: IconThemeData(
      color: scheme.onSurfaceVariant,
      size: 22,
    ),
    appBarTheme: AppBarTheme(
      backgroundColor: scheme.surface,
      foregroundColor: scheme.onSurface,
      surfaceTintColor: Colors.transparent,
      scrolledUnderElevation: 0,
      centerTitle: false,
      titleSpacing: 16,
      titleTextStyle: TextStyle(
        color: scheme.onSurface,
        fontSize: 23,
        fontWeight: FontWeight.w800,
        letterSpacing: -0.35,
        fontFamilyFallback: sansFallback,
      ),
    ),
    cardTheme: CardThemeData(
      elevation: 0,
      color: scheme.surfaceContainerLow,
      surfaceTintColor: Colors.transparent,
      margin: const EdgeInsets.symmetric(horizontal: 12, vertical: 5),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.card),
        side: BorderSide(color: outline, width: 1),
      ),
    ),
    navigationRailTheme: NavigationRailThemeData(
      backgroundColor: scheme.surface,
      indicatorColor: scheme.primaryContainer,
      indicatorShape: const StadiumBorder(),
      selectedIconTheme: IconThemeData(color: scheme.primary, size: 24),
      unselectedIconTheme: IconThemeData(color: scheme.onSurfaceVariant, size: 24),
      selectedLabelTextStyle: TextStyle(
        color: scheme.primary,
        fontSize: 13,
        fontWeight: FontWeight.w700,
        fontFamilyFallback: sansFallback,
      ),
      unselectedLabelTextStyle: TextStyle(
        color: scheme.onSurfaceVariant,
        fontSize: 12.5,
        fontWeight: FontWeight.w600,
        fontFamilyFallback: sansFallback,
      ),
    ),
    navigationBarTheme: NavigationBarThemeData(
      height: 70,
      elevation: 0,
      surfaceTintColor: Colors.transparent,
      backgroundColor: scheme.surfaceContainerLow,
      indicatorColor: scheme.primaryContainer,
      indicatorShape: const StadiumBorder(),
      iconTheme: WidgetStateProperty.resolveWith((states) {
        final selected = states.contains(WidgetState.selected);
        return IconThemeData(
          size: 26,
          color: selected ? scheme.onPrimaryContainer : scheme.onSurfaceVariant,
        );
      }),
      labelTextStyle: WidgetStateProperty.resolveWith((states) {
        final selected = states.contains(WidgetState.selected);
        return TextStyle(
          fontSize: 13,
          color: selected ? scheme.onSurface : scheme.onSurfaceVariant,
          fontWeight: selected ? FontWeight.w700 : FontWeight.w600,
          fontFamilyFallback: sansFallback,
        );
      }),
    ),
    chipTheme: ChipThemeData(
      shape: const StadiumBorder(),
      side: BorderSide(color: outline),
      selectedColor: scheme.primaryContainer,
      checkmarkColor: scheme.primary,
      labelStyle: softText.labelMedium,
    ),
    segmentedButtonTheme: SegmentedButtonThemeData(
      style: ButtonStyle(
        shape: const WidgetStatePropertyAll(StadiumBorder()),
        side: WidgetStatePropertyAll(BorderSide(color: outline)),
        backgroundColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.selected)) {
            return scheme.primaryContainer;
          }
          return scheme.surfaceContainerLow;
        }),
        foregroundColor: WidgetStateProperty.resolveWith((states) {
          if (states.contains(WidgetState.selected)) {
            return scheme.onPrimaryContainer;
          }
          return scheme.onSurfaceVariant;
        }),
      ),
    ),
    switchTheme: SwitchThemeData(
      thumbColor: WidgetStateProperty.resolveWith((states) {
        if (states.contains(WidgetState.selected)) {
          return scheme.onPrimary;
        }
        return scheme.outline;
      }),
      trackColor: WidgetStateProperty.resolveWith((states) {
        if (states.contains(WidgetState.selected)) {
          return scheme.primary;
        }
        return scheme.surfaceContainerHighest;
      }),
      trackOutlineColor: WidgetStateProperty.resolveWith((states) {
        if (states.contains(WidgetState.selected)) {
          return Colors.transparent;
        }
        return outline;
      }),
    ),
    progressIndicatorTheme: ProgressIndicatorThemeData(
      color: scheme.primary,
      linearTrackColor: semantics.progressTrack,
      linearMinHeight: 7,
      borderRadius: BorderRadius.circular(DlBitsRadii.pill),
    ),
    checkboxTheme: CheckboxThemeData(
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.badge)),
    ),
    scrollbarTheme: ScrollbarThemeData(
      thickness: const WidgetStatePropertyAll(6),
      radius: Radius.circular(DlBitsRadii.pill),
      thumbColor: WidgetStatePropertyAll(scheme.outlineVariant.withValues(alpha: 0.7)),
    ),
    tooltipTheme: TooltipThemeData(
      waitDuration: DlBitsTimings.tooltipWait,
      decoration: BoxDecoration(
        color: scheme.inverseSurface,
        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
      ),
      textStyle: softText.labelSmall?.copyWith(color: scheme.onInverseSurface),
      padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
    ),
    bottomSheetTheme: BottomSheetThemeData(
      elevation: 0,
      surfaceTintColor: Colors.transparent,
      backgroundColor: scheme.surfaceContainerLow,
      showDragHandle: true,
      dragHandleColor: scheme.outlineVariant,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(top: Radius.circular(DlBitsRadii.sheet)),
      ),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        elevation: 0,
        shape: const StadiumBorder(),
        textStyle: softText.labelLarge,
        padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 11),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        shape: const StadiumBorder(),
        side: BorderSide(color: scheme.outlineVariant, width: 1),
        textStyle: softText.labelLarge,
        padding: const EdgeInsets.symmetric(horizontal: 18, vertical: 11),
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(
        shape: const StadiumBorder(),
        textStyle: softText.labelLarge,
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: scheme.surfaceContainerHighest.withValues(alpha: 0.65),
      floatingLabelBehavior: FloatingLabelBehavior.never,
      isDense: false,
      contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 13),
      labelStyle: softText.bodyMedium?.copyWith(color: scheme.onSurfaceVariant),
      hintStyle: softText.bodyMedium?.copyWith(
        color: scheme.onSurfaceVariant.withValues(alpha: 0.7),
      ),
      border: OutlineInputBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.input),
        borderSide: BorderSide.none,
      ),
      enabledBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.input),
        borderSide: BorderSide.none,
      ),
      focusedBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.input),
        borderSide: BorderSide(color: scheme.primary, width: 1.6),
      ),
      errorBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.input),
        borderSide: BorderSide(color: scheme.error, width: 1.3),
      ),
      focusedErrorBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.input),
        borderSide: BorderSide(color: scheme.error, width: 1.6),
      ),
      disabledBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.input),
        borderSide: BorderSide.none,
      ),
    ),
    dropdownMenuTheme: DropdownMenuThemeData(
      textStyle: softText.bodyMedium?.copyWith(
        color: scheme.onSurface,
        fontWeight: FontWeight.w500,
      ),
      menuStyle: MenuStyle(
        backgroundColor: WidgetStatePropertyAll(scheme.surfaceContainerLow),
        surfaceTintColor: const WidgetStatePropertyAll(Colors.transparent),
        shape: WidgetStatePropertyAll(
          RoundedRectangleBorder(
            borderRadius: BorderRadius.circular(DlBitsRadii.input),
            side: BorderSide(color: outline, width: 1),
          ),
        ),
      ),
    ),
    dialogTheme: DialogThemeData(
      elevation: 0,
      surfaceTintColor: Colors.transparent,
      backgroundColor: scheme.surfaceContainerLow,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.dialog),
        side: BorderSide(color: outline, width: 1),
      ),
      titleTextStyle: softText.titleMedium?.copyWith(
        color: scheme.onSurface,
        fontWeight: FontWeight.w700,
      ),
      contentTextStyle: softText.bodyMedium?.copyWith(color: scheme.onSurface),
    ),
    listTileTheme: ListTileThemeData(
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
      iconColor: scheme.onSurfaceVariant,
      titleTextStyle: softText.bodyLarge?.copyWith(color: scheme.onSurface),
      subtitleTextStyle: softText.bodySmall?.copyWith(
        color: scheme.onSurfaceVariant,
      ),
    ),
    floatingActionButtonTheme: FloatingActionButtonThemeData(
      elevation: 1,
      highlightElevation: 2,
      backgroundColor: scheme.primaryContainer,
      foregroundColor: scheme.onPrimaryContainer,
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.panel)),
    ),
    snackBarTheme: SnackBarThemeData(
      elevation: 2,
      behavior: SnackBarBehavior.floating,
      backgroundColor: scheme.inverseSurface,
      contentTextStyle: softText.bodyMedium?.copyWith(color: scheme.onInverseSurface),
      shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.tile)),
    ),
    popupMenuTheme: PopupMenuThemeData(
      elevation: 3,
      surfaceTintColor: Colors.transparent,
      color: scheme.surfaceContainerLow,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.panel),
        side: BorderSide(color: outline, width: 1),
      ),
      textStyle: softText.bodyMedium?.copyWith(color: scheme.onSurface),
      labelTextStyle: WidgetStatePropertyAll(
        softText.bodyMedium?.copyWith(color: scheme.onSurface),
      ),
    ),
  );
}
