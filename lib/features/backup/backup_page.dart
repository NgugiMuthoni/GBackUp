import 'package:flutter/services.dart';
import 'package:material_ui/material_ui.dart';
import 'package:share_plus/share_plus.dart';
import 'package:shared_preferences/shared_preferences.dart';

import '../../data/pairing_api_client.dart';

class BackupPage extends StatefulWidget {
  const BackupPage({
    super.key,
    this.invitationLink,
    this.pairingClient,
    this.pairingStatus,
    this.pairingIsActive,
  });

  final String? invitationLink;
  final PairingApiClient? pairingClient;
  final String? pairingStatus;
  final bool? pairingIsActive;

  @override
  State<BackupPage> createState() => _BackupPageState();
}

class _BackupPageState extends State<BackupPage> {
  static const _invitationPreferenceKey = 'pairing_invitation_link';
  static const _serviceUrlPreferenceKey = 'pairing_server_url';
  late final PairingApiClient _pairingClient;
  late final TextEditingController _serviceUrlController;
  String? _invitationLink;
  String? _invitationError;
  bool _creatingInvitation = false;

  @override
  void initState() {
    super.initState();
    _pairingClient = widget.pairingClient ?? PairingApiClient();
    _serviceUrlController = TextEditingController();
    _invitationLink = widget.invitationLink;
    _restorePairingSettings();
  }

  @override
  void dispose() {
    _serviceUrlController.dispose();
    if (widget.pairingClient == null) _pairingClient.close();
    super.dispose();
  }

  Future<void> _restorePairingSettings() async {
    final preferences = await SharedPreferences.getInstance();
    final savedLink = preferences.getString(_invitationPreferenceKey);
    final savedServiceUrl = preferences.getString(_serviceUrlPreferenceKey);
    if (!mounted) return;
    setState(() {
      _serviceUrlController.text = savedServiceUrl ?? '';
      if (widget.invitationLink == null && _isValidInvitationLink(savedLink)) {
        _invitationLink = savedLink;
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final link = _invitationLink;
    final pairingStatus = widget.pairingStatus;
    return Scaffold(
      appBar: AppBar(
        title: const Text(
          'Backup',
          style: TextStyle(fontWeight: FontWeight.w800),
        ),
      ),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(20, 8, 20, 32),
        children: [
          Text(
            'Your backup, your devices.',
            style: theme.textTheme.headlineSmall?.copyWith(
              fontWeight: FontWeight.w800,
              letterSpacing: -0.5,
            ),
          ),
          const SizedBox(height: 8),
          Text(
            'Pair a second phone to keep an independent copy of your photos.',
            style: theme.textTheme.bodyLarge?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(height: 24),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(18),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    'Invitation link for Phone B',
                    style: theme.textTheme.titleMedium?.copyWith(
                      fontWeight: FontWeight.w700,
                    ),
                  ),
                  const SizedBox(height: 8),
                  if (link == null)
                    Text(
                      'No pairing service is hosted for this demo. Run or deploy the Go service from server/, enter its HTTPS origin, then create and share your link.',
                      style: theme.textTheme.bodyMedium?.copyWith(
                        color: theme.colorScheme.onSurfaceVariant,
                      ),
                    )
                  else
                    SelectableText(link),
                  const SizedBox(height: 12),
                  TextField(
                    controller: _serviceUrlController,
                    keyboardType: TextInputType.url,
                    decoration: const InputDecoration(
                      labelText: 'Pairing service URL',
                      hintText: 'https://your-pairing-service.example',
                    ),
                  ),
                  const SizedBox(height: 8),
                  FilledButton.icon(
                    onPressed: _creatingInvitation ? null : _createInvitation,
                    icon: _creatingInvitation
                        ? const SizedBox(
                            width: 18,
                            height: 18,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          )
                        : const Icon(Icons.link),
                    label: Text(
                      _creatingInvitation
                          ? 'Creating link...'
                          : 'Create invitation link',
                    ),
                  ),
                  if (_invitationError case final error?) ...[
                    const SizedBox(height: 8),
                    Text(
                      error,
                      style: TextStyle(color: theme.colorScheme.error),
                    ),
                  ],
                  const SizedBox(height: 8),
                  Row(
                    children: [
                      TextButton.icon(
                        onPressed: _copyInvitation,
                        icon: const Icon(Icons.copy_outlined),
                        label: const Text('Copy link'),
                      ),
                      const SizedBox(width: 8),
                      TextButton.icon(
                        onPressed: _shareInvitation,
                        icon: const Icon(Icons.share_outlined),
                        label: const Text('Share link'),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(20),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      CircleAvatar(
                        backgroundColor:
                            theme.colorScheme.surfaceContainerHighest,
                        child: const Icon(Icons.devices_other_outlined),
                      ),
                      const SizedBox(width: 14),
                      Expanded(
                        child: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              pairingStatus ?? 'No device paired',
                              style: TextStyle(fontWeight: FontWeight.w700),
                            ),
                            const SizedBox(height: 3),
                            Text(
                              pairingStatus == null
                                  ? 'Local gallery is ready'
                                  : 'Pairing service responded',
                            ),
                          ],
                        ),
                      ),
                      Icon(
                        Icons.circle,
                        size: 10,
                        color: widget.pairingIsActive == true
                            ? theme.colorScheme.primary
                            : theme.colorScheme.outline,
                      ),
                    ],
                  ),
                  const SizedBox(height: 18),
                  const _StatusLine(
                    icon: Icons.schedule,
                    title: 'Pending backup',
                    value: 'Not available',
                  ),
                  const _StatusLine(
                    icon: Icons.check_circle_outline,
                    title: 'Backed up',
                    value: 'Not available',
                  ),
                  const _StatusLine(
                    icon: Icons.restore,
                    title: 'Restore',
                    value: 'Pair a device to browse backups',
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),
          OutlinedButton.icon(
            onPressed: null,
            icon: const Icon(Icons.phonelink_erase_outlined),
            label: const Text('Recover Primary Device'),
          ),
          const SizedBox(height: 8),
          Text(
            'Recovery is unavailable until secure pairing and peer restore are connected.',
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(height: 16),
          Container(
            padding: const EdgeInsets.all(18),
            decoration: BoxDecoration(
              color: theme.colorScheme.tertiaryContainer.withValues(
                alpha: 0.65,
              ),
              borderRadius: BorderRadius.circular(20),
            ),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(
                  Icons.info_outline,
                  color: theme.colorScheme.onTertiaryContainer,
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: Text(
                    'Peer pairing and transfer require a deployed signaling service and are not enabled in this demo build. Your imported media remains on this device.',
                    style: theme.textTheme.bodyMedium?.copyWith(
                      color: theme.colorScheme.onTertiaryContainer,
                    ),
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: 20),
          const Text(
            'Backups never delete originals. Restoring a file will keep the copy on the backup phone.',
          ),
        ],
      ),
    );
  }

  Future<void> _createInvitation() async {
    final serviceUrl = _serviceUrlController.text.trim();
    if (serviceUrl.isEmpty) {
      setState(() => _invitationError = 'Enter your pairing service URL.');
      return;
    }

    setState(() {
      _creatingInvitation = true;
      _invitationError = null;
    });
    try {
      final link = await _pairingClient.createInvitationLink(serviceUrl);
      final preferences = await SharedPreferences.getInstance();
      final serviceSaved = await preferences.setString(
        _serviceUrlPreferenceKey,
        serviceUrl,
      );
      final linkSaved = await preferences.setString(
        _invitationPreferenceKey,
        link,
      );
      if (!mounted) return;
      setState(() {
        _invitationLink = link;
        if (!serviceSaved || !linkSaved) {
          _invitationError = 'Invitation created, but the service URL or link could not be saved.';
        }
      });
    } catch (error) {
      if (mounted) setState(() => _invitationError = error.toString());
    } finally {
      if (mounted) setState(() => _creatingInvitation = false);
    }
  }

  Future<void> _copyInvitation() async {
    final link = await _getInvitationLink();
    if (link == null) return;
    await Clipboard.setData(ClipboardData(text: link));
    if (!mounted) return;
    ScaffoldMessenger.of(context)
        .showSnackBar(const SnackBar(content: Text('Invitation link copied')));
  }

  Future<void> _shareInvitation() async {
    final link = await _getInvitationLink();
    if (link == null) return;
    await SharePlus.instance.share(
      ShareParams(text: link, subject: 'GBackUp invitation for Phone B'),
    );
  }

  Future<String?> _getInvitationLink() async {
    final currentLink = _invitationLink;
    if (_isValidInvitationLink(currentLink)) return currentLink;

    final enteredLink = await showDialog<String>(
      context: context,
      builder: (_) => const _InvitationLinkDialog(),
    );
    if (!mounted || enteredLink == null) return null;

    if (!_isValidInvitationLink(enteredLink)) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Enter a valid HTTP or HTTPS invitation link'),
        ),
      );
      return null;
    }

    final preferences = await SharedPreferences.getInstance();
    final saved = await preferences.setString(
      _invitationPreferenceKey,
      enteredLink,
    );
    if (!mounted) return null;
    setState(() => _invitationLink = enteredLink);
    if (!saved) {
      ScaffoldMessenger.of(context).showSnackBar(
        const SnackBar(
          content: Text('Link is available now but could not be saved'),
        ),
      );
    }
    return enteredLink;
  }

  bool _isValidInvitationLink(String? value) {
    if (value == null) return false;
    final uri = Uri.tryParse(value);
    return uri != null &&
        (uri.scheme == 'https' || uri.scheme == 'http') &&
        uri.host.isNotEmpty &&
        uri.userInfo.isEmpty;
  }
}

class _StatusLine extends StatelessWidget {
  const _StatusLine({
    required this.icon,
    required this.title,
    required this.value,
  });

  final IconData icon;
  final String title;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Row(
        children: [
          Icon(icon, size: 19, color: Theme.of(context).colorScheme.primary),
          const SizedBox(width: 10),
          Expanded(child: Text(title)),
          Text(
            value,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
        ],
      ),
    );
  }
}

class _InvitationLinkDialog extends StatefulWidget {
  const _InvitationLinkDialog();

  @override
  State<_InvitationLinkDialog> createState() => _InvitationLinkDialogState();
}

class _InvitationLinkDialogState extends State<_InvitationLinkDialog> {
  final _controller = TextEditingController();

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) => AlertDialog(
    title: const Text('Add Phone B invitation link'),
    content: TextField(
      controller: _controller,
      autofocus: true,
      keyboardType: TextInputType.url,
      decoration: const InputDecoration(
        hintText: 'https://example.com/invite/...',
        helperText: 'Paste a link created by your pairing service. This demo cannot generate one yet.',
      ),
      onSubmitted: (value) => Navigator.pop(context, value.trim()),
    ),
    actions: [
      TextButton(
        onPressed: () => Navigator.pop(context),
        child: const Text('Cancel'),
      ),
      FilledButton(
        onPressed: () => Navigator.pop(context, _controller.text.trim()),
        child: const Text('Use link'),
      ),
    ],
  );
}
