import 'dart:async';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';

import '../../../api/models_config.dart';
import '../../../state/android_runtime.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../dialogs/common/ytdlp_update_dialog.dart';
import '../../widgets/common/dialog_header.dart';
import '../../widgets/common/labeled_field.dart';
import '../../widgets/common/motion.dart';
import '../../widgets/common/option_selector.dart';
import '../../widgets/status/status_widgets.dart';
import 'settings_widgets.dart';

part 'settings_hub.dart';
part 'settings_sections.dart';
part 'settings_server_section.dart';

enum _SettingsSection {
  general,
  engine,
  network,
  proxy,
  media,
  appearance,
  server,
  system,
}

void openSettingsScreen(BuildContext context, DlBitsController controller) {
  Navigator.of(context).push(
    MaterialPageRoute<void>(
      builder: (context) => SettingsScreen(controller: controller),
    ),
  );
}

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({
    super.key,
    required this.controller,
    this.embedded = false,
    this.onClose,
  });

  final DlBitsController controller;
  final bool embedded;
  final VoidCallback? onClose;

  @override
  State<SettingsScreen> createState() => SettingsScreenState();
}

class SettingsScreenState extends State<SettingsScreen> {
  _SettingsSection? _section;
  late AppConfig _initial;
  late final TextEditingController _dir;
  late final TextEditingController _maxConcurrent;
  late final TextEditingController _split;
  late final TextEditingController _maxConn;
  late final TextEditingController _downLimit;
  late final TextEditingController _upLimit;
  late final TextEditingController _userAgent;
  late final TextEditingController _proxy;
  late final TextEditingController _cookies;
  late final TextEditingController _externalRpcUrl;
  late final TextEditingController _externalRpcSecret;
  late final TextEditingController _serverUrl;
  late final TextEditingController _serverToken;
  late String _audioFormat;
  late String _theme;
  late bool _subtitles;
  late bool _useAria2;
  bool _clearExternalRpcSecret = false;
  bool _dirty = false;
  bool _saving = false;
  Timer? _autoSaveTimer;

  @override
  void initState() {
    super.initState();
    final cfg = widget.controller.snapshot?.config ?? const AppConfig(downloadDir: '');
    final initialAudioFormat = cfg.ytDlpAudioFormat.trim().toLowerCase();
    _audioFormat = AudioFormats.all.contains(initialAudioFormat) ? initialAudioFormat : AppDefaults.audioFormat;
    _theme = cfg.theme.isEmpty ? AppDefaults.theme : cfg.theme;
    _subtitles = cfg.ytDlpSubtitles;
    _useAria2 = cfg.ytDlpUseAria2;
    _initial = _snapshotConfig(cfg);
    _dir = TextEditingController(text: cfg.downloadDir);
    _maxConcurrent = TextEditingController(text: '${cfg.maxConcurrentDownloads}');
    _split = TextEditingController(text: '${cfg.aria2Split}');
    _maxConn = TextEditingController(text: '${cfg.aria2MaxConnPerServer}');
    _downLimit = TextEditingController(text: cfg.globalDownloadLimit);
    _upLimit = TextEditingController(text: cfg.globalUploadLimit);
    _userAgent = TextEditingController(text: cfg.userAgent);
    _proxy = TextEditingController(text: cfg.proxyUrl);
    _cookies = TextEditingController(text: cfg.ytDlpCookiesFile);
    _externalRpcUrl = TextEditingController(text: cfg.externalRpcUrl);
    _externalRpcSecret = TextEditingController(text: cfg.externalRpcSecret);
    _serverUrl = TextEditingController(
      text: widget.controller.url.isEmpty ? AppDefaults.defaultRemoteUrl : widget.controller.url,
    );
    _serverToken = TextEditingController(text: widget.controller.token);
    for (final field in _watchedControllers) {
      field.addListener(_updateDirty);
    }
  }

  List<TextEditingController> get _watchedControllers => [
        _dir,
        _maxConcurrent,
        _split,
        _maxConn,
        _downLimit,
        _upLimit,
        _userAgent,
        _proxy,
        _cookies,
        _externalRpcUrl,
        _externalRpcSecret,
      ];

  AppConfig _snapshotConfig(AppConfig cfg) {
    final audioFmt = cfg.ytDlpAudioFormat.trim().toLowerCase();
    return AppConfig(
      downloadDir: cfg.downloadDir.trim(),
      maxConcurrentDownloads: cfg.maxConcurrentDownloads,
      aria2Split: cfg.aria2Split,
      aria2MaxConnPerServer: cfg.aria2MaxConnPerServer,
      globalDownloadLimit: cfg.globalDownloadLimit.trim().isEmpty ? '0' : cfg.globalDownloadLimit.trim(),
      globalUploadLimit: cfg.globalUploadLimit.trim().isEmpty ? '0' : cfg.globalUploadLimit.trim(),
      userAgent: cfg.userAgent,
      proxyUrl: cfg.proxyUrl.trim(),
      externalRpcUrl: cfg.externalRpcUrl,
      externalRpcSecret: cfg.externalRpcSecret,
      externalRpcSecretSet: cfg.externalRpcSecretSet,
      ytDlpUseAria2: cfg.ytDlpUseAria2,
      ytDlpAudioFormat: AudioFormats.all.contains(audioFmt) ? audioFmt : AppDefaults.audioFormat,
      ytDlpSubtitles: cfg.ytDlpSubtitles,
      ytDlpCookiesFile: cfg.ytDlpCookiesFile.trim(),
      theme: cfg.theme.isEmpty ? AppDefaults.theme : cfg.theme,
    );
  }

  bool _computeDirty() {
    final downLimit = _downLimit.text.trim().isEmpty ? '0' : _downLimit.text.trim();
    final upLimit = _upLimit.text.trim().isEmpty ? '0' : _upLimit.text.trim();
    return _dir.text.trim() != _initial.downloadDir ||
        _maxConcurrent.text.trim() != '${_initial.maxConcurrentDownloads}' ||
        _split.text.trim() != '${_initial.aria2Split}' ||
        _maxConn.text.trim() != '${_initial.aria2MaxConnPerServer}' ||
        downLimit != _initial.globalDownloadLimit ||
        upLimit != _initial.globalUploadLimit ||
        _userAgent.text.trim() != _initial.userAgent.trim() ||
        _proxy.text.trim() != _initial.proxyUrl ||
        _externalRpcUrl.text.trim() != _initial.externalRpcUrl.trim() ||
        _externalRpcSecret.text.trim() != _initial.externalRpcSecret.trim() ||
        _clearExternalRpcSecret ||
        _audioFormat != _initial.ytDlpAudioFormat ||
        _cookies.text.trim() != _initial.ytDlpCookiesFile ||
        _theme != _initial.theme ||
        _subtitles != _initial.ytDlpSubtitles ||
        _useAria2 != _initial.ytDlpUseAria2;
  }

  void _updateDirty({bool immediate = false}) {
    final next = _computeDirty();
    if (next != _dirty) {
      if (mounted) {
        setState(() => _dirty = next);
      } else {
        _dirty = next;
      }
    }
    if (next) {
      _scheduleAutoSave(immediate: immediate);
    } else {
      _autoSaveTimer?.cancel();
    }
  }

  void _scheduleAutoSave({bool immediate = false}) {
    _autoSaveTimer?.cancel();
    if (immediate) {
      unawaited(_save(silent: true));
      return;
    }
    _autoSaveTimer = Timer(const Duration(milliseconds: 500), () {
      if (mounted && _computeDirty()) {
        unawaited(_save(silent: true));
      }
    });
  }

  @override
  void dispose() {
    _autoSaveTimer?.cancel();
    for (final field in _watchedControllers) {
      field.removeListener(_updateDirty);
    }
    _dir.dispose();
    _maxConcurrent.dispose();
    _split.dispose();
    _maxConn.dispose();
    _downLimit.dispose();
    _upLimit.dispose();
    _userAgent.dispose();
    _proxy.dispose();
    _cookies.dispose();
    _externalRpcUrl.dispose();
    _externalRpcSecret.dispose();
    _serverUrl.dispose();
    _serverToken.dispose();
    if (widget.controller.previewTheme != null) {
      final ctrl = widget.controller;
      WidgetsBinding.instance.addPostFrameCallback((_) {
        ctrl.setPreviewTheme(null);
      });
    }
    super.dispose();
  }

  void _close() {
    widget.controller.setPreviewTheme(null);
    if (widget.embedded) {
      widget.onClose?.call();
    } else {
      Navigator.of(context).pop();
    }
  }

  bool get _isExternalAria2 => widget.controller.snapshot?.health.aria2External ?? false;

  String _externalAria2Notice() {
    final raw = (widget.controller.snapshot?.config.externalRpcUrl ?? '').trim();
    final uri = Uri.tryParse(raw);
    final host = (uri != null && uri.host.isNotEmpty) ? uri.host : raw;
    if (host.isNotEmpty) {
      return 'External aria2 @ $host: global options read-only, RPC fixed.';
    }
    return 'External aria2: global options read-only, RPC fixed.';
  }

  Widget _buildExternalNotice(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Container(
      margin: const EdgeInsets.only(bottom: 12),
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
      decoration: BoxDecoration(
        color: scheme.secondaryContainer.withValues(alpha: 0.7),
        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
        border: Border.all(color: scheme.outlineVariant, width: 1),
      ),
      child: Row(
        children: [
          Icon(Icons.info_outline_rounded, size: 18, color: scheme.onSecondaryContainer),
          const SizedBox(width: 8),
          Expanded(
            child: Text(
              _externalAria2Notice(),
              style: text.bodySmall?.copyWith(
                color: scheme.onSecondaryContainer,
                fontWeight: FontWeight.w600,
              ),
            ),
          ),
        ],
      ),
    );
  }

  Future<void> _save({bool silent = false, bool fromDispose = false}) async {
    if (_saving) {
      return;
    }
    final validationErr = _validationError();
    if (validationErr != null) {
      if (!silent && !fromDispose && mounted) _showMessage(validationErr);
      return;
    }
    final externalAria2 = _isExternalAria2;
    final maxConcurrent = int.parse(_maxConcurrent.text.trim());
    final split = externalAria2 ? _initial.aria2Split : int.tryParse(_split.text.trim());
    final maxConn = externalAria2 ? _initial.aria2MaxConnPerServer : int.tryParse(_maxConn.text.trim());
    final audioFormat = _audioFormat;
    final updated = AppConfig(
      downloadDir: _dir.text.trim(),
      maxConcurrentDownloads: maxConcurrent,
      aria2Split: split ?? _initial.aria2Split,
      aria2MaxConnPerServer: maxConn ?? _initial.aria2MaxConnPerServer,
      globalDownloadLimit: externalAria2
          ? _initial.globalDownloadLimit
          : (_downLimit.text.trim().isEmpty ? '0' : _downLimit.text.trim()),
      globalUploadLimit: externalAria2
          ? _initial.globalUploadLimit
          : (_upLimit.text.trim().isEmpty ? '0' : _upLimit.text.trim()),
      userAgent: externalAria2 ? _initial.userAgent : _userAgent.text.trim(),
      proxyUrl: externalAria2 ? _initial.proxyUrl : _proxy.text.trim(),
      externalRpcUrl: _externalRpcUrl.text.trim(),
      externalRpcSecret: _clearExternalRpcSecret ? '' : _externalRpcSecret.text.trim(),
      externalRpcSecretSet: _clearExternalRpcSecret ? false : _initial.externalRpcSecretSet,
      clearExternalRpcSecret: _clearExternalRpcSecret,
      ytDlpUseAria2: _useAria2,
      ytDlpAudioFormat: audioFormat,
      ytDlpSubtitles: _subtitles,
      ytDlpCookiesFile: _cookies.text.trim(),
      theme: _theme,
    );
    _saving = true;
    if (mounted && !fromDispose) {
      setState(() {});
    }
    AppConfig? saved;
    try {
      saved = await widget.controller.updateConfig(updated);
    } finally {
      _saving = false;
      if (mounted && !fromDispose) {
        setState(() {});
      }
    }
    if (!mounted || fromDispose) {
      return;
    }
    if (saved != null) {
      widget.controller.setPreviewTheme(null);
      _clearExternalRpcSecret = false;
      _initial = _snapshotConfig(saved);
      _updateDirty();
      if (!silent) {
        if (widget.embedded) {
          _showMessage('Settings saved');
        } else {
          Navigator.of(context).pop();
        }
      }
    } else {
      widget.controller.setPreviewTheme(null);
      if (widget.controller.error != null) {
        _showMessage(widget.controller.error!);
      }
    }
  }

  void _applyState(VoidCallback fn) => setState(fn);

  void _showMessage(String message) {
    showAppToast(context, message);
  }

  Future<void> _openRemoteServerSetup() async {
    final saved = await showDialog<bool>(
      context: context,
      builder: (dialogCtx) => AlertDialog(
        insetPadding: DlBitsDialogMetrics.insetPadding,
        titlePadding: DlBitsDialogMetrics.titlePadding,
        contentPadding: DlBitsDialogMetrics.contentPadding,
        actionsPadding: DlBitsDialogMetrics.actionsPadding,
        title: DlBitsDialogTitle(
          icon: Icons.dns_outlined,
          title: 'Use Remote Server',
          onClose: () => Navigator.of(dialogCtx).pop(false),
        ),
        content: SizedBox(
          width: 420,
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              LabeledField(
                label: 'Server URL',
                child: TextField(
                  controller: _serverUrl,
                  decoration: const InputDecoration(
                    hintText: 'http://192.168.1.10:8080',
                  ),
                ),
              ),
              const SizedBox(height: 16),
              LabeledField(
                label: 'Token',
                child: TextField(
                  controller: _serverToken,
                  obscureText: true,
                  decoration: const InputDecoration(
                    hintText: 'Optional',
                  ),
                ),
              ),
            ],
          ),
        ),
        actions: [
          DlBitsDialogActions(
            cancelLabel: 'Cancel',
            onCancel: () => Navigator.of(dialogCtx).pop(false),
            confirmLabel: 'Connect',
            onConfirm: () => Navigator.of(dialogCtx).pop(true),
          ),
        ],
      ),
    );
    if (!mounted) return;
    final url = _serverUrl.text.trim();
    if (saved == true && url.isNotEmpty) {
      final token = _serverToken.text.trim();
      _close();
      widget.controller.connectRemote(url, token: token);
    } else if (saved == true && widget.controller.mode == ConnectionMode.remote) {
      widget.controller.connectLocalManaged();
      setState(() {});
    }
  }

  String _themeDisplayName(String preset) {
    return switch (preset) {
      'auto' => 'System',
      'tokyo' => 'Tokyo Night',
      'catppuccin' => 'Catppuccin',
      'nord' => 'Nord',
      'gruvbox' => 'Gruvbox',
      'dracula' => 'Dracula',
      'rosepine' => 'Rosé Pine',
      'kanagawa' => 'Kanagawa',
      'everforest' => 'Everforest',
      'solarized' => 'Solarized',
      'onedark' => 'One Dark',
      'mono' => 'Mono',
      _ => preset,
    };
  }

  String _themeModeLabel(ThemeMode mode) {
    return switch (mode) {
      ThemeMode.system => 'System',
      ThemeMode.light => 'Light',
      ThemeMode.dark => 'Dark',
    };
  }

  String? _validationError() {
    final externalAria2 = _isExternalAria2;
    if (_dir.text.trim().isEmpty) {
      return 'Download directory cannot be empty';
    }
    final maxConcurrent = int.tryParse(_maxConcurrent.text.trim());
    if (maxConcurrent == null || maxConcurrent < 1 || maxConcurrent > 32) {
      return 'Max active downloads must be between 1 and 32';
    }
    if (!externalAria2) {
      final split = int.tryParse(_split.text.trim());
      if (split == null || split < 1 || split > 64) {
        return 'aria2c splits must be between 1 and 64';
      }
      final maxConn = int.tryParse(_maxConn.text.trim());
      if (maxConn == null || maxConn < 1 || maxConn > 16) {
        return 'Connections per server must be between 1 and 16';
      }
    }
    if (!AudioFormats.all.contains(_audioFormat)) {
      return 'Audio format must be mp3, opus, or m4a';
    }
    return null;
  }

  Widget _buildSectionContent(_SettingsSection section) {
    final externalAria2 = _isExternalAria2;
    return switch (section) {
      _SettingsSection.general => _buildGeneralSection(externalAria2),
      _SettingsSection.engine => _buildEngineTuningSection(externalAria2),
      _SettingsSection.network => _buildNetworkSection(externalAria2),
      _SettingsSection.proxy => _buildProxySection(externalAria2),
      _SettingsSection.media => _buildMediaSection(),
      _SettingsSection.appearance => _buildAppearanceSection(),
      _SettingsSection.server => _buildServerSection(),
      _SettingsSection.system => _buildSystemSection(),
    };
  }

  Widget _buildSubPage(_SettingsSection section) {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final validationError = _dirty ? _validationError() : null;
    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 4, 16, 32),
      children: [
        Padding(
          padding: const EdgeInsets.only(bottom: 12),
          child: Row(
            children: [
              IconButton(
                tooltip: 'Back to settings',
                onPressed: () => setState(() => _section = null),
                icon: const Icon(Icons.arrow_back_rounded),
              ),
              const SizedBox(width: 4),
              Icon(_sectionIcon(section), size: 20, color: scheme.primary),
              const SizedBox(width: 8),
              Expanded(
                child: Text(_sectionTitle(section), style: text.titleMedium),
              ),
              if (_saving)
                const SizedBox(
                  width: 16,
                  height: 16,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              else if (validationError != null)
                Icon(Icons.error_outline_rounded, size: 18, color: scheme.error)
              else if (_dirty)
                Icon(Icons.edit_outlined, size: 16, color: scheme.onSurfaceVariant),
            ],
          ),
        ),
        if (validationError != null)
          Container(
            margin: const EdgeInsets.only(bottom: 12),
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
            decoration: BoxDecoration(
              color: scheme.errorContainer.withValues(alpha: 0.7),
              borderRadius: BorderRadius.circular(DlBitsRadii.tile),
            ),
            child: Row(
              children: [
                Icon(Icons.error_outline_rounded, size: 18, color: scheme.onErrorContainer),
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    validationError,
                    style: text.bodySmall?.copyWith(
                      color: scheme.onErrorContainer,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
              ],
            ),
          ),
        _buildSectionContent(section),
      ],
    );
  }

  Widget _buildBody(BuildContext context) {
    final section = _section;
    return PopScope(
      canPop: section == null,
      onPopInvokedWithResult: (didPop, _) {
        if (!didPop && section != null) {
          setState(() => _section = null);
        }
      },
      child: Align(
        alignment: Alignment.topCenter,
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 640),
          child: AnimatedSwitcher(
            duration: DlBitsMotion.resolve(context, DlBitsMotion.normal),
            switchInCurve: DlBitsMotion.easeOut,
            switchOutCurve: DlBitsMotion.easeIn,
            child: KeyedSubtree(
              key: ValueKey<_SettingsSection?>(section),
              child: section == null ? _buildHub() : _buildSubPage(section),
            ),
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    if (widget.embedded) {
      return _buildBody(context);
    }

    return Scaffold(
      appBar: AppBar(
        title: const Text('Settings'),
      ),
      body: _buildBody(context),
    );
  }
}

