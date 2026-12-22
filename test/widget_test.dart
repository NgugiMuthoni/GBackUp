import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:gbackup/app/gbackup_app.dart';
import 'package:gbackup/data/media_library.dart';
import 'package:gbackup/domain/media_item.dart';
import 'package:gbackup/features/backup/backup_page.dart';

void main() {
  setUp(() {
    SharedPreferences.setMockInitialValues({});
  });

  testWidgets('gallery is usable offline and pairing is not misrepresented', (
    tester,
  ) async {
    final preferences = await SharedPreferences.getInstance();
    await tester.pumpWidget(
      GBackUpApp(
        mediaRepository: _MemoryMediaLibrary(),
        preferences: preferences,
        initialLinkReader: () async => null,
        linkStream: const Stream<Uri>.empty(),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Your gallery is ready'), findsOneWidget);
    await tester.tap(find.byIcon(Icons.cloud_sync_outlined));
    await tester.pumpAndSettle();
    expect(find.text('No device paired'), findsOneWidget);
    expect(find.text('Invitation link for Phone B'), findsOneWidget);
    expect(find.textContaining('No pairing service is hosted'), findsOneWidget);
    expect(find.text('Pairing service URL'), findsOneWidget);
    expect(
      tester
          .widget<FilledButton>(
            find.widgetWithText(FilledButton, 'Create invitation link'),
          )
          .onPressed,
      isNotNull,
    );
    expect(
      tester
          .widget<TextButton>(find.widgetWithText(TextButton, 'Copy link'))
          .onPressed,
      isNotNull,
    );
    expect(
      tester
          .widget<TextButton>(find.widgetWithText(TextButton, 'Share link'))
          .onPressed,
      isNotNull,
    );
    await tester.tap(find.widgetWithText(TextButton, 'Copy link'));
    await tester.pumpAndSettle();
    expect(find.text('Add Phone B invitation link'), findsOneWidget);
    const invitation = 'https://example.test/invite/demo-id';
    await tester.enterText(
      find.descendant(
        of: find.byType(AlertDialog),
        matching: find.byType(TextField),
      ),
      invitation,
    );
    await tester.tap(find.text('Use link'));
    await tester.pumpAndSettle();
    expect(find.text(invitation), findsOneWidget);
    expect(
      (await SharedPreferences.getInstance()).getString(
        'pairing_invitation_link',
      ),
      invitation,
    );
    await tester.scrollUntilVisible(
      find.text('Recover Primary Device'),
      200,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.pumpAndSettle();
    final recoveryButton = tester.widget<OutlinedButton>(
      find.widgetWithText(OutlinedButton, 'Recover Primary Device'),
    );
    expect(recoveryButton.onPressed, isNull);
    expect(find.textContaining('Recovery is unavailable'), findsOneWidget);
  });

  testWidgets('a configured Phone B invitation can be selected and shared', (
    tester,
  ) async {
    const invitation = 'https://example.test/invite/demo-id';
    await tester.pumpWidget(
      const MaterialApp(home: BackupPage(invitationLink: invitation)),
    );

    expect(find.text(invitation), findsOneWidget);
    expect(
      tester
          .widget<TextButton>(find.widgetWithText(TextButton, 'Copy link'))
          .onPressed,
      isNotNull,
    );
    expect(
      tester
          .widget<TextButton>(find.widgetWithText(TextButton, 'Share link'))
          .onPressed,
      isNotNull,
    );
  });

  testWidgets('opening an invitation asks Phone B before claiming it', (
    tester,
  ) async {
    final preferences = await SharedPreferences.getInstance();
    final invitation = Uri(
      scheme: 'gbackup',
      host: 'invite',
      queryParameters: {
        'server': 'https://pair.example.test',
        'invitationId': 'invitation-id',
      },
    );
    await tester.pumpWidget(
      GBackUpApp(
        mediaRepository: _MemoryMediaLibrary(),
        preferences: preferences,
        initialLinkReader: () async => invitation,
        linkStream: const Stream<Uri>.empty(),
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Join as a backup device?'), findsOneWidget);
    await tester.tap(find.text('Cancel'));
    await tester.pumpAndSettle();
    expect(find.text('Join as a backup device?'), findsNothing);
  });

  testWidgets('theme choice is saved and applied', (tester) async {
    final preferences = await SharedPreferences.getInstance();
    await tester.pumpWidget(
      GBackUpApp(
        mediaRepository: _MemoryMediaLibrary(),
        preferences: preferences,
        initialLinkReader: () async => null,
        linkStream: const Stream<Uri>.empty(),
      ),
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byIcon(Icons.tune_rounded));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Theme'));
    await tester.pumpAndSettle();
    await tester.tap(find.text('Dark').last);
    await tester.pumpAndSettle();

    expect(preferences.getString('theme_mode'), 'dark');
    final materialApp = tester.widget<MaterialApp>(find.byType(MaterialApp));
    expect(materialApp.themeMode, ThemeMode.dark);
  });
}

class _MemoryMediaLibrary implements MediaLibrary {
  @override
  Future<void> deleteMedia(MediaItem media) async {}

  @override
  Future<int> importSelectedMedia() async => 0;

  @override
  Future<List<MediaItem>> listMedia({
    MediaFilter filter = MediaFilter.all,
    String query = '',
  }) async => [];

  @override
  Future<void> setFavorite(MediaItem media, bool favorite) async {}

  @override
  Future<int> get storageBytes async => 0;
}
