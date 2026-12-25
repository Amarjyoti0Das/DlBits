abstract final class DlBitsTimings {
  static const Duration logNotifyDebounce = Duration(milliseconds: 100);
  static const Duration snapshotNotifyThrottle = Duration(milliseconds: 64);
  static const Duration settingsAutoSaveDebounce = Duration(milliseconds: 500);
  static const Duration classifyDebounce = Duration(milliseconds: 220);
  static const Duration probeDebounce = Duration(milliseconds: 450);
  static const Duration healthProbeTimeout = Duration(seconds: 2);
  static const Duration serveStartupTimeout = Duration(seconds: 10);
  static const Duration tooltipWait = Duration(milliseconds: 450);
}
