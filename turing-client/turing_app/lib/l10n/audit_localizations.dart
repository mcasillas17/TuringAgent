import '../models/audit.dart';
import 'generated/app_localizations.dart';

/// Exhaustive copy helpers for audit enums so a state added to the wire never
/// falls through to a blank or misleading label.
String localizedAuditPayloadStateLabel(
  AppLocalizations l10n,
  AuditPayloadState state, {
  required bool hasDisclosedFields,
}) {
  switch (state) {
    case AuditPayloadState.unspecified:
      return l10n.auditPayloadStateUnspecifiedLabel;
    case AuditPayloadState.absent:
      return l10n.auditPayloadStateAbsentLabel;
    case AuditPayloadState.present:
      return hasDisclosedFields
          ? l10n.auditPayloadStatePresentLabel
          : l10n.auditPayloadStatePresentMetadataOnlyLabel;
    case AuditPayloadState.scrubbed:
      return l10n.auditPayloadStateScrubbedLabel;
  }
}

String localizedAuditPayloadStateDetail(
  AppLocalizations l10n,
  AuditPayloadState state,
) {
  switch (state) {
    case AuditPayloadState.unspecified:
      return l10n.auditPayloadStateUnspecifiedDetail;
    case AuditPayloadState.absent:
      return l10n.auditPayloadStateAbsentDetail;
    case AuditPayloadState.present:
      return l10n.auditPayloadStatePresentMetadataOnlyDetail;
    case AuditPayloadState.scrubbed:
      return l10n.auditPayloadStateScrubbedDetail;
  }
}

String localizedAuditOrderLabel(AppLocalizations l10n, AuditOrder order) {
  switch (order) {
    case AuditOrder.descending:
      return l10n.auditOrderNewest;
    case AuditOrder.ascending:
      return l10n.auditOrderOldest;
  }
}
