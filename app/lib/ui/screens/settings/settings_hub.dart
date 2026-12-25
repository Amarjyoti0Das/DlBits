part of 'settings_screen.dart';

extension _SettingsHubExt on SettingsScreenState {
  Widget _buildCategoryTile({
    required IconData icon,
    required String title,
    required String subtitle,
    required _SettingsSection section,
  }) {
    final scheme = Theme.of(context).colorScheme;
    final text = Theme.of(context).textTheme;
    return Card(
      margin: const EdgeInsets.symmetric(vertical: 4),
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: () => _applyState(() => _section = section),
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 14),
          child: Row(
            children: [
              Container(
                width: 46,
                height: 46,
                decoration: BoxDecoration(
                  color: scheme.primaryContainer,
                  borderRadius: BorderRadius.circular(DlBitsRadii.panel),
                  border: Border.all(
                    color: scheme.primary.withValues(alpha: 0.22),
                    width: 1,
                  ),
                ),
                child: Icon(icon, color: scheme.primary, size: 24),
              ),
              const SizedBox(width: 14),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(title, style: text.titleSmall),
                    const SizedBox(height: 2),
                    Text(
                      subtitle,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: text.bodySmall?.copyWith(color: scheme.onSurfaceVariant),
                    ),
                  ],
                ),
              ),
              Icon(Icons.chevron_right_rounded, color: scheme.onSurfaceVariant),
            ],
          ),
        ),
      ),
    );
  }

  String _sectionTitle(_SettingsSection section) {
    return switch (section) {
      _SettingsSection.general => 'General',
      _SettingsSection.engine => 'Engine Tuning',
      _SettingsSection.network => 'Speed Limits',
      _SettingsSection.proxy => 'Proxy & Headers',
      _SettingsSection.media => 'Media (yt-dlp)',
      _SettingsSection.appearance => 'Appearance',
      _SettingsSection.server => 'Connection & Server',
      _SettingsSection.system => 'System & About',
    };
  }

  IconData _sectionIcon(_SettingsSection section) {
    return switch (section) {
      _SettingsSection.general => Icons.folder_outlined,
      _SettingsSection.engine => Icons.tune_rounded,
      _SettingsSection.network => Icons.speed_rounded,
      _SettingsSection.proxy => Icons.public_rounded,
      _SettingsSection.media => Icons.video_settings_rounded,
      _SettingsSection.appearance => Icons.palette_outlined,
      _SettingsSection.server => Icons.dns_outlined,
      _SettingsSection.system => Icons.info_outline_rounded,
    };
  }

  Widget _buildHub() {
    final dirSummary = _dir.text.trim().isEmpty ? 'Not set' : _dir.text.trim();
    final downLimit = _downLimit.text.trim().isEmpty || _downLimit.text.trim() == '0'
        ? 'Unlimited'
        : _downLimit.text.trim();
    final upLimit = _upLimit.text.trim().isEmpty || _upLimit.text.trim() == '0'
        ? 'Unlimited'
        : _upLimit.text.trim();
    final speedSummary = (downLimit == 'Unlimited' && upLimit == 'Unlimited')
        ? 'Unlimited'
        : '↓ $downLimit · ↑ $upLimit';
    final proxySummary = _proxy.text.trim().isEmpty ? 'No proxy' : 'Proxy set';
    final mediaSummary = Platform.isAndroid
        ? '${widget.controller.defaultQualityPreset} · $_audioFormat · ${_useAria2 ? 'aria2c on' : 'aria2c off'} · ${widget.controller.ytDlpChannel}'
        : '${widget.controller.defaultQualityPreset} · $_audioFormat · ${_useAria2 ? 'aria2c on' : 'aria2c off'}';
    final appearanceParts = <String>[
      _theme == AppDefaults.theme ? 'auto' : _theme,
      _themeModeLabel(widget.controller.themeMode),
      if (widget.controller.compactCards) 'Compact',
      if (!widget.controller.showSpeedMeters) 'No meters',
    ];
    final themeSummary = appearanceParts.join(' · ');
    final rpcSummary = _externalRpcUrl.text.trim().isEmpty ? 'Built-in aria2c' : 'External RPC';
    final connLabel = switch (widget.controller.status) {
      ConnectionStatus.connected => 'Connected',
      ConnectionStatus.connecting => 'Connecting',
      ConnectionStatus.disconnected => 'Offline',
    };
    final serverSummary = widget.controller.mode == ConnectionMode.remote
        ? '$connLabel · Remote · $rpcSummary'
        : '$connLabel · Local daemon · $rpcSummary';

    final splitSummary = _split.text.trim().isEmpty ? '8' : _split.text.trim();
    final connSummary = _maxConn.text.trim().isEmpty ? '8' : _maxConn.text.trim();
    final agentSummary = _userAgent.text.trim().isEmpty ? 'Default UA' : 'Custom UA';
    final health = widget.controller.snapshot?.health;
    final engCount = [
      if (health?.aria2Available == true) 'aria2c',
      if (health?.ytDlpAvailable == true) 'yt-dlp',
      if (health?.ffmpegAvailable == true) 'ffmpeg',
    ];
    final systemSummary = engCount.isEmpty
        ? 'Checking engines'
        : '${engCount.join(', ')} ready';

    Widget groupHeader(String title) {
      return Padding(
        padding: const EdgeInsets.fromLTRB(4, 14, 4, 6),
        child: Text(
          title.toUpperCase(),
          style: Theme.of(context).textTheme.labelSmall?.copyWith(
                color: Theme.of(context).colorScheme.primary,
                fontWeight: FontWeight.w700,
                letterSpacing: 0.7,
              ),
        ),
      );
    }

    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 4, 16, 32),
      children: [
        groupHeader('Downloads & Engines'),
        _buildCategoryTile(
          icon: Icons.folder_outlined,
          title: 'General',
          subtitle: '$dirSummary · ${_maxConcurrent.text.trim()} active · ${widget.controller.defaultEngine}',
          section: _SettingsSection.general,
        ),
        _buildCategoryTile(
          icon: Icons.tune_rounded,
          title: 'Engine Tuning',
          subtitle: '$splitSummary splits · $connSummary conn/server',
          section: _SettingsSection.engine,
        ),
        _buildCategoryTile(
          icon: Icons.video_settings_rounded,
          title: 'Media (yt-dlp)',
          subtitle: mediaSummary,
          section: _SettingsSection.media,
        ),
        groupHeader('Network'),
        _buildCategoryTile(
          icon: Icons.speed_rounded,
          title: 'Speed Limits',
          subtitle: speedSummary,
          section: _SettingsSection.network,
        ),
        _buildCategoryTile(
          icon: Icons.public_rounded,
          title: 'Proxy & Headers',
          subtitle: '$proxySummary · $agentSummary',
          section: _SettingsSection.proxy,
        ),
        groupHeader('App'),
        _buildCategoryTile(
          icon: Icons.palette_outlined,
          title: 'Appearance',
          subtitle: themeSummary,
          section: _SettingsSection.appearance,
        ),
        _buildCategoryTile(
          icon: Icons.dns_outlined,
          title: 'Connection & Server',
          subtitle: serverSummary,
          section: _SettingsSection.server,
        ),
        _buildCategoryTile(
          icon: Icons.info_outline_rounded,
          title: 'System & About',
          subtitle: systemSummary,
          section: _SettingsSection.system,
        ),
        const SizedBox(height: 16),
        _buildDeveloperCard(),
      ],
    );
  }
}
