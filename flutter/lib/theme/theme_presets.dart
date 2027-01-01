import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart' show rootBundle;

class PresetTokens {
  const PresetTokens({
    required this.primary,
    required this.secondary,
    required this.success,
    required this.warning,
    required this.danger,
    required this.text,
    required this.muted,
    required this.border,
    required this.surface,
    required this.elevated,
    required this.surfaceHigh,
    required this.onPrimary,
    required this.amber,
    required this.blue,
  });

  final Color primary;
  final Color secondary;
  final Color success;
  final Color warning;
  final Color danger;
  final Color text;
  final Color muted;
  final Color border;
  final Color surface;
  final Color elevated;
  final Color surfaceHigh;
  final Color onPrimary;
  final Color amber;
  final Color blue;
}

final Map<String, ({PresetTokens light, PresetTokens dark})> _remotePresets =
    <String, ({PresetTokens light, PresetTokens dark})>{};
List<String> _remoteOrder = const <String>[];

List<String> get remoteThemeOrder => List<String>.unmodifiable(_remoteOrder);

const Map<String, String> themeDisplayNames = <String, String>{
  'auto': 'System',
  'tokyo': 'Tokyo Night',
  'catppuccin': 'Catppuccin',
  'nord': 'Nord',
  'gruvbox': 'Gruvbox',
  'dracula': 'Dracula',
  'rosepine': 'Ros\u00e9 Pine',
  'kanagawa': 'Kanagawa',
  'everforest': 'Everforest',
  'solarized': 'Solarized',
  'onedark': 'One Dark',
  'mono': 'Mono',
};

String themeDisplayNameFor(String preset) {
  return themeDisplayNames[preset] ?? preset;
}

Future<bool> loadBundledThemes() async {
  try {
    final raw = await rootBundle.loadString('assets/themes.json');
    final decoded = jsonDecode(raw);
    if (decoded is Map<String, dynamic>) {
      return applyRemoteThemes(decoded);
    }
  } catch (_) {}
  return false;
}

Color? _parseHexColor(Object? raw) {
  if (raw is! String) {
    return null;
  }
  final hex = raw.trim();
  if (!hex.startsWith('#')) {
    return null;
  }
  final digits = hex.substring(1);
  if (digits.length != 6) {
    return null;
  }
  final parsed = int.tryParse(digits, radix: 16);
  if (parsed == null) {
    return null;
  }
  return Color(0xFF000000 | parsed);
}

PresetTokens? _parseRemotePalette(
  Object? raw, {
  required Brightness brightness,
  required PresetTokens fallback,
}) {
  if (raw is! Map) {
    return null;
  }
  final key = brightness == Brightness.dark ? 'dark' : 'light';
  Color pick(String name, Color fallbackColor) {
    final pair = raw[name];
    if (pair is Map) {
      final color = _parseHexColor(pair[key]);
      if (color != null) {
        return color;
      }
    }
    return fallbackColor;
  }

  final hasHex = raw.values.any((pair) => pair is Map && _parseHexColor(pair[key]) != null);
  if (!hasHex) {
    return null;
  }

  final surface = pick('surface', fallback.surface);
  final elevated = pick('elevated', fallback.elevated);
  final surfaceHigh = pick(
    'surface_high',
    Color.lerp(elevated, pick('border', fallback.border), 0.25) ?? fallback.surfaceHigh,
  );
  return PresetTokens(
    primary: pick('primary', fallback.primary),
    secondary: pick('secondary', fallback.secondary),
    success: pick('success', fallback.success),
    warning: pick('warning', fallback.warning),
    danger: pick('danger', fallback.danger),
    text: pick('text', fallback.text),
    muted: pick('muted', fallback.muted),
    border: pick('border', fallback.border),
    surface: surface,
    elevated: elevated,
    surfaceHigh: surfaceHigh,
    onPrimary: pick('pill_fg', fallback.onPrimary),
    amber: pick('amber', fallback.amber),
    blue: pick('blue', fallback.blue),
  );
}

bool applyRemoteThemes(Map<String, dynamic> payload) {
  final rawPalettes = payload['palettes'];
  if (rawPalettes is! Map) {
    return false;
  }
  var updated = false;
  final nextOrder = <String>[];
  final rawOrder = payload['order'];
  if (rawOrder is List) {
    for (final entry in rawOrder) {
      final name = entry?.toString().trim().toLowerCase() ?? '';
      if (name.isNotEmpty && !nextOrder.contains(name)) {
        nextOrder.add(name);
      }
    }
  }
  for (final entry in rawPalettes.entries) {
    final name = entry.key.toString().trim().toLowerCase();
    if (name.isEmpty || name == 'auto') {
      continue;
    }
    final lightFallback = _bootstrapTokens(Brightness.light);
    final darkFallback = _bootstrapTokens(Brightness.dark);
    final light = _parseRemotePalette(
      entry.value,
      brightness: Brightness.light,
      fallback: lightFallback,
    );
    final dark = _parseRemotePalette(
      entry.value,
      brightness: Brightness.dark,
      fallback: darkFallback,
    );
    if (light != null && dark != null) {
      _remotePresets[name] = (light: light, dark: dark);
      updated = true;
    }
  }
  if (nextOrder.isNotEmpty) {
    _remoteOrder = nextOrder;
  }
  return updated;
}

void resetRemoteThemes() {
  _remotePresets.clear();
  _remoteOrder = const <String>[];
}

PresetTokens tokensForPreset(String preset, Brightness brightness) {
  final normalized = preset.trim().toLowerCase();
  final remote = _remotePresets[normalized];
  if (remote != null) {
    return brightness == Brightness.dark ? remote.dark : remote.light;
  }
  return _bootstrapTokens(brightness);
}

PresetTokens _bootstrapTokens(Brightness brightness) {
  final dark = brightness == Brightness.dark;
  return dark
      ? const PresetTokens(
          primary: Color(0xFF7AA2F7),
          secondary: Color(0xFFBB9AF7),
          success: Color(0xFF9ECE6A),
          warning: Color(0xFFE0AF68),
          danger: Color(0xFFF7768E),
          text: Color(0xFFC0CAF5),
          muted: Color(0xFF848CB5),
          border: Color(0xFF414868),
          surface: Color(0xFF1A1B26),
          elevated: Color(0xFF24283B),
          surfaceHigh: Color(0xFF2F354D),
          onPrimary: Color(0xFFFFFFFF),
          amber: Color(0xFFE0AF68),
          blue: Color(0xFF7DCFFF),
        )
      : const PresetTokens(
          primary: Color(0xFF2E5AAC),
          secondary: Color(0xFF7847BD),
          success: Color(0xFF2E7D32),
          warning: Color(0xFFB26A00),
          danger: Color(0xFFC62828),
          text: Color(0xFF1F2937),
          muted: Color(0xFF5B6472),
          border: Color(0xFFC8D0DF),
          surface: Color(0xFFF5F7FB),
          elevated: Color(0xFFE9EDF5),
          surfaceHigh: Color(0xFFDCE2EE),
          onPrimary: Color(0xFFFFFFFF),
          amber: Color(0xFF9A6700),
          blue: Color(0xFF0969DA),
        );
}
