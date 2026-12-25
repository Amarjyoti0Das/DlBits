import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/core/source_classifier.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('classifyInput detects empty, batch, media, direct, magnet, and torrent', () {
    expect(classifyInput('', EngineName.auto).state, InputState.empty);
    expect(classifyInput('  # comment\n', EngineName.auto).state, InputState.invalid);

    final batch = classifyInput('https://a.example/1.iso\nhttps://a.example/2.iso', EngineName.auto);
    expect(batch.state, InputState.batch);
    expect(batch.entryCount, 2);

    final media = classifyInput('https://www.youtube.com/watch?v=abc&list=PL1', EngineName.auto);
    expect(media.state, InputState.single);
    expect(media.engine, EngineName.ytDlp);
    expect(media.isPlaylistUrl, isTrue);

    final magnet = classifyInput('magnet:?xt=urn:btih:abc', EngineName.auto);
    expect(magnet.kind, 'magnet');
    expect(magnet.engine, EngineName.aria2);
    expect(classifyInput('magnet:?xt=urn:btih:abc', EngineName.ytDlp).state, InputState.invalid);

    expect(classifyInput('https://example.com/a\tb.zip', EngineName.auto).state, InputState.invalid);
    expect(classifyInput('https://example.com/a\u0085b.zip', EngineName.auto).state, InputState.invalid);

    final remoteTorrent = classifyInput('https://example.com/linux.torrent', EngineName.auto);
    expect(remoteTorrent.isRemoteTorrent, isTrue);
    expect(remoteTorrent.kind, 'torrent');
  });

  test('suggestedFileName skips generic endpoint paths', () {
    expect(suggestedFileName('https://example.com/files/ubuntu.iso'), 'ubuntu.iso');
    expect(suggestedFileName('https://www.youtube.com/watch?v=abc'), '');
    expect(suggestedFileName('https://example.com/index.html'), '');
  });

  test('detectedSourceFromServer maps API ClassifyResult accurately', () {
    final media = detectedSourceFromServer(
      const ClassifyResult(
        valid: true,
        items: <String>['https://www.youtube.com/watch?v=abc&list=PL1'],
        sourceKind: 'media',
        engine: EngineName.ytDlp,
        suggestedName: 'Demo Video',
      ),
      'https://www.youtube.com/watch?v=abc&list=PL1',
    );
    expect(media.isMedia, isTrue);
    expect(media.kind, 'media');
    expect(media.isPlaylistUrl, isTrue);

    final torrent = detectedSourceFromServer(
      const ClassifyResult(
        valid: true,
        items: <String>['https://example.com/linux.torrent'],
        sourceKind: 'http',
        engine: EngineName.aria2,
      ),
      'https://example.com/linux.torrent',
    );
    expect(torrent.isRemoteTorrent, isTrue);
    expect(torrent.kind, 'torrent');

    final batch = detectedSourceFromServer(
      const ClassifyResult(
        valid: true,
        isBatch: true,
        items: <String>['https://a.example/1.iso', 'https://a.example/2.iso'],
      ),
      'https://a.example/1.iso\nhttps://a.example/2.iso',
    );
    expect(batch.state, InputState.batch);
    expect(batch.entryCount, 2);

    final invalid = detectedSourceFromServer(
      const ClassifyResult(valid: false, error: 'unsupported URL scheme'),
      'ftp://bad',
    );
    expect(invalid.state, InputState.invalid);
    expect(invalid.error, 'unsupported URL scheme');
  });
}
