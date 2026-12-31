/// Public, reopenable state of one deferred remote MCP operation (MCPP-005/006),
/// identified solely by Turing's [operationId] — never carrying the remote
/// peer's opaque bearer `taskId`.
class RemoteOperation {
  const RemoteOperation({
    required this.operationId,
    required this.parentRunId,
    this.sessionId = '',
    this.serverId = '',
    this.serverName = '',
    this.toolName = '',
    this.endpointHost = '',
    this.state = 'pending',
    this.cancelState = 'none',
    this.cancelReceiptSummary = '',
    this.summary = '',
    this.statusMessage = '',
    this.resultIsError = false,
    this.errorCode = '',
    this.joined = false,
    this.continuationRunId = '',
    this.createdAt = '',
    this.updatedAt = '',
    this.deadlineAt = '',
    this.finishedAt = '',
    this.pendingElicitationId = '',
  });

  final String operationId;
  final String sessionId;

  /// The Turing turn that launched this remote MCP task; its card sits under
  /// that turn's answer.
  final String parentRunId;
  final String serverId;
  final String serverName;
  final String toolName;
  final String endpointHost;

  /// One of: `pending`, `working`, `waiting_input`, `cancel_requested`,
  /// `completed`, `failed`, `cancelled`, `unknown_outcome`.
  final String state;

  /// One of: `none`, `requested`, `acknowledged`, `confirmed`, `uncertain`,
  /// `revoked`.
  final String cancelState;

  /// Explicit orchestrator-authored cancellation receipt.
  final String cancelReceiptSummary;

  /// One-line orchestrator-authored summary.
  final String summary;

  /// Bounded, redacted, sanitized peer status message (never trusted prose).
  final String statusMessage;

  /// True when [state] is `completed` and the remote tool returned
  /// `isError: true`.
  final bool resultIsError;
  final String errorCode;
  final bool joined;

  /// The local-model continuation run that answered from this operation's
  /// joined result.
  final String continuationRunId;
  final String createdAt;
  final String updatedAt;
  final String deadlineAt;
  final String finishedAt;

  /// Turing's pending elicitation_id while [state] is `waiting_input`.
  final String pendingElicitationId;

  String get toolLabel =>
      serverName.isEmpty ? toolName : '$serverName/$toolName';

  bool get isWaitingInput =>
      state == 'waiting_input' && pendingElicitationId.isNotEmpty;

  bool get isTerminal => isTerminalState(state);

  /// Only non-terminal operations that do not already have a cancellation
  /// request in flight expose the Cancel button.
  bool get canCancel => !isTerminal && state != 'cancel_requested';

  bool get hasCancelReceipt =>
      cancelReceiptSummary.isNotEmpty ||
      (cancelState.isNotEmpty && cancelState != 'none');

  static bool isTerminalState(String value) =>
      value == 'completed' ||
      value == 'failed' ||
      value == 'cancelled' ||
      value == 'unknown_outcome';

  static int _stateRank(String value) => switch (value) {
    'pending' => 1,
    'working' || 'waiting_input' => 2,
    'cancel_requested' => 3,
    'completed' || 'failed' || 'cancelled' || 'unknown_outcome' => 4,
    _ => 0,
  };

  static int _cancelRank(String value) => switch (value) {
    'none' => 0,
    'requested' => 1,
    'acknowledged' => 2,
    'confirmed' || 'uncertain' || 'revoked' => 3,
    _ => 0,
  };

  /// Reconciles an incoming durable snapshot or RPC response against [current],
  /// refusing out-of-order regressions (a non-terminal update never overwrites
  /// an already-terminal card, and `working`/`pending` never overwrite
  /// `cancel_requested`).
  static RemoteOperation merge(
    RemoteOperation? current,
    RemoteOperation incoming,
  ) {
    if (current == null) return incoming;
    if (current.operationId != incoming.operationId) return current;

    final currentRank = _stateRank(current.state);
    final incomingRank = _stateRank(incoming.state);

    if (current.isTerminal && !incoming.isTerminal) {
      // Preserve terminal truth; only absorb newly arrived join metadata.
      if (incoming.continuationRunId.isNotEmpty &&
          current.continuationRunId.isEmpty) {
        return RemoteOperation(
          operationId: current.operationId,
          sessionId: current.sessionId.isNotEmpty
              ? current.sessionId
              : incoming.sessionId,
          parentRunId: current.parentRunId,
          serverId: current.serverId,
          serverName: current.serverName,
          toolName: current.toolName,
          endpointHost: current.endpointHost,
          state: current.state,
          cancelState: current.cancelState,
          cancelReceiptSummary: current.cancelReceiptSummary,
          summary: current.summary,
          statusMessage: current.statusMessage,
          resultIsError: current.resultIsError,
          errorCode: current.errorCode,
          joined: current.joined || incoming.joined,
          continuationRunId: incoming.continuationRunId,
          createdAt: current.createdAt,
          updatedAt: current.updatedAt,
          deadlineAt: current.deadlineAt,
          finishedAt: current.finishedAt,
        );
      }
      return current;
    }

    // Never regress cancel_requested back to pending/working on an out-of-order
    // poll event.
    if (incomingRank < currentRank) {
      return current;
    }

    // Never regress a more specific cancellation receipt to an earlier stage.
    final keepCurrentCancel =
        _cancelRank(incoming.cancelState) < _cancelRank(current.cancelState);

    return RemoteOperation(
      operationId: incoming.operationId,
      sessionId: incoming.sessionId.isNotEmpty
          ? incoming.sessionId
          : current.sessionId,
      parentRunId: incoming.parentRunId.isNotEmpty
          ? incoming.parentRunId
          : current.parentRunId,
      serverId: incoming.serverId.isNotEmpty
          ? incoming.serverId
          : current.serverId,
      serverName: incoming.serverName.isNotEmpty
          ? incoming.serverName
          : current.serverName,
      toolName: incoming.toolName.isNotEmpty
          ? incoming.toolName
          : current.toolName,
      endpointHost: incoming.endpointHost.isNotEmpty
          ? incoming.endpointHost
          : current.endpointHost,
      state: incoming.state.isNotEmpty ? incoming.state : current.state,
      cancelState: keepCurrentCancel
          ? current.cancelState
          : (incoming.cancelState.isNotEmpty
                ? incoming.cancelState
                : current.cancelState),
      cancelReceiptSummary: keepCurrentCancel
          ? current.cancelReceiptSummary
          : (incoming.cancelReceiptSummary.isNotEmpty
                ? incoming.cancelReceiptSummary
                : current.cancelReceiptSummary),
      summary: incoming.summary.isNotEmpty ? incoming.summary : current.summary,
      statusMessage: incoming.statusMessage.isNotEmpty
          ? incoming.statusMessage
          : current.statusMessage,
      resultIsError: incoming.state == 'completed'
          ? incoming.resultIsError
          : current.resultIsError,
      errorCode: incoming.errorCode.isNotEmpty
          ? incoming.errorCode
          : current.errorCode,
      joined: current.joined || incoming.joined,
      continuationRunId: incoming.continuationRunId.isNotEmpty
          ? incoming.continuationRunId
          : current.continuationRunId,
      createdAt: incoming.createdAt.isNotEmpty
          ? incoming.createdAt
          : current.createdAt,
      updatedAt: incoming.updatedAt.isNotEmpty
          ? incoming.updatedAt
          : current.updatedAt,
      deadlineAt: incoming.deadlineAt.isNotEmpty
          ? incoming.deadlineAt
          : current.deadlineAt,
      finishedAt: incoming.finishedAt.isNotEmpty
          ? incoming.finishedAt
          : current.finishedAt,
      pendingElicitationId: incoming.state == 'waiting_input'
          ? (incoming.pendingElicitationId.isNotEmpty
                ? incoming.pendingElicitationId
                : current.pendingElicitationId)
          : '',
    );
  }

  /// Applies a `mcp.operation.*` stream event payload onto [current].
  static RemoteOperation? fromEvent(
    RemoteOperation? current,
    Map<String, dynamic> payload,
  ) {
    String read(String key) {
      final value = payload[key];
      return value is String ? value : '';
    }

    final id = read('operationId');
    if (id.isEmpty) return current;
    if (current != null && current.operationId != id) return current;
    final parentRunId = read('parentRunId').isNotEmpty
        ? read('parentRunId')
        : (current?.parentRunId ?? '');
    if (parentRunId.isEmpty) return current;

    final rawIsError = payload['resultIsError'];
    final rawJoined = payload['joined'];
    final incoming = RemoteOperation(
      operationId: id,
      sessionId: read('sessionId'),
      parentRunId: parentRunId,
      serverId: read('serverId'),
      serverName: read('serverName'),
      toolName: read('toolName'),
      endpointHost: read('endpointHost'),
      state: read('state').isNotEmpty
          ? read('state')
          : (current?.state ?? 'pending'),
      cancelState: read('cancelState').isNotEmpty
          ? read('cancelState')
          : (current?.cancelState ?? 'none'),
      cancelReceiptSummary: read('cancelReceiptSummary'),
      summary: read('summary'),
      statusMessage: read('statusMessage'),
      resultIsError: rawIsError is bool
          ? rawIsError
          : (current?.resultIsError ?? false),
      errorCode: read('errorCode'),
      joined: rawJoined is bool ? rawJoined : (current?.joined ?? false),
      continuationRunId: read('continuationRunId'),
      createdAt: read('createdAt'),
      updatedAt: read('updatedAt'),
      deadlineAt: read('deadlineAt'),
      finishedAt: read('finishedAt'),
      pendingElicitationId: read('pendingElicitationId'),
    );
    return merge(current, incoming);
  }
}

/// Explicit response from [TuringApi.cancelRemoteOperation], pairing the
/// updated durable operation state with an orchestrator-authored receipt.
class CancelRemoteOperationReceipt {
  const CancelRemoteOperationReceipt({
    required this.operation,
    required this.receiptSummary,
  });

  final RemoteOperation operation;
  final String receiptSummary;
}
