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
