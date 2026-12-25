import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/ui/widgets/common/motion.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  testWidgets('DlBitsMotion.resolve respects disableAnimations', (tester) async {
    Duration? normalResolved;
    Duration? reducedResolved;

    await tester.pumpWidget(
      MediaQuery(
        data: const MediaQueryData(disableAnimations: false),
        child: Builder(
          builder: (context) {
            normalResolved = DlBitsMotion.resolve(context, DlBitsMotion.normal);
            return const SizedBox.shrink();
          },
        ),
      ),
    );
    expect(normalResolved, Durations.short4);

    await tester.pumpWidget(
      MediaQuery(
        data: const MediaQueryData(disableAnimations: true),
        child: Builder(
          builder: (context) {
            reducedResolved = DlBitsMotion.resolve(context, DlBitsMotion.normal);
            return const SizedBox.shrink();
          },
        ),
      ),
    );
    expect(reducedResolved, Duration.zero);
  });

  testWidgets('AnimatedReveal toggles child visibility and settles', (tester) async {
    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: AnimatedReveal(
            visible: false,
            child: Text('Hidden banner'),
          ),
        ),
      ),
    );
    expect(find.text('Hidden banner'), findsNothing);

    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: AnimatedReveal(
            visible: true,
            child: Text('Hidden banner'),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Hidden banner'), findsOneWidget);

    await tester.pumpWidget(
      const MaterialApp(
        home: Scaffold(
          body: AnimatedReveal(
            visible: false,
            child: Text('Hidden banner'),
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();
    expect(find.text('Hidden banner'), findsNothing);
  });

  test('appThemeForPreset uses modern Android FadeForwardsPageTransitionsBuilder', () {
    final theme = appThemeForPreset('auto', Brightness.dark);
    expect(
      theme.pageTransitionsTheme.builders[TargetPlatform.android],
      isA<FadeForwardsPageTransitionsBuilder>(),
    );
  });
}
