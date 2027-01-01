part of 'desktop_view.dart';

extension _DesktopToolbar on _DesktopViewState {
  void _toggleSelectedPause(DlBitsController controller) {
    if (controller.selectedIds.isNotEmpty) {
      final items = controller.visibleDownloads();
      final shouldPause = items.any(
        (d) =>
            controller.selectedIds.contains(d.id) &&
            (d.isActive || d.isQueued),
      );
      if (shouldPause) {
        controller.pauseSelected();
      } else {
        controller.resumeSelected();
      }
      return;
    }
    final selected = controller.selectedDownload();
    if (selected == null) {
      return;
    }
    if (selected.isActive || selected.isQueued) {
      controller.pause(selected.id);
    } else if (selected.isPaused) {
      controller.resume(selected.id);
    }
  }

  void _toggleSelectedRow(DlBitsController controller) {
    final selected = controller.selectedDownload();
    if (selected != null) {
      controller.toggleSelect(selected.id);
    }
  }

  void _cancelSelected(DlBitsController controller) {
    final selected = controller.selectedDownload();
    if (selected != null &&
        (selected.isActive || selected.isQueued || selected.isPaused)) {
      controller.cancel(selected.id);
    }
  }

  void _retrySelected(DlBitsController controller) {
    final selected = controller.selectedDownload();
    if (selected != null && selected.isFailed) {
      controller.retry(selected.id);
    }
  }

  void _retryAllFailed(DlBitsController controller) {
    final stats = controller.snapshot?.stats ?? const GlobalStats();
    if (stats.failedCount > 0) {
      controller.retryAll();
    }
  }

  void _clearFinished(BuildContext context, DlBitsController controller) {
    final stats = controller.snapshot?.stats ?? const GlobalStats();
    if (stats.completedCount + stats.failedCount > 0) {
      confirmClearDownloads(context, controller);
    }
  }

  void _cycleEngineFilter(DlBitsController controller) {
    final next = switch (controller.engineFilter) {
      null => 'aria2c',
      'aria2c' => 'yt-dlp',
      _ => null,
    };
    controller.setEngineFilter(next);
  }

  void _cycleSortField(DlBitsController controller) {
    final fields = DownloadSortField.values;
    final idx = fields.indexOf(controller.sortField);
    controller.setSortField(fields[(idx + 1) % fields.length]);
  }

  void _cycleTheme(DlBitsController controller) {
    final idx = themePresets.indexOf(controller.effectiveTheme);
    controller.setPreviewTheme(themePresets[(idx + 1) % themePresets.length]);
  }

  void _jumpToEdge(List<DownloadItem> items, {required bool end}) {
    if (items.isEmpty) {
      return;
    }
    widget.controller.select(end ? items.last.id : items.first.id);
  }

  void _deleteSelected(BuildContext context, DlBitsController controller) {
    if (controller.selectedIds.isNotEmpty) {
      controller.deleteSelected();
      return;
    }
    final selected = controller.selectedDownload();
    if (selected != null) {
      confirmDeleteDownload(context, controller, selected);
    }
  }

  void _selectTab(DlBitsController controller, int index) {
    if (_showSettings) {
      _applyState(() => _showSettings = false);
    }
    controller.setTab(index);
  }

  void _pasteToAdd(BuildContext context, DlBitsController controller) {
    Clipboard.getData('text/plain').then((data) {
      final text = data?.text?.trim() ?? '';
      if (text.isNotEmpty && context.mounted) {
        openAddDialog(context, controller, initialInput: text);
      }
    });
  }

  bool _isTypingInField() {
    final focus = FocusManager.instance.primaryFocus;
    final ctx = focus?.context;
    if (ctx == null) {
      return false;
    }
    if (ctx.widget is EditableText) {
      return true;
    }
    return ctx.findAncestorWidgetOfExactType<EditableText>() != null;
  }

  void _bindCtrlAndMeta(
    Map<ShortcutActivator, VoidCallback> bindings,
    LogicalKeyboardKey key,
    VoidCallback action, {
    bool shift = false,
  }) {
    bindings[SingleActivator(key, control: true, shift: shift)] = action;
    bindings[SingleActivator(key, meta: true, shift: shift)] = action;
  }

  void _movePriority(DlBitsController controller, int delta) {
    final selected = controller.selectedDownload();
    if (selected != null) {
      controller.setPriority(selected.id, delta);
    }
  }

  Widget _wrapShortcuts(
    BuildContext context,
    DlBitsController controller,
    Widget child,
  ) {
    final bindings = <ShortcutActivator, VoidCallback>{};
    _bindCtrlAndMeta(bindings, LogicalKeyboardKey.keyK, () {
      _openPalette(context, controller);
    });
    _bindCtrlAndMeta(bindings, LogicalKeyboardKey.keyF, () {
      _focusSearch();
    });
    _bindCtrlAndMeta(bindings, LogicalKeyboardKey.keyN, () {
      openAddDialog(context, controller);
    });
    _bindCtrlAndMeta(bindings, LogicalKeyboardKey.keyB, () {
      _toggleRail(context);
    });
    _bindCtrlAndMeta(bindings, LogicalKeyboardKey.comma, () {
      _applyState(() => _showSettings = !_showSettings);
    });
    _bindCtrlAndMeta(bindings, LogicalKeyboardKey.keyA, () {
      if (!_isTypingInField() && !_showSettings) {
        controller.selectAllVisible();
      }
    });
    _bindCtrlAndMeta(bindings, LogicalKeyboardKey.keyI, () {
      if (!_showSettings) {
        _applyState(() => _showInspector = !_showInspector);
      }
    });
    _bindCtrlAndMeta(bindings, LogicalKeyboardKey.keyR, () {
      controller.reconnect();
    });
    _bindCtrlAndMeta(
      bindings,
      LogicalKeyboardKey.keyR,
      () {
        if (!_showSettings) {
          _retryAllFailed(controller);
        }
      },
      shift: true,
    );
    _bindCtrlAndMeta(
      bindings,
      LogicalKeyboardKey.keyD,
      () {
        if (!_showSettings) {
          _clearFinished(context, controller);
        }
      },
      shift: true,
    );
    _bindCtrlAndMeta(bindings, LogicalKeyboardKey.keyV, () {
      if (!_isTypingInField()) {
        _pasteToAdd(context, controller);
      }
    });
    return CallbackShortcuts(
      bindings: <ShortcutActivator, VoidCallback>{
        ...bindings,
        const SingleActivator(LogicalKeyboardKey.bracketLeft): () {
          if (!_isTypingInField()) {
            _toggleRail(context);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyI): () {
          if (!_isTypingInField() && !_showSettings) {
            _applyState(() => _showInspector = !_showInspector);
          }
        },
        const SingleActivator(LogicalKeyboardKey.slash): () {
          if (!_isTypingInField()) {
            _focusSearch();
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyV, shift: true): () {
          if (!_isTypingInField() && !_showSettings) {
            _applyState(() => _denseMode = !_denseMode);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyN): () {
          if (!_isTypingInField() && !_showSettings) {
            openAddDialog(context, controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyF): () {
          if (!_isTypingInField() && !_showSettings) {
            _cycleEngineFilter(controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyO): () {
          if (!_isTypingInField() && !_showSettings) {
            _cycleSortField(controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyO, shift: true): () {
          if (!_isTypingInField() && !_showSettings) {
            controller.toggleSortDirection();
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyT): () {
          if (!_isTypingInField()) {
            _cycleTheme(controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.comma): () {
          if (!_isTypingInField()) {
            _applyState(() => _showSettings = !_showSettings);
          }
        },
        const SingleActivator(LogicalKeyboardKey.digit1): () {
          if (!_isTypingInField()) {
            _selectTab(controller, 0);
          }
        },
        const SingleActivator(LogicalKeyboardKey.digit2): () {
          if (!_isTypingInField()) {
            _selectTab(controller, 1);
          }
        },
        const SingleActivator(LogicalKeyboardKey.digit3): () {
          if (!_isTypingInField()) {
            _selectTab(controller, 2);
          }
        },
        const SingleActivator(LogicalKeyboardKey.digit4): () {
          if (!_isTypingInField()) {
            _selectTab(controller, 3);
          }
        },
        const SingleActivator(LogicalKeyboardKey.digit5): () {
          if (!_isTypingInField()) {
            _selectTab(controller, 4);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyH): () {
          if (!_isTypingInField()) {
            _selectTab(controller, (controller.tabIndex + 4) % 5);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyL): () {
          if (!_isTypingInField()) {
            _selectTab(controller, (controller.tabIndex + 1) % 5);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyP): () {
          if (!_isTypingInField() && !_showSettings) {
            _toggleSelectedPause(controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyC): () {
          if (!_isTypingInField() && !_showSettings) {
            _cancelSelected(controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyR): () {
          if (!_isTypingInField() && !_showSettings) {
            _retrySelected(controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyR, shift: true): () {
          if (!_isTypingInField() && !_showSettings) {
            _retryAllFailed(controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyD): () {
          if (!_isTypingInField() && !_showSettings) {
            _deleteSelected(context, controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyD, shift: true): () {
          if (!_isTypingInField() && !_showSettings) {
            _clearFinished(context, controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.delete): () {
          if (!_isTypingInField() && !_showSettings) {
            _deleteSelected(context, controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.backspace): () {
          if (!_isTypingInField() && !_showSettings) {
            _deleteSelected(context, controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyJ): () {
          if (!_isTypingInField() && !_showSettings) {
            _moveSelection(controller.visibleDownloads(), 1);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyK): () {
          if (!_isTypingInField() && !_showSettings) {
            _moveSelection(controller.visibleDownloads(), -1);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyK, shift: true): () {
          if (!_isTypingInField() && !_showSettings) {
            _movePriority(controller, -1);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyJ, shift: true): () {
          if (!_isTypingInField() && !_showSettings) {
            _movePriority(controller, 1);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyG): () {
          if (!_isTypingInField() && !_showSettings) {
            _jumpToEdge(controller.visibleDownloads(), end: false);
          }
        },
        const SingleActivator(LogicalKeyboardKey.keyG, shift: true): () {
          if (!_isTypingInField() && !_showSettings) {
            _jumpToEdge(controller.visibleDownloads(), end: true);
          }
        },
        const SingleActivator(LogicalKeyboardKey.home): () {
          if (!_isTypingInField() && !_showSettings) {
            _jumpToEdge(controller.visibleDownloads(), end: false);
          }
        },
        const SingleActivator(LogicalKeyboardKey.end): () {
          if (!_isTypingInField() && !_showSettings) {
            _jumpToEdge(controller.visibleDownloads(), end: true);
          }
        },
        const SingleActivator(LogicalKeyboardKey.space): () {
          if (!_isTypingInField() && !_showSettings) {
            _toggleSelectedRow(controller);
          }
        },
        const SingleActivator(LogicalKeyboardKey.escape): _handleEscape,
        const SingleActivator(LogicalKeyboardKey.slash, shift: true): () {
          if (!_isTypingInField()) {
            showShortcutCheatsheetDialog(context);
          }
        },
      },
      child: Focus(
        autofocus: true,
        child: child,
      ),
    );
  }
}
