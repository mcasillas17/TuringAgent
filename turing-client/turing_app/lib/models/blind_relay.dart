import 'dart:convert';
import 'dart:math';
import 'dart:typed_data';

import '../networking/blind_relay_crypto.dart';
import '../networking/tls_config.dart';

/// Connectivity state of the MOB-002 blind-relay client transport, mirroring
/// Go's `blindrelay.ConnectionState`.
enum BlindRelayConnectionState {
  unknown,
  connected,
  degraded,
  outage,
  revoked,
}

/// Snapshot of blind-relay transport health and envelope counters.
class BlindRelayStatus {
  const BlindRelayStatus({
    this.state = BlindRelayConnectionState.unknown,
    this.consecutiveFailures = 0,
    this.lastSuccessAt,
    this.lastErrorAt,
    this.lastErrorCode = '',
    this.nextRetryAt,
    this.currentBackoff = Duration.zero,
    this.envelopesSent = 0,
    this.envelopesReceived = 0,
  });

  final BlindRelayConnectionState state;
  final int consecutiveFailures;
  final DateTime? lastSuccessAt;
  final DateTime? lastErrorAt;
  final String lastErrorCode;
  final DateTime? nextRetryAt;
  final Duration currentBackoff;
  final int envelopesSent;
  final int envelopesReceived;

  bool get isHealthy => state == BlindRelayConnectionState.connected;

  bool get needsBanner =>
      state == BlindRelayConnectionState.degraded ||
      state == BlindRelayConnectionState.outage ||
      state == BlindRelayConnectionState.revoked;

  BlindRelayStatus copyWith({
    BlindRelayConnectionState? state,
    int? consecutiveFailures,
    DateTime? lastSuccessAt,
    DateTime? lastErrorAt,
    String? lastErrorCode,
    DateTime? nextRetryAt,
    bool clearNextRetryAt = false,
    Duration? currentBackoff,
    int? envelopesSent,
    int? envelopesReceived,
  }) {
    return BlindRelayStatus(
      state: state ?? this.state,
      consecutiveFailures: consecutiveFailures ?? this.consecutiveFailures,
      lastSuccessAt: lastSuccessAt ?? this.lastSuccessAt,
      lastErrorAt: lastErrorAt ?? this.lastErrorAt,
      lastErrorCode: lastErrorCode ?? this.lastErrorCode,
      nextRetryAt: clearNextRetryAt ? null : (nextRetryAt ?? this.nextRetryAt),
      currentBackoff: currentBackoff ?? this.currentBackoff,
      envelopesSent: envelopesSent ?? this.envelopesSent,
      envelopesReceived: envelopesReceived ?? this.envelopesReceived,
    );
  }

  @override
  bool operator ==(Object other) {
    return other is BlindRelayStatus &&
        other.state == state &&
        other.consecutiveFailures == consecutiveFailures &&
        other.lastSuccessAt == lastSuccessAt &&
        other.lastErrorAt == lastErrorAt &&
        other.lastErrorCode == lastErrorCode &&
        other.nextRetryAt == nextRetryAt &&
        other.currentBackoff == currentBackoff &&
        other.envelopesSent == envelopesSent &&
        other.envelopesReceived == envelopesReceived;
  }

  @override
  int get hashCode => Object.hash(
    state,
    consecutiveFailures,
    lastSuccessAt,
    lastErrorAt,
    lastErrorCode,
    nextRetryAt,
    currentBackoff,
    envelopesSent,
    envelopesReceived,
  );
}

/// Persisted MOB-002 blind-relay client configuration held exclusively in
/// platform secure storage (`BlindRelayStorage`).
///
/// Private key fields (`peerEd25519SeedBase64`, `peerX25519PrivateBase64`)
/// never leave this device and must never be logged or displayed.
class BlindRelayConfig {
  const BlindRelayConfig({
    required this.enabled,
    required this.relayUrl,
    required this.hubId,
    required this.hubEd25519PublicBase64,
    required this.hubX25519PublicBase64,
    required this.peerId,
    required this.peerEd25519SeedBase64,
    required this.peerEd25519PublicBase64,
    required this.peerX25519PrivateBase64,
    required this.peerX25519PublicBase64,
    this.maxPayloadBytes = BlindRelayCrypto.defaultMaxPayloadBytes,
    this.envelopeTtlSeconds = 60,
    this.tlsConfig,
  });

  final bool enabled;
  final String relayUrl;
  final String hubId;
  final String hubEd25519PublicBase64;
  final String hubX25519PublicBase64;
  final String peerId;
  final String peerEd25519SeedBase64;
  final String peerEd25519PublicBase64;
  final String peerX25519PrivateBase64;
  final String peerX25519PublicBase64;
  final int maxPayloadBytes;
  final int envelopeTtlSeconds;
  final TuringTlsConfig? tlsConfig;

  /// Validates the relay URL: `https://` is required for non-loopback hosts,
  /// and `http://` is permitted only for explicit loopback testing.
  static Uri validateRelayUrl(
    String rawUrl, {
    bool allowInsecureLoopback = false,
  }) {
    final trimmed = rawUrl.trim().replaceFirst(RegExp(r'/+$'), '');
    if (trimmed.isEmpty) {
      throw const FormatException('Enter your blind relay HTTPS URL.');
    }
    final uri = Uri.tryParse(trimmed);
    if (uri == null ||
        !uri.hasScheme ||
        (uri.scheme != 'https' && uri.scheme != 'http') ||
        uri.host.isEmpty) {
      throw const FormatException(
        'Relay URL must start with https:// (e.g. https://relay.example.com).',
      );
    }
    if (uri.scheme == 'http') {
      if (!allowInsecureLoopback || !TuringTlsConfig.isLoopbackHost(uri.host)) {
        throw const FormatException(
          'Blind relay URL must use https:// (cleartext HTTP is restricted to '
          'explicit loopback testing).',
        );
      }
    }
    return uri;
  }

  /// Generates a fresh on-device peer identity for a given [peerId].
  static BlindRelayIdentity generatePeerIdentity(
    String peerId, [
    Random? random,
  ]) {
    return BlindRelayCrypto.generateIdentity(peerId.trim(), random);
  }

  /// Validates all fields and returns a normalized copy.
  static BlindRelayConfig parseAndValidate({
    required bool enabled,
    required String relayUrl,
    required String hubId,
    required String hubEd25519PublicBase64,
    required String hubX25519PublicBase64,
    required String peerId,
    required String peerEd25519SeedBase64,
    required String peerEd25519PublicBase64,
    required String peerX25519PrivateBase64,
    required String peerX25519PublicBase64,
    int maxPayloadBytes = BlindRelayCrypto.defaultMaxPayloadBytes,
    int envelopeTtlSeconds = 60,
    TuringTlsConfig? tlsConfig,
    bool allowInsecureLoopback = false,
  }) {
    final canonicalUrl = validateRelayUrl(
      relayUrl,
      allowInsecureLoopback: allowInsecureLoopback,
    ).toString();
    final trimmedHubId = hubId.trim();
    final trimmedPeerId = peerId.trim();
    try {
      BlindRelayCrypto.validateActorId(trimmedHubId);
      BlindRelayCrypto.validateActorId(trimmedPeerId);
    } on BlindRelayCryptoException catch (e) {
      throw FormatException(e.message);
    }
    if (trimmedHubId == trimmedPeerId) {
      throw const FormatException('Peer ID and Hub ID must differ.');
    }

    final Uint8List hubEdPub;
    final Uint8List hubXPub;
    final Uint8List peerEdSeed;
    final Uint8List peerEdPub;
    final Uint8List peerXPriv;
    final Uint8List peerXPub;
    try {
      hubEdPub = BlindRelayCrypto.parseBase64Key(
        hubEd25519PublicBase64,
        expectedLength: 32,
        label: 'Hub Ed25519 public key',
      );
      hubXPub = BlindRelayCrypto.parseBase64Key(
        hubX25519PublicBase64,
        expectedLength: 32,
        label: 'Hub X25519 public key',
      );
      peerEdSeed = BlindRelayCrypto.parseBase64Key(
        peerEd25519SeedBase64,
        expectedLength: 32,
        label: 'Peer Ed25519 private seed',
      );
      peerEdPub = BlindRelayCrypto.parseBase64Key(
        peerEd25519PublicBase64,
        expectedLength: 32,
        label: 'Peer Ed25519 public key',
      );
      peerXPriv = BlindRelayCrypto.parseBase64Key(
        peerX25519PrivateBase64,
        expectedLength: 32,
        label: 'Peer X25519 private key',
      );
      peerXPub = BlindRelayCrypto.parseBase64Key(
        peerX25519PublicBase64,
        expectedLength: 32,
        label: 'Peer X25519 public key',
      );
    } on BlindRelayCryptoException catch (e) {
      throw FormatException(e.message);
    }

    if (maxPayloadBytes < BlindRelayCrypto.minTunnelPayloadBytes ||
        maxPayloadBytes > BlindRelayCrypto.hardMaxPayloadBytes) {
      throw FormatException(
        'Max payload bytes must be between '
        '${BlindRelayCrypto.minTunnelPayloadBytes} and '
        '${BlindRelayCrypto.hardMaxPayloadBytes}.',
      );
    }
    if (envelopeTtlSeconds < 5 || envelopeTtlSeconds > 300) {
      throw const FormatException(
        'Envelope TTL must be between 5 and 300 seconds.',
      );
    }

    final validatedTls = tlsConfig == null || tlsConfig.isEmpty
        ? null
        : TuringTlsConfig.parseAndValidate(
            trustedCaPem: tlsConfig.trustedCaPem,
            certificateFingerprintSha256:
                tlsConfig.certificateFingerprintSha256,
          );

    return BlindRelayConfig(
      enabled: enabled,
      relayUrl: canonicalUrl,
      hubId: trimmedHubId,
      hubEd25519PublicBase64: base64Encode(hubEdPub),
      hubX25519PublicBase64: base64Encode(hubXPub),
      peerId: trimmedPeerId,
      peerEd25519SeedBase64: base64Encode(peerEdSeed),
      peerEd25519PublicBase64: base64Encode(peerEdPub),
      peerX25519PrivateBase64: base64Encode(peerXPriv),
      peerX25519PublicBase64: base64Encode(peerXPub),
      maxPayloadBytes: maxPayloadBytes,
      envelopeTtlSeconds: envelopeTtlSeconds,
      tlsConfig: validatedTls,
    );
  }

  BlindRelayIdentity toPeerIdentity() => BlindRelayIdentity(
    id: peerId,
    signSeed: Uint8List.fromList(base64Decode(peerEd25519SeedBase64)),
    signPub: Uint8List.fromList(base64Decode(peerEd25519PublicBase64)),
    boxPriv: Uint8List.fromList(base64Decode(peerX25519PrivateBase64)),
    boxPub: Uint8List.fromList(base64Decode(peerX25519PublicBase64)),
  );

  BlindRelayPublicIdentity toHubPublicIdentity() => BlindRelayPublicIdentity(
    id: hubId,
    signPub: Uint8List.fromList(base64Decode(hubEd25519PublicBase64)),
    boxPub: Uint8List.fromList(base64Decode(hubX25519PublicBase64)),
  );

  String get peerKeyFingerprint => toPeerIdentity().keyFingerprint;

  String get hubKeyFingerprint => toHubPublicIdentity().keyFingerprint;

  /// Exports a public-only JSON peer entry compatible with the home hub's
  /// `TURING_BLIND_RELAY_PEERS_FILE` (`allowed_targets: ["grpc"]`).
  /// Private keys are NEVER included.
  String exportPeerConfigJson() => toPeerIdentity().exportPeerConfigJson();

  Map<String, Object?> toJson() => {
    'v': 1,
    'enabled': enabled,
    'relayUrl': relayUrl,
    'hubId': hubId,
    'hubEd25519Public': hubEd25519PublicBase64,
    'hubX25519Public': hubX25519PublicBase64,
    'peerId': peerId,
    'peerEd25519Seed': peerEd25519SeedBase64,
    'peerEd25519Public': peerEd25519PublicBase64,
    'peerX25519Private': peerX25519PrivateBase64,
    'peerX25519Public': peerX25519PublicBase64,
    'maxPayloadBytes': maxPayloadBytes,
    'envelopeTtlSeconds': envelopeTtlSeconds,
    if (tlsConfig != null && !tlsConfig!.isEmpty) ...{
      if (tlsConfig!.hasCustomCa) 'tlsCaPem': tlsConfig!.trustedCaPem,
      if (tlsConfig!.hasFingerprintPin)
        'tlsFingerprintSha256': tlsConfig!.certificateFingerprintSha256,
    },
  };

  static BlindRelayConfig? tryParseJson(String raw) {
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! Map<String, dynamic>) return null;
      final enabled = decoded['enabled'];
      final relayUrl = decoded['relayUrl'];
      final hubId = decoded['hubId'];
      final hubEdPub = decoded['hubEd25519Public'];
      final hubXPub = decoded['hubX25519Public'];
      final peerId = decoded['peerId'];
      final peerEdSeed = decoded['peerEd25519Seed'];
      final peerEdPub = decoded['peerEd25519Public'];
      final peerXPriv = decoded['peerX25519Private'];
      final peerXPub = decoded['peerX25519Public'];
      if (enabled is! bool ||
          relayUrl is! String ||
          hubId is! String ||
          hubEdPub is! String ||
          hubXPub is! String ||
          peerId is! String ||
          peerEdSeed is! String ||
          peerEdPub is! String ||
          peerXPriv is! String ||
          peerXPub is! String) {
        return null;
      }
      final maxPayload =
          decoded['maxPayloadBytes'] is int
              ? decoded['maxPayloadBytes'] as int
              : BlindRelayCrypto.defaultMaxPayloadBytes;
      final ttlSec =
          decoded['envelopeTtlSeconds'] is int
              ? decoded['envelopeTtlSeconds'] as int
              : 60;
      final caPem = decoded['tlsCaPem'] as String?;
      final pin = decoded['tlsFingerprintSha256'] as String?;
      final tls = TuringTlsConfig.parseAndValidate(
        trustedCaPem: caPem,
        certificateFingerprintSha256: pin,
      );
      return parseAndValidate(
        enabled: enabled,
        relayUrl: relayUrl,
        hubId: hubId,
        hubEd25519PublicBase64: hubEdPub,
        hubX25519PublicBase64: hubXPub,
        peerId: peerId,
        peerEd25519SeedBase64: peerEdSeed,
        peerEd25519PublicBase64: peerEdPub,
        peerX25519PrivateBase64: peerXPriv,
        peerX25519PublicBase64: peerXPub,
        maxPayloadBytes: maxPayload,
        envelopeTtlSeconds: ttlSec,
        tlsConfig: tls,
        // Allow loopback URLs that were explicitly saved in tests.
        allowInsecureLoopback: true,
      );
    } catch (_) {
      return null;
    }
  }

  @override
  bool operator ==(Object other) {
    return other is BlindRelayConfig &&
        other.enabled == enabled &&
        other.relayUrl == relayUrl &&
        other.hubId == hubId &&
        other.hubEd25519PublicBase64 == hubEd25519PublicBase64 &&
        other.hubX25519PublicBase64 == hubX25519PublicBase64 &&
        other.peerId == peerId &&
        other.peerEd25519SeedBase64 == peerEd25519SeedBase64 &&
        other.peerEd25519PublicBase64 == peerEd25519PublicBase64 &&
        other.peerX25519PrivateBase64 == peerX25519PrivateBase64 &&
        other.peerX25519PublicBase64 == peerX25519PublicBase64 &&
        other.maxPayloadBytes == maxPayloadBytes &&
        other.envelopeTtlSeconds == envelopeTtlSeconds &&
        other.tlsConfig == tlsConfig;
  }

  @override
  int get hashCode => Object.hash(
    enabled,
    relayUrl,
    hubId,
    hubEd25519PublicBase64,
    hubX25519PublicBase64,
    peerId,
    peerEd25519SeedBase64,
    peerEd25519PublicBase64,
    peerX25519PrivateBase64,
    peerX25519PublicBase64,
    maxPayloadBytes,
    envelopeTtlSeconds,
    tlsConfig,
  );
}
