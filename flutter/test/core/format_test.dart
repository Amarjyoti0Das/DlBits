import 'package:dlbits/core/format.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('formatBytes scales units', () {
    expect(formatBytes(0), '0 B');
    expect(formatBytes(512), '512 B');
    expect(formatBytes(1536), '1.5 KiB');
    expect(formatBytes(2 * 1024 * 1024), '2.0 MiB');
  });

  test('formatBytes handles negative values and unit boundaries', () {
    expect(formatBytes(-1), '0 B');
    expect(formatBytes(-1024), '0 B');
    expect(formatBytes(1), '1 B');
    expect(formatBytes(1023), '1023 B');
    expect(formatBytes(1024), '1.0 KiB');
    expect(formatBytes(1537), '1.5 KiB');
    expect(formatBytes(1024 * 1024 - 1), '1024.0 KiB');
    expect(formatBytes(1024 * 1024), '1.0 MiB');
    expect(formatBytes(1024 * 1024 * 1024), '1.0 GiB');
    expect(formatBytes(1024 * 1024 * 1024 * 1024), '1.0 TiB');
    expect(formatBytes(1024 * 1024 * 1024 * 1024 * 1024), '1.0 PiB');
    expect(formatBytes(1 << 62), '4.0 EiB');
  });

  test('formatSpeed appends per second suffix', () {
    expect(formatSpeed(0), '0 B/s');
    expect(formatSpeed(-5), '0 B/s');
    expect(formatSpeed(2048), '2.0 KiB/s');
    expect(formatSpeed(1024 * 1024), '1.0 MiB/s');
  });

  test('formatEta renders nanoseconds', () {
    expect(formatEta(0), '--');
    expect(formatEta(500000000), '1s');
    expect(formatEta(65000000000), '1m05s');
    expect(formatEta(3660000000000), '1h01m');
  });

  test('formatEta clamps subsecond values and pads minute fields', () {
    expect(formatEta(-1000000000), '--');
    expect(formatEta(1), '1s');
    expect(formatEta(999999999), '1s');
    expect(formatEta(1000000000), '1s');
    expect(formatEta(59000000000), '59s');
    expect(formatEta(60000000000), '1m00s');
    expect(formatEta(3599000000000), '59m59s');
    expect(formatEta(3600000000000), '1h00m');
    expect(formatEta(360000000000000), '4d04h');
  });

  test('clampProgress bounds values', () {
    expect(clampProgress(-10), 0);
    expect(clampProgress(42.5), 42.5);
    expect(clampProgress(150), 100);
    expect(clampProgress(double.nan), 0);
  });

  test('clampProgress handles infinities and exact boundaries', () {
    expect(clampProgress(double.negativeInfinity), 0);
    expect(clampProgress(double.infinity), 100);
    expect(clampProgress(0), 0);
    expect(clampProgress(100), 100);
    expect(clampProgress(99.9), 99.9);
  });

  test('shortId strips aria2 prefix and truncates to 10 characters', () {
    expect(shortId(''), '');
    expect(shortId('aria2:abc'), 'abc');
    expect(shortId('0123456789ab'), '0123456789');
    expect(shortId('aria2:0123456789abcdef'), '0123456789');
  });

  test('formatDuration formats concise durations', () {
    expect(formatDuration(Duration.zero), '--');
    expect(formatDuration(const Duration(seconds: -5)), '--');
    expect(formatDuration(const Duration(seconds: 12)), '12s');
    expect(formatDuration(const Duration(minutes: 3, seconds: 5)), '3m 05s');
    expect(formatDuration(const Duration(hours: 1, minutes: 12)), '1h 12m');
    expect(formatDuration(const Duration(days: 2, hours: 3)), '2d 03h');
  });

  test('formatTimestamp formats today as time and older dates with date prefix', () {
    final now = DateTime.now();
    final today = DateTime(now.year, now.month, now.day, 9, 5, 7);
    expect(formatTimestamp(today), '09:05:07');

    final older = DateTime(2024, 2, 3, 14, 15, 16);
    expect(formatTimestamp(older), '2024-02-03 14:15:16');
  });

  test('splitFilePath splits unix and windows paths into dir and name', () {
    expect(splitFilePath('file.bin'), (dir: '', name: 'file.bin'));
    expect(splitFilePath('/downloads/sub/file.bin'), (dir: '/downloads/sub', name: 'file.bin'));
    expect(splitFilePath('/file.bin'), (dir: '/', name: 'file.bin'));
    expect(splitFilePath('/downloads/folder/'), (dir: '/downloads', name: 'folder'));
    expect(splitFilePath(r'C:\Users\me\video.mp4'), (dir: r'C:\Users\me', name: 'video.mp4'));
  });
}
