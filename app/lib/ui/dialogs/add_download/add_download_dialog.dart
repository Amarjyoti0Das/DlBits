import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/dialog_header.dart';
import '../../widgets/common/labeled_field.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/common/option_selector.dart';
import 'add_download_form_state.dart';
import 'format_picker_section.dart';
import '../../../core/source_classifier.dart';

part 'metadata_card.dart';

void openAddDialog(
  BuildContext context,
  DlBitsController controller, {
  String? initialInput,
}) {
  showDialog<void>(
    context: context,
    builder: (context) => AddDownloadDialog(
      controller: controller,
      initialInput: initialInput,
    ),
  );
}

class AddDownloadDialog extends StatefulWidget {
  const AddDownloadDialog({
    super.key,
    required this.controller,
    this.initialInput,
  });

  final DlBitsController controller;
  final String? initialInput;

  @override
  State<AddDownloadDialog> createState() => _AddDownloadDialogState();
}

class _AddDownloadDialogState extends State<AddDownloadDialog> {
  final _input = TextEditingController();
  final _dir = TextEditingController();
  final _name = TextEditingController();

  String _engine = EngineName.auto;
  String _preset = MediaPreset.best;
  String _videoFormatId = '';
  String _audioFormatId = '';
  bool _playlist = false;
  bool _nameEdited = false;
  DetectedSource? _serverDetected;
  String _serverDetectedFor = '';
  String _serverDetectedEngine = '';
  int _classifyGen = 0;
  Timer? _classifyDebounce;
  ProbeResult? _probe;
  DirectMetadata? _directMeta;
  bool _probing = false;
  String? _probeError;
  String _probedUrl = '';
  int _probeGen = 0;
  Timer? _probeDebounce;
  bool _busy = false;
  String _lastInput = '';

  @override
  void initState() {
    super.initState();
    _engine = widget.controller.defaultEngine;
    _preset = widget.controller.defaultQualityPreset;
    _dir.text = widget.controller.snapshot?.config.downloadDir ?? '';
    _input.addListener(_onInputChanged);
    final initial = widget.initialInput?.trim() ?? '';
    if (initial.isNotEmpty) {
      _input.text = initial;
      _lastInput = initial;
      final detected = classifyInput(initial, _engine);
      _playlist = detected.isMedia && detected.isPlaylistUrl;
      if (detected.canRename && !_playlist) {
        _name.text = suggestedFileName(initial);
      }
      WidgetsBinding.instance.addPostFrameCallback((_) {
        if (mounted) {
          _scheduleServerClassify(initial, _engine, immediate: true);
          _scheduleAutoProbe(detected, initial, immediate: true);
        }
      });
    }
  }

  @override
  void dispose() {
    _classifyDebounce?.cancel();
    _probeDebounce?.cancel();
    _input.removeListener(_onInputChanged);
    _input.dispose();
    _dir.dispose();
    _name.dispose();
    super.dispose();
  }

  DetectedSource _effectiveDetected() {
    final trimmed = _input.text.trim();
    if (_serverDetected != null &&
        _serverDetectedFor == trimmed &&
        _serverDetectedEngine == _engine) {
      return _serverDetected!;
    }
    return classifyInput(_input.text, _engine);
  }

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
        setState(() {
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
    _classifyDebounce = Timer(const Duration(milliseconds: 220), run);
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
    _probeDebounce = Timer(const Duration(milliseconds: 450), start);
  }

  Future<void> _runPreFetch(String url, DetectedSource detected) async {
    final gen = ++_probeGen;
    setState(() {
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
      setState(() {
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
      } else {
        meta = await fetchDirectMetadata(url);
      }
    }
    if (!mounted || gen != _probeGen) {
      return;
    }
    setState(() {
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

  int _estimatedProbeSize(ProbeResult probe) {
    return estimatedProbeSize(
      probe,
      preset: _preset,
      videoFormatId: _videoFormatId,
      audioFormatId: _audioFormatId,
    );
  }

  void _onInputChanged() {
    final current = _input.text;
    if (current == _lastInput) {
      return;
    }
    _lastInput = current;
    final detected = classifyInput(current, _engine);
    _probeGen++;
    _classifyGen++;
    setState(() {
      _serverDetected = null;
      _serverDetectedFor = '';
      _serverDetectedEngine = '';
      _probe = null;
      _directMeta = null;
      _probing = false;
      _probeError = null;
      _probedUrl = '';
      _nameEdited = false;
      _videoFormatId = '';
      _audioFormatId = '';
      if (_preset == MediaPreset.custom) {
        _preset = MediaPreset.best;
      }
      _playlist = detected.isMedia && detected.isPlaylistUrl;
      _name.text = detected.canRename && !_playlist ? suggestedFileName(current) : '';
    });
    _scheduleServerClassify(current, _engine);
    _scheduleAutoProbe(detected, current);
  }

  Future<void> _fetchFormats() async {
    final url = _input.text.trim();
    if (url.isEmpty || url.contains('\n')) {
      return;
    }
    final detected = _effectiveDetected();
    if (widget.controller.hapticFeedback) {
      HapticFeedback.lightImpact();
    }
    await _runPreFetch(url, detected);
  }

  String _fetchedFileName(DetectedSource detected) {
    if (detected.isMedia && _probe != null && _probe!.title.isNotEmpty) {
      if (_playlist) {
        return _probe!.title;
      }
      final ext = _probe!.ext.isNotEmpty ? '.${_probe!.ext}' : '';
      return '${_probe!.title}$ext';
    }
    if (detected.isAria2 && _directMeta != null && _directMeta!.fileName.isNotEmpty) {
      return _directMeta!.fileName;
    }
    return suggestedFileName(_input.text);
  }

  void _showError(String message) {
    showAppToast(context, message);
  }

  Future<void> _submit() async {
    final raw = _input.text.trim();
    if (raw.isEmpty) {
      return;
    }
    final detected = _effectiveDetected();
    if (detected.state == InputState.invalid) {
      _showError(detected.error);
      return;
    }
    final customFormatId = resolveCustomFormatId(_videoFormatId, _audioFormatId);
    if (detected.isMedia && !_playlist && _preset == MediaPreset.custom && customFormatId.isEmpty) {
      _showError('Select a video or audio format, or choose another quality.');
      return;
    }
    if (widget.controller.hapticFeedback) {
      HapticFeedback.lightImpact();
    }
    setState(() => _busy = true);
    final outputName = detected.canRename ? _name.text.trim() : '';
    final result = await widget.controller.add(
      raw,
      dir: _dir.text.trim().isEmpty ? null : _dir.text.trim(),
      engine: _engine,
      media: MediaOptions(
        preset: detected.isMedia ? _preset : MediaPreset.best,
        formatId: detected.isMedia && !_playlist && _preset == MediaPreset.custom ? customFormatId : '',
        playlist: detected.isMedia && _playlist,
        outputName: outputName,
      ),
    );
    if (!mounted) {
      return;
    }
    if (result == null || (result.error.isNotEmpty && result.downloads.isEmpty)) {
      setState(() => _busy = false);
      final message = result?.error ?? widget.controller.error;
      if (message != null && message.isNotEmpty) {
        _showError(message);
      }
      return;
    }
    Navigator.of(context).pop();
    if (result.error.isNotEmpty) {
      showAppToast(context, result.error);
    }
  }

  @override
  Widget build(BuildContext context) {
    final detected = _effectiveDetected();
    final showOptions = detected.state == InputState.single || detected.state == InputState.batch;
    final showRename = detected.canRename;
    final showMedia = detected.isMedia;
    final isMultiFile = detected.isTorrentOrMagnet || (showMedia && _playlist);
    final showFetchFormats = showMedia && !_playlist && _preset == MediaPreset.custom;
    final qualityOptions = availableQualityPresets(_probe);
    final qualitiesReady = qualityOptions.isNotEmpty && !_probing;
    final activeQualityValue = qualityOptions.contains(_preset) ? _preset : MediaPreset.best;
    final bestRes = _playlist ? '' : bestPresetResolution(_probe);
    final bestLabel = bestRes.isNotEmpty ? 'Best ($bestRes)' : 'Best';
    final awaitingPreFetch = _needsPreFetch(detected) &&
        (_probing || (_probedUrl != _input.text.trim() && _probeDebounce?.isActive == true));

    final scheme = Theme.of(context).colorScheme;
    final submitLabel = _busy
        ? 'Adding...'
        : _probing
            ? 'Fetching...'
            : detected.state == InputState.batch && detected.entryCount > 1
                ? 'Add ${detected.entryCount}'
                : (showMedia && _playlist ? 'Add playlist' : 'Add');

    return AlertDialog(
      insetPadding: DlBitsDialogMetrics.insetPadding,
      titlePadding: DlBitsDialogMetrics.titlePadding,
      contentPadding: DlBitsDialogMetrics.contentPadding,
      actionsPadding: DlBitsDialogMetrics.actionsPadding,
      title: DlBitsDialogTitle(
        icon: Icons.add_link_rounded,
        title: 'Add download',
        onClose: () => Navigator.of(context).pop(),
      ),
      content: SizedBox(
        width: 520,
        child: SingleChildScrollView(
          child: AnimatedSize(
            duration: DlBitsMotion.resolve(context, DlBitsMotion.fast),
            curve: DlBitsMotion.easeOut,
            alignment: Alignment.topCenter,
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                LabeledField(
                  label: 'Source',
                  child: TextField(
                    controller: _input,
                    autofocus: true,
                    minLines: 1,
                    maxLines: 3,
                    decoration: InputDecoration(
                      hintText: 'URL, magnet, .torrent, .meta4, or .txt',
                      suffixIcon: Row(
                        mainAxisSize: MainAxisSize.min,
                        children: [
                          if (_input.text.isNotEmpty)
                            IconButton(
                              tooltip: 'Clear',
                              icon: const Icon(Icons.close_rounded),
                              onPressed: () => _input.clear(),
                            ),
                          IconButton(
                            tooltip: 'Paste',
                            icon: const Icon(Icons.content_paste_rounded),
                            onPressed: () async {
                              final data = await Clipboard.getData(Clipboard.kTextPlain);
                              final clip = data?.text?.trim() ?? '';
                              if (clip.isEmpty || !mounted) return;
                              final next = _input.text.trim().isEmpty ? clip : '${_input.text}\n$clip';
                              _input.text = next;
                              _input.selection = TextSelection.collapsed(offset: next.length);
                            },
                          ),
                        ],
                      ),
                    ),
                  ),
                ),
                AnimatedStateSwitch(
                  duration: DlBitsMotion.fast,
                  alignment: Alignment.centerLeft,
                  child: KeyedSubtree(
                    key: ValueKey<String>('${detected.state}_${detected.kind}_${detected.engine}_${detected.entryCount}'),
                    child: detected.state == InputState.empty
                        ? const SizedBox.shrink()
                        : Padding(
                            padding: const EdgeInsets.only(top: 10),
                            child: _buildBadge(detected),
                          ),
                  ),
                ),
                _buildMetadataCard(context, detected),
                if (showRename || showOptions || showMedia) ...[
                  const SizedBox(height: 14),
                  Container(
                    padding: const EdgeInsets.all(14),
                    decoration: BoxDecoration(
                      color: scheme.surfaceContainerLow,
                      borderRadius: BorderRadius.circular(DlBitsRadii.panel),
                      border: Border.all(
                        color: DlBitsSemanticColors.of(context).subtleBorder,
                        width: 1,
                      ),
                    ),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: [
                        if (showRename) ...[
                          LabeledField(
                            label: isMultiFile ? 'Folder name' : 'File name',
                            child: TextField(
                              controller: _name,
                              enabled: !_probing,
                              onChanged: (_) => setState(() => _nameEdited = true),
                              decoration: InputDecoration(
                                hintText: _probing
                                    ? (isMultiFile ? 'Fetching folder name...' : 'Fetching file name...')
                                    : (isMultiFile ? 'Auto-detected folder name' : 'Auto-detected file name'),
                                prefixIcon: Icon(
                                  isMultiFile ? Icons.folder_outlined : Icons.edit_outlined,
                                  size: 18,
                                ),
                                suffixIcon: _nameEdited
                                    ? IconButton(
                                        tooltip: 'Reset to fetched name',
                                        icon: const Icon(Icons.restart_alt_rounded, size: 18),
                                        onPressed: () {
                                          setState(() {
                                            _nameEdited = false;
                                            _name.text = _fetchedFileName(detected);
                                          });
                                        },
                                      )
                                    : null,
                              ),
                            ),
                          ),
                          const SizedBox(height: 12),
                        ],
                        if (showOptions)
                          LabeledField(
                            label: 'Save to',
                            child: TextField(
                              controller: _dir,
                              decoration: const InputDecoration(
                                hintText: 'Default folder',
                                prefixIcon: Icon(Icons.folder_open_outlined, size: 18),
                              ),
                            ),
                          ),
                        if (detected.isTorrentOrMagnet) ...[
                          const SizedBox(height: 8),
                          Text(
                            detected.kind == 'magnet'
                                ? 'Fetches file names and saves contents in a folder named after the torrent.'
                                : 'Fetches torrent contents and saves them in a folder named after the torrent.',
                            style: Theme.of(context).textTheme.bodySmall?.copyWith(
                                  color: scheme.onSurfaceVariant,
                                ),
                          ),
                        ],
                        if (showMedia && !_playlist) ...[
                          const SizedBox(height: 12),
                          LabeledField(
                            label: 'Quality',
                            child: InlineOptionSelector<String>(
                              value: activeQualityValue,
                              enabled: qualitiesReady,
                              placeholder: _probing ? 'Fetching qualities...' : 'Fetch qualities first',
                              options: qualitiesReady
                                  ? [
                                      for (final opt in qualityOptions)
                                        (
                                          opt,
                                          switch (opt) {
                                            MediaPreset.best => bestLabel,
                                            MediaPreset.audio => 'Audio',
                                            MediaPreset.custom => 'Custom',
                                            _ => opt,
                                          },
                                        ),
                                    ]
                                  : const <(String, String)>[],
                              onChanged: (value) => setState(() {
                                _preset = value;
                                if (_preset != MediaPreset.custom) {
                                  _videoFormatId = '';
                                  _audioFormatId = '';
                                }
                              }),
                            ),
                          ),
                        ],
                        if (showMedia && _playlist) ...[
                          const SizedBox(height: 8),
                          Text(
                            'Playlist detected. Saves videos in a folder named after the playlist.',
                            style: Theme.of(context).textTheme.bodySmall?.copyWith(
                                  color: scheme.onSurfaceVariant,
                                ),
                          ),
                        ],
                        if (showFetchFormats) ...[
                          const SizedBox(height: 12),
                          OutlinedButton.icon(
                            onPressed: (_probing || _busy) ? null : _fetchFormats,
                            icon: const Icon(Icons.refresh_rounded, size: 18),
                            label: Text(_probing ? 'Fetching formats...' : 'Fetch formats'),
                          ),
                          if (_probe != null) ...[
                            const SizedBox(height: 12),
                            FormatPickerSection(
                              probe: _probe!,
                              videoFormatId: _videoFormatId,
                              audioFormatId: _audioFormatId,
                              onVideoChanged: (value) => setState(() => _videoFormatId = value),
                              onAudioChanged: (value) => setState(() => _audioFormatId = value),
                              onQuickSelect8k: (format8k, audios) => setState(() {
                                _videoFormatId = format8k.formatId;
                                if (!format8k.isCombined &&
                                    _audioFormatId.isEmpty &&
                                    audios.isNotEmpty) {
                                  _audioFormatId = audios.first.formatId;
                                }
                              }),
                            ),
                          ],
                        ],
                      ],
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
      actions: [
        DlBitsDialogActions(
          cancelLabel: 'Cancel',
          onCancel: () => Navigator.of(context).pop(),
          confirmLabel: submitLabel,
          onConfirm: _busy ||
                  awaitingPreFetch ||
                  detected.state == InputState.empty ||
                  detected.state == InputState.invalid
              ? null
              : _submit,
          confirmIcon: Icons.add_rounded,
          busy: _busy || _probing,
        ),
      ],
    );
  }
}
