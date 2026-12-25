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
    _logNotifyTimer = Timer(DlBitsTimings.logNotifyDebounce, () {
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
    final baseSeconds = (1 << _reconnectAttempts.clamp(0, 5).toInt()).clamp(1, 30);
    final jitterMs = Random().nextInt(500);
    final wait = Duration(seconds: baseSeconds, milliseconds: jitterMs);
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
        prev.config.downloadDir != next.config.downloadDir ||
        prev.config.maxConcurrentDownloads != next.config.maxConcurrentDownloads ||
        prev.config.globalDownloadLimit != next.config.globalDownloadLimit ||
        prev.config.globalUploadLimit != next.config.globalUploadLimit ||
        prev.config.ytDlpUseAria2 != next.config.ytDlpUseAria2 ||
        prev.config.ytDlpAudioFormat != next.config.ytDlpAudioFormat ||
        prev.config.ytDlpSubtitles != next.config.ytDlpSubtitles ||
        prev.config.externalRpcUrl != next.config.externalRpcUrl ||
        prev.config.externalRpcSecretSet != next.config.externalRpcSecretSet ||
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
      if (a.id != b.id ||
          a.status != b.status ||
          a.isMerging != b.isMerging ||
          a.errorMessage != b.errorMessage) {
        return true;
      }
    }
    return false;
  }

  void _scheduleSnapshotNotify() {
    if (_snapshotNotifyTimer != null) {
      return;
    }
    _snapshotNotifyTimer = Timer(DlBitsTimings.snapshotNotifyThrottle, () {
      _snapshotNotifyTimer = null;
      _notify();
    });
  }
}
