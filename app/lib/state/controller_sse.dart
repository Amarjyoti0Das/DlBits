part of 'controller.dart';

extension _ControllerSseExt on DlBitsController {
  void _subscribe(DlBitsClient active, int generation) {
    _events?.cancel();
    _events = active.events().listen(
      (event) {
        if (_disposed || generation != _connectGeneration || client != active) {
          return;
        }
        if (event.event == 'snapshot') {
          final prev = snapshot;
          final next = Snapshot.fromJson(event.data);
          snapshot = next;
          if (_isStructuralChange(prev, next)) {
            _snapshotNotifyTimer?.cancel();
            _snapshotNotifyTimer = null;
            _notify();
          } else {
            _scheduleSnapshotNotify();
          }
        } else if (event.event == 'log') {
          final id = asString(event.data['id']);
          final lines = asStringList(event.data['lines']);
          if (id.isNotEmpty && lines.isNotEmpty) {
            _appendLogs(id, lines);
          }
        }
      },
      onError: (Object e) {
        if (_disposed || generation != _connectGeneration || client != active) {
          return;
        }
        _setDisconnected('stream error: $e');
        _scheduleReconnect();
      },
      onDone: () {
        if (!_disposed &&
            generation == _connectGeneration &&
            client == active &&
            status == ConnectionStatus.connected) {
          _setDisconnected('stream closed');
          _scheduleReconnect();
        }
      },
    );
  }

  void _appendLogs(String id, List<String> lines) {
    final current = snapshot;
    final item = current?.find(id);
    if (current == null || item == null) {
      return;
    }
    final tail = <String>[...item.logTail, ...lines];
    if (tail.length > DlBitsController.maxLogTailLines) {
      tail.removeRange(0, tail.length - DlBitsController.maxLogTailLines);
    }
    final downloads = List<DownloadItem>.from(current.downloads);
    final index = downloads.indexWhere((entry) => entry.id == id);
    if (index < 0) {
      return;
    }
    downloads[index] = item.copyWith(logTail: tail);
    snapshot = current.copyWith(downloads: downloads);
    if (_logNotifyTimer != null) {
      return;
    }
    _logNotifyTimer = Timer(const Duration(milliseconds: 100), () {
      _logNotifyTimer = null;
      _notify();
    });
  }

  void _setDisconnected(String message) {
    status = ConnectionStatus.disconnected;
    error = message;
    _notify();
  }

  void _scheduleReconnect() {
    if (_disposed || _reconnect != null || _permanentFailure) {
      return;
    }
    final canRestartLocal = _needsLocalProcessRestart;
    if (!canRestartLocal && (_url == null || _url!.isEmpty)) {
      return;
    }
    final wait = Duration(seconds: 1 << _reconnectAttempts.clamp(0, 3).toInt());
    _reconnectAttempts++;
    _reconnect = Timer(wait, () {
      _reconnect = null;
      if (_disposed) {
        return;
      }
      if (_needsLocalProcessRestart) {
        reconnect();
        return;
      }
      final known = _url;
      if (known != null && known.isNotEmpty) {
        connectRemote(known, token: _token ?? '', mode: mode);
      }
    });
  }

  bool _isStructuralChange(Snapshot? prev, Snapshot next) {
    if (prev == null) {
      return true;
    }
    if (prev.downloads.length != next.downloads.length) {
      return true;
    }
    if (prev.config.theme != next.config.theme ||
        prev.health.aria2Available != next.health.aria2Available ||
        prev.health.ytDlpAvailable != next.health.ytDlpAvailable ||
        prev.health.ytDlpOutdated != next.health.ytDlpOutdated ||
        prev.health.ffmpegAvailable != next.health.ffmpegAvailable ||
        prev.health.aria2Message != next.health.aria2Message ||
        prev.health.ytDlpMessage != next.health.ytDlpMessage ||
        prev.health.ffmpegMessage != next.health.ffmpegMessage ||
        prev.health.historyWarning != next.health.historyWarning) {
      return true;
    }
    for (var i = 0; i < prev.downloads.length; i++) {
      final a = prev.downloads[i];
      final b = next.downloads[i];
      if (a.id != b.id || a.status != b.status || a.errorMessage != b.errorMessage) {
        return true;
      }
    }
    return false;
  }

  void _scheduleSnapshotNotify() {
    if (_snapshotNotifyTimer != null) {
      return;
    }
    _snapshotNotifyTimer = Timer(const Duration(milliseconds: 64), () {
      _snapshotNotifyTimer = null;
      _notify();
    });
  }
}
