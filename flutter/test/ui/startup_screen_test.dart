import 'package:dlbits/state/controller.dart';
import 'package:dlbits/theme/theme.dart';
import 'package:dlbits/ui/screens/connect/startup_screen.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

Widget _wrapStartup({
  required DlBitsController controller,
  ThemeData? theme,
  VoidCallback? onOpenSettings,
  VoidCallback? onRetry,
}) {
  return MaterialApp(
    theme: theme,
    themeAnimationDuration: Duration.zero,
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
    expect(find.text('Warming things up\u2026'), findsNothing);
    expect(find.text('Starting engine\u2026'), findsNothing);
    expect(find.text('Connecting to server\u2026'), findsNothing);
    expect(find.text('Almost ready\u2026'), findsNothing);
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

  testWidgets('follows active theme colors on startup screen and monochrome logo', (tester) async {
    final controller = DlBitsController();
    addTearDown(controller.dispose);
    expect(controller.effectiveTheme, 'auto');
    expect(controller.themeMode, ThemeMode.system);

    final dracula = appThemeForPreset('dracula', Brightness.dark);
    await tester.pumpWidget(_wrapStartup(controller: controller, theme: dracula));

    final draculaScaffold = tester.widget<Scaffold>(find.byType(Scaffold));
    final draculaProgress = tester.widget<LinearProgressIndicator>(
      find.byType(LinearProgressIndicator),
    );
    final draculaTitle = tester.widget<Text>(find.text('DlBits'));
    expect(draculaScaffold.backgroundColor, dracula.colorScheme.surface);
    expect(draculaProgress.color, dracula.colorScheme.primary);
    expect(draculaTitle.style?.color, dracula.colorScheme.onSurface);
    expect(draculaScaffold.backgroundColor, isNot(DlBitsBrandColors.darkBackground));
    expect(draculaProgress.color, isNot(DlBitsBrandColors.darkAccent));

    final draculaPainter = tester.widget<CustomPaint>(
      find.descendant(
        of: find.byType(StartupScreen),
        matching: find.byWidgetPredicate(
          (w) => w is CustomPaint && w.size == const Size.square(72),
        ),
      ),
    ).painter! as DlBitsLogoPainter;
    expect(draculaPainter.backgroundColor, dracula.colorScheme.surface);
    expect(draculaPainter.foregroundColor, dracula.colorScheme.onSurface);

    final nord = appThemeForPreset('nord', Brightness.light);
    await tester.pumpWidget(_wrapStartup(controller: controller, theme: nord));

    final nordScaffold = tester.widget<Scaffold>(find.byType(Scaffold));
    final nordProgress = tester.widget<LinearProgressIndicator>(
      find.byType(LinearProgressIndicator),
    );
    final nordTitle = tester.widget<Text>(find.text('DlBits'));
    expect(nordScaffold.backgroundColor, nord.colorScheme.surface);
    expect(nordProgress.color, nord.colorScheme.primary);
    expect(nordTitle.style?.color, nord.colorScheme.onSurface);

    final nordPainter = tester.widget<CustomPaint>(
      find.descendant(
        of: find.byType(StartupScreen),
        matching: find.byWidgetPredicate(
          (w) => w is CustomPaint && w.size == const Size.square(72),
        ),
      ),
    ).painter! as DlBitsLogoPainter;
    expect(nordPainter.backgroundColor, nord.colorScheme.surface);
    expect(nordPainter.foregroundColor, nord.colorScheme.onSurface);
    expect(nordPainter.shouldRepaint(draculaPainter), isTrue);
    expect(nordPainter.shouldRepaint(nordPainter), isFalse);
  });
}
