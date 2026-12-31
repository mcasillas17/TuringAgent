import 'dart:convert';
import 'dart:io';

import 'package:crypto/crypto.dart';
import 'package:grpc/grpc.dart' as grpc;

/// Optional TLS trust configuration for connecting to a home hub whose
/// certificate is signed by a private CA or verified by an out-of-band
/// SHA-256 leaf certificate fingerprint pin (MOB-001 / SEC-001).
///
/// Verification is never disabled: when neither field is set, standard OS
/// system CA + hostname verification applies.
class TuringTlsConfig {
  const TuringTlsConfig({
    this.trustedCaPem,
    this.certificateFingerprintSha256,
  });

  /// PEM-encoded root or server CA certificate(s) to trust exclusively for
  /// this hub connection.
  final String? trustedCaPem;

  /// Canonical 64-character lowercase hex SHA-256 digest of the expected
  /// server X.509 DER leaf certificate.
  final String? certificateFingerprintSha256;

  bool get isEmpty =>
      (trustedCaPem == null || trustedCaPem!.trim().isEmpty) &&
      (certificateFingerprintSha256 == null ||
          certificateFingerprintSha256!.trim().isEmpty);

  bool get hasCustomCa =>
      trustedCaPem != null && trustedCaPem!.trim().isNotEmpty;

  bool get hasFingerprintPin =>
      certificateFingerprintSha256 != null &&
      certificateFingerprintSha256!.trim().isNotEmpty;

  /// Returns a normalized copy or `null` when both fields are empty.
  /// Throws [FormatException] if either field is syntactically invalid.
  static TuringTlsConfig? parseAndValidate({
    String? trustedCaPem,
    String? certificateFingerprintSha256,
  }) {
    final trimmedCa = trustedCaPem?.trim();
    final trimmedPin = certificateFingerprintSha256?.trim();
    final hasCa = trimmedCa != null && trimmedCa.isNotEmpty;
    final hasPin = trimmedPin != null && trimmedPin.isNotEmpty;
    if (!hasCa && !hasPin) return null;

    if (hasCa) {
      validateCaPem(trimmedCa);
    }
    final normalizedPin = hasPin
        ? normalizeSha256Fingerprint(trimmedPin)
        : null;
    return TuringTlsConfig(
      trustedCaPem: hasCa ? trimmedCa : null,
      certificateFingerprintSha256: normalizedPin,
    );
  }

  /// Validates that [pem] contains at least one parseable X.509 certificate
  /// block accepted by Dart's [SecurityContext].
  static void validateCaPem(String pem) {
    final trimmed = pem.trim();
    if (!trimmed.contains('-----BEGIN CERTIFICATE-----') ||
        !trimmed.contains('-----END CERTIFICATE-----')) {
      throw const FormatException(
        'Trusted CA certificate must be in PEM format '
        '(-----BEGIN CERTIFICATE-----).',
      );
    }
    try {
      SecurityContext(
        withTrustedRoots: false,
      ).setTrustedCertificatesBytes(utf8.encode(trimmed));
    } on TlsException catch (error) {
      throw FormatException('Invalid trusted CA PEM: ${error.message}');
    }
  }

  /// Normalizes a SHA-256 fingerprint (`sha256:` prefix, colons, spaces, and
  /// uppercase allowed) into 64 lowercase hex characters.
  static String normalizeSha256Fingerprint(String raw) {
    var cleaned = raw.trim();
    final prefixMatch = RegExp(
      r'^sha-?256\s*[:=]\s*',
      caseSensitive: false,
    ).firstMatch(cleaned);
    if (prefixMatch != null) {
      cleaned = cleaned.substring(prefixMatch.end);
    }
    cleaned = cleaned.replaceAll(RegExp(r'[:\s-]'), '').toLowerCase();
    if (!RegExp(r'^[0-9a-f]{64}$').hasMatch(cleaned)) {
      throw const FormatException(
        'Certificate SHA-256 fingerprint must be 64 hexadecimal characters.',
      );
    }
    return cleaned;
  }

  /// Formats a normalized 64-char hex SHA-256 fingerprint for display.
  static String formatShortFingerprint(String hex) {
    final normalized = hex.trim().toLowerCase();
    if (normalized.length <= 16) return normalized;
    return '${normalized.substring(0, 8)}:${normalized.substring(8, 16)}…';
  }

  /// Returns whether [host] names a local loopback target (including the
  /// Android emulator loopback alias `10.0.2.2`).
  static bool isLoopbackHost(String host) {
    final normalized = host
        .trim()
        .toLowerCase()
        .replaceAll('[', '')
        .replaceAll(']', '');
    return normalized == 'localhost' ||
        normalized == '127.0.0.1' ||
        normalized == '::1' ||
        normalized == '10.0.2.2';
  }

  /// Validates a hub URL for Settings or mobile pairing: non-loopback hosts
  /// must use `https://` so credentials and transcripts never travel in
  /// cleartext, and saved TLS trust settings are never silently ignored.
  static Uri validateBackendUrl(String rawUrl) {
    final trimmed = rawUrl.trim().replaceFirst(RegExp(r'/+$'), '');
    if (trimmed.isEmpty) {
      throw const FormatException('Enter your Turing hub URL.');
    }
    final uri = Uri.tryParse(trimmed);
    if (uri == null ||
        !uri.hasScheme ||
        (uri.scheme != 'https' && uri.scheme != 'http') ||
        uri.host.isEmpty) {
      throw const FormatException(
        'Hub URL must start with https:// (or http:// for localhost).',
      );
    }
    if (uri.scheme != 'https' && !isLoopbackHost(uri.host)) {
      throw const FormatException(
        'Non-loopback hub URLs must use https:// for TLS transport.',
      );
    }
    return uri;
  }

  /// Alias retained for pairing callers; applies the same non-loopback TLS rule.
  static Uri validatePairingBackendUrl(String rawUrl) =>
      validateBackendUrl(rawUrl);

  /// Builds gRPC [grpc.ChannelCredentials] for [uri] honoring [tlsConfig].
  ///
  /// - Non-HTTPS URIs are permitted only for loopback hosts; non-loopback
  ///   cleartext `http://` is refused so bearer tokens never leave the device
  ///   unencrypted and saved TLS pins are never silently bypassed.
  /// - HTTPS with no [tlsConfig] uses the OS trust store with full hostname
  ///   and chain validation.
  /// - HTTPS with [trustedCaPem] only trusts that CA exclusively.
  /// - HTTPS with [certificateFingerprintSha256] pins the exact leaf DER
  ///   SHA-256 digest with an empty trust store so even rogue public CAs are
  ///   rejected, while also checking temporal validity and authority match.
  static grpc.ChannelCredentials buildChannelCredentials(
    Uri uri, {
    TuringTlsConfig? tlsConfig,
    DateTime Function()? clock,
  }) {
    if (uri.scheme != 'https') {
      if (!isLoopbackHost(uri.host)) {
        throw const FormatException(
          'Non-loopback hub URLs must use https:// for TLS transport.',
        );
      }
      return const grpc.ChannelCredentials.insecure();
    }
    if (tlsConfig == null || tlsConfig.isEmpty) {
      return const grpc.ChannelCredentials.secure();
    }

    final validated = parseAndValidate(
      trustedCaPem: tlsConfig.trustedCaPem,
      certificateFingerprintSha256: tlsConfig.certificateFingerprintSha256,
    )!;

    if (validated.hasFingerprintPin) {
      final expectedBytes = _hexToBytes(validated.certificateFingerprintSha256!);
      final port = uri.hasPort ? uri.port : 443;
      final expectedAuthority = port == 443 ? uri.host : '${uri.host}:$port';
      return _PinnedChannelCredentials(
        onBadCertificate: (X509Certificate cert, String authority) {
          if (authority != expectedAuthority && authority != uri.host) {
            return false;
          }
          final now = (clock?.call() ?? DateTime.now()).toUtc();
          if (now.isBefore(cert.startValidity.toUtc()) ||
              now.isAfter(cert.endValidity.toUtc())) {
            return false;
          }
          final actualBytes = sha256.convert(cert.der).bytes;
          return _constantTimeEquals(actualBytes, expectedBytes);
        },
      );
    }

    return grpc.ChannelCredentials.secure(
      certificates: utf8.encode(validated.trustedCaPem!),
    );
  }

  static List<int> _hexToBytes(String hex) {
    final out = List<int>.filled(hex.length ~/ 2, 0);
    for (var i = 0; i < out.length; i++) {
      out[i] = int.parse(hex.substring(i * 2, i * 2 + 2), radix: 16);
    }
    return out;
  }

  static bool _constantTimeEquals(List<int> a, List<int> b) {
    if (a.length != b.length) return false;
    var diff = 0;
    for (var i = 0; i < a.length; i++) {
      diff |= a[i] ^ b[i];
    }
    return diff == 0;
  }

  @override
  bool operator ==(Object other) {
    return other is TuringTlsConfig &&
        other.trustedCaPem == trustedCaPem &&
        other.certificateFingerprintSha256 == certificateFingerprintSha256;
  }

  @override
  int get hashCode => Object.hash(trustedCaPem, certificateFingerprintSha256);
}

class _PinnedChannelCredentials extends grpc.ChannelCredentials {
  const _PinnedChannelCredentials({required super.onBadCertificate})
    : super.secure();

  @override
  SecurityContext? get securityContext {
    // Empty trust store forces SecureSocket to invoke onBadCertificate for
    // every presented certificate, so the leaf SHA-256 pin is enforced even
    // against certificates chained to a system-trusted CA.
    final context = SecurityContext(withTrustedRoots: false);
    context.setAlpnProtocols(const ['h2'], false);
    return context;
  }
}
