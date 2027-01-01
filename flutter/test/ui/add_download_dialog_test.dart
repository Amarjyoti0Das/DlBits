import 'dart:async';

import 'package:dlbits/api/client.dart';
import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/ui/dialogs/add_download/add_download_form_state.dart';
import 'package:dlbits/ui/dialogs/add_download/add_download_quality_resolver.dart';
import 'package:dlbits/ui/dialogs/add_download/add_download_dialog.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

class _PendingProbeClient extends DlBitsClient {
  _PendingProbeClient(this.probeResult) : super('http://127.0.0.1');

  final Completer<ProbeResult> probeResult;
  MediaOptions? addedMedia;

  @override
  Future<ClassifyResult> classifySource(
    String input, {
    String engine = AppDefaults.engine,
  }) async {
    return const ClassifyResult(
      valid: true,
      sourceKind: 'media',
      engine: EngineName.ytDlp,
      suggestedName: 'Clip',
    );
  }

  @override
  Future<ProbeResult> probe(String url) => probeResult.future;

  @override
  Future<AddResult> add(
    String input, {
    String? dir,
    String engine = AppDefaults.engine,
    MediaOptions? media,
    String? title,
    int? totalBytes,
    String? format,
  }) async {
    addedMedia = media;
    return const AddResult(
      downloads: <DownloadItem>[
        DownloadItem(
          id: 'ytdlp:test',
          source: 'https://www.youtube.com/watch?v=clip',
          sourceKind: 'media',
          engine: 'ytdlp',
          title: 'Clip',
          dir: '',
          status: JobStatus.queued,
        ),
      ],
    );
  }

  @override
  Future<Snapshot> snapshot() async => const Snapshot();
}

void main() {
  test('parseMagnetMetadata extracts name, size, and tracker count', () {
    final meta = parseMagnetMetadata(
      'magnet:?xt=urn:btih:0123456789abcdef&dn=Linux+ISO&xl=2048&tr=udp://a&tr=udp://b',
    );
    expect(meta, isNotNull);
    expect(meta!.fileName, 'Linux ISO');
    expect(meta.sizeBytes, 2048);
    expect(meta.contentType, contains('2 trackers'));
    expect(parseMagnetMetadata('https://example.com/file.iso'), isNull);
  });

  test('resolveCustomFormatId and estimatedProbeSize combine selected formats',
      () {
    expect(resolveCustomFormatId('137', '140'), '137+140');
    expect(resolveCustomFormatId('22', ''), '22');
    expect(resolveCustomFormatId('', '140'), '140');

    final probe = ProbeResult(
      title: 'Sample',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v',
      formats: <MediaFormat>[
        MediaFormat(
            formatId: '137',
            ext: 'mp4',
            resolution: '1920x1080',
            vcodec: 'avc1',
            acodec: 'none',
            filesize: 1000,
            height: 1080),
        MediaFormat(
            formatId: '140',
            ext: 'm4a',
            resolution: 'audio only',
            vcodec: 'none',
            acodec: 'mp4a',
            filesize: 250),
        MediaFormat(
            formatId: '22',
            ext: 'mp4',
            resolution: '1280x720',
            vcodec: 'avc1',
            acodec: 'mp4a',
            filesize: 900,
            height: 720),
      ],
    );
    expect(
      estimatedProbeSize(probe,
          preset: MediaPreset.custom,
          videoFormatId: '137',
          audioFormatId: '140'),
      1250,
    );
    expect(
      estimatedProbeSize(probe,
          preset: MediaPreset.best, videoFormatId: '', audioFormatId: ''),
      1250,
    );
  });

  test('bestPresetResolution picks highest video up to 2160p with fallback',
      () {
    expect(bestPresetResolution(null), '');
    final audioOnly = ProbeResult(
      title: 'Audio',
      ext: 'm4a',
      webpageUrl: 'https://example.com/a',
      formats: <MediaFormat>[
        MediaFormat(
            formatId: '140',
            ext: 'm4a',
            resolution: 'audio only',
            vcodec: 'none',
            acodec: 'mp4a'),
      ],
    );
    expect(bestPresetResolution(audioOnly), '');

    final with4kAnd8k = ProbeResult(
      title: '8K Video',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v',
      formats: <MediaFormat>[
        MediaFormat(
            formatId: '402',
            ext: 'mp4',
            resolution: '7680x4320',
            vcodec: 'av01',
            acodec: 'none',
            height: 4320),
        MediaFormat(
            formatId: '313',
            ext: 'webm',
            resolution: '3840x2160',
            vcodec: 'vp9',
            acodec: 'none',
            height: 2160),
        MediaFormat(
            formatId: '137',
            ext: 'mp4',
            resolution: '1920x1080',
            vcodec: 'avc1',
            acodec: 'none',
            height: 1080),
      ],
    );
    expect(bestPresetResolution(with4kAnd8k), '2160p');

    final only8k = ProbeResult(
      title: '8K Only',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v8k',
      formats: <MediaFormat>[
        MediaFormat(
            formatId: '402',
            ext: 'mp4',
            resolution: '7680x4320',
            vcodec: 'av01',
            acodec: 'none',
            height: 4320),
      ],
    );
    expect(bestPresetResolution(only8k), '4320p');
  });

  test('resolvePresetQuality matches yt-dlp sort order and marks approx sizes',
      () {
    final probe = ProbeResult(
      title: 'Codec Test',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v',
      formats: <MediaFormat>[
        MediaFormat(
          formatId: 'drm',
          ext: 'mp4',
          resolution: '1920x1080',
          vcodec: 'av01',
          acodec: 'none',
          filesize: 999999,
          tbr: 9000,
          height: 1080,
          hasDrm: true,
        ),
        MediaFormat(
          formatId: '137',
          ext: 'mp4',
          resolution: '1920x1080',
          vcodec: 'avc1',
          acodec: 'none',
          filesize: 4096,
          tbr: 4500,
          height: 1080,
        ),
        MediaFormat(
          formatId: '399',
          ext: 'mp4',
          resolution: '1920x1080',
          vcodec: 'av01.0.08M.08',
          acodec: 'none',
          filesize: 1024,
          filesizeApprox: true,
          tbr: 1600,
          height: 1080,
        ),
        MediaFormat(
          formatId: '140',
          ext: 'm4a',
          resolution: 'audio only',
          vcodec: 'none',
          acodec: 'mp4a',
          filesize: 1024,
          tbr: 128,
          languagePreference: 10,
        ),
        MediaFormat(
          formatId: '251',
          ext: 'webm',
          resolution: 'audio only',
          vcodec: 'none',
          acodec: 'opus',
          filesize: 512,
          tbr: 160,
          languagePreference: -1,
        ),
      ],
    );
    final resolved = resolvePresetQuality(probe, preset: MediaPreset.p1080);
    expect(resolved.format, 'MP4');
    expect(resolved.totalBytes, 2048);
    expect(resolved.isApprox, isTrue);

    final label = formatQualityOptionLabel(
      MediaPreset.p1080,
      probe,
      bestLabel: 'Best',
    );
    expect(label, contains('~2.0 KiB'));
  });

  testWidgets(
      'AddDownloadDialog shows batch submit count and blocks invalid source',
      (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);

    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: Scaffold(body: AddDownloadDialog(controller: controller)),
      ),
    );
    await tester.pump();

    await tester.enterText(
      find.byType(TextField).first,
      'https://example.com/a.iso\nhttps://example.com/b.iso',
    );
    await tester.pump();
    expect(find.text('Add 2'), findsOneWidget);

    await tester.enterText(find.byType(TextField).first, 'not-a-valid-source');
    await tester.pump();
    final submitButton = tester.widget<FilledButton>(find.byType(FilledButton));
    expect(submitButton.onPressed, isNull);
  });

  testWidgets(
      'AddDownloadDialog adds best quality while media probe is pending',
      (tester) async {
    final probeResult = Completer<ProbeResult>();
    final client = _PendingProbeClient(probeResult);
    final controller = DlBitsController()
      ..status = ConnectionStatus.connected
      ..client = client;
    addTearDown(controller.dispose);
    await tester.pumpWidget(
      MaterialApp(
        theme: appThemeForPreset('auto', Brightness.dark),
        home: Scaffold(
          body: AddDownloadDialog(
            controller: controller,
            initialInput: 'https://www.youtube.com/watch?v=clip',
          ),
        ),
      ),
    );
    await tester.pump();

    final addButton = tester.widget<FilledButton>(find.byType(FilledButton));
    expect(addButton.onPressed, isNotNull);
    expect(find.text('Add'), findsOneWidget);

    await tester.tap(find.byType(FilledButton));
    await tester.pump();
    expect(client.addedMedia?.preset, MediaPreset.best);
    expect(client.addedMedia?.outputName, isEmpty);

    probeResult.complete(const ProbeResult(title: 'Clip'));
    await tester.pump();
  });

  test(
      'availableQualityPresets returns only fetched tiers plus best/audio/custom',
      () {
    expect(availableQualityPresets(null), isEmpty);
    final probe = ProbeResult(
      title: 'Sample',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v',
      formats: <MediaFormat>[
        MediaFormat(
            formatId: '137',
            ext: 'mp4',
            resolution: '1920x1080',
            vcodec: 'avc1',
            acodec: 'none',
            height: 1080),
        MediaFormat(
            formatId: '136',
            ext: 'mp4',
            resolution: '1280x720',
            vcodec: 'avc1',
            acodec: 'none',
            height: 720),
        MediaFormat(
            formatId: '140',
            ext: 'm4a',
            resolution: 'audio only',
            vcodec: 'none',
            acodec: 'mp4a'),
      ],
    );
    expect(
      availableQualityPresets(probe),
      <String>[
        MediaPreset.best,
        MediaPreset.p1080,
        MediaPreset.p720,
        MediaPreset.audio,
        MediaPreset.custom
      ],
    );
  });

  test(
      'resolvePresetQuality and formatQualityOptionLabel handle split, combined, audio, and custom',
      () {
    final probe = ProbeResult(
      title: 'Demo',
      ext: 'webm',
      webpageUrl: 'https://example.com/v',
      formats: <MediaFormat>[
        MediaFormat(
            formatId: '313',
            ext: 'webm',
            resolution: '3840x2160',
            vcodec: 'vp9',
            acodec: 'none',
            height: 2160,
            filesize: 4000),
        MediaFormat(
            formatId: '137',
            ext: 'mp4',
            resolution: '1920x1080',
            vcodec: 'avc1',
            acodec: 'none',
            height: 1080,
            filesize: 2000),
        MediaFormat(
            formatId: '22',
            ext: 'mp4',
            resolution: '1280x720',
            vcodec: 'avc1',
            acodec: 'mp4a',
            height: 720,
            filesize: 1200),
        MediaFormat(
            formatId: '251',
            ext: 'webm',
            resolution: 'audio only',
            vcodec: 'none',
            acodec: 'opus',
            filesize: 300),
        MediaFormat(
            formatId: '140',
            ext: 'm4a',
            resolution: 'audio only',
            vcodec: 'none',
            acodec: 'mp4a',
            filesize: 250),
      ],
    );

    final best = resolvePresetQuality(probe, preset: MediaPreset.best);
    expect(best.format, 'WEBM');
    expect(best.resolution, '2160p');
    expect(best.totalBytes, 4300);
    expect(best.label, '2160p \u00b7 WEBM');

    final p1080 = resolvePresetQuality(probe, preset: MediaPreset.p1080);
    expect(p1080.format, 'MKV');
    expect(p1080.totalBytes, 2300);
    expect(p1080.label, '1080p \u00b7 MKV');

    final p720 = resolvePresetQuality(probe, preset: MediaPreset.p720);
    expect(p720.format, 'MP4');
    expect(p720.totalBytes, 1200);

    final audio = resolvePresetQuality(probe,
        preset: MediaPreset.audio, audioFormat: 'opus');
    expect(audio.format, 'OPUS');
    expect(audio.totalBytes, 300);
    expect(audio.label, 'OPUS');

    final custom = resolvePresetQuality(probe,
        preset: MediaPreset.custom, videoFormatId: '137', audioFormatId: '140');
    expect(custom.format, 'MP4');
    expect(custom.totalBytes, 2250);
    expect(custom.label, '1080p \u00b7 MP4');

    expect(
      formatQualityOptionLabel(MediaPreset.p1080, probe,
          bestLabel: 'Best (2160p)'),
      contains('1080p \u00b7 MKV \u00b7'),
    );
    expect(
      formatQualityOptionLabel(MediaPreset.audio, probe,
          bestLabel: 'Best (2160p)', audioFormat: 'mp3'),
      contains('Audio \u00b7 MP3 \u00b7'),
    );
    expect(
      formatQualityOptionLabel(MediaPreset.custom, probe,
          bestLabel: 'Best (2160p)'),
      'Custom',
    );
  });

  test('resolvePresetQuality chooses higher bitrate and avoids partial totals',
      () {
    final probe = ProbeResult(
      title: 'Demo',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v',
      formats: <MediaFormat>[
        MediaFormat(
            formatId: '299',
            ext: 'mp4',
            resolution: '1920x1080',
            vcodec: 'avc1',
            acodec: 'none',
            height: 1080,
            filesize: 3000,
            tbr: 3500),
        MediaFormat(
            formatId: '137',
            ext: 'mp4',
            resolution: '1920x1080',
            vcodec: 'avc1',
            acodec: 'none',
            height: 1080,
            filesize: 2000,
            tbr: 2000),
        MediaFormat(
            formatId: '140',
            ext: 'm4a',
            resolution: 'audio only',
            vcodec: 'none',
            acodec: 'mp4a',
            filesize: 250,
            tbr: 128),
      ],
    );

    final resolved = resolvePresetQuality(probe, preset: MediaPreset.p1080);
    expect(resolved.format, 'MP4');
    expect(resolved.resolution, '1080p');
    expect(resolved.totalBytes, 3250);

    final unknown = ProbeResult(
      title: 'Unknown size',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v',
      formats: <MediaFormat>[
        MediaFormat(
            formatId: 'high',
            ext: 'mp4',
            resolution: '1920x1080',
            vcodec: 'avc1',
            acodec: 'none',
            height: 1080,
            tbr: 3500),
        MediaFormat(
            formatId: '140',
            ext: 'm4a',
            resolution: 'audio only',
            vcodec: 'none',
            acodec: 'mp4a',
            filesize: 250,
            tbr: 128),
      ],
    );
    expect(
        resolvePresetQuality(unknown, preset: MediaPreset.p1080).totalBytes, 0);
    expect(
      resolvePresetQuality(
        unknown,
        preset: MediaPreset.custom,
        videoFormatId: 'high',
        audioFormatId: '140',
      ).totalBytes,
      0,
    );
  });
}
