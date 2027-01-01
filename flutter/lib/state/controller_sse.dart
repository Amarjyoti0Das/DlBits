part of 'controller.dart';

extension _DlBitsControllerSse on DlBitsController {
  void _subscribe(DlBitsClient active, int generation) {
    _events?.cancel();
    _events = active.events().listen(
      (event) {
        if (_disposed || generation != _connectGeneration || client != active) {
          return;
        }
        if (event.event == DlBitsProtocol.sseEventSnapshot) {
          final prev = snapshot;
          final next = Snapshot.fromJson(event.data);
          snapshot = next;
          _seedGlobalLogs(next);
          _recordSpeedSample(next);
          _pruneSelectedIds(next);
          if (_isStructuralChange(prev, next)) {
            _snapshotNotifyTimer?.cancel();
            _snapshotNotifyTimer = null;
            _notify(syncTheme: true, syncService: true);
          } else {
            _scheduleSnapshotNotify();
          }
        } else if (event.event == DlBitsProtocol.sseEventJobLog) {
          final rawPayload = event.data['payload'];
          final payload = rawPayload is Map<String, dynamic>
              ? rawPayload
              : const <String, dynamic>{};
          final payloadId = asString(payload[DlBitsProtocol.keyId]);
          final id = payloadId.isNotEmpty
              ? payloadId
              : asString(event.data['job_id']);
          final lines = asStringList(payload[DlBitsProtocol.keyLines]);
          if (id.isNotEmpty && lines.isNotEmpty) {
            _appendLogs(id, lines);
          } else {
            _scheduleDeltaRefresh(active, generation);
          }
        } else if (_isDeltaEvent(event.event)) {
          _scheduleDeltaRefresh(active, generation);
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
          _setDisconnected(DlBitsLabels.streamClosed);
          _scheduleReconnect();
        }
      },
    );
  }

  void _seedGlobalLogs(Snapshot next) {
    final now = DateTime.now();
    for (final item in next.downloads) {
      if (item.logTail.isEmpty) {
        continue;
      }
      final prev = _seededJobLogs[item.id];
      if (prev != null && prev.length == item.logTail.length && prev.last == item.logTail.last) {
        continue;
      }
      final startIdx = (prev != null && item.logTail.length > prev.length)
          ? prev.length
          : (prev == null ? 0 : item.logTail.length);
      for (var i = startIdx; i < item.logTail.length; i++) {
        globalLogs.add(
          GlobalLogEntry(
            jobId: item.id,
            jobTitle: item.displayTitle,
            message: item.logTail[i],
            timestamp: item.updatedAt ?? now,
          ),
        );
      }
      _seededJobLogs[item.id] = List<String>.from(item.logTail);
    }
    if (globalLogs.length > DlBitsController.maxGlobalLogLines) {
      globalLogs.removeRange(0, globalLogs.length - DlBitsController.maxGlobalLogLines);
    }
  }

  void _appendLogs(String id, List<String> lines) {
    final current = snapshot;
    final item = current?.find(id);
    final now = DateTime.now();
    final title = item?.displayTitle ?? id;
    for (final line in lines) {
      globalLogs.add(
        GlobalLogEntry(
          jobId: id,
          jobTitle: title,
          message: line,
          timestamp: now,
        ),
      );
    }
    if (globalLogs.length > DlBitsController.maxGlobalLogLines) {
      globalLogs.removeRange(0, globalLogs.length - DlBitsController.maxGlobalLogLines);
    }
    if (current == null || item == null) {
      _logNotifyTimer ??= Timer(DlBitsTimings.logNotifyDebounce, () {
        _logNotifyTimer = null;
        _notify();
      });
      return;
    }
    final tail = <String>[...item.logTail, ...lines];
    if (tail.length > DlBitsController.maxLogTailLines) {
      tail.removeRange(0, tail.length - DlBitsController.maxLogTailLines);
    }
    _seededJobLogs[id] = List<String>.from(tail);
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
    _notify(syncService: true);
  }

  void _scheduleReconnect() {
    if (_disposed || _reconnect != null || _permanentFailure) {
      return;
    }
    final canRestartLocal = mode == ConnectionMode.localManaged;
    if (!canRestartLocal && (_url == null || _url!.isEmpty)) {
      return;
    }
    final jitterMs = Random().nextInt(DlBitsTimings.sseReconnectJitterMaxMs);
    final wait = DlBitsTimings.sseReconnectDelay(_reconnectAttempts, jitterMs);
    _reconnectAttempts++;
    _reconnect = Timer(wait, () {
      _reconnect = null;
      if (_disposed) {
        return;
      }
      if (mode == ConnectionMode.localManaged) {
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
        prev.config.ytDlpVideoFormat != next.config.ytDlpVideoFormat ||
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

  bool _isDeltaEvent(String name) {
    return name == DlBitsProtocol.sseEventJobAdded ||
        name == DlBitsProtocol.sseEventJobUpdated ||
        name == DlBitsProtocol.sseEventJobRemoved ||
        name == DlBitsProtocol.sseEventJobLog ||
        name == DlBitsProtocol.sseEventConfigUpdated ||
        name == DlBitsProtocol.sseEventHealthUpdated ||
        name == DlBitsProtocol.sseEventStatsUpdated;
  }

  void _scheduleDeltaRefresh(DlBitsClient active, int generation) {
    if (_snapshotNotifyTimer != null) {
      return;
    }
    _snapshotNotifyTimer = Timer(DlBitsTimings.snapshotNotifyThrottle, () async {
      _snapshotNotifyTimer = null;
      if (_disposed || generation != _connectGeneration || client != active) {
        return;
      }
      try {
        final next = await active.snapshot();
        if (_disposed || generation != _connectGeneration || client != active) {
          return;
        }
        snapshot = next;
        _recordSpeedSample(next);
        _pruneSelectedIds(next);
        _notify(syncTheme: true, syncService: true);
      } catch (e) {
        debugPrint('delta snapshot refresh failed: $e');
      }
    });
  }

  void _scheduleSnapshotNotify() {
    if (_snapshotNotifyTimer != null) {
      return;
    }
    _snapshotNotifyTimer = Timer(DlBitsTimings.snapshotNotifyThrottle, () {
      _snapshotNotifyTimer = null;
      _notify(syncService: true);
    });
  }
}
