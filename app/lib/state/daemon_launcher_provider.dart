import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class DaemonEndpoint {
  const DaemonEndpoint({required this.url, required this.token});
  final String url;
  final String token;
}

class DaemonLauncher {
  static const _androidChannel = MethodChannel('dev.amarjyoti.dlbits/runtime');

  Future<DaemonEndpoint?> discoverOrStart() async {
    if (Platform.isAndroid) {
      final raw = await _androidChannel.invokeMethod<Map<dynamic, dynamic>>(
        'ensureLocalServer',
      );
      if (raw == null) return null;
      final url = raw['url']?.toString() ?? '';
      final token = raw['token']?.toString() ?? '';
      if (url.isEmpty) return null;
      return DaemonEndpoint(url: url, token: token);
    }

    final existing = await _readLocalDescriptor();
    if (existing != null) return existing;

    final exe = _findDlbitsBinary();
    if (exe == null) return null;
    final proc = await Process.start(
      exe,
      const ['daemon', 'run'],
      mode: ProcessStartMode.detachedWithStdio,
    );
    // Drain stdout/stderr so child never blocks on a full 64KB pipe.
    unawaited(proc.stdout.drain<void>());
    unawaited(proc.stderr.drain<void>());

    for (var i = 0; i < 60; i++) {
      await Future<void>.delayed(const Duration(milliseconds: 100));
      final found = await _readLocalDescriptor();
      if (found != null) return found;
    }
    return null;
  }

  Future<DaemonEndpoint?> _readLocalDescriptor() async {
    final home = Platform.environment['HOME'] ??
        Platform.environment['USERPROFILE'] ??
        '';
    final runtimeDir = Platform.environment['XDG_RUNTIME_DIR'];
    final candidates = <String>[
      if (runtimeDir != null && runtimeDir.isNotEmpty)
        '$runtimeDir/dlbits/daemon.json',
      if (home.isNotEmpty) '$home/.local/share/dlbits/run/daemon.json',
    ];
    for (final path in candidates) {
      final f = File(path);
      if (!await f.exists()) continue;
      try {
        final json = jsonDecode(await f.readAsString());
        if (json is Map<String, dynamic>) {
          final url = json['url']?.toString() ?? '';
          final token = json['token']?.toString() ?? '';
          if (url.isNotEmpty) {
            return DaemonEndpoint(url: url, token: token);
          }
        }
      } catch (_) {}
    }
    return null;
  }

  String? _findDlbitsBinary() {
    final name = Platform.isWindows ? 'dlbits.exe' : 'dlbits';
    final pathEnv = Platform.environment['PATH'] ?? '';
    for (final dir in pathEnv.split(Platform.isWindows ? ';' : ':')) {
      if (dir.isEmpty) continue;
      final candidate = File('$dir${Platform.pathSeparator}$name');
      if (candidate.existsSync()) return candidate.path;
    }
    final exeDir = File(Platform.resolvedExecutable).parent.path;
    final bundled = File('$exeDir${Platform.pathSeparator}bin${Platform.pathSeparator}$name');
    if (bundled.existsSync()) return bundled.path;
    return null;
  }
}

final daemonLauncherProvider = Provider<DaemonLauncher>(
  (ref) => DaemonLauncher(),
);
