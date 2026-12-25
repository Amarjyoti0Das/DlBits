part of 'controller.dart';

extension DlBitsControllerActions on DlBitsController {
  Future<ProbeResult?> probeMedia(String url) async {
    final current = client;
    if (current == null || status != ConnectionStatus.connected) {
      return null;
    }
    return current.probe(url);
  }

  Future<({String fileName, int size})?> probeDirect(String url) async {
    final current = client;
    if (current == null || status != ConnectionStatus.connected) {
      return null;
    }
    return current.probeDirect(url);
  }

  Future<AddResult?> add(
    String input, {
    String? dir,
    String engine = AppDefaults.engine,
    MediaOptions? media,
  }) {
    return run((client) => client.add(input, dir: dir, engine: engine, media: media));
  }

  Future<ProbeResult?> probe(String url) {
    return run((client) => client.probe(url));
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

  Future<int?> clear(String scope) => run((client) => client.clear(scope));

  Future<int?> retryAll() => run((client) => client.retryAll());

  Future<AppConfig?> updateConfig(AppConfig config) =>
      run((client) => client.updateConfig(config));
}
