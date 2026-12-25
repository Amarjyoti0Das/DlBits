part of 'add_download_dialog.dart';

extension _AddDownloadProbeExt on _AddDownloadDialogState {
  void _scheduleServerClassify(String rawInput, String engine, {bool immediate = false}) {
    _classifyDebounce?.cancel();
    final trimmed = rawInput.trim();
    if (trimmed.isEmpty) {
      _classifyGen++;
      return;
    }
    if (widget.controller.status != ConnectionStatus.connected || widget.controller.client == null) {
      return;
    }
    void run() {
      if (!mounted) {
        return;
      }
      final gen = ++_classifyGen;
      unawaited(() async {
        final remote = await widget.controller.classifyInputRemote(trimmed, engine: engine);
        if (!mounted || gen != _classifyGen || remote == null) {
          return;
        }
        if (_input.text.trim() != trimmed || _engine != engine) {
          return;
        }
        final next = detectedSourceFromServer(remote, trimmed);
        _applyState(() {
          _serverDetected = next;
          _serverDetectedFor = trimmed;
          _serverDetectedEngine = engine;
          _playlist = next.isMedia && next.isPlaylistUrl;
          if (!_nameEdited && next.canRename && !_playlist && remote.suggestedName.isNotEmpty) {
            _name.text = remote.suggestedName;
          }
        });
      }());
    }

    if (immediate) {
      run();
      return;
    }
    _classifyDebounce = Timer(DlBitsTimings.classifyDebounce, run);
  }

  bool _needsPreFetch(DetectedSource detected) {
    return needsSourcePreFetch(detected, playlist: _playlist);
  }

  void _scheduleAutoProbe(DetectedSource detected, String rawInput, {bool immediate = false}) {
    _probeDebounce?.cancel();
    final url = rawInput.trim();
    if (!_needsPreFetch(detected) || url.isEmpty) {
      return;
    }
    void start() {
      if (!mounted) {
        return;
      }
      unawaited(_runPreFetch(url, detected));
    }

    if (immediate) {
      start();
      return;
    }
    _probeDebounce = Timer(DlBitsTimings.probeDebounce, start);
  }

  Future<void> _runPreFetch(String url, DetectedSource detected) async {
    final gen = ++_probeGen;
    _applyState(() {
      _probing = true;
      _probeError = null;
      _probedUrl = url;
      if (detected.isMedia) {
        _directMeta = null;
      } else {
        _probe = null;
      }
    });

    if (detected.isMedia) {
      ProbeResult? result;
      String? probeErr;
      try {
        result = await widget.controller.probeMedia(url);
      } catch (e) {
        probeErr = '$e';
      }
      if (!mounted || gen != _probeGen) {
        return;
      }
      _applyState(() {
        _probing = false;
        _probe = result;
        if (result != null) {
          if (result.isPlaylist) {
            _playlist = true;
          }
          final availablePresets = availableQualityPresets(result);
          if (!availablePresets.contains(_preset)) {
            _preset = MediaPreset.best;
          }
          final videos = result.formats.where((f) => f.hasVideo).toList();
          final audios = result.formats.where((f) => f.isAudioOnly).toList();
          _videoFormatId = videos.isNotEmpty ? videos.first.formatId : '';
          final selectedVideo = videos.isNotEmpty ? videos.first : null;
          if (selectedVideo != null && selectedVideo.isCombined) {
            _audioFormatId = '';
          } else {
            _audioFormatId = audios.isNotEmpty ? audios.first.formatId : '';
          }
          if (!_nameEdited && result.title.isNotEmpty) {
            if (_playlist) {
              _name.text = result.title;
            } else {
              final ext = result.ext.isNotEmpty ? '.${result.ext}' : '';
              _name.text = '${result.title}$ext';
            }
          }
        } else {
          _probeError = probeErr ?? 'Could not fetch media details';
          _videoFormatId = '';
          _audioFormatId = '';
        }
      });
      return;
    }

    DirectMetadata? meta;
    try {
      final remote = await widget.controller.probeDirect(url);
      if (remote != null && (remote.fileName.isNotEmpty || remote.size > 0)) {
        meta = DirectMetadata(fileName: remote.fileName, sizeBytes: remote.size);
      }
    } catch (_) {}
    if (!mounted || gen != _probeGen) {
      return;
    }
    if (meta == null) {
      if (detected.kind == 'magnet') {
        meta = parseMagnetMetadata(url);
      } else if (detected.kind == 'torrent' && !detected.isRemoteTorrent) {
        meta = await fetchLocalTorrentMetadata(url);
      }
    }
    if (!mounted || gen != _probeGen) {
      return;
    }
    _applyState(() {
      _probing = false;
      _directMeta = meta;
      if (meta != null) {
        if (!_nameEdited && detected.canRename && meta.fileName.isNotEmpty) {
          _name.text = meta.fileName;
        }
      } else {
        _probeError = 'Could not fetch file details';
      }
    });
  }
}
