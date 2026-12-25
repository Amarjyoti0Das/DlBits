part of 'controller.dart';

extension DlBitsControllerAndroid on DlBitsController {
  void _syncBackgroundService() {
    final snap = snapshot;
    final stats = snap?.stats;
    final activeIds = <String>[
      for (final item in snap?.downloads ?? const <DownloadItem>[])
        if (item.isActive || item.isQueued) item.id,
    ];
    if (Platform.isAndroid &&
        !_resumingInterrupted &&
        status == ConnectionStatus.connected &&
        snap != null) {
      final persistedIds = <String>[
        ...activeIds,
        for (final id in _pendingResumeIds)
          if (!activeIds.contains(id)) id,
      ];
      final idsKey = persistedIds.join(',');
      if (idsKey != _lastActiveIdsKey) {
        _lastActiveIdsKey = idsKey;
        unawaited(_androidRuntime.saveActiveJobIds(persistedIds));
      }
    }
    final activeCount = (stats?.activeCount ?? 0) + (stats?.queuedCount ?? 0);
    final keepAliveIdle = Platform.isAndroid && mode == ConnectionMode.localManaged;
    final shouldRun = activeCount > 0 || keepAliveIdle;
    if (!shouldRun) {
      if (!_bgServiceActive) {
        return;
      }
      _bgServiceActive = false;
      _lastBgActiveCount = 0;
      _lastBgUpdateAt = null;
      unawaited(AndroidRuntime.setBackgroundService(active: false));
      return;
    }
    if (activeCount <= 0) {
      if (_bgServiceActive && _lastBgActiveCount == 0) {
        return;
      }
      _bgServiceActive = true;
      _lastBgActiveCount = 0;
      _lastBgUpdateAt = DateTime.now();
      unawaited(AndroidRuntime.setBackgroundService(
        active: true,
        title: 'DlBits',
        text: 'Ready',
        progress: -1,
        serverUrl: _url ?? '',
        serverToken: _token ?? '',
      ));
      return;
    }
    final now = DateTime.now();
    if (_bgServiceActive &&
        activeCount == _lastBgActiveCount &&
        _lastBgUpdateAt != null &&
        now.difference(_lastBgUpdateAt!) < const Duration(seconds: 1)) {
      return;
    }
    _bgServiceActive = true;
    _lastBgActiveCount = activeCount;
    _lastBgUpdateAt = now;

    DownloadItem? primary;
    for (final item in snap?.downloads ?? const <DownloadItem>[]) {
      if (item.status == JobStatus.active) {
        primary = item;
        break;
      }
      primary ??= (item.isActive || item.isQueued) ? item : null;
    }

    final title = primary != null
        ? (activeCount > 1 ? '$activeCount downloads · ${primary.displayTitle}' : primary.displayTitle)
        : '$activeCount downloads running';
    final progress = (primary != null && (primary.totalBytes > 0 || primary.progress > 0))
        ? clampProgress(primary.progress).round()
        : -1;
    final speed = stats?.downloadSpeed ?? primary?.downloadSpeed ?? 0;
    final eta = primary?.effectiveEtaNanos ?? 0;
    final parts = <String>[
      if (progress >= 0) '$progress%',
      if (speed > 0) '↓ ${formatSpeed(speed)}',
      if (eta > 0) 'ETA ${formatEta(eta)}',
    ];
    final text = parts.isNotEmpty ? parts.join(' · ') : 'Downloads running in background';
    unawaited(AndroidRuntime.setBackgroundService(
      active: true,
      title: title,
      text: text,
      progress: progress,
      serverUrl: _url ?? '',
      serverToken: _token ?? '',
    ));
  }

  Future<void> _resumeInterruptedAndroidDownloads(List<String> savedIds, int generation) async {
    final active = client;
    final snap = snapshot;
    if (active == null || snap == null || status != ConnectionStatus.connected || savedIds.isEmpty) {
      return;
    }
    var resumedAny = false;
    final unresolved = <String>{};
    for (final id in savedIds) {
      if (_disposed || generation != _connectGeneration || client != active) {
        return;
      }
      final item = snap.find(id);
      if (item == null) {
        continue;
      }
      if (item.isPaused) {
        try {
          await active.resume(id);
          resumedAny = true;
        } catch (e) {
          unresolved.add(id);
          debugPrint('auto-resume failed for $id: $e');
        }
      } else if (item.isFailed) {
        try {
          await active.retry(id);
          resumedAny = true;
        } catch (e) {
          unresolved.add(id);
          debugPrint('auto-retry failed for $id: $e');
        }
      }
    }
    _pendingResumeIds
      ..clear()
      ..addAll(unresolved);
    if (resumedAny && !_disposed && generation == _connectGeneration && client == active) {
      try {
        snapshot = await active.snapshot();
      } catch (_) {
      }
    }
  }
}
