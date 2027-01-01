import 'package:flutter/material.dart';

import '../../../core/protocol.dart';
import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import '../../screens/connect/connection_screen.dart';
import '../../screens/connect/startup_screen.dart';
import '../../screens/settings/settings_screen.dart';

class ConnectionGate extends StatelessWidget {
  const ConnectionGate({
    super.key,
    required this.controller,
  });

  final DlBitsController controller;

  static bool shouldShow(DlBitsController controller) {
    return controller.status != ConnectionStatus.connected && controller.snapshot == null;
  }

  @override
  Widget build(BuildContext context) {
    if (controller.status == ConnectionStatus.connecting) {
      return StartupScreen(
        controller: controller,
        onOpenSettings: () => openSettingsScreen(context, controller),
      );
    }
    return Scaffold(
      appBar: AppBar(
        title: const Text(DlBitsAppIdentity.appName),
        actions: [
          IconButton(
            tooltip: 'Settings',
            icon: const Icon(
              Icons.settings_outlined,
              size: DlBitsIconSizes.xl,
            ),
            onPressed: () => openSettingsScreen(context, controller),
          ),
          const SizedBox(width: DlBitsSpacing.xs),
        ],
      ),
      body: ConnectionScreen(controller: controller),
    );
  }
}
