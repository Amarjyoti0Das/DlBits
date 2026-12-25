part of 'controller.dart';

extension DlBitsControllerConnection on DlBitsController {
  Future<void> connectLocalManaged({
    String executable = 'dlbits',
    String? configPath,
    String? downloadDir,
    String? rpcUrl,
    String? rpcSecret,
    String? token,
  }) async {
    final generation = ++_connectGeneration;
    _cancelReconnect();
    await _events?.cancel();
    if (_disposed || generation != _connectGeneration) {
      return;
    }
    _events = null;
    _stopProcess();
    final previous = client;
    client = null;
    previous?.close();
    snapshot = null;
    health = null;
    _url = null;
    _token = token ?? '';
    _localExecutable = executable;
    _localConfigPath = configPath;
    _localDownloadDir = downloadDir;
    _localRpcUrl = rpcUrl;
    _localRpcSecret = rpcSecret;
    _permanentFailure = false;
    mode = ConnectionMode.localManaged;
    status = ConnectionStatus.connecting;
    startupPhase = StartupPhase.preparing;
    error = null;
    _notify();

    try {
      var resolvedExecutable = executable;
      var resolvedConfig = configPath;
      var resolvedDownloadDir = downloadDir;
      var interruptedIds = const <String>[];
      Map<String, String>? env;
      if (Platform.isAndroid && executable == 'dlbits') {
        final runtime = await _androidRuntime.resolvePaths(
          configPath: resolvedConfig,
          downloadDir: resolvedDownloadDir,
        );
        resolvedExecutable = runtime.executable;
        resolvedConfig = runtime.configPath;
        resolvedDownloadDir = runtime.downloadDir;
        env = runtime.env;
        interruptedIds = await _androidRuntime.loadActiveJobIds();

        final existingUrl = await _androidRuntime.loadLocalServerUrl();
        if (existingUrl != null && existingUrl.isNotEmpty) {
          final probe = _clientFactory(existingUrl, token: token ?? '');
          try {
            await probe.health().timeout(DlBitsTimings.healthProbeTimeout);
            probe.close();
            if (_disposed || generation != _connectGeneration) {
              return;
            }
            await connectRemote(
              existingUrl,
              token: token ?? '',
              mode: ConnectionMode.localManaged,
              resumeJobIds: interruptedIds,
            );
            return;
          } catch (_) {
            probe.close();
            unawaited(_androidRuntime.clearLocalServerUrl());
          }
        }

        _setStartupPhase(StartupPhase.startingEngine);
        final started = await AndroidRuntime.ensureLocalServer(
          configPath: resolvedConfig,
          downloadDir: resolvedDownloadDir,
          rpcUrl: rpcUrl,
          rpcSecret: rpcSecret,
        );
        if (_disposed || generation != _connectGeneration) {
          return;
        }
        final serviceUrl = started?['url']?.trim();
        if (serviceUrl == null || serviceUrl.isEmpty) {
          throw StateError('background download service did not return a local server URL');
        }
        await _androidRuntime.saveLocalServerUrl(serviceUrl);
        await connectRemote(
          serviceUrl,
          token: token ?? '',
          mode: ConnectionMode.localManaged,
          resumeJobIds: interruptedIds,
        );
        return;
      } else if ((Platform.isLinux || Platform.isWindows) &&
          executable == 'dlbits') {
        final binName = Platform.isWindows ? 'dlbits.exe' : 'dlbits';
        final bundled = File(
          '${File(Platform.resolvedExecutable).parent.path}${Platform.pathSeparator}bin${Platform.pathSeparator}$binName',
        );
        if (bundled.existsSync()) {
          resolvedExecutable = bundled.path;
        }
      }
      final args = <String>['serve', '--host', '127.0.0.1', '--port', '0'];
      if (resolvedConfig != null && resolvedConfig.trim().isNotEmpty) {
        args.addAll(['--config', resolvedConfig.trim()]);
      }
      if (resolvedDownloadDir != null && resolvedDownloadDir.trim().isNotEmpty) {
        args.addAll(['--dir', resolvedDownloadDir.trim()]);
      }
      if (rpcUrl != null && rpcUrl.trim().isNotEmpty) {
        args.addAll(['--rpc-url', rpcUrl.trim()]);
      }
      if (rpcSecret != null && rpcSecret.isNotEmpty) {
        args.addAll(['--rpc-secret', rpcSecret]);
      }
      _setStartupPhase(StartupPhase.startingEngine);
      final process = await Process.start(
        resolvedExecutable,
        args,
        environment: env,
      );
      if (_disposed || generation != _connectGeneration) {
        process.kill();
        return;
      }
      _process = process;
      final stderrLines = <String>[];
      _stderrSub?.cancel();
      _stderrSub = process.stderr
          .transform(utf8.decoder)
          .transform(const LineSplitter())
          .listen((entry) {
        if (stderrLines.length >= 10) {
          stderrLines.removeAt(0);
        }
        stderrLines.add(entry);
      });
      process.exitCode.then((code) {
        if (!_disposed && _process == process) {
          _process = null;
          _url = null;
          final detail = stderrLines.isNotEmpty ? ': ${stderrLines.last}' : '';
          _setDisconnected('local dlbits serve exited with code $code$detail');
          if (mode == ConnectionMode.localManaged && !_permanentFailure) {
            _scheduleReconnect();
          }
        }
      });
      final line = await process.stdout
          .transform(utf8.decoder)
          .transform(const LineSplitter())
          .firstWhere((entry) => entry.contains('serving on http://'))
          .timeout(DlBitsTimings.serveStartupTimeout);
      if (_disposed || generation != _connectGeneration) {
        process.kill();
        return;
      }
      final match = RegExp(r'http://\S+').firstMatch(line);
      if (match == null || match.group(0) == null) {
        throw StateError('unexpected serve output');
      }
      final serveUrl = match.group(0)!;
      if (Platform.isAndroid) {
        await _androidRuntime.saveLocalServerUrl(serveUrl);
      }
      await connectRemote(
        serveUrl,
        token: token ?? '',
        mode: ConnectionMode.localManaged,
        resumeJobIds: interruptedIds,
      );
    } catch (e) {
      if (_disposed || generation != _connectGeneration) {
        return;
      }
      _stopProcess();
      _setDisconnected('could not start local server: $e');
    }
  }

  Future<void> connectRemote(
    String rawUrl, {
    String token = '',
    ConnectionMode? mode,
    List<String> resumeJobIds = const <String>[],
  }) async {
    final trimmed = rawUrl.trim();
    if (trimmed.isEmpty) {
      _setDisconnected('server URL cannot be empty');
      return;
    }
    final generation = ++_connectGeneration;
    final nextMode = mode ?? ConnectionMode.remote;
    _cancelReconnect();
    await _events?.cancel();
    if (_disposed || generation != _connectGeneration) {
      return;
    }
    _events = null;
    if (nextMode == ConnectionMode.remote) {
      _stopProcess();
    }
    final previous = client;
    client = null;
    previous?.close();
    this.mode = nextMode;
    _url = trimmed;
    _token = token;
    _permanentFailure = false;
    status = ConnectionStatus.connecting;
    if (nextMode == ConnectionMode.remote) {
      startupPhase = StartupPhase.connecting;
    }
    error = null;
    _notify();

    final next = _clientFactory(trimmed, token: token);
    client = next;
    try {
      _setStartupPhase(StartupPhase.syncing);
      final healthResult = await next.health();
      final snapshotResult = await next.snapshot();
      if (_disposed || generation != _connectGeneration) {
        next.close();
        return;
      }
      health = healthResult;
      snapshot = snapshotResult;
      status = ConnectionStatus.connected;
      _reconnectAttempts = 0;
      unawaited(_syncRemoteThemes(next, generation));
      if (resumeJobIds.isNotEmpty) {
        _resumingInterrupted = true;
        try {
          await _resumeInterruptedAndroidDownloads(resumeJobIds, generation);
        } finally {
          _resumingInterrupted = false;
        }
        if (_disposed || generation != _connectGeneration || client != next) {
          return;
        }
      }
      _notify();
      _subscribe(next, generation);
    } catch (e) {
      if (_disposed || generation != _connectGeneration) {
        next.close();
        return;
      }
      if (client == next) {
        client = null;
      }
      next.close();
      final permanent = e is ApiException && (e.statusCode == 401 || e.statusCode == 404);
      _permanentFailure = permanent;
      final message = (!permanent && nextMode == ConnectionMode.remote)
          ? 'Connection failed: remote server unavailable'
          : 'connect failed: $e';
      _setDisconnected(message);
      if (!permanent) {
        _scheduleReconnect();
      }
    }
  }

  bool get _needsLocalProcessRestart =>
      mode == ConnectionMode.localManaged && !Platform.isAndroid && _process == null;

  Future<void> reconnect() async {
    _cancelReconnect();
    if (_needsLocalProcessRestart) {
      await connectLocalManaged(
        executable: _localExecutable,
        configPath: _localConfigPath,
        downloadDir: _localDownloadDir,
        rpcUrl: _localRpcUrl,
        rpcSecret: _localRpcSecret,
        token: _token,
      );
      return;
    }
    final known = _url;
    if (known != null && known.isNotEmpty) {
      await connectRemote(known, token: _token ?? '', mode: mode);
      return;
    }
    await autoConnect();
  }

  Future<void> ensureConnected() async {
    if (_disposed || status == ConnectionStatus.connecting) {
      return;
    }
    if (_needsLocalProcessRestart) {
      await reconnect();
      return;
    }
    if (status == ConnectionStatus.disconnected && !_permanentFailure) {
      await reconnect();
      return;
    }
    final active = client;
    if (status == ConnectionStatus.connected && active != null) {
      try {
        await active.health();
      } catch (_) {
        if (!_disposed && client == active) {
          await reconnect();
        }
      }
    }
  }
}
