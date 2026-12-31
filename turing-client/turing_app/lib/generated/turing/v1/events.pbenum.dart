// This is a generated file - do not edit.
//
// Generated from turing/v1/events.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:core' as $core;

import 'package:protobuf/protobuf.dart' as $pb;

class TuringEventType extends $pb.ProtobufEnum {
  static const TuringEventType TURING_EVENT_TYPE_UNSPECIFIED =
      TuringEventType._(
          0, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_UNSPECIFIED');
  static const TuringEventType TURING_EVENT_TYPE_MESSAGE_STARTED =
      TuringEventType._(
          1, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_MESSAGE_STARTED');
  static const TuringEventType TURING_EVENT_TYPE_MESSAGE_DELTA =
      TuringEventType._(
          2, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_MESSAGE_DELTA');
  static const TuringEventType TURING_EVENT_TYPE_MESSAGE_COMPLETED =
      TuringEventType._(
          3, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_MESSAGE_COMPLETED');
  static const TuringEventType TURING_EVENT_TYPE_AGENT_RUN_QUEUED =
      TuringEventType._(
          4, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_AGENT_RUN_QUEUED');
  static const TuringEventType TURING_EVENT_TYPE_AGENT_RUN_STARTED =
      TuringEventType._(
          5, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_AGENT_RUN_STARTED');
  static const TuringEventType TURING_EVENT_TYPE_AGENT_RUN_STEP =
      TuringEventType._(
          6, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_AGENT_RUN_STEP');
  static const TuringEventType TURING_EVENT_TYPE_AGENT_RUN_COMPLETED =
      TuringEventType._(
          7, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_AGENT_RUN_COMPLETED');
  static const TuringEventType TURING_EVENT_TYPE_AGENT_RUN_FAILED =
      TuringEventType._(
          8, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_AGENT_RUN_FAILED');
  static const TuringEventType TURING_EVENT_TYPE_AGENT_RUN_CANCELLED =
      TuringEventType._(
          9, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_AGENT_RUN_CANCELLED');
  static const TuringEventType TURING_EVENT_TYPE_TOOL_CALL_STARTED =
      TuringEventType._(
          10, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_TOOL_CALL_STARTED');
  static const TuringEventType TURING_EVENT_TYPE_TOOL_CALL_COMPLETED =
      TuringEventType._(
          11, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_TOOL_CALL_COMPLETED');
  static const TuringEventType TURING_EVENT_TYPE_TOOL_CALL_FAILED =
      TuringEventType._(
          12, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_TOOL_CALL_FAILED');
  static const TuringEventType TURING_EVENT_TYPE_TOOL_CALL_DENIED =
      TuringEventType._(
          13, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_TOOL_CALL_DENIED');
  static const TuringEventType TURING_EVENT_TYPE_APPROVAL_REQUESTED =
      TuringEventType._(
          14, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_APPROVAL_REQUESTED');
  static const TuringEventType TURING_EVENT_TYPE_APPROVAL_APPROVED =
      TuringEventType._(
          15, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_APPROVAL_APPROVED');
  static const TuringEventType TURING_EVENT_TYPE_APPROVAL_DENIED =
      TuringEventType._(
          16, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_APPROVAL_DENIED');
  static const TuringEventType TURING_EVENT_TYPE_APPROVAL_EXPIRED =
      TuringEventType._(
          17, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_APPROVAL_EXPIRED');
  static const TuringEventType TURING_EVENT_TYPE_APPROVAL_CONSUMED =
      TuringEventType._(
          18, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_APPROVAL_CONSUMED');
  static const TuringEventType TURING_EVENT_TYPE_ERROR =
      TuringEventType._(19, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_ERROR');
  static const TuringEventType TURING_EVENT_TYPE_SYSTEM =
      TuringEventType._(20, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_SYSTEM');
  static const TuringEventType TURING_EVENT_TYPE_SESSION_UPDATED =
      TuringEventType._(
          21, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_SESSION_UPDATED');
  static const TuringEventType TURING_EVENT_TYPE_SESSION_DELETED =
      TuringEventType._(
          22, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_SESSION_DELETED');
  static const TuringEventType TURING_EVENT_TYPE_AGENT_RUN_STATE_CHANGED =
      TuringEventType._(23,
          _omitEnumNames ? '' : 'TURING_EVENT_TYPE_AGENT_RUN_STATE_CHANGED');

  /// On the parent's stream, once, when a Turing run delegates a task. The
  /// payload names the delegation, the child run and session, and the
  /// specialist; its summary is written by the orchestrator, never a model.
  static const TuringEventType TURING_EVENT_TYPE_DELEGATION_STARTED =
      TuringEventType._(
          24, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_DELEGATION_STARTED');

  /// On the parent's stream, whenever what a delegated task's card shows
  /// changes: queued, working (recovering is shown as working), waiting for
  /// an approval (naming it in approvalId), and how it ended. The payload is
  /// DELEGATION_STARTED's with the new state; its summary is written by the
  /// orchestrator, never a model. Nothing is appended once the parent's
  /// conversation is being deleted.
  static const TuringEventType TURING_EVENT_TYPE_DELEGATION_UPDATED =
      TuringEventType._(
          25, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_DELEGATION_UPDATED');

  /// On the parent's stream, once per delegation, when the run's tasks are
  /// joined back into its conversation. The payload names the delegation, the
  /// child run and session, the specialist, its terminal state and the
  /// continuation that answers from the results; its summary is written by the
  /// orchestrator, never a model.
  static const TuringEventType TURING_EVENT_TYPE_DELEGATION_FINISHED =
      TuringEventType._(
          26, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_DELEGATION_FINISHED');

  /// On SubscribeSessionUpdates only, with no session, run or payload:
  /// something the Needs-you queue lists may have changed, so read
  /// AttentionService.ListAttention again. A hint, never the change itself.
  static const TuringEventType TURING_EVENT_TYPE_ATTENTION_CHANGED =
      TuringEventType._(
          27, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_ATTENTION_CHANGED');

  /// On the parent's stream, once, when a registered MCP tools/call returns a
  /// durable remote task that releases the worker slot (MCPP-005). Carries only
  /// Turing's operation_id, never the remote peer's opaque taskId.
  static const TuringEventType TURING_EVENT_TYPE_MCP_OPERATION_STARTED =
      TuringEventType._(
          28, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_MCP_OPERATION_STARTED');

  /// On the parent's stream, whenever a deferred remote MCP operation's card
  /// state, cancellation receipt, or summary changes.
  static const TuringEventType TURING_EVENT_TYPE_MCP_OPERATION_UPDATED =
      TuringEventType._(
          29, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_MCP_OPERATION_UPDATED');

  /// On the parent's stream, once per deferred remote MCP operation, when it is
  /// joined into a continuation (naming continuationRunId) or abandoned because
  /// the parent turn ended.
  static const TuringEventType TURING_EVENT_TYPE_MCP_OPERATION_FINISHED =
      TuringEventType._(
          30, _omitEnumNames ? '' : 'TURING_EVENT_TYPE_MCP_OPERATION_FINISHED');

  /// On the session stream when a safe MCP tool call or deferred operation
  /// requests user-answered 2026-07-28 form input (MCPP-007). Carries only
  /// Turing's elicitation_id and bounded metadata — never opaque requestState
  /// or remote taskId.
  static const TuringEventType TURING_EVENT_TYPE_MCP_ELICITATION_REQUESTED =
      TuringEventType._(31,
          _omitEnumNames ? '' : 'TURING_EVENT_TYPE_MCP_ELICITATION_REQUESTED');

  /// On the session stream when an MCP form elicitation is submitted, declined,
  /// cancelled, expired, or failed. Never carries raw user form answers.
  static const TuringEventType TURING_EVENT_TYPE_MCP_ELICITATION_RESOLVED =
      TuringEventType._(32,
          _omitEnumNames ? '' : 'TURING_EVENT_TYPE_MCP_ELICITATION_RESOLVED');

  static const $core.List<TuringEventType> values = <TuringEventType>[
    TURING_EVENT_TYPE_UNSPECIFIED,
    TURING_EVENT_TYPE_MESSAGE_STARTED,
    TURING_EVENT_TYPE_MESSAGE_DELTA,
    TURING_EVENT_TYPE_MESSAGE_COMPLETED,
    TURING_EVENT_TYPE_AGENT_RUN_QUEUED,
    TURING_EVENT_TYPE_AGENT_RUN_STARTED,
    TURING_EVENT_TYPE_AGENT_RUN_STEP,
    TURING_EVENT_TYPE_AGENT_RUN_COMPLETED,
    TURING_EVENT_TYPE_AGENT_RUN_FAILED,
    TURING_EVENT_TYPE_AGENT_RUN_CANCELLED,
    TURING_EVENT_TYPE_TOOL_CALL_STARTED,
    TURING_EVENT_TYPE_TOOL_CALL_COMPLETED,
    TURING_EVENT_TYPE_TOOL_CALL_FAILED,
    TURING_EVENT_TYPE_TOOL_CALL_DENIED,
    TURING_EVENT_TYPE_APPROVAL_REQUESTED,
    TURING_EVENT_TYPE_APPROVAL_APPROVED,
    TURING_EVENT_TYPE_APPROVAL_DENIED,
    TURING_EVENT_TYPE_APPROVAL_EXPIRED,
    TURING_EVENT_TYPE_APPROVAL_CONSUMED,
    TURING_EVENT_TYPE_ERROR,
    TURING_EVENT_TYPE_SYSTEM,
    TURING_EVENT_TYPE_SESSION_UPDATED,
    TURING_EVENT_TYPE_SESSION_DELETED,
    TURING_EVENT_TYPE_AGENT_RUN_STATE_CHANGED,
    TURING_EVENT_TYPE_DELEGATION_STARTED,
    TURING_EVENT_TYPE_DELEGATION_UPDATED,
    TURING_EVENT_TYPE_DELEGATION_FINISHED,
    TURING_EVENT_TYPE_ATTENTION_CHANGED,
    TURING_EVENT_TYPE_MCP_OPERATION_STARTED,
    TURING_EVENT_TYPE_MCP_OPERATION_UPDATED,
    TURING_EVENT_TYPE_MCP_OPERATION_FINISHED,
    TURING_EVENT_TYPE_MCP_ELICITATION_REQUESTED,
    TURING_EVENT_TYPE_MCP_ELICITATION_RESOLVED,
  ];

  static final $core.List<TuringEventType?> _byValue =
      $pb.ProtobufEnum.$_initByValueList(values, 32);
  static TuringEventType? valueOf($core.int value) =>
      value < 0 || value >= _byValue.length ? null : _byValue[value];

  const TuringEventType._(super.value, super.name);
}

const $core.bool _omitEnumNames =
    $core.bool.fromEnvironment('protobuf.omit_enum_names');
