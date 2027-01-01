part of 'controller.dart';

extension DlBitsControllerActions on DlBitsController {
  DlBitsClient? _connectedClient() {
    final current = client;
    if (current == null || status != ConnectionStatus.connected) {
      return null;
    }
    return current;
  }

  Future<ProbeResult?> probeMedia(String url) async {
    return _connectedClient()?.probe(url);
  }

  Future<({String fileName, int size})?> probeDirect(String url) async {
    return _connectedClient()?.probeDirect(url);
  }

  Future<AddResult?> add(
    String input, {
    String? dir,
    String engine = AppDefaults.engine,
    MediaOptions? media,
    String? title,
    int? totalBytes,
    String? format,
  }) {
    return run(
      (client) => client.add(
        input,
        dir: dir,
        engine: engine,
        media: media,
        title: title,
        totalBytes: totalBytes,
        format: format,
      ),
    );
  }

  Future<bool> pause(String id) {
    _pendingResumeIds.remove(id);
    return perform((client) => client.pause(id));
  }

  Future<bool> resume(String id) {
    _pendingResumeIds.remove(id);
    return perform((client) => client.resume(id));
  }

  Future<bool> cancel(String id) {
    _pendingResumeIds.remove(id);
    return perform((client) => client.cancel(id));
  }

  Future<bool> retry(String id) {
    _pendingResumeIds.remove(id);
    return perform((client) => client.retry(id));
  }

  Future<bool> delete(String id, {bool deleteFiles = false}) {
    _pendingResumeIds.remove(id);
    return perform((client) => client.delete(id, deleteFiles: deleteFiles));
  }

  Future<bool> setPriority(String id, int delta) =>
      perform((client) => client.setPriority(id, delta));

  Future<bool> refreshHealth() =>
      perform((client) => client.refreshHealth());

  Future<int?> clear(String scope) => run((client) => client.clear(scope));

  Future<int?> retryAll() => run((client) => client.retryAll());

  Future<AppConfig?> updateConfig(AppConfig config) =>
      run((client) => client.updateConfig(config));

  Future<int> pauseSelected() async {
    final ids = _selectedIds.toList(growable: false);
    if (ids.isEmpty) {
      return 0;
    }
    var count = 0;
    for (final id in ids) {
      if (await pause(id)) {
        count++;
      }
    }
    clearSelection();
    return count;
  }

  Future<int> resumeSelected() async {
    final ids = _selectedIds.toList(growable: false);
    if (ids.isEmpty) {
      return 0;
    }
    var count = 0;
    for (final id in ids) {
      if (await resume(id)) {
        count++;
      }
    }
    clearSelection();
    return count;
  }

  Future<int> deleteSelected({bool deleteFiles = false}) async {
    final ids = _selectedIds.toList(growable: false);
    if (ids.isEmpty) {
      return 0;
    }
    var count = 0;
    for (final id in ids) {
      if (await delete(id, deleteFiles: deleteFiles)) {
        count++;
      }
    }
    clearSelection();
    return count;
  }
}
