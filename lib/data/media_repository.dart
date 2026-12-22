import 'dart:io';

import 'package:crypto/crypto.dart';
import 'package:file_picker/file_picker.dart';
import 'package:path/path.dart' as path;
import 'package:path_provider/path_provider.dart';
import 'package:sqflite/sqflite.dart';

import '../domain/media_item.dart';
import 'media_library.dart';

class MediaRepository implements MediaLibrary {
  Database? _database;
  Directory? _mediaDirectory;

  Future<void> initialize() async {
    final documents = await getApplicationDocumentsDirectory();
    _mediaDirectory = Directory(path.join(documents.path, 'media'));
    await _mediaDirectory!.create(recursive: true);

    final databasePath = path.join(documents.path, 'gbackup.db');
    _database = await openDatabase(
      databasePath,
      version: 1,
      onCreate: (database, version) async {
        await database.execute('''
          CREATE TABLE media (
            id TEXT PRIMARY KEY,
            sha256 TEXT NOT NULL,
            file_name TEXT NOT NULL,
            mime_type TEXT NOT NULL,
            kind TEXT NOT NULL CHECK(kind IN ('photo', 'video')),
            size_bytes INTEGER NOT NULL,
            imported_at INTEGER NOT NULL,
            created_at INTEGER,
            relative_path TEXT NOT NULL,
            is_favorite INTEGER NOT NULL DEFAULT 0
          )
        ''');
        await database.execute(
          'CREATE INDEX media_date_idx ON media(created_at DESC, imported_at DESC)',
        );
        await database.execute(
          'CREATE INDEX media_kind_idx ON media(kind, created_at DESC)',
        );
      },
    );
  }

  Database get _db {
    final database = _database;
    if (database == null) {
      throw StateError('MediaRepository.initialize() must run before use.');
    }
    return database;
  }

  Directory get _storage {
    final directory = _mediaDirectory;
    if (directory == null) {
      throw StateError('MediaRepository.initialize() must run before use.');
    }
    return directory;
  }

  static Future<String> hashFile(File file) async {
    // Stream the file so hashing a large video never loads it all into memory.
    final digest = await sha256.bind(file.openRead()).first;
    return digest.toString();
  }

  @override
  Future<List<MediaItem>> listMedia({
    MediaFilter filter = MediaFilter.all,
    String query = '',
  }) async {
    final conditions = <String>[];
    final arguments = <Object>[];
    switch (filter) {
      case MediaFilter.all:
        break;
      case MediaFilter.photos:
        conditions.add('kind = ?');
        arguments.add('photo');
        break;
      case MediaFilter.videos:
        conditions.add('kind = ?');
        arguments.add('video');
        break;
      case MediaFilter.favorites:
        conditions.add('is_favorite = 1');
        break;
    }
    final normalizedQuery = query.trim();
    if (normalizedQuery.isNotEmpty) {
      conditions.add('file_name LIKE ?');
      arguments.add('%$normalizedQuery%');
    }
    final rows = await _db.query(
      'media',
      where: conditions.isEmpty ? null : conditions.join(' AND '),
      whereArgs: arguments.isEmpty ? null : arguments,
      orderBy: 'COALESCE(created_at, imported_at) DESC',
    );
    return rows
        .map(
          (row) => MediaItem.fromMap(
            row,
            absolutePath: path.join(
              _storage.path,
              row['relative_path']! as String,
            ),
          ),
        )
        .toList(growable: false);
  }

  @override
  Future<int> importSelectedMedia() async {
    final selected = await FilePicker.pickFiles(
      dialogTitle: 'Import photos and videos',
      type: FileType.custom,
      allowedExtensions: const [
        'jpg',
        'jpeg',
        'png',
        'gif',
        'webp',
        'heic',
        'heif',
        'bmp',
        'dng',
        'mp4',
        'mov',
        'm4v',
        'mkv',
        'webm',
        '3gp',
        'avi',
      ],
    );
    var importedCount = 0;
    for (final source in selected) {
      final sourcePath = source.path;
      if (sourcePath == null) {
        throw StateError('The selected item is not available as a local file.');
      }
      final sourceFile = File(sourcePath);
      if (!await sourceFile.exists()) {
        continue;
      }

      final digest = await hashFile(sourceFile);
      final existing = await _db.query(
        'media',
        columns: ['relative_path'],
        where: 'id = ?',
        whereArgs: [digest],
        limit: 1,
      );
      if (existing.isNotEmpty) {
        final existingFile = File(
          path.join(_storage.path, existing.first['relative_path']! as String),
        );
        if (await existingFile.exists()) {
          continue;
        }
      }

      final safeName = path
          .basename(source.name)
          .replaceAll(RegExp(r'[^A-Za-z0-9._-]'), '_');
      final fileName = safeName.isEmpty ? 'media' : safeName;
      final relativePath = '${digest.substring(0, 12)}_$fileName';
      final destination = File(path.join(_storage.path, relativePath));
      final staging = File('${destination.path}.part');

      // Only publish an import after the private copy is complete and verified.
      if (await staging.exists()) {
        await staging.delete();
      }
      try {
        await sourceFile.copy(staging.path);
        final copiedHash = await hashFile(staging);
        if (copiedHash != digest) {
          throw StateError(
            'The selected file changed while it was being imported.',
          );
        }
        if (await destination.exists()) {
          await destination.delete();
        }
        await staging.rename(destination.path);

        final kind = _isVideo(source.name) ? MediaKind.video : MediaKind.photo;
        final now = DateTime.now();
        await _db.insert('media', {
          'id': digest,
          'sha256': digest,
          'file_name': fileName,
          'mime_type': _mimeType(source.name, kind),
          'kind': kind.name,
          'size_bytes': await destination.length(),
          'imported_at': now.millisecondsSinceEpoch,
          'created_at':
              (await sourceFile.lastModified()).millisecondsSinceEpoch,
          'relative_path': relativePath,
          'is_favorite': 0,
        }, conflictAlgorithm: ConflictAlgorithm.replace);
      } catch (_) {
        if (await staging.exists()) {
          await staging.delete();
        }
        if (await destination.exists()) {
          await destination.delete();
        }
        rethrow;
      }
      importedCount++;
    }
    return importedCount;
  }

  bool _isVideo(String fileName) {
    return const {
      '.mp4',
      '.mov',
      '.m4v',
      '.mkv',
      '.webm',
      '.3gp',
    }.contains(path.extension(fileName).toLowerCase());
  }

  String _mimeType(String fileName, MediaKind kind) {
    final extension = path.extension(fileName).toLowerCase();
    if (kind == MediaKind.video) {
      return const {
            '.mp4': 'video/mp4',
            '.mov': 'video/quicktime',
            '.m4v': 'video/x-m4v',
            '.mkv': 'video/x-matroska',
            '.webm': 'video/webm',
            '.3gp': 'video/3gpp',
          }[extension] ??
          'video/*';
    }
    return const {
          '.jpg': 'image/jpeg',
          '.jpeg': 'image/jpeg',
          '.png': 'image/png',
          '.gif': 'image/gif',
          '.webp': 'image/webp',
          '.heic': 'image/heic',
        }[extension] ??
        'image/*';
  }

  @override
  Future<void> setFavorite(MediaItem media, bool favorite) async {
    await _db.update(
      'media',
      {'is_favorite': favorite ? 1 : 0},
      where: 'id = ?',
      whereArgs: [media.id],
    );
  }

  @override
  Future<void> deleteMedia(MediaItem media) async {
    final file = File(media.path);
    if (await file.exists()) {
      await file.delete();
    }
    await _db.delete('media', where: 'id = ?', whereArgs: [media.id]);
  }

  @override
  Future<int> get storageBytes async {
    final result = await _db.rawQuery(
      'SELECT COALESCE(SUM(size_bytes), 0) AS total FROM media',
    );
    return (result.single['total']! as num).toInt();
  }

  static Future<MediaRepository> open() async {
    final repository = MediaRepository();
    await repository.initialize();
    return repository;
  }
}
