import 'package:flutter/material.dart';

import '../../../core/protocol_gen.dart';
import '../../../theme/theme.dart';
import 'settings_section_meta.dart';

class SettingsSearchEntry {
  const SettingsSearchEntry({
    required this.section,
    required this.title,
    required this.subtitle,
    this.keywords = const <String>[],
  });

  final SettingsSection section;
  final String title;
  final String subtitle;
  final List<String> keywords;

  bool matches(String query) {
    final needle = query.trim().toLowerCase();
    if (needle.isEmpty) {
      return false;
    }
    if (title.toLowerCase().contains(needle) ||
        subtitle.toLowerCase().contains(needle) ||
        section.title.toLowerCase().contains(needle)) {
      return true;
    }
    for (final keyword in keywords) {
      if (keyword.toLowerCase().contains(needle)) {
        return true;
      }
    }
    return false;
  }
}

const List<SettingsSearchEntry> settingsSearchCatalog = <SettingsSearchEntry>[
  SettingsSearchEntry(
    section: SettingsSection.downloads,
    title: DlBitsLabels.saveFolder,
    subtitle: 'Default folder where new downloads are saved',
    keywords: <String>['dir', 'directory', 'path', 'folder', 'storage'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.downloads,
    title: DlBitsLabels.parallelDownloads,
    subtitle: '1 to 32 simultaneous downloads',
    keywords: <String>['concurrent', 'queue', 'active', 'parallel'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.downloads,
    title: 'Default engine',
    subtitle: 'Initial engine selection in Add Download dialog',
    keywords: <String>['auto', 'aria2', 'aria2c', 'yt-dlp', 'ytdlp'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.downloads,
    title: 'Confirm before Clear All',
    subtitle: 'Ask before clearing finished items',
    keywords: <String>['clear', 'confirm', 'safety', 'dialog'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.network,
    title: DlBitsLabels.splitsPerDownload,
    subtitle: '1 to 64 segments per file',
    keywords: <String>['aria2', 'aria2c', 'split', 'segment', 'tuning'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.network,
    title: DlBitsLabels.connectionsPerServer,
    subtitle: '1 to 16 parallel connections per host',
    keywords: <String>['aria2', 'aria2c', 'connections', 'host', 'tuning'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.network,
    title: DlBitsLabels.downloadSpeedLimit,
    subtitle: 'Bandwidth cap for downloads (0 for unlimited)',
    keywords: <String>['speed', 'limit', 'bandwidth', 'throttle', 'down'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.network,
    title: DlBitsLabels.uploadSpeedLimit,
    subtitle: 'Bandwidth cap for uploads (0 for unlimited)',
    keywords: <String>['speed', 'limit', 'bandwidth', 'throttle', 'up'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.network,
    title: DlBitsLabels.proxyUrl,
    subtitle: 'HTTP, HTTPS, or SOCKS proxy URL',
    keywords: <String>['proxy', 'socks', 'socks5', 'http', 'network'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.network,
    title: DlBitsLabels.userAgent,
    subtitle: 'Custom HTTP User-Agent header',
    keywords: <String>['header', 'ua', 'browser', 'chrome', 'firefox'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.media,
    title: 'Default quality preset',
    subtitle: 'Initial quality selected for new media downloads',
    keywords: <String>['quality', 'preset', 'resolution', '1080p', '4k', '2160p', 'audio'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.media,
    title: DlBitsLabels.videoFormat,
    subtitle: 'Container format for merged video streams',
    keywords: <String>['mp4', 'mkv', 'webm', 'container', 'video'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.media,
    title: DlBitsLabels.audioFormat,
    subtitle: 'Format for audio-only media extraction',
    keywords: <String>['mp3', 'opus', 'm4a', 'audio', 'music'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.media,
    title: DlBitsLabels.cookiesFile,
    subtitle: 'Optional Netscape-format cookies.txt path',
    keywords: <String>['cookie', 'auth', 'login', 'yt-dlp'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.media,
    title: DlBitsLabels.subtitles,
    subtitle: 'Fetch available subtitles when supported',
    keywords: <String>['subs', 'captions', 'srt', 'vtt'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.media,
    title: DlBitsLabels.useAria2ForYtDlp,
    subtitle: 'Accelerate segmented downloads with aria2c',
    keywords: <String>['aria2', 'aria2c', 'yt-dlp', 'external downloader'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.appearance,
    title: 'Theme mode',
    subtitle: 'Follow system or pin light/dark mode',
    keywords: <String>['dark', 'light', 'system', 'brightness'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.appearance,
    title: 'Compact download cards',
    subtitle: 'Use denser spacing for download list items',
    keywords: <String>['compact', 'density', 'layout', 'cards'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.appearance,
    title: 'Show speed meters',
    subtitle: 'Display live download and upload speeds in header',
    keywords: <String>['meter', 'speed', 'header', 'telemetry'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.appearance,
    title: 'Haptic feedback',
    subtitle: 'Tactile response on mobile tabs and quick actions',
    keywords: <String>['vibration', 'haptics', 'mobile', 'touch'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.appearance,
    title: 'Color theme',
    subtitle: 'Choose a color palette preset',
    keywords: <String>['palette', 'color', 'tokyo', 'catppuccin', 'nord', 'gruvbox'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.system,
    title: 'Server',
    subtitle: 'Local daemon, remote server, engine health, and bind address',
    keywords: <String>['remote', 'local', 'daemon', 'host', 'token', 'health', 'aria2c', 'yt-dlp', 'ffmpeg', 'bind', 'reconnect'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.system,
    title: 'External aria2c',
    subtitle: 'Connect to an existing aria2c JSON-RPC endpoint',
    keywords: <String>['rpc', 'secret', 'external', 'aria2', 'jsonrpc'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.system,
    title: 'Reset UI preferences',
    subtitle: 'Restore defaults and toggles',
    keywords: <String>['reset', 'restore', 'defaults', 'preferences', 'battery'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.logs,
    title: DlBitsLabels.logs,
    subtitle: 'Global log output across all downloads',
    keywords: <String>['log', 'logs', 'output', 'history', 'errors', 'clear', 'copy'],
  ),
  SettingsSearchEntry(
    section: SettingsSection.about,
    title: 'About & Updates',
    subtitle: 'App version, GitHub release check, and project links',
    keywords: <String>['about', 'version', 'update', 'release', 'github', 'portfolio'],
  ),
];

List<SettingsSearchEntry> filterSettingsEntries(String query) {
  final needle = query.trim();
  if (needle.isEmpty) {
    return const <SettingsSearchEntry>[];
  }
  return settingsSearchCatalog
      .where((entry) => entry.matches(needle))
      .toList(growable: false);
}

class SettingsSearchField extends StatelessWidget {
  const SettingsSearchField({
    super.key,
    required this.controller,
    required this.onChanged,
    required this.onClear,
  });

  final TextEditingController controller;
  final ValueChanged<String> onChanged;
  final VoidCallback onClear;

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return TextField(
      controller: controller,
      onChanged: onChanged,
      textInputAction: TextInputAction.search,
      decoration: InputDecoration(
        isDense: true,
        hintText: 'Search settings...',
        prefixIcon: Icon(
          Icons.search_rounded,
          size: DlBitsIconSizes.md,
          color: scheme.onSurfaceVariant,
        ),
        prefixIconConstraints: const BoxConstraints(minWidth: 36, minHeight: 36),
        suffixIcon: controller.text.isNotEmpty
            ? IconButton(
                tooltip: 'Clear search',
                visualDensity: VisualDensity.compact,
                icon: Icon(
                  Icons.close_rounded,
                  size: DlBitsIconSizes.sm,
                  color: scheme.onSurfaceVariant,
                ),
                onPressed: onClear,
              )
            : null,
        suffixIconConstraints: const BoxConstraints(minWidth: 32, minHeight: 32),
        contentPadding: const EdgeInsets.symmetric(
          horizontal: DlBitsSpacing.md,
          vertical: DlBitsSpacing.sm + DlBitsSpacing.xxs,
        ),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(DlBitsRadii.input),
        ),
      ),
    );
  }
}
