import 'package:flutter/material.dart';

import '../core/timings.dart';
import 'component_themes.dart';
import 'text_styles.dart';
import 'theme_presets.dart';
import 'theme_tokens.dart';

export 'text_styles.dart' show DlBitsTextStyles;
export 'theme_tokens.dart';

ColorScheme _buildColorScheme(
  String preset,
  Brightness brightness,
  PresetTokens tokens, {
  Color? systemSeed,
}) {
  final dark = brightness == Brightness.dark;
  if (preset == 'auto' && systemSeed != null) {
    return ColorScheme.fromSeed(
      seedColor: systemSeed,
      brightness: brightness,
    );
  }
  final base = ColorScheme.fromSeed(
    seedColor: tokens.primary,
    brightness: brightness,
  );
  return base.copyWith(
    primary: tokens.primary,
    onPrimary: tokens.onPrimary,
    primaryContainer: tokens.primary.withValues(alpha: dark ? 0.22 : 0.14),
    onPrimaryContainer: dark ? tokens.text : tokens.primary,
    secondary: tokens.secondary,
    secondaryContainer: tokens.elevated,
    onSecondaryContainer: tokens.text,
    error: tokens.danger,
    errorContainer: tokens.danger.withValues(alpha: dark ? 0.22 : 0.12),
    onErrorContainer: tokens.danger,
    surface: tokens.surface,
    onSurface: tokens.text,
    onSurfaceVariant: tokens.muted,
    outline: tokens.muted,
    outlineVariant: tokens.border,
    surfaceContainerLowest: tokens.surface,
    surfaceContainerLow: Color.lerp(tokens.surface, tokens.elevated, 0.65)!,
    surfaceContainer: tokens.elevated,
    surfaceContainerHigh: Color.lerp(tokens.elevated, tokens.surfaceHigh, 0.55)!,
    surfaceContainerHighest: tokens.surfaceHigh,
  );
}

ThemeData appThemeForPreset(
  String preset,
  Brightness brightness, {
  Color? systemSeed,
}) {
  final dark = brightness == Brightness.dark;
  final tokens = tokensForPreset(preset, brightness);
  final scheme = _buildColorScheme(preset, brightness, tokens, systemSeed: systemSeed);
  final semantics = DlBitsSemanticColors(
    success: tokens.success,
    warning: tokens.warning,
    paused: tokens.amber,
    danger: tokens.danger,
    engineAria2: tokens.blue,
    engineYtDlp: tokens.secondary,
    progressTrack: scheme.outlineVariant.withValues(alpha: dark ? 0.42 : 0.5),
    subtleBorder: scheme.outlineVariant.withValues(
      alpha: dark ? 0.40 : 0.52,
    ),
  );
  final outline = semantics.subtleBorder;
  final softText = buildTextTheme(scheme, dark);
  final navThemes = buildNavigationThemes(scheme);
  final inputDialog = buildInputAndDialogThemes(scheme, softText, outline);
  final controls = buildControlThemes(scheme, softText, outline);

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
      size: DlBitsIconSizes.xl,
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
        fontFamilyFallback: sansFontFallback,
      ),
    ),
    cardTheme: CardThemeData(
      elevation: 0,
      color: scheme.surfaceContainerLow,
      surfaceTintColor: Colors.transparent,
      margin: const EdgeInsets.symmetric(
        horizontal: DlBitsSpacing.md,
        vertical: DlBitsSpacing.xs,
      ),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(DlBitsRadii.card),
        side: BorderSide(color: outline, width: 1),
      ),
    ),
    navigationRailTheme: navThemes.rail,
    navigationBarTheme: navThemes.bar,
    chipTheme: controls.chip,
    segmentedButtonTheme: controls.segmented,
    switchTheme: controls.toggle,
    progressIndicatorTheme: ProgressIndicatorThemeData(
      color: scheme.primary,
      linearTrackColor: semantics.progressTrack,
      linearMinHeight: DlBitsBreakpoints.progressBarHeight,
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
      padding: const EdgeInsets.symmetric(
        horizontal: DlBitsSpacing.sm,
        vertical: DlBitsSpacing.xs,
      ),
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
    filledButtonTheme: controls.filled,
    outlinedButtonTheme: controls.outlined,
    textButtonTheme: controls.text,
    inputDecorationTheme: inputDialog.input,
    dropdownMenuTheme: inputDialog.dropdown,
    dialogTheme: inputDialog.dialog,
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
