import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'package:gbackup/app/gbackup_app.dart';
import 'package:gbackup/data/media_library.dart';
import 'package:gbackup/domain/media_item.dart';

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
      ),
    );
    await tester.pumpAndSettle();

    expect(find.text('Your gallery is ready'), findsOneWidget);
    await tester.tap(find.byIcon(Icons.cloud_sync_outlined));
    await tester.pumpAndSettle();
    expect(find.text('No device paired'), findsOneWidget);
    expect(
      find.textContaining('not enabled in this demo build'),
      findsOneWidget,
    );
    final recoveryButton = tester.widget<OutlinedButton>(
      find.widgetWithText(OutlinedButton, 'Recover Primary Device'),
    );
    expect(recoveryButton.onPressed, isNull);
    expect(find.textContaining('Recovery is unavailable'), findsOneWidget);
  });

  testWidgets('theme choice is saved and applied', (tester) async {
    final preferences = await SharedPreferences.getInstance();
    await tester.pumpWidget(
      GBackUpApp(
        mediaRepository: _MemoryMediaLibrary(),
        preferences: preferences,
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
