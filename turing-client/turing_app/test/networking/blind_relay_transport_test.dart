import 'dart:async';
import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:crypto/crypto.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:turing_flutter_app/generated/turing/v1/chat.pb.dart' as chatpb;
import 'package:turing_flutter_app/generated/turing/v1/common.pb.dart'
    as commonpb;
import 'package:turing_flutter_app/generated/turing/v1/events.pb.dart'
    as eventpb;
import 'package:turing_flutter_app/generated/turing/v1/health.pb.dart'
    as healthpb;
import 'package:turing_flutter_app/generated/turing/v1/sessions.pb.dart'
    as sessionpb;
import 'package:turing_flutter_app/models/blind_relay.dart';
import 'package:turing_flutter_app/models/session_page.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';
import 'package:turing_flutter_app/networking/blind_relay_client.dart';
import 'package:turing_flutter_app/networking/blind_relay_crypto.dart';
import 'package:turing_flutter_app/networking/blind_relay_event_source.dart';
import 'package:turing_flutter_app/networking/blind_relay_grpc_channel.dart';
import 'package:turing_flutter_app/networking/device_auth_controller.dart';
import 'package:turing_flutter_app/networking/ed25519.dart';
import 'package:turing_flutter_app/networking/grpc_client.dart';
import 'package:turing_flutter_app/networking/tls_config.dart';

/// In-process HTTP blind relay + simulated home Turing hub for testing the
/// full Dart `TuringGrpcApi -> BlindRelayGrpcChannel -> BlindRelayClient` path.
class _FakeBlindRelayHarness {
  _FakeBlindRelayHarness({
    required this.hub,
    required this.peer,
    required this.onGrpcRequest,
  });

  final BlindRelayIdentity hub;
  final BlindRelayIdentity peer;
  final Future<({int code, String message, List<int> body})> Function(
    String method,
    Map<String, dynamic> headers,
    Uint8List body,
  )
  onGrpcRequest;

  late final HttpServer server;
  final List<String> rawRelayBodies = [];
  final List<BlindRelayEnvelope> peerInbox = [];
  final List<String> deletedEnvelopeIds = [];
  int? forceStatusCode;
  String? forceErrorCode;
  String? redirectLocation;
  bool keepDeletedForReplay = false;
  DateTime Function() now = () => DateTime.now().toUtc();

  String get baseUrl => 'http://127.0.0.1:${server.port}';

  Future<void> start() async {
    server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    server.listen(_handle);
  }

  Future<void> close() async {
    await server.close(force: true);
  }

  Future<void> _handle(HttpRequest req) async {
    // Relay refuses Origin headers just like Go blindrelay.Server.
    if (req.headers['origin'] != null) {
      req.response.statusCode = HttpStatus.forbidden;
      req.response.write(jsonEncode({'error': 'origin_not_allowed'}));
      await req.response.close();
      return;
    }

    final bodyBytes = await _readAll(req);

    if (redirectLocation != null) {
      req.response.statusCode = HttpStatus.found;
      req.response.headers.set(HttpHeaders.locationHeader, redirectLocation!);
      await req.response.close();
      return;
    }

    if (forceStatusCode != null) {
      req.response.statusCode = forceStatusCode!;
      req.response.headers.contentType = ContentType.json;
      req.response.write(
        jsonEncode({
          'error': forceErrorCode ?? 'forced_error',
          'message': 'simulated relay error',
        }),
      );
      await req.response.close();
      return;
    }

    // Verify Ed25519 HTTP authentication headers exactly like Go auth.go.
    final actor = req.headers.value(BlindRelayCrypto.headerActor) ?? '';
    final ts = req.headers.value(BlindRelayCrypto.headerTimestamp) ?? '';
    final nonce = req.headers.value(BlindRelayCrypto.headerNonce) ?? '';
    final sigB64 = req.headers.value(BlindRelayCrypto.headerSignature) ?? '';
    final pathAndQuery = req.uri.hasQuery
        ? '${req.uri.path}?${req.uri.query}'
        : req.uri.path;
    final transcript = BlindRelayCrypto.httpAuthTranscript(
      method: req.method,
      pathAndQuery: pathAndQuery,
      actor: actor,
      timestamp: ts,
      nonce: nonce,
      body: bodyBytes,
    );
    final validSig =
        actor == peer.id &&
        Ed25519.verify(
          publicKey: peer.signPub,
          message: transcript,
          signature: base64Decode(sigB64),
        );
    if (!validSig) {
      req.response.statusCode = HttpStatus.unauthorized;
      req.response.headers.contentType = ContentType.json;
      req.response.write(jsonEncode({'error': 'unauthorized'}));
      await req.response.close();
      return;
    }

    req.response.headers.contentType = ContentType.json;
    if (req.method == 'POST' && req.uri.path == '/v1/envelopes') {
      final rawText = utf8.decode(bodyBytes);
      rawRelayBodies.add(rawText);
      final env = BlindRelayEnvelope.fromJson(
        jsonDecode(rawText) as Map<String, dynamic>,
      );
      // Relay verifies Ed25519 signature without decryption keys.
      BlindRelayCrypto.verifyEnvelopeSignature(
        envelope: env,
        senderSignPub: peer.signPub,
      );

      // Simulate home hub decrypting, invoking local unary gRPC, and sealing reply.
      final plaintext = BlindRelayCrypto.openEnvelope(
        recipient: hub,
        expectedSender: peer.publicIdentity,
        envelope: env,
        now: now(),
      );
      final inner = jsonDecode(utf8.decode(plaintext)) as Map<String, dynamic>;
      final innerReq = inner['request'] as Map<String, dynamic>;
      final reqId = innerReq['request_id'] as String;
      final method = innerReq['method'] as String;
      final reqHeaders =
          (innerReq['headers'] as Map<String, dynamic>?) ?? const {};
      final reqBody = innerReq['body'] is String
          ? Uint8List.fromList(base64Decode(innerReq['body'] as String))
          : Uint8List(0);

      final result = await onGrpcRequest(method, reqHeaders, reqBody);
      final respDoc = <String, Object?>{
        'version': 1,
        'kind': 'response',
        'response': <String, Object?>{
          'request_id': reqId,
          'target': 'grpc',
          'grpc_code': result.code,
          if (result.message.isNotEmpty) 'grpc_message': result.message,
          if (result.body.isNotEmpty) 'body': base64Encode(result.body),
        },
      };
      final replyEnv = BlindRelayCrypto.sealEnvelope(
        sender: hub,
        recipient: peer.publicIdentity,
        plaintext: utf8.encode(jsonEncode(respDoc)),
        ttl: const Duration(seconds: 60),
        now: now(),
      );
      peerInbox.add(replyEnv);

      req.response.statusCode = HttpStatus.accepted;
      req.response.write(jsonEncode({'envelope_id': env.id, 'queued': true}));
      await req.response.close();
      return;
    }

    if (req.method == 'GET' && req.uri.path == '/v1/envelopes/poll') {
      req.response.statusCode = HttpStatus.ok;
      req.response.write(
        jsonEncode({
          'envelopes': [for (final e in peerInbox) e.toJson()],
        }),
      );
      await req.response.close();
      return;
    }

    if (req.method == 'DELETE' && req.uri.path.startsWith('/v1/envelopes/')) {
      final id = req.uri.path.substring('/v1/envelopes/'.length);
      deletedEnvelopeIds.add(id);
      if (!keepDeletedForReplay) {
        peerInbox.removeWhere((e) => e.id == id);
      }
      req.response.statusCode = HttpStatus.ok;
      req.response.write(jsonEncode({'envelope_id': id, 'deleted': true}));
      await req.response.close();
      return;
    }

    req.response.statusCode = HttpStatus.notFound;
    req.response.write(jsonEncode({'error': 'not_found'}));
    await req.response.close();
  }

  static Future<Uint8List> _readAll(HttpRequest req) async {
    final builder = BytesBuilder(copy: false);
    await for (final chunk in req) {
      builder.add(chunk);
    }
    return builder.takeBytes();
  }
}

void main() {
  group('BlindRelayClient + BlindRelayGrpcChannel end-to-end', () {
    test(
      'tunnels concurrent unary TuringGrpcApi RPCs with zero plaintext on the relay',
      () async {
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-ios-1');
        final seenMethods = <String>[];
        final seenAuthHeaders = <String>[];

        final harness = _FakeBlindRelayHarness(
          hub: hub,
          peer: peer,
          onGrpcRequest: (method, headers, body) async {
            seenMethods.add(method);
            final authList = headers['Authorization'] as List<dynamic>?;
            if (authList != null && authList.isNotEmpty) {
              seenAuthHeaders.add(authList.first as String);
            }
            if (method == '/turing.v1.HealthService/Check') {
              return (
                code: 0,
                message: '',
                body: healthpb.HealthCheckResponse(ok: true).writeToBuffer()
                    as List<int>,
              );
            }
            if (method == '/turing.v1.HealthService/Version') {
              return (
                code: 0,
                message: '',
                body: healthpb.VersionResponse(
                  version: '1.0.0-relay',
                  schemaVersion: '0059',
                ).writeToBuffer() as List<int>,
              );
            }
            if (method == '/turing.v1.SessionService/ListSessions') {
              return (
                code: 0,
                message: '',
                body: sessionpb.ListSessionsResponse(
                  sessions: [
                    sessionpb.Session(
                      sessionId: 'sess_relay_1',
                      title: 'SECRET_CONVERSATION_TITLE_9911',
                      status: 'active',
                    ),
                  ],
                ).writeToBuffer() as List<int>,
              );
            }
            return (code: grpc.StatusCode.unimplemented, message: 'unknown', body: const <int>[]);
          },
        );
        await harness.start();
        addTearDown(harness.close);

        final relayClient = BlindRelayClient(
          baseUrl: harness.baseUrl,
          identity: peer,
          hubIdentity: hub.publicIdentity,
          allowInsecureLoopback: true,
          pollInterval: const Duration(milliseconds: 20),
        );
        final channel = BlindRelayGrpcChannel(relayClient);
        final api = TuringGrpcApi(
          baseUrl: 'https://hub.private.local',
          apiKey: 'tdt_paired_mobile_token_secret',
          channel: channel,
        );
        addTearDown(() async {
          await channel.shutdown();
          await api.close();
        });

        // Fire Health check and ListSessions concurrently to verify shared
        // single-flight response multiplexing by request_id.
        final results = await Future.wait<Object>([
          api.checkHealth(),
          api.listSessionPage(),
        ]);

        final health = results[0] as BackendHealth;
        final sessions = results[1] as SessionPage;

        expect(health.ok, isTrue);
        expect(health.version, '1.0.0-relay');
        expect(health.schemaVersion, '0059');
        expect(sessions.sessions, hasLength(1));
        expect(sessions.sessions.single.sessionId, 'sess_relay_1');
        expect(
          sessions.sessions.single.title,
          'SECRET_CONVERSATION_TITLE_9911',
        );

        // Paired device bearer token arrived E2E-encrypted at the hub.
        expect(seenAuthHeaders, everyElement('Bearer tdt_paired_mobile_token_secret'));
        expect(seenMethods, contains('/turing.v1.HealthService/Check'));
        expect(seenMethods, contains('/turing.v1.SessionService/ListSessions'));

        // Zero plaintext method names, bearer tokens, or titles reached the relay!
        for (final raw in harness.rawRelayBodies) {
          expect(raw, isNot(contains('tdt_paired_mobile_token_secret')));
          expect(raw, isNot(contains('ListSessions')));
          expect(raw, isNot(contains('HealthService')));
          expect(raw, isNot(contains('SECRET_CONVERSATION_TITLE_9911')));
        }

        // Every delivered reply envelope was explicitly deleted from the relay.
        expect(harness.peerInbox, isEmpty);
        expect(harness.deletedEnvelopeIds.length, greaterThanOrEqualTo(3));
        expect(relayClient.status.state, BlindRelayConnectionState.connected);
        expect(relayClient.status.envelopesSent, greaterThanOrEqualTo(3));
        expect(relayClient.status.envelopesReceived, greaterThanOrEqualTo(3));
      },
    );

    test(
      'relay 401 and actor_revoked map to unavailable without marking SEC-001 device revoked, while decrypted hub UNAUTHENTICATED still triggers auth failure',
      () async {
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-revoked');
        final harness = _FakeBlindRelayHarness(
          hub: hub,
          peer: peer,
          onGrpcRequest: (_, _, _) async => (
            code: grpc.StatusCode.unauthenticated,
            message: 'device token revoked on hub',
            body: const <int>[],
          ),
        );
        harness.forceStatusCode = HttpStatus.forbidden;
        harness.forceErrorCode = 'actor_revoked';
        await harness.start();
        addTearDown(harness.close);

        final relayClient = BlindRelayClient(
          baseUrl: harness.baseUrl,
          identity: peer,
          hubIdentity: hub.publicIdentity,
          allowInsecureLoopback: true,
        );
        final channel = BlindRelayGrpcChannel(relayClient);
        final api = TuringGrpcApi(
          baseUrl: 'https://hub.private.local',
          apiKey: 'tdt_still_valid',
          channel: channel,
        );
        addTearDown(channel.shutdown);

        // 1. Relay actor_revoked -> relay status is revoked, error is unavailable (NOT device auth failure!).
        Object? caught;
        try {
          await api.checkHealth();
        } catch (err) {
          caught = err;
        }
        expect(
          caught,
          isA<TuringApiException>().having(
            (e) => e.code,
            'code',
            'unavailable',
          ),
        );
        expect(DeviceAuthController.isAuthFailure(caught!), isFalse);
        expect(relayClient.status.state, BlindRelayConnectionState.revoked);
        expect(relayClient.status.lastErrorCode, 'actor_revoked');

        // 2. Relay HTTP 401 (e.g. clock skew or hub not yet re-registered) -> NOT device auth failure.
        final relay401Client = BlindRelayClient(
          baseUrl: harness.baseUrl,
          identity: peer,
          hubIdentity: hub.publicIdentity,
          allowInsecureLoopback: true,
          pollInterval: const Duration(milliseconds: 15),
        );
        final channel401 = BlindRelayGrpcChannel(relay401Client);
        final api401 = TuringGrpcApi(
          baseUrl: 'https://hub.private.local',
          apiKey: 'tdt_still_valid',
          channel: channel401,
        );
        addTearDown(channel401.shutdown);

        harness.forceStatusCode = HttpStatus.unauthorized;
        harness.forceErrorCode = 'unauthorized';
        Object? err401;
        try {
          await api401.checkHealth();
        } catch (err) {
          err401 = err;
        }
        expect(DeviceAuthController.isAuthFailure(err401!), isFalse);

        // 3. Decrypted hub UNAUTHENTICATED (grpc_code == 16) IS a real SEC-001 auth failure!
        harness.forceStatusCode = null;
        Object? hubUnauth;
        try {
          await api401.checkHealth();
        } catch (err) {
          hubUnauth = err;
        }
        expect(DeviceAuthController.isAuthFailure(hubUnauth!), isTrue);
      },
    );

    test(
      'tracks degraded -> outage transitions on 503 and refuses 302 redirects',
      () async {
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-outage');
        final harness = _FakeBlindRelayHarness(
          hub: hub,
          peer: peer,
          onGrpcRequest: (_, _, _) async =>
              (code: 0, message: '', body: const <int>[]),
        );
        await harness.start();
        addTearDown(harness.close);

        final relayClient = BlindRelayClient(
          baseUrl: harness.baseUrl,
          identity: peer,
          hubIdentity: hub.publicIdentity,
          allowInsecureLoopback: true,
          minBackoff: const Duration(milliseconds: 5),
          maxBackoff: const Duration(milliseconds: 20),
          outageThreshold: 3,
        );
        addTearDown(relayClient.close);

        // 1st & 2nd 503 -> degraded; 3rd -> outage.
        harness.forceStatusCode = HttpStatus.serviceUnavailable;
        harness.forceErrorCode = 'service_unavailable';
        await relayClient.probeRelay();
        expect(relayClient.status.state, BlindRelayConnectionState.degraded);
        await relayClient.probeRelay();
        expect(relayClient.status.state, BlindRelayConnectionState.degraded);
        await relayClient.probeRelay();
        expect(relayClient.status.state, BlindRelayConnectionState.outage);
        expect(relayClient.status.consecutiveFailures, 3);

        // Recovery -> connected.
        harness.forceStatusCode = null;
        await relayClient.probeRelay();
        expect(relayClient.status.state, BlindRelayConnectionState.connected);
        expect(relayClient.status.consecutiveFailures, 0);

        // 302 redirect -> refused immediately, never followed.
        harness.redirectLocation = 'https://attacker.example/steal';
        await expectLater(
          relayClient.receive(),
          throwsA(
            isA<BlindRelayHttpException>().having(
              (e) => e.code,
              'code',
              'redirect_refused',
            ),
          ),
        );
        expect(relayClient.status.lastErrorCode, 'redirect_refused');
      },
    );

    test(
      'rejects replayed, expired, tampered, and unknown-sender envelopes fail-closed',
      () async {
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-1');
        final attacker = BlindRelayCrypto.generateIdentity('rogue-peer');
        var clockNow = DateTime.utc(2026, 12, 31, 15, 0);

        final harness = _FakeBlindRelayHarness(
          hub: hub,
          peer: peer,
          onGrpcRequest: (_, _, _) async =>
              (code: 0, message: '', body: const <int>[]),
        )..now = () => clockNow;
        await harness.start();
        addTearDown(harness.close);

        final relayClient = BlindRelayClient(
          baseUrl: harness.baseUrl,
          identity: peer,
          hubIdentity: hub.publicIdentity,
          allowInsecureLoopback: true,
          clock: () => clockNow,
        );
        addTearDown(relayClient.close);

        // 1. Valid envelope delivered, then compromised relay replays it!
        final validEnv = BlindRelayCrypto.sealEnvelope(
          sender: hub,
          recipient: peer.publicIdentity,
          plaintext: utf8.encode('first'),
          ttl: const Duration(seconds: 60),
          now: clockNow,
        );
        harness.keepDeletedForReplay = true;
        harness.peerInbox.add(validEnv);

        final batch1 = await relayClient.receive();
        expect(batch1.messages, hasLength(1));
        expect(utf8.decode(batch1.messages.single.plaintext), 'first');

        // Second poll sees the replayed envelope -> rejected fail-closed.
        final batch2 = await relayClient.receive();
        expect(batch2.messages, isEmpty);
        expect(
          batch2.rejections.single,
          isA<BlindRelayEnvelopeRejectException>().having(
            (e) => e.code,
            'code',
            'envelope_replayed',
          ),
        );

        // 2. Expired, tampered, and unknown-sender envelopes are all rejected & deleted.
        harness.keepDeletedForReplay = false;
        harness.peerInbox.clear();
        final expiredEnv = BlindRelayCrypto.sealEnvelope(
          sender: hub,
          recipient: peer.publicIdentity,
          plaintext: utf8.encode('old'),
          ttl: const Duration(seconds: 10),
          now: clockNow.subtract(const Duration(seconds: 30)),
        );
        final tamperedBase = BlindRelayCrypto.sealEnvelope(
          sender: hub,
          recipient: peer.publicIdentity,
          plaintext: utf8.encode('tamper'),
          ttl: const Duration(seconds: 60),
          now: clockNow,
        );
        final tamperedEnv = BlindRelayEnvelope(
          version: tamperedBase.version,
          id: tamperedBase.id,
          senderId: tamperedBase.senderId,
          recipientId: tamperedBase.recipientId,
          createdAtUnix: tamperedBase.createdAtUnix,
          expiresAtUnix: tamperedBase.expiresAtUnix,
          ephemeralX25519Pub: tamperedBase.ephemeralX25519Pub,
          salt: tamperedBase.salt,
          nonce: tamperedBase.nonce,
          ciphertext: Uint8List.fromList(tamperedBase.ciphertext)..[0] ^= 0xff,
          signature: tamperedBase.signature,
        );
        final unknownSenderEnv = BlindRelayCrypto.sealEnvelope(
          sender: attacker,
          recipient: peer.publicIdentity,
          plaintext: utf8.encode('spoof'),
          ttl: const Duration(seconds: 60),
          now: clockNow,
        );
        harness.peerInbox.addAll([expiredEnv, tamperedEnv, unknownSenderEnv]);

        final batch3 = await relayClient.receive();
        expect(batch3.messages, isEmpty);
        final codes = batch3.rejections
            .whereType<BlindRelayEnvelopeRejectException>()
            .map((e) => e.code)
            .toList();
        expect(
          codes,
          containsAll(['envelope_expired', 'invalid_signature', 'sender_mismatch']),
        );
        expect(harness.peerInbox, isEmpty);
      },
    );

    test('refuses non-loopback HTTP URLs and streaming RPCs fail-closed', () async {
      final hub = BlindRelayCrypto.generateIdentity('hub-home');
      final peer = BlindRelayCrypto.generateIdentity('phone-1');

      expect(
        () => BlindRelayConfig.validateRelayUrl('http://relay.public.example'),
        throwsFormatException,
      );
      expect(
        () => BlindRelayClient(
          baseUrl: 'http://relay.public.example',
          identity: peer,
          hubIdentity: hub.publicIdentity,
          allowInsecureLoopback: true,
        ),
        throwsFormatException,
      );

      final client = BlindRelayClient(
        baseUrl: 'https://relay.public.example',
        identity: peer,
        hubIdentity: hub.publicIdentity,
      );
      final channel = BlindRelayGrpcChannel(client);
      addTearDown(channel.shutdown);

      // Oversized payload rejected before network.
      await expectLater(
        client.invokeUnaryGrpc(
          fullMethod: '/turing.v1.ChatService/SendMessage',
          requestBody: Uint8List(BlindRelayCrypto.defaultMaxPayloadBytes),
        ),
        throwsA(
          isA<grpc.GrpcError>().having(
            (e) => e.code,
            'code',
            grpc.StatusCode.resourceExhausted,
          ),
        ),
      );

      // Streaming RPC refused with UNIMPLEMENTED.
      final method = grpc.ClientMethod<List<int>, List<int>>(
        '/turing.v1.EventService/SubscribeSessionEvents',
        (v) => v,
        (v) => v,
      );
      final call = channel.createCall(
        method,
        Stream.value(const <int>[]),
        grpc.CallOptions(),
      );
      await expectLater(
        call.response.toList(),
        throwsA(
          isA<grpc.GrpcError>().having(
            (e) => e.code,
            'code',
            grpc.StatusCode.unimplemented,
          ),
        ),
      );
    });

    test('BlindRelayConfig validates, round-trips JSON, and exports public-only peer JSON', () {
      final hub = BlindRelayCrypto.generateIdentity('hub-home');
      final peer = BlindRelayCrypto.generateIdentity('phone-pixel-9');

      final config = BlindRelayConfig.parseAndValidate(
        enabled: true,
        relayUrl: 'https://relay.example.com/',
        hubId: hub.id,
        hubEd25519PublicBase64: base64Encode(hub.signPub),
        hubX25519PublicBase64: base64Encode(hub.boxPub),
        peerId: peer.id,
        peerEd25519SeedBase64: base64Encode(peer.signSeed),
        peerEd25519PublicBase64: base64Encode(peer.signPub),
        peerX25519PrivateBase64: base64Encode(peer.boxPriv),
        peerX25519PublicBase64: base64Encode(peer.boxPub),
      );
      expect(config.relayUrl, 'https://relay.example.com');

      final roundTripped = BlindRelayConfig.tryParseJson(
        jsonEncode(config.toJson()),
      );
      expect(roundTripped, config);

      final exported = config.exportPeerConfigJson();
      expect(exported, contains('"id": "phone-pixel-9"'));
      expect(exported, contains('"allowed_targets"'));
      expect(exported, contains('"grpc"'));
      expect(exported, isNot(contains('ed25519_private')));
      expect(exported, isNot(contains('x25519_private')));
      expect(exported, isNot(contains(config.peerEd25519SeedBase64)));
      expect(exported, isNot(contains(config.peerX25519PrivateBase64)));
    });

    test('BlindRelayEventSource polls unary listEvents and advances cursor', () async {
      var pollCount = 0;
      final fakeApi = _PollingEventsApi((after, limit) async {
        pollCount++;
        if (pollCount == 1) {
          return TuringEventPage(
            latestSequence: 1,
            events: [
              TuringEvent(
                eventId: 'ev1',
                sessionId: 's1',
                traceId: 'tr1',
                sequence: 1,
                type: 'run.started',
                createdAt: DateTime.utc(2026, 12, 31, 15, 0),
                payload: const {},
              ),
            ],
          );
        }
        return TuringEventPage(
          latestSequence: 2,
          events: [
            TuringEvent(
              eventId: 'ev2',
              sessionId: 's1',
              traceId: 'tr2',
              sequence: 2,
              type: 'run.completed',
              createdAt: DateTime.utc(2026, 12, 31, 15, 1),
              payload: const {},
            ),
          ],
        );
      });

      final source = BlindRelayEventSource(
        apiClient: fakeApi,
        pollInterval: const Duration(milliseconds: 10),
      );
      addTearDown(source.close);

      final received = await source.connect(sessionId: 's1').take(2).toList();
      expect(received.map((e) => e.sequence), [1, 2]);
      expect(fakeApi.afterArgs, [null, 1]);
    });

    test(
      'BlindRelayEventSource halves limit on resource_exhausted, drains multi-page backlogs immediately, and handles resync/auth/close',
      () async {
        final seenLimits = <int>[];
        final fakeApi = _PollingEventsApi((after, limit) async {
          seenLimits.add(limit);
          if (limit > 8) {
            throw const grpc.GrpcError.resourceExhausted('response_too_large');
          }
          final nextSeq = (after ?? 0) + 1;
          return TuringEventPage(
            latestSequence: 3,
            events: [
              TuringEvent(
                eventId: 'ev_$nextSeq',
                sessionId: 's1',
                traceId: 'tr_$nextSeq',
                sequence: nextSeq,
                type: 'message.delta',
                createdAt: DateTime.utc(2026, 12, 31, 15, 0, nextSeq),
                payload: const {},
              ),
            ],
          );
        });

        // Very long pollInterval proves multi-page backlog catches up immediately without sleeping!
        final source = BlindRelayEventSource(
          apiClient: fakeApi,
          pollInterval: const Duration(seconds: 30),
          pageLimit: 20,
        );
        addTearDown(source.close);

        final received = await source
            .connect(sessionId: 's1')
            .take(3)
            .toList()
            .timeout(const Duration(seconds: 2));
        expect(received.map((e) => e.sequence), [1, 2, 3]);
        // Halved 20 -> 10 -> 5, grew back to 10 after 2 clean pages, then halved back to 5!
        expect(seenLimits, [20, 10, 5, 5, 10, 5]);

        // Limit == 1 still overflowing surfaces resource_exhausted error cleanly.
        final overflowApi = _PollingEventsApi(
          (_, _) async => throw const grpc.GrpcError.resourceExhausted('huge'),
        );
        final overflowSource = BlindRelayEventSource(
          apiClient: overflowApi,
          pollInterval: const Duration(milliseconds: 5),
          pageLimit: 2,
        );
        addTearDown(overflowSource.close);
        await expectLater(
          overflowSource.connect(sessionId: 's1').toList(),
          throwsA(
            isA<TuringApiException>().having(
              (e) => e.code,
              'code',
              'resource_exhausted',
            ),
          ),
        );

        // resyncRequired closes stream with failed_precondition.
        final resyncApi = _PollingEventsApi(
          (_, _) async => const TuringEventPage(
            events: [],
            latestSequence: 10,
            resyncRequired: true,
            prunedThroughSequence: 5,
          ),
        );
        final resyncSource = BlindRelayEventSource(
          apiClient: resyncApi,
          pollInterval: const Duration(milliseconds: 5),
        );
        addTearDown(resyncSource.close);
        await expectLater(
          resyncSource.connect(sessionId: 's1').toList(),
          throwsA(
            isA<TuringApiException>().having(
              (e) => e.code,
              'code',
              'failed_precondition',
            ),
          ),
        );

        // Auth failure terminates stream immediately.
        final unauthApi = _PollingEventsApi(
          (_, _) async => throw const grpc.GrpcError.unauthenticated('revoked'),
        );
        final unauthSource = BlindRelayEventSource(
          apiClient: unauthApi,
          pollInterval: const Duration(milliseconds: 5),
        );
        addTearDown(unauthSource.close);
        await expectLater(
          unauthSource.connect(sessionId: 's1').toList(),
          throwsA(
            isA<grpc.GrpcError>().having(
              (e) => e.code,
              'code',
              grpc.StatusCode.unauthenticated,
            ),
          ),
        );
      },
    );

    test(
      'TuringGrpcApi.sendMessage, listEvents adaptive halving, and >64KiB hub responses work end-to-end over BlindRelayGrpcChannel',
      () async {
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-chat-1');
        final seenEventLimits = <int>[];
        String? seenIdemKey;

        final harness = _FakeBlindRelayHarness(
          hub: hub,
          peer: peer,
          onGrpcRequest: (method, headers, body) async {
            if (method == '/turing.v1.ChatService/SendMessage') {
              final req = chatpb.SendMessageRequest.fromBuffer(body);
              seenIdemKey = req.idempotencyKey;
              if (req.idempotencyKey.isEmpty) {
                return (
                  code: grpc.StatusCode.invalidArgument,
                  message: 'idempotency_key required',
                  body: const <int>[],
                );
              }
              return (
                code: 0,
                message: '',
                body: chatpb.ChatStreamEvent(
                  sessionId: req.sessionId,
                  runId: 'run_relay_99',
                  traceId: 'trace_relay_99',
                  runQueued: chatpb.RunQueued(
                    runId: 'run_relay_99',
                    jobId: 'job_relay_99',
                    traceId: 'trace_relay_99',
                  ),
                ).writeToBuffer() as List<int>,
              );
            }
            if (method == '/turing.v1.EventService/ListEvents') {
              final req = eventpb.ListEventsRequest.fromBuffer(body);
              seenEventLimits.add(req.limit);
              if (req.limit > 25) {
                return (
                  code: grpc.StatusCode.resourceExhausted,
                  message: 'response_too_large',
                  body: const <int>[],
                );
              }
              return (
                code: 0,
                message: '',
                body: eventpb.ListEventsResponse(
                  latestSequence: req.afterSequence + 500,
                ).writeToBuffer() as List<int>,
              );
            }
            if (method == '/turing.v1.SessionService/ListSessions') {
              // Emit a >64 KiB protobuf response (~72 KiB) to prove default client
              // accepts hub responses up to hardMaxPayloadBytes (256 KiB).
              return (
                code: 0,
                message: '',
                body: sessionpb.ListSessionsResponse(
                  sessions: [
                    sessionpb.Session(
                      sessionId: 'sess_big',
                      title: 'A' * 72000,
                      status: 'active',
                    ),
                  ],
                ).writeToBuffer() as List<int>,
              );
            }
            return (
              code: grpc.StatusCode.unimplemented,
              message: 'unknown',
              body: const <int>[],
            );
          },
        );
        await harness.start();
        addTearDown(harness.close);

        final relayClient = BlindRelayClient(
          baseUrl: harness.baseUrl,
          identity: peer,
          hubIdentity: hub.publicIdentity,
          allowInsecureLoopback: true,
          pollInterval: const Duration(milliseconds: 15),
        );
        final channel = BlindRelayGrpcChannel(relayClient);
        final api = TuringGrpcApi(
          baseUrl: 'https://hub.private.local',
          apiKey: 'tdt_chat_token',
          channel: channel,
          ownsChannel: true,
        );
        addTearDown(api.close);

        // 1. SendMessage succeeds via single-ack RunQueued even when idempotencyKey omitted!
        final sendRes = await api.sendMessage(
          sessionId: 'sess_chat_1',
          content: 'PRIVATE_CHAT_BODY_1234',
        );
        expect(sendRes['runId'], 'run_relay_99');
        expect(sendRes['status'], 'queued');
        expect(seenIdemKey, isNotNull);
        expect(seenIdemKey, isNotEmpty);

        // 2. listEvents(limit: 500) caps to 150 and halves on resource_exhausted down to <=25!
        final evPage = await api.listEvents(sessionId: 'sess_chat_1');
        expect(evPage.latestSequence, 500);
        expect(seenEventLimits, [150, 75, 37, 18]);

        // 3. >64 KiB hub response decodes cleanly under hardMaxPayloadBytes!
        final bigPage = await api.listSessionPage();
        expect(bigPage.sessions.single.title!.length, 72000);
      },
    );

    test(
      'listMessagePage stitches halved chunks via beforeMessageId so older history is never hidden, and hub_busy/queue_full never halve page size',
      () async {
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-history');
        // 6 chronological messages m1..m6; hub rejects any single page > 2 messages.
        final allMessages = [
          for (var i = 1; i <= 6; i++)
            commonpb.Message(
              messageId: 'm$i',
              sessionId: 's_hist',
              role: i.isOdd
                  ? commonpb.MessageRole.MESSAGE_ROLE_USER
                  : commonpb.MessageRole.MESSAGE_ROLE_ASSISTANT,
              content: 'Message $i',
              contentType: 'text',
            ),
        ];
        var peakConcurrent = 0;
        var currentConcurrent = 0;

        final harness = _FakeBlindRelayHarness(
          hub: hub,
          peer: peer,
          onGrpcRequest: (method, headers, body) async {
            currentConcurrent++;
            if (currentConcurrent > peakConcurrent) {
              peakConcurrent = currentConcurrent;
            }
            try {
              if (method == '/turing.v1.SessionService/ListMessages') {
                final req = sessionpb.ListMessagesRequest.fromBuffer(body);
                if (req.limit > 2) {
                  return (
                    code: grpc.StatusCode.resourceExhausted,
                    message: 'response exceeds blind relay payload limit',
                    body: const <int>[],
                  );
                }
                final endIdx = req.beforeMessageId.isEmpty
                    ? allMessages.length
                    : allMessages.indexWhere(
                        (m) => m.messageId == req.beforeMessageId,
                      );
                final sliceEnd = endIdx < 0 ? 0 : endIdx;
                final sliceStart = (sliceEnd - req.limit).clamp(0, sliceEnd);
                final slice = allMessages.sublist(sliceStart, sliceEnd);
                return (
                  code: 0,
                  message: '',
                  body: sessionpb.ListMessagesResponse(
                    messages: slice,
                  ).writeToBuffer() as List<int>,
                );
              }
              if (method == '/turing.v1.HealthService/Check') {
                await Future<void>.delayed(const Duration(milliseconds: 25));
                return (
                  code: 0,
                  message: '',
                  body: healthpb.HealthCheckResponse(ok: true).writeToBuffer()
                      as List<int>,
                );
              }
              return (
                code: grpc.StatusCode.unimplemented,
                message: 'unknown',
                body: const <int>[],
              );
            } finally {
              currentConcurrent--;
            }
          },
        );
        await harness.start();
        addTearDown(harness.close);

        final relayClient = BlindRelayClient(
          baseUrl: harness.baseUrl,
          identity: peer,
          hubIdentity: hub.publicIdentity,
          allowInsecureLoopback: true,
          pollInterval: const Duration(milliseconds: 10),
          maxConcurrentRequests: 3,
        );
        final channel = BlindRelayGrpcChannel(relayClient);
        final api = TuringGrpcApi(
          baseUrl: 'https://hub.private.local',
          apiKey: 'tdt_hist',
          channel: channel,
          ownsChannel: true,
        );
        addTearDown(api.close);

        // Request 4 newest messages (out of 6): hub halves 4 -> 2, then stitches m3..m4 + m5..m6!
        final page = await api.listMessagePage(sessionId: 's_hist', limit: 4);
        expect(page.messages.map((m) => m.messageId), ['m3', 'm4', 'm5', 'm6']);

        // Burst of 7 concurrent RPCs respects maxConcurrentRequests == 3 (prevents hub_busy!).
        final burst = await Future.wait([
          for (var i = 0; i < 7; i++) api.checkHealth(),
        ]);
        expect(burst, everyElement(predicate<BackendHealth>((h) => h.ok)));
        expect(peakConcurrent, lessThanOrEqualTo(3));

        // Verify BlindRelayEventSource does NOT halve pageLimit on hub_busy / queue_full!
        var attempts = 0;
        final busyLimits = <int>[];
        final busyApi = _PollingEventsApi((after, limit) async {
          busyLimits.add(limit);
          attempts++;
          if (attempts == 1) {
            throw const grpc.GrpcError.resourceExhausted('hub_busy');
          }
          if (attempts == 2) {
            throw const grpc.GrpcError.unavailable('Blind relay queue is full (queue_full).');
          }
          return TuringEventPage(
            latestSequence: 1,
            events: [
              TuringEvent(
                eventId: 'ev_ok',
                sessionId: 's1',
                traceId: 'tr1',
                sequence: 1,
                type: 'run.completed',
                createdAt: DateTime.utc(2026, 12, 31, 15, 0),
                payload: const {},
              ),
            ],
          );
        });
        final busySource = BlindRelayEventSource(
          apiClient: busyApi,
          pollInterval: const Duration(milliseconds: 5),
          maxBackoff: const Duration(milliseconds: 10),
          pageLimit: 80,
        );
        addTearDown(busySource.close);
        final got = await busySource.connect(sessionId: 's1').first;
        expect(got.sequence, 1);
        // Limit stayed at 80 through both hub_busy and queue_full!
        expect(busyLimits, [80, 80, 80]);
      },
    );

    test(
      'stalled relay socket times out via httpTimeout and recovers cleanly on next RPC',
      () async {
        var stallNext = true;
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-stall');
        final stalledSockets = <HttpRequest>[];

        final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
        addTearDown(() async {
          for (final req in stalledSockets) {
            try {
              await req.response.close();
            } catch (_) {}
          }
          await server.close(force: true);
        });
        server.listen((req) async {
          if (stallNext) {
            stallNext = false;
            stalledSockets.add(req);
            return; // Never reply!
          }
          await req.drain<void>();
          req.response.statusCode = HttpStatus.ok;
          req.response.headers.contentType = ContentType.json;
          req.response.write(jsonEncode({'envelopes': []}));
          await req.response.close();
        });

        final relayClient = BlindRelayClient(
          baseUrl: 'http://127.0.0.1:${server.port}',
          identity: peer,
          hubIdentity: hub.publicIdentity,
          allowInsecureLoopback: true,
          httpTimeout: const Duration(milliseconds: 120),
          minBackoff: const Duration(seconds: 30),
          maxBackoff: const Duration(seconds: 60),
        );
        addTearDown(relayClient.close);

        // Stalled request hits httpTimeout instead of hanging forever.
        await relayClient.probeRelay();
        expect(relayClient.status.state, BlindRelayConnectionState.degraded);
        expect(relayClient.status.lastErrorCode, 'transport_timeout');

        // Next probe recovers immediately despite 30s backoff!
        await relayClient.probeRelay();
        expect(relayClient.status.state, BlindRelayConnectionState.connected);
      },
    );

    test(
      'recovery during long backoff wakes sleeping poller immediately and shared BlindRelayClient serves concurrent shell + pairing channels without stealing responses',
      () async {
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-shared');
        final harness = _FakeBlindRelayHarness(
          hub: hub,
          peer: peer,
          onGrpcRequest: (method, headers, body) async {
            if (method == '/turing.v1.HealthService/Check') {
              return (
                code: 0,
                message: '',
                body: healthpb.HealthCheckResponse(ok: true).writeToBuffer()
                    as List<int>,
              );
            }
            if (method == '/turing.v1.HealthService/Version') {
              return (
                code: 0,
                message: '',
                body: healthpb.VersionResponse(
                  version: '1.0.0-shared',
                ).writeToBuffer() as List<int>,
              );
            }
            return (
              code: grpc.StatusCode.unimplemented,
              message: 'unknown',
              body: const <int>[],
            );
          },
        );
        await harness.start();
        addTearDown(harness.close);

        // Configure a very long backoff (30s) so an uninterruptible sleep would fail the 2s timeout!
        final sharedClient = BlindRelayClient(
          baseUrl: harness.baseUrl,
          identity: peer,
          hubIdentity: hub.publicIdentity,
          allowInsecureLoopback: true,
          pollInterval: const Duration(milliseconds: 15),
          minBackoff: const Duration(seconds: 30),
          maxBackoff: const Duration(seconds: 60),
        );
        final shellChannel = BlindRelayGrpcChannel(
          sharedClient,
          ownsClient: true,
        );
        final shellApi = TuringGrpcApi(
          baseUrl: 'https://hub.private.local',
          apiKey: 'tdt_shell',
          channel: shellChannel,
          ownsChannel: true,
        );
        addTearDown(shellApi.close);

        // Put client into 30s backoff via 503 outage, then recover.
        harness.forceStatusCode = HttpStatus.serviceUnavailable;
        await sharedClient.probeRelay();
        expect(sharedClient.status.currentBackoff, const Duration(seconds: 30));

        // Relay recovers: concurrent shell + pairing channel sharing sharedClient both succeed immediately!
        harness.forceStatusCode = null;
        final pairingChannel = BlindRelayGrpcChannel(
          sharedClient,
          ownsClient: false,
        );
        final pairingApi = TuringGrpcApi(
          baseUrl: 'https://hub.private.local',
          apiKey: '',
          channel: pairingChannel,
          ownsChannel: true,
        );

        final results = await Future.wait([
          shellApi.checkHealth(),
          pairingApi.checkHealth(),
        ]).timeout(const Duration(seconds: 3));
        expect(results[0].ok, isTrue);
        expect(results[1].ok, isTrue);

        // Closing pairingApi (ownsClient: false) must leave shellApi working!
        await pairingApi.close();
        final afterClose = await shellApi.checkHealth().timeout(
          const Duration(seconds: 3),
        );
        expect(afterClose.ok, isTrue);
      },
    );

    test(
      'close() mid-send produces zero unhandled zone errors and wakes sleeping backoff',
      () async {
        final hub = BlindRelayCrypto.generateIdentity('hub-home');
        final peer = BlindRelayCrypto.generateIdentity('phone-close');
        final sendArrived = Completer<void>();
        final releaseSend = Completer<void>();

        final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
        addTearDown(() => server.close(force: true));
        server.listen((req) async {
          await req.drain<void>();
          if (!sendArrived.isCompleted) sendArrived.complete();
          await releaseSend.future;
          req.response.statusCode = HttpStatus.accepted;
          req.response.write(jsonEncode({'queued': true}));
          await req.response.close();
        });

        final uncaught = <Object>[];
        await runZonedGuarded(
          () async {
            final client = BlindRelayClient(
              baseUrl: 'http://127.0.0.1:${server.port}',
              identity: peer,
              hubIdentity: hub.publicIdentity,
              allowInsecureLoopback: true,
            );
            final callFuture = client.invokeUnaryGrpc(
              fullMethod: '/turing.v1.HealthService/Check',
              requestBody: const [],
            );
            await sendArrived.future;
            await client.close();
            releaseSend.complete();
            await expectLater(callFuture, throwsA(isA<grpc.GrpcError>()));
            await Future<void>.delayed(const Duration(milliseconds: 20));
          },
          (error, _) => uncaught.add(error),
        );
        expect(uncaught, isEmpty);
      },
    );

    test('BlindRelayReplayGuard enforces capacity, prunes expired entries, and isolates senders', () {
      final guard = BlindRelayReplayGuard(maxEntries: 4, maxPerSender: 2);
      final t0 = DateTime.utc(2026, 12, 31, 15, 0);
      final expSoon = t0.millisecondsSinceEpoch ~/ 1000 + 10;
      final expLater = t0.millisecondsSinceEpoch ~/ 1000 + 60;

      guard.checkAndRecord(
        senderId: 'hub-a',
        envelopeId: 'env_1',
        expiresAtUnix: expSoon,
        now: t0,
      );
      guard.checkAndRecord(
        senderId: 'hub-a',
        envelopeId: 'env_2',
        expiresAtUnix: expLater,
        now: t0,
      );
      // Per-sender cap reached for hub-a -> fail closed.
      expect(
        () => guard.checkAndRecord(
          senderId: 'hub-a',
          envelopeId: 'env_3',
          expiresAtUnix: expLater,
          now: t0,
        ),
        throwsA(
          isA<BlindRelayCryptoException>().having(
            (e) => e.code,
            'code',
            'replay_capacity',
          ),
        ),
      );
      // Another sender hub-b is isolated and still has its own partition quota!
      guard.checkAndRecord(
        senderId: 'hub-b',
        envelopeId: 'env_1',
        expiresAtUnix: expLater,
        now: t0,
      );
      // Once env_1 expires, pruning frees a slot for hub-a.
      guard.checkAndRecord(
        senderId: 'hub-a',
        envelopeId: 'env_3',
        expiresAtUnix: expLater + 60,
        now: t0.add(const Duration(seconds: 20)),
      );
    });

    test('every generated streaming RPC is explicitly classified on BlindRelayGrpcChannel', () {
      final dir = Directory('lib/generated/turing/v1');
      final foundStreaming = <String>{};
      final methodPattern = RegExp(
        r"static final _\$(\w+)\s*=\s*\$grpc\.ClientMethod<[^>]+>\(\s*'([^']+)'",
        multiLine: true,
      );
      final streamCallPattern = RegExp(
        r'\$createStreamingCall\(\s*_\$(\w+),',
        multiLine: true,
      );
      for (final file in dir.listSync().whereType<File>()) {
        if (!file.path.endsWith('.pbgrpc.dart')) continue;
        final content = file.readAsStringSync();
        final pathByField = <String, String>{};
        for (final m in methodPattern.allMatches(content)) {
          pathByField[m.group(1)!] = m.group(2)!;
        }
        for (final m in streamCallPattern.allMatches(content)) {
          final fullPath = pathByField[m.group(1)!];
          if (fullPath != null) foundStreaming.add(fullPath);
        }
      }
      expect(foundStreaming, isNotEmpty);
      final classified = {
        ...BlindRelayGrpcChannel.streamingMethods,
        ...BlindRelayGrpcChannel.singleAckStreamMethods,
      };
      expect(classified, containsAll(foundStreaming));
      expect(foundStreaming, containsAll(classified));
    });

    test('AuthStorage persists and clears BlindRelayConfig and BlindRelayClient accepts TLS pin', () async {
      TestWidgetsFlutterBinding.ensureInitialized();
      final mem = <String, String>{};
      const channel = MethodChannel(
        'plugins.it_nomads.com/flutter_secure_storage',
      );
      TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
          .setMockMethodCallHandler(channel, (call) async {
            final args = (call.arguments as Map<dynamic, dynamic>?) ?? const {};
            final key = args['key'] as String?;
            switch (call.method) {
              case 'write':
                mem[key!] = args['value'] as String;
                return null;
              case 'read':
                return mem[key];
              case 'delete':
                mem.remove(key);
                return null;
              default:
                return null;
            }
          });
      addTearDown(() {
        TestDefaultBinaryMessengerBinding.instance.defaultBinaryMessenger
            .setMockMethodCallHandler(channel, null);
      });

      final hub = BlindRelayCrypto.generateIdentity('hub-home');
      final peer = BlindRelayCrypto.generateIdentity('phone-storage');
      final cfg = BlindRelayConfig.parseAndValidate(
        enabled: true,
        relayUrl: 'https://relay.example.com',
        hubId: hub.id,
        hubEd25519PublicBase64: base64Encode(hub.signPub),
        hubX25519PublicBase64: base64Encode(hub.boxPub),
        peerId: peer.id,
        peerEd25519SeedBase64: base64Encode(peer.signSeed),
        peerEd25519PublicBase64: base64Encode(peer.signPub),
        peerX25519PrivateBase64: base64Encode(peer.boxPriv),
        peerX25519PublicBase64: base64Encode(peer.boxPub),
        maxPayloadBytes: 131072,
        envelopeTtlSeconds: 90,
        tlsConfig: TuringTlsConfig(
          certificateFingerprintSha256: 'ab' * 32,
        ),
      );

      const storage = AuthStorage();
      await storage.saveBlindRelayConfig(cfg);
      expect(await storage.readBlindRelayConfig(), cfg);

      // Constructing BlindRelayClient with SHA-256 TLS pin succeeds cleanly.
      final pinnedClient = BlindRelayClient.fromConfig(cfg);
      await pinnedClient.close();

      await storage.saveBlindRelayConfig(null);
      expect(await storage.readBlindRelayConfig(), isNull);
    });

    test('BlindRelayClient enforces custom CA PEM and SHA-256 certificate pinning over real HTTPS', () async {
      // Clear any TestWidgetsFlutterBinding HTTP-400 mock installed by an
      // earlier test in this file so real loopback TLS sockets are exercised.
      final prevOverrides = HttpOverrides.current;
      HttpOverrides.global = null;
      addTearDown(() => HttpOverrides.global = prevOverrides);

      final dir = Directory.systemTemp.createTempSync('turing_relay_tls_');
      addTearDown(() {
        if (dir.existsSync()) dir.deleteSync(recursive: true);
      });
      final wd = dir.path;
      void runSsl(List<String> args) {
        final res = Process.runSync('openssl', args, workingDirectory: wd);
        if (res.exitCode != 0) {
          throw StateError('openssl failed: ${res.stderr}');
        }
      }

      runSsl([
        'req',
        '-x509',
        '-newkey',
        'ec',
        '-pkeyopt',
        'ec_paramgen_curve:prime256v1',
        '-nodes',
        '-keyout',
        'ca.key',
        '-out',
        'ca.crt',
        '-days',
        '2',
        '-subj',
        '/CN=TuringRelayTestCA',
      ]);
      runSsl([
        'req',
        '-newkey',
        'ec',
        '-pkeyopt',
        'ec_paramgen_curve:prime256v1',
        '-nodes',
        '-keyout',
        'srv.key',
        '-out',
        'srv.csr',
        '-subj',
        '/CN=127.0.0.1',
      ]);
      File('$wd/ext.cnf').writeAsStringSync(
        'basicConstraints=CA:FALSE\n'
        'keyUsage=digitalSignature,keyEncipherment\n'
        'extendedKeyUsage=serverAuth\n'
        'subjectAltName=IP:127.0.0.1,DNS:localhost\n',
      );
      runSsl([
        'x509',
        '-req',
        '-in',
        'srv.csr',
        '-CA',
        'ca.crt',
        '-CAkey',
        'ca.key',
        '-CAcreateserial',
        '-out',
        'srv.crt',
        '-days',
        '2',
        '-extfile',
        'ext.cnf',
      ]);
      runSsl([
        'x509',
        '-in',
        'srv.crt',
        '-outform',
        'DER',
        '-out',
        'srv.der',
      ]);
      final caPem = File('$wd/ca.crt').readAsStringSync();
      final leafPin = sha256
          .convert(File('$wd/srv.der').readAsBytesSync())
          .toString();

      final serverCtx = SecurityContext()
        ..useCertificateChain('$wd/srv.crt')
        ..usePrivateKey('$wd/srv.key');
      final httpsRelay = await HttpServer.bindSecure(
        InternetAddress.loopbackIPv4,
        0,
        serverCtx,
      );
      addTearDown(() => httpsRelay.close(force: true));
      httpsRelay.listen((req) async {
        await req.drain<void>();
        req.response.statusCode = HttpStatus.ok;
        req.response.headers.contentType = ContentType.json;
        req.response.write(jsonEncode({'envelopes': []}));
        await req.response.close();
      });

      final hub = BlindRelayCrypto.generateIdentity('hub-home');
      final peer = BlindRelayCrypto.generateIdentity('phone-tls-real');
      final url = 'https://127.0.0.1:${httpsRelay.port}';

      // 1. Custom CA PEM trusts the server certificate cleanly.
      final caClient = BlindRelayClient(
        baseUrl: url,
        identity: peer,
        hubIdentity: hub.publicIdentity,
        tlsConfig: TuringTlsConfig(trustedCaPem: caPem),
      );
      addTearDown(caClient.close);
      final caBatch = await caClient.receive();
      expect(caBatch.messages, isEmpty);
      expect(caClient.status.state, BlindRelayConnectionState.connected);

      // 2. Exact SHA-256 leaf fingerprint pin succeeds cleanly.
      final pinClient = BlindRelayClient(
        baseUrl: url,
        identity: peer,
        hubIdentity: hub.publicIdentity,
        tlsConfig: TuringTlsConfig(certificateFingerprintSha256: leafPin),
      );
      addTearDown(pinClient.close);
      final pinBatch = await pinClient.receive();
      expect(pinBatch.messages, isEmpty);
      expect(pinClient.status.state, BlindRelayConnectionState.connected);

      // 3. Mismatched SHA-256 fingerprint pin fails closed with HandshakeException!
      final wrongPinClient = BlindRelayClient(
        baseUrl: url,
        identity: peer,
        hubIdentity: hub.publicIdentity,
        tlsConfig: TuringTlsConfig(certificateFingerprintSha256: 'ff' * 32),
      );
      addTearDown(wrongPinClient.close);
      await expectLater(
        wrongPinClient.receive(),
        throwsA(isA<HandshakeException>()),
      );
    });
  });
}

class _PollingEventsApi extends TuringApi {
  _PollingEventsApi(this._onListEvents);

  final Future<TuringEventPage> Function(int? after, int limit) _onListEvents;
  final List<int?> afterArgs = [];

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) {
    afterArgs.add(after);
    return _onListEvents(after, limit);
  }

  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}
