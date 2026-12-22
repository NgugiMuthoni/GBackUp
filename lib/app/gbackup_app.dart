import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../data/media_library.dart';
import 'home_shell.dart';

class GBackUpApp extends StatefulWidget {
  const GBackUpApp({
    required this.mediaRepository,
    required this.preferences,
    super.key,
  });

  final MediaLibrary mediaRepository;
  final SharedPreferences preferences;

  @override
  State<GBackUpApp> createState() => _GBackUpAppState();
}

class _GBackUpAppState extends State<GBackUpApp> {
  late ThemeMode _themeMode;

  @override
  void initState() {
    super.initState();
    _themeMode = switch (widget.preferences.getString('theme_mode')) {
      'light' => ThemeMode.light,
      'dark' => ThemeMode.dark,
      _ => ThemeMode.system,
    };
  }

  Future<void> _setThemeMode(ThemeMode mode) async {
    final value = switch (mode) {
      ThemeMode.light => 'light',
      ThemeMode.dark => 'dark',
      ThemeMode.system => 'system',
    };
    await widget.preferences.setString('theme_mode', value);
    if (mounted) {
      setState(() => _themeMode = mode);
    }
  }

  ThemeData _theme(Brightness brightness) {
    final colors = ColorScheme.fromSeed(
      seedColor: const Color(0xFF2D6A5B),
      brightness: brightness,
      surface: brightness == Brightness.light
          ? const Color(0xFFF7F8F5)
          : const Color(0xFF111A17),
    );
    return ThemeData(
      useMaterial3: true,
      colorScheme: colors,
      scaffoldBackgroundColor: colors.surface,
      appBarTheme: AppBarTheme(
        backgroundColor: colors.surface,
        surfaceTintColor: Colors.transparent,
        elevation: 0,
      ),
      cardTheme: CardThemeData(
        color: brightness == Brightness.light
            ? Colors.white
            : const Color(0xFF1A2520),
        elevation: 0,
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(20)),
      ),
      navigationBarTheme: NavigationBarThemeData(
        backgroundColor: colors.surface,
        indicatorColor: colors.primaryContainer,
        elevation: 0,
      ),
      inputDecorationTheme: InputDecorationTheme(
        filled: true,
        fillColor: colors.surfaceContainerHighest.withValues(alpha: 0.45),
        border: OutlineInputBorder(
          borderRadius: BorderRadius.circular(16),
          borderSide: BorderSide.none,
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'GBackUp',
      debugShowCheckedModeBanner: false,
      theme: _theme(Brightness.light),
      darkTheme: _theme(Brightness.dark),
      themeMode: _themeMode,
      home: HomeShell(
        mediaRepository: widget.mediaRepository,
        preferences: widget.preferences,
        themeMode: _themeMode,
        onThemeChanged: _setThemeMode,
      ),
    );
  }
}
