import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/controller.dart';
import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/ui/dialogs/add_download/add_download_form_state.dart';
import 'package:dlbits/ui/dialogs/add_download/add_download_dialog.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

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

  test('parseContentDispositionFileName handles RFC 5987 and quoted filenames', () {
    expect(
      parseContentDispositionFileName("attachment; filename*=UTF-8''my%20file.zip"),
      'my file.zip',
    );
    expect(
      parseContentDispositionFileName('attachment; filename="archive.tar.gz"'),
      'archive.tar.gz',
    );
    expect(parseContentDispositionFileName(null), '');
  });

  test('resolveCustomFormatId and estimatedProbeSize combine selected formats', () {
    expect(resolveCustomFormatId('137', '140'), '137+140');
    expect(resolveCustomFormatId('22', ''), '22');
    expect(resolveCustomFormatId('', '140'), '140');

    final probe = ProbeResult(
      title: 'Sample',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v',
      formats: <MediaFormat>[
        MediaFormat(formatId: '137', ext: 'mp4', resolution: '1920x1080', vcodec: 'avc1', acodec: 'none', filesize: 1000, height: 1080),
        MediaFormat(formatId: '140', ext: 'm4a', resolution: 'audio only', vcodec: 'none', acodec: 'mp4a', filesize: 250),
        MediaFormat(formatId: '22', ext: 'mp4', resolution: '1280x720', vcodec: 'avc1', acodec: 'mp4a', filesize: 900, height: 720),
      ],
    );
    expect(
      estimatedProbeSize(probe, preset: MediaPreset.custom, videoFormatId: '137', audioFormatId: '140'),
      1250,
    );
    expect(
      estimatedProbeSize(probe, preset: MediaPreset.best, videoFormatId: '', audioFormatId: ''),
      1000,
    );
  });

  test('bestPresetResolution picks highest video up to 2160p with fallback', () {
    expect(bestPresetResolution(null), '');
    final audioOnly = ProbeResult(
      title: 'Audio',
      ext: 'm4a',
      webpageUrl: 'https://example.com/a',
      formats: <MediaFormat>[
        MediaFormat(formatId: '140', ext: 'm4a', resolution: 'audio only', vcodec: 'none', acodec: 'mp4a'),
      ],
    );
    expect(bestPresetResolution(audioOnly), '');

    final with4kAnd8k = ProbeResult(
      title: '8K Video',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v',
      formats: <MediaFormat>[
        MediaFormat(formatId: '402', ext: 'mp4', resolution: '7680x4320', vcodec: 'av01', acodec: 'none', height: 4320),
        MediaFormat(formatId: '313', ext: 'webm', resolution: '3840x2160', vcodec: 'vp9', acodec: 'none', height: 2160),
        MediaFormat(formatId: '137', ext: 'mp4', resolution: '1920x1080', vcodec: 'avc1', acodec: 'none', height: 1080),
      ],
    );
    expect(bestPresetResolution(with4kAnd8k), '2160p');

    final only8k = ProbeResult(
      title: '8K Only',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v8k',
      formats: <MediaFormat>[
        MediaFormat(formatId: '402', ext: 'mp4', resolution: '7680x4320', vcodec: 'av01', acodec: 'none', height: 4320),
      ],
    );
    expect(bestPresetResolution(only8k), '4320p');
  });

  testWidgets('AddDownloadDialog shows batch submit count and blocks invalid source', (tester) async {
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

  test('availableQualityPresets returns only fetched tiers plus best/audio/custom', () {
    expect(availableQualityPresets(null), isEmpty);
    final probe = ProbeResult(
      title: 'Sample',
      ext: 'mp4',
      webpageUrl: 'https://example.com/v',
      formats: <MediaFormat>[
        MediaFormat(formatId: '137', ext: 'mp4', resolution: '1920x1080', vcodec: 'avc1', acodec: 'none', height: 1080),
        MediaFormat(formatId: '136', ext: 'mp4', resolution: '1280x720', vcodec: 'avc1', acodec: 'none', height: 720),
        MediaFormat(formatId: '140', ext: 'm4a', resolution: 'audio only', vcodec: 'none', acodec: 'mp4a'),
      ],
    );
    expect(
      availableQualityPresets(probe),
      <String>[MediaPreset.best, MediaPreset.p1080, MediaPreset.p720, MediaPreset.audio, MediaPreset.custom],
    );
  });
}
