import 'package:dlbits/api/models_config.dart';
import 'package:dlbits/api/models_download.dart';
import 'package:dlbits/state/download_list_filter.dart';
import 'package:flutter_test/flutter_test.dart';

DownloadItem _item({
  required String id,
  required String status,
  String title = '',
  String source = '',
  String engine = EngineName.aria2,
  double progress = 0,
  int speed = 0,
  int totalBytes = 0,
  int completedBytes = 0,
}) {
  return DownloadItem(
    id: id,
    title: title,
    source: source,
    sourceKind: 'http',
    engine: engine,
    status: status,
    dir: '/downloads',
    progress: progress,
    downloadSpeed: speed,
    uploadSpeed: 0,
    totalBytes: totalBytes,
    completedBytes: completedBytes,
    etaNanos: 0,
    connections: 0,
    seeders: 0,
    peers: 0,
    playlistIndex: 0,
    playlistCount: 0,
    errorMessage: '',
    isMerging: false,
    files: const <String>[],
    subfiles: const <SubfileItem>[],
    logTail: const <String>[],
    canDeleteFiles: true,
    media: const MediaOptions(),
  );
}

void main() {
  final sample = <DownloadItem>[
    _item(
      id: 'aria2:1',
      status: JobStatus.active,
      title: 'Ubuntu ISO',
      source: 'https://example.com/ubuntu.iso',
      engine: EngineName.aria2,
      progress: 40,
      speed: 2048,
      totalBytes: 5000,
    ),
    _item(
      id: 'ytdlp:2',
      status: JobStatus.queued,
      title: 'Concert',
      source: 'https://video.example/watch?v=9',
      engine: EngineName.ytDlp,
      progress: 0,
      speed: 0,
      totalBytes: 1000,
    ),
    _item(
      id: 'aria2:3',
      status: JobStatus.paused,
      title: '',
      source: 'https://example.com/archive.tar.gz',
      engine: EngineName.aria2,
      progress: 80,
      completedBytes: 800,
    ),
    _item(
      id: 'aria2:4',
      status: JobStatus.completed,
      title: 'Done File',
      source: 'https://example.com/done.bin',
      engine: EngineName.aria2,
      progress: 100,
      totalBytes: 2000,
    ),
    _item(
      id: 'ytdlp:5',
      status: JobStatus.failed,
      title: 'Broken Stream',
      source: 'https://video.example/broken',
      engine: EngineName.ytDlp,
      progress: 15,
      totalBytes: 3000,
    ),
  ];

  test('matchesDownloadTab groups statuses into expected tabs', () {
    expect(sample.where((d) => matchesDownloadTab(0, d)).length, 5);
    expect(sample.where((d) => matchesDownloadTab(1, d)).map((d) => d.id), ['aria2:1']);
    expect(sample.where((d) => matchesDownloadTab(2, d)).map((d) => d.id), ['ytdlp:2', 'aria2:3']);
    expect(sample.where((d) => matchesDownloadTab(3, d)).map((d) => d.id), ['aria2:4']);
    expect(sample.where((d) => matchesDownloadTab(4, d)).map((d) => d.id), ['ytdlp:5']);
  });

  test('filterAndSortDownloads searches across title, URL, ID, engine, and status', () {
    expect(
      filterAndSortDownloads(
        all: sample,
        tabIndex: 0,
        query: 'ubuntu',
        sortField: DownloadSortField.added,
        sortDescending: false,
      ).map((d) => d.id),
      ['aria2:1'],
    );
    expect(
      filterAndSortDownloads(
        all: sample,
        tabIndex: 0,
        query: 'archive.tar.gz',
        sortField: DownloadSortField.added,
        sortDescending: false,
      ).map((d) => d.id),
      ['aria2:3'],
    );
    expect(
      filterAndSortDownloads(
        all: sample,
        tabIndex: 0,
        query: 'ytdlp:5',
        sortField: DownloadSortField.added,
        sortDescending: false,
      ).map((d) => d.id),
      ['ytdlp:5'],
    );
    expect(
      filterAndSortDownloads(
        all: sample,
        tabIndex: 0,
        query: 'YTDLP',
        sortField: DownloadSortField.added,
        sortDescending: false,
      ).map((d) => d.id),
      ['ytdlp:2', 'ytdlp:5'],
    );
    expect(
      filterAndSortDownloads(
        all: sample,
        tabIndex: 0,
        query: 'paused',
        sortField: DownloadSortField.added,
        sortDescending: false,
      ).map((d) => d.id),
      ['aria2:3'],
    );
  });

  test('filterAndSortDownloads sorts by added, title, progress, speed, and size', () {
    expect(
      filterAndSortDownloads(
        all: sample,
        tabIndex: 0,
        query: '',
        sortField: DownloadSortField.added,
        sortDescending: true,
      ).map((d) => d.id),
      ['ytdlp:5', 'aria2:4', 'aria2:3', 'ytdlp:2', 'aria2:1'],
    );
    expect(
      filterAndSortDownloads(
        all: sample,
        tabIndex: 0,
        query: '',
        sortField: DownloadSortField.title,
        sortDescending: false,
      ).map((d) => d.id),
      ['ytdlp:5', 'ytdlp:2', 'aria2:4', 'aria2:3', 'aria2:1'],
    );
    expect(
      filterAndSortDownloads(
        all: sample,
        tabIndex: 0,
        query: '',
        sortField: DownloadSortField.progress,
        sortDescending: true,
      ).map((d) => d.id),
      ['aria2:4', 'aria2:3', 'aria2:1', 'ytdlp:5', 'ytdlp:2'],
    );
    expect(
      filterAndSortDownloads(
        all: sample,
        tabIndex: 0,
        query: '',
        sortField: DownloadSortField.speed,
        sortDescending: true,
      ).first.id,
      'aria2:1',
    );
    expect(
      filterAndSortDownloads(
        all: sample,
        tabIndex: 0,
        query: '',
        sortField: DownloadSortField.size,
        sortDescending: true,
      ).map((d) => d.id),
      ['aria2:1', 'ytdlp:5', 'aria2:4', 'ytdlp:2', 'aria2:3'],
    );
  });
}
