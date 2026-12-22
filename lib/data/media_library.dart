import '../domain/media_item.dart';

enum MediaFilter { all, photos, videos, favorites }

abstract interface class MediaLibrary {
  Future<List<MediaItem>> listMedia({
    MediaFilter filter = MediaFilter.all,
    String query = '',
  });

  Future<int> importSelectedMedia();

  Future<void> setFavorite(MediaItem media, bool favorite);

  Future<void> deleteMedia(MediaItem media);

  Future<int> get storageBytes;
}
