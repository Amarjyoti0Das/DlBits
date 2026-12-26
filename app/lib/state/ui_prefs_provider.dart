import 'dart:convert';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:path_provider/path_provider.dart';

enum SortField { added, title, progress, speed, size }

enum ConnectionMode { localManaged, remote }

class UiPrefs {
  const UiPrefs({
    this.themeMode = ThemeMode.system,
    this.themePreset = 'auto',
    this.compactCards = false,
    this.showSpeedMeters = true,
    this.hapticFeedback = true,
    this.confirmBeforeClear = true,
    this.sortField = SortField.added,
    this.sortDescending = false,
    this.connectionMode = ConnectionMode.localManaged,
    this.remoteUrl = '',
    this.remoteToken = '',
  });

  final ThemeMode themeMode;
  final String themePreset;
  final bool compactCards;
  final bool showSpeedMeters;
  final bool hapticFeedback;
  final bool confirmBeforeClear;
  final SortField sortField;
  final bool sortDescending;
  final ConnectionMode connectionMode;
  final String remoteUrl;
  final String remoteToken;

  UiPrefs copyWith({
    ThemeMode? themeMode,
    String? themePreset,
    bool? compactCards,
    bool? showSpeedMeters,
    bool? hapticFeedback,
    bool? confirmBeforeClear,
    SortField? sortField,
    bool? sortDescending,
    ConnectionMode? connectionMode,
    String? remoteUrl,
    String? remoteToken,
  }) =>
      UiPrefs(
        themeMode: themeMode ?? this.themeMode,
        themePreset: themePreset ?? this.themePreset,
        compactCards: compactCards ?? this.compactCards,
        showSpeedMeters: showSpeedMeters ?? this.showSpeedMeters,
        hapticFeedback: hapticFeedback ?? this.hapticFeedback,
        confirmBeforeClear: confirmBeforeClear ?? this.confirmBeforeClear,
        sortField: sortField ?? this.sortField,
        sortDescending: sortDescending ?? this.sortDescending,
        connectionMode: connectionMode ?? this.connectionMode,
        remoteUrl: remoteUrl ?? this.remoteUrl,
        remoteToken: remoteToken ?? this.remoteToken,
      );

  Map<String, dynamic> toJson() => {
        'theme_mode': themeMode.name,
        'theme_preset': themePreset,
        'compact_cards': compactCards,
        'show_speed_meters': showSpeedMeters,
        'haptic_feedback': hapticFeedback,
        'confirm_before_clear': confirmBeforeClear,
        'sort_field': sortField.name,
        'sort_descending': sortDescending,
        'connection_mode': connectionMode.name,
        'remote_url': remoteUrl,
      };

  factory UiPrefs.fromJson(Map<String, dynamic> json) => UiPrefs(
        themeMode: ThemeMode.values.firstWhere(
          (e) => e.name == json['theme_mode'],
          orElse: () => ThemeMode.system,
        ),
        themePreset: json['theme_preset'] as String? ?? 'auto',
        compactCards: json['compact_cards'] as bool? ?? false,
        showSpeedMeters: json['show_speed_meters'] as bool? ?? true,
        hapticFeedback: json['haptic_feedback'] as bool? ?? true,
        confirmBeforeClear: json['confirm_before_clear'] as bool? ?? true,
        sortField: SortField.values.firstWhere(
          (e) => e.name == json['sort_field'],
          orElse: () => SortField.added,
        ),
        sortDescending: json['sort_descending'] as bool? ?? false,
        connectionMode: ConnectionMode.values.firstWhere(
          (e) => e.name == json['connection_mode'],
          orElse: () => ConnectionMode.localManaged,
        ),
        remoteUrl: json['remote_url'] as String? ?? '',
      );
}

class UiPrefsNotifier extends Notifier<UiPrefs> {
  @override
  UiPrefs build() => const UiPrefs();

  Future<File?> _prefsFile() async {
    try {
      final dir = await getApplicationSupportDirectory();
      return File('${dir.path}${Platform.pathSeparator}ui_prefs.json');
    } catch (_) {
      return null;
    }
  }

  Future<void> load() async {
    final file = await _prefsFile();
    if (file == null || !await file.exists()) return;
    try {
      final decoded = jsonDecode(await file.readAsString());
      if (decoded is Map<String, dynamic>) {
        state = UiPrefs.fromJson(decoded);
      }
    } catch (_) {}
  }

  Future<void> update(UiPrefs next) async {
    state = next;
    final file = await _prefsFile();
    if (file == null) return;
    try {
      await file.parent.create(recursive: true);
      await file.writeAsString(jsonEncode(next.toJson()));
    } catch (_) {}
  }
}

final uiPrefsProvider = NotifierProvider<UiPrefsNotifier, UiPrefs>(
  UiPrefsNotifier.new,
);
