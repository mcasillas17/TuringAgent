import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:crypto/crypto.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:turing_flutter_app/generated/turing/v1/health.pb.dart'
    as healthpb;
import 'package:turing_flutter_app/generated/turing/v1/health.pbgrpc.dart'
    as healthgrpc;
import 'package:turing_flutter_app/models/device.dart';
import 'package:turing_flutter_app/networking/grpc_client.dart';
import 'package:turing_flutter_app/networking/tls_config.dart';

class _TlsFixtures {
  _TlsFixtures({
    required this.dir,
    required this.caCertPem,
    required this.otherCaCertPem,
    required this.serverCertBytes,
    required this.serverKeyBytes,
    required this.serverLeafSha256Hex,
  });

  final Directory dir;
  final String caCertPem;
  final String otherCaCertPem;
  final List<int> serverCertBytes;
  final List<int> serverKeyBytes;
  final String serverLeafSha256Hex;

  void dispose() {
    if (dir.existsSync()) {
      dir.deleteSync(recursive: true);
    }
  }
}

void _runOpenssl(List<String> args, {required String workingDirectory}) {
  final result = Process.runSync(
    'openssl',
    args,
    workingDirectory: workingDirectory,
  );
  if (result.exitCode != 0) {
    throw StateError(
      'openssl ${args.join(' ')} failed (${result.exitCode}): ${result.stderr}',
    );
  }
}

_TlsFixtures _generateTlsFixtures() {
  final dir = Directory.systemTemp.createTempSync('turing_tls_test_');
  final wd = dir.path;

  // Primary CA
  _runOpenssl([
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
    '10',
    '-subj',
    '/CN=Turing Test Hub CA',
  ], workingDirectory: wd);

  // Unrelated CA (negative test)
  _runOpenssl([
    'req',
    '-x509',
    '-newkey',
    'ec',
    '-pkeyopt',
    'ec_paramgen_curve:prime256v1',
    '-nodes',
    '-keyout',
    'other_ca.key',
    '-out',
    'other_ca.crt',
    '-days',
    '10',
    '-subj',
    '/CN=Wrong CA',
  ], workingDirectory: wd);

  // Server leaf key + CSR + SAN extension for 127.0.0.1 / localhost
  File('$wd/ext.cnf').writeAsStringSync(
    'basicConstraints=CA:FALSE\n'
    'keyUsage=digitalSignature,keyEncipherment\n'
    'extendedKeyUsage=serverAuth\n'
    'subjectAltName=IP:127.0.0.1,DNS:localhost\n',
  );
  _runOpenssl([
    'req',
    '-newkey',
    'ec',
    '-pkeyopt',
    'ec_paramgen_curve:prime256v1',
    '-nodes',
    '-keyout',
    'server.key',
    '-out',
    'server.csr',
    '-subj',
    '/CN=127.0.0.1',
  ], workingDirectory: wd);
  _runOpenssl([
    'x509',
    '-req',
    '-in',
    'server.csr',
    '-CA',
    'ca.crt',
    '-CAkey',
    'ca.key',
    '-CAcreateserial',
    '-out',
    'server.crt',
    '-days',
    '10',
    '-extfile',
    'ext.cnf',
  ], workingDirectory: wd);

  final serverPem = File('$wd/server.crt').readAsStringSync();
  final derBase64 = serverPem
      .split('\n')
      .where((line) => !line.startsWith('-----') && line.trim().isNotEmpty)
      .join();
  final derBytes = base64Decode(derBase64);
  final leafSha256 = sha256.convert(derBytes).toString();

  return _TlsFixtures(
    dir: dir,
    caCertPem: File('$wd/ca.crt').readAsStringSync(),
    otherCaCertPem: File('$wd/other_ca.crt').readAsStringSync(),
    serverCertBytes: File('$wd/server.crt').readAsBytesSync(),
    serverKeyBytes: File('$wd/server.key').readAsBytesSync(),
    serverLeafSha256Hex: leafSha256,
  );
}

class _OkHealthService extends healthgrpc.HealthServiceBase {
  @override
  Future<healthpb.HealthCheckResponse> check(
    grpc.ServiceCall call,
    healthpb.HealthCheckRequest request,
  ) async {
    return healthpb.HealthCheckResponse(ok: true);
  }

  @override
  Future<healthpb.VersionResponse> version(
    grpc.ServiceCall call,
    healthpb.VersionRequest request,
  ) async {
    return healthpb.VersionResponse(
      version: '1.0.0-tls',
      schemaVersion: '0050',
    );
  }
}

void main() {
  late _TlsFixtures fixtures;
  late grpc.Server server;

  setUpAll(() async {
    fixtures = _generateTlsFixtures();
    server = grpc.Server.create(services: [_OkHealthService()]);
    await server.serve(
      address: InternetAddress.loopbackIPv4,
      port: 0,
      security: grpc.ServerTlsCredentials(
        certificate: fixtures.serverCertBytes,
        privateKey: fixtures.serverKeyBytes,
      ),
    );
  });

  tearDownAll(() async {
    await server.shutdown();
    fixtures.dispose();
  });

  group('TuringTlsConfig live gRPC TLS validation', () {
    test('fails closed against private CA when no custom trust is configured', () async {
      final api = TuringGrpcApi(
        baseUrl: 'https://127.0.0.1:${server.port}',
        apiKey: 'tdt_test',
      );
      addTearDown(api.close);

      await expectLater(api.checkHealth(), throwsA(isA<Object>()));
    });

    test('validates server certificate against custom trusted CA PEM', () async {
      final api = TuringGrpcApi(
        baseUrl: 'https://127.0.0.1:${server.port}',
        apiKey: 'tdt_test',
        tlsConfig: TuringTlsConfig(trustedCaPem: fixtures.caCertPem),
      );
      addTearDown(api.close);

      final health = await api.checkHealth();
      expect(health.ok, isTrue);
      expect(health.version, '1.0.0-tls');
    });

    test('rejects server when custom CA PEM does not match issuer', () async {
      final api = TuringGrpcApi(
        baseUrl: 'https://127.0.0.1:${server.port}',
        apiKey: 'tdt_test',
        tlsConfig: TuringTlsConfig(trustedCaPem: fixtures.otherCaCertPem),
      );
      addTearDown(api.close);

      await expectLater(api.checkHealth(), throwsA(isA<Object>()));
    });

    test('validates server certificate against pinned SHA-256 leaf fingerprint', () async {
      // Format with sha256: prefix and uppercase colons to verify normalization.
      final formatted =
          'sha256:${fixtures.serverLeafSha256Hex.toUpperCase().replaceAllMapped(RegExp(r'.{2}'), (m) => '${m.group(0)}:').replaceFirst(RegExp(r':$'), '')}';
      final api = TuringGrpcApi(
        baseUrl: 'https://127.0.0.1:${server.port}',
        apiKey: 'tdt_test',
        tlsConfig: TuringTlsConfig(certificateFingerprintSha256: formatted),
      );
      addTearDown(api.close);

      final health = await api.checkHealth();
      expect(health.ok, isTrue);
    });

    test('rejects server when pinned SHA-256 leaf fingerprint does not match', () async {
      final wrongPin = 'f' * 64;
      final api = TuringGrpcApi(
        baseUrl: 'https://127.0.0.1:${server.port}',
        apiKey: 'tdt_test',
        tlsConfig: TuringTlsConfig(certificateFingerprintSha256: wrongPin),
      );
      addTearDown(api.close);

      await expectLater(api.checkHealth(), throwsA(isA<Object>()));
    });

    test('enforces leaf SHA-256 pin even when custom CA PEM is also provided', () async {
      final matchingApi = TuringGrpcApi(
        baseUrl: 'https://127.0.0.1:${server.port}',
        apiKey: 'tdt_test',
        tlsConfig: TuringTlsConfig(
          trustedCaPem: fixtures.caCertPem,
          certificateFingerprintSha256: fixtures.serverLeafSha256Hex,
        ),
      );
      addTearDown(matchingApi.close);
      expect((await matchingApi.checkHealth()).ok, isTrue);

      final mismatchedPinApi = TuringGrpcApi(
        baseUrl: 'https://127.0.0.1:${server.port}',
        apiKey: 'tdt_test',
        tlsConfig: TuringTlsConfig(
          trustedCaPem: fixtures.caCertPem,
          certificateFingerprintSha256: 'e' * 64,
        ),
      );
      addTearDown(mismatchedPinApi.close);
      await expectLater(mismatchedPinApi.checkHealth(), throwsA(isA<Object>()));
    });

    test('rejects pinned certificate when clock is outside validity window', () async {
      final uri = Uri.parse('https://127.0.0.1:${server.port}');
      final creds = TuringTlsConfig.buildChannelCredentials(
        uri,
        tlsConfig: TuringTlsConfig(
          certificateFingerprintSha256: fixtures.serverLeafSha256Hex,
        ),
        clock: () => DateTime.now().toUtc().add(const Duration(days: 365)),
      );
      final channel = grpc.ClientChannel(
        '127.0.0.1',
        port: server.port!,
        options: grpc.ChannelOptions(credentials: creds),
      );
      final api = TuringGrpcApi(
        baseUrl: uri.toString(),
        apiKey: 'tdt_test',
        channel: channel,
      );
      addTearDown(channel.shutdown);

      await expectLater(api.checkHealth(), throwsA(isA<Object>()));
    });
  });

  group('TuringTlsConfig validation & DevicePairingBundle parsing', () {
    test('buildChannelCredentials rejects non-loopback http:// and parseBaseUrl defaults remote hosts to https://', () {
      expect(
        () => TuringTlsConfig.buildChannelCredentials(
          Uri.parse('http://hub.example:3000'),
        ),
        throwsFormatException,
      );
      expect(
        () => TuringTlsConfig.buildChannelCredentials(
          Uri.parse('http://192.168.1.10:3000'),
        ),
        throwsFormatException,
      );
      expect(
        TuringGrpcApi.parseBaseUrl('hub.example:3000').scheme,
        'https',
      );
      expect(
        TuringGrpcApi.parseBaseUrl('localhost:3000').scheme,
        'http',
      );
      expect(
        TuringGrpcApi.parseBaseUrl('127.0.0.1:3000').scheme,
        'http',
      );
    });

    test('rejects cleartext http:// for non-loopback hub URLs', () {
      expect(
        () => TuringTlsConfig.validatePairingBackendUrl('http://hub.local:3000'),
        throwsFormatException,
      );
      expect(
        () => TuringTlsConfig.validatePairingBackendUrl(
          'http://192.168.1.20:3000',
        ),
        throwsFormatException,
      );
      expect(
        TuringTlsConfig.validatePairingBackendUrl('https://hub.example:3000')
            .scheme,
        'https',
      );
      expect(
        TuringTlsConfig.validatePairingBackendUrl('http://localhost:3000').host,
        'localhost',
      );
      expect(
        TuringTlsConfig.validatePairingBackendUrl('http://10.0.2.2:3000').host,
        '10.0.2.2',
      );
    });

    test('rejects invalid CA PEM and malformed fingerprints', () {
      expect(
        () => TuringTlsConfig.parseAndValidate(trustedCaPem: 'not a pem'),
        throwsFormatException,
      );
      expect(
        () => TuringTlsConfig.parseAndValidate(
          certificateFingerprintSha256: 'deadbeef',
        ),
        throwsFormatException,
      );
    });

    test('DevicePairingBundle round-trips JSON cleanly and rejects bad nonces', () {
      final nonce = Uint8List.fromList(List.generate(32, (i) => i + 3));
      final bundle = DevicePairingBundle(
        backendUrl: 'https://hub.example:3000',
        challengeId: 'dch_abc',
        pairingCode: 'tpc_secret',
        challengeNonce: nonce,
        displayName: 'Pixel 9',
        tlsFingerprintSha256: 'a' * 64,
      );

      final parsed = DevicePairingBundle.parseJsonString(bundle.toJsonString());
      expect(parsed.backendUrl, 'https://hub.example:3000');
      expect(parsed.challengeId, 'dch_abc');
      expect(parsed.pairingCode, 'tpc_secret');
      expect(parsed.challengeNonce, nonce);
      expect(parsed.displayName, 'Pixel 9');
      expect(parsed.tlsFingerprintSha256, 'a' * 64);

      expect(
        () => DevicePairingBundle.parseJsonString('{"challengeId":"x"}'),
        throwsFormatException,
      );
      expect(
        () => DevicePairingBundle.decodeNonceBase64Url('short'),
        throwsFormatException,
      );
    });
  });
}
