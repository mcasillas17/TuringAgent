/// Lifecycle status of a structured prospective-memory reminder (PRS-001).
enum ReminderStatus {
  pending('Pending'),
  due('Due'),
  delivered('Delivered'),
  snoozed('Snoozed'),
  completed('Completed'),
  cancelled('Cancelled'),
  unknown('Unknown');

  const ReminderStatus(this.label);

  final String label;

  bool get isTerminal => this == completed || this == cancelled;
}

/// Outward delivery state of a reminder (PRS-001, F14). Missed, refused, and
/// quiet-fenced deliveries stay explicitly visible in Needs-you.
enum ReminderDeliveryStatus {
  none('Not delivered yet'),
  inAppOnly('In-app only'),
  queued('Queued for channel'),
  sent('Sent to channel'),
  missed('Missed delivery'),
  refused('Delivery refused'),
  skippedQuiet('Held by quiet switch'),
  unknown('Unknown delivery state');

  const ReminderDeliveryStatus(this.label);

  final String label;

  bool get isMissedOrHeld =>
      this == missed || this == refused || this == skippedQuiet;
}

/// A structured prospective-memory reminder or intended action (PRS-001).
/// Never stored as prose inside memory beliefs and never runs tools unattended.
class Reminder {
  const Reminder({
    required this.reminderId,
    required this.title,
    this.body = '',
    required this.dueAt,
    required this.timezone,
    this.localDueWall = '',
    required this.status,
    this.stateVersion = 1,
    this.lastDeliveredVersion = 0,
    this.lastDeliveredAt,
    this.deliveryStatus = ReminderDeliveryStatus.none,
    this.deliveryReasonCode = '',
    this.snoozedUntil,
    this.completedAt,
    this.cancelledAt,
    this.sessionId = '',
    this.automationId = '',
    this.channelBindingId = '',
    this.createdAt,
    this.updatedAt,
  });

  final String reminderId;
  final String title;
  final String body;
  final DateTime? dueAt;
  final String timezone;
  final String localDueWall;
  final ReminderStatus status;
  final int stateVersion;
  final int lastDeliveredVersion;
  final DateTime? lastDeliveredAt;
  final ReminderDeliveryStatus deliveryStatus;
  final String deliveryReasonCode;
  final DateTime? snoozedUntil;
  final DateTime? completedAt;
  final DateTime? cancelledAt;
  final String sessionId;
  final String automationId;
  final String channelBindingId;
  final DateTime? createdAt;
  final DateTime? updatedAt;
}
