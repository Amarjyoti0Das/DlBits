import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

import 'state/ui_prefs_provider.dart';
import 'ui/dashboard_shell.dart';

void main() {
  runApp(const ProviderScope(child: DlBitsApp()));
}

class DlBitsApp extends ConsumerWidget {
  const DlBitsApp({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final themeMode = ref.watch(uiPrefsProvider.select((p) => p.themeMode));
    return MaterialApp(
      title: 'DlBits',
      debugShowCheckedModeBanner: false,
      themeMode: themeMode,
      theme: ThemeData(
        colorSchemeSeed: const Color(0xFFE05A3F),
        useMaterial3: true,
      ),
      darkTheme: ThemeData(
        colorSchemeSeed: const Color(0xFFE05A3F),
        brightness: Brightness.dark,
        useMaterial3: true,
      ),
      home: const DashboardShell(),
    );
  }
}
