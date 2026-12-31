import 'dart:convert';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/networking/blind_relay_crypto.dart';
import 'package:turing_flutter_app/networking/ed25519.dart';

Uint8List _hex(String input) {
  final clean = input.replaceAll(RegExp(r'\s+'), '');
  final out = Uint8List(clean.length ~/ 2);
  for (var i = 0; i < out.length; i++) {
    out[i] = int.parse(clean.substring(i * 2, i * 2 + 2), radix: 16);
  }
  return out;
}

String _toHex(List<int> bytes) =>
    bytes.map((b) => (b & 0xff).toRadixString(16).padLeft(2, '0')).join();

void main() {
  group('RFC 7748 X25519 vectors', () {
    test('matches RFC 7748 §6.1 Alice/Bob key agreement', () {
      final alicePriv = _hex(
        '77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a',
      );
      final bobPriv = _hex(
        '5dab087e624a8a4b79e17f8b83800ee66f3bb1292618b6fd1c2f8b27ff88e0eb',
      );
      final alice = X25519.fromPrivateKey(alicePriv);
      final bob = X25519.fromPrivateKey(bobPriv);

      expect(
        _toHex(alice.publicKey),
        '8520f0098930a754748b7ddcb43ef75a0dbf3a0d26381af4eba4a98eaa9b4e6a',
      );
      expect(
        _toHex(bob.publicKey),
        'de9edb7d7b7dc1b4d35b61c2ece435373f8343c85b78674dadfc7e146f882b4f',
      );

      final sharedAB = X25519.sharedSecret(
        privateKey: alice.privateKey,
        peerPublicKey: bob.publicKey,
      );
      final sharedBA = X25519.sharedSecret(
        privateKey: bob.privateKey,
        peerPublicKey: alice.publicKey,
      );
      expect(
        _toHex(sharedAB),
        '4a5d9d5ba4ce2de1728e3bf480350f25e07e21c947d19e3376f09b3c1e161742',
      );
      expect(sharedAB, sharedBA);
    });

    test('fails closed on all-zero low-order peer public key', () {
      final alice = X25519.generateKeyPair();
      expect(
        () => X25519.sharedSecret(
          privateKey: alice.privateKey,
          peerPublicKey: Uint8List(32),
        ),
        throwsA(
          isA<BlindRelayCryptoException>().having(
            (e) => e.code,
            'code',
            'decrypt_failed',
          ),
        ),
      );
    });
  });

  group('RFC 5869 HKDF-SHA256 vectors', () {
    test('matches RFC 5869 Appendix A.1 Test Case 1', () {
      final okm = HkdfSha256.deriveKey(
        ikm: _hex('0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b0b'),
        salt: _hex('000102030405060708090a0b0c'),
        info: _hex('f0f1f2f3f4f5f6f7f8f9'),
        length: 42,
      );
      expect(
        _toHex(okm),
        '3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf'
        '34007208d5b887185865',
      );
    });
  });

  group('NIST SP 800-38D AES-256-GCM vectors', () {
    test('matches Test Case 13 (all-zero key/nonce, empty plaintext/aad)', () {
      final sealed = Aes256Gcm.seal(
        key: Uint8List(32),
        nonce: Uint8List(12),
        plaintext: const [],
        aad: const [],
      );
      expect(_toHex(sealed), '530f8afbc74536b9a963b4f1c4cb738b');
      final opened = Aes256Gcm.open(
        key: Uint8List(32),
        nonce: Uint8List(12),
        ciphertextWithTag: sealed,
        aad: const [],
      );
      expect(opened, isEmpty);
    });

    test('matches Test Case 16 (plaintext + AAD) and rejects tampered tag/AAD', () {
      final key = _hex(
        'feffe9928665731c6d6a8f9467308308feffe9928665731c6d6a8f9467308308',
      );
      final nonce = _hex('cafebabefacedbaddecaf888');
      final plaintext = _hex(
        'd9313225f88406e5a55909c5aff5269a86a7a9531534f7da2e4c303d8a318a72'
        '1c3c0c95956809532fcf0e2449a6b525b16aedf5aa0de657ba637b39',
      );
      final aad = _hex('feedfacedeadbeeffeedfacedeadbeefabaddad2');

      final sealed = Aes256Gcm.seal(
        key: key,
        nonce: nonce,
        plaintext: plaintext,
        aad: aad,
      );
      expect(
        _toHex(sealed),
        '522dc1f099567d07f47f37a32a84427d643a8cdcbfe5c0c97598a2bd2555d1aa'
        '8cb08e48590dbb3da7b08b1056828838c5f61e6393ba7a0abcc9f662'
        '76fc6ece0f4e1768cddf8853bb2d551b',
      );

      final opened = Aes256Gcm.open(
        key: key,
        nonce: nonce,
        ciphertextWithTag: sealed,
        aad: aad,
      );
      expect(opened, plaintext);

      final badTag = Uint8List.fromList(sealed)..[sealed.length - 1] ^= 1;
      expect(
        () => Aes256Gcm.open(
          key: key,
          nonce: nonce,
          ciphertextWithTag: badTag,
          aad: aad,
        ),
        throwsA(isA<BlindRelayCryptoException>()),
      );

      final badAad = Uint8List.fromList(aad)..[0] ^= 1;
      expect(
        () => Aes256Gcm.open(
          key: key,
          nonce: nonce,
          ciphertextWithTag: sealed,
          aad: badAad,
        ),
        throwsA(isA<BlindRelayCryptoException>()),
      );
    });
  });

  group('Go blindrelay cross-language interop vectors', () {
    late BlindRelayIdentity peer;
    late BlindRelayIdentity hub;

    setUp(() {
      final peerEd = Ed25519.fromSeed(
        _hex(
          '9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60',
        ),
      );
      final peerBox = X25519.fromPrivateKey(
        _hex(
          '77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a',
        ),
      );
      peer = BlindRelayIdentity(
        id: 'phone-interop-1',
        signSeed: peerEd.seed,
        signPub: peerEd.publicKey,
        boxPriv: peerBox.privateKey,
        boxPub: peerBox.publicKey,
      );

      final hubEd = Ed25519.fromSeed(
        _hex(
          '4ccd089b28ff96da9db6c346ec114e0f5b8a319f35aba624da8cf6ed4fb8a6fb',
        ),
      );
      final hubBox = X25519.fromPrivateKey(
        _hex(
          '5dab087e624a8a4b79e17f8b83800ee66f3bb1292618b6fd1c2f8b27ff88e0eb',
        ),
      );
      hub = BlindRelayIdentity(
        id: 'hub-interop-home',
        signSeed: hubEd.seed,
        signPub: hubEd.publicKey,
        boxPriv: hubBox.privateKey,
        boxPub: hubBox.publicKey,
      );
    });

    test('seal, open, and HTTP signing match Go blindrelay byte-for-byte', () {
      expect(peer.keyFingerprint, '21fe31dfa154a261');
      expect(hub.keyFingerprint, '39f713d0a644253f');

      final reqPlaintext = BlindRelayTunnel.encodeGrpcRequest(
        requestId: 'req_interop_001',
        fullMethod: '/turing.v1.HealthService/Check',
        metadata: const {'authorization': 'Bearer tdt_interop_token'},
        body: const [0x08, 0x01],
      );
      expect(
        utf8.decode(reqPlaintext),
        '{"version":1,"kind":"request","request":{"request_id":"req_interop_001","target":"grpc","method":"/turing.v1.HealthService/Check","headers":{"Authorization":["Bearer tdt_interop_token"]},"body":"CAE="}}',
      );

      final now = DateTime.fromMillisecondsSinceEpoch(
        1798729200 * 1000,
        isUtc: true,
      );
      final env = BlindRelayCrypto.sealEnvelope(
        sender: peer,
        recipient: hub.publicIdentity,
        plaintext: reqPlaintext,
        ttl: const Duration(seconds: 60),
        now: now,
        envelopeId: 'env_00112233445566778899aabbccddeeff',
        ephemeralPrivateKey: _hex(
          'a0a1a2a3a4a5a6a7a8a9aaabacadaeafb0b1b2b3b4b5b6b7b8b9babbbcbdbebf',
        ),
        salt: _hex('000102030405060708090a0b0c0d0e0f'),
        nonce: _hex('101112131415161718191a1b'),
      );

      const expectedCipherB64 =
          'gmEpsKvnxBeWvq1gffPgGUVnu/vIYMQgodVgsJbW0o+FJFm7QRhu3HT22v/n1+BdvCYulyUdl5dbNUjDGPHDWnUmZSvbGefwJZGOylqY0EpA188fhEB7k0fdeLmq2knufN85sG6FFUfXNzBbi3UxOLaEcOjx2/o8MuNl+mcruL+ZXU5ghCx0msFEhp+DKG0gHJPg9oUrJbdsMpC5rGjLYaKDBXCYqkF1TRkZB7Qdhee3TFBIrnxXe5aiX3qr72/F89s5qimzx1PmuAYqswiDUpCSSbuGbNdvdg0=';
      const expectedSigB64 =
          'EmzXXOTsSVZhqJCdE34KHEvgg+NBI0b+pOWQgjeSU+O8AlTMBqX5JR1VONJ+HZeoUq9P/IR9oOJheVdNBwGGAw==';
      const expectedHttpSigB64 =
          'D00NvDWxbGNoZ402bDX/KOCwpPCf2LV+XXk43UUddDZjCHb/zTyUfPDaimL4j1O8pwV0rd1xlKEZnZe9xdFDCw==';

      expect(
        _toHex(env.ephemeralX25519Pub),
        '605a725d2a4adfeeb1a29e17edd621c1b7593ee8cdbc44ac6c4ab6e2f805d23c',
      );
      expect(base64Encode(env.ciphertext), expectedCipherB64);
      expect(base64Encode(env.signature), expectedSigB64);

      // Verify exact wire JSON matches Go json.Marshal(env) and HTTP signature matches Go!
      final wireBytes = utf8.encode(jsonEncode(env.toJson()));
      final headers = BlindRelayCrypto.signHttpRequest(
        method: 'POST',
        pathAndQuery: '/v1/envelopes',
        identity: peer,
        body: wireBytes,
        now: now,
        nonceOverride: 'fedcba9876543210fedcba9876543210',
      );
      expect(headers[BlindRelayCrypto.headerActor], 'phone-interop-1');
      expect(headers[BlindRelayCrypto.headerTimestamp], '1798729200');
      expect(
        headers[BlindRelayCrypto.headerNonce],
        'fedcba9876543210fedcba9876543210',
      );
      expect(headers[BlindRelayCrypto.headerSignature], expectedHttpSigB64);

      // Verify zero plaintext leaks into wire JSON.
      final wireString = utf8.decode(wireBytes);
      expect(wireString, isNot(contains('HealthService')));
      expect(wireString, isNot(contains('tdt_interop_token')));

      // Parse wire JSON back and open as hub.
      final decodedEnv = BlindRelayEnvelope.fromJson(
        jsonDecode(wireString) as Map<String, dynamic>,
      );
      final opened = BlindRelayCrypto.openEnvelope(
        recipient: hub,
        expectedSender: peer.publicIdentity,
        envelope: decodedEnv,
        now: now.add(const Duration(seconds: 10)),
      );
      expect(opened, reqPlaintext);

      // Reverse direction: open deterministic Go-sealed hub -> peer TunnelResponse vector!
      const goRespWireJson =
          '{"version":1,"id":"env_ffeeddccbbaa99887766554433221100","sender_id":"hub-interop-home","recipient_id":"phone-interop-1","created_at_unix":1798729201,"expires_at_unix":1798729261,"ephemeral_x25519_pub":"Pz5fbYaSbJwSjPhFgVdPloQNmO5atTsew7duK7JblF4=","salt":"8OHSw7Sllod4aVpLPC0eDw==","nonce":"ISIjJCUmJygpKiss","ciphertext":"B2YW73kwQnAmhm7OfiEJ23G0gP4BXP+fznGcyTqUuxLBOS7csSSwzA8BITWx5PNfmSzGetbWGGvchEL3YV9uUTABL0JvC9T/5AbgC28oox0bQcEn9q8esCYOdlOcvSMQZCyZZP3HIvscK3O+Zfm4Py/3/HHRQYHa0g8yeLA=","signature":"DbG/JMTnUKDmV7+xFM8p0hN2shBK187gLmu883bpQjUUqH4Qim3Qt2NjNMlEhKWaa/O5PkQ5etMtf4vW2nhnAw=="}';
      final decodedRespEnv = BlindRelayEnvelope.fromJson(
        jsonDecode(goRespWireJson) as Map<String, dynamic>,
      );
      final openedResp = BlindRelayCrypto.openEnvelope(
        recipient: peer,
        expectedSender: hub.publicIdentity,
        envelope: decodedRespEnv,
        now: now.add(const Duration(seconds: 5)),
      );
      expect(
        utf8.decode(openedResp),
        '{"version":1,"kind":"response","response":{"request_id":"req_interop_001","target":"grpc","body":"CAESAm9r"}}',
      );
      final tunnelResp = BlindRelayTunnel.decodeGrpcResponse(openedResp);
      expect(tunnelResp.requestId, 'req_interop_001');
      expect(tunnelResp.grpcCode, 0);
      expect(tunnelResp.body, [0x08, 0x01, 0x12, 0x02, 0x6f, 0x6b]);
    });

    test('rejects expired, tampered, wrong-sender, and wrong-recipient envelopes', () {
      final now = DateTime.utc(2026, 12, 31, 15, 0);
      final env = BlindRelayCrypto.sealEnvelope(
        sender: peer,
        recipient: hub.publicIdentity,
        plaintext: utf8.encode('secret'),
        ttl: const Duration(seconds: 30),
        now: now,
      );

      // Expired
      expect(
        () => BlindRelayCrypto.openEnvelope(
          recipient: hub,
          expectedSender: peer.publicIdentity,
          envelope: env,
          now: now.add(const Duration(seconds: 31)),
        ),
        throwsA(
          isA<BlindRelayCryptoException>().having(
            (e) => e.code,
            'code',
            'envelope_expired',
          ),
        ),
      );

      // Tampered ciphertext fails signature check
      final badCt = BlindRelayEnvelope(
        version: env.version,
        id: env.id,
        senderId: env.senderId,
        recipientId: env.recipientId,
        createdAtUnix: env.createdAtUnix,
        expiresAtUnix: env.expiresAtUnix,
        ephemeralX25519Pub: env.ephemeralX25519Pub,
        salt: env.salt,
        nonce: env.nonce,
        ciphertext: Uint8List.fromList(env.ciphertext)..[0] ^= 0xff,
        signature: env.signature,
      );
      expect(
        () => BlindRelayCrypto.openEnvelope(
          recipient: hub,
          expectedSender: peer.publicIdentity,
          envelope: badCt,
          now: now,
        ),
        throwsA(
          isA<BlindRelayCryptoException>().having(
            (e) => e.code,
            'code',
            'invalid_signature',
          ),
        ),
      );

      // Wrong recipient
      expect(
        () => BlindRelayCrypto.openEnvelope(
          recipient: peer,
          expectedSender: peer.publicIdentity,
          envelope: env,
          now: now,
        ),
        throwsA(
          isA<BlindRelayCryptoException>().having(
            (e) => e.code,
            'code',
            'recipient_mismatch',
          ),
        ),
      );

      // Wrong expected sender
      final other = BlindRelayCrypto.generateIdentity('other-peer');
      expect(
        () => BlindRelayCrypto.openEnvelope(
          recipient: hub,
          expectedSender: other.publicIdentity,
          envelope: env,
          now: now,
        ),
        throwsA(
          isA<BlindRelayCryptoException>().having(
            (e) => e.code,
            'code',
            'sender_mismatch',
          ),
        ),
      );
    });

    test('parsePublicIdentityJson refuses bundles carrying private keys', () {
      final privateBundle = jsonEncode(
        hub.toIdentityFileJson(includePrivate: true),
      );
      expect(
        () => BlindRelayCrypto.parsePublicIdentityJson(privateBundle),
        throwsA(
          isA<BlindRelayCryptoException>().having(
            (e) => e.code,
            'code',
            'invalid_identity',
          ),
        ),
      );

      final publicBundle = jsonEncode(
        hub.toIdentityFileJson(includePrivate: false),
      );
      final parsed = BlindRelayCrypto.parsePublicIdentityJson(publicBundle);
      expect(parsed.id, hub.id);
      expect(parsed.signPub, hub.signPub);
      expect(parsed.boxPub, hub.boxPub);

      // Full private round-trip via parseIdentityJson
      final parsedPriv = BlindRelayCrypto.parseIdentityJson(privateBundle);
      expect(parsedPriv.id, hub.id);
      expect(parsedPriv.signSeed, hub.signSeed);
      expect(parsedPriv.boxPriv, hub.boxPriv);
    });
  });
}
