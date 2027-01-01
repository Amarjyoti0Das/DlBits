import 'dart:io';

import 'package:flutter/material.dart';

import '../../../api/models_config.dart';
import '../../../core/protocol.dart';
import '../../../core/protocol_gen.dart';
import '../../../state/controller.dart';
import 'settings_actions.dart';
import 'settings_form_controller.dart';

enum SettingsSection {
  downloads,
  network,
  media,
  appearance,
  system,
  logs,
  about;

  String get title => switch (this) {
        SettingsSection.downloads => 'Downloads',
        SettingsSection.network => 'Network & Engine',
        SettingsSection.media => 'Media',
        SettingsSection.appearance => 'Appearance',
        SettingsSection.system => 'Server & System',
        SettingsSection.logs => DlBitsLabels.logs,
        SettingsSection.about => 'About',
      };

  String get description => switch (this) {
        SettingsSection.downloads => 'Save folder, concurrency, default engine, and queue safety',
        SettingsSection.network => 'Segmented aria2c tuning, bandwidth caps, proxy, and headers',
        SettingsSection.media => 'Default video quality, audio format, cookies, and yt-dlp options',
        SettingsSection.appearance => 'Theme mode, layout toggles, and color palette presets',
        SettingsSection.system => 'Daemon connection, external RPC, engine health, and preferences',
        SettingsSection.logs => 'Global log output across all downloads',
        SettingsSection.about => 'Version, release updates, and project links',
      };

  IconData get icon => switch (this) {
        SettingsSection.downloads => Icons.folder_outlined,
        SettingsSection.network => Icons.tune_rounded,
        SettingsSection.media => Icons.video_settings_rounded,
        SettingsSection.appearance => Icons.palette_outlined,
        SettingsSection.system => Icons.dns_outlined,
        SettingsSection.logs => Icons.receipt_long_outlined,
        SettingsSection.about => Icons.info_outline_rounded,
      };

  String summary(DlBitsController controller, SettingsFormController form) {
    return switch (this) {
      SettingsSection.downloads => _downloadsSummary(controller, form),
      SettingsSection.network => _networkSummary(form),
      SettingsSection.media => _mediaSummary(controller, form),
      SettingsSection.appearance => _appearanceSummary(controller, form),
      SettingsSection.system => _systemSummary(controller),
      SettingsSection.logs => '${controller.globalLogs.length} entries',
      SettingsSection.about => _aboutSummary(controller),
    };
  }

  static String _aboutSummary(DlBitsController controller) {
    final version = controller.health?.version.trim() ?? '';
    final label = version.isEmpty
        ? DlBitsAppIdentity.appName
        : (version.startsWith('v') || version.startsWith('V') ? version : 'v$version');
    return '$label \u00b7 Releases & links';
  }

  static String _downloadsSummary(DlBitsController controller, SettingsFormController form) {
    final dirSummary = form.dir.text.trim().isEmpty ? 'Not set' : form.dir.text.trim();
    return '$dirSummary \u00b7 ${form.maxConcurrent.text.trim()} active \u00b7 ${controller.defaultEngine}';
  }

  static String _networkSummary(SettingsFormController form) {
    final splitSummary = form.split.text.trim().isEmpty ? '8' : form.split.text.trim();
    final connSummary = form.maxConn.text.trim().isEmpty ? '8' : form.maxConn.text.trim();
    final downLimit = form.downLimit.text.trim().isEmpty || form.downLimit.text.trim() == '0'
        ? 'Unlimited'
        : form.downLimit.text.trim();
    final upLimit = form.upLimit.text.trim().isEmpty || form.upLimit.text.trim() == '0'
        ? 'Unlimited'
        : form.upLimit.text.trim();
    final speedSummary = (downLimit == 'Unlimited' && upLimit == 'Unlimited')
        ? 'Unlimited'
        : '\u2193 $downLimit \u00b7 \u2191 $upLimit';
    final proxySummary = form.proxy.text.trim().isEmpty ? 'No proxy' : 'Proxy set';
    return '$splitSummary splits \u00b7 $connSummary conn \u00b7 $speedSummary \u00b7 $proxySummary';
  }

  static String _mediaSummary(DlBitsController controller, SettingsFormController form) {
    final base =
        '${controller.defaultQualityPreset} \u00b7 ${form.videoFormat} \u00b7 ${form.audioFormat} \u00b7 ${form.useAria2 ? 'aria2c on' : 'aria2c off'}';
    if (Platform.isAndroid) {
      return '$base \u00b7 ${controller.ytDlpChannel}';
    }
    return base;
  }

  static String _appearanceSummary(DlBitsController controller, SettingsFormController form) {
    final appearanceParts = <String>[
      form.theme == AppDefaults.theme ? 'auto' : form.theme,
      themeModeLabel(controller.themeMode),
      if (controller.compactCards) 'Compact',
      if (!controller.showSpeedMeters) 'No meters',
    ];
    return appearanceParts.join(' \u00b7 ');
  }

  static String _systemSummary(DlBitsController controller) {
    final connLabel = switch (controller.status) {
      ConnectionStatus.connected => 'Connected',
      ConnectionStatus.connecting => 'Connecting',
      ConnectionStatus.disconnected => 'Offline',
    };
    final modeLabel = controller.mode == ConnectionMode.remote ? 'Remote' : 'Local daemon';
    final health = controller.snapshot?.health;
    final engCount = [
      if (health?.aria2Available == true) 'aria2c',
      if (health?.ytDlpAvailable == true) 'yt-dlp',
      if (health?.ffmpegAvailable == true) 'ffmpeg',
    ];
    if (engCount.isEmpty) {
      return '$connLabel \u00b7 $modeLabel';
    }
    return '$connLabel \u00b7 $modeLabel \u00b7 ${engCount.join(', ')}';
  }
}
