import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:flutter_test/flutter_test.dart';

import '../support/api_harness.dart';

void main() {
  test('coercion helpers handle unexpected JSON types', () {
    expect(asMap(const <String, dynamic>{'a': 1})['a'], 1);
    expect(asMap(const <String>['a']), isEmpty);
    expect(asList(const <int>[1, 2]), [1, 2]);
    expect(asList('nope'), isEmpty);
    expect(asStringList(<dynamic>['a', 1, null, 'b']), ['a', 'b']);
    expect(asString(123), '');
    expect(asString(null, 'fallback'), 'fallback');
    expect(asInt(42.9), 42);
    expect(asInt('42'), 0);
    expect(asInt('42', 7), 7);
    expect(asDouble(3), 3.0);
    expect(asDouble('3', 1.5), 1.5);
    expect(asBool('true'), isFalse);
    expect(asBool(null, true), isTrue);
  });

  test('health stats and engine health parse defaults and full payloads', () {
    final emptyHealth = HealthInfo.fromJson(const <String, dynamic>{});
    expect(emptyHealth.status, '');
    expect(emptyHealth.program, 'dlbits');
    expect(emptyHealth.version, '');
    expect(emptyHealth.apiVersion, 1);
    expect(emptyHealth.authRequired, isFalse);
    expect(emptyHealth.bind, '');

    final health = HealthInfo.fromJson(<String, dynamic>{
      'status': 'ok',
      'program': 'dlbits',
      'version': '0.2.0',
      'api_version': 2,
      'auth_required': true,
      'bind': '127.0.0.1:7654',
    });
    expect(health.status, 'ok');
    expect(health.version, '0.2.0');
    expect(health.apiVersion, 2);
    expect(health.authRequired, isTrue);
    expect(health.bind, '127.0.0.1:7654');

    final stats = GlobalStats.fromJson(<String, dynamic>{
      'download_speed': 1200,
      'upload_speed': 30,
      'active_count': 2,
      'queued_count': 3,
      'completed_count': 4,
      'failed_count': 5,
    });
    expect(stats.downloadSpeed, 1200);
    expect(stats.uploadSpeed, 30);
    expect(stats.activeCount, 2);
    expect(stats.queuedCount, 3);
    expect(stats.completedCount, 4);
    expect(stats.failedCount, 5);
    expect(const GlobalStats().activeCount, 0);

    final engines = EngineHealth.fromJson(<String, dynamic>{
      'aria2_available': true,
      'aria2_external': true,
      'aria2_message': 'external',
      'ytdlp_available': true,
      'ytdlp_message': 'ok',
      'ffmpeg_available': true,
      'ffmpeg_message': 'ready',
      'history_warning': 'warn',
    });
    expect(engines.aria2Available, isTrue);
    expect(engines.aria2External, isTrue);
    expect(engines.aria2Message, 'external');
    expect(engines.ytDlpAvailable, isTrue);
    expect(engines.ytDlpMessage, 'ok');
    expect(engines.ffmpegAvailable, isTrue);
    expect(engines.ffmpegMessage, 'ready');
    expect(engines.historyWarning, 'warn');
    expect(const EngineHealth().aria2Available, isFalse);
  });

  test('AppConfig serializes all fields and restores defaults', () {
    const defaults = AppConfig(downloadDir: '/tmp/dl');
    expect(defaults.maxConcurrentDownloads, 3);
    expect(defaults.aria2Split, 8);
    expect(defaults.aria2MaxConnPerServer, 8);
    expect(defaults.globalDownloadLimit, '0');
    expect(defaults.globalUploadLimit, '0');
    expect(defaults.userAgent, '');
    expect(defaults.proxyUrl, '');
    expect(defaults.externalRpcUrl, '');
    expect(defaults.externalRpcSecret, '');
    expect(defaults.ytDlpUseAria2, isTrue);
    expect(defaults.ytDlpAudioFormat, 'mp3');
    expect(defaults.ytDlpVideoFormat, 'mp4');
    expect(defaults.ytDlpSubtitles, isFalse);
    expect(defaults.ytDlpCookiesFile, '');
    expect(defaults.theme, 'auto');

    final json = defaults.toJson();
    expect(json, hasLength(16));
    expect(json['download_dir'], '/tmp/dl');
    final restored = AppConfig.fromJson(json);
    expect(restored.toJson(), json);

    const custom = AppConfig(
      downloadDir: '/dl',
      maxConcurrentDownloads: 8,
      aria2Split: 16,
      aria2MaxConnPerServer: 4,
      globalDownloadLimit: '1M',
      globalUploadLimit: '2M',
      userAgent: 'ua',
      proxyUrl: 'http://proxy',
      externalRpcUrl: 'http://rpc',
      externalRpcSecret: 'secret',
      ytDlpUseAria2: false,
      ytDlpAudioFormat: 'opus',
      ytDlpVideoFormat: 'mkv',
      ytDlpSubtitles: true,
      ytDlpCookiesFile: '/cookies',
      theme: 'nord',
    );
    expect(AppConfig.fromJson(custom.toJson()).toJson(), custom.toJson());

    final empty = AppConfig.fromJson(const <String, dynamic>{});
    expect(empty.downloadDir, '');
    expect(empty.globalDownloadLimit, '0');
    expect(empty.ytDlpAudioFormat, 'mp3');
    expect(empty.ytDlpVideoFormat, 'mp4');
    expect(empty.theme, 'auto');
  });

  test('MediaOptions emits only non-default optional fields', () {
    expect(const MediaOptions().toJson(), <String, dynamic>{'preset': 'best'});

    const full = MediaOptions(
      preset: 'custom',
      formatId: '137',
      playlist: true,
      audioFormat: 'mp3',
      videoFormat: 'mkv',
      subtitles: true,
      useAria2Downloader: true,
      cookiesFile: '/c',
      outputName: 'out',
    );
    expect(full.toJson(), <String, dynamic>{
      'preset': 'custom',
      'format_id': '137',
      'playlist': true,
      'audio_format': 'mp3',
      'video_format': 'mkv',
      'subtitles': true,
      'use_aria2_downloader': true,
      'cookies_file': '/c',
      'output_name': 'out',
    });

    final parsed = MediaOptions.fromJson(<String, dynamic>{
      'preset': 5,
      'format_id': '136',
      'playlist': 'yes',
      'audio_format': 'opus',
      'video_format': 'webm',
      'subtitles': true,
      'use_aria2_downloader': true,
      'cookies_file': '/cookies',
      'output_name': '%(title)s',
    });
    expect(parsed.preset, 'best');
    expect(parsed.formatId, '136');
    expect(parsed.playlist, isFalse);
    expect(parsed.audioFormat, 'opus');
    expect(parsed.videoFormat, 'webm');
    expect(parsed.subtitles, isTrue);
    expect(parsed.useAria2Downloader, isTrue);
    expect(parsed.cookiesFile, '/cookies');
    expect(parsed.outputName, '%(title)s');
    expect(
      MediaOptions.fromJson(const <String, dynamic>{}).toJson(),
      const MediaOptions().toJson(),
    );
  });

  test('DownloadItem parses fields and copies log tail only', () {
    final item = DownloadItem.fromJson(<String, dynamic>{
      'id': 'aria2:abc',
      'external_id': 'ext',
      'source': 'magnet:?xt=1',
      'source_kind': 'magnet',
      'engine': 'aria2',
      'title': 'Test',
      'dir': '/dl',
      'files': <dynamic>['/dl/a', 42],
      'total_bytes': 2048,
      'completed_bytes': 1024,
      'download_speed': 512,
      'upload_speed': 10,
      'eta': 3000000000,
      'connections': 8,
      'seeders': 2,
      'peers': 4,
      'progress': 50.5,
      'playlist_index': 2,
      'playlist_count': 10,
      'status': 'active',
      'error_message': 'disk full',
      'added_at': '2026-01-02T03:04:05Z',
      'updated_at': 'not-a-date',
      'log_tail': <dynamic>['one', 7, 'two'],
      'can_delete_files': true,
      'media': <String, dynamic>{'preset': 'audio', 'audio_format': 'opus'},
    });
    expect(item.id, 'aria2:abc');
    expect(item.externalId, 'ext');
    expect(item.source, 'magnet:?xt=1');
    expect(item.sourceKind, 'magnet');
    expect(item.engine, 'aria2');
    expect(item.title, 'Test');
    expect(item.dir, '/dl');
    expect(item.files, ['/dl/a']);
    expect(item.totalBytes, 2048);
    expect(item.completedBytes, 1024);
    expect(item.downloadSpeed, 512);
    expect(item.uploadSpeed, 10);
    expect(item.etaNanos, 3000000000);
    expect(item.connections, 8);
    expect(item.seeders, 2);
    expect(item.peers, 4);
    expect(item.progress, 50.5);
    expect(item.playlistIndex, 2);
    expect(item.playlistCount, 10);
    expect(item.status, 'active');
    expect(item.errorMessage, 'disk full');
    expect(item.addedAt, DateTime.utc(2026, 1, 2, 3, 4, 5));
    expect(item.updatedAt, isNull);
    expect(item.logTail, ['one', 'two']);
    expect(item.canDeleteFiles, isTrue);
    expect(item.media.preset, 'audio');
    expect(item.media.audioFormat, 'opus');
    expect(item.displayTitle, 'Test');

    final updated = item.copyWith(logTail: const <String>['new']);
    expect(updated.logTail, ['new']);
    expect(updated.id, item.id);
    expect(updated.status, item.status);
    expect(updated.addedAt, item.addedAt);
    expect(updated.media.preset, 'audio');

    final fallback = DownloadItem.fromJson(const <String, dynamic>{});
    expect(fallback.status, 'queued');
    expect(fallback.displayTitle, '');
    expect(fallback.logTail, isEmpty);
    expect(fallback.files, isEmpty);
    expect(fallback.media.preset, AppDefaults.preset);
    expect(fallback.media.audioFormat, '');
    expect(fallback.media.formatId, '');
    expect(fallback.media.playlist, isFalse);
    expect(fallback.media.subtitles, isFalse);
  });

  test('DownloadItem status helpers classify every status', () {
    DownloadItem item(String status) => DownloadItem.fromJson(<String, dynamic>{
      'id': 'x',
      'status': status,
      'title': 'T',
    });

    for (final status in ['active', 'probing']) {
      expect(item(status).isActive, isTrue, reason: status);
      expect(item(status).isQueued, isFalse, reason: status);
      expect(item(status).isPaused, isFalse, reason: status);
      expect(item(status).isCompleted, isFalse, reason: status);
      expect(item(status).isFailed, isFalse, reason: status);
    }
    expect(item('queued').isActive, isFalse);
    expect(item('queued').isQueued, isTrue);
    expect(item('paused').isPaused, isTrue);
    expect(item('completed').isCompleted, isTrue);
    expect(item('failed').isFailed, isTrue);
    expect(item('canceled').isFailed, isTrue);
    expect(item('unknown').isActive, isFalse);
    expect(item('unknown').isQueued, isFalse);
    expect(item('unknown').isCompleted, isFalse);
    expect(item('unknown').isFailed, isFalse);
    expect(
      DownloadItem.fromJson(const <String, dynamic>{'source': 'https://a'})
          .displayTitle,
      'https://a',
    );
  });

  test('DownloadItem effectiveEtaNanos prefers server ETA and falls back to speed estimate', () {
    const withServerEta = DownloadItem(
      id: '1',
      source: 'https://a',
      sourceKind: 'http',
      engine: 'aria2',
      title: 'A',
      dir: '/d',
      status: 'active',
      totalBytes: 1000,
      completedBytes: 200,
      downloadSpeed: 100,
      etaNanos: 5000000000,
    );
    expect(withServerEta.effectiveEtaNanos, 5000000000);

    const withFallback = DownloadItem(
      id: '2',
      source: 'https://b',
      sourceKind: 'http',
      engine: 'aria2',
      title: 'B',
      dir: '/d',
      status: 'active',
      totalBytes: 1000,
      completedBytes: 200,
      downloadSpeed: 200,
    );
    expect(withFallback.effectiveEtaNanos, 4000000000);

    const paused = DownloadItem(
      id: '3',
      source: 'https://c',
      sourceKind: 'http',
      engine: 'aria2',
      title: 'C',
      dir: '/d',
      status: 'paused',
      totalBytes: 1000,
      completedBytes: 200,
      downloadSpeed: 200,
      etaNanos: 5000000000,
    );
    expect(paused.effectiveEtaNanos, 0);
  });

  test('MediaFormat builds label from nonempty parts', () {
    final format = MediaFormat.fromJson(<String, dynamic>{
      'format_id': '137',
      'ext': 'mp4',
      'resolution': '1080p',
      'width': 1920,
      'height': 1080,
      'fps': 29.97,
      'filesize': 1024,
      'tbr': 2500.5,
      'vcodec': 'avc1',
      'acodec': 'none',
      'format_note': 'HD',
    });
    expect(format.formatId, '137');
    expect(format.width, 1920);
    expect(format.height, 1080);
    expect(format.fps, 29.97);
    expect(format.filesize, 1024);
    expect(format.tbr, 2500.5);
    expect(format.vcodec, 'avc1');
    expect(format.acodec, 'none');
    expect(format.label, '137 1080p mp4 2501k 1.0 KiB HD (video only)');
    expect(
      MediaFormat.fromJson(const <String, dynamic>{'format_id': '140'}).label,
      '140',
    );
    expect(MediaFormat.fromJson(const <String, dynamic>{}).label, '');
  });

  test('ProbeResult AddResult and Snapshot parse nested collections', () {
    final probe = ProbeResult.fromJson(<String, dynamic>{
      'title': 'Playlist',
      'ext': 'mp4',
      'webpage_url': 'https://example.com/p',
      'is_playlist': true,
      'entry_count': 3,
      'formats': <dynamic>[
        <String, dynamic>{'format_id': '1'},
        'ignored',
      ],
    });
    expect(probe.title, 'Playlist');
    expect(probe.ext, 'mp4');
    expect(probe.webpageUrl, 'https://example.com/p');
    expect(probe.isPlaylist, isTrue);
    expect(probe.entryCount, 3);
    expect(probe.formats.map((f) => f.formatId), ['1', '']);
    expect(const ProbeResult().formats, isEmpty);

    final added = AddResult.fromJson(<String, dynamic>{
      'downloads': <dynamic>[downloadPayload(id: 'aria2:new', title: 'New')],
      'error': 'partial failure',
    });
    expect(added.downloads.single.id, 'aria2:new');
    expect(added.downloads.single.title, 'New');
    expect(added.error, 'partial failure');
    expect(const AddResult().downloads, isEmpty);

    final snapshot = Snapshot.fromJson(<String, dynamic>{
      'downloads': <dynamic>[
        downloadPayload(),
        'bad',
        downloadPayload(id: 'ytdlp:2'),
      ],
      'stats': const <String, dynamic>{'active_count': 2},
      'health': const <String, dynamic>{'aria2_available': true},
      'config': const <String, dynamic>{'download_dir': '/dl'},
    });
    expect(snapshot.downloads, hasLength(3));
    expect(snapshot.find('aria2:abc')?.title, 'a.bin');
    expect(snapshot.find('ytdlp:2')?.id, 'ytdlp:2');
    expect(snapshot.find('missing'), isNull);
    final replaced = snapshot.copyWith(downloads: const <DownloadItem>[]);
    expect(replaced.downloads, isEmpty);
    expect(replaced.stats.activeCount, 2);
    expect(replaced.health.aria2Available, isTrue);
    expect(replaced.config.downloadDir, '/dl');
    expect(const Snapshot().find('x'), isNull);
  });

  test('DownloadItem parses structured merge state and subfiles from JSON', () {
    final active = DownloadItem.fromJson(downloadPayload(status: JobStatus.active));
    expect(active.isMerging, isFalse);
    expect(active.mergeProgress, isNull);
    expect(active.subfiles, isEmpty);

    final mergingPayload = downloadPayload(status: JobStatus.active)
      ..['is_merging'] = true
      ..['merge_progress'] = 42.5
      ..['subfiles'] = <dynamic>[
        <String, dynamic>{
          'id': 's1',
          'title': 'video.mp4',
          'kind': 'video',
          'total_bytes': 1000,
          'completed_bytes': 500,
          'progress': 50,
          'status': 'active',
        },
      ];
    final merging = DownloadItem.fromJson(mergingPayload);
    expect(merging.isMerging, isTrue);
    expect(merging.mergeProgress, 42.5);
    expect(merging.subfiles, hasLength(1));
    expect(merging.subfiles.single.title, 'video.mp4');
    expect(merging.subfiles.single.progress, 50);
  });
}
