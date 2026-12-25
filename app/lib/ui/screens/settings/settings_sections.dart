part of 'settings_screen.dart';

extension _SettingsSectionsExt on SettingsScreenState {
  Widget _buildGeneralSection(bool externalAria2) {
    final text = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (externalAria2) _buildExternalNotice(context),
        SettingsCard(
          children: [
            Text('Storage & Queue', style: text.titleSmall),
            const SizedBox(height: 14),
            LabeledField(
              label: 'Download directory',
              helper: 'Default folder where new downloads are saved.',
              child: TextField(
                controller: _dir,
                decoration: InputDecoration(
                  hintText: '/path/to/downloads',
                  suffixIcon: IconButton(
                    tooltip: 'Copy path',
                    icon: const Icon(Icons.content_copy_rounded, size: 18),
                    onPressed: () async {
                      final path = _dir.text.trim();
                      if (path.isEmpty) {
                        return;
                      }
                      await Clipboard.setData(ClipboardData(text: path));
                      if (!mounted) {
                        return;
                      }
                      _showMessage('Download path copied');
                    },
                  ),
                ),
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: 'Max active downloads',
              helper: '1 to 32 simultaneous downloads.',
              child: TextField(
                controller: _maxConcurrent,
                keyboardType: TextInputType.number,
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: 'Default engine',
              helper: 'Initial engine selection in the Add Download dialog.',
              child: InlineOptionSelector<String>(
                value: widget.controller.defaultEngine,
                options: const <(String, String)>[
                  (EngineName.auto, 'Auto'),
                  (EngineName.aria2, 'aria2c'),
                  (EngineName.ytDlp, 'yt-dlp'),
                ],
                onChanged: (value) {
                  widget.controller.setDefaultEngine(value);
                  _applyState(() {});
                },
              ),
            ),
            const SizedBox(height: 10),
            Divider(height: 1, color: DlBitsSemanticColors.of(context).subtleBorder),
            const SizedBox(height: 4),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: widget.controller.confirmBeforeClear,
              onChanged: (value) {
                widget.controller.setConfirmBeforeClear(value);
                _applyState(() {});
              },
              title: const Text('Confirm before Clear All'),
              subtitle: const Text('Ask for confirmation before clearing finished items'),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildEngineTuningSection(bool externalAria2) {
    final text = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (externalAria2) _buildExternalNotice(context),
        SettingsCard(
          children: [
            Text('Segmented Downloads (aria2c)', style: text.titleSmall),
            const SizedBox(height: 14),
            LabeledField(
              label: 'Splits per download',
              helper: externalAria2 ? 'Read-only with external aria2c RPC.' : '1 to 64 segments per file.',
              child: TextField(
                controller: _split,
                enabled: !externalAria2,
                keyboardType: TextInputType.number,
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: 'Connections per server',
              helper: externalAria2
                  ? 'Read-only with external aria2c RPC.'
                  : '1 to 16 parallel connections per host.',
              child: TextField(
                controller: _maxConn,
                enabled: !externalAria2,
                keyboardType: TextInputType.number,
              ),
            ),
            const SizedBox(height: 10),
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: externalAria2
                    ? null
                    : () {
                        _split.text = '8';
                        _maxConn.text = '8';
                        _updateDirty(immediate: true);
                        _applyState(() {});
                      },
                icon: const Icon(Icons.restart_alt_rounded, size: 18),
                label: const Text('Reset tuning defaults'),
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildNetworkSection(bool externalAria2) {
    final text = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (externalAria2) _buildExternalNotice(context),
        SettingsCard(
          children: [
            Text('Bandwidth Limits', style: text.titleSmall),
            const SizedBox(height: 14),
            LabeledField(
              label: 'Global download speed limit',
              helper: externalAria2
                  ? 'Read-only with external aria2c RPC.'
                  : 'Use 0 for unlimited, or values like 5M / 500K.',
              child: TextField(
                controller: _downLimit,
                enabled: !externalAria2,
                decoration: const InputDecoration(
                  hintText: 'e.g. 5M or 0',
                ),
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: 'Global upload speed limit',
              helper: externalAria2
                  ? 'Read-only with external aria2c RPC.'
                  : 'Use 0 for unlimited, or values like 2M / 250K.',
              child: TextField(
                controller: _upLimit,
                enabled: !externalAria2,
                decoration: const InputDecoration(
                  hintText: 'e.g. 2M or 0',
                ),
              ),
            ),
            const SizedBox(height: 10),
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: externalAria2
                    ? null
                    : () {
                        _downLimit.text = '0';
                        _upLimit.text = '0';
                        _updateDirty(immediate: true);
                        _applyState(() {});
                      },
                icon: const Icon(Icons.speed_rounded, size: 18),
                label: const Text('Clear speed limits'),
              ),
            ),
          ],
        ),
      ],
    );
  }

  Widget _buildProxySection(bool externalAria2) {
    final text = Theme.of(context).textTheme;
    const uaPresets = <(String, String)>[
      ('Default', ''),
      ('Chrome', 'Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36'),
      ('Firefox', 'Mozilla/5.0 (X11; Linux x86_64; rv:133.0) Gecko/20100101 Firefox/133.0'),
      ('Mobile', 'Mozilla/5.0 (Linux; Android 14) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Mobile Safari/537.36'),
    ];
    final currentUA = _userAgent.text.trim();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        if (externalAria2) _buildExternalNotice(context),
        SettingsCard(
          children: [
            Text('Proxy & Headers', style: text.titleSmall),
            const SizedBox(height: 14),
            LabeledField(
              label: 'Proxy URL',
              helper: externalAria2
                  ? 'Read-only with external aria2c RPC.'
                  : 'Supports http, https, socks4, socks4a, socks5, socks5h.',
              child: TextField(
                controller: _proxy,
                enabled: !externalAria2,
                decoration: InputDecoration(
                  hintText: 'http://127.0.0.1:8080',
                  suffixIcon: !externalAria2 && _proxy.text.isNotEmpty
                      ? IconButton(
                          tooltip: 'Clear proxy',
                          icon: const Icon(Icons.close_rounded, size: 18),
                          onPressed: () {
                            _proxy.clear();
                            _updateDirty(immediate: true);
                            _applyState(() {});
                          },
                        )
                      : null,
                ),
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: 'User-Agent',
              helper: externalAria2
                  ? 'Read-only with external aria2c RPC.'
                  : 'Optional custom HTTP User-Agent header for requests.',
              child: TextField(
                controller: _userAgent,
                enabled: !externalAria2,
                decoration: InputDecoration(
                  hintText: 'Leave empty for engine default',
                  suffixIcon: !externalAria2 && _userAgent.text.isNotEmpty
                      ? IconButton(
                          tooltip: 'Clear User-Agent',
                          icon: const Icon(Icons.close_rounded, size: 18),
                          onPressed: () {
                            _userAgent.clear();
                            _updateDirty(immediate: true);
                            _applyState(() {});
                          },
                        )
                      : null,
                ),
              ),
            ),
            if (!externalAria2) ...[
              const SizedBox(height: 10),
              Wrap(
                spacing: 8,
                runSpacing: 6,
                children: [
                  for (final preset in uaPresets)
                    ChoiceChip(
                      label: Text(preset.$1),
                      selected: currentUA == preset.$2,
                      onSelected: (_) {
                        _userAgent.text = preset.$2;
                        _updateDirty(immediate: true);
                        _applyState(() {});
                      },
                    ),
                ],
              ),
            ],
          ],
        ),
      ],
    );
  }

  Widget _buildMediaSection() {
    final text = Theme.of(context).textTheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SettingsCard(
          children: [
            Text('Default Formats', style: text.titleSmall),
            const SizedBox(height: 14),
            LabeledField(
              label: 'Default quality preset',
              helper: 'Initial quality selected for new media downloads.',
              child: InlineOptionSelector<String>(
                value: widget.controller.defaultQualityPreset,
                options: const <(String, String)>[
                  (MediaPreset.best, 'Best'),
                  (MediaPreset.p2160, '2160p'),
                  (MediaPreset.p1440, '1440p'),
                  (MediaPreset.p1080, '1080p'),
                  (MediaPreset.p720, '720p'),
                  (MediaPreset.p480, '480p'),
                  (MediaPreset.p360, '360p'),
                  (MediaPreset.p240, '240p'),
                  (MediaPreset.p144, '144p'),
                  (MediaPreset.audio, 'Audio'),
                ],
                onChanged: (value) {
                  widget.controller.setDefaultQualityPreset(value);
                  _applyState(() {});
                },
              ),
            ),
            const SizedBox(height: 16),
            LabeledField(
              label: 'Default audio format',
              helper: 'Format used for audio-only media extraction.',
              child: InlineOptionSelector<String>(
                value: _audioFormat,
                options: AudioFormats.all.map((fmt) => (fmt, fmt)).toList(),
                onChanged: (value) {
                  _applyState(() => _audioFormat = value);
                  _updateDirty(immediate: true);
                },
              ),
            ),
          ],
        ),
        const SizedBox(height: 12),
        SettingsCard(
          children: [
            Text('Extraction & Engine', style: text.titleSmall),
            const SizedBox(height: 14),
            LabeledField(
              label: 'Cookies file',
              helper: 'Optional path to a Netscape-format cookies.txt file.',
              child: TextField(
                controller: _cookies,
                decoration: const InputDecoration(
                  hintText: '/path/to/cookies.txt',
                ),
              ),
            ),
            const SizedBox(height: 12),
            Divider(height: 1, color: DlBitsSemanticColors.of(context).subtleBorder),
            const SizedBox(height: 4),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: _subtitles,
              onChanged: (value) {
                _applyState(() => _subtitles = value);
                _updateDirty(immediate: true);
              },
              title: const Text('Download subtitles'),
              subtitle: const Text('Fetch available subtitles when supported'),
            ),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: _useAria2,
              onChanged: (value) {
                _applyState(() => _useAria2 = value);
                _updateDirty(immediate: true);
              },
              title: const Text('Use aria2c for yt-dlp'),
              subtitle: const Text('Accelerate segmented downloads with aria2c'),
            ),
          ],
        ),
        if (Platform.isAndroid) ...[
          const SizedBox(height: 12),
          SettingsCard(
            children: [
              LabeledField(
                label: 'yt-dlp channel',
                child: InlineOptionSelector<String>(
                  value: widget.controller.ytDlpChannel,
                  options: const <(String, String)>[
                    (YtDlpChannels.stable, 'Stable'),
                    (YtDlpChannels.nightly, 'Nightly'),
                  ],
                  onChanged: (next) async {
                    if (next == widget.controller.ytDlpChannel) {
                      return;
                    }
                    await widget.controller.setYtDlpChannel(next);
                    if (!mounted) {
                      return;
                    }
                    _applyState(() {});
                    _showMessage('Switched yt-dlp channel to $next. Previous update cleared.');
                  },
                ),
              ),
              const SizedBox(height: 12),
              OutlinedButton.icon(
                onPressed: () => promptUpdateYtDlp(context, widget.controller),
                icon: const Icon(Icons.system_update_outlined),
                label: Text('Update yt-dlp (${widget.controller.ytDlpChannel})'),
              ),
            ],
          ),
        ],
      ],
    );
  }

  Widget _buildAppearanceSection() {
    final text = Theme.of(context).textTheme;
    final scheme = Theme.of(context).colorScheme;
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        SettingsCard(
          children: [
            LabeledField(
              label: 'Theme mode',
              helper: 'Follow the OS or pin light/dark mode for this session.',
              child: SegmentedButton<ThemeMode>(
                segments: const [
                  ButtonSegment<ThemeMode>(
                    value: ThemeMode.system,
                    icon: Icon(Icons.brightness_auto_rounded, size: 17),
                    label: Text('System'),
                  ),
                  ButtonSegment<ThemeMode>(
                    value: ThemeMode.light,
                    icon: Icon(Icons.light_mode_rounded, size: 17),
                    label: Text('Light'),
                  ),
                  ButtonSegment<ThemeMode>(
                    value: ThemeMode.dark,
                    icon: Icon(Icons.dark_mode_rounded, size: 17),
                    label: Text('Dark'),
                  ),
                ],
                selected: <ThemeMode>{widget.controller.themeMode},
                onSelectionChanged: (selection) {
                  widget.controller.setThemeMode(selection.first);
                  _applyState(() {});
                },
              ),
            ),
            const SizedBox(height: 10),
            Divider(height: 1, color: DlBitsSemanticColors.of(context).subtleBorder),
            const SizedBox(height: 4),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: widget.controller.showSpeedMeters,
              onChanged: (value) {
                widget.controller.setShowSpeedMeters(value);
                _applyState(() {});
              },
              title: const Text('Show speed meters'),
              subtitle: const Text('Display live download and upload speeds in the header'),
            ),
            SwitchListTile(
              contentPadding: EdgeInsets.zero,
              value: widget.controller.hapticFeedback,
              onChanged: (value) {
                widget.controller.setHapticFeedback(value);
                _applyState(() {});
              },
              title: const Text('Haptic feedback'),
              subtitle: const Text('Tactile response on mobile tabs and quick actions'),
            ),
          ],
        ),
        const SizedBox(height: 12),
        SettingsCard(
          children: [
            Row(
              children: [
                Expanded(child: Text('Color Theme', style: text.titleSmall)),
                Text(
                  _themeDisplayName(_theme),
                  style: text.labelMedium?.copyWith(color: scheme.primary),
                ),
              ],
            ),
            const SizedBox(height: 4),
            Text(
              'Tap a palette to preview and apply instantly.',
              style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
            ),
            const SizedBox(height: 14),
            LayoutBuilder(
              builder: (context, constraints) {
                final columns = constraints.maxWidth >= 720
                    ? 4
                    : constraints.maxWidth >= 500
                        ? 3
                        : 2;
                return GridView.builder(
                  shrinkWrap: true,
                  physics: const NeverScrollableScrollPhysics(),
                  gridDelegate: SliverGridDelegateWithFixedCrossAxisCount(
                    crossAxisCount: columns,
                    mainAxisSpacing: 10,
                    crossAxisSpacing: 10,
                    mainAxisExtent: 98,
                  ),
                  itemCount: themePresets.length,
                  itemBuilder: (context, index) {
                    final name = themePresets[index];
                    final selected = _theme == name;
                    final preview = themePreviewColors(
                      name,
                      Theme.of(context).brightness,
                      systemSeed: widget.controller.systemAccentColor,
                    );
                    return ThemePresetTile(
                      name: _themeDisplayName(name),
                      swatches: preview.accents,
                      surfaceColor: preview.surface,
                      elevatedColor: preview.elevated,
                      selected: selected,
                      onTap: () {
                        if (widget.controller.hapticFeedback) {
                          HapticFeedback.selectionClick();
                        }
                        _applyState(() => _theme = name);
                        widget.controller.setPreviewTheme(name);
                        _updateDirty(immediate: true);
                      },
                    );
                  },
                );
              },
            ),
          ],
        ),
      ],
    );
  }

}
