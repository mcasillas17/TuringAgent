import 'attachment.dart';
import 'run_state.dart';

enum TranscriptItemKind { unknown, text, toolCall, runNotice, approval }

enum TranscriptToolStatus { unknown, running, completed, failed, denied }

enum TranscriptApprovalStatus {
  unknown,
  pending,
  approved,
  denied,
  expired,
  consumed,
}

/// One durable, chronologically interleaved entry projected for an assistant
/// run (EVT-001). Carries no [RunState] so [Message.runState] remains the sole
/// durable lifecycle authority (TUR-009).
class TranscriptItem {
  const TranscriptItem({
    required this.kind,
    required this.eventSequence,
    int? lastEventSequence,
    this.createdAt,
    this.text = '',
    this.toolCallId = '',
    this.toolName = '',
    this.serverName = '',
    this.toolStatus = TranscriptToolStatus.unknown,
    this.toolCategory = '',
    this.noticeNote = '',
    this.noticeCategory = '',
    this.noticeAttempt = 0,
    this.noticeMaxAttempts = 0,
    this.noticeStateVersion = 0,
    this.approvalId = '',
    this.approvalToolCallId = '',
    this.approvalToolName = '',
    this.approvalStatus = TranscriptApprovalStatus.unknown,
  }) : lastEventSequence = lastEventSequence ?? eventSequence;

  final TranscriptItemKind kind;
  final int eventSequence;
  final int lastEventSequence;
  final DateTime? createdAt;

  final String text;

  final String toolCallId;
  final String toolName;
  final String serverName;
  final TranscriptToolStatus toolStatus;
  final String toolCategory;

  final String noticeNote;
  final String noticeCategory;
  final int noticeAttempt;
  final int noticeMaxAttempts;
  final int noticeStateVersion;

  final String approvalId;
  final String approvalToolCallId;
  final String approvalToolName;
  final TranscriptApprovalStatus approvalStatus;
}

class MessagePage {
  const MessagePage({required this.messages, this.latestEventSequence = 0});

  final List<Message> messages;
  final int latestEventSequence;
}

class Message {
  const Message({
    required this.messageId,
    this.runId,
    this.runState,
    required this.role,
    required this.content,
    this.contentType = 'text',
    required this.sequence,
    this.eventSequence = 0,
    this.transcriptItems = const [],
    this.attachments = const [],
    required this.createdAt,
  });

  final String messageId;
  final String? runId;
  final RunState? runState;
  final String role;
  final String content;

  /// What kind of row this is beyond its role — `delegation_results` (a join)
  /// and `delegation_notice` render as their own rows, not as answers.
  final String contentType;
  final int sequence;

  /// Durable session event sequence anchoring this message in the session's
  /// monotonic event timeline (0 when absent on legacy rows).
  final int eventSequence;

  /// Chronologically ordered interleaved transcript items projected for this
  /// message's run (empty for user/system messages, plain single-segment
  /// completed answers, legacy rows without events, and search results).
  final List<TranscriptItem> transcriptItems;

  /// Sanitized typed attachments bound to this message (metadata only; bytes
  /// load on demand via AttachmentService).
  final List<AttachmentSummary> attachments;
  final DateTime createdAt;

  factory Message.fromJson(Map<String, dynamic> json) {
    final rawRunId = json['runId'] ?? json['run_id'];
    final rawEventSeq = json['eventSequence'] ?? json['event_sequence'];
    return Message(
      messageId: (json['messageId'] ?? json['id']) as String,
      runId: rawRunId is String && rawRunId.isNotEmpty ? rawRunId : null,
      runState: null,
      role: json['role'] as String,
      content: json['content'] as String,
      contentType: json['contentType'] as String? ?? 'text',
      sequence: (json['sequence'] as num).toInt(),
      eventSequence: rawEventSeq is num ? rawEventSeq.toInt() : 0,
      createdAt: DateTime.parse(json['createdAt'] as String),
    );
  }
}
