import 'dart:convert';
import 'dart:math';

import 'package:crypto/crypto.dart';
import 'package:cryptography/cryptography.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:http/http.dart' as http;

class PairingApiClient {
  PairingApiClient({
    PairingIdentityStorage? identityStorage,
    http.Client? httpClient,
  }) : _identityStorage =
           identityStorage ?? const SecurePairingIdentityStorage(),
       _httpClient = httpClient ?? http.Client();

  static final _ed25519 = Ed25519();
  static final _random = Random.secure();

  final PairingIdentityStorage _identityStorage;
  final http.Client _httpClient;

  void close() => _httpClient.close();

  Future<String> createInvitationLink(String serviceUrl) async {
    final serviceUri = _parseServiceUri(serviceUrl);
    final identity = await _registerDevice(serviceUri);
    final response = await _signedPost(
      serviceUri.resolve('/v1/invitations'),
      '{}',
      identity,
    );
    final invitation = _decodeResponse(response);
    final invitationId = invitation['id'];
    if (invitationId is! String || invitationId.isEmpty) {
      throw const PairingApiException(
        'The pairing service did not return an invitation ID.',
      );
    }

    return Uri(
      scheme: 'gbackup',
      host: 'invite',
      queryParameters: {
        'server': serviceUri.toString(),
        'invitationId': invitationId,
      },
    ).toString();
  }

  Future<PairingClaimOutcome> claimInvitationLink(String link) async {
    final invitationUri = Uri.tryParse(link);
    final serviceUrl = invitationUri?.queryParameters['server'];
    final invitationId = invitationUri?.queryParameters['invitationId'];
    if (invitationUri == null ||
        invitationUri.scheme != 'gbackup' ||
        invitationUri.host != 'invite' ||
        serviceUrl == null ||
        invitationId == null ||
        invitationId.isEmpty) {
      throw const PairingApiException(
        'This is not a valid GBackUp invitation link.',
      );
    }

    final serviceUri = _parseServiceUri(serviceUrl);
    final identity = await _registerDevice(serviceUri);
    final body = jsonEncode({'invitationId': invitationId});
    final response = await _signedPost(
      serviceUri.resolve('/v1/pairings/claim'),
      body,
      identity,
    );
    final result = _decodeResponse(response);
    if (response.statusCode == 201) {
      final pairing = result['pairing'];
      if (pairing is! Map<String, dynamic> || pairing['state'] != 'active') {
        throw const PairingApiException(
          'The pairing service returned an invalid active-pairing response.',
        );
      }
      return const PairingClaimOutcome(
        paired: true,
        message: 'This phone is now paired as the backup device.',
      );
    }
    final state = result['state'];
    if (state != 'pending_backup' && state != 'awaiting_owner') {
      throw const PairingApiException(
        'The pairing service returned an invalid pending-claim response.',
      );
    }
    return PairingClaimOutcome(
      paired: false,
      message: state == 'pending_backup'
          ? 'The replacement request is waiting for the current backup phone.'
          : 'The pairing request is waiting for approval from the primary phone.',
    );
  }

  Future<_RegisteredDevice> _registerDevice(Uri serviceUri) async {
    final keyPair = await _loadOrCreateKeyPair();
    final publicKey = await keyPair.extractPublicKey();
    final publicKeyBytes = publicKey.bytes;
    final fingerprint = sha256.convert(publicKeyBytes).toString();
    final challengeResponse = await _postJson(
      serviceUri.resolve('/v1/challenges'),
      const {},
    );
    final challenge = challengeResponse['challenge'];
    if (challenge is! String || challenge.isEmpty) {
      throw const PairingApiException(
        'The pairing service returned an invalid device challenge.',
      );
    }
    final registrationSignature = await _ed25519.sign(
      utf8.encode('gbackup-register-v1\n$challenge'),
      keyPair: keyPair,
    );
    final registration = await _postJson(
      serviceUri.resolve('/v1/devices/register'),
      {
        'publicKey': base64.encode(publicKeyBytes),
        'challenge': challenge,
        'signature': base64.encode(registrationSignature.bytes),
        'name': 'GBackUp device',
      },
    );
    final deviceId = registration['deviceId'];
    if (deviceId is! String || deviceId != fingerprint) {
      throw const PairingApiException(
        'The pairing service returned an unexpected device identity.',
      );
    }
    return _RegisteredDevice(keyPair, deviceId);
  }

  Future<SimpleKeyPair> _loadOrCreateKeyPair() async {
    final existingSeed = await _identityStorage.readSeed();
    if (existingSeed != null) {
      try {
        final seed = base64.decode(existingSeed);
        if (seed.length == 32) {
          return await _ed25519.newKeyPairFromSeed(seed);
        }
      } on FormatException {
        await _identityStorage.deleteSeed();
      }
      throw const PairingApiException(
        'The saved device identity is invalid; clear secure app data to create a new identity.',
      );
    }

    final seed = List<int>.generate(32, (_) => _random.nextInt(256));
    await _identityStorage.writeSeed(base64.encode(seed));
    return _ed25519.newKeyPairFromSeed(seed);
  }

  Future<Map<String, dynamic>> _postJson(
    Uri uri,
    Map<String, Object?> value,
  ) async {
    final response = await _httpClient.post(
      uri,
      headers: const {'Content-Type': 'application/json'},
      body: jsonEncode(value),
    );
    return _decodeResponse(response);
  }

  Future<http.Response> _signedPost(
    Uri uri,
    String body,
    _RegisteredDevice identity,
  ) async {
    final timestamp = (DateTime.now().millisecondsSinceEpoch ~/ 1000)
        .toString();
    final nonce = _newNonce();
    final requestUri = '${uri.path}${uri.hasQuery ? '?${uri.query}' : ''}';
    final bodyHash = sha256.convert(utf8.encode(body)).toString();
    final canonicalRequest = [
      timestamp,
      nonce,
      'POST',
      requestUri,
      bodyHash,
    ].join('\n');
    final requestSignature = await _ed25519.sign(
      utf8.encode(canonicalRequest),
      keyPair: identity.keyPair,
    );
    return _httpClient.post(
      uri,
      headers: {
        'Content-Type': 'application/json',
        'X-Device-ID': identity.deviceId,
        'X-Timestamp': timestamp,
        'X-Nonce': nonce,
        'X-Signature': base64.encode(requestSignature.bytes),
      },
      body: body,
    );
  }

  Map<String, dynamic> _decodeResponse(http.Response response) {
    final Object? decoded;
    try {
      decoded = jsonDecode(response.body);
    } on FormatException {
      throw PairingApiException(
        'The pairing service returned invalid JSON (HTTP ${response.statusCode}).',
      );
    }
    if (response.statusCode < 200 || response.statusCode >= 300) {
      final message = decoded is Map<String, dynamic> ? decoded['error'] : null;
      throw PairingApiException(
        message is String
            ? message
            : 'The pairing service returned HTTP ${response.statusCode}.',
      );
    }
    if (decoded is! Map<String, dynamic>) {
      throw PairingApiException(
        'The pairing service returned an unexpected response (HTTP ${response.statusCode}).',
      );
    }
    return decoded;
  }

  Uri _parseServiceUri(String value) {
    final uri = Uri.tryParse(value.trim());
    final isLoopback =
        uri != null &&
        (uri.host == 'localhost' ||
            uri.host == '127.0.0.1' ||
            uri.host == '::1' ||
            uri.host == '10.0.2.2');
    if (uri == null ||
        (uri.scheme != 'https' && !(uri.scheme == 'http' && isLoopback)) ||
        uri.host.isEmpty ||
        uri.userInfo.isNotEmpty ||
        (uri.path.isNotEmpty && uri.path != '/') ||
        uri.hasQuery ||
        uri.hasFragment) {
      throw const PairingApiException(
        'Enter a service origin using HTTPS. HTTP is allowed only for a local development address.',
      );
    }
    return uri.replace(path: '', query: null, fragment: null);
  }

  String _newNonce() => base64Url
      .encode(List<int>.generate(32, (_) => _random.nextInt(256)))
      .replaceAll('=', '');
}

class PairingClaimOutcome {
  const PairingClaimOutcome({required this.paired, required this.message});

  final bool paired;
  final String message;
}

class _RegisteredDevice {
  const _RegisteredDevice(this.keyPair, this.deviceId);

  final SimpleKeyPair keyPair;
  final String deviceId;
}

abstract interface class PairingIdentityStorage {
  Future<String?> readSeed();
  Future<void> writeSeed(String seed);
  Future<void> deleteSeed();
}

class SecurePairingIdentityStorage implements PairingIdentityStorage {
  const SecurePairingIdentityStorage({
    this._storage = const FlutterSecureStorage(),
  });

  static const _seedKey = 'gbackup_device_signing_seed_v1';
  final FlutterSecureStorage _storage;

  @override
  Future<void> deleteSeed() => _storage.delete(key: _seedKey);

  @override
  Future<String?> readSeed() => _storage.read(key: _seedKey);

  @override
  Future<void> writeSeed(String seed) =>
      _storage.write(key: _seedKey, value: seed);
}

class PairingApiException implements Exception {
  const PairingApiException(this.message);

  final String message;

  @override
  String toString() => message;
}
