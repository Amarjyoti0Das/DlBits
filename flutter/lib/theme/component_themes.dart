import 'package:flutter/material.dart';

import 'text_styles.dart';
import 'theme_tokens.dart';

({NavigationRailThemeData rail, NavigationBarThemeData bar}) buildNavigationThemes(
  ColorScheme scheme,
) {
  final rail = NavigationRailThemeData(
    backgroundColor: scheme.surface,
    indicatorColor: scheme.primaryContainer,
    indicatorShape: const StadiumBorder(),
    selectedIconTheme: IconThemeData(color: scheme.primary, size: DlBitsIconSizes.xxl),
    unselectedIconTheme: IconThemeData(color: scheme.onSurfaceVariant, size: DlBitsIconSizes.xxl),
    selectedLabelTextStyle: TextStyle(
      color: scheme.primary,
      fontSize: 13,
      fontWeight: FontWeight.w700,
      fontFamilyFallback: sansFontFallback,
    ),
    unselectedLabelTextStyle: TextStyle(
      color: scheme.onSurfaceVariant,
      fontSize: 12.5,
      fontWeight: FontWeight.w600,
      fontFamilyFallback: sansFontFallback,
    ),
  );
  final bar = NavigationBarThemeData(
    height: 70,
    elevation: 0,
    surfaceTintColor: Colors.transparent,
    backgroundColor: scheme.surfaceContainerLow,
    indicatorColor: scheme.primaryContainer,
    indicatorShape: const StadiumBorder(),
    iconTheme: WidgetStateProperty.resolveWith((states) {
      final selected = states.contains(WidgetState.selected);
      return IconThemeData(
        size: DlBitsIconSizes.nav,
        color: selected ? scheme.onPrimaryContainer : scheme.onSurfaceVariant,
      );
    }),
    labelTextStyle: WidgetStateProperty.resolveWith((states) {
      final selected = states.contains(WidgetState.selected);
      return TextStyle(
        fontSize: 13,
        color: selected ? scheme.onSurface : scheme.onSurfaceVariant,
        fontWeight: selected ? FontWeight.w700 : FontWeight.w600,
        fontFamilyFallback: sansFontFallback,
      );
    }),
  );
  return (rail: rail, bar: bar);
}

({
  InputDecorationTheme input,
  DropdownMenuThemeData dropdown,
  DialogThemeData dialog,
}) buildInputAndDialogThemes(
  ColorScheme scheme,
  TextTheme softText,
  Color outline,
) {
  final input = InputDecorationTheme(
    filled: true,
    fillColor: scheme.surfaceContainerHighest.withValues(alpha: 0.42),
    floatingLabelBehavior: FloatingLabelBehavior.never,
    isDense: true,
    contentPadding: const EdgeInsets.symmetric(
      horizontal: DlBitsSpacing.md,
      vertical: DlBitsSpacing.sm,
    ),
    labelStyle: softText.bodyMedium?.copyWith(color: scheme.onSurfaceVariant),
    hintStyle: softText.bodyMedium?.copyWith(
      color: scheme.onSurfaceVariant.withValues(alpha: 0.65),
    ),
    border: OutlineInputBorder(
      borderRadius: BorderRadius.circular(DlBitsRadii.input),
      borderSide: BorderSide(color: outline, width: 1),
    ),
    enabledBorder: OutlineInputBorder(
      borderRadius: BorderRadius.circular(DlBitsRadii.input),
      borderSide: BorderSide(color: outline, width: 1),
    ),
    focusedBorder: OutlineInputBorder(
      borderRadius: BorderRadius.circular(DlBitsRadii.input),
      borderSide: BorderSide(color: scheme.primary, width: 1.2),
    ),
    errorBorder: OutlineInputBorder(
      borderRadius: BorderRadius.circular(DlBitsRadii.input),
      borderSide: BorderSide(color: scheme.error, width: 1),
    ),
    focusedErrorBorder: OutlineInputBorder(
      borderRadius: BorderRadius.circular(DlBitsRadii.input),
      borderSide: BorderSide(color: scheme.error, width: 1.2),
    ),
    disabledBorder: OutlineInputBorder(
      borderRadius: BorderRadius.circular(DlBitsRadii.input),
      borderSide: BorderSide(color: outline.withValues(alpha: 0.5), width: 1),
    ),
  );
  final dropdown = DropdownMenuThemeData(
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
  );
  final dialog = DialogThemeData(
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
  );
  return (input: input, dropdown: dropdown, dialog: dialog);
}

({
  FilledButtonThemeData filled,
  OutlinedButtonThemeData outlined,
  TextButtonThemeData text,
  SegmentedButtonThemeData segmented,
  SwitchThemeData toggle,
  ChipThemeData chip,
}) buildControlThemes(
  ColorScheme scheme,
  TextTheme softText,
  Color outline,
) {
  return (
    filled: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        elevation: 0,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.input)),
        textStyle: softText.labelLarge,
        padding: const EdgeInsets.symmetric(
          horizontal: DlBitsSpacing.md,
          vertical: DlBitsSpacing.sm,
        ),
      ),
    ),
    outlined: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.input)),
        side: BorderSide(color: outline, width: 1),
        textStyle: softText.labelLarge,
        padding: const EdgeInsets.symmetric(
          horizontal: DlBitsSpacing.md,
          vertical: DlBitsSpacing.sm,
        ),
      ),
    ),
    text: TextButtonThemeData(
      style: TextButton.styleFrom(
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(DlBitsRadii.input)),
        textStyle: softText.labelLarge,
      ),
    ),
    segmented: SegmentedButtonThemeData(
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
    toggle: SwitchThemeData(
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
    chip: ChipThemeData(
      shape: const StadiumBorder(),
      side: BorderSide(color: outline),
      selectedColor: scheme.primaryContainer,
      checkmarkColor: scheme.primary,
      labelStyle: softText.labelMedium,
    ),
  );
}
