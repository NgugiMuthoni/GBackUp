import 'package:material_ui/material_ui.dart';

import '../../data/media_library.dart';
import '../../domain/media_item.dart';
import '../gallery/gallery_page.dart';

class AlbumsPage extends StatelessWidget {
  const AlbumsPage({required this.mediaLibrary, super.key});

  final MediaLibrary mediaLibrary;

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(
        title: const Text(
          'Albums',
          style: TextStyle(fontWeight: FontWeight.w800),
        ),
      ),
      body: FutureBuilder<List<MediaItem>>(
        future: mediaLibrary.listMedia(),
        builder: (context, snapshot) {
          final items = snapshot.data ?? const <MediaItem>[];
          final favorites = items.where((item) => item.isFavorite).length;
          final videos = items
              .where((item) => item.kind == MediaKind.video)
              .length;
          final collections = [
            _Album(
              title: 'All photos',
              subtitle: '${items.length} items',
              icon: Icons.photo_library_outlined,
              color: const Color(0xFF75A99A),
              filter: MediaFilter.all,
            ),
            _Album(
              title: 'Favourites',
              subtitle: '$favorites items',
              icon: Icons.favorite_border,
              color: const Color(0xFFCB7C78),
              filter: MediaFilter.favorites,
            ),
            _Album(
              title: 'Videos',
              subtitle: '$videos items',
              icon: Icons.movie_outlined,
              color: const Color(0xFF8F8BC1),
              filter: MediaFilter.videos,
            ),
          ];
          return ListView(
            padding: const EdgeInsets.all(20),
            children: [
              Text(
                'Collections',
                style: Theme.of(context).textTheme.headlineSmall
                    ?.copyWith(fontWeight: FontWeight.w800),
              ),
              const SizedBox(height: 16),
              for (final collection in collections)
                Padding(
                  padding: const EdgeInsets.only(bottom: 12),
                  child: Card(
                    child: ListTile(
                      contentPadding: const EdgeInsets.all(14),
                      leading: CircleAvatar(
                        radius: 26,
                        backgroundColor: collection.color.withValues(
                          alpha: 0.16,
                        ),
                        foregroundColor: collection.color,
                        child: Icon(collection.icon),
                      ),
                      title: Text(
                        collection.title,
                        style: const TextStyle(fontWeight: FontWeight.w700),
                      ),
                      subtitle: Text(collection.subtitle),
                      trailing: const Icon(Icons.chevron_right),
                      onTap: () {
                        Navigator.of(context).push(
                          MaterialPageRoute<void>(
                            builder: (_) => GalleryPage(
                              mediaLibrary: mediaLibrary,
                              initialFilter: collection.filter,
                            ),
                          ),
                        );
                      },
                    ),
                  ),
                ),
              if (snapshot.hasError)
                Padding(
                  padding: const EdgeInsets.only(top: 12),
                  child: Text('Could not load albums: ${snapshot.error}'),
                ),
            ],
          );
        },
      ),
    );
  }
}

class _Album {
  const _Album({
    required this.title,
    required this.subtitle,
    required this.icon,
    required this.color,
    required this.filter,
  });

  final String title;
  final String subtitle;
  final IconData icon;
  final Color color;
  final MediaFilter filter;
}
