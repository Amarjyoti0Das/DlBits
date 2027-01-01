part of 'controller.dart';

extension DlBitsControllerTheme on DlBitsController {
  void _syncThemeAppearance() {
    final activeSnap = snapshot;
    if (activeSnap != null && activeSnap.config.theme.trim().isNotEmpty) {
      cachedTheme = activeSnap.config.theme.trim().toLowerCase();
    }
    final canPersist = _themeAppearanceHydrated ||
        activeSnap != null ||
        preferences.previewTheme != null ||
        _themeModeModified;
    if (!canPersist) {
      return;
    }
    final themeName = effectiveTheme.trim().isEmpty
        ? AppDefaults.theme
        : effectiveTheme.trim().toLowerCase();
    final modeName = preferences.themeMode.name;
    final key = '$themeName|$modeName';
    if (key == _lastSyncedThemeKey) {
      return;
    }
    _lastSyncedThemeKey = key;
    unawaited(
      AndroidRuntime.syncThemeAppearance(
        theme: themeName,
        themeMode: modeName,
      ),
    );
  }

  ThemeMode? _parseThemeMode(String? raw) {
    return switch (raw) {
      'light' => ThemeMode.light,
      'dark' => ThemeMode.dark,
      'system' => ThemeMode.system,
      _ => null,
    };
  }

  Future<void> loadSavedThemeAppearance() async {
    var changed = false;
    if (Platform.isAndroid) {
      final saved = await _androidRuntime.getThemeAppearance();
      if (_disposed) {
        return;
      }
      if (saved.theme != null && saved.theme != cachedTheme) {
        cachedTheme = saved.theme;
        changed = true;
      }
      final parsedMode = _parseThemeMode(saved.themeMode);
      if (parsedMode != null && !_themeModeModified) {
        if (preferences.setThemeMode(parsedMode)) {
          changed = true;
        }
      }
      if (saved.systemAccentColor != null &&
          saved.systemAccentColor != systemAccentColor) {
        systemAccentColor = saved.systemAccentColor;
        changed = true;
      }
      final syncedTheme = saved.theme ?? AppDefaults.theme;
      final syncedMode = (parsedMode ?? preferences.themeMode).name;
      _lastSyncedThemeKey = '$syncedTheme|$syncedMode';
    } else {
      final localTheme = await readLocalDesktopConfigTheme(configPath: _localConfigPath);
      if (_disposed) {
        return;
      }
      if (localTheme != null && localTheme != cachedTheme) {
        cachedTheme = localTheme;
        changed = true;
      }
    }
    _themeAppearanceHydrated = true;
    if (changed) {
      _notify(syncTheme: true);
    }
  }

  Future<void> loadSystemAccentColor() async {
    final next = await _androidRuntime.getSystemAccentColor();
    if (_disposed) {
      return;
    }
    if (next != null && next != systemAccentColor) {
      systemAccentColor = next;
      _notify();
    }
  }

  Future<void> _syncRemoteThemes(DlBitsClient active, int generation) async {
    try {
      final payload = await active.themes();
      if (_disposed || generation != _connectGeneration || client != active) {
        return;
      }
      if (applyRemoteThemes(payload)) {
        themesSynced = true;
        _notify(syncTheme: true);
      }
    } catch (_) {
    }
  }
}
