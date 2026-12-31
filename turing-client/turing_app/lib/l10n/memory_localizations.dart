import '../models/memory.dart';
import '../models/remote_egress.dart';
import 'generated/app_localizations.dart';

/// The one place a memory status becomes a sentence.
///
/// Every function here is an exhaustive switch with no `default`: a status this
/// client learns to decode tomorrow forces a deliberate sentence rather than
/// falling into whichever arm happens to be last. That matters more here than
/// elsewhere, because the whole point of these values is to say what could not
/// be read — a silent fallback would turn a broken vault into a blank line.
String localizedMemoryUnavailableCopy(
  AppLocalizations l10n,
  MemoryUnavailableReason reason,
) {
  switch (reason) {
    // "The server did not say" is its own answer, and it is not "fine": a
    // client that collapsed it into NONE would render an unanswered read as a
    // healthy one.
    case MemoryUnavailableReason.unspecified:
      return l10n.memoryReasonUnspecified;
    case MemoryUnavailableReason.none:
      return l10n.memoryReasonNone;
    case MemoryUnavailableReason.disabled:
      return l10n.memoryReasonDisabled;
    case MemoryUnavailableReason.vaultMissing:
      return l10n.memoryReasonVaultMissing;
    case MemoryUnavailableReason.vaultUnreadable:
      return l10n.memoryReasonVaultUnreadable;
    case MemoryUnavailableReason.contentParseFailed:
      return l10n.memoryReasonContentParseFailed;
    case MemoryUnavailableReason.contentTooLarge:
      return l10n.memoryReasonContentTooLarge;
  }
}

String localizedMemoryNoteStatusCopy(
  AppLocalizations l10n,
  MemoryNoteStatus status,
) {
  switch (status) {
    case MemoryNoteStatus.unspecified:
      return l10n.memoryStatusUnspecified;
    case MemoryNoteStatus.managed:
      return l10n.memoryStatusManaged;
    case MemoryNoteStatus.unmanaged:
      return l10n.memoryStatusUnmanaged;
    case MemoryNoteStatus.withdrawn:
      return l10n.memoryStatusWithdrawn;
  }
}

String localizedMemoryCandidateStateCopy(
  AppLocalizations l10n,
  MemoryCandidateState state,
) {
  switch (state) {
    case MemoryCandidateState.unspecified:
      return l10n.memoryCandidateStateUnspecified;
    case MemoryCandidateState.pending:
      return l10n.memoryCandidateStatePending;
    case MemoryCandidateState.promoted:
      return l10n.memoryCandidateStatePromoted;
    case MemoryCandidateState.rejected:
      return l10n.memoryCandidateStateRejected;
    case MemoryCandidateState.withdrawn:
      return l10n.memoryCandidateStateWithdrawn;
    case MemoryCandidateState.profileApplying:
      return l10n.memoryCandidateStateProfileApplying;
  }
}

String localizedMemoryCandidateKindCopy(
  AppLocalizations l10n,
  MemoryCandidateKind kind,
) {
  switch (kind) {
    case MemoryCandidateKind.unspecified:
      return l10n.memoryCandidateKindUnspecified;
    case MemoryCandidateKind.belief:
      return l10n.memoryCandidateKindBelief;
    case MemoryCandidateKind.profileEdit:
      return l10n.memoryCandidateKindProfileEdit;
  }
}

String localizedMemorySensitivityCopy(
  AppLocalizations l10n,
  MemorySensitivity sensitivity,
) {
  switch (sensitivity) {
    case MemorySensitivity.unspecified:
      return l10n.memorySensitivityUnspecified;
    case MemorySensitivity.localOnly:
      return l10n.memorySensitivityLocalOnly;
    case MemorySensitivity.remoteOk:
      return l10n.memorySensitivityRemoteOk;
    case MemorySensitivity.agentShareable:
      return l10n.memorySensitivityAgentShareable;
  }
}

String localizedMemoryCandidateOriginCopy(
  AppLocalizations l10n,
  MemoryCandidateOrigin origin,
) {
  switch (origin) {
    case MemoryCandidateOrigin.autoExtract:
      return l10n.memoryCandidateOriginAutoExtract;
    case MemoryCandidateOrigin.tool:
      return l10n.memoryCandidateOriginTool;
    case MemoryCandidateOrigin.externalMcp:
      return l10n.memoryCandidateOriginExternalMcp;
    case MemoryCandidateOrigin.unspecified:
      return l10n.memoryCandidateOriginUnspecified;
  }
}

String localizedMemoryRevisionActionCopy(
  AppLocalizations l10n,
  MemoryNoteRevisionAction action,
) {
  switch (action) {
    case MemoryNoteRevisionAction.promoted:
      return l10n.memoryRevisionActionPromoted;
    case MemoryNoteRevisionAction.superseded:
      return l10n.memoryRevisionActionSuperseded;
    case MemoryNoteRevisionAction.reverted:
      return l10n.memoryRevisionActionReverted;
    case MemoryNoteRevisionAction.reconciled:
      return l10n.memoryRevisionActionReconciled;
    case MemoryNoteRevisionAction.unspecified:
      return l10n.memoryRevisionActionUnspecified;
  }
}

String localizedMemoryTraceEventKindCopy(
  AppLocalizations l10n,
  MemoryTraceEventKind kind,
) {
  switch (kind) {
    case MemoryTraceEventKind.unspecified:
      return l10n.memoryTraceEventUnspecified;
    case MemoryTraceEventKind.retrieved:
      return l10n.memoryTraceEventRetrieved;
    case MemoryTraceEventKind.injected:
      return l10n.memoryTraceEventInjected;
    case MemoryTraceEventKind.suppressed:
      return l10n.memoryTraceEventSuppressed;
    case MemoryTraceEventKind.extracted:
      return l10n.memoryTraceEventExtracted;
    case MemoryTraceEventKind.promoted:
      return l10n.memoryTraceEventPromoted;
    case MemoryTraceEventKind.rejected:
      return l10n.memoryTraceEventRejected;
    case MemoryTraceEventKind.superseded:
      return l10n.memoryTraceEventSuperseded;
    case MemoryTraceEventKind.reverted:
      return l10n.memoryTraceEventReverted;
    case MemoryTraceEventKind.deleted:
      return l10n.memoryTraceEventDeleted;
  }
}

String localizedMemoryTraceSourceKindCopy(
  AppLocalizations l10n,
  MemoryTraceSourceKind source,
) {
  switch (source) {
    case MemoryTraceSourceKind.unspecified:
      return l10n.memoryTraceSourceUnspecified;
    case MemoryTraceSourceKind.pinned:
      return l10n.memoryTraceSourcePinned;
    case MemoryTraceSourceKind.lexical:
      return l10n.memoryTraceSourceLexical;
    case MemoryTraceSourceKind.cjk:
      return l10n.memoryTraceSourceCjk;
    case MemoryTraceSourceKind.semantic:
      return l10n.memoryTraceSourceSemantic;
    case MemoryTraceSourceKind.toolEvidence:
      return l10n.memoryTraceSourceToolEvidence;
    case MemoryTraceSourceKind.vault:
      return l10n.memoryTraceSourceVault;
  }
}

String localizedMemoryTraceScoreBucketCopy(
  AppLocalizations l10n,
  MemoryTraceScoreBucket bucket,
) {
  switch (bucket) {
    case MemoryTraceScoreBucket.high:
      return l10n.memoryTraceScoreHigh;
    case MemoryTraceScoreBucket.medium:
      return l10n.memoryTraceScoreMedium;
    case MemoryTraceScoreBucket.low:
      return l10n.memoryTraceScoreLow;
    case MemoryTraceScoreBucket.pinned:
      return l10n.memoryTraceScorePinned;
    case MemoryTraceScoreBucket.unspecified:
      return l10n.memoryTraceScoreUnspecified;
  }
}

String localizedMemoryTraceReasonCopy(AppLocalizations l10n, String reason) {
  switch (reason) {
    case 'pinned_persona':
      return l10n.memoryTraceReasonPinnedPersona;
    case 'pinned_profile':
      return l10n.memoryTraceReasonPinnedProfile;
    case 'memory_search':
      return l10n.memoryTraceReasonMemorySearch;
    case 'memory_read':
      return l10n.memoryTraceReasonMemoryRead;
    case 'conversation_recall':
      return l10n.memoryTraceReasonConversationRecall;
    case 'tool_evidence_recall':
      return l10n.memoryTraceReasonToolEvidenceRecall;
    case 'session_summary':
      return l10n.memoryTraceReasonSessionSummary;
    case 'session_summary_omitted':
      return l10n.memoryTraceReasonSessionSummaryOmitted;
    case 'memory_disabled':
      return l10n.memoryTraceReasonMemoryDisabled;
    case 'tier_disabled':
      return l10n.memoryTraceReasonTierDisabled;
    case 'session_control_off':
      return l10n.memoryTraceReasonSessionControlOff;
    case 'turn_control_off':
      return l10n.memoryTraceReasonTurnControlOff;
    case 'sensitivity_local_only':
      return l10n.memoryTraceReasonSensitivityLocalOnly;
    case 'sensitivity_remote_ok':
      return l10n.memoryTraceReasonSensitivityRemoteOk;
    case 'sensitivity_blocked':
      return l10n.memoryTraceReasonSensitivityBlocked;
    case 'remote_egress_excluded':
      return l10n.memoryTraceReasonRemoteEgressExcluded;
    case 'context_budget_omitted':
      return l10n.memoryTraceReasonContextBudgetOmitted;
    case 'withdrawn':
      return l10n.memoryTraceReasonWithdrawn;
    case 'superseded':
      return l10n.memoryTraceReasonSuperseded;
    case 'content_unreadable':
      return l10n.memoryTraceReasonContentUnreadable;
    case 'auto_extract':
      return l10n.memoryTraceReasonAutoExtract;
    case 'memory_remember':
      return l10n.memoryTraceReasonMemoryRemember;
    case 'user_promoted':
      return l10n.memoryTraceReasonUserPromoted;
    case 'profile_applied':
      return l10n.memoryTraceReasonProfileApplied;
    case 'user_rejected':
      return l10n.memoryTraceReasonUserRejected;
    case 'user_superseded':
      return l10n.memoryTraceReasonUserSuperseded;
    case 'superseded_by_newer':
      return l10n.memoryTraceReasonSupersededByNewer;
    case 'user_reverted':
      return l10n.memoryTraceReasonUserReverted;
    case 'user_deleted':
      return l10n.memoryTraceReasonUserDeleted;
    case 'expired_auto_extract':
      return l10n.memoryTraceReasonExpiredAutoExtract;
    default:
      return l10n.memoryTraceReasonUnknown;
  }
}

String localizedMemoryTraceTierCopy(AppLocalizations l10n, String tier) {
  switch (tier) {
    case 'persona':
      return l10n.memoryTraceTierPersona;
    case 'profile':
      return l10n.memoryTraceTierProfile;
    case 'belief':
      return l10n.memoryTraceTierBelief;
    case 'recall':
      return l10n.memoryTraceTierRecall;
    case 'tool_evidence':
      return l10n.memoryTraceTierToolEvidence;
    default:
      return tier;
  }
}

String localizedMemoryTraceDestinationCopy(
  AppLocalizations l10n,
  String destinationKind,
) {
  switch (destinationKind) {
    case 'local':
      return l10n.memoryTraceDestLocal;
    case 'remote_model':
      return l10n.memoryTraceDestRemoteModel;
    case 'channel':
      return l10n.memoryTraceDestChannel;
    case 'mcp_export':
      return l10n.memoryTraceDestMcpExport;
    case 'a2a':
      return l10n.memoryTraceDestA2a;
    default:
      return destinationKind;
  }
}

/// The categories the consent dialog lists, in the user's words.
///
/// Exhaustive for the same reason as the rest of this file: a category added
/// to the wire and to this client, but never given a sentence, would show the
/// user a blank bullet in the one dialog that exists to tell them what leaves
/// the machine.
String localizedEgressCategoryCopy(
  AppLocalizations l10n,
  EgressDataCategory category,
) {
  switch (category) {
    case EgressDataCategory.currentMessage:
      return l10n.egressCategoryCurrentMessage;
    case EgressDataCategory.conversationHistory:
      return l10n.egressCategoryConversationHistory;
    case EgressDataCategory.crossSessionRecall:
      return l10n.egressCategoryCrossSessionRecall;
    case EgressDataCategory.memoryProfile:
      return l10n.egressCategoryMemoryProfile;
    case EgressDataCategory.skillContent:
      return l10n.egressCategorySkillContent;
    case EgressDataCategory.toolSchemas:
      return l10n.egressCategoryToolSchemas;
    case EgressDataCategory.toolArguments:
      return l10n.egressCategoryToolArguments;
    case EgressDataCategory.toolResults:
      return l10n.egressCategoryToolResults;
    case EgressDataCategory.attachments:
      return l10n.egressCategoryAttachments;
    case EgressDataCategory.images:
      return l10n.egressCategoryImages;
    case EgressDataCategory.audio:
      return l10n.egressCategoryAudio;
    case EgressDataCategory.files:
      return l10n.egressCategoryFiles;
  }
}

/// The tier a disclosed memory belongs to, in the user's words.
///
/// An unrecognised tier is called "Memory" rather than guessed at: saying
/// something true and vague beats naming a tier the server never claimed.
String localizedEgressMemoryTierCopy(
  AppLocalizations l10n,
  MemoryEgressTier tier,
) {
  switch (tier) {
    case MemoryEgressTier.persona:
      return l10n.egressMemoryTierPersona;
    case MemoryEgressTier.profile:
      return l10n.egressMemoryTierProfile;
    case MemoryEgressTier.belief:
      return l10n.egressMemoryTierBelief;
    case MemoryEgressTier.note:
      return l10n.egressMemoryTierNote;
    case MemoryEgressTier.unspecified:
      return l10n.egressMemoryTierUnspecified;
  }
}
