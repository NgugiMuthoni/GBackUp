import 'dart:io';

import 'package:material_ui/material_ui.dart';
import 'package:share_plus/share_plus.dart';
import 'package:video_player/video_player.dart';

import '../../data/media_library.dart';
import '../../domain/media_item.dart';

class MediaViewerPage extends StatefulWidget {
  const MediaViewerPage({
    required this.media,
    required this.mediaLibrary,
    super.key,
  });

  final MediaItem media;
  final MediaLibrary mediaLibrary;

  @override
  State<MediaViewerPage> createState() => _MediaViewerPageState();
}

class _MediaViewerPageState extends State<MediaViewerPage> {
  late bool _isFavorite;
  VideoPlayerController? _videoController;
  Object? _videoError;

  @override
  void initState() {
    super.initState();
    _isFavorite = widget.media.isFavorite;
    if (widget.media.kind == MediaKind.video) {
      _videoController = VideoPlayerController.file(File(widget.media.path))
        ..initialize()
            .then((_) {
              if (mounted) setState(() {});
            })
            .catchError((Object error) {
              if (mounted) setState(() => _videoError = error);
            });
    }
  }

  @override
  void dispose() {
    _videoController?.dispose();
    super.dispose();
  }

  Future<void> _toggleFavorite() async {
    final next = !_isFavorite;
    try {
      await widget.mediaLibrary.setFavorite(widget.media, next);
      if (mounted) setState(() => _isFavorite = next);
    } catch (error) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Could not update favourite: $error')),
        );
      }
    }
  }

  Future<void> _share() async {
    await SharePlus.instance.share(
      ShareParams(
        files: [XFile(widget.media.path)],
        subject: widget.media.fileName,
      ),
    );
  }

  Future<void> _delete() async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: const Text('Delete this item?'),
        content: const Text(
          'This removes the local copy from this device. It will not delete a backup on another device.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(context, true),
            child: const Text('Delete'),
          ),
        ],
      ),
    );
    if (confirmed == true) {
      try {
        await widget.mediaLibrary.deleteMedia(widget.media);
        if (mounted) Navigator.pop(context);
      } catch (error) {
        if (mounted) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(content: Text('Could not delete this item: $error')),
          );
        }
      }
    }
  }

  Future<void> _showDetails() async {
    final size = widget.media.sizeBytes;
    await showModalBottomSheet<void>(
      context: context,
      showDragHandle: true,
      builder: (context) => SafeArea(
        child: Padding(
          padding: const EdgeInsets.fromLTRB(20, 4, 20, 28),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                widget.media.fileName,
                style: Theme.of(context).textTheme.titleLarge,
              ),
              const SizedBox(height: 14),
              _DetailLine(label: 'Type', value: widget.media.mimeType),
              _DetailLine(label: 'Size', value: _formatBytes(size)),
              _DetailLine(
                label: 'Added',
                value: widget.media.importedAt
                    .toLocal()
                    .toString()
                    .split('.')
                    .first,
              ),
              _DetailLine(label: 'SHA-256', value: widget.media.sha256),
            ],
          ),
        ),
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final controller = _videoController;
    return Scaffold(
      backgroundColor: Colors.black,
      appBar: AppBar(
        backgroundColor: Colors.black,
        foregroundColor: Colors.white,
        title: Text(
          widget.media.fileName,
          maxLines: 1,
          overflow: TextOverflow.ellipsis,
        ),
        actions: [
          IconButton(
            tooltip: _isFavorite ? 'Remove favourite' : 'Add favourite',
            onPressed: _toggleFavorite,
            icon: Icon(_isFavorite ? Icons.favorite : Icons.favorite_border),
          ),
          IconButton(
            tooltip: 'Details',
            onPressed: _showDetails,
            icon: const Icon(Icons.info_outline),
          ),
          IconButton(
            tooltip: 'Share',
            onPressed: _share,
            icon: const Icon(Icons.share_outlined),
          ),
          IconButton(
            tooltip: 'Delete',
            onPressed: _delete,
            icon: const Icon(Icons.delete_outline),
          ),
        ],
      ),
      body: Center(
        child: widget.media.kind == MediaKind.photo
            ? InteractiveViewer(
                minScale: 0.8,
                maxScale: 5,
                child: Image.file(
                  File(widget.media.path),
                  fit: BoxFit.contain,
                  errorBuilder: (context, error, stackTrace) =>
                      const _ViewerError(),
                ),
              )
            : _buildVideo(controller),
      ),
    );
  }

  Widget _buildVideo(VideoPlayerController? controller) {
    if (_videoError != null) {
      return const _ViewerError();
    }
    if (controller == null || !controller.value.isInitialized) {
      return const CircularProgressIndicator(color: Colors.white);
    }
    return Column(
      mainAxisSize: MainAxisSize.min,
      children: [
        AspectRatio(
          aspectRatio: controller.value.aspectRatio,
          child: VideoPlayer(controller),
        ),
        VideoProgressIndicator(
          controller,
          allowScrubbing: true,
          colors: const VideoProgressColors(
            playedColor: Color(0xFF8FD3B8),
            bufferedColor: Colors.white38,
            backgroundColor: Colors.white24,
          ),
        ),
        IconButton(
          color: Colors.white,
          iconSize: 44,
          onPressed: () {
            setState(() {
              controller.value.isPlaying
                  ? controller.pause()
                  : controller.play();
            });
          },
          icon: Icon(
            controller.value.isPlaying
                ? Icons.pause_circle_outline
                : Icons.play_circle_outline,
          ),
        ),
      ],
    );
  }
}

class _ViewerError extends StatelessWidget {
  const _ViewerError();

  @override
  Widget build(BuildContext context) {
    return const Padding(
      padding: EdgeInsets.all(24),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        children: [
          Icon(Icons.error_outline, color: Colors.white, size: 44),
          SizedBox(height: 12),
          Text(
            'This media file is unavailable.',
            style: TextStyle(color: Colors.white),
          ),
        ],
      ),
    );
  }
}

class _DetailLine extends StatelessWidget {
  const _DetailLine({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 5),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(width: 92, child: Text(label)),
          Expanded(child: SelectableText(value)),
        ],
      ),
    );
  }
}

String _formatBytes(int bytes) {
  if (bytes < 1024) return '$bytes B';
  const units = ['KB', 'MB', 'GB', 'TB'];
  var amount = bytes.toDouble();
  var unit = -1;
  do {
    amount /= 1024;
    unit++;
  } while (amount >= 1024 && unit < units.length - 1);
  return '${amount.toStringAsFixed(1)} ${units[unit]}';
}
