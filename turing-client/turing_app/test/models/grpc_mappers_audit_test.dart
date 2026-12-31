import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/audit.pb.dart' as auditpb;
import 'package:turing_flutter_app/generated/turing/v1/common.pb.dart'
    as commonpb;
import 'package:turing_flutter_app/models/audit.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/remote_egress.dart';

void main() {
  auditpb.AuditEntry sampleEntry() => auditpb.AuditEntry(
    auditId: 'audit_01',
    correlationId: 'run_42',
    actorType: 'runtime',
    actorId: 'worker_1',
    action: 'tool.call.after',
    target: 'call_7',
    createdAt: Timestamp(seconds: Int64(1795000000), nanos: 250000),
    payload: auditpb.AuditPayload(
      state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
      toolName: 'files.read',
      serverName: 'files',
      phase: 'after',
      status: 'completed',
      reason: 'safe',
      durationMs: Int64(0),
      errorCode: 'none',
    ),
  );

  group('auditPageToModel', () {
    test('maps entries in order and preserves nextCursor', () {
      final page = GrpcMappers.auditPageToModel(
        auditpb.ListAuditEntriesResponse(
          entries: [
            sampleEntry(),
            auditpb.AuditEntry(
              auditId: 'audit_02',
              actorType: 'client',
              action: 'session.deleted',
              target: 'sess_9',
              createdAt: Timestamp(seconds: Int64(1794999900)),
              payload: auditpb.AuditPayload(
                state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_SCRUBBED,
              ),
            ),
          ],
          page: commonpb.PageResponse(nextCursor: 'cursor-next-1'),
        ),
      );

      expect(page.nextCursor, 'cursor-next-1');
      expect(page.entries.map((e) => e.auditId), ['audit_01', 'audit_02']);

      final first = page.entries.first;
      expect(first.correlationId, 'run_42');
      expect(first.actorType, 'runtime');
      expect(first.actorId, 'worker_1');
      expect(first.action, 'tool.call.after');
      expect(first.target, 'call_7');
      expect(
        first.createdAt,
        DateTime.fromMicrosecondsSinceEpoch(1795000000000250, isUtc: true),
      );
      expect(first.payload.state, AuditPayloadState.present);
      expect(first.payload.hasDisclosedFields, isTrue);
      expect(first.payload.toolName, 'files.read');
      expect(first.payload.serverName, 'files');
      expect(first.payload.phase, 'after');
      expect(first.payload.status, 'completed');
      expect(first.payload.reason, 'safe');
      expect(first.payload.durationMs, 0);
      expect(first.payload.errorCode, 'none');

      final second = page.entries.last;
      expect(second.correlationId, isNull);
      expect(second.actorId, isNull);
      expect(second.payload.state, AuditPayloadState.scrubbed);
      expect(second.payload.hasDisclosedFields, isFalse);
    });

    test('empty or absent nextCursor maps to null', () {
      final absentPage = GrpcMappers.auditPageToModel(
        auditpb.ListAuditEntriesResponse(entries: [sampleEntry()]),
      );
      expect(absentPage.nextCursor, isNull);

      final emptyCursor = GrpcMappers.auditPageToModel(
        auditpb.ListAuditEntriesResponse(
          entries: [sampleEntry()],
          page: commonpb.PageResponse(nextCursor: ''),
        ),
      );
      expect(emptyCursor.nextCursor, isNull);
    });
  });

  group('auditEntryToModel metadata and timestamps', () {
    test('distinguishes present empty optional strings from absent ones', () {
      final presentEmpty = auditpb.AuditEntry(
        auditId: 'audit_empty',
        correlationId: '',
        actorType: 'client',
        actorId: '',
        action: 'auth.failed',
        target: '',
        payload: auditpb.AuditPayload(
          state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_ABSENT,
        ),
      );
      final mapped = GrpcMappers.auditEntryToModel(presentEmpty);
      expect(mapped.correlationId, '');
      expect(mapped.actorId, '');
      expect(mapped.target, '');

      final absent = auditpb.AuditEntry(
        auditId: 'audit_absent',
        actorType: 'client',
        action: 'auth.failed',
      );
      final mappedAbsent = GrpcMappers.auditEntryToModel(absent);
      expect(mappedAbsent.correlationId, isNull);
      expect(mappedAbsent.actorId, isNull);
      expect(mappedAbsent.target, isNull);
    });

    test('missing or out-of-range createdAt maps to null safely', () {
      final noTime = GrpcMappers.auditEntryToModel(
        sampleEntry()..clearCreatedAt(),
      );
      expect(noTime.createdAt, isNull);

      final badNanos = GrpcMappers.auditEntryToModel(
        sampleEntry()..createdAt = Timestamp(seconds: Int64(100), nanos: -1),
      );
      expect(badNanos.createdAt, isNull);

      final badSeconds = GrpcMappers.auditEntryToModel(
        sampleEntry()
          ..createdAt = Timestamp(seconds: Int64(9999999999999), nanos: 0),
      );
      expect(badSeconds.createdAt, isNull);
    });

    test('missing payload submessage maps to unspecified state', () {
      final entry = sampleEntry()..clearPayload();
      final mapped = GrpcMappers.auditEntryToModel(entry);
      expect(mapped.payload.state, AuditPayloadState.unspecified);
      expect(mapped.payload.hasDisclosedFields, isFalse);
    });
  });

  group('auditPayloadToModel states and allowlisted fields', () {
    test('unknown wire payload state decodes to unspecified and strips fields', () {
      final raw = auditpb.AuditPayload(toolName: 'files.write')
        ..unknownFields.mergeVarintField(1, Int64(99));
      final mapped = GrpcMappers.auditPayloadToModel(raw);
      expect(mapped.state, AuditPayloadState.unspecified);
      expect(mapped.toolName, isNull);
      expect(mapped.hasDisclosedFields, isFalse);
    });

    test('scrubbed and absent states never expose stray payload fields', () {
      for (final state in [
        auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_SCRUBBED,
        auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_ABSENT,
      ]) {
        final raw = auditpb.AuditPayload(
          state: state,
          toolName: 'files.delete',
          decisionComment: 'should never show',
          egressDataCategories: [
            commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
          ],
        );
        final mapped = GrpcMappers.auditPayloadToModel(raw);
        expect(mapped.toolName, isNull);
        expect(mapped.decisionComment, isNull);
        expect(mapped.egressDataCategories, isEmpty);
        expect(mapped.hasDisclosedFields, isFalse);
      }
    });

    test('present state with no populated fields stays present and metadata-only', () {
      final mapped = GrpcMappers.auditPayloadToModel(
        auditpb.AuditPayload(
          state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
        ),
      );
      expect(mapped.state, AuditPayloadState.present);
      expect(mapped.hasDisclosedFields, isFalse);
      expect(mapped.durationMs, isNull);
      expect(mapped.unattended, isNull);
      expect(mapped.decisionComment, isNull);
      expect(mapped.denialReason, isNull);
    });

    test('truncation flags alone without rationale text do not count as disclosed fields', () {
      final commentFlagOnly = GrpcMappers.auditPayloadToModel(
        auditpb.AuditPayload(
          state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
          decisionCommentTruncated: true,
        ),
      );
      expect(commentFlagOnly.decisionCommentTruncated, isTrue);
      expect(commentFlagOnly.hasDisclosedFields, isFalse);

      final denialFlagOnly = GrpcMappers.auditPayloadToModel(
        auditpb.AuditPayload(
          state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
          denialReasonTruncated: true,
        ),
      );
      expect(denialFlagOnly.denialReasonTruncated, isTrue);
      expect(denialFlagOnly.hasDisclosedFields, isFalse);
    });

    test('preserves human approval rationale presence including empty string and truncation flags', () {
      final approvedEmpty = GrpcMappers.auditPayloadToModel(
        auditpb.AuditPayload(
          state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
          toolName: 'files.update',
          unattended: false,
          decisionComment: '',
          decisionCommentTruncated: false,
        ),
      );
      expect(approvedEmpty.hasDisclosedFields, isTrue);
      expect(approvedEmpty.unattended, isFalse);
      expect(approvedEmpty.decisionComment, '');
      expect(approvedEmpty.decisionCommentTruncated, isFalse);
      expect(approvedEmpty.denialReason, isNull);

      final deniedWithNewlines = GrpcMappers.auditPayloadToModel(
        auditpb.AuditPayload(
          state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
          toolName: 'files.delete',
          automationId: 'auto_1',
          automationName: 'Nightly cleanup',
          denialReason: 'Too risky\nCheck path\tfirst',
          denialReasonTruncated: true,
        ),
      );
      expect(deniedWithNewlines.automationId, 'auto_1');
      expect(deniedWithNewlines.automationName, 'Nightly cleanup');
      expect(deniedWithNewlines.denialReason, 'Too risky\nCheck path\tfirst');
      expect(deniedWithNewlines.denialReasonTruncated, isTrue);
    });

    test('maps egress, integration, auth, deletion, and MCP registry fields', () {
      final egressAndMore = GrpcMappers.auditPayloadToModel(
        auditpb.AuditPayload(
          state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
          provider: 'github',
          displayName: 'Work GitHub',
          method: '/turing.v1.ChatService/SendMessage',
          requestId: 'req_123',
          deletedRuns: Int64(0),
          deletedMessages: Int64(14),
          endpointHost: 'api.github.com',
          egressDataCategories: [
            commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_ARGUMENTS,
            commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_TOOL_RESULTS,
          ],
          egressDecisionVersion: 3,
          egressConsentGrantedAt: Timestamp(seconds: Int64(1795000100)),
          mcpServerTier: 'remote_url',
          mcpServerUrl: 'https://mcp.example.com',
          adopted: true,
          tokenConfigured: true,
          remoteDiscoveryAttempted: true,
          discoverySucceeded: false,
          importedServers: Int64(2),
          skippedServers: Int64(1),
          refusedServers: Int64(0),
          toolPolicy: 'approval_required',
          deviceId: 'dev_01',
          publicKeyFingerprint: 'sha256:abcdef',
          tokenId: 'dtok_01',
          scopes: ['chat', 'approvals'],
        ),
      );

      expect(egressAndMore.provider, 'github');
      expect(egressAndMore.displayName, 'Work GitHub');
      expect(egressAndMore.method, '/turing.v1.ChatService/SendMessage');
      expect(egressAndMore.requestId, 'req_123');
      expect(egressAndMore.deletedRuns, 0);
      expect(egressAndMore.deletedMessages, 14);
      expect(egressAndMore.endpointHost, 'api.github.com');
      expect(egressAndMore.egressDataCategories, [
        EgressDataCategory.toolArguments,
        EgressDataCategory.toolResults,
      ]);
      expect(egressAndMore.hasUnknownEgressDataCategories, isFalse);
      expect(egressAndMore.egressDecisionVersion, 3);
      expect(
        egressAndMore.egressConsentGrantedAt,
        DateTime.fromMillisecondsSinceEpoch(1795000100000, isUtc: true),
      );
      expect(egressAndMore.mcpServerTier, 'remote_url');
      expect(egressAndMore.mcpServerUrl, 'https://mcp.example.com');
      expect(egressAndMore.adopted, isTrue);
      expect(egressAndMore.tokenConfigured, isTrue);
      expect(egressAndMore.remoteDiscoveryAttempted, isTrue);
      expect(egressAndMore.discoverySucceeded, isFalse);
      expect(egressAndMore.importedServers, 2);
      expect(egressAndMore.skippedServers, 1);
      expect(egressAndMore.refusedServers, 0);
      expect(egressAndMore.toolPolicy, 'approval_required');
      expect(egressAndMore.deviceId, 'dev_01');
      expect(egressAndMore.publicKeyFingerprint, 'sha256:abcdef');
      expect(egressAndMore.tokenId, 'dtok_01');
      expect(egressAndMore.scopes, ['chat', 'approvals']);
    });

    test('handles unknown or unspecified egress data categories without throwing', () {
      final raw = auditpb.AuditPayload(
        state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
        egressDataCategories: [
          commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_CURRENT_MESSAGE,
          commonpb.EgressDataCategory.EGRESS_DATA_CATEGORY_UNSPECIFIED,
        ],
      );
      final mapped = GrpcMappers.auditPayloadToModel(raw);
      expect(mapped.egressDataCategories, [EgressDataCategory.currentMessage]);
      expect(mapped.hasUnknownEgressDataCategories, isTrue);
      expect(mapped.hasDisclosedFields, isTrue);

      final unknownWire = auditpb.AuditPayload(
        state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
      )..unknownFields.mergeVarintField(23, Int64(999));
      final mappedWire = GrpcMappers.auditPayloadToModel(unknownWire);
      expect(mappedWire.egressDataCategories, isEmpty);
      expect(mappedWire.hasUnknownEgressDataCategories, isTrue);
      expect(mappedWire.hasDisclosedFields, isTrue);
    });

    test('out-of-range egressConsentGrantedAt maps to null safely', () {
      final raw = auditpb.AuditPayload(
        state: auditpb.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
        egressConsentGrantedAt: Timestamp(seconds: Int64(100), nanos: 1000000000),
      );
      final mapped = GrpcMappers.auditPayloadToModel(raw);
      expect(mapped.egressConsentGrantedAt, isNull);
    });
  });

  test('auditOrderToProto maps both sort directions', () {
    expect(
      GrpcMappers.auditOrderToProto(AuditOrder.descending),
      auditpb.AuditOrder.AUDIT_ORDER_DESCENDING,
    );
    expect(
      GrpcMappers.auditOrderToProto(AuditOrder.ascending),
      auditpb.AuditOrder.AUDIT_ORDER_ASCENDING,
    );
  });
}
