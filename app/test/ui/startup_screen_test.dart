import 'package:dlbits/state/controller.dart';
import 'package:dlbits/ui/screens/connect/startup_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _wrapStartup({
  required DlBitsController controller,
  VoidCallback? onOpenSettings,
  VoidCallback? onRetry,
}) {
  return MaterialApp(
    home: MediaQuery(
      data: const MediaQueryData(disableAnimations: true),
      child: StartupScreen(
        controller: controller,
        onOpenSettings: onOpenSettings,
        onRetry: onRetry,
      ),
    ),
  );
}

void main() {
  testWidgets('renders minimal startup screen without extra texts', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);

    await tester.pumpWidget(_wrapStartup(
      controller: controller,
      onOpenSettings: () {},
    ));
    expect(find.text('DlBits'), findsOneWidget);
    expect(find.byType(LinearProgressIndicator), findsOneWidget);
    expect(find.text('Ready to grab your files'), findsNothing);
    expect(find.text('Warming things up…'), findsNothing);
    expect(find.text('Starting engine…'), findsNothing);
    expect(find.text('Connecting to server…'), findsNothing);
    expect(find.text('Almost ready…'), findsNothing);
    expect(find.byTooltip('Settings'), findsNothing);
  });

  testWidgets('shows slow-start helper note and actions after delay', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    var retried = 0;
    var openedSettings = 0;

    await tester.pumpWidget(_wrapStartup(
      controller: controller,
      onRetry: () => retried++,
      onOpenSettings: () => openedSettings++,
    ));

    expect(find.text('Taking longer than usual'), findsNothing);
    expect(find.text('Retry'), findsNothing);
    expect(find.text('Settings'), findsNothing);

    await tester.pump(StartupScreen.slowStartDelay);
    await tester.pump();

    expect(find.text('Taking longer than usual'), findsOneWidget);
    expect(find.text('Retry'), findsOneWidget);
    expect(find.text('Settings'), findsOneWidget);

    await tester.tap(find.text('Retry'));
    await tester.pump();
    expect(retried, 1);
    expect(find.text('Taking longer than usual'), findsNothing);

    await tester.pump(StartupScreen.slowStartDelay);
    await tester.pump();
    await tester.tap(find.text('Settings'));
    expect(openedSettings, 1);
  });
}
