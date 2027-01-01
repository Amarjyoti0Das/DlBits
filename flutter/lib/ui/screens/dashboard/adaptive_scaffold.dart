import 'package:flutter/material.dart';

import '../../../state/controller.dart';
import '../../../theme/theme.dart';
import 'desktop_view.dart';
import 'mobile_view.dart';

class AdaptiveScaffold extends StatelessWidget {
  const AdaptiveScaffold({super.key, required this.controller});

  final DlBitsController controller;

  @override
  Widget build(BuildContext context) {
    return LayoutBuilder(
      builder: (context, constraints) {
        if (constraints.maxWidth >= DlBitsBreakpoints.desktopScaffold) {
          return DesktopView(controller: controller);
        }
        return MobileView(controller: controller);
      },
    );
  }
}
