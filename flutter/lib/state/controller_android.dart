part of 'controller.dart';

extension DlBitsControllerAndroid on DlBitsController {
  String? takePendingSharedInput() {
    final value = pendingSharedInput;
    if (value == null) {
      return null;
    }
    pendingSharedInput = null;
    return value;
  }

  void _receiveSharedInput(String value) {
    final trimmed = value.trim();
    if (trimmed.isEmpty || _disposed) {
      return;
    }
    pendingSharedInput = trimmed;
    _notify();
  }

  Future<void> setYtDlpChannel(String channel) async {
    await _androidRuntime.setYtDlpChannel(channel);
    _ytDlpUpdateAvailable = false;
    _ytDlpLatestVersion = '';
    _notify();
    if (Platform.isAndroid) {
      unawaited(checkYtDlpUpdate(force: true));
    }
  }

  Future<void> checkYtDlpUpdate({bool force = false}) async {
    if (!Platform.isAndroid || _disposed || _ytDlpCheckingUpdate) {
      return;
    }
    if (!force && _ytDlpStartupChecked) {
      return;
    }
    _ytDlpStartupChecked = true;
    _ytDlpCheckingUpdate = true;
    final requestedChannel = ytDlpChannel;
    try {
      final info = await _androidRuntime.checkYtDlpUpdate(channel: requestedChannel);
      if (_disposed || ytDlpChannel != requestedChannel) {
        return;
      }
      _ytDlpUpdateAvailable = info.updateAvailable;
      _ytDlpLatestVersion = info.latestVersion;
    } finally {
      _ytDlpCheckingUpdate = false;
      if (!_disposed) {
        _notify();
      }
    }
  }

  Future<String> updateYtDlp({bool? nightly}) async {
    if (_ytDlpUpdating) {
      return 'yt-dlp update already in progress';
    }
    _ytDlpUpdating = true;
    _notify();
    final generation = _connectGeneration;
    final active = client;
    try {
      String msg;
      if (Platform.isAndroid) {
        msg = await _androidRuntime.updateYtDlp(nightly: nightly);
      } else {
        if (active == null || status != ConnectionStatus.connected) {
          return 'Not connected to daemon';
        }
        final res = await active.updateYtDlp();
        msg = res.message;
      }
      final lower = msg.toLowerCase();
      if (lower.contains('updated') || lower.contains('up to date')) {
        _ytDlpUpdateAvailable = false;
        _ytDlpLatestVersion = '';
      }
      if (!_disposed &&
          generation == _connectGeneration &&
          status == ConnectionStatus.connected &&
          active != null &&
          client == active) {
        try {
          final refreshed = await active.refreshHealth();
          if (!_disposed && generation == _connectGeneration && client == active) {
            snapshot = refreshed;
          }
        } catch (e) {
          debugPrint('health refresh after yt-dlp update failed: $e');
          try {
            final snap = await active.snapshot();
            if (!_disposed && generation == _connectGeneration && client == active) {
              snapshot = snap;
            }
          } catch (snapErr) {
            debugPrint('snapshot refresh after yt-dlp update failed: $snapErr');
          }
        }
      }
      return msg;
    } catch (e) {
      return 'yt-dlp update failed: $e';
    } finally {
      _ytDlpUpdating = false;
      if (!_disposed) {
        _notify();
      }
    }
  }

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
    final currentUrl = _url ?? '';
    final currentToken = _token ?? '';
    final serverChanged = currentUrl != _lastBgServerUrl || currentToken != _lastBgServerToken;
    if (!shouldRun) {
      if (!_bgServiceActive) {
        return;
      }
      _bgServiceActive = false;
      _lastBgActiveCount = 0;
      _lastBgUpdateAt = null;
      _lastBgServerUrl = '';
      _lastBgServerToken = '';
      unawaited(AndroidRuntime.setBackgroundService(active: false));
      return;
    }
    if (activeCount <= 0) {
      if (_bgServiceActive && _lastBgActiveCount == 0 && !serverChanged) {
        return;
      }
      _bgServiceActive = true;
      _lastBgActiveCount = 0;
      _lastBgUpdateAt = DateTime.now();
      _lastBgServerUrl = currentUrl;
      _lastBgServerToken = currentToken;
      unawaited(AndroidRuntime.setBackgroundService(
        active: true,
        title: DlBitsAppIdentity.appName,
        text: 'Ready',
        progress: -1,
        serverUrl: currentUrl,
        serverToken: currentToken,
      ));
      return;
    }
    final now = DateTime.now();
    if (_bgServiceActive && activeCount == _lastBgActiveCount && !serverChanged) {
      if (mode == ConnectionMode.localManaged) {
        return;
      }
      if (_lastBgUpdateAt != null &&
          now.difference(_lastBgUpdateAt!) < DlBitsTimings.androidRetryDelay) {
        return;
      }
    }
    _bgServiceActive = true;
    _lastBgActiveCount = activeCount;
    _lastBgUpdateAt = now;
    _lastBgServerUrl = currentUrl;
    _lastBgServerToken = currentToken;

    DownloadItem? primary;
    for (final item in snap?.downloads ?? const <DownloadItem>[]) {
      if (item.status == JobStatus.active) {
        primary = item;
        break;
      }
      primary ??= (item.isActive || item.isQueued) ? item : null;
    }

    final title = primary != null
        ? (activeCount > 1 ? '$activeCount downloads \u00b7 ${primary.displayTitle}' : primary.displayTitle)
        : '$activeCount downloads running';
    final progress = primary == null
        ? -1
        : primary.isMerging
            ? (primary.mergeProgress != null
                ? clampProgress(primary.mergeProgress!).round()
                : -1)
            : (primary.totalBytes > 0 || primary.progress > 0)
                ? clampProgress(primary.progress).round()
                : -1;
    final speed = stats?.downloadSpeed ?? primary?.downloadSpeed ?? 0;
    final eta = primary?.effectiveEtaNanos ?? 0;
    final parts = <String>[
      if (primary?.isMerging == true)
        (progress >= 0
            ? '${DlBitsLabels.merging} \u00b7 $progress%'
            : '${DlBitsLabels.merging}...')
      else ...[
        if (progress >= 0) '$progress%',
        if (speed > 0) '\u2193 ${formatSpeed(speed)}',
        if (eta > 0) 'ETA ${formatEta(eta)}',
      ],
    ];
    final text = parts.isNotEmpty ? parts.join(' \u00b7 ') : 'Downloads running in background';
    unawaited(AndroidRuntime.setBackgroundService(
      active: true,
      title: title,
      text: text,
      progress: progress,
      serverUrl: currentUrl,
      serverToken: currentToken,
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
      } catch (e) {
        debugPrint('snapshot refresh after auto-resume failed: $e');
      }
    }
  }
}
