import 'dart:convert';
import 'dart:typed_data';

enum DeviceStatus { active, revoked, unknown }

enum DeviceScope {
  read(
    label: 'Read',
    description: 'Read conversations, messages, events, and workspace status.',
  ),
  chat(
    label: 'Chat',
    description: 'Send messages, create/manage sessions, and cancel runs.',
  ),
  approvals(
    label: 'Approvals',
    description: 'Approve or deny tool requests and delegated egress consent.',
  ),
  workspace(
    label: 'Workspace',
    description: 'Change skills, memory, integrations, MCPs, and automations.',
  ),
  devicesManage(
    label: 'Manage devices',
    description: 'Create pairing challenges and revoke paired devices.',
  ),
  unknown(
    label: 'Unknown',
    description: 'A scope introduced by a newer backend.',
  );

  const DeviceScope({required this.label, required this.description});

  final String label;
  final String description;

  /// Scopes selectable when pairing a new device.
  static const List<DeviceScope> assignable = [
    read,
    chat,
    approvals,
    workspace,
    devicesManage,
  ];

  /// Least-privilege default scopes for a new remote device.
  static const List<DeviceScope> defaults = [read, chat, approvals];
}

class PairedDevice {
  const PairedDevice({
    required this.deviceId,
    required this.displayName,
    required this.publicKeyFingerprint,
    required this.scopes,
    required this.status,
    required this.createdAt,
    this.lastSeenAt,
    this.revokedAt,
    this.revokedReason = '',
  });

  final String deviceId;
  final String displayName;
  final String publicKeyFingerprint;
  final List<DeviceScope> scopes;
  final DeviceStatus status;
  final DateTime createdAt;
  final DateTime? lastSeenAt;
  final DateTime? revokedAt;
  final String revokedReason;

  bool get isActive => status == DeviceStatus.active;
  bool get isRevoked => status == DeviceStatus.revoked;

  String get shortFingerprint {
    if (publicKeyFingerprint.length <= 16) return publicKeyFingerprint;
    return '${publicKeyFingerprint.substring(0, 16)}…';
  }
}

class DevicePairingChallenge {
  const DevicePairingChallenge({
    required this.challengeId,
    required this.pairingCode,
    required this.challengeNonce,
    required this.displayName,
    required this.scopes,
    required this.expiresAt,
  });

  final String challengeId;
  final String pairingCode;
  final Uint8List challengeNonce;
  final String displayName;
  final List<DeviceScope> scopes;
  final DateTime expiresAt;

  String get challengeNonceBase64Url =>
      base64Url.encode(challengeNonce).replaceAll('=', '');
}

/// Result of `DeviceService.CompletePairing`: the registered device metadata
/// and its initial short-lived scoped bearer token.
class PairedDeviceCredential {
  const PairedDeviceCredential({
    required this.device,
    required this.accessToken,
    required this.tokenExpiresAt,
    required this.tokenId,
  });

  final PairedDevice device;
  final String accessToken;
  final DateTime tokenExpiresAt;
  final String tokenId;
}

/// Single-use refresh challenge returned by
/// `DeviceService.RequestTokenRefreshChallenge`.
class DeviceTokenRefreshChallenge {
  const DeviceTokenRefreshChallenge({
    required this.challengeId,
    required this.challengeNonce,
    required this.expiresAt,
  });

  final String challengeId;
  final Uint8List challengeNonce;
  final DateTime expiresAt;
}

/// Fresh short-lived bearer token minted by `DeviceService.RefreshDeviceToken`.
class RefreshedDeviceToken {
  const RefreshedDeviceToken({
    required this.accessToken,
    required this.tokenExpiresAt,
    required this.tokenId,
    required this.scopes,
  });

  final String accessToken;
  final DateTime tokenExpiresAt;
  final String tokenId;
  final List<DeviceScope> scopes;
}

/// Local paired-device cryptographic identity persisted in platform secure
/// storage. Contains the device's 32-byte Ed25519 seed; never log or render
/// [privateKeySeedBase64].
class PairedDeviceIdentity {
  const PairedDeviceIdentity({
    required this.deviceId,
    required this.displayName,
    required this.privateKeySeedBase64,
    required this.publicKeyBase64,
    required this.publicKeyFingerprint,
    required this.scopes,
    required this.tokenId,
    this.tokenExpiresAt,
    this.backendUrl,
  });

  final String deviceId;
  final String displayName;
  final String privateKeySeedBase64;
  final String publicKeyBase64;
  final String publicKeyFingerprint;
  final List<DeviceScope> scopes;
  final String tokenId;
  final DateTime? tokenExpiresAt;

  /// Canonical hub URL this device keypair was paired with, so switching to
  /// another hub manually never sends this keypair's refresh challenge there.
  final String? backendUrl;

  Uint8List get privateKeySeed =>
      Uint8List.fromList(base64Decode(privateKeySeedBase64));

  Uint8List get publicKey => Uint8List.fromList(base64Decode(publicKeyBase64));

  String get shortFingerprint {
    if (publicKeyFingerprint.length <= 16) return publicKeyFingerprint;
    return '${publicKeyFingerprint.substring(0, 16)}…';
  }

  PairedDeviceIdentity withRefreshedToken({
    required String tokenId,
    required DateTime tokenExpiresAt,
    List<DeviceScope>? scopes,
  }) {
    return PairedDeviceIdentity(
      deviceId: deviceId,
      displayName: displayName,
      privateKeySeedBase64: privateKeySeedBase64,
      publicKeyBase64: publicKeyBase64,
      publicKeyFingerprint: publicKeyFingerprint,
      scopes: scopes ?? this.scopes,
      tokenId: tokenId,
      tokenExpiresAt: tokenExpiresAt.toUtc(),
      backendUrl: backendUrl,
    );
  }

  Map<String, Object?> toJson() => {
    'v': 1,
    'deviceId': deviceId,
    'displayName': displayName,
    'privateKeySeed': privateKeySeedBase64,
    'publicKey': publicKeyBase64,
    'publicKeyFingerprint': publicKeyFingerprint,
    'scopes': scopes.map((s) => s.name).toList(growable: false),
    'tokenId': tokenId,
    if (tokenExpiresAt != null)
      'tokenExpiresAt': tokenExpiresAt!.toUtc().toIso8601String(),
    if (backendUrl != null && backendUrl!.trim().isNotEmpty)
      'backendUrl': backendUrl!.trim(),
  };

  static PairedDeviceIdentity? tryParseJson(String raw) {
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) return null;
      final deviceId = decoded['deviceId'];
      final displayName = decoded['displayName'];
      final seed = decoded['privateKeySeed'];
      final pubKey = decoded['publicKey'];
      final fingerprint = decoded['publicKeyFingerprint'];
      final tokenId = decoded['tokenId'];
      if (deviceId is! String ||
          deviceId.isEmpty ||
          displayName is! String ||
          seed is! String ||
          pubKey is! String ||
          fingerprint is! String ||
          tokenId is! String) {
        return null;
      }
      final seedBytes = base64Decode(seed);
      final pubBytes = base64Decode(pubKey);
      if (seedBytes.length != 32 || pubBytes.length != 32) return null;
      final rawScopes = decoded['scopes'];
      final scopes = <DeviceScope>[];
      if (rawScopes is List) {
        for (final entry in rawScopes) {
          if (entry is String) {
            final match = DeviceScope.values.where((s) => s.name == entry);
            if (match.isNotEmpty) scopes.add(match.first);
          }
        }
      }
      final rawExpires = decoded['tokenExpiresAt'];
      final expiresAt = rawExpires is String
          ? DateTime.tryParse(rawExpires)?.toUtc()
          : null;
      final rawBackendUrl = decoded['backendUrl'];
      final backendUrl =
          rawBackendUrl is String && rawBackendUrl.trim().isNotEmpty
          ? rawBackendUrl.trim()
          : null;
      return PairedDeviceIdentity(
        deviceId: deviceId,
        displayName: displayName,
        privateKeySeedBase64: seed,
        publicKeyBase64: pubKey,
        publicKeyFingerprint: fingerprint,
        scopes: List.unmodifiable(scopes),
        tokenId: tokenId,
        tokenExpiresAt: expiresAt,
        backendUrl: backendUrl,
      );
    } catch (_) {
      return null;
    }
  }
}

/// Portable JSON bundle transferred out-of-band from the desktop hub to a
/// mobile device during SEC-001 pairing.
class DevicePairingBundle {
  const DevicePairingBundle({
    required this.challengeId,
    required this.pairingCode,
    required this.challengeNonce,
    this.backendUrl,
    this.displayName,
    this.tlsCaPem,
    this.tlsFingerprintSha256,
  });

  final String challengeId;
  final String pairingCode;
  final Uint8List challengeNonce;
  final String? backendUrl;
  final String? displayName;
  final String? tlsCaPem;
  final String? tlsFingerprintSha256;

  String get challengeNonceBase64Url =>
      base64Url.encode(challengeNonce).replaceAll('=', '');

  String toJsonString() {
    final map = <String, Object?>{
      'v': 1,
      if (backendUrl != null && backendUrl!.trim().isNotEmpty)
        'backendUrl': backendUrl!.trim(),
      'challengeId': challengeId,
      'pairingCode': pairingCode,
      'challengeNonce': challengeNonceBase64Url,
      if (displayName != null && displayName!.trim().isNotEmpty)
        'displayName': displayName!.trim(),
      if (tlsCaPem != null && tlsCaPem!.trim().isNotEmpty)
        'tlsCaPem': tlsCaPem!.trim(),
      if (tlsFingerprintSha256 != null &&
          tlsFingerprintSha256!.trim().isNotEmpty)
        'tlsFingerprintSha256': tlsFingerprintSha256!.trim(),
    };
    return jsonEncode(map);
  }

  /// Decodes a 32-byte base64url (padded or unpadded) pairing nonce.
  static Uint8List decodeNonceBase64Url(String raw) {
    final cleaned = raw.trim();
    if (cleaned.isEmpty) {
      throw const FormatException('Challenge nonce is required.');
    }
    try {
      final bytes = base64Url.decode(base64Url.normalize(cleaned));
      if (bytes.length != 32) {
        throw const FormatException(
          'Challenge nonce must decode to 32 bytes.',
        );
      }
      return Uint8List.fromList(bytes);
    } on FormatException {
      rethrow;
    } catch (_) {
      throw const FormatException('Challenge nonce is not valid base64url.');
    }
  }

  /// Parses a JSON pairing bundle pasted by the user.
  static DevicePairingBundle parseJsonString(String raw) {
    final dynamic decoded;
    try {
      decoded = jsonDecode(raw.trim());
    } catch (_) {
      throw const FormatException('Pairing bundle must be valid JSON.');
    }
    if (decoded is! Map<String, dynamic>) {
      throw const FormatException('Pairing bundle must be a JSON object.');
    }
    final challengeId = (decoded['challengeId'] as String?)?.trim() ?? '';
    final pairingCode = (decoded['pairingCode'] as String?)?.trim() ?? '';
    final nonceStr = (decoded['challengeNonce'] as String?)?.trim() ?? '';
    if (challengeId.isEmpty || pairingCode.isEmpty || nonceStr.isEmpty) {
      throw const FormatException(
        'Pairing bundle must include challengeId, pairingCode, and challengeNonce.',
      );
    }
    final nonce = decodeNonceBase64Url(nonceStr);
    final backendUrl = (decoded['backendUrl'] as String?)?.trim();
    final displayName = (decoded['displayName'] as String?)?.trim();
    final tlsCaPem = (decoded['tlsCaPem'] as String?)?.trim();
    final tlsFingerprint = (decoded['tlsFingerprintSha256'] as String?)?.trim();
    return DevicePairingBundle(
      challengeId: challengeId,
      pairingCode: pairingCode,
      challengeNonce: nonce,
      backendUrl: backendUrl != null && backendUrl.isNotEmpty
          ? backendUrl
          : null,
      displayName: displayName != null && displayName.isNotEmpty
          ? displayName
          : null,
      tlsCaPem: tlsCaPem != null && tlsCaPem.isNotEmpty ? tlsCaPem : null,
      tlsFingerprintSha256:
          tlsFingerprint != null && tlsFingerprint.isNotEmpty
          ? tlsFingerprint
          : null,
    );
  }
}
