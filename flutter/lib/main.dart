import 'package:flutter/material.dart';

import 'core/protocol.dart';
import 'state/controller.dart';
import 'theme/theme.dart';
import 'theme/theme_presets.dart';
import 'ui/screens/dashboard/adaptive_scaffold.dart';
import 'ui/widgets/common/motion.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  await loadBundledThemes();
  runApp(const DlBitsApp());
}

class DlBitsApp extends StatefulWidget {
  const DlBitsApp({super.key});

  @override
  State<DlBitsApp> createState() => _DlBitsAppState();
}

class _DlBitsAppState extends State<DlBitsApp> with WidgetsBindingObserver {
  final DlBitsController _controller = DlBitsController();
  late String _themePreset;
  late ThemeMode _themeMode;
  Color? _systemSeed;
  late ThemeData _lightTheme;
  late ThemeData _darkTheme;

  @override
  void initState() {
    super.initState();
    _themePreset = _controller.effectiveTheme;
    _themeMode = _controller.themeMode;
    _systemSeed = _controller.systemAccentColor;
    _rebuildThemes();
    _controller.addListener(_onControllerChanged);
    WidgetsBinding.instance.addObserver(this);
    _controller.autoConnect();
  }

  void _rebuildThemes() {
    _lightTheme = appThemeForPreset(
      _themePreset,
      Brightness.light,
      systemSeed: _systemSeed,
    );
    _darkTheme = appThemeForPreset(
      _themePreset,
      Brightness.dark,
      systemSeed: _systemSeed,
    );
  }

  void _onControllerChanged() {
    final nextPreset = _controller.effectiveTheme;
    final nextMode = _controller.themeMode;
    final nextSeed = _controller.systemAccentColor;
    if (nextPreset == _themePreset &&
        nextMode == _themeMode &&
        nextSeed == _systemSeed) {
      return;
    }
    setState(() {
      _themePreset = nextPreset;
      _themeMode = nextMode;
      _systemSeed = nextSeed;
      _rebuildThemes();
    });
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    if (state == AppLifecycleState.resumed) {
      _controller.loadSystemAccentColor();
      _controller.ensureConnected();
    }
  }

  @override
  void dispose() {
    _controller.removeListener(_onControllerChanged);
    WidgetsBinding.instance.removeObserver(this);
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: DlBitsAppIdentity.appName,
      debugShowCheckedModeBanner: false,
      theme: _lightTheme,
      darkTheme: _darkTheme,
      themeMode: _themeMode,
      themeAnimationDuration: DlBitsMotion.resolve(context, DlBitsMotion.normal),
      themeAnimationCurve: DlBitsMotion.standard,
      home: AdaptiveScaffold(controller: _controller),
    );
  }
}
