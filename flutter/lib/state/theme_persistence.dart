import 'dart:convert';
import 'dart:io';

import '../core/protocol.dart';

Future<String?> readLocalDesktopConfigTheme({String? configPath}) async {
  if (Platform.isAndroid) {
    return null;
  }
  try {
    final env = Platform.environment;
    var resolved = configPath?.trim();
    if (resolved == null || resolved.isEmpty) {
      final bin = DlBitsAppIdentity.binaryName;
      final xdg = env['XDG_CONFIG_HOME']?.trim();
      if (xdg != null && xdg.isNotEmpty) {
        resolved = '$xdg${Platform.pathSeparator}$bin${Platform.pathSeparator}config.json';
      } else if (Platform.isWindows) {
        final appData = env['APPDATA']?.trim();
        if (appData != null && appData.isNotEmpty) {
          resolved = '$appData\\$bin\\config.json';
        }
      } else {
        final home = env['HOME']?.trim();
        if (home != null && home.isNotEmpty) {
          resolved = '$home/.config/$bin/config.json';
        }
      }
    }
    if (resolved == null || resolved.isEmpty) {
      return null;
    }
    final file = File(resolved);
    if (!await file.exists()) {
      return null;
    }
    final decoded = jsonDecode(await file.readAsString());
    if (decoded is Map) {
      final raw = decoded['theme'];
      if (raw is String && raw.trim().isNotEmpty) {
        return raw.trim().toLowerCase();
      }
    }
  } catch (_) {}
  return null;
}
