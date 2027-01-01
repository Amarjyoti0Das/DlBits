import 'package:flutter/material.dart';

import '../../../state/controller.dart';
import 'connection_gate.dart';

class ConnectionGateBuilder extends StatefulWidget {
  const ConnectionGateBuilder({
    super.key,
    required this.controller,
    required this.builder,
    this.suppressGate = false,
  });

  final DlBitsController controller;
  final bool suppressGate;
  final Widget Function(BuildContext context) builder;

  @override
  State<ConnectionGateBuilder> createState() => _ConnectionGateBuilderState();
}

class _ConnectionGateBuilderState extends State<ConnectionGateBuilder> {
  late final ValueNotifier<bool> _showGate;

  @override
  void initState() {
    super.initState();
    _showGate = ValueNotifier<bool>(ConnectionGate.shouldShow(widget.controller));
    widget.controller.addListener(_syncGate);
  }

  @override
  void didUpdateWidget(covariant ConnectionGateBuilder oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.controller != widget.controller) {
      oldWidget.controller.removeListener(_syncGate);
      widget.controller.addListener(_syncGate);
      _syncGate();
    }
  }

  @override
  void dispose() {
    widget.controller.removeListener(_syncGate);
    _showGate.dispose();
    super.dispose();
  }

  void _syncGate() {
    _showGate.value = ConnectionGate.shouldShow(widget.controller);
  }

  @override
  Widget build(BuildContext context) {
    return ValueListenableBuilder<bool>(
      valueListenable: _showGate,
      builder: (context, showGate, _) {
        if (!widget.suppressGate && showGate) {
          return ListenableBuilder(
            listenable: widget.controller,
            builder: (context, _) => ConnectionGate(controller: widget.controller),
          );
        }
        return widget.builder(context);
      },
    );
  }
}
