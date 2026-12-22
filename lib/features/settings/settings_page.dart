import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../data/media_library.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({
    required this.mediaLibrary,
    required this.preferences,
    required this.themeMode,
    required this.onThemeChanged,
    super.key,
  });

  final MediaLibrary mediaLibrary;
  final SharedPreferences preferences;
  final ThemeMode themeMode;
  final ValueChanged<ThemeMode> onThemeChanged;

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  late bool _automaticBackup;
  late bool _wifiOnly;

  @override
  void initState() {
    super.initState();
    _automaticBackup = widget.preferences.getBool('automatic_backup') ?? true;
    _wifiOnly = widget.preferences.getBool('wifi_only') ?? true;
  }

  Future<void> _setPreference(String key, bool value) async {
    await widget.preferences.setBool(key, value);
    if (!mounted) return;
    setState(() {
      if (key == 'automatic_backup') {
        _automaticBackup = value;
      } else {
        _wifiOnly = value;
      }
    });
  }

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
              subtitle: Text(_themeLabel(widget.themeMode)),
              trailing: const Icon(Icons.chevron_right),
              onTap: () => _chooseTheme(context),
            ),
          ),
          const SizedBox(height: 16),
          _SectionTitle(title: 'Backup preferences'),
          Card(
            child: Column(
              children: [
                SwitchListTile(
                  secondary: const Icon(Icons.sync),
                  title: const Text('Automatic backup'),
                  subtitle: const Text('Queue new imports when paired'),
                  value: _automaticBackup,
                  onChanged: (value) =>
                      _setPreference('automatic_backup', value),
                ),
                const Divider(height: 1, indent: 64),
                SwitchListTile(
                  secondary: const Icon(Icons.wifi_outlined),
                  title: const Text('Wi-Fi only'),
                  subtitle: const Text('Use Wi-Fi for background transfers'),
                  value: _wifiOnly,
                  onChanged: (value) => _setPreference('wifi_only', value),
                ),
              ],
            ),
          ),
          const SizedBox(height: 16),
          _SectionTitle(title: 'This device'),
          Card(
            child: Column(
              children: [
                FutureBuilder<int>(
                  future: widget.mediaLibrary.storageBytes,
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
          groupValue: widget.themeMode,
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
      widget.onThemeChanged(selected);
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
