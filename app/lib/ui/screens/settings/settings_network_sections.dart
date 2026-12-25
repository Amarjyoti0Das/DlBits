part of 'settings_screen.dart';

extension _SettingsNetworkSectionsExt on SettingsScreenState {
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
}
