import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:grpc/grpc.dart' as grpc;
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import 'package:turing_flutter_app/generated/turing/v1/audit.pbgrpc.dart'
    as auditgrpc;
import 'package:turing_flutter_app/generated/turing/v1/common.pb.dart'
    as commonpb;
import 'package:turing_flutter_app/models/audit.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/grpc_client.dart';

import '../support/no_audit_api.dart';

void main() {
  Future<TuringGrpcApi> connect(grpc.Service service) async {
    final server = grpc.Server.create(services: [service]);
    await server.serve(address: '127.0.0.1', port: 0);
    final channel = grpc.ClientChannel(
      '127.0.0.1',
      port: server.port!,
      options: const grpc.ChannelOptions(
        credentials: grpc.ChannelCredentials.insecure(),
      ),
    );
    addTearDown(() async {
      await channel.shutdown();
      await server.shutdown();
    });
    return TuringGrpcApi(
      baseUrl: 'http://127.0.0.1:${server.port}',
      apiKey: 'client-key',
      channel: channel,
    );
  }

  test('listAuditEntries uses default page size 50, descending order, and omits unset filters', () async {
    final service = _AuditService();
    final api = await connect(service);

    final page = await api.listAuditEntries();

    final request = service.requests.single;
    expect(request.hasCorrelationId(), isFalse);
    expect(request.hasAction(), isFalse);
    expect(request.hasCreatedAtStart(), isFalse);
    expect(request.hasCreatedAtEnd(), isFalse);
    expect(request.order, auditgrpc.AuditOrder.AUDIT_ORDER_DESCENDING);
    expect(request.page.limit, 50);
    expect(request.page.cursor, isEmpty);
    expect(service.deadline, isNotNull);
    expect(service.metadata['authorization'], 'Bearer client-key');

    expect(page.entries.single.auditId, 'audit_1');
    expect(page.entries.single.action, 'tool.call.before');
    expect(page.entries.single.payload.state, AuditPayloadState.present);
    expect(page.entries.single.payload.toolName, 'files.read');
    expect(page.nextCursor, 'cursor-2');
  });

  test('listAuditEntries forwards exact filters, UTC bounds, ascending order, and cursor', () async {
    final service = _AuditService();
    final api = await connect(service);
    final start = DateTime.utc(2026, 11, 1, 10, 30, 0);
    final end = DateTime.utc(2026, 11, 2, 10, 30, 0);

    await api.listAuditEntries(
      correlationId: 'run_abc',
      action: 'approval.denied',
      createdAtStart: start,
      createdAtEnd: end,
      order: AuditOrder.ascending,
      cursor: 'cursor-2',
      limit: 25,
    );

    final request = service.requests.single;
    expect(request.hasCorrelationId(), isTrue);
    expect(request.correlationId, 'run_abc');
    expect(request.hasAction(), isTrue);
    expect(request.action, 'approval.denied');
    expect(request.hasCreatedAtStart(), isTrue);
    expect(request.createdAtStart.toDateTime().toUtc(), start);
    expect(request.hasCreatedAtEnd(), isTrue);
    expect(request.createdAtEnd.toDateTime().toUtc(), end);
    expect(request.order, auditgrpc.AuditOrder.AUDIT_ORDER_ASCENDING);
    expect(request.page.limit, 25);
    expect(request.page.cursor, 'cursor-2');
  });

  test('gRPC errors preserve status codes and server messages', () async {
    final cases = {
      grpc.StatusCode.invalidArgument: 'invalid_argument',
      grpc.StatusCode.permissionDenied: 'permission_denied',
      grpc.StatusCode.unimplemented: 'unimplemented',
      grpc.StatusCode.unavailable: 'unavailable',
      grpc.StatusCode.internal: 'audit_error',
    };
    for (final entry in cases.entries) {
      final api = await connect(_AuditService(failure: entry.key));
      await expectLater(
        api.listAuditEntries(),
        throwsA(
          isA<TuringApiException>()
              .having((e) => e.code, 'code', entry.value)
              .having((e) => e.message, 'message', 'cannot list audit'),
        ),
      );
    }
  });

  test('default TuringApi refuses audit reads and NoAuditApi returns an empty page', () async {
    final unsupported = _DefaultApi();
    await expectLater(
      unsupported.listAuditEntries(),
      throwsA(
        isA<TuringApiException>().having(
          (e) => e.code,
          'code',
          'audit_unsupported',
        ),
      ),
    );

    final noAudit = _NoAuditTestApi();
    final empty = await noAudit.listAuditEntries(action: 'tool.call.before');
    expect(empty.entries, isEmpty);
    expect(empty.nextCursor, isNull);
  });
}

class _DefaultApi extends TuringApi {
  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _NoAuditTestApi extends TuringApi with NoAuditApi {
  @override
  dynamic noSuchMethod(Invocation invocation) => super.noSuchMethod(invocation);
}

class _AuditService extends auditgrpc.AuditServiceBase {
  _AuditService({this.failure});

  final int? failure;
  final requests = <auditgrpc.ListAuditEntriesRequest>[];
  DateTime? deadline;
  Map<String, String> metadata = const {};

  @override
  Future<auditgrpc.ListAuditEntriesResponse> listAuditEntries(
    grpc.ServiceCall call,
    auditgrpc.ListAuditEntriesRequest request,
  ) async {
    requests.add(request);
    deadline = call.deadline;
    metadata = Map.of(call.clientMetadata ?? const {});
    final code = failure;
    if (code != null) throw grpc.GrpcError.custom(code, 'cannot list audit');
    return auditgrpc.ListAuditEntriesResponse(
      entries: [
        auditgrpc.AuditEntry(
          auditId: 'audit_1',
          correlationId: 'run_1',
          actorType: 'runtime',
          action: 'tool.call.before',
          target: 'call_1',
          createdAt: Timestamp(seconds: Int64(1795000000)),
          payload: auditgrpc.AuditPayload(
            state: auditgrpc.AuditPayloadState.AUDIT_PAYLOAD_STATE_PRESENT,
            toolName: 'files.read',
          ),
        ),
      ],
      page: commonpb.PageResponse(nextCursor: 'cursor-2'),
    );
  }
}
