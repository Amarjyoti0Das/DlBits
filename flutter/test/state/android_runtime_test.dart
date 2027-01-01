import 'package:dlbits/state/android_runtime.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  group('YtDlpChannels', () {
    test('normalizes channel values to stable or nightly', () {
      expect(YtDlpChannels.normalize('nightly'), YtDlpChannels.nightly);
      expect(YtDlpChannels.normalize(' NIGHTLY '), YtDlpChannels.nightly);
      expect(YtDlpChannels.normalize('stable'), YtDlpChannels.stable);
      expect(YtDlpChannels.normalize(''), YtDlpChannels.stable);
      expect(YtDlpChannels.normalize('unknown'), YtDlpChannels.stable);
    });
  });

  group('YtDlpUpdateInfo', () {
    test('none defaults to no update available', () {
      const info = YtDlpUpdateInfo.none();
      expect(info.updateAvailable, isFalse);
      expect(info.currentVersion, isEmpty);
      expect(info.latestVersion, isEmpty);
      expect(info.channel, YtDlpChannels.stable);
    });

    test('preserves update metadata', () {
      const info = YtDlpUpdateInfo(
        updateAvailable: true,
        currentVersion: '2026.01.01',
        latestVersion: '2026.02.01',
        channel: YtDlpChannels.nightly,
      );
      expect(info.updateAvailable, isTrue);
      expect(info.currentVersion, '2026.01.01');
      expect(info.latestVersion, '2026.02.01');
      expect(info.channel, YtDlpChannels.nightly);
    });
  });
}
