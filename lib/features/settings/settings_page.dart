import 'package:material_ui/material_ui.dart';

import '../../data/media_library.dart';

class SettingsPage extends StatelessWidget {
  const SettingsPage({
    required this.mediaLibrary,
    required this.themeMode,
    required this.onThemeChanged,
    super.key,
  });

  final MediaLibrary mediaLibrary;
  final ThemeMode themeMode;
  final ValueChanged<ThemeMode> onThemeChanged;

  String _themeLabel(ThemeMode mode) => switch (mode) {
    ThemeMode.system => 'Follow system',
    ThemeMode.light => 'Light',
    ThemeMode.dark => 'Dark',
  };

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Scaffold(
      appBar: AppBar(
        title: const Text(
          'Settings',
          style: TextStyle(fontWeight: FontWeight.w800),
        ),
      ),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(20, 4, 20, 28),
        children: [
          Text(
            'Personalise GBackUp',
            style: theme.textTheme.headlineSmall?.copyWith(
              fontWeight: FontWeight.w800,
            ),
          ),
          const SizedBox(height: 18),
          _SectionTitle(title: 'Appearance'),
          Card(
            child: ListTile(
              leading: const Icon(Icons.contrast_outlined),
              title: const Text('Theme'),
              subtitle: Text(_themeLabel(themeMode)),
              trailing: const Icon(Icons.chevron_right),
              onTap: () => _chooseTheme(context),
            ),
          ),
          const SizedBox(height: 16),
          _SectionTitle(title: 'Backup preferences'),
          Card(
            child: Column(
              children: [
                ListTile(
                  leading: Icon(Icons.sync_disabled),
                  title: const Text('Automatic backup'),
                  subtitle: Text(
                    'Not active until peer transfer is configured',
                  ),
                ),
                const Divider(height: 1, indent: 64),
                ListTile(
                  leading: Icon(Icons.wifi_outlined),
                  title: const Text('Wi-Fi only'),
                  subtitle: Text(
                    'Applies when background transfers are available',
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          _SectionTitle(title: 'Playback'),
          const Card(
            child: ListTile(
              leading: Icon(Icons.play_circle_outline),
              title: Text('Built-in video player'),
              subtitle: Text('Available for imported video files'),
            ),
          ),
          const SizedBox(height: 16),
          _SectionTitle(title: 'This device'),
          Card(
            child: Column(
              children: [
                FutureBuilder<int>(
                  future: mediaLibrary.storageBytes,
                  builder: (context, snapshot) => ListTile(
                    leading: const Icon(Icons.storage_outlined),
                    title: const Text('App media storage'),
                    subtitle: Text(
                      snapshot.hasError
                          ? 'Could not read storage usage'
                          : _formatBytes(snapshot.data ?? 0),
                    ),
                  ),
                ),
                const Divider(height: 1, indent: 64),
                const ListTile(
                  leading: Icon(Icons.lock_outline),
                  title: Text('Private device storage'),
                  subtitle: Text('Media is stored in this app’s private space'),
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          Container(
            padding: const EdgeInsets.all(16),
            decoration: BoxDecoration(
              color: theme.colorScheme.errorContainer.withValues(alpha: 0.55),
              borderRadius: BorderRadius.circular(18),
            ),
            child: Text(
              'Uninstalling GBackUp or clearing its app data can remove media stored here. Export important files before doing so.',
              style: theme.textTheme.bodyMedium?.copyWith(
                color: theme.colorScheme.onErrorContainer,
              ),
            ),
          ),
        ],
      ),
    );
  }

  Future<void> _chooseTheme(BuildContext context) async {
    final selected = await showModalBottomSheet<ThemeMode>(
      context: context,
      showDragHandle: true,
      builder: (context) => SafeArea(
        child: RadioGroup<ThemeMode>(
          groupValue: themeMode,
          onChanged: (value) => Navigator.pop(context, value),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              for (final mode in ThemeMode.values)
                RadioListTile<ThemeMode>(
                  value: mode,
                  title: Text(_themeLabel(mode)),
                ),
            ],
          ),
        ),
      ),
    );
    if (selected != null) {
      onThemeChanged(selected);
    }
  }
}

class _SectionTitle extends StatelessWidget {
  const _SectionTitle({required this.title});

  final String title;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.fromLTRB(4, 4, 4, 8),
      child: Text(
        title,
        style: Theme.of(context).textTheme.titleSmall
            ?.copyWith(fontWeight: FontWeight.w700),
      ),
    );
  }
}

String _formatBytes(int bytes) {
  if (bytes < 1024) return '$bytes B';
  final units = ['KB', 'MB', 'GB', 'TB'];
  var amount = bytes.toDouble();
  var unit = -1;
  do {
    amount /= 1024;
    unit++;
  } while (amount >= 1024 && unit < units.length - 1);
  return '${amount.toStringAsFixed(1)} ${units[unit]}';
}
