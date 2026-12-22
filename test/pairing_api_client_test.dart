import 'dart:convert';

import 'package:crypto/crypto.dart';
import 'package:cryptography/cryptography.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:gbackup/data/pairing_api_client.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

void main() {
  test(
    'creates an invitation URI using a registered Ed25519 identity',
    () async {
      final identityStore = _MemoryIdentityStore();
      final publicKey = List<int>.empty(growable: true);
      final deviceId = <String>[];
      final client = PairingApiClient(
        identityStorage: identityStore,
        httpClient: MockClient((request) async {
          if (request.url.path == '/v1/challenges') {
            return jsonResponse({'challenge': 'challenge-1'}, 201);
          }
          if (request.url.path == '/v1/devices/register') {
            final body = jsonDecode(request.body) as Map<String, dynamic>;
            publicKey
              ..clear()
              ..addAll(base64.decode(body['publicKey'] as String));
            final signature = Signature(
              base64.decode(body['signature'] as String),
              publicKey: SimplePublicKey(publicKey, type: KeyPairType.ed25519),
            );
            final valid = await Ed25519().verify(
              utf8.encode('gbackup-register-v1\nchallenge-1'),
              signature: signature,
            );
            expect(valid, isTrue);
            deviceId
              ..clear()
              ..add(sha256.convert(publicKey).toString());
            return jsonResponse({'deviceId': deviceId.single}, 201);
          }
          if (request.url.path == '/v1/invitations') {
            expect(request.headers['x-device-id'], deviceId.single);
            final bodyHash = sha256
                .convert(utf8.encode(request.body))
                .toString();
            final canonical = [
              request.headers['x-timestamp'],
              request.headers['x-nonce'],
              request.method,
              request.url.path,
              bodyHash,
            ].join('\n');
            final valid = await Ed25519().verify(
              utf8.encode(canonical),
              signature: Signature(
                base64.decode(request.headers['x-signature']!),
                publicKey: SimplePublicKey(
                  publicKey,
                  type: KeyPairType.ed25519,
                ),
              ),
            );
            expect(valid, isTrue);
            return jsonResponse({
              'id': 'permanent-invitation-id',
              'ownerId': deviceId.single,
            }, 201);
          }
          return jsonResponse({'error': 'unexpected path'}, 404);
        }),
      );

      final link = await client.createInvitationLink(
        'https://pair.example.test',
      );
      final uri = Uri.parse(link);
      expect(uri.scheme, 'gbackup');
      expect(uri.host, 'invite');
      expect(uri.queryParameters['server'], 'https://pair.example.test');
      expect(uri.queryParameters['invitationId'], 'permanent-invitation-id');
      expect(identityStore.seed, isNotNull);
    },
  );

  test('rejects insecure non-local pairing service URLs', () async {
    final client = PairingApiClient(identityStorage: _MemoryIdentityStore());

    await expectLater(
      client.createInvitationLink('http://pair.example.test'),
      throwsA(isA<PairingApiException>()),
    );
  });

  test('submits a signed invitation claim with user approval', () async {
    final identityStore = _MemoryIdentityStore();
    final publicKey = <int>[];
    final deviceId = <String>[];
    final client = PairingApiClient(
      identityStorage: identityStore,
      httpClient: MockClient((request) async {
        if (request.url.path == '/v1/challenges') {
          return jsonResponse({'challenge': 'claim-challenge'}, 201);
        }
        if (request.url.path == '/v1/devices/register') {
          final body = jsonDecode(request.body) as Map<String, dynamic>;
          publicKey
            ..clear()
            ..addAll(base64.decode(body['publicKey'] as String));
          deviceId
            ..clear()
            ..add(sha256.convert(publicKey).toString());
          return jsonResponse({'deviceId': deviceId.single}, 201);
        }
        if (request.url.path == '/v1/pairings/claim') {
          expect(request.headers['x-device-id'], deviceId.single);
          final body = jsonDecode(request.body) as Map<String, dynamic>;
          final canonical = [
            request.headers['x-timestamp'],
            request.headers['x-nonce'],
            request.method,
            request.url.path,
            sha256.convert(utf8.encode(request.body)).toString(),
          ].join('\n');
          expect(
            await Ed25519().verify(
              utf8.encode(canonical),
              signature: Signature(
                base64.decode(request.headers['x-signature']!),
                publicKey: SimplePublicKey(
                  publicKey,
                  type: KeyPairType.ed25519,
                ),
              ),
            ),
            isTrue,
          );
          if (body['invitationId'] == 'invitation-for-phone-b') {
            return jsonResponse({
              'state': 'pending_backup',
              'replacementRequest': {'id': 'request-1'},
            }, 202);
          }
          expect(body['invitationId'], 'active-invitation');
          return jsonResponse({
            'pairing': {'state': 'active'},
            'state': 'paired',
          }, 201);
        }
        return jsonResponse({'error': 'unexpected path'}, 404);
      }),
    );
    final invitation = Uri(
      scheme: 'gbackup',
      host: 'invite',
      queryParameters: {
        'server': 'https://pair.example.test',
        'invitationId': 'invitation-for-phone-b',
      },
    ).toString();

    final outcome = await client.claimInvitationLink(invitation);

    expect(outcome.paired, isFalse);
    expect(outcome.message, contains('current backup phone'));

    final activeInvitation = Uri(
      scheme: 'gbackup',
      host: 'invite',
      queryParameters: {
        'server': 'https://pair.example.test',
        'invitationId': 'active-invitation',
      },
    );
    final paired = await client.claimInvitationLink(
      activeInvitation.toString(),
    );
    expect(paired.paired, isTrue);
  });
}

http.Response jsonResponse(Map<String, Object?> value, int statusCode) =>
    http.Response(
      jsonEncode(value),
      statusCode,
      headers: const {'content-type': 'application/json'},
    );

class _MemoryIdentityStore implements PairingIdentityStorage {
  String? seed;

  @override
  Future<void> deleteSeed() async {
    seed = null;
  }

  @override
  Future<String?> readSeed() async => seed;

  @override
  Future<void> writeSeed(String seed) async {
    this.seed = seed;
  }
}
