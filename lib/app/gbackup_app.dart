import 'dart:async';

import 'package:app_links/app_links.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../data/media_library.dart';
import '../data/pairing_api_client.dart';
import 'home_shell.dart';

class GBackUpApp extends StatefulWidget {
  const GBackUpApp({
    required this.mediaRepository,
    required this.preferences,
    this.initialLinkReader,
    this.linkStream,
    super.key,
  });

  final MediaLibrary mediaRepository;
  final SharedPreferences preferences;
  final Future<Uri?> Function()? initialLinkReader;
  final Stream<Uri>? linkStream;

  @override
  State<GBackUpApp> createState() => _GBackUpAppState();
}

class _GBackUpAppState extends State<GBackUpApp> {
  late ThemeMode _themeMode;
  late final PairingApiClient _pairingClient;
  late final StreamSubscription<Uri> _linkSubscription;
  final _navigatorKey = GlobalKey<NavigatorState>();
  String? _pairingStatus;
  bool? _pairingIsActive;
  bool _handlingInvitation = false;

  @override
  void initState() {
    super.initState();
    _pairingClient = PairingApiClient();
    _themeMode = switch (widget.preferences.getString('theme_mode')) {
      'light' => ThemeMode.light,
      'dark' => ThemeMode.dark,
      _ => ThemeMode.system,
    };
    final appLinks = AppLinks();
    _linkSubscription = (widget.linkStream ?? appLinks.uriLinkStream).listen(
      _handleInvitationLink,
      onError: (Object error) => _showLinkError(error),
    );
    unawaited(
      _loadInitialLink(
        widget.initialLinkReader?.call() ?? appLinks.getInitialLink(),
      ),
    );
  }

  Future<void> _loadInitialLink(Future<Uri?> initialLink) async {
    try {
      final uri = await initialLink;
      if (uri != null) await _handleInvitationLink(uri);
    } catch (error) {
      _showLinkError(error);
    }
  }

  @override
  void dispose() {
    _linkSubscription.cancel();
    _pairingClient.close();
    super.dispose();
  }

  Future<void> _handleInvitationLink(Uri uri) async {
    if (_handlingInvitation) return;
    final context = _navigatorKey.currentContext;
    if (context == null) {
      WidgetsBinding.instance.addPostFrameCallback((_) {
        unawaited(_handleInvitationLink(uri));
      });
      return;
    }

    _handlingInvitation = true;
    try {
      final service = uri.queryParameters['server'];
      final invitationId = uri.queryParameters['invitationId'];
      if (uri.scheme != 'gbackup' ||
          uri.host != 'invite' ||
          service == null ||
          invitationId == null ||
          invitationId.isEmpty) {
        throw const PairingApiException(
          'This GBackUp invitation link is invalid.',
        );
      }
      final approved = await showDialog<bool>(
        context: context,
        builder: (dialogContext) => AlertDialog(
          title: const Text('Join as a backup device?'),
          content: Text(
            'This will pair this phone with the device that created the invitation.\n\nService: $service',
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(dialogContext, false),
              child: const Text('Cancel'),
            ),
            FilledButton(
              onPressed: () => Navigator.pop(dialogContext, true),
              child: const Text('Pair phone'),
            ),
          ],
        ),
      );
      if (approved != true) return;

      final outcome = await _pairingClient.claimInvitationLink(uri.toString());
      if (!mounted) return;
      setState(() {
        _pairingStatus = outcome.message;
        _pairingIsActive = outcome.paired;
      });
      final currentContext = _navigatorKey.currentContext;
      if (currentContext != null && currentContext.mounted) {
        ScaffoldMessenger.of(currentContext)
            .showSnackBar(SnackBar(content: Text(outcome.message)));
      }
    } catch (error) {
      _showLinkError(error);
    } finally {
      _handlingInvitation = false;
    }
  }

  void _showLinkError(Object error) {
    final context = _navigatorKey.currentContext;
    if (context == null) return;
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text('Could not use invitation: $error')));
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
      navigatorKey: _navigatorKey,
      title: 'GBackUp',
      debugShowCheckedModeBanner: false,
      theme: _theme(Brightness.light),
      darkTheme: _theme(Brightness.dark),
      themeMode: _themeMode,
      home: HomeShell(
        mediaRepository: widget.mediaRepository,
        themeMode: _themeMode,
        onThemeChanged: _setThemeMode,
        pairingClient: _pairingClient,
        pairingStatus: _pairingStatus,
        pairingIsActive: _pairingIsActive,
      ),
    );
  }
}
