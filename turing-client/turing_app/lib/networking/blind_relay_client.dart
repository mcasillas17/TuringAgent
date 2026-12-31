import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:isolate';
import 'dart:math';
import 'dart:typed_data';

import 'package:crypto/crypto.dart';
import 'package:flutter/foundation.dart';
import 'package:grpc/grpc.dart' as grpc;

import '../models/blind_relay.dart';
import 'blind_relay_crypto.dart';
import 'tls_config.dart';

/// HTTP-level rejection returned by the blind relay server.
class BlindRelayHttpException implements Exception {
  const BlindRelayHttpException({
    required this.statusCode,
    required this.code,
    required this.message,
  });

  final int statusCode;
  final String code;
  final String message;

  bool get isRevoked => code == 'actor_revoked' || code == 'actor_expired';

  @override
  String toString() =>
      'BlindRelayHttpException(HTTP $statusCode $code: $message)';
}

/// Fail-closed per-envelope verification, decryption, or replay error.
class BlindRelayEnvelopeRejectException implements Exception {
  const BlindRelayEnvelopeRejectException({
    required this.envelopeId,
    required this.senderId,
    required this.code,
    required this.message,
  });

  final String envelopeId;
  final String senderId;
  final String code;
  final String message;

  @override
  String toString() =>
      'BlindRelayEnvelopeRejectException($envelopeId, $code): $message';
}

/// Decrypted and locally verified message returned by [BlindRelayClient.receive].
class BlindRelayReceivedMessage {
  const BlindRelayReceivedMessage({
    required this.envelopeId,
    required this.senderId,
    required this.createdAtUnix,
    required this.expiresAtUnix,
    required this.plaintext,
  });

  final String envelopeId;
  final String senderId;
  final int createdAtUnix;
  final int expiresAtUnix;
  final Uint8List plaintext;
}

/// Result of one [BlindRelayClient.receive] poll, preserving both accepted
/// messages and fail-closed per-envelope rejections.
class BlindRelayReceiveBatch {
  const BlindRelayReceiveBatch({
    required this.messages,
    this.rejections = const [],
  });

  final List<BlindRelayReceivedMessage> messages;
  final List<Object> rejections;
}

/// Bounded, partitioned, fail-closed recipient replay guard matching Go's
/// `blindrelay.ReplayGuard`. Expired markers are pruned before enforcing
/// capacity; live unexpired markers are never evicted.
class BlindRelayReplayGuard {
  BlindRelayReplayGuard({
    int maxEntries = defaultMaxEntries,
    int? maxPerSender,
  }) : _maxTotal = maxEntries <= 0 ? defaultMaxEntries : maxEntries,
       _maxPerSender = _resolvePerSender(
         maxEntries <= 0 ? defaultMaxEntries : maxEntries,
         maxPerSender,
       );

  static const int defaultMaxEntries = 4096;

  final int _maxTotal;
  final int _maxPerSender;
  final Map<String, _ReplayEntry> _entries = {};
  final Map<String, int> _perSender = {};

  static int _resolvePerSender(int maxTotal, int? requested) {
    if (requested != null && requested > 0 && requested <= maxTotal) {
      return requested;
    }
    final quarter = maxTotal ~/ 4;
    return quarter < 1 ? maxTotal : quarter;
  }

  /// Throws [BlindRelayCryptoException] with `envelope_replayed` if
  /// `(senderId, envelopeId)` was already seen, or `replay_capacity` if full.
  void checkAndRecord({
    required String senderId,
    required String envelopeId,
    required int expiresAtUnix,
    DateTime? now,
  }) {
    final nowUnix =
        (now ?? DateTime.now()).toUtc().millisecondsSinceEpoch ~/ 1000;
    final composite = '$senderId\x00$envelopeId';
    final existing = _entries[composite];
    if (existing != null && existing.expiresAtUnix >= nowUnix) {
      throw const BlindRelayCryptoException(
        'envelope_replayed',
        'Blind relay envelope was already processed.',
      );
    }

    if (_entries.length >= _maxTotal ||
        (_perSender[senderId] ?? 0) >= _maxPerSender) {
      final expiredKeys = <String>[];
      _entries.forEach((key, entry) {
        if (entry.expiresAtUnix < nowUnix) {
          expiredKeys.add(key);
        }
      });
      for (final key in expiredKeys) {
        final removed = _entries.remove(key);
        if (removed != null) {
          final nextCount = (_perSender[removed.senderId] ?? 1) - 1;
          if (nextCount <= 0) {
            _perSender.remove(removed.senderId);
          } else {
            _perSender[removed.senderId] = nextCount;
          }
        }
      }
    }

    if (_entries.length >= _maxTotal ||
        (_perSender[senderId] ?? 0) >= _maxPerSender) {
      throw const BlindRelayCryptoException(
        'replay_capacity',
        'Blind relay replay guard capacity reached.',
      );
    }

    if (existing != null) {
      // Replacing an expired entry for the same composite key.
      _entries[composite] = _ReplayEntry(
        senderId: senderId,
        expiresAtUnix: expiresAtUnix,
      );
      return;
    }

    _entries[composite] = _ReplayEntry(
      senderId: senderId,
      expiresAtUnix: expiresAtUnix,
    );
    _perSender[senderId] = (_perSender[senderId] ?? 0) + 1;
  }
}

class _ReplayEntry {
  const _ReplayEntry({required this.senderId, required this.expiresAtUnix});

  final String senderId;
  final int expiresAtUnix;
}

/// Native Dart MOB-002 blind-relay client exchanging opaque E2E-encrypted
/// envelopes with a paired home Turing hub over hardened HTTPS.
///
/// Security invariants:
/// - Plaintext never leaves the device unencrypted; every request is sealed
///   with ephemeral X25519 + HKDF-SHA256 + AES-256-GCM and signed with Ed25519.
/// - Non-loopback URLs require `https://`, optional CA PEM / SHA-256 leaf cert
///   pinning is honored without ever disabling TLS verification, proxies are
///   disabled (`DIRECT`), HTTP redirects are refused, and `Origin` is never
///   sent.
/// - Responses are verified for hub sender identity, local expiry, Ed25519
///   signature, AEAD tag, and fail-closed local replay protection before
///   explicit `DELETE /v1/envelopes/{id}` cleanup.
/// - Concurrent unary gRPC calls share one coalesced response poller keyed by
///   `request_id` so responses are never lost or cross-delivered.
class BlindRelayClient {
  BlindRelayClient({
    required String baseUrl,
    required BlindRelayIdentity identity,
    required this.hubIdentity,
    this.maxPayloadBytes = BlindRelayCrypto.defaultMaxPayloadBytes,
    this.envelopeTtl = BlindRelayCrypto.defaultEnvelopeTtl,
    this.pollInterval = const Duration(milliseconds: 250),
    this.requestTimeout = const Duration(seconds: 25),
    this.httpTimeout = const Duration(seconds: 20),
    this.maxConcurrentRequests = defaultMaxConcurrentRequests,
    this.minBackoff = const Duration(seconds: 1),
    this.maxBackoff = const Duration(seconds: 60),
    this.outageThreshold = 3,
    bool allowInsecureLoopback = false,
    bool offloadCrypto = true,
    TuringTlsConfig? tlsConfig,
    BlindRelayReplayGuard? replayGuard,
    HttpClient? httpClient,
    DateTime Function()? clock,
    Random? random,
  }) : _peer = identity,
       _replayGuard = replayGuard ?? BlindRelayReplayGuard(),
       _clock = clock ?? _utcNow,
       _random = random ?? Random.secure(),
       _ownsHttpClient = httpClient == null,
       _useIsolateCrypto = offloadCrypto && random == null {
    _peer.validate();
    hubIdentity.validate();
    if (_peer.id == hubIdentity.id) {
      throw const BlindRelayCryptoException(
        'invalid_identity',
        'Peer ID and Hub ID must differ.',
      );
    }
    final uri = BlindRelayConfig.validateRelayUrl(
      baseUrl,
      allowInsecureLoopback: allowInsecureLoopback,
    );
    _baseUri = uri;
    _httpClient = httpClient ?? _buildHardenedHttpClient(uri, tlsConfig, _clock);
  }

  factory BlindRelayClient.fromConfig(
    BlindRelayConfig config, {
    bool allowInsecureLoopback = false,
    bool offloadCrypto = true,
    Duration pollInterval = const Duration(milliseconds: 250),
    Duration requestTimeout = const Duration(seconds: 25),
    Duration httpTimeout = const Duration(seconds: 20),
    HttpClient? httpClient,
    DateTime Function()? clock,
  }) {
    return BlindRelayClient(
      baseUrl: config.relayUrl,
      identity: config.toPeerIdentity(),
      hubIdentity: config.toHubPublicIdentity(),
      maxPayloadBytes: config.maxPayloadBytes,
      envelopeTtl: Duration(seconds: config.envelopeTtlSeconds),
      pollInterval: pollInterval,
      requestTimeout: requestTimeout,
      httpTimeout: httpTimeout,
      allowInsecureLoopback: allowInsecureLoopback,
      offloadCrypto: offloadCrypto,
      tlsConfig: config.tlsConfig,
      httpClient: httpClient,
      clock: clock,
    );
  }

  static const int _maxRelayResponseBodyBytes = 4 * 1024 * 1024;
  static const int _defaultPollLimit = 16;

  /// Matches the orchestrator hub bridge's default per-peer concurrency ceiling
  /// (`MaxPerPeerCalls = 4`), preventing startup/resume bursts from triggering
  /// `hub_busy` rejections.
  static const int defaultMaxConcurrentRequests = 4;

  final BlindRelayIdentity _peer;
  final BlindRelayPublicIdentity hubIdentity;
  final int maxPayloadBytes;
  final Duration envelopeTtl;
  final Duration pollInterval;
  final Duration requestTimeout;
  final Duration httpTimeout;
  final int maxConcurrentRequests;
  final Duration minBackoff;
  final Duration maxBackoff;
  final int outageThreshold;
  final BlindRelayReplayGuard _replayGuard;
  final DateTime Function() _clock;
  final Random _random;
  final bool _ownsHttpClient;
  final bool _useIsolateCrypto;

  late final Uri _baseUri;
  late final HttpClient _httpClient;
  _BlindRelayCryptoWorker? _cryptoWorker;

  final ValueNotifier<BlindRelayStatus> _status = ValueNotifier(
    const BlindRelayStatus(),
  );

  final Map<String, Completer<BlindRelayGrpcTunnelResponse>> _pending = {};
  int _inFlightRequests = 0;
  final List<Completer<void>> _slotWaiters = [];
  bool _pollLoopRunning = false;
  Timer? _pollWakeTimer;
  Completer<void>? _pollWakeCompleter;
  bool _closed = false;

  static DateTime _utcNow() => DateTime.now().toUtc();

  ValueListenable<BlindRelayStatus> get statusListenable => _status;

  BlindRelayStatus get status => _status.value;

  static HttpClient _buildHardenedHttpClient(
    Uri uri,
    TuringTlsConfig? tlsConfig,
    DateTime Function() clock,
  ) {
    HttpClient client;
    if (uri.scheme == 'https' && tlsConfig != null && !tlsConfig.isEmpty) {
      final validated = TuringTlsConfig.parseAndValidate(
        trustedCaPem: tlsConfig.trustedCaPem,
        certificateFingerprintSha256: tlsConfig.certificateFingerprintSha256,
      )!;
      if (validated.hasFingerprintPin) {
        final expectedHex = validated.certificateFingerprintSha256!;
        final ctx = SecurityContext(withTrustedRoots: false);
        client = HttpClient(context: ctx);
        client.badCertificateCallback =
            (X509Certificate cert, String host, int port) {
              if (host.toLowerCase() != uri.host.toLowerCase()) {
                return false;
              }
              final expectedPort = uri.hasPort ? uri.port : 443;
              if (port != expectedPort) return false;
              final now = clock().toUtc();
              if (now.isBefore(cert.startValidity.toUtc()) ||
                  now.isAfter(cert.endValidity.toUtc())) {
                return false;
              }
              final actualHex = sha256.convert(cert.der).toString();
              return _constantTimeStringEquals(actualHex, expectedHex);
            };
      } else {
        final ctx = SecurityContext(withTrustedRoots: false)
          ..setTrustedCertificatesBytes(utf8.encode(validated.trustedCaPem!));
        client = HttpClient(context: ctx);
      }
    } else {
      client = HttpClient();
    }
    client.findProxy = (_) => 'DIRECT';
    client.connectionTimeout = const Duration(seconds: 10);
    client.idleTimeout = const Duration(seconds: 30);
    return client;
  }

  static bool _constantTimeStringEquals(String a, String b) {
    if (a.length != b.length) return false;
    var diff = 0;
    for (var i = 0; i < a.length; i++) {
      diff |= a.codeUnitAt(i) ^ b.codeUnitAt(i);
    }
    return diff == 0;
  }

  /// Seals [plaintext] E2E to [recipient] and uploads only the opaque envelope.
  Future<BlindRelayEnvelope> send({
    required BlindRelayPublicIdentity recipient,
    required List<int> plaintext,
    Duration? ttl,
  }) async {
    _checkNotClosed();
    final effectiveTtl = ttl ?? envelopeTtl;
    final now = _clock();
    final env = _useIsolateCrypto
        ? await _worker().seal(
            sender: _peer,
            recipient: recipient,
            plaintext: plaintext is Uint8List
                ? plaintext
                : Uint8List.fromList(plaintext),
            ttlSeconds: effectiveTtl.inSeconds,
            nowMillisUtc: now.toUtc().millisecondsSinceEpoch,
          )
        : BlindRelayCrypto.sealEnvelope(
            sender: _peer,
            recipient: recipient,
            plaintext: plaintext,
            ttl: effectiveTtl,
            now: now,
            random: _random,
          );
    final body = utf8.encode(jsonEncode(env.toJson()));
    await _doSigned('POST', '/v1/envelopes', body: body);
    _recordSuccess(sentDelta: 1);
    _wakePoller();
    return env;
  }

  /// Polls the blind relay, verifies each envelope's sender, expiry, Ed25519
  /// signature, AEAD tag, and local replay guard, and explicitly deletes each
  /// handled envelope from the relay.
  Future<BlindRelayReceiveBatch> receive({
    Map<String, BlindRelayPublicIdentity>? allowedSenders,
    int limit = _defaultPollLimit,
  }) async {
    _checkNotClosed();
    final senders = allowedSenders ?? {hubIdentity.id: hubIdentity};
    final path = limit > 0
        ? '/v1/envelopes/poll?limit=$limit'
        : '/v1/envelopes/poll';
    final Uint8List raw;
    try {
      raw = await _doSigned('GET', path);
    } on BlindRelayHttpException catch (err) {
      if (err.statusCode >= 400 && err.statusCode < 500 && !err.isRevoked) {
        _recordFailure(err.code, revoked: false);
      }
      rethrow;
    }

    final dynamic decoded;
    try {
      decoded = jsonDecode(utf8.decode(raw));
    } catch (_) {
      _recordFailure('malformed_response', revoked: false);
      throw const BlindRelayCryptoException(
        'malformed_response',
        'Could not decode blind relay poll response JSON.',
      );
    }
    if (decoded is! Map<String, dynamic> || decoded['envelopes'] is! List) {
      _recordFailure('malformed_response', revoked: false);
      throw const BlindRelayCryptoException(
        'malformed_response',
        'Blind relay poll response is missing envelopes list.',
      );
    }

    final now = _clock();
    final messages = <BlindRelayReceivedMessage>[];
    final rejections = <Object>[];

    Future<void> safeDelete(String envId) async {
      if (_closed) return;
      try {
        await deleteEnvelope(envId);
      } on BlindRelayHttpException catch (err) {
        if (err.statusCode == HttpStatus.notFound) return;
        rejections.add(err);
      } catch (err) {
        if (!_closed) {
          rejections.add(err);
        }
      }
    }

    for (final item in decoded['envelopes'] as List<dynamic>) {
      if (_closed) break;
      if (item is! Map<String, dynamic>) {
        rejections.add(
          const BlindRelayCryptoException(
            'invalid_envelope',
            'Non-object entry in poll response.',
          ),
        );
        continue;
      }
      final BlindRelayEnvelope env;
      try {
        env = BlindRelayEnvelope.fromJson(item);
      } on BlindRelayCryptoException catch (err) {
        rejections.add(err);
        continue;
      }
      final sender = senders[env.senderId];
      if (sender == null) {
        rejections.add(
          BlindRelayEnvelopeRejectException(
            envelopeId: env.id,
            senderId: env.senderId,
            code: 'sender_mismatch',
            message: 'Envelope sender is not in allowed peer set.',
          ),
        );
        await safeDelete(env.id);
        continue;
      }
      final Uint8List plaintext;
      try {
        plaintext = _useIsolateCrypto
            ? await _worker().open(
                recipient: _peer,
                expectedSender: sender,
                envelope: env,
                nowMillisUtc: now.toUtc().millisecondsSinceEpoch,
              )
            : BlindRelayCrypto.openEnvelope(
                recipient: _peer,
                expectedSender: sender,
                envelope: env,
                now: now,
              );
      } on BlindRelayCryptoException catch (err) {
        rejections.add(
          BlindRelayEnvelopeRejectException(
            envelopeId: env.id,
            senderId: env.senderId,
            code: err.code,
            message: err.message,
          ),
        );
        await safeDelete(env.id);
        continue;
      }
      try {
        _replayGuard.checkAndRecord(
          senderId: env.senderId,
          envelopeId: env.id,
          expiresAtUnix: env.expiresAtUnix,
          now: now,
        );
      } on BlindRelayCryptoException catch (err) {
        rejections.add(
          BlindRelayEnvelopeRejectException(
            envelopeId: env.id,
            senderId: env.senderId,
            code: err.code,
            message: err.message,
          ),
        );
        if (err.code == 'envelope_replayed') {
          await safeDelete(env.id);
        }
        continue;
      }

      await safeDelete(env.id);
      messages.add(
        BlindRelayReceivedMessage(
          envelopeId: env.id,
          senderId: env.senderId,
          createdAtUnix: env.createdAtUnix,
          expiresAtUnix: env.expiresAtUnix,
          plaintext: plaintext,
        ),
      );
    }

    _recordSuccess(recvDelta: messages.length);
    return BlindRelayReceiveBatch(messages: messages, rejections: rejections);
  }

  /// Explicitly removes one envelope from the blind relay.
  Future<void> deleteEnvelope(String envelopeId) async {
    _checkNotClosed();
    BlindRelayCrypto.validateEnvelopeId(envelopeId);
    await _doSigned('DELETE', '/v1/envelopes/$envelopeId');
  }

  /// Sends one E2E-encrypted unary public gRPC request through the blind relay
  /// and awaits the matching hub response envelope keyed by `request_id`.
  ///
  /// Relay-layer failures (including `actor_revoked`, `actor_expired`, and
  /// relay HTTP 401) are surfaced as `UNAVAILABLE` with explicit relay status
  /// in [statusListenable] — reserving gRPC `UNAUTHENTICATED` strictly for
  /// decrypted hub responses so SEC-001 paired-device auth state is never
  /// falsely marked revoked by a relay-layer issue.
  Future<BlindRelayGrpcTunnelResponse> invokeUnaryGrpc({
    required String fullMethod,
    required List<int> requestBody,
    Map<String, String> metadata = const {},
    Duration? timeout,
  }) async {
    _checkNotClosed();
    if (status.state == BlindRelayConnectionState.revoked) {
      throw const grpc.GrpcError.unavailable(
        'This device\'s blind-relay access was revoked or expired.',
      );
    }

    final requestId = BlindRelayTunnel.generateRequestId(_random);
    final Uint8List tunnelBytes;
    try {
      tunnelBytes = BlindRelayTunnel.encodeGrpcRequest(
        requestId: requestId,
        fullMethod: fullMethod,
        body: requestBody,
        metadata: metadata,
        maxRelayPayloadBytes: maxPayloadBytes,
      );
    } on BlindRelayCryptoException catch (err) {
      if (err.code == 'payload_too_large') {
        throw grpc.GrpcError.resourceExhausted(err.message);
      }
      throw grpc.GrpcError.permissionDenied(err.message);
    }

    final effectiveTimeout = timeout ?? requestTimeout;
    final deadline = DateTime.now().add(effectiveTimeout);

    await _acquireRequestSlot(deadline);
    try {
      final completer = Completer<BlindRelayGrpcTunnelResponse>();
      // Prevent uncaught zone errors if close() or revocation fails _pending
      // while `await send(...)` is still in flight.
      completer.future.ignore();
      _pending[requestId] = completer;

      final sendRemaining = deadline.difference(DateTime.now());
      if (sendRemaining <= Duration.zero) {
        _pending.remove(requestId);
        throw const grpc.GrpcError.deadlineExceeded(
          'Timed out waiting for blind relay concurrency slot.',
        );
      }

      try {
        await send(
          recipient: hubIdentity,
          plaintext: tunnelBytes,
        ).timeout(sendRemaining);
      } on BlindRelayHttpException catch (err) {
        _pending.remove(requestId);
        throw _mapRelayHttpError(err);
      } on BlindRelayCryptoException catch (err) {
        _pending.remove(requestId);
        throw grpc.GrpcError.invalidArgument(err.message);
      } on TimeoutException {
        _pending.remove(requestId);
        throw const grpc.GrpcError.unavailable(
          'Private relay send timed out.',
        );
      } catch (err) {
        _pending.remove(requestId);
        throw grpc.GrpcError.unavailable('Private relay unavailable: $err');
      }

      _ensurePollLoop();

      final remaining = deadline.difference(DateTime.now());
      try {
        return await completer.future.timeout(
          remaining > Duration.zero ? remaining : const Duration(milliseconds: 1),
        );
      } on TimeoutException {
        _pending.remove(requestId);
        final current = status;
        if (current.state == BlindRelayConnectionState.revoked) {
          throw const grpc.GrpcError.unavailable(
            'This device\'s blind-relay access was revoked or expired.',
          );
        }
        if (current.state == BlindRelayConnectionState.outage ||
            current.state == BlindRelayConnectionState.degraded) {
          throw grpc.GrpcError.unavailable(
            'Private relay unreachable (${current.lastErrorCode.isEmpty ? "outage" : current.lastErrorCode}).',
          );
        }
        throw const grpc.GrpcError.deadlineExceeded(
          'Timed out waiting for home hub response via blind relay.',
        );
      }
    } finally {
      _releaseRequestSlot();
    }
  }

  Future<void> _acquireRequestSlot(DateTime deadline) async {
    final limit = maxConcurrentRequests < 1 ? 1 : maxConcurrentRequests;
    while (_inFlightRequests >= limit) {
      _checkNotClosed();
      final remaining = deadline.difference(DateTime.now());
      if (remaining <= Duration.zero) {
        throw const grpc.GrpcError.deadlineExceeded(
          'Timed out waiting for blind relay concurrency slot.',
        );
      }
      final waiter = Completer<void>();
      waiter.future.ignore();
      _slotWaiters.add(waiter);
      try {
        await waiter.future.timeout(remaining);
      } on TimeoutException {
        _slotWaiters.remove(waiter);
        throw const grpc.GrpcError.deadlineExceeded(
          'Timed out waiting for blind relay concurrency slot.',
        );
      }
    }
    _checkNotClosed();
    _inFlightRequests++;
  }

  void _releaseRequestSlot() {
    if (_inFlightRequests > 0) {
      _inFlightRequests--;
    }
    if (_slotWaiters.isNotEmpty) {
      final next = _slotWaiters.removeAt(0);
      if (!next.isCompleted) {
        next.complete();
      }
    }
  }

  /// Actively probes the blind relay (`GET /v1/envelopes/poll?limit=1`) to
  /// refresh [status] (for example when the user taps Retry on an outage
  /// banner) and immediately wakes any sleeping poll backoff.
  Future<BlindRelayStatus> probeRelay() async {
    _checkNotClosed();
    try {
      final batch = await receive(limit: 1);
      _dispatchReceivedMessages(batch.messages);
      _wakePoller();
    } catch (_) {
      // Status has already been updated by receive/_doSigned.
    }
    return status;
  }

  void _ensurePollLoop() {
    if (_closed || _pending.isEmpty) return;
    if (_pollLoopRunning) {
      _wakePoller();
      return;
    }
    _pollLoopRunning = true;
    unawaited(_runPollLoop());
  }

  void _wakePoller() {
    _pollWakeTimer?.cancel();
    _pollWakeTimer = null;
    final completer = _pollWakeCompleter;
    _pollWakeCompleter = null;
    if (completer != null && !completer.isCompleted) {
      completer.complete();
    }
  }

  Future<void> _sleepInterruptible(Duration duration) {
    final completer = Completer<void>();
    _pollWakeCompleter = completer;
    _pollWakeTimer?.cancel();
    _pollWakeTimer = Timer(duration, () {
      _pollWakeTimer = null;
      if (identical(_pollWakeCompleter, completer)) {
        _pollWakeCompleter = null;
      }
      if (!completer.isCompleted) {
        completer.complete();
      }
    });
    return completer.future;
  }

  Future<void> _runPollLoop() async {
    try {
      while (!_closed && _pending.isNotEmpty) {
        try {
          final batch = await receive(limit: _defaultPollLimit);
          _dispatchReceivedMessages(batch.messages);
        } on BlindRelayHttpException catch (err) {
          if (err.isRevoked) {
            _failAllPending(
              grpc.GrpcError.unavailable(
                'This device\'s blind-relay access was revoked or expired (${err.code}).',
              ),
            );
            return;
          }
        } catch (_) {
          // Transient poll failures update status/backoff; wait until retry or timeout.
        }
        if (_closed || _pending.isEmpty) return;
        final current = status;
        var wait = pollInterval;
        if (current.currentBackoff > wait) {
          wait = current.currentBackoff;
        }
        await _sleepInterruptible(wait);
      }
    } finally {
      _pollLoopRunning = false;
      if (!_closed && _pending.isNotEmpty) {
        _ensurePollLoop();
      }
    }
  }

  void _dispatchReceivedMessages(List<BlindRelayReceivedMessage> messages) {
    for (final msg in messages) {
      final BlindRelayGrpcTunnelResponse resp;
      try {
        // Accept inbound hub responses up to HardMaxPayloadBytes so raising
        // the hub/relay payload ceiling never drops responses on default clients.
        resp = BlindRelayTunnel.decodeGrpcResponse(
          msg.plaintext,
          maxRelayPayloadBytes: BlindRelayCrypto.hardMaxPayloadBytes,
        );
      } on BlindRelayCryptoException catch (err) {
        final reqId = BlindRelayTunnel.extractPartialResponseRequestId(
          msg.plaintext,
        );
        if (reqId != null) {
          final waiting = _pending.remove(reqId);
          if (waiting != null && !waiting.isCompleted) {
            waiting.completeError(
              err.code == 'payload_too_large'
                  ? grpc.GrpcError.resourceExhausted(err.message)
                  : grpc.GrpcError.dataLoss(err.message),
            );
          }
        }
        continue;
      }
      final completer = _pending.remove(resp.requestId);
      if (completer != null && !completer.isCompleted) {
        completer.complete(resp);
      }
    }
  }

  void _failAllPending(Object error) {
    final waiting = Map<String, Completer<BlindRelayGrpcTunnelResponse>>.of(
      _pending,
    );
    _pending.clear();
    for (final completer in waiting.values) {
      if (!completer.isCompleted) {
        completer.completeError(error);
      }
    }
  }

  grpc.GrpcError _mapRelayHttpError(BlindRelayHttpException err) {
    if (err.isRevoked) {
      return grpc.GrpcError.unavailable(
        'This device\'s blind-relay access was revoked or expired (${err.code}).',
      );
    }
    if (err.statusCode == HttpStatus.unauthorized) {
      return grpc.GrpcError.unavailable(
        'Private blind relay authentication failed (${err.code}).',
      );
    }
    if (err.statusCode == HttpStatus.requestEntityTooLarge) {
      return grpc.GrpcError.resourceExhausted(
        'Blind relay rejected oversized envelope (${err.code}).',
      );
    }
    if (err.statusCode == HttpStatus.tooManyRequests) {
      // Queue backpressure is transient availability, NOT an oversized payload.
      return grpc.GrpcError.unavailable(
        'Blind relay queue is full (${err.code}).',
      );
    }
    if (err.statusCode == HttpStatus.forbidden) {
      return grpc.GrpcError.permissionDenied(
        'Blind relay refused route (${err.code}).',
      );
    }
    return grpc.GrpcError.unavailable(
      'Blind relay request failed (HTTP ${err.statusCode} ${err.code}).',
    );
  }

  Future<Uint8List> _doSigned(
    String method,
    String pathAndQuery, {
    List<int> body = const [],
  }) async {
    final targetUri = _resolvePathAndQuery(pathAndQuery);
    final reqUriString = _requestUriString(targetUri);
    final now = _clock();
    final authHeaders = _useIsolateCrypto
        ? await _worker().signHttp(
            method: method,
            pathAndQuery: reqUriString,
            identity: _peer,
            body: body is Uint8List ? body : Uint8List.fromList(body),
            nowMillisUtc: now.toUtc().millisecondsSinceEpoch,
          )
        : BlindRelayCrypto.signHttpRequest(
            method: method,
            pathAndQuery: reqUriString,
            identity: _peer,
            body: body,
            now: now,
            random: _random,
          );

    HttpClientRequest? req;
    try {
      final (resp, raw) = await () async {
        final opened = await _httpClient.openUrl(method, targetUri);
        req = opened;
        opened.followRedirects = false;
        opened.maxRedirects = 0;
        if (body.isNotEmpty) {
          opened.headers.set(
            HttpHeaders.contentTypeHeader,
            'application/json; charset=utf-8',
          );
          opened.contentLength = body.length;
        }
        authHeaders.forEach((k, v) => opened.headers.set(k, v));
        if (body.isNotEmpty) {
          opened.add(body);
        }
        final response = await opened.close();
        final bytes = await _readBoundedResponse(response);
        return (response, bytes);
      }().timeout(httpTimeout);

      if (resp.statusCode >= 300 && resp.statusCode < 400) {
        _recordFailure('redirect_refused', revoked: false);
        throw BlindRelayHttpException(
          statusCode: resp.statusCode,
          code: 'redirect_refused',
          message: 'Blind relay client refuses HTTP redirects.',
        );
      }
      if (resp.statusCode < 200 || resp.statusCode >= 300) {
        var code = 'http_${resp.statusCode}';
        var message = '';
        try {
          final decoded = jsonDecode(utf8.decode(raw));
          if (decoded is Map<String, dynamic>) {
            if (decoded['error'] is String &&
                (decoded['error'] as String).isNotEmpty) {
              code = decoded['error'] as String;
            }
            if (decoded['message'] is String) {
              message = decoded['message'] as String;
            }
          }
        } catch (_) {}
        final isRevoked = code == 'actor_revoked' || code == 'actor_expired';
        if (isRevoked || resp.statusCode >= 500) {
          _recordFailure(code, revoked: isRevoked);
        }
        throw BlindRelayHttpException(
          statusCode: resp.statusCode,
          code: code,
          message: message,
        );
      }
      return raw;
    } on TimeoutException {
      req?.abort();
      _recordFailure('transport_timeout', revoked: false);
      rethrow;
    } on BlindRelayHttpException {
      rethrow;
    } on BlindRelayCryptoException catch (err) {
      _recordFailure(err.code, revoked: false);
      rethrow;
    } catch (_) {
      req?.abort();
      _recordFailure('transport_error', revoked: false);
      rethrow;
    }
  }

  Uri _resolvePathAndQuery(String pathAndQuery) {
    final baseStr = _baseUri.toString().replaceFirst(RegExp(r'/+$'), '');
    return Uri.parse('$baseStr$pathAndQuery');
  }

  String _requestUriString(Uri uri) {
    final path = uri.path.isEmpty ? '/' : uri.path;
    return uri.hasQuery ? '$path?${uri.query}' : path;
  }

  Future<Uint8List> _readBoundedResponse(HttpClientResponse resp) async {
    final builder = BytesBuilder(copy: false);
    await for (final chunk in resp) {
      if (builder.length + chunk.length > _maxRelayResponseBodyBytes) {
        throw const BlindRelayCryptoException(
          'response_too_large',
          'Blind relay response exceeds maximum size.',
        );
      }
      builder.add(chunk);
    }
    return builder.takeBytes();
  }

  void _recordSuccess({int sentDelta = 0, int recvDelta = 0}) {
    final now = _clock().toUtc();
    final cur = _status.value;
    _status.value = cur.copyWith(
      state: BlindRelayConnectionState.connected,
      consecutiveFailures: 0,
      lastSuccessAt: now,
      lastErrorCode: '',
      clearNextRetryAt: true,
      currentBackoff: Duration.zero,
      envelopesSent: cur.envelopesSent + sentDelta,
      envelopesReceived: cur.envelopesReceived + recvDelta,
    );
  }

  void _recordFailure(String code, {required bool revoked}) {
    final now = _clock().toUtc();
    final cur = _status.value;
    final failures = cur.consecutiveFailures + 1;
    final Duration backoff;
    final BlindRelayConnectionState nextState;
    if (revoked) {
      nextState = BlindRelayConnectionState.revoked;
      backoff = maxBackoff;
    } else {
      if (cur.currentBackoff <= Duration.zero) {
        backoff = minBackoff;
      } else {
        final doubled = cur.currentBackoff * 2;
        backoff = doubled > maxBackoff ? maxBackoff : doubled;
      }
      nextState = failures >= outageThreshold
          ? BlindRelayConnectionState.outage
          : BlindRelayConnectionState.degraded;
    }
    _status.value = cur.copyWith(
      state: nextState,
      consecutiveFailures: failures,
      lastErrorAt: now,
      lastErrorCode: code,
      nextRetryAt: now.add(backoff),
      currentBackoff: backoff,
    );
  }

  void _checkNotClosed() {
    if (_closed) {
      throw grpc.GrpcError.unavailable('Blind relay client has been closed.');
    }
  }

  _BlindRelayCryptoWorker _worker() {
    _checkNotClosed();
    return _cryptoWorker ??= _BlindRelayCryptoWorker();
  }

  Future<void> close() async {
    if (_closed) return;
    _closed = true;
    _wakePoller();
    final waiters = List<Completer<void>>.of(_slotWaiters);
    _slotWaiters.clear();
    for (final waiter in waiters) {
      if (!waiter.isCompleted) {
        waiter.completeError(
          const grpc.GrpcError.cancelled('Blind relay client shut down.'),
        );
      }
    }
    _failAllPending(
      const grpc.GrpcError.cancelled('Blind relay client shut down.'),
    );
    _cryptoWorker?.close();
    _cryptoWorker = null;
    if (_ownsHttpClient) {
      _httpClient.close(force: true);
    }
    _status.dispose();
  }
}

/// Long-lived background Dart isolate offloading pure-Dart X25519, Ed25519,
/// HKDF-SHA256, and AES-256-GCM operations off the Flutter UI thread.
class _BlindRelayCryptoWorker {
  Isolate? _isolate;
  SendPort? _sendPort;
  ReceivePort? _receivePort;
  Completer<SendPort>? _readyCompleter;
  Future<SendPort>? _starting;
  int _nextId = 1;
  bool _closed = false;
  final Map<int, Completer<Object?>> _inflight = {};

  Future<SendPort> _ensureStarted() {
    if (_closed) {
      return Future.error(
        const grpc.GrpcError.cancelled('Blind relay crypto worker closed.'),
      );
    }
    if (_sendPort != null) return Future.value(_sendPort!);
    return _starting ??= _spawn();
  }

  Future<SendPort> _spawn() async {
    final ready = Completer<SendPort>();
    ready.future.ignore();
    _readyCompleter = ready;
    final port = ReceivePort();
    _receivePort = port;
    port.listen((dynamic message) {
      if (message is SendPort) {
        _sendPort = message;
        if (!ready.isCompleted) ready.complete(message);
        return;
      }
      if (message is Map<String, Object?>) {
        final id = message['id'] as int?;
        if (id == null) return;
        final completer = _inflight.remove(id);
        if (completer == null || completer.isCompleted) return;
        final errCode = message['errCode'] as String?;
        if (errCode != null) {
          completer.completeError(
            BlindRelayCryptoException(
              errCode,
              (message['errMessage'] as String?) ?? errCode,
            ),
          );
          return;
        }
        completer.complete(message['result']);
      }
    });
    final spawned = await Isolate.spawn(
      _cryptoIsolateEntry,
      port.sendPort,
      debugName: 'turing-blind-relay-crypto',
    );
    if (_closed) {
      spawned.kill(priority: Isolate.immediate);
      port.close();
      throw const grpc.GrpcError.cancelled('Blind relay crypto worker closed.');
    }
    _isolate = spawned;
    return ready.future;
  }

  Future<Object?> _call(String op, Map<String, Object?> args) async {
    final sendPort = await _ensureStarted();
    if (_closed) {
      throw const grpc.GrpcError.cancelled('Blind relay crypto worker closed.');
    }
    final id = _nextId++;
    final completer = Completer<Object?>();
    completer.future.ignore();
    _inflight[id] = completer;
    sendPort.send(<String, Object?>{'id': id, 'op': op, 'args': args});
    return completer.future;
  }

  Future<BlindRelayEnvelope> seal({
    required BlindRelayIdentity sender,
    required BlindRelayPublicIdentity recipient,
    required Uint8List plaintext,
    required int ttlSeconds,
    required int nowMillisUtc,
  }) async {
    final raw =
        await _call('seal', {
              'senderId': sender.id,
              'senderSignSeed': sender.signSeed,
              'senderSignPub': sender.signPub,
              'senderBoxPriv': sender.boxPriv,
              'senderBoxPub': sender.boxPub,
              'recipientId': recipient.id,
              'recipientSignPub': recipient.signPub,
              'recipientBoxPub': recipient.boxPub,
              'plaintext': plaintext,
              'ttlSeconds': ttlSeconds,
              'nowMillisUtc': nowMillisUtc,
            })
            as Map<String, Object?>;
    return BlindRelayEnvelope(
      version: raw['version'] as int,
      id: raw['id'] as String,
      senderId: raw['senderId'] as String,
      recipientId: raw['recipientId'] as String,
      createdAtUnix: raw['createdAtUnix'] as int,
      expiresAtUnix: raw['expiresAtUnix'] as int,
      ephemeralX25519Pub: raw['ephemeralX25519Pub'] as Uint8List,
      salt: raw['salt'] as Uint8List,
      nonce: raw['nonce'] as Uint8List,
      ciphertext: raw['ciphertext'] as Uint8List,
      signature: raw['signature'] as Uint8List,
    );
  }

  Future<Uint8List> open({
    required BlindRelayIdentity recipient,
    required BlindRelayPublicIdentity expectedSender,
    required BlindRelayEnvelope envelope,
    required int nowMillisUtc,
  }) async {
    final result = await _call('open', {
      'recipientId': recipient.id,
      'recipientSignSeed': recipient.signSeed,
      'recipientSignPub': recipient.signPub,
      'recipientBoxPriv': recipient.boxPriv,
      'recipientBoxPub': recipient.boxPub,
      'senderId': expectedSender.id,
      'senderSignPub': expectedSender.signPub,
      'senderBoxPub': expectedSender.boxPub,
      'envVersion': envelope.version,
      'envId': envelope.id,
      'envSenderId': envelope.senderId,
      'envRecipientId': envelope.recipientId,
      'envCreatedAtUnix': envelope.createdAtUnix,
      'envExpiresAtUnix': envelope.expiresAtUnix,
      'envEphem': envelope.ephemeralX25519Pub,
      'envSalt': envelope.salt,
      'envNonce': envelope.nonce,
      'envCiphertext': envelope.ciphertext,
      'envSignature': envelope.signature,
      'nowMillisUtc': nowMillisUtc,
    });
    return result as Uint8List;
  }

  Future<Map<String, String>> signHttp({
    required String method,
    required String pathAndQuery,
    required BlindRelayIdentity identity,
    required Uint8List body,
    required int nowMillisUtc,
  }) async {
    final result =
        await _call('signHttp', {
              'method': method,
              'pathAndQuery': pathAndQuery,
              'actorId': identity.id,
              'signSeed': identity.signSeed,
              'signPub': identity.signPub,
              'boxPriv': identity.boxPriv,
              'boxPub': identity.boxPub,
              'body': body,
              'nowMillisUtc': nowMillisUtc,
            })
            as Map<Object?, Object?>;
    return {
      for (final entry in result.entries)
        entry.key as String: entry.value as String,
    };
  }

  void close() {
    if (_closed) return;
    _closed = true;
    final ready = _readyCompleter;
    _readyCompleter = null;
    if (ready != null && !ready.isCompleted) {
      ready.completeError(
        const grpc.GrpcError.cancelled('Blind relay crypto worker closed.'),
      );
    }
    final pending = Map<int, Completer<Object?>>.of(_inflight);
    _inflight.clear();
    for (final c in pending.values) {
      if (!c.isCompleted) {
        c.completeError(
          const grpc.GrpcError.cancelled('Blind relay crypto worker closed.'),
        );
      }
    }
    _receivePort?.close();
    _receivePort = null;
    _isolate?.kill(priority: Isolate.immediate);
    _isolate = null;
    _sendPort = null;
    _starting = null;
  }
}

void _cryptoIsolateEntry(SendPort replyTo) {
  final inbox = ReceivePort();
  replyTo.send(inbox.sendPort);
  inbox.listen((dynamic rawMsg) {
    if (rawMsg is! Map<String, Object?>) return;
    final id = rawMsg['id'] as int;
    final op = rawMsg['op'] as String;
    final args = rawMsg['args'] as Map<String, Object?>;
    try {
      switch (op) {
        case 'seal':
          final sender = BlindRelayIdentity(
            id: args['senderId'] as String,
            signSeed: args['senderSignSeed'] as Uint8List,
            signPub: args['senderSignPub'] as Uint8List,
            boxPriv: args['senderBoxPriv'] as Uint8List,
            boxPub: args['senderBoxPub'] as Uint8List,
          );
          final recipient = BlindRelayPublicIdentity(
            id: args['recipientId'] as String,
            signPub: args['recipientSignPub'] as Uint8List,
            boxPub: args['recipientBoxPub'] as Uint8List,
          );
          final env = BlindRelayCrypto.sealEnvelope(
            sender: sender,
            recipient: recipient,
            plaintext: args['plaintext'] as Uint8List,
            ttl: Duration(seconds: args['ttlSeconds'] as int),
            now: DateTime.fromMillisecondsSinceEpoch(
              args['nowMillisUtc'] as int,
              isUtc: true,
            ),
          );
          replyTo.send(<String, Object?>{
            'id': id,
            'result': <String, Object?>{
              'version': env.version,
              'id': env.id,
              'senderId': env.senderId,
              'recipientId': env.recipientId,
              'createdAtUnix': env.createdAtUnix,
              'expiresAtUnix': env.expiresAtUnix,
              'ephemeralX25519Pub': env.ephemeralX25519Pub,
              'salt': env.salt,
              'nonce': env.nonce,
              'ciphertext': env.ciphertext,
              'signature': env.signature,
            },
          });
        case 'open':
          final recipient = BlindRelayIdentity(
            id: args['recipientId'] as String,
            signSeed: args['recipientSignSeed'] as Uint8List,
            signPub: args['recipientSignPub'] as Uint8List,
            boxPriv: args['recipientBoxPriv'] as Uint8List,
            boxPub: args['recipientBoxPub'] as Uint8List,
          );
          final sender = BlindRelayPublicIdentity(
            id: args['senderId'] as String,
            signPub: args['senderSignPub'] as Uint8List,
            boxPub: args['senderBoxPub'] as Uint8List,
          );
          final env = BlindRelayEnvelope(
            version: args['envVersion'] as int,
            id: args['envId'] as String,
            senderId: args['envSenderId'] as String,
            recipientId: args['envRecipientId'] as String,
            createdAtUnix: args['envCreatedAtUnix'] as int,
            expiresAtUnix: args['envExpiresAtUnix'] as int,
            ephemeralX25519Pub: args['envEphem'] as Uint8List,
            salt: args['envSalt'] as Uint8List,
            nonce: args['envNonce'] as Uint8List,
            ciphertext: args['envCiphertext'] as Uint8List,
            signature: args['envSignature'] as Uint8List,
          );
          final plaintext = BlindRelayCrypto.openEnvelope(
            recipient: recipient,
            expectedSender: sender,
            envelope: env,
            now: DateTime.fromMillisecondsSinceEpoch(
              args['nowMillisUtc'] as int,
              isUtc: true,
            ),
          );
          replyTo.send(<String, Object?>{'id': id, 'result': plaintext});
        case 'signHttp':
          final identity = BlindRelayIdentity(
            id: args['actorId'] as String,
            signSeed: args['signSeed'] as Uint8List,
            signPub: args['signPub'] as Uint8List,
            boxPriv: args['boxPriv'] as Uint8List,
            boxPub: args['boxPub'] as Uint8List,
          );
          final headers = BlindRelayCrypto.signHttpRequest(
            method: args['method'] as String,
            pathAndQuery: args['pathAndQuery'] as String,
            identity: identity,
            body: args['body'] as Uint8List,
            now: DateTime.fromMillisecondsSinceEpoch(
              args['nowMillisUtc'] as int,
              isUtc: true,
            ),
          );
          replyTo.send(<String, Object?>{'id': id, 'result': headers});
      }
    } on BlindRelayCryptoException catch (err) {
      replyTo.send(<String, Object?>{
        'id': id,
        'errCode': err.code,
        'errMessage': err.message,
      });
    } catch (err) {
      replyTo.send(<String, Object?>{
        'id': id,
        'errCode': 'crypto_worker_error',
        'errMessage': '$err',
      });
    }
  });
}
