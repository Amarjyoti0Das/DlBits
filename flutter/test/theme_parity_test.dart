import 'dart:convert';
import 'dart:io';

import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/theme/theme_presets.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('bootstrap tokens and default preset order match assets/themes.json', () {
    resetRemoteThemes();
    final raw = File('assets/themes.json').readAsStringSync();
    final payload = jsonDecode(raw) as Map<String, dynamic>;
    final expectedOrder = (payload['order'] as List<dynamic>)
        .map((e) => e.toString().trim().toLowerCase())
        .toList();

    expect(themePresets, expectedOrder);

    final beforeDark = tokensForPreset('tokyo', Brightness.dark);
    final beforeLight = tokensForPreset('tokyo', Brightness.light);

    expect(applyRemoteThemes(payload), isTrue);
    expect(themePresets, expectedOrder);

    final afterDark = tokensForPreset('tokyo', Brightness.dark);
    final afterLight = tokensForPreset('tokyo', Brightness.light);

    void expectTokensMatch(PresetTokens actual, PresetTokens expected) {
      expect(actual.primary, expected.primary);
      expect(actual.secondary, expected.secondary);
      expect(actual.success, expected.success);
      expect(actual.warning, expected.warning);
      expect(actual.danger, expected.danger);
      expect(actual.text, expected.text);
      expect(actual.muted, expected.muted);
      expect(actual.border, expected.border);
      expect(actual.surface, expected.surface);
      expect(actual.elevated, expected.elevated);
      expect(actual.surfaceHigh, expected.surfaceHigh);
      expect(actual.onPrimary, expected.onPrimary);
      expect(actual.amber, expected.amber);
      expect(actual.blue, expected.blue);
    }

    expectTokensMatch(beforeDark, afterDark);
    expectTokensMatch(beforeLight, afterLight);
    resetRemoteThemes();
  });
}
