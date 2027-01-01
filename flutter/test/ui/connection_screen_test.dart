import 'package:dlbits/state/controller.dart';
import 'package:dlbits/ui/screens/connect/connection_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  testWidgets('ConnectionScreen renders local daemon unavailable state', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    controller.mode = ConnectionMode.localManaged;
    controller.error = 'failed to launch daemon';

    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: ConnectionScreen(controller: controller),
      ),
    ));

    expect(find.text('DlBits daemon unavailable'), findsOneWidget);
    expect(find.text('failed to launch daemon'), findsOneWidget);
  });

  testWidgets('ConnectionScreen renders remote connection failed state', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    controller.mode = ConnectionMode.remote;
    controller.error = 'timeout';

    await tester.pumpWidget(MaterialApp(
      home: Scaffold(
        body: ConnectionScreen(controller: controller),
      ),
    ));

    expect(find.text('Connection failed'), findsOneWidget);
    expect(find.text('timeout'), findsOneWidget);
  });
}
