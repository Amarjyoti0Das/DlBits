part of 'settings_screen.dart';

extension _SettingsActionsExt on SettingsScreenState {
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
      externalRpcUrl: externalAria2 ? _initial.externalRpcUrl : _externalRpcUrl.text.trim(),
      externalRpcSecret: externalAria2
          ? _initial.externalRpcSecret
          : (_clearExternalRpcSecret ? '' : _externalRpcSecret.text.trim()),
      externalRpcSecretSet: externalAria2
          ? _initial.externalRpcSecretSet
          : (_clearExternalRpcSecret ? false : _initial.externalRpcSecretSet),
      clearExternalRpcSecret: externalAria2 ? false : _clearExternalRpcSecret,
      ytDlpUseAria2: _useAria2,
      ytDlpAudioFormat: audioFormat,
      ytDlpSubtitles: _subtitles,
      ytDlpCookiesFile: _cookies.text.trim(),
      theme: _theme,
    );
    _saving = true;
    if (mounted && !fromDispose) {
      _applyState(() {});
    }
    AppConfig? saved;
    try {
      saved = await widget.controller.updateConfig(updated);
    } finally {
      _saving = false;
      if (mounted && !fromDispose) {
        _applyState(() {});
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
      _applyState(() {});
    }
  }

  String _themeDisplayName(String preset) {
    return themeDisplayNameFor(preset);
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
}
