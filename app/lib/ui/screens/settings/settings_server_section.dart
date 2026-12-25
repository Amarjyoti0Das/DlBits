part of 'settings_screen.dart';

extension _SettingsServerExt on SettingsScreenState {
  Widget _buildDeveloperCard() {
    const portfolioUrl = 'https://amarjyoti.dev/';
    const repoUrl = 'https://github.com/Amarjyoti0Dev/DlBits';
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    final semantics = DlBitsSemanticColors.of(context);
    final version = widget.controller.health?.version.trim() ?? '';

    Widget linkTile({
      required Widget icon,
      required String label,
      required String url,
      required String copyToastMessage,
      required String openErrorMessage,
    }) {
      Future<void> copyUrl() async {
        await Clipboard.setData(ClipboardData(text: url));
        if (!mounted) {
          return;
        }
        _showMessage(copyToastMessage);
      }

      return Material(
        color: scheme.surfaceContainerHighest.withValues(alpha: 0.38),
        borderRadius: BorderRadius.circular(DlBitsRadii.tile),
        clipBehavior: Clip.antiAlias,
        child: InkWell(
          borderRadius: BorderRadius.circular(DlBitsRadii.tile),
          onTap: () async {
            if (widget.controller.hapticFeedback) {
              HapticFeedback.selectionClick();
            }
            final opened = await AndroidRuntime.openExternalUrl(url);
            if (opened || !mounted) {
              return;
            }
            await Clipboard.setData(ClipboardData(text: url));
            if (!mounted) {
              return;
            }
            _showMessage(openErrorMessage);
          },
          onLongPress: () async {
            if (widget.controller.hapticFeedback) {
              HapticFeedback.selectionClick();
            }
            await copyUrl();
          },
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 10),
            decoration: BoxDecoration(
              borderRadius: BorderRadius.circular(DlBitsRadii.tile),
              border: Border.all(color: semantics.subtleBorder, width: 1),
            ),
            child: Row(
              children: [
                icon,
                const SizedBox(width: 8),
                Expanded(
                  child: Text(
                    label,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: text.labelMedium?.copyWith(
                      color: scheme.onSurface,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                const SizedBox(width: 4),
                Icon(
                  Icons.open_in_new_rounded,
                  size: 13,
                  color: scheme.onSurfaceVariant.withValues(alpha: 0.65),
                ),
              ],
            ),
          ),
        ),
      );
    }

    return Card(
      margin: EdgeInsets.zero,
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Row(
              children: [
                Container(
                  width: 48,
                  height: 48,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    border: Border.all(color: semantics.subtleBorder, width: 1.2),
                  ),
                  child: ClipOval(
                    child: Image.asset(
                      'assets/avatar.png',
                      width: 48,
                      height: 48,
                      fit: BoxFit.cover,
                      errorBuilder: (context, error, stackTrace) => ColoredBox(
                        color: scheme.surfaceContainerHighest,
                        child: Icon(
                          Icons.person_rounded,
                          color: scheme.onSurfaceVariant,
                          size: 24,
                        ),
                      ),
                    ),
                  ),
                ),
                const SizedBox(width: 14),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Row(
                        children: [
                          Text(
                            'DlBits',
                            style: text.titleSmall?.copyWith(fontWeight: FontWeight.w700),
                          ),
                          if (version.isNotEmpty) ...[
                            const SizedBox(width: 8),
                            Container(
                              padding: const EdgeInsets.symmetric(horizontal: 7, vertical: 2),
                              decoration: BoxDecoration(
                                color: scheme.primaryContainer.withValues(alpha: 0.65),
                                borderRadius: BorderRadius.circular(DlBitsRadii.pill),
                              ),
                              child: Text(
                                'v$version',
                                style: text.labelSmall?.copyWith(
                                  color: scheme.onPrimaryContainer,
                                  fontWeight: FontWeight.w600,
                                  fontFeatures: const [FontFeature.tabularFigures()],
                                ),
                              ),
                            ),
                          ],
                        ],
                      ),
                      const SizedBox(height: 3),
                      Text(
                        'Built by Amarjyoti Das',
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                      ),
                    ],
                  ),
                ),
              ],
            ),
            const SizedBox(height: 14),
            LayoutBuilder(
              builder: (context, constraints) {
                final portfolioTile = linkTile(
                  icon: const PortfolioBrandIcon(size: 16),
                  label: 'amarjyoti.dev',
                  url: portfolioUrl,
                  copyToastMessage: 'Portfolio link copied',
                  openErrorMessage: 'Could not open browser; link copied',
                );
                final repoTile = linkTile(
                  icon: GitHubBrandIcon(size: 16, color: scheme.onSurface),
                  label: 'Amarjyoti0Dev/DlBits',
                  url: repoUrl,
                  copyToastMessage: 'Repository link copied',
                  openErrorMessage: 'Could not open browser; link copied',
                );
                if (constraints.maxWidth >= 360) {
                  return Row(
                    children: [
                      Expanded(child: portfolioTile),
                      const SizedBox(width: 8),
                      Expanded(child: repoTile),
                    ],
                  );
                }
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.stretch,
                  children: [
                    portfolioTile,
                    const SizedBox(height: 8),
                    repoTile,
                  ],
                );
              },
            ),
          ],
        ),
      ),
    );
  }


  Widget _buildSystemSection() {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    final health = widget.controller.health;
    final bind = health?.bind ?? '';
    final engines = widget.controller.snapshot?.health;

    Widget engineStatusRow(String name, bool ok, String msg) {
      return Padding(
        padding: const EdgeInsets.symmetric(vertical: 4),
        child: Row(
          children: [
            Icon(
              ok ? Icons.check_circle_rounded : Icons.error_outline_rounded,
              size: 18,
              color: ok ? scheme.primary : scheme.error,
            ),
            const SizedBox(width: 10),
            Text(name, style: text.bodyMedium?.copyWith(fontWeight: FontWeight.w600)),
            const SizedBox(width: 8),
            Expanded(
              child: Text(
                msg.isNotEmpty ? msg : (ok ? 'Available' : 'Unavailable'),
                textAlign: TextAlign.end,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
              ),
            ),
          ],
        ),
      );
    }

    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SettingsCard(
          children: [
            Text('Engine Status', style: text.titleSmall),
            const SizedBox(height: 10),
            engineStatusRow('aria2c', engines?.aria2Available ?? false, engines?.aria2Message ?? ''),
            engineStatusRow('yt-dlp', engines?.ytDlpAvailable ?? false, engines?.ytDlpMessage ?? ''),
            engineStatusRow('ffmpeg', engines?.ffmpegAvailable ?? false, engines?.ffmpegMessage ?? ''),
            const SizedBox(height: 8),
            Divider(height: 1, color: DlBitsSemanticColors.of(context).subtleBorder),
            const SizedBox(height: 8),
            Text(
              'Version: ${health?.version.isNotEmpty == true ? health!.version : 'Unknown'} · API v${health?.apiVersion ?? 1}',
              style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
            ),
            if (bind.isNotEmpty) ...[
              const SizedBox(height: 6),
              CopyableInfoRow(
                icon: Icons.lan_outlined,
                label: 'Bind',
                value: bind,
                copyTooltip: 'Copy bind address',
                monospace: true,
                haptic: widget.controller.hapticFeedback,
                onCopied: () {
                  if (mounted) {
                    _showMessage('Bind address copied');
                  }
                },
              ),
            ],
          ],
        ),
        if (Platform.isAndroid) ...[
          const SizedBox(height: 12),
          SettingsCard(
            children: [
              Text('Background reliability', style: text.titleSmall),
              const SizedBox(height: 4),
              Text(
                'Recommended on Samsung OneUI, Xiaomi HyperOS, and similar ROMs to prevent background downloads from being killed.',
                style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
              ),
              const SizedBox(height: 12),
              Align(
                alignment: Alignment.centerLeft,
                child: OutlinedButton.icon(
                  onPressed: () async {
                    final alreadyExempt = await AndroidRuntime.requestBatteryExemption();
                    if (!mounted) {
                      return;
                    }
                    if (alreadyExempt) {
                      _showMessage('Battery optimization already disabled');
                    }
                  },
                  icon: const Icon(Icons.battery_saver_rounded, size: 18),
                  label: const Text('Allow unrestricted battery'),
                ),
              ),
            ],
          ),
        ],
        const SizedBox(height: 12),
        SettingsCard(
          children: [
            Text('Preferences', style: text.titleSmall),
            const SizedBox(height: 4),
            Text(
              'Reset local UI toggles and defaults to their recommended values.',
              style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
            ),
            const SizedBox(height: 10),
            Align(
              alignment: Alignment.centerLeft,
              child: OutlinedButton.icon(
                onPressed: () {
                  widget.controller.setThemeMode(ThemeMode.system);
                  widget.controller.setCompactCards(false);
                  widget.controller.setShowSpeedMeters(true);
                  widget.controller.setHapticFeedback(true);
                  widget.controller.setConfirmBeforeClear(true);
                  widget.controller.setDefaultEngine(AppDefaults.engine);
                  widget.controller.setDefaultQualityPreset(AppDefaults.preset);
                  _applyState(() {});
                  _showMessage('UI preferences reset');
                },
                icon: const Icon(Icons.restart_alt_rounded, size: 18),
                label: const Text('Reset UI preferences'),
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildServerSection() {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SettingsCard(
          children: [
            Text(
              widget.controller.mode == ConnectionMode.remote
                  ? 'Connected to remote server: ${widget.controller.url}'
                  : 'Running built-in local daemon',
              style: text.bodyMedium?.copyWith(color: scheme.onSurfaceVariant),
            ),
            const SizedBox(height: 16),
            if (widget.controller.mode == ConnectionMode.remote) ...[
              FilledButton(
                onPressed: () {
                  _close();
                  widget.controller.connectLocalManaged();
                },
                child: const Text('Use Local Daemon'),
              ),
              const SizedBox(height: 10),
              OutlinedButton(
                onPressed: _openRemoteServerSetup,
                child: const Text('Edit Remote Server'),
              ),
            ] else
              FilledButton.tonal(
                onPressed: _openRemoteServerSetup,
                child: const Text('Use Remote Server'),
              ),
          ],
        ),
        const SizedBox(height: 12),
        SettingsCard(
          children: [
            Text('External aria2c RPC', style: text.titleSmall),
            const SizedBox(height: 4),
            Text(
              'Optional. Leave blank to let DlBits manage its built-in aria2c instance.',
              style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: 'RPC URL',
              helper: 'Must use http:// or https:// scheme.',
              child: TextField(
                controller: _externalRpcUrl,
                decoration: const InputDecoration(
                  hintText: 'http://127.0.0.1:6800/jsonrpc',
                ),
              ),
            ),
            const SizedBox(height: 18),
            LabeledField(
              label: 'RPC secret',
              helper: _clearExternalRpcSecret
                  ? 'Saved secret will be cleared on save.'
                  : _initial.externalRpcSecretSet
                      ? 'A secret is currently configured. Leave blank to keep it.'
                      : 'Optional secret token matching aria2c --rpc-secret.',
              child: TextField(
                controller: _externalRpcSecret,
                obscureText: true,
                onChanged: (value) {
                  if (value.trim().isNotEmpty && _clearExternalRpcSecret) {
                    _applyState(() => _clearExternalRpcSecret = false);
                  }
                },
                decoration: InputDecoration(
                  hintText: _clearExternalRpcSecret
                      ? 'Will be cleared'
                      : _initial.externalRpcSecretSet
                          ? 'Configured (leave blank to keep)'
                          : 'Optional',
                  suffixIcon: (_initial.externalRpcSecretSet && !_clearExternalRpcSecret)
                      ? IconButton(
                          tooltip: 'Clear saved RPC secret',
                          icon: const Icon(Icons.close_rounded, size: 18),
                          onPressed: () {
                            _externalRpcSecret.clear();
                            _applyState(() => _clearExternalRpcSecret = true);
                            _updateDirty(immediate: true);
                          },
                        )
                      : null,
                ),
              ),
            ),
            const SizedBox(height: 12),
            Align(
              alignment: Alignment.centerLeft,
              child: OutlinedButton.icon(
                onPressed: () async {
                  _autoSaveTimer?.cancel();
                  if (_computeDirty()) {
                    await _save(silent: true);
                  }
                  if (!mounted) {
                    return;
                  }
                  widget.controller.reconnect();
                  _showMessage('Reconnecting to daemon...');
                },
                icon: const Icon(Icons.refresh_rounded, size: 18),
                label: const Text('Reconnect now'),
              ),
            ),
          ],
        ),
      ],
    );
  }

}
