part of 'controller.dart';

extension DlBitsControllerConnection on DlBitsController {
  Future<void> connectLocalManaged({
    String executable = DlBitsAppIdentity.binaryName,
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
    _notify(syncService: true);

    try {
      var resolvedExecutable = executable;
      var resolvedConfig = configPath;
      var resolvedDownloadDir = downloadDir;
      var interruptedIds = const <String>[];
      Map<String, String>? env;
      if (Platform.isAndroid && executable == DlBitsAppIdentity.binaryName) {
        final runtime = await _androidRuntime.resolvePaths(
          configPath: resolvedConfig,
          downloadDir: resolvedDownloadDir,
        );
        resolvedExecutable = runtime.executable;
        resolvedConfig = runtime.configPath;
        resolvedDownloadDir = runtime.downloadDir;
        env = runtime.env;
        interruptedIds = await _androidRuntime.loadActiveJobIds();

        final existing = await _androidRuntime.loadDaemonState();
        if (existing != null) {
          final existingToken = (token != null && token.isNotEmpty) ? token : existing.token;
          final probe = _clientFactory(existing.url, token: existingToken);
          try {
            await probe.health().timeout(DlBitsTimings.healthProbeTimeout);
            probe.close();
            if (_disposed || generation != _connectGeneration) {
              return;
            }
            await connectRemote(
              existing.url,
              token: existingToken,
              mode: ConnectionMode.localManaged,
              resumeJobIds: interruptedIds,
            );
            return;
          } catch (_) {
            probe.close();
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
        final serviceToken = started?['token']?.trim() ?? '';
        if (serviceUrl == null || serviceUrl.isEmpty) {
          throw StateError('background download service did not return a local server URL');
        }
        final effectiveToken = (token != null && token.isNotEmpty) ? token : serviceToken;
        await connectRemote(
          serviceUrl,
          token: effectiveToken,
          mode: ConnectionMode.localManaged,
          resumeJobIds: interruptedIds,
        );
        return;
      } else if ((Platform.isLinux || Platform.isWindows || Platform.isMacOS) &&
          executable == DlBitsAppIdentity.binaryName) {
        final binName = Platform.isWindows
            ? '${DlBitsAppIdentity.binaryName}.exe'
            : DlBitsAppIdentity.binaryName;
        final bundled = File(
          '${File(Platform.resolvedExecutable).parent.path}${Platform.pathSeparator}bin${Platform.pathSeparator}$binName',
        );
        if (bundled.existsSync()) {
          resolvedExecutable = bundled.path;
        }
      }
      final args = <String>['daemon', 'ensure'];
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
      final result = await Process.run(
        resolvedExecutable,
        args,
        environment: env,
      ).timeout(DlBitsTimings.serveStartupTimeout);
      if (_disposed || generation != _connectGeneration) {
        return;
      }
      if (result.exitCode != 0) {
        final stderrText = '${result.stderr}'.trim();
        throw StateError(
          stderrText.isNotEmpty
              ? stderrText
              : '${DlBitsAppIdentity.binaryName} daemon ensure exited with code ${result.exitCode}',
        );
      }
      final decoded = jsonDecode('${result.stdout}'.trim());
      if (decoded is! Map) {
        throw StateError('unexpected daemon ensure output');
      }
      final serveUrl = (decoded['url'] as String?)?.trim() ?? '';
      final serveToken = (decoded['token'] as String?)?.trim() ?? '';
      if (serveUrl.isEmpty) {
        throw StateError('daemon ensure did not return a URL');
      }
      final effectiveToken = (token != null && token.isNotEmpty) ? token : serveToken;
      await connectRemote(
        serveUrl,
        token: effectiveToken,
        mode: ConnectionMode.localManaged,
        resumeJobIds: interruptedIds,
      );
    } catch (e) {
      if (_disposed || generation != _connectGeneration) {
        return;
      }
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
    _cancelNotifyTimers();
    await _events?.cancel();
    if (_disposed || generation != _connectGeneration) {
      return;
    }
    _events = null;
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
    _notify(syncService: true);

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
      if (Platform.isAndroid && !_ytDlpStartupChecked) {
        unawaited(checkYtDlpUpdate());
      }
      if (resumeJobIds.isNotEmpty) {
        _resumingInterrupted = true;
        try {
          await _resumeInterruptedAndroidDownloads(resumeJobIds, generation);
        } finally {
          if (generation == _connectGeneration) {
            _resumingInterrupted = false;
          }
        }
        if (_disposed || generation != _connectGeneration || client != next) {
          return;
        }
      }
      _notify(syncTheme: true, syncService: true);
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

  Future<void> reconnect() async {
    _cancelReconnect();
    if (mode == ConnectionMode.localManaged) {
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
    if (status == ConnectionStatus.disconnected && !_permanentFailure) {
      await reconnect();
      return;
    }
    final active = client;
    if (status == ConnectionStatus.connected && active != null) {
      try {
        await active.health().timeout(DlBitsTimings.healthProbeTimeout);
      } catch (_) {
        if (!_disposed && client == active) {
          await reconnect();
        }
      }
    }
  }
}
