import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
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
  group('Ed25519 RFC 8032 §7.1 vectors', () {
    test('TEST 1 (empty message)', () {
      final seed = _hex(
        '9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60',
      );
      final expectedPub =
          'd75a980182b10ab7d54bfed3c964073a0ee172f3daa62325af021a68f707511a';
      final expectedSig =
          'e5564300c360ac729086e2cc806e828a84877f1eb8e5d974d873e06522490155'
          '5fb8821590a33bacc61e39701cf9b46bd25bf5f0595bbe24655141438e7a100b';

      final kp = Ed25519.fromSeed(seed);
      expect(_toHex(kp.publicKey), expectedPub);

      final sig = Ed25519.sign(seed: kp.seed, message: const []);
      expect(_toHex(sig), expectedSig);
      expect(
        Ed25519.verify(publicKey: kp.publicKey, message: const [], signature: sig),
        isTrue,
      );
    });

    test('TEST 2 (1-byte message 0x72)', () {
      final seed = _hex(
        '4ccd089b28ff96da9db6c346ec114e0f5b8a319f35aba624da8cf6ed4fb8a6fb',
      );
      final expectedPub =
          '3d4017c3e843895a92b70aa74d1b7ebc9c982ccf2ec4968cc0cd55f12af4660c';
      final expectedSig =
          '92a009a9f0d4cab8720e820b5f642540a2b27b5416503f8fb3762223ebdb69da'
          '085ac1e43e15996e458f3613d0f11d8c387b2eaeb4302aeeb00d291612bb0c00';

      final kp = Ed25519.fromSeed(seed);
      expect(_toHex(kp.publicKey), expectedPub);

      final sig = Ed25519.sign(seed: kp.seed, message: const [0x72]);
      expect(_toHex(sig), expectedSig);
      expect(
        Ed25519.verify(
          publicKey: kp.publicKey,
          message: const [0x72],
          signature: sig,
        ),
        isTrue,
      );
    });

    test('TEST 3 (2-byte message 0xaf82)', () {
      final seed = _hex(
        'c5aa8df43f9f837bedb7442f31dcb7b166d38535076f094b85ce3a2e0b4458f7',
      );
      final expectedPub =
          'fc51cd8e6218a1a38da47ed00230f0580816ed13ba3303ac5deb911548908025';
      final expectedSig =
          '6291d657deec24024827e69c3abe01a30ce548a284743a445e3680d7db5ac3ac'
          '18ff9b538d16f290ae67f760984dc6594a7c15e9716ed28dc027beceea1ec40a';

      final kp = Ed25519.fromSeed(seed);
      expect(_toHex(kp.publicKey), expectedPub);

      final sig = Ed25519.sign(seed: kp.seed, message: const [0xaf, 0x82]);
      expect(_toHex(sig), expectedSig);
      expect(
        Ed25519.verify(
          publicKey: kp.publicKey,
          message: const [0xaf, 0x82],
          signature: sig,
        ),
        isTrue,
      );
    });
  });

  group('SEC-001 Go crypto/ed25519 transcript parity', () {
    test('pairing and refresh transcripts match Go orchestrator signatures', () {
      final seed = _hex(
        '9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60',
      );
      final kp = Ed25519.fromSeed(seed);
      final nonce = Uint8List.fromList(List.generate(32, (i) => i + 1));

      expect(
        kp.fingerprintHex,
        '21fe31dfa154a261626bf854046fd2271b7bed4b6abe45aa58877ef47f9721b9',
      );

      final pairPayload = Ed25519.devicePairingSignPayload(
        challengeId: 'dch_vec_01',
        nonce: nonce,
        publicKey: kp.publicKey,
      );
      final pairSig = Ed25519.sign(seed: kp.seed, message: pairPayload);
      expect(
        _toHex(pairSig),
        '6c69a56e218474a6e1622f04ca945bdc9f29ef4e867c13be5933c32690f6e446'
        'ee6ee214f1e3ca9026ada5d61edd1ed2c1874944a186d606e673cbde42acf30d',
      );
      expect(
        Ed25519.verify(
          publicKey: kp.publicKey,
          message: pairPayload,
          signature: pairSig,
        ),
        isTrue,
      );

      final refreshPayload = Ed25519.deviceRefreshSignPayload(
        deviceId: 'dev_vec_01',
        challengeId: 'rch_vec_01',
        nonce: nonce,
        publicKey: kp.publicKey,
      );
      final refreshSig = Ed25519.sign(seed: kp.seed, message: refreshPayload);
      expect(
        _toHex(refreshSig),
        '20ca64fd2ca1d647c997ba1e528581436fa141456c50ac7d5327d97d706a4ea6'
        '0a060fd06ab6e6012fe229963313c263dfb6181090634567bf623325f8637a06',
      );
      expect(
        Ed25519.verify(
          publicKey: kp.publicKey,
          message: refreshPayload,
          signature: refreshSig,
        ),
        isTrue,
      );

      // Cross-domain signature must fail verification.
      expect(
        Ed25519.verify(
          publicKey: kp.publicKey,
          message: pairPayload,
          signature: refreshSig,
        ),
        isFalse,
      );
    });

    test('random keypairs sign and reject tampered messages or signatures', () {
      final kp = Ed25519.generateKeyPair();
      final other = Ed25519.generateKeyPair();
      final msg = Uint8List.fromList('hello turing mobile'.codeUnits);
      final sig = Ed25519.sign(seed: kp.seed, message: msg);

      expect(
        Ed25519.verify(publicKey: kp.publicKey, message: msg, signature: sig),
        isTrue,
      );
      expect(
        Ed25519.verify(publicKey: other.publicKey, message: msg, signature: sig),
        isFalse,
      );

      final tamperedMsg = Uint8List.fromList(msg)..[0] ^= 1;
      expect(
        Ed25519.verify(
          publicKey: kp.publicKey,
          message: tamperedMsg,
          signature: sig,
        ),
        isFalse,
      );

      final tamperedSig = Uint8List.fromList(sig)..[63] ^= 1;
      expect(
        Ed25519.verify(
          publicKey: kp.publicKey,
          message: msg,
          signature: tamperedSig,
        ),
        isFalse,
      );
    });
  });
}
