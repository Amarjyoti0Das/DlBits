import '../api/models_download.dart';

enum DownloadSortField {
  added,
  title,
  progress,
  speed,
  size;

  String get label => switch (this) {
        DownloadSortField.added => 'Added',
        DownloadSortField.title => 'Title',
        DownloadSortField.progress => 'Progress',
        DownloadSortField.speed => 'Speed',
        DownloadSortField.size => 'Size',
      };
}

bool matchesDownloadTab(int index, DownloadItem item) {
  return switch (index) {
    0 => true,
    1 => item.isActive,
    2 => item.isQueued || item.isPaused,
    3 => item.isCompleted,
    _ => item.isFailed,
  };
}

List<DownloadItem> filterAndSortDownloads({
  required List<DownloadItem> all,
  required int tabIndex,
  required String query,
  required DownloadSortField sortField,
  required bool sortDescending,
  String? engineFilter,
}) {
  final q = query.trim().toLowerCase();
  final ef = (engineFilter ?? '').trim().toLowerCase();
  final items = all.where((item) {
    final matchesEngine = ef.isEmpty || item.engine.toLowerCase() == ef;
    final matchesQuery = q.isEmpty ||
        item.title.toLowerCase().contains(q) ||
        item.source.toLowerCase().contains(q) ||
        item.id.toLowerCase().contains(q) ||
        item.engine.toLowerCase().contains(q) ||
        item.status.toLowerCase().contains(q);
    return matchesEngine && matchesDownloadTab(tabIndex, item) && matchesQuery;
  }).toList();
  if (sortField == DownloadSortField.added) {
    if (sortDescending) {
      final reversed = items.reversed.toList();
      items
        ..clear()
        ..addAll(reversed);
    }
    return items;
  }
  items.sort((a, b) {
    final cmp = switch (sortField) {
      DownloadSortField.added => 0,
      DownloadSortField.title => (a.title.isEmpty ? a.source : a.title)
          .toLowerCase()
          .compareTo((b.title.isEmpty ? b.source : b.title).toLowerCase()),
      DownloadSortField.progress => a.progress.compareTo(b.progress),
      DownloadSortField.speed => a.downloadSpeed.compareTo(b.downloadSpeed),
      DownloadSortField.size =>
        (a.totalBytes > a.completedBytes ? a.totalBytes : a.completedBytes)
            .compareTo(
          b.totalBytes > b.completedBytes ? b.totalBytes : b.completedBytes,
        ),
    };
    if (cmp != 0) {
      return sortDescending ? -cmp : cmp;
    }
    return sortDescending ? b.id.compareTo(a.id) : a.id.compareTo(b.id);
  });
  return items;
}
