import 'package:flutter/material.dart' show ThemeMode;

import '../api/models_config.dart';

class UiPreferences {
  String? previewTheme;
  ThemeMode themeMode = ThemeMode.system;
  bool compactCards = false;
  bool denseMode = true;
  double inspectorWidth = 340;
  bool hapticFeedback = true;
  bool confirmBeforeClear = true;
  bool showSpeedMeters = true;
  String defaultEngine = AppDefaults.engine;
  String defaultQualityPreset = AppDefaults.preset;

  bool setPreviewTheme(String? value) {
    if (previewTheme == value) {
      return false;
    }
    previewTheme = value;
    return true;
  }

  bool setThemeMode(ThemeMode value) {
    if (themeMode == value) {
      return false;
    }
    themeMode = value;
    return true;
  }

  bool setCompactCards(bool value) {
    if (compactCards == value) {
      return false;
    }
    compactCards = value;
    return true;
  }

  bool setDenseMode(bool value) {
    if (denseMode == value) {
      return false;
    }
    denseMode = value;
    return true;
  }

  bool setInspectorWidth(double value) {
    if (inspectorWidth == value) {
      return false;
    }
    inspectorWidth = value;
    return true;
  }

  bool setHapticFeedback(bool value) {
    if (hapticFeedback == value) {
      return false;
    }
    hapticFeedback = value;
    return true;
  }

  bool setConfirmBeforeClear(bool value) {
    if (confirmBeforeClear == value) {
      return false;
    }
    confirmBeforeClear = value;
    return true;
  }

  bool setShowSpeedMeters(bool value) {
    if (showSpeedMeters == value) {
      return false;
    }
    showSpeedMeters = value;
    return true;
  }

  bool setDefaultEngine(String value) {
    if (defaultEngine == value) {
      return false;
    }
    defaultEngine = value;
    return true;
  }

  bool setDefaultQualityPreset(String value) {
    if (defaultQualityPreset == value) {
      return false;
    }
    defaultQualityPreset = value;
    return true;
  }
}
