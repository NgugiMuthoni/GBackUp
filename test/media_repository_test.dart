import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:gbackup/data/media_repository.dart';
import 'package:path/path.dart' as path;

void main() {
  test('hashFile streams and returns a stable SHA-256 digest', () async {
    final directory = await Directory.systemTemp.createTemp('gbackup-hash-');
    final file = File(path.join(directory.path, 'sample.txt'));
    try {
      await file.writeAsString('abc');
      expect(
        await MediaRepository.hashFile(file),
        'ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad',
      );
    } finally {
      await directory.delete(recursive: true);
    }
  });
}
