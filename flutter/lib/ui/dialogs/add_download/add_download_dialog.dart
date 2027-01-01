import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../api/models_download.dart';
import '../../../core/format.dart';
import '../../../core/protocol_gen.dart';
import '../../../core/timings.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../widgets/common/dialog_header.dart';
import '../../widgets/common/labeled_field.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/common/option_selector.dart';
import 'add_download_form_state.dart';
import 'add_download_quality_resolver.dart';
import 'format_picker_section.dart';
import '../../../core/source_classifier.dart';

part 'add_download_options.dart';
part 'add_download_probe.dart';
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
  int _probeGen = 0;
  Timer? _probeDebounce;
  bool _busy = false;
  bool _showMoreOptions = false;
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

  void _applyState(VoidCallback fn) {
    setState(fn);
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

  String _configuredAudioFormat() {
    return widget.controller.snapshot?.config.ytDlpAudioFormat ??
        AppDefaults.audioFormat;
  }

  ResolvedQuality _resolvedProbeQuality(ProbeResult probe) {
    return resolvePresetQuality(
      probe,
      preset: _preset,
      videoFormatId: _videoFormatId,
      audioFormatId: _audioFormatId,
      audioFormat: _configuredAudioFormat(),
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
      _nameEdited = false;
      _videoFormatId = '';
      _audioFormatId = '';
      if (_preset == MediaPreset.custom) {
        _preset = MediaPreset.best;
      }
      _playlist = detected.isMedia && detected.isPlaylistUrl;
      _name.text =
          detected.canRename && !_playlist ? suggestedFileName(current) : '';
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
    if (detected.isAria2 &&
        _directMeta != null &&
        _directMeta!.fileName.isNotEmpty) {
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
    final customFormatId =
        resolveCustomFormatId(_videoFormatId, _audioFormatId);
    final effectivePreset =
        _preset == MediaPreset.custom && customFormatId.isEmpty
            ? MediaPreset.best
            : _preset;
    if (detected.isMedia &&
        !_playlist &&
        _preset == MediaPreset.custom &&
        customFormatId.isEmpty &&
        _probe != null) {
      _showError('Select a video or audio format, or choose another quality.');
      return;
    }
    if (widget.controller.hapticFeedback) {
      HapticFeedback.lightImpact();
    }
    setState(() => _busy = true);
    final hasFetchedName = _probe != null || _directMeta != null;
    final outputName =
        detected.canRename && (_nameEdited || hasFetchedName)
            ? _name.text.trim()
            : '';
    String? preTitle;
    int? preTotalBytes;
    String? preFormat;
    if (detected.state == InputState.single) {
      if (detected.isMedia && !_playlist && _probe != null) {
        final resolved = resolvePresetQuality(
          _probe!,
          preset: effectivePreset,
          videoFormatId: _videoFormatId,
          audioFormatId: _audioFormatId,
          audioFormat: _configuredAudioFormat(),
        );
        final candidateTitle =
            outputName.isNotEmpty ? outputName : _probe!.title.trim();
        if (candidateTitle.isNotEmpty) {
          preTitle = candidateTitle;
        }
        if (resolved.totalBytes > 0) {
          preTotalBytes = resolved.totalBytes;
        }
        if (resolved.label.isNotEmpty) {
          preFormat = resolved.label;
        }
      } else if (detected.isAria2 && _directMeta != null) {
        final candidateTitle =
            outputName.isNotEmpty ? outputName : _directMeta!.fileName.trim();
        if (candidateTitle.isNotEmpty) {
          preTitle = candidateTitle;
        }
        if (_directMeta!.sizeBytes > 0) {
          preTotalBytes = _directMeta!.sizeBytes;
        }
      }
    }
    final result = await widget.controller.add(
      raw,
      dir: _dir.text.trim().isEmpty ? null : _dir.text.trim(),
      engine: _engine,
      media: MediaOptions(
        preset: detected.isMedia ? effectivePreset : MediaPreset.best,
        formatId: detected.isMedia &&
                !_playlist &&
                effectivePreset == MediaPreset.custom
            ? customFormatId
            : '',
        playlist: detected.isMedia && _playlist,
        outputName: outputName,
      ),
      title: preTitle,
      totalBytes: preTotalBytes,
      format: preFormat,
    );
    if (!mounted) {
      return;
    }
    if (result == null ||
        (result.error.isNotEmpty && result.downloads.isEmpty)) {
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
    final showOptions = detected.state == InputState.single ||
        detected.state == InputState.batch;
    final showRename = detected.canRename;
    final showMedia = detected.isMedia;
    final isMultiFile = detected.isTorrentOrMagnet || (showMedia && _playlist);
    final showFetchFormats =
        showMedia && !_playlist && _preset == MediaPreset.custom;
    final qualityOptions = availableQualityPresets(_probe);
    final qualitiesReady = qualityOptions.isNotEmpty && !_probing;
    final activeQualityValue =
        qualityOptions.contains(_preset) ? _preset : MediaPreset.best;
    final bestRes = _playlist ? '' : bestPresetResolution(_probe);
    final bestLabel = bestRes.isNotEmpty ? 'Best ($bestRes)' : 'Best';

    final submitLabel = _busy
        ? 'Adding...'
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
        title: DlBitsLabels.addDownload,
        onClose: () => Navigator.of(context).pop(),
      ),
      content: ConstrainedBox(
        constraints:
            const BoxConstraints(maxWidth: DlBitsBreakpoints.addDialogMaxWidth),
        child: SizedBox(
          width: double.maxFinite,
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
                    label: DlBitsLabels.source,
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
                                tooltip: DlBitsLabels.clear,
                                visualDensity: VisualDensity.compact,
                                iconSize: 19,
                                icon: const Icon(Icons.close_rounded),
                                onPressed: () => _input.clear(),
                              ),
                            IconButton(
                              tooltip: 'Paste',
                              visualDensity: VisualDensity.compact,
                              iconSize: 19,
                              icon: const Icon(Icons.content_paste_rounded),
                              onPressed: () async {
                                final data = await Clipboard.getData(
                                    Clipboard.kTextPlain);
                                final clip = data?.text?.trim() ?? '';
                                if (clip.isEmpty || !mounted) return;
                                final next = _input.text.trim().isEmpty
                                    ? clip
                                    : '${_input.text}\n$clip';
                                _input.text = next;
                                _input.selection = TextSelection.collapsed(
                                    offset: next.length);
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
                      key: ValueKey<String>(
                          '${detected.state}_${detected.kind}_${detected.engine}_${detected.entryCount}'),
                      child: detected.state == InputState.empty
                          ? const SizedBox.shrink()
                          : Padding(
                              padding: const EdgeInsets.only(top: DlBitsSpacing.sm),
                              child: _buildBadge(detected),
                            ),
                    ),
                  ),
                  _buildMetadataCard(context, detected),
                  if (showRename || showOptions || showMedia) ...[
                    const SizedBox(height: DlBitsSpacing.md),
                    _buildOptionsCard(
                      context,
                      detected,
                      showRename: showRename,
                      showOptions: showOptions,
                      showMedia: showMedia,
                      isMultiFile: isMultiFile,
                      showFetchFormats: showFetchFormats,
                      qualityOptions: qualityOptions,
                      qualitiesReady: qualitiesReady,
                      activeQualityValue: activeQualityValue,
                      bestLabel: bestLabel,
                    ),
                  ],
                ],
              ),
            ),
          ),
        ),
      ),
      actions: [
        DlBitsDialogActions(
          cancelLabel: DlBitsLabels.cancel,
          onCancel: () => Navigator.of(context).pop(),
          confirmLabel: submitLabel,
          onConfirm: _busy ||
                  detected.state == InputState.empty ||
                  detected.state == InputState.invalid
              ? null
              : _submit,
          confirmIcon: Icons.add_rounded,
          busy: _busy,
        ),
      ],
    );
  }
}
