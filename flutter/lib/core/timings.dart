abstract final class DlBitsTimings {
  static const Duration logNotifyDebounce = Duration(milliseconds: 100);
  static const Duration snapshotNotifyThrottle = Duration(milliseconds: 64);
  static const Duration settingsAutoSaveDebounce = Duration(milliseconds: 500);
  static const Duration settingsSavedIndicator = Duration(seconds: 2);
  static const Duration classifyDebounce = Duration(milliseconds: 120);
  static const Duration probeDebounce = Duration(milliseconds: 150);
  static const Duration healthProbeTimeout = Duration(seconds: 2);
  static const Duration serveStartupTimeout = Duration(seconds: 10);
  static const Duration tooltipWait = Duration(milliseconds: 450);
  static const Duration apiConnectTimeout = Duration(seconds: 10);
  static const Duration releaseCheckTimeout = Duration(seconds: 8);
  static const Duration apiProbeTimeout = Duration(seconds: 65);
  static const Duration apiYtDlpUpdateTimeout = Duration(minutes: 2);
  static const Duration apiAddTimeout = Duration(seconds: 35);
  static const Duration apiStreamIdleTimeout = Duration(seconds: 45);
  static const Duration androidPlatformChannelTimeout = Duration(seconds: 25);
  static const Duration androidRetryDelay = Duration(seconds: 1);
  static const int sseReconnectMaxShift = 5;
  static const int sseReconnectMinSeconds = 1;
  static const int sseReconnectMaxSeconds = 30;
  static const int sseReconnectJitterMaxMs = 500;

  static Duration sseReconnectDelay(int attempts, int jitterMs) {
    final baseSeconds =
        (1 << attempts.clamp(0, sseReconnectMaxShift).toInt())
            .clamp(sseReconnectMinSeconds, sseReconnectMaxSeconds);
    return Duration(seconds: baseSeconds, milliseconds: jitterMs);
  }
}
