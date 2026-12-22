import 'package:material_ui/material_ui.dart';

import '../data/media_library.dart';
import '../data/pairing_api_client.dart';
import '../features/albums/albums_page.dart';
import '../features/backup/backup_page.dart';
import '../features/gallery/gallery_page.dart';
import '../features/settings/settings_page.dart';

class HomeShell extends StatefulWidget {
  const HomeShell({
    required this.mediaRepository,
    required this.themeMode,
    required this.onThemeChanged,
    required this.pairingClient,
    required this.pairingStatus,
    required this.pairingIsActive,
    super.key,
  });

  final MediaLibrary mediaRepository;
  final ThemeMode themeMode;
  final ValueChanged<ThemeMode> onThemeChanged;
  final PairingApiClient pairingClient;
  final String? pairingStatus;
  final bool? pairingIsActive;

  @override
  State<HomeShell> createState() => _HomeShellState();
}

class _HomeShellState extends State<HomeShell> {
  int _selectedIndex = 0;

  @override
  Widget build(BuildContext context) {
    final pages = [
      GalleryPage(mediaLibrary: widget.mediaRepository),
      AlbumsPage(mediaLibrary: widget.mediaRepository),
      BackupPage(
        pairingClient: widget.pairingClient,
        pairingStatus: widget.pairingStatus,
        pairingIsActive: widget.pairingIsActive,
      ),
      SettingsPage(
        mediaLibrary: widget.mediaRepository,
        themeMode: widget.themeMode,
        onThemeChanged: widget.onThemeChanged,
      ),
    ];
    return Scaffold(
      body: SafeArea(
        bottom: false,
        child: IndexedStack(index: _selectedIndex, children: pages),
      ),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _selectedIndex,
        onDestinationSelected: (index) {
          setState(() => _selectedIndex = index);
        },
        destinations: const [
          NavigationDestination(
            icon: Icon(Icons.photo_library_outlined),
            selectedIcon: Icon(Icons.photo_library),
            label: 'Photos',
          ),
          NavigationDestination(
            icon: Icon(Icons.grid_view_rounded),
            label: 'Albums',
          ),
          NavigationDestination(
            icon: Icon(Icons.cloud_sync_outlined),
            selectedIcon: Icon(Icons.cloud_sync),
            label: 'Backup',
          ),
          NavigationDestination(
            icon: Icon(Icons.tune_rounded),
            label: 'Settings',
          ),
        ],
      ),
    );
  }
}
