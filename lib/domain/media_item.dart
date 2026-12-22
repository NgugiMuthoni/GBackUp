enum MediaKind { photo, video }

class MediaItem {
  const MediaItem({
    required this.id,
    required this.sha256,
    required this.fileName,
    required this.mimeType,
    required this.kind,
    required this.sizeBytes,
    required this.importedAt,
    required this.createdAt,
    required this.path,
    required this.isFavorite,
  });

  final String id;
  final String sha256;
  final String fileName;
  final String mimeType;
  final MediaKind kind;
  final int sizeBytes;
  final DateTime importedAt;
  final DateTime? createdAt;
  final String path;
  final bool isFavorite;

  factory MediaItem.fromMap(
    Map<String, Object?> map, {
    required String absolutePath,
  }) {
    return MediaItem(
      id: map['id']! as String,
      sha256: map['sha256']! as String,
      fileName: map['file_name']! as String,
      mimeType: map['mime_type']! as String,
      kind: map['kind'] == 'video' ? MediaKind.video : MediaKind.photo,
      sizeBytes: map['size_bytes']! as int,
      importedAt: DateTime.fromMillisecondsSinceEpoch(
        map['imported_at']! as int,
      ),
      createdAt: (map['created_at'] as int?) == null
          ? null
          : DateTime.fromMillisecondsSinceEpoch(map['created_at']! as int),
      path: absolutePath,
      isFavorite: map['is_favorite']! as int == 1,
    );
  }
}
