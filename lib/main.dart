import 'package:material_ui/material_ui.dart';
import 'package:shared_preferences/shared_preferences.dart';

import 'app/gbackup_app.dart';
import 'data/media_repository.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final preferences = await SharedPreferences.getInstance();
  final mediaRepository = MediaRepository();
  await mediaRepository.initialize();
  runApp(
    GBackUpApp(mediaRepository: mediaRepository, preferences: preferences),
  );
}
