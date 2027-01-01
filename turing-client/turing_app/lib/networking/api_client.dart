import 'dart:async';
import 'dart:typed_data';

import 'package:grpc/grpc.dart' show GrpcError, StatusCode;

import '../models/a2a_peer.dart';
import '../models/agent_descriptor.dart';
import '../models/agent_harness.dart';
import '../models/attachment.dart';
import '../models/backend_health.dart';

export '../models/backend_health.dart';
import '../models/agent_profile.dart';
import '../models/channel.dart';
import '../models/delegation.dart';
import '../models/approval.dart';
import '../models/attention.dart';
import '../models/audit.dart';
import '../models/device.dart';
import '../models/external_agent.dart';
import '../models/inbound_a2a.dart';
import '../models/inbound_mcp.dart';
import '../models/integration.dart';
import '../models/automation.dart';
import '../models/memory.dart';
import '../models/message.dart';
import '../models/database_security.dart';
import '../models/mcp_elicitation.dart';
import '../models/reminder.dart';
import '../models/mcp_server.dart';
import '../models/model_provider.dart';
import '../models/remote_egress.dart';
import '../models/remote_operation.dart';
import '../models/run_cancellation.dart';
import '../models/search_hit.dart';
import '../models/server_settings.dart';
import '../models/session.dart';
import '../models/session_page.dart';
import '../models/session_deletion.dart';
import '../models/skill.dart';
import '../models/telemetry.dart';
import '../models/tool_descriptor.dart';
import '../models/turing_event.dart';
import '../models/watch.dart';
import '../models/webhook.dart';
import '../models/xtool.dart';

abstract class TuringApi implements RemoteEgressApi {
  Future<Map<String, dynamic>> createSession({String? title});

  Future<SessionPage> listSessionPage({
    int limit = 50,
    String? cursor,
    SessionListFilter filter = SessionListFilter.active,
  });

  Future<Session> getSession({required String sessionId});

  Future<Session> renameSession({
    required String sessionId,
    required String title,
  });

  Future<Session> archiveSession({required String sessionId});

  Future<Session> restoreSession({required String sessionId});

  /// Starts or advances an idempotent session withdrawal. The caller removes
  /// local state only after a completed receipt; an in-progress or
  /// failed-external receipt remains visible for retry.
  Future<SessionDeletionReceipt> deleteSession({required String sessionId});

  /// Content-free receipts for withdrawals that have not completed yet. This
  /// lets the client preserve a retryable placeholder after restart without
  /// redisclosing the session title or transcript.
  Future<List<SessionDeletionReceipt>> listSessionDeletionReceipts() async =>
      const [];

  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  });

  /// Withdraws a single message from an active chat conversation (MEM-011),
  /// respecting run-anchor rules and cascading through search, candidates,
  /// and provenance.
  Future<MessageDeletionResult> deleteMessage({
    required String sessionId,
    required String messageId,
  }) {
    throw const TuringApiException(
      code: 'message_delete_unsupported',
      message: 'This client cannot delete individual messages',
    );
  }

  /// Returns one bounded message page together with the session's durable
  /// event sequence captured in the same server read snapshot (EVT-001).
  /// Implementations and test fakes that override only [listMessages] inherit
  /// a compatible default with [MessagePage.latestEventSequence] set to 0.
  Future<MessagePage> listMessagePage({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async {
    final messages = await listMessages(
      sessionId: sessionId,
      limit: limit,
      before: before,
    );
    return MessagePage(messages: messages);
  }

  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  });

  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  });

  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    String? idempotencyKey,
  });

  Future<CancelRunReceipt> cancelRun({
    required String sessionId,
    required String runId,
    required String idempotencyKey,
  }) async {
    throw const TuringApiException(
      code: 'run_cancel_unsupported',
      message: 'This client cannot cancel runs',
    );
  }

  Future<RunCancellationStatus> getRunCancellation({
    required String sessionId,
    required String runId,
  }) async {
    throw const TuringApiException(
      code: 'run_cancel_unsupported',
      message: 'This client cannot read cancellation status',
    );
  }

  @override
  Future<RemoteEgressDisclosure?> prepareRemoteEgress({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
  }) async {
    if (modelProvider == localModelProvider) return null;
    throw const TuringApiException(
      code: 'remote_egress_unsupported',
      message: 'This client cannot prepare remote egress consent',
    );
  }

  @override
  Future<Map<String, dynamic>> sendMessageWithRemoteEgressConsent({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    required RemoteEgressConsent consent,
  }) {
    throw const TuringApiException(
      code: 'remote_egress_unsupported',
      message: 'This client cannot send remote egress consent',
    );
  }

  Future<ApprovalDetails> getApprovalDetails(
    String approvalId, {
    bool refreshPreview = false,
  }) {
    throw const TuringApiException(
      code: 'approval_preview_unsupported',
      message: 'This client cannot read approval previews',
    );
  }

  Future<Map<String, dynamic>> approveReviewedApproval(
    ApprovalDetails details, {
    String? comment,
  }) {
    throw const TuringApiException(
      code: 'approval_preview_unsupported',
      message: 'This client cannot submit a reviewed approval',
    );
  }

  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  });

  /// Every tool the backend has discovered from its MCP servers, with the
  /// approval policy currently attached to each.
  Future<List<ToolDescriptor>> listTools();

  Future<McpRegistrySnapshot> listMcpServers() async {
    final tools = await listTools();
    final grouped = <String, List<ToolDescriptor>>{};
    for (final tool in tools) {
      grouped.putIfAbsent(tool.serverName, () => []).add(tool);
    }
    return McpRegistrySnapshot(
      servers: [
        for (final entry in grouped.entries)
          McpServer(
            serverId: entry.key,
            name: entry.key,
            transport: 'http',
            url: '',
            tier: McpServerTier.unspecified,
            enabled: true,
            liveness: McpServerLiveness.unknown,
            statusMessage: '',
            sandboxConfined: false,
            tools: entry.value,
          ),
      ],
      unsupported: const [],
    );
  }

  Future<McpServer> setMcpServerEnabled({
    required String serverId,
    required bool enabled,
  }) {
    throw const TuringApiException(
      code: 'mcp_registry_unsupported',
      message: 'This client cannot update MCP servers',
    );
  }

  Future<ToolDescriptor> updateMcpToolPolicy({
    required String serverId,
    required String toolName,
    required ToolPolicy policy,
  }) {
    throw const TuringApiException(
      code: 'mcp_registry_unsupported',
      message: 'This client cannot update MCP tool policy',
    );
  }

  Future<void> deleteMcpServer({required String serverId}) {
    throw const TuringApiException(
      code: 'mcp_registry_unsupported',
      message: 'This client cannot delete MCP servers',
    );
  }

  /// Registers a new MCP server. [bearerToken], [customHeaders] values, and
  /// [oauth] secrets are sent to the backend as plaintext for this one call
  /// only: they are never echoed back, stored on [McpServer], or otherwise
  /// retained by the client.
  Future<McpServer> registerMcpServer({
    required String name,
    required String url,
    required McpServerTier tier,
    String bearerToken = '',
    Map<String, String> customHeaders = const {},
    McpOAuthConfigInput? oauth,
  }) {
    throw const TuringApiException(
      code: 'mcp_registry_unsupported',
      message: 'This client cannot register MCP servers',
    );
  }

  /// Reimports the backend's mcp.json configuration, registering any server
  /// not already known to it.
  Future<McpImportReport> reimportMcpJson() {
    throw const TuringApiException(
      code: 'mcp_registry_unsupported',
      message: 'This client cannot reimport MCP JSON configuration',
    );
  }

  /// Replaces the bearer token stored for an existing MCP server.
  /// [bearerToken] is sent as plaintext for this one call only and is never
  /// retained by the client.
  Future<McpServer> rotateMcpServerToken({
    required String serverId,
    required String bearerToken,
  }) {
    throw const TuringApiException(
      code: 'mcp_registry_unsupported',
      message: 'This client cannot rotate MCP server tokens',
    );
  }

  /// Replaces all stored custom HTTP headers for an existing MCP server.
  /// An empty [customHeaders] map clears them. Header values are write-only
  /// and never retained by the client.
  Future<McpServer> setMcpServerCustomHeaders({
    required String serverId,
    required Map<String, String> customHeaders,
  }) {
    throw const TuringApiException(
      code: 'mcp_registry_unsupported',
      message: 'This client cannot update MCP server custom headers',
    );
  }

  /// Replaces or clears the stored OAuth client configuration for an existing
  /// remote MCP server. Set [clear] to true (or omit [oauth]) to remove stored
  /// OAuth credentials. Secrets are write-only and never retained by the
  /// client.
  Future<McpServer> setMcpServerOAuthConfig({
    required String serverId,
    McpOAuthConfigInput? oauth,
    bool clear = false,
  }) {
    throw const TuringApiException(
      code: 'mcp_registry_unsupported',
      message: 'This client cannot update MCP server OAuth configuration',
    );
  }

  /// Every deferred remote MCP operation belonging to [sessionId], in creation
  /// order, carrying only Turing's `operationId` (never raw peer task handles).
  Future<List<RemoteOperation>> listRemoteOperations({
    required String sessionId,
  }) {
    throw const TuringApiException(
      code: 'mcp_operations_unsupported',
      message: 'This client cannot read remote MCP operations',
    );
  }

  /// Current durable state of one deferred remote MCP operation.
  Future<RemoteOperation> getRemoteOperation({required String operationId}) {
    throw const TuringApiException(
      code: 'mcp_operations_unsupported',
      message: 'This client cannot read remote MCP operations',
    );
  }

  /// Requests cooperative cancellation of a deferred remote MCP operation and
  /// returns an explicit orchestrator-authored cancellation receipt.
  Future<CancelRemoteOperationReceipt> cancelRemoteOperation({
    required String operationId,
  }) {
    throw const TuringApiException(
      code: 'mcp_operations_unsupported',
      message: 'This client cannot cancel remote MCP operations',
    );
  }

  /// Pending MCP 2026-07-28 user-answered form elicitations (MCPP-007).
  Future<List<McpElicitationRequest>> listPendingElicitations({
    String sessionId = '',
  }) {
    throw const TuringApiException(
      code: 'mcp_elicitation_unsupported',
      message: 'This client cannot list MCP form elicitations',
    );
  }

  /// Current durable state of one MCP form elicitation request.
  Future<McpElicitationRequest> getElicitation({
    required String elicitationId,
  }) {
    throw const TuringApiException(
      code: 'mcp_elicitation_unsupported',
      message: 'This client cannot read MCP form elicitations',
    );
  }

  /// Submits validated user-entered form answers (or explicit URL-mode
  /// completion confirmation) after explicit destination disclosure
  /// acknowledgment.
  Future<McpElicitationRequest> submitElicitationResponse({
    required String elicitationId,
    required Map<String, Map<String, dynamic>> answers,
    required bool egressAcknowledged,
    bool urlCompleted = false,
  }) {
    throw const TuringApiException(
      code: 'mcp_elicitation_unsupported',
      message: 'This client cannot submit MCP elicitations',
    );
  }

  /// Declines or cancels a pending MCP form elicitation without sending any
  /// form values.
  Future<McpElicitationRequest> declineElicitation({
    required String elicitationId,
    String action = 'decline',
  }) {
    throw const TuringApiException(
      code: 'mcp_elicitation_unsupported',
      message: 'This client cannot decline MCP form elicitations',
    );
  }

  /// Read-only curated MCP server discovery (CON-REG-001). Never installs,
  /// enables, or performs unapproved network requests.
  Future<CuratedMcpCatalogSnapshot> listCuratedMcpCatalog({
    String query = '',
    String namespace = '',
  }) {
    throw const TuringApiException(
      code: 'mcp_catalog_unsupported',
      message: 'This client cannot read the curated MCP catalog',
    );
  }

  /// Registers a reviewed curated MCP catalog entry (starts disabled with zero
  /// credentials and approval-required tool policies).
  Future<McpServer> importCuratedMcpServer({
    required String entryId,
    required String expectedSha256,
    String overrideName = '',
    String overrideUrl = '',
  }) {
    throw const TuringApiException(
      code: 'mcp_catalog_unsupported',
      message: 'This client cannot import curated MCP servers',
    );
  }

  /// The agents the backend can route a run to.
  Future<List<AgentDescriptor>> listAgents();

  /// Every SKILL.md discovered under the backend's skills directory.
  Future<List<Skill>> listSkills();

  /// Whether SKILLS_ROOT was reported writable by the last [listSkills] call.
  bool get skillsRootWritable => true;

  /// Lists skills along with whether SKILLS_ROOT is writable (OPS-003).
  Future<SkillLibrarySnapshot> listSkillLibrary() async {
    final skills = await listSkills();
    return SkillLibrarySnapshot(
      skills: skills,
      skillsRootWritable: skillsRootWritable,
    );
  }

  /// Enabling a skill does not implicitly approve any capability.
  Future<Skill> setSkillEnabled({
    required String skillId,
    required bool enabled,
  });

  Future<Skill> setSkillCapabilityGrant({
    required String skillId,
    required String capability,
    required bool granted,
  });

  /// Stages an incoming skill bundle in quarantine for review (SKL-002).
  Future<StagedSkillImport> stageSkillImport({
    required String skillId,
    required List<SkillBundleFile> files,
    String sourceUrl = '',
    String expectedExistingBundleHash = '',
  }) {
    throw const TuringApiException(
      code: 'skills_quarantine_unsupported',
      message: 'This client cannot stage skill imports',
    );
  }

  /// Lists pending quarantined skill imports and rollback snapshots (SKL-002).
  Future<StagedSkillImportsSnapshot> listStagedSkillImports() async {
    throw const TuringApiException(
      code: 'skills_quarantine_unsupported',
      message: 'This client cannot read staged skill imports',
    );
  }

  /// Installs a reviewed staged skill disabled with zero capability grants.
  Future<InstallStagedSkillResult> installStagedSkill({
    required String importId,
    required String expectedBundleHash,
  }) {
    throw const TuringApiException(
      code: 'skills_quarantine_unsupported',
      message: 'This client cannot install staged skills',
    );
  }

  /// Discards a pending quarantined skill bundle.
  Future<void> discardStagedSkillImport({required String importId}) {
    throw const TuringApiException(
      code: 'skills_quarantine_unsupported',
      message: 'This client cannot discard staged skills',
    );
  }

  /// Rolls back a prior skill install or edit using its rollback snapshot.
  Future<RollbackSkillInstallResult> rollbackSkillInstall({
    required String rollbackId,
    String expectedCurrentBundleHash = '',
  }) {
    throw const TuringApiException(
      code: 'skills_quarantine_unsupported',
      message: 'This client cannot roll back skill installs',
    );
  }

  /// Reads raw SKILL.md bytes and content hash for the OPS-003 editor.
  Future<SkillDocument> getSkillDocument({required String skillId}) {
    throw const TuringApiException(
      code: 'skills_editor_unsupported',
      message: 'This client cannot read raw skill documents',
    );
  }

  /// Validates an edited SKILL.md and computes diff and findings without writing.
  Future<PreviewSkillEditResult> previewSkillEdit({
    required String skillId,
    required String rawContent,
    required String expectedContentHash,
  }) {
    throw const TuringApiException(
      code: 'skills_editor_unsupported',
      message: 'This client cannot preview skill edits',
    );
  }

  /// Saves SKILL.md with compare-and-set on [expectedContentHash] (OPS-003).
  Future<SaveSkillDocumentResult> saveSkillDocument({
    required String skillId,
    required String rawContent,
    required String expectedContentHash,
    bool createNew = false,
  }) {
    throw const TuringApiException(
      code: 'skills_editor_unsupported',
      message: 'This client cannot save skill documents',
    );
  }

  /// Read-only curated Agent Skill catalog discovery (CON-REG-001).
  Future<CuratedSkillCatalogSnapshot> listCuratedSkillCatalog({
    String query = '',
    String category = '',
  }) {
    throw const TuringApiException(
      code: 'skills_catalog_unsupported',
      message: 'This client cannot read the curated skill catalog',
    );
  }

  /// Stages a reviewed curated Agent Skill strictly into SKL-002 quarantine.
  Future<StagedSkillImport> stageCuratedSkill({
    required String entryId,
    required String expectedBundleSha256,
  }) {
    throw const TuringApiException(
      code: 'skills_catalog_unsupported',
      message: 'This client cannot stage curated skills',
    );
  }

  /// Lists self-authored skill candidates (SKL-003) and improvement proposals
  /// (SKL-004).
  Future<List<SkillProposal>> listSkillProposals({
    SkillProposalStatus? status,
    String skillId = '',
  }) {
    throw const TuringApiException(
      code: 'skills_proposals_unsupported',
      message: 'This client cannot list skill proposals',
    );
  }

  /// Reads one skill proposal including live quarantine diff and side-by-side
  /// SKILL.md content while pending.
  Future<SkillProposal> getSkillProposal({required String proposalId}) {
    throw const TuringApiException(
      code: 'skills_proposals_unsupported',
      message: 'This client cannot read skill proposals',
    );
  }

  /// Installs a pending skill proposal disabled with zero capability grants.
  Future<AcceptSkillProposalResult> acceptSkillProposal({
    required String proposalId,
    required String expectedBundleHash,
  }) {
    throw const TuringApiException(
      code: 'skills_proposals_unsupported',
      message: 'This client cannot accept skill proposals',
    );
  }

  /// Discards a pending skill proposal and removes its quarantined bundle.
  Future<SkillProposal> rejectSkillProposal({required String proposalId}) {
    throw const TuringApiException(
      code: 'skills_proposals_unsupported',
      message: 'This client cannot reject skill proposals',
    );
  }

  /// Reverses an installed skill proposal back to its prior revision.
  Future<RollbackSkillProposalResult> rollbackSkillProposal({
    required String proposalId,
    String expectedCurrentBundleHash = '',
  }) {
    throw const TuringApiException(
      code: 'skills_proposals_unsupported',
      message: 'This client cannot roll back skill proposals',
    );
  }

  /// Every `team/<id>/AGENT.md` the backend found, resolved against the tools,
  /// models and policy it has now.
  ///
  /// Defaults to refusing rather than to an empty team: a client that cannot
  /// ask has not learned that there are no specialists.
  Future<List<AgentProfile>> listAgentProfiles() {
    throw const TuringApiException(
      code: 'team_unsupported',
      message: 'This client cannot read the team',
    );
  }

  /// Lists specialist profiles along with whether TEAM_ROOT is writable.
  Future<AgentProfileLibrarySnapshot> listAgentProfileLibrary() async {
    final profiles = await listAgentProfiles();
    return AgentProfileLibrarySnapshot(
      profiles: profiles,
      teamRootWritable: false,
    );
  }

  /// Reads raw AGENT.md bytes, content hash, and F8 default status (OPS-003).
  Future<AgentProfileDocument> getAgentProfileDocument({
    required String profileId,
  }) {
    throw const TuringApiException(
      code: 'team_editor_unsupported',
      message: 'This client cannot read specialist profile documents',
    );
  }

  /// Validates an edited AGENT.md, returning unified diff and whether authority
  /// fields changed without modifying disk.
  Future<PreviewAgentProfileEditResult> previewAgentProfileEdit({
    required String profileId,
    required String rawContent,
    required String expectedContentHash,
  }) {
    throw const TuringApiException(
      code: 'team_editor_unsupported',
      message: 'This client cannot preview specialist profile edits',
    );
  }

  /// Atomically saves AGENT.md with compare-and-set on [expectedContentHash].
  Future<SaveAgentProfileDocumentResult> saveAgentProfileDocument({
    required String profileId,
    required String rawContent,
    required String expectedContentHash,
    bool createNew = false,
  }) {
    throw const TuringApiException(
      code: 'team_editor_unsupported',
      message: 'This client cannot save specialist profile documents',
    );
  }

  /// Reads orchestrator-owned live runtime settings groups (OPS-002 / F22).
  Future<ServerSettingsSnapshot> getServerSettings() {
    throw const TuringApiException(
      code: 'server_settings_unsupported',
      message: 'This client cannot read server settings',
    );
  }

  /// Saves one orchestrator-owned settings group compare-and-set on its
  /// [expectedRevision] and optional [dependencyRevisions] (OPS-002 / F22 / TUR-017).
  Future<ServerSettingsUpdateResult> updateServerSettingsGroup({
    required ServerSettingsGroup group,
    required int expectedRevision,
    Map<String, int> dependencyRevisions = const {},
    DelegationServerSettings? delegation,
    ApprovalsServerSettings? approvals,
    StreamingServerSettings? streaming,
    QueueServerSettings? queue,
    RetentionServerSettings? retention,
  }) {
    throw const TuringApiException(
      code: 'server_settings_unsupported',
      message: 'This client cannot update server settings',
    );
  }

  /// Reads TUR-022 database encryption lifecycle, custody, and retirement state.
  Future<DatabaseSecurityStatus> getDatabaseSecurityStatus() {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot read database security status',
    );
  }

  /// Fetches the primary KEK-sealed DEK wrapper from the orchestrator.
  Future<WrappedKeyEnvelope?> fetchDatabaseKeyWrapper() {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot fetch database key wrappers',
    );
  }

  /// Persists or atomically commits a KEK-sealed DEK wrapper.
  Future<void> storeDatabaseKeyWrapper({
    WrappedKeyEnvelope? envelope,
    bool stagingRotation = false,
    bool commitRotation = false,
  }) {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot store database key wrappers',
    );
  }

  /// Delivers a transient 32-byte DEK once per boot over loopback gRPC.
  Future<DatabaseSecurityStatus> unlockDatabase({required List<int> dek}) {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot unlock the database',
    );
  }

  /// Starts staged plaintext↔encrypted migration or DEK rotation.
  Future<DatabaseSecurityStatus> startEncryptionMigration({
    required EncryptionMigrationDirection direction,
    List<int>? newDek,
    WrappedKeyEnvelope? newWrapper,
    bool acknowledgeExistingEncryptedBackups = false,
  }) {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot run database encryption migration',
    );
  }

  /// Cancels an in-flight encryption migration before finalize.
  Future<DatabaseSecurityStatus> cancelEncryptionMigration() {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot cancel database encryption migration',
    );
  }

  /// Reads the checked TUR-022 managed-artifact inventory (G10).
  Future<ArtifactInventorySnapshot> getArtifactInventory() {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot read the managed artifact inventory',
    );
  }

  /// Executes the verified in-process legacy_skill_export_recovery drop (G13).
  Future<LegacySkillRecoveryDropResult> dropLegacySkillRecovery({
    required int expectedRowCount,
    required bool confirmed,
  }) {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot run legacy skill recovery cleanup',
    );
  }

  /// Executes an explicit non-destructive key-loss recovery action (G5).
  Future<KeyLossRecoveryResult> recoverFromKeyLoss({
    required KeyLossRecoveryAction action,
    required bool confirmed,
    bool acknowledgedDataLossWindow = false,
  }) {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot recover from database key loss',
    );
  }

  /// Executes the fail-closed cryptographic database retirement ceremony (G11).
  Future<RetireDatabaseResult> retireDatabase({
    required bool confirmed,
    required bool clientKeyHolderQuiesced,
    required bool kekDestroyedInKeystore,
    bool removeEncryptedFiles = false,
    bool prepareOnly = false,
  }) {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot retire the database',
    );
  }

  /// Creates an in-process managed backup (encrypted when the live DB is
  /// encrypted) using the active connection (TUR-022).
  Future<ManagedBackupResult> createManagedBackup() {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot create a managed database backup',
    );
  }

  /// Destroys legacy plaintext predecessor files once the live DB is verified
  /// encrypted (TUR-022).
  Future<DestroyPredecessorsResult> destroyPlaintextPredecessors({
    required bool confirmed,
  }) {
    throw const TuringApiException(
      code: 'database_security_unsupported',
      message: 'This client cannot remove plaintext predecessors',
    );
  }

  /// Every task a conversation delegated, in the order they were asked for,
  /// as their cards show them. Defaults to refusing: a client that cannot ask
  /// has not learned that nothing was delegated.
  Future<List<Delegation>> listDelegations({required String parentSessionId}) {
    throw const TuringApiException(
      code: 'team_unsupported',
      message: 'This client cannot read delegations',
    );
  }

  /// One delegated task, as its card shows it. NotFound once its conversation
  /// is being deleted.
  Future<Delegation> getDelegation({required String delegationId}) {
    throw const TuringApiException(
      code: 'team_unsupported',
      message: 'This client cannot read a delegation',
    );
  }

  /// One page of the Needs-you queue: everything waiting on the owner, across
  /// conversations, in the queue's total order. [cursor] is the previous
  /// page's [AttentionPage.nextCursor], unchanged.
  ///
  /// Defaults to refusing: a client that cannot ask has not learned that
  /// nothing needs the owner.
  Future<AttentionPage> listAttention({String? cursor, int limit = 100}) {
    throw const TuringApiException(
      code: 'attention_unsupported',
      message: 'This client cannot read what needs you',
    );
  }

  /// Hides one automation's failing occurrence until a newer one.
  /// [occurrenceKey] is the listed row's, unchanged; the server refuses a key
  /// that is no longer the automation's latest, so a stale screen cannot hide
  /// a newer failure.
  Future<void> dismissAttention({
    required String automationId,
    required String occurrenceKey,
  }) {
    throw const TuringApiException(
      code: 'attention_unsupported',
      message: 'This client cannot dismiss what needs you',
    );
  }

  /// The engine and model serving the local route, or null when no worker
  /// serves it or this client cannot ask.
  Future<LocalEngine?> getLocalEngine() async => null;

  /// All local inference engines advertised by the backend (`GetConfig`), plus
  /// the canonical default local engine ID. Falls back to [getLocalEngine] so
  /// existing test fakes stay compatible without overriding this method.
  Future<LocalEnginesConfig> getLocalEnginesConfig() async {
    return LocalEnginesConfig.fromLegacyLocalEngine(await getLocalEngine());
  }

  /// Reads the pinned and effective local engine for [sessionId]. Defaults to
  /// an unpinned/unspecified descriptor so existing test fakes keep working.
  Future<SessionLocalEngine> getSessionLocalEngine({
    required String sessionId,
  }) async => const SessionLocalEngine();

  /// Pins a canonical local engine (such as `'ds4'`, `'ollama'`, or `'openai'`)
  /// for [sessionId], clearing any external agent route on that session.
  Future<SessionLocalEngine> setSessionLocalEngine({
    required String sessionId,
    required String localEngineId,
  }) {
    throw const TuringApiException(
      code: 'local_engine_unsupported',
      message: 'This client cannot select a local engine for a conversation',
    );
  }

  /// Clears any pinned local engine override on [sessionId] so local turns
  /// inherit the host's default local engine.
  Future<SessionLocalEngine> clearSessionLocalEngine({
    required String sessionId,
  }) {
    throw const TuringApiException(
      code: 'local_engine_unsupported',
      message: 'This client cannot clear a conversation local engine',
    );
  }

  /// The disclosure for a task waiting for consent to tools that leave the
  /// machine: where its tool calls may go and what may leave.
  Future<RemoteEgressDisclosure> prepareDelegationEgress({
    required String delegationId,
  }) {
    throw const TuringApiException(
      code: 'team_unsupported',
      message: 'This client cannot read a task\'s consent request',
    );
  }

  /// The user's decision for that one task: [consent] allows the disclosed
  /// tools; none declines them, which runs the task without them or ends it
  /// when its specialist requires them.
  Future<Delegation> decideDelegationEgress({
    required String delegationId,
    RemoteEgressConsent? consent,
  }) {
    throw const TuringApiException(
      code: 'team_unsupported',
      message: 'This client cannot decide a task\'s consent request',
    );
  }

  /// Enabling does not grant anything; a profile becomes active only once the
  /// user also grants its current revision.
  Future<AgentProfile> setAgentProfileEnabled({
    required String profileId,
    required bool enabled,
  }) {
    throw const TuringApiException(
      code: 'team_unsupported',
      message: 'This client cannot change the team',
    );
  }

  /// Grants exactly [revision], the one the user reviewed. The backend refuses
  /// it with `failed_precondition` once an authority field (model, tools,
  /// skills, memory, requires, max_tool_calls) changed since; instruction and
  /// display edits keep the revision.
  Future<AgentProfile> grantAgentProfile({
    required String profileId,
    required String revision,
  }) {
    throw const TuringApiException(
      code: 'team_unsupported',
      message: 'This client cannot change the team',
    );
  }

  /// Every registered outbound A2A v1.0 peer together with whether credential
  /// storage is configured on the backend.
  Future<A2aPeersCatalog> listA2aPeers() async {
    throw const TuringApiException(
      code: 'a2a_unsupported',
      message: 'This client cannot read A2A peers',
    );
  }

  /// Registers an outbound A2A v1.0 peer by fetching and validating its Agent
  /// Card over HTTPS. [credential] is write-only and never returned.
  Future<A2aPeer> registerA2aPeer({
    required String name,
    required String baseUrl,
    A2aAuthScheme authScheme = A2aAuthScheme.none,
    String authHeader = '',
    String credential = '',
    required bool consentAcknowledged,
  }) async {
    throw const TuringApiException(
      code: 'a2a_unsupported',
      message: 'This client cannot register A2A peers',
    );
  }

  /// Enables or disables a registered A2A peer.
  Future<A2aPeer> setA2aPeerEnabled({
    required String peerId,
    required bool enabled,
  }) async {
    throw const TuringApiException(
      code: 'a2a_unsupported',
      message: 'This client cannot update A2A peers',
    );
  }

  /// Re-fetches and validates the peer's Agent Card over HTTPS.
  Future<A2aPeer> refreshA2aPeerCard({required String peerId}) async {
    throw const TuringApiException(
      code: 'a2a_unsupported',
      message: 'This client cannot refresh A2A peer cards',
    );
  }

  /// Replaces the authentication scheme and/or write-only credential stored
  /// for an existing A2A peer.
  Future<A2aPeer> rotateA2aPeerCredential({
    required String peerId,
    required A2aAuthScheme authScheme,
    String authHeader = '',
    String credential = '',
  }) async {
    throw const TuringApiException(
      code: 'a2a_unsupported',
      message: 'This client cannot rotate A2A peer credentials',
    );
  }

  /// Removes a registered A2A peer and destroys any credential stored for it.
  Future<void> deleteA2aPeer({required String peerId}) async {
    throw const TuringApiException(
      code: 'a2a_unsupported',
      message: 'This client cannot delete A2A peers',
    );
  }

  /// The whole vault as the backend sees it: the toggle, the tier rows, the
  /// two pinned documents, accepted beliefs, and everything sitting in the
  /// inbox — including the reasons anything could not be read.
  ///
  /// This client holds no memory state of its own. It renders what this
  /// returns and re-reads after every decision, because the vault is files the
  /// user can also edit in Obsidian and a cached copy would be a guess.
  Future<MemoryState> listMemoryState() {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot read memory state',
    );
  }

  /// Turns memory as a whole on or off. Returns the settings the server now
  /// holds, so the page never has to assume the write landed.
  Future<MemorySettings> setMemoryEnabled({required bool enabled}) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot change memory settings',
    );
  }

  /// Accepts a proposal as a belief. [expectedContentHash] is compare-and-set
  /// against the row the server holds; [expectedCandidateHash] is
  /// compare-and-set against the inbox file's own bytes, which is what the user
  /// was actually shown and what they may have rewritten in their editor.
  /// Accepts a belief.
  ///
  /// [expectedCandidateHash] is the compare-and-set over the candidate file as
  /// the listing served it. There is only one candidate compare-and-set: the
  /// request's older `expected_content_hash` named the same file and is
  /// deprecated on the wire, so nothing here sends it.
  Future<MemoryCandidate> promoteMemoryCandidate({
    required String candidateId,
    required String expectedCandidateHash,
    String editedContent = '',
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot promote memory candidates',
    );
  }

  /// Refuses a proposal. See [promoteMemoryCandidate] for the token.
  ///
  /// [expectedCandidateHash] is optional, and empty is a real answer: a page
  /// that could not read the proposal has no bytes to swear to, and the server
  /// takes a rejection with no claim over a file it cannot parse. Sending the
  /// listing's hash there instead would be refused — a claim cannot be checked
  /// against bytes nobody could read — leaving the user with a proposal about
  /// themselves they can neither accept nor throw away.
  Future<MemoryCandidate> rejectMemoryCandidate({
    required String candidateId,
    String expectedCandidateHash = '',
    String reason = '',
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot reject memory candidates',
    );
  }

  /// Applies an accepted `profile_edit` proposal.
  ///
  /// [content] is the WHOLE resulting profile document as the user reviewed it,
  /// never the proposal on its own: the server replaces profile.md with exactly
  /// these bytes, so sending the candidate's fragment would delete everything
  /// the user has written about themselves.
  ///
  /// [expectedContentHash] is compare-and-set against the profile document —
  /// does profile.md still say what the result was composed over — and
  /// [expectedCandidateHash] is compare-and-set against the proposal, so the
  /// result cannot be applied on the authority of a proposal that has since
  /// changed.
  Future<MemoryApplyResult> applyMemoryProfile({
    required String candidateId,
    required String content,
    required String expectedContentHash,
    String expectedCandidateHash = '',
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot apply memory profile edits',
    );
  }

  /// Saves persona.md as the user typed it. This is the only write path to the
  /// persona in the whole system, and it exists for the user alone — no agent
  /// surface reaches it.
  Future<MemoryDocument> saveMemoryPersona({
    required String content,
    required String expectedContentHash,
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot save the memory persona',
    );
  }

  /// Saves profile.md as the user typed it, with no proposal involved.
  Future<MemoryDocument> saveMemoryProfile({
    required String content,
    required String expectedContentHash,
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot save the memory profile',
    );
  }

  /// Toggles one memory tier (or memory as a whole when [tier] is unspecified).
  Future<MemorySettings> setMemoryTierEnabled({
    required MemoryTier tier,
    required bool enabled,
  }) {
    if (tier == MemoryTier.unspecified) {
      return setMemoryEnabled(enabled: enabled);
    }
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot toggle individual memory tiers',
    );
  }

  /// Reads per-session memory channel overrides.
  Future<SessionMemorySettings> getSessionMemorySettings({
    required String sessionId,
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot read session memory settings',
    );
  }

  /// Saves per-session memory channel overrides.
  Future<SessionMemorySettings> setSessionMemorySettings({
    required String sessionId,
    required MemoryControl control,
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot save session memory settings',
    );
  }

  /// Updates the sensitivity class of one accepted belief note.
  Future<MemoryNote> setMemoryNoteSensitivity({
    required String noteId,
    required MemorySensitivity sensitivity,
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot update memory note sensitivity',
    );
  }

  /// Updates the sensitivity class of persona or profile.
  Future<MemorySettings> setMemoryTierSensitivity({
    required MemoryTier tier,
    required MemorySensitivity sensitivity,
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot update memory tier sensitivity',
    );
  }

  /// Lists destination-specific memory sensitivity overrides.
  Future<List<MemorySensitivityOverride>> listMemorySensitivityOverrides({
    MemorySensitivityTargetKind targetKind =
        MemorySensitivityTargetKind.unspecified,
    String targetId = '',
    MemorySensitivityDestinationKind destinationKind =
        MemorySensitivityDestinationKind.unspecified,
    String destination = '',
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot list memory sensitivity overrides',
    );
  }

  /// Creates or updates a destination-specific memory sensitivity override.
  Future<MemorySensitivityOverride> setMemorySensitivityOverride({
    required MemorySensitivityTargetKind targetKind,
    required String targetId,
    required MemorySensitivityDestinationKind destinationKind,
    required String destination,
    required bool allowed,
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot save memory sensitivity overrides',
    );
  }

  /// Revokes a destination-specific memory sensitivity override.
  Future<bool> deleteMemorySensitivityOverride({required String overrideId}) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot delete memory sensitivity overrides',
    );
  }

  /// Toggles opt-in strictly local post-run candidate extraction (MEM-009).
  Future<MemorySettings> setMemoryAutoExtractEnabled({required bool enabled}) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot update local memory extraction settings',
    );
  }

  /// Lists immutable revisions for a belief note (MEM-010).
  Future<MemoryNoteRevisionsPage> listMemoryNoteRevisions({
    required String noteId,
    int limit = 50,
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot list memory note revisions',
    );
  }

  /// Lists content-free memory lifecycle traces (MEM-012).
  Future<MemoryTracesPage> listMemoryTraces({
    String sessionId = '',
    String runId = '',
    String noteId = '',
    MemoryTraceEventKind eventKind = MemoryTraceEventKind.unspecified,
    int limit = 25,
    String cursor = '',
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot list memory activity traces',
    );
  }

  /// Replaces an active belief with a new immutable revision (MEM-010).
  Future<MemoryNoteMutationResult> supersedeMemoryNote({
    required String noteId,
    required String expectedContentHash,
    required String newContent,
    String reason = '',
    String candidateId = '',
    String expectedCandidateHash = '',
    String supersedesNoteId = '',
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot supersede memory notes',
    );
  }

  /// Reverts a belief note to an earlier immutable revision (MEM-010).
  Future<MemoryNoteMutationResult> revertMemoryNoteRevision({
    required String noteId,
    required String targetRevisionId,
    required String expectedContentHash,
    String reason = '',
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot revert memory note revisions',
    );
  }

  /// Forgets a single belief note from the vault and index (MEM-011).
  Future<bool> deleteMemoryNote({
    required String noteId,
    required String expectedContentHash,
  }) {
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot delete memory notes',
    );
  }

  /// Preflight remote egress disclosure with optional per-turn memory controls.
  Future<RemoteEgressDisclosure?> prepareRemoteEgressWithMemoryControl({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    MemoryControl? memoryControl,
  }) {
    if (memoryControl == null || memoryControl.isEmpty) {
      return prepareRemoteEgress(
        sessionId: sessionId,
        content: content,
        modelProvider: modelProvider,
        idempotencyKey: idempotencyKey,
      );
    }
    throw const TuringApiException(
      code: 'remote_egress_unsupported',
      message: 'This client cannot prepare remote egress with memory controls',
    );
  }

  /// Sends a message with optional per-turn memory controls and optional
  /// remote egress consent.
  Future<Map<String, dynamic>> sendMessageWithMemoryControl({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    RemoteEgressConsent? consent,
    MemoryControl? memoryControl,
  }) {
    if (memoryControl == null || memoryControl.isEmpty) {
      if (consent == null) {
        return sendMessage(
          sessionId: sessionId,
          content: content,
          modelProvider: modelProvider,
          idempotencyKey: idempotencyKey,
        );
      }
      return sendMessageWithRemoteEgressConsent(
        sessionId: sessionId,
        content: content,
        modelProvider: modelProvider,
        idempotencyKey: idempotencyKey,
        consent: consent,
      );
    }
    throw const TuringApiException(
      code: 'memory_unsupported',
      message: 'This client cannot send per-turn memory controls',
    );
  }

  /// Preflight remote egress disclosure with optional per-turn memory controls,
  /// staged attachment IDs (MOD-001/MOD-002/MOD-003), and optional local engine
  /// override. Delegates cleanly to existing methods when [attachmentIds] is
  /// empty and [localEngineId] is omitted so legacy test fakes stay compatible
  /// without overrides.
  Future<RemoteEgressDisclosure?> prepareRemoteEgressWithAttachments({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    MemoryControl? memoryControl,
    List<String> attachmentIds = const [],
    String? localEngineId,
  }) {
    final hasLocalEngine =
        localEngineId != null && localEngineId.trim().isNotEmpty;
    if (attachmentIds.isEmpty && !hasLocalEngine) {
      if (memoryControl == null || memoryControl.isEmpty) {
        return prepareRemoteEgress(
          sessionId: sessionId,
          content: content,
          modelProvider: modelProvider,
          idempotencyKey: idempotencyKey,
        );
      }
      return prepareRemoteEgressWithMemoryControl(
        sessionId: sessionId,
        content: content,
        modelProvider: modelProvider,
        idempotencyKey: idempotencyKey,
        memoryControl: memoryControl,
      );
    }
    if (hasLocalEngine && attachmentIds.isEmpty) {
      throw const TuringApiException(
        code: 'local_engine_unsupported',
        message: 'This client cannot prepare remote egress with a local engine',
      );
    }
    throw const TuringApiException(
      code: 'attachments_unsupported',
      message: 'This client cannot prepare remote egress with attachments',
    );
  }

  /// Sends a message with optional staged attachment IDs, per-turn memory
  /// controls, remote egress consent, and optional local engine override.
  Future<Map<String, dynamic>> sendMessageWithAttachments({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    RemoteEgressConsent? consent,
    MemoryControl? memoryControl,
    List<String> attachmentIds = const [],
    String? localEngineId,
  }) {
    final hasLocalEngine =
        localEngineId != null && localEngineId.trim().isNotEmpty;
    if (attachmentIds.isEmpty && !hasLocalEngine) {
      if (memoryControl != null && !memoryControl.isEmpty) {
        return sendMessageWithMemoryControl(
          sessionId: sessionId,
          content: content,
          modelProvider: modelProvider,
          idempotencyKey: idempotencyKey,
          consent: consent,
          memoryControl: memoryControl,
        );
      }
      if (consent != null) {
        return sendMessageWithRemoteEgressConsent(
          sessionId: sessionId,
          content: content,
          modelProvider: modelProvider,
          idempotencyKey: idempotencyKey,
          consent: consent,
        );
      }
      return sendMessage(
        sessionId: sessionId,
        content: content,
        modelProvider: modelProvider,
        idempotencyKey: idempotencyKey,
      );
    }
    if (hasLocalEngine && attachmentIds.isEmpty) {
      throw const TuringApiException(
        code: 'local_engine_unsupported',
        message: 'This client cannot send messages with a local engine override',
      );
    }
    throw const TuringApiException(
      code: 'attachments_unsupported',
      message: 'This client cannot send messages with attachments',
    );
  }

  /// Stages a typed local attachment in [sessionId] (MOD-001).
  Future<Attachment> uploadAttachment({
    required String sessionId,
    required String displayName,
    required Uint8List content,
    String declaredMimeType = '',
    AttachmentRetention retention = AttachmentRetention.unspecified,
  }) {
    throw const TuringApiException(
      code: 'attachments_unsupported',
      message: 'This client cannot upload attachments',
    );
  }

  /// Lists active attachments owned by [sessionId], optionally filtered by [messageId].
  Future<List<Attachment>> listAttachments({
    required String sessionId,
    String? messageId,
  }) async => const [];

  /// Fetches metadata and verified bytes for one attachment.
  Future<AttachmentContent> getAttachment({
    required String sessionId,
    required String attachmentId,
    bool includeContent = true,
  }) {
    throw const TuringApiException(
      code: 'attachments_unsupported',
      message: 'This client cannot read attachments',
    );
  }

  /// Immediately deletes a staged or bound attachment and its confined bytes.
  Future<void> deleteAttachment({
    required String sessionId,
    required String attachmentId,
  }) {
    throw const TuringApiException(
      code: 'attachments_unsupported',
      message: 'This client cannot delete attachments',
    );
  }

  /// Reads local-first voice STT/TTS capability status (MOD-003). Defaults to
  /// unavailable so fakes without voice support degrade cleanly.
  Future<VoiceCapabilities> getVoiceCapabilities() async =>
      const VoiceCapabilities();

  /// Transcribes an audio attachment or inline audio bytes via local STT.
  Future<TranscribeAudioResult> transcribeAudio({
    required String sessionId,
    String? attachmentId,
    String displayName = '',
    String declaredMimeType = '',
    Uint8List? audioContent,
    String language = '',
    bool stageAttachment = false,
    AttachmentRetention retention = AttachmentRetention.ephemeral,
    VoiceCancelToken? cancelToken,
  }) {
    throw const TuringApiException(
      code: 'voice_unsupported',
      message: 'This client cannot transcribe audio',
    );
  }

  /// Synthesizes ephemeral speech audio via local TTS.
  Future<SpeechSynthesisResult> synthesizeSpeech({
    required String sessionId,
    required String text,
    String voice = '',
    String format = 'wav',
    VoiceCancelToken? cancelToken,
  }) {
    throw const TuringApiException(
      code: 'voice_unsupported',
      message: 'This client cannot synthesize speech',
    );
  }

  /// The assistants the user has configured that do NOT run on this machine.
  /// Turing's own assistant is not among them: it is the default, and it is
  /// the only destination that keeps a conversation local.
  Future<List<ExternalAgent>> listExternalAgents();

  Future<ExternalAgent> createExternalAgent({
    required String displayName,
    required ExternalAgentProvider provider,
    required String baseUrl,
    required String model,
    required String credentialRef,
    ExternalAgentWireProtocol wireProtocol = ExternalAgentWireProtocol.auto,
    int contextWindowTokens = 0,
    int maxOutputTokens = 0,
    bool supportsVision = false,
  });

  Future<ExternalAgent> updateExternalAgent({
    required String agentId,
    required String displayName,
    required ExternalAgentProvider provider,
    required String baseUrl,
    required String model,
    required String credentialRef,
    ExternalAgentWireProtocol wireProtocol = ExternalAgentWireProtocol.auto,
    int contextWindowTokens = 0,
    int maxOutputTokens = 0,
    bool supportsVision = false,
  });

  /// Removes an agent, which also returns every conversation routed to it to
  /// the local assistant. Failing towards "stays on this machine" is the only
  /// safe direction for this to fail in.
  Future<void> deleteExternalAgent({required String agentId});

  /// Where a conversation's messages go. Null means the local assistant.
  Future<ExternalAgent?> getSessionAgent({required String sessionId});

  /// Routes a conversation to an agent, replacing wherever it went before.
  /// Returns the destination the server now believes in, so the client never
  /// has to guess.
  Future<ExternalAgent?> setSessionAgent({
    required String sessionId,
    required String agentId,
  });

  /// Returns a conversation to the local assistant.
  Future<ExternalAgent?> clearSessionAgent({required String sessionId});

  /// Configured external agent harnesses (Claude, Codex, Copilot, Antigravity,
  /// Custom ACP) plus whether the host feature flag is enabled.
  Future<AgentHarnessListResult> listAgentHarnesses() async =>
      const AgentHarnessListResult();

  /// Live host-configured harness profiles advertised by connected workers.
  Future<AvailableHarnessProfilesResult> listAvailableHarnessProfiles() async =>
      const AvailableHarnessProfilesResult();

  Future<AgentHarness> createAgentHarness({
    required String displayName,
    required AgentHarnessVendor vendor,
    required AgentHarnessTransport transport,
    required String profileId,
    String modelOverride = '',
    AgentHarnessGovernanceMode governanceMode =
        AgentHarnessGovernanceMode.turingMcpOnly,
    bool turingMcpBridgeEnabled = false,
    bool ephemeralSessionMode = true,
    bool enabled = true,
  }) {
    throw const TuringApiException(
      code: 'agent_harness_unsupported',
      message: 'This client cannot create agent harnesses',
    );
  }

  Future<AgentHarness> updateAgentHarness({
    required String harnessId,
    required String displayName,
    required AgentHarnessVendor vendor,
    required AgentHarnessTransport transport,
    required String profileId,
    String modelOverride = '',
    AgentHarnessGovernanceMode governanceMode =
        AgentHarnessGovernanceMode.turingMcpOnly,
    bool turingMcpBridgeEnabled = false,
    bool ephemeralSessionMode = true,
    bool enabled = true,
  }) {
    throw const TuringApiException(
      code: 'agent_harness_unsupported',
      message: 'This client cannot update agent harnesses',
    );
  }

  Future<void> deleteAgentHarness({required String harnessId}) {
    throw const TuringApiException(
      code: 'agent_harness_unsupported',
      message: 'This client cannot delete agent harnesses',
    );
  }

  /// Active external agent harness pinned to [sessionId], or null when none.
  Future<AgentHarness?> getSessionAgentHarness({
    required String sessionId,
  }) async => null;

  /// Routes [sessionId] to an external agent harness, clearing any external
  /// model provider or local engine override transactionally on the backend.
  Future<AgentHarness?> setSessionAgentHarness({
    required String sessionId,
    required String harnessId,
  }) {
    throw const TuringApiException(
      code: 'agent_harness_unsupported',
      message: 'This client cannot route conversations to an agent harness',
    );
  }

  /// Clears any external agent harness routing on [sessionId].
  Future<AgentHarness?> clearSessionAgentHarness({required String sessionId}) {
    throw const TuringApiException(
      code: 'agent_harness_unsupported',
      message: 'This client cannot clear a conversation agent harness',
    );
  }

  /// What can be connected, what cannot, what each kind of credential grants,
  /// and whether this backend is set up to store one at all. Served by the
  /// backend so the client does not have its own idea of what connecting
  /// gives away.
  Future<IntegrationCatalogue> listIntegrationProviders();

  /// Every connected account, live and revoked. No response carries a stored
  /// credential — only a redacted hint.
  Future<List<IntegrationConnection>> listConnections();

  /// Stores a credential the user created at the provider.
  ///
  /// [consentAcknowledged] is the user's agreement to the provider's grants.
  /// The backend refuses the call without it, so this is not a formality the
  /// client can skip.
  Future<IntegrationConnection> connectAccount({
    required IntegrationProviderKind provider,
    required String displayName,
    required String credential,
    required bool consentAcknowledged,
    String accountLabel,
    String endpoint,
  });

  /// Destroys the stored credential. The record of the connection survives so
  /// the user can still see the account once had access. This cannot
  /// invalidate the credential at the provider — only the provider can.
  Future<IntegrationConnection> revokeConnection({
    required String connectionId,
  });

  /// Removes the connection and its history. Deleting a live one destroys its
  /// credential too.
  Future<void> deleteConnection({required String connectionId});

  // --- INT-002 User-Owned OAuth Client Registrations ---

  Future<List<OAuthClientInfo>> listOAuthClients() async {
    throw const TuringApiException(
      code: 'oauth_clients_unsupported',
      message: 'This client cannot read OAuth client registrations',
    );
  }

  Future<OAuthClientInfo> registerOAuthClient({
    required IntegrationProviderKind provider,
    required String displayName,
    required String clientId,
    required String redirectUri,
    required List<String> scopes,
    String clientSecret = '',
    String authUrl = '',
    String tokenUrl = '',
    String revokeUrl = '',
  }) async {
    throw const TuringApiException(
      code: 'oauth_clients_unsupported',
      message: 'This client cannot register OAuth clients',
    );
  }

  Future<OAuthClientInfo> revokeOAuthClient({
    required String registrationId,
  }) async {
    throw const TuringApiException(
      code: 'oauth_clients_unsupported',
      message: 'This client cannot revoke OAuth clients',
    );
  }

  Future<void> deleteOAuthClient({required String registrationId}) async {
    throw const TuringApiException(
      code: 'oauth_clients_unsupported',
      message: 'This client cannot delete OAuth clients',
    );
  }

  Future<OAuthAuthorizationStart> beginOAuthAuthorization({
    required String registrationId,
    required bool consentAcknowledged,
    String connectionId = '',
    String displayName = '',
    String accountLabel = '',
    String endpoint = '',
    List<String> requestedScopes = const [],
  }) async {
    throw const TuringApiException(
      code: 'oauth_clients_unsupported',
      message: 'This client cannot start OAuth authorization',
    );
  }

  Future<OAuthAuthorizationResult> completeOAuthAuthorization({
    required String authSessionId,
    required String code,
    required String state,
    required String nonce,
  }) async {
    throw const TuringApiException(
      code: 'oauth_clients_unsupported',
      message: 'This client cannot complete OAuth authorization',
    );
  }

  Future<IntegrationConnection> rotateConnectionCredential({
    required String connectionId,
    String credential = '',
    List<String> widenedScopes = const [],
    bool consentAcknowledged = false,
  }) async {
    throw const TuringApiException(
      code: 'oauth_clients_unsupported',
      message: 'This client cannot rotate connection credentials',
    );
  }

  // --- CON-003 Reversible Local Markdown/JSON Imports ---

  Future<LocalImportPreview> previewLocalImport({
    required String sourceIdentity,
    required LocalImportFormatKind format,
    required String content,
  }) async {
    throw const TuringApiException(
      code: 'local_imports_unsupported',
      message: 'This client cannot preview local imports',
    );
  }

  Future<LocalImportBatch> commitLocalImport({
    required String sourceIdentity,
    required LocalImportFormatKind format,
    required String content,
    required String expectedPayloadSha256,
  }) async {
    throw const TuringApiException(
      code: 'local_imports_unsupported',
      message: 'This client cannot commit local imports',
    );
  }

  Future<List<LocalImportBatch>> listLocalImports() async {
    throw const TuringApiException(
      code: 'local_imports_unsupported',
      message: 'This client cannot list local imports',
    );
  }

  Future<LocalImportItemInfo> promoteLocalImportItem({
    required String importId,
    required String itemId,
    required String expectedContentHash,
  }) async {
    throw const TuringApiException(
      code: 'local_imports_unsupported',
      message: 'This client cannot promote local import items',
    );
  }

  Future<LocalImportRollbackResult> rollbackLocalImport({
    required String importId,
  }) async {
    throw const TuringApiException(
      code: 'local_imports_unsupported',
      message: 'This client cannot roll back local imports',
    );
  }

  /// Every automation, whether enabled or not.
  Future<List<Automation>> listAutomations();

  Future<Automation> createAutomation({
    required String name,
    required String prompt,
    required AutomationSchedule schedule,
    required bool enabled,
    required List<AutomationTool> allowedTools,
    AutomationResultPushPolicy resultPushPolicy =
        AutomationResultPushPolicy.failuresOnly,
    String resultChannelBindingId = '',
  });

  /// Enabling is deliberately NOT part of this: a save must not require
  /// resending a schedule you did not intend to change, and a toggle must not
  /// require resending a prompt.
  Future<Automation> updateAutomation({
    required String automationId,
    required String name,
    required String prompt,
    required AutomationSchedule schedule,
    required List<AutomationTool> allowedTools,
    AutomationResultPushPolicy resultPushPolicy =
        AutomationResultPushPolicy.failuresOnly,
    String resultChannelBindingId = '',
  });

  Future<Automation> setAutomationEnabled({
    required String automationId,
    required bool enabled,
  });

  /// Stops future runs. The conversation it produced, and any run already in
  /// flight, are left alone — the record of what it did outlives the schedule
  /// that caused it.
  Future<void> deleteAutomation({required String automationId});

  /// The owner's quiet switch for unattended work, with the revision a write
  /// must name.
  ///
  /// Defaults to refusing: a client that cannot ask has not learned that
  /// quiet is off.
  Future<UnattendedQuiet> getUnattendedQuiet() {
    throw const TuringApiException(
      code: 'quiet_unsupported',
      message: 'This client cannot read the quiet switch',
    );
  }

  /// Sets quiet to [quiet] if the setting is still at [revision], the one
  /// last read.
  ///
  /// Compare-and-set: when it has moved on, nothing is written and the answer
  /// is stale and carries the current setting, so a screen that missed a
  /// change cannot overwrite it. Naming the revision of an unreadable setting
  /// repairs it.
  Future<UnattendedQuietWrite> setUnattendedQuiet({
    required bool quiet,
    required int revision,
  }) {
    throw const TuringApiException(
      code: 'quiet_unsupported',
      message: 'This client cannot change the quiet switch',
    );
  }

  /// What this installation has been doing over the last [windowDays] days.
  ///
  /// Read-only, and computed by the backend from its own database — no counter
  /// is kept here, and nothing is sent anywhere. There is no write side, which
  /// is why this is the only telemetry method: every number it returns was
  /// recorded by some other part of the system doing its actual work.
  ///
  /// The backend REFUSES a window it cannot answer rather than narrowing it,
  /// so the returned window always describes the returned numbers.
  Future<TelemetrySummary> getTelemetrySummary({required int windowDays});

  /// Lists paired remote devices with their status, scopes, and last-seen time.
  Future<List<PairedDevice>> listDevices({bool includeRevoked = true}) async {
    throw const TuringApiException(
      code: 'devices_unsupported',
      message: 'This client cannot list paired devices',
    );
  }

  /// Creates a short-lived, single-use pairing challenge for a new remote
  /// device. The returned pairing code is displayed once.
  Future<DevicePairingChallenge> createPairingChallenge({
    String displayName = '',
    List<DeviceScope> scopes = DeviceScope.defaults,
    int ttlSeconds = 300,
  }) async {
    throw const TuringApiException(
      code: 'devices_unsupported',
      message: 'This client cannot create pairing challenges',
    );
  }

  /// Immediately revokes a paired device and all of its issued credentials.
  Future<PairedDevice> revokeDevice({
    required String deviceId,
    String reason = '',
  }) async {
    throw const TuringApiException(
      code: 'devices_unsupported',
      message: 'This client cannot revoke paired devices',
    );
  }

  /// Completes pairing by proving possession of the one-time pairing code and
  /// the Ed25519 private key matching [publicKey].
  Future<PairedDeviceCredential> completePairing({
    required String challengeId,
    required String pairingCode,
    String displayName = '',
    required Uint8List publicKey,
    required Uint8List signature,
  }) async {
    throw const TuringApiException(
      code: 'devices_unsupported',
      message: 'This client cannot complete device pairing',
    );
  }

  /// Requests a single-use nonce for an active paired device to rotate its
  /// short-lived bearer token.
  Future<DeviceTokenRefreshChallenge> requestTokenRefreshChallenge({
    required String deviceId,
  }) async {
    throw const TuringApiException(
      code: 'devices_unsupported',
      message: 'This client cannot request device token refresh challenges',
    );
  }

  /// Exchanges a signed Ed25519 refresh challenge for a rotated short-lived
  /// scoped bearer token.
  Future<RefreshedDeviceToken> refreshDeviceToken({
    required String deviceId,
    required String challengeId,
    required Uint8List signature,
    bool revokePreviousTokens = true,
  }) async {
    throw const TuringApiException(
      code: 'devices_unsupported',
      message: 'This client cannot refresh device tokens',
    );
  }

  /// One page of the redacted audit trail, ordered by `(created_at, rowid)`.
  ///
  /// Filters match the backend's exact contract: [correlationId] and [action]
  /// are exact matches when provided, [createdAtStart] is inclusive,
  /// [createdAtEnd] is exclusive, and [cursor] is bound on the server to the
  /// exact filters and [order] it was issued under.
  ///
  /// Defaults to refusing: a client that cannot ask has not learned that
  /// nothing was recorded.
  Future<AuditEntryPage> listAuditEntries({
    String? correlationId,
    String? action,
    DateTime? createdAtStart,
    DateTime? createdAtEnd,
    AuditOrder order = AuditOrder.descending,
    String? cursor,
    int limit = 50,
  }) async {
    throw const TuringApiException(
      code: 'audit_unsupported',
      message: 'This client cannot read the audit log',
    );
  }

  /// Every paired inbound Turing MCP client (MCPX-001). Never returns raw
  /// bearer tokens.
  Future<List<InboundMcpClient>> listInboundMcpClients() async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot read inbound MCP clients',
    );
  }

  /// Creates an inbound MCP client with explicit scopes (zero by default) and
  /// returns its bearer token once.
  Future<InboundMcpClientSecret> createInboundMcpClient({
    required String name,
    List<InboundMcpScope> scopes = const [],
    List<String> allowedSessionIds = const [],
    List<String> redirectUris = const [],
    bool? egressGranted,
    int maxResponseBytes = 0,
    List<String> allowedTools = const [],
    String hostProfile = '',
  }) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot create inbound MCP clients',
    );
  }

  /// Replaces an inbound MCP client's granted scopes and allowed session IDs.
  Future<InboundMcpClient> updateInboundMcpClientScopes({
    required String clientId,
    required List<InboundMcpScope> scopes,
    List<String> allowedSessionIds = const [],
  }) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot update inbound MCP client scopes',
    );
  }

  /// Updates an inbound MCP client's remote egress permission, response byte
  /// cap, explicit allowed tool list, and OAuth redirect URIs.
  Future<InboundMcpClient> updateInboundMcpClientEgressPolicy({
    required String clientId,
    required bool egressGranted,
    int maxResponseBytes = 0,
    List<String> allowedTools = const [],
    List<String> redirectUris = const [],
    bool replaceAllowedTools = false,
    bool replaceRedirectUris = false,
  }) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot update inbound MCP client egress policy',
    );
  }

  /// Mints a replacement bearer token returned once and immediately
  /// invalidates the previous token.
  Future<InboundMcpClientSecret> rotateInboundMcpClientToken({
    required String clientId,
  }) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot rotate inbound MCP client tokens',
    );
  }

  /// Revokes an inbound MCP client and stops any active event deliveries.
  Future<InboundMcpClient> revokeInboundMcpClient({
    required String clientId,
  }) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot revoke inbound MCP clients',
    );
  }

  /// Permanently deletes an inbound MCP client and its event subscriptions.
  Future<void> deleteInboundMcpClient({required String clientId}) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot delete inbound MCP clients',
    );
  }

  /// Lists persisted OpenAI MCP Events webhook subscriptions (all clients when
  /// [clientId] is empty). Callback URLs are redacted by the backend.
  Future<List<InboundMcpEventSubscription>> listInboundMcpEventSubscriptions({
    String clientId = '',
  }) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot read inbound MCP event subscriptions',
    );
  }

  /// Immediately revokes one persisted MCP Events webhook subscription.
  Future<void> revokeInboundMcpEventSubscription({
    required String subscriptionId,
  }) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot revoke inbound MCP event subscriptions',
    );
  }

  /// Lists pending and recent OAuth 2.1 + PKCE authorization requests (all
  /// clients when [clientId] is empty).
  Future<List<InboundMcpOAuthRequest>> listInboundMcpOAuthRequests({
    String clientId = '',
  }) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot read inbound MCP OAuth requests',
    );
  }

  /// Approves a pending OAuth 2.1 + PKCE authorization request with explicit
  /// owner-selected scopes, session bounds, egress permission, response limit,
  /// and tool allowlist, returning a single-use authorization code and
  /// callback URL once.
  Future<InboundMcpOAuthApprovalResult> approveInboundMcpOAuthRequest({
    required String requestId,
    required List<InboundMcpScope> approvedScopes,
    List<String> allowedSessionIds = const [],
    required bool egressGranted,
    int maxResponseBytes = 0,
    List<String> allowedTools = const [],
    bool replaceAllowedTools = false,
  }) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot approve inbound MCP OAuth requests',
    );
  }

  /// Denies a pending OAuth 2.1 + PKCE authorization request.
  Future<InboundMcpOAuthRequest> denyInboundMcpOAuthRequest({
    required String requestId,
  }) async {
    throw const TuringApiException(
      code: 'inbound_mcp_unsupported',
      message: 'This client cannot deny inbound MCP OAuth requests',
    );
  }

  /// Every registered inbound A2A v1.0 peer credential (A2A-002). Never
  /// returns raw bearer tokens.
  Future<List<InboundA2aPeer>> listInboundA2aPeers() async {
    throw const TuringApiException(
      code: 'inbound_a2a_unsupported',
      message: 'This client cannot read inbound A2A peers',
    );
  }

  /// Creates an inbound A2A v1.0 peer with explicit scopes, tools/skills
  /// ceilings, and rate/byte bounds, returning its bearer token once.
  Future<InboundA2aPeerSecret> createInboundA2aPeer({
    required String name,
    List<InboundA2aScope> scopes = const [],
    List<String> allowedSessionIds = const [],
    List<String> allowedTools = const [],
    List<String> allowedSkills = const [],
    int maxRequestsPerMinute = 0,
    int maxResponseBytes = 0,
  }) async {
    throw const TuringApiException(
      code: 'inbound_a2a_unsupported',
      message: 'This client cannot create inbound A2A peers',
    );
  }

  /// Replaces an active inbound A2A peer's scopes, session/tool/skill
  /// allowlists, and rate/byte limits.
  Future<InboundA2aPeer> updateInboundA2aPeerPolicy({
    required String peerId,
    required List<InboundA2aScope> scopes,
    List<String> allowedSessionIds = const [],
    List<String> allowedTools = const [],
    List<String> allowedSkills = const [],
    int maxRequestsPerMinute = 0,
    int maxResponseBytes = 0,
  }) async {
    throw const TuringApiException(
      code: 'inbound_a2a_unsupported',
      message: 'This client cannot update inbound A2A peer policies',
    );
  }

  /// Mints a replacement bearer token returned once and immediately
  /// invalidates the previous token.
  Future<InboundA2aPeerSecret> rotateInboundA2aPeerToken({
    required String peerId,
  }) async {
    throw const TuringApiException(
      code: 'inbound_a2a_unsupported',
      message: 'This client cannot rotate inbound A2A peer tokens',
    );
  }

  /// Revokes an inbound A2A peer credential immediately.
  Future<InboundA2aPeer> revokeInboundA2aPeer({required String peerId}) async {
    throw const TuringApiException(
      code: 'inbound_a2a_unsupported',
      message: 'This client cannot revoke inbound A2A peers',
    );
  }

  /// Permanently deletes an inbound A2A peer credential.
  Future<void> deleteInboundA2aPeer({required String peerId}) async {
    throw const TuringApiException(
      code: 'inbound_a2a_unsupported',
      message: 'This client cannot delete inbound A2A peers',
    );
  }

  /// Lists owner-only DM channel bindings (CHN-001, CHN-SL-001) together with
  /// whether credential storage is configured on the backend.
  Future<ChannelBindingsCatalog> listChannelBindings() async {
    throw const TuringApiException(
      code: 'channels_unsupported',
      message: 'This client cannot read channel bindings',
    );
  }

  /// Creates an owner-only direct-message channel binding with write-only
  /// sealed credentials and explicit platform-custody consent.
  Future<ChannelBinding> createChannelBinding({
    required ChannelPlatform platform,
    required String displayName,
    required String workspaceId,
    required String ownerUserId,
    required String dmChannelId,
    String sessionId = '',
    required String appToken,
    required String botToken,
    String signingSecret = '',
    required bool consentAcknowledged,
    bool disablePointerFallback = false,
  }) async {
    throw const TuringApiException(
      code: 'channels_unsupported',
      message: 'This client cannot create channel bindings',
    );
  }

  /// Rotates one or more write-only sealed tokens for an active channel
  /// binding.
  Future<ChannelBinding> rotateChannelBindingTokens({
    required String bindingId,
    String appToken = '',
    String botToken = '',
    String signingSecret = '',
  }) async {
    throw const TuringApiException(
      code: 'channels_unsupported',
      message: 'This client cannot rotate channel binding tokens',
    );
  }

  /// Immediately revokes a channel binding and destroys its sealed tokens.
  Future<ChannelBinding> revokeChannelBinding({
    required String bindingId,
  }) async {
    throw const TuringApiException(
      code: 'channels_unsupported',
      message: 'This client cannot revoke channel bindings',
    );
  }

  /// Permanently deletes a channel binding record and its stored tokens.
  Future<void> deleteChannelBinding({required String bindingId}) async {
    throw const TuringApiException(
      code: 'channels_unsupported',
      message: 'This client cannot delete channel bindings',
    );
  }

  /// Lists durable outbound channel deliveries (all bindings when [bindingId]
  /// is empty).
  Future<List<ChannelDelivery>> listChannelDeliveries({
    String bindingId = '',
    int limit = 50,
  }) async {
    throw const TuringApiException(
      code: 'channels_unsupported',
      message: 'This client cannot read channel deliveries',
    );
  }

  /// Lists registered outbound HTTPS webhook targets together with whether
  /// credential storage is configured.
  Future<OutboundWebhooksCatalog> listWebhooks() async {
    throw const TuringApiException(
      code: 'webhooks_unsupported',
      message: 'This client cannot read outbound webhooks',
    );
  }

  /// Registers a remote outbound HTTPS webhook target. [credential] is
  /// write-only, sealed on the backend, and never returned.
  Future<OutboundWebhook> createWebhook({
    required String name,
    required String displayName,
    required String endpoint,
    required WebhookAuthMode authMode,
    required String credential,
    required bool consentAcknowledged,
  }) async {
    throw const TuringApiException(
      code: 'webhooks_unsupported',
      message: 'This client cannot create outbound webhooks',
    );
  }

  /// Revokes an outbound webhook and destroys its stored credential.
  Future<OutboundWebhook> revokeWebhook({required String webhookId}) async {
    throw const TuringApiException(
      code: 'webhooks_unsupported',
      message: 'This client cannot revoke outbound webhooks',
    );
  }

  /// Permanently removes an outbound webhook record and any stored credential.
  Future<void> deleteWebhook({required String webhookId}) async {
    throw const TuringApiException(
      code: 'webhooks_unsupported',
      message: 'This client cannot delete outbound webhooks',
    );
  }

  // --- XTOOL-001 / XTOOL-002 Sandboxed Custom Executable Tools ---

  Future<ToolCandidatesCatalog> listToolCandidates() async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot list custom tool candidates',
    );
  }

  Future<ToolCandidate> getToolCandidate({required String candidateId}) async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot read custom tool candidates',
    );
  }

  Future<ToolCandidate> createToolCandidate({
    required String name,
    required String displayName,
    required String description,
    required XToolRuntime runtime,
    required String inputSchemaJson,
    required String sourceCode,
    List<String> declaredEnv = const [],
    int timeoutMs = 10000,
    int maxOutputBytes = 16384,
  }) async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot create custom tool candidates',
    );
  }

  Future<ToolCandidate> updateToolCandidate({
    required String candidateId,
    required String displayName,
    required String description,
    required XToolRuntime runtime,
    required String inputSchemaJson,
    required String sourceCode,
    List<String> declaredEnv = const [],
    int timeoutMs = 10000,
    int maxOutputBytes = 16384,
  }) async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot update custom tool candidates',
    );
  }

  Future<ToolCandidate> approveToolCandidate({
    required String candidateId,
    required String sourceSha256,
  }) async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot approve custom tool candidates',
    );
  }

  Future<ToolCandidate> rejectToolCandidate({
    required String candidateId,
    String sourceSha256 = '',
    String reason = '',
  }) async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot reject custom tool candidates',
    );
  }

  Future<ToolCandidate> setToolCandidateEnabled({
    required String candidateId,
    required bool enabled,
    String sourceSha256 = '',
  }) async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot toggle custom tool candidates',
    );
  }

  Future<void> deleteToolCandidate({required String candidateId}) async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot delete custom tool candidates',
    );
  }

  Future<XToolTestRunResult> testXToolCandidate({
    required String candidateId,
    required String sourceSha256,
    List<XToolTestCaseInput> testCases = const [],
    bool allowUnisolatedSubprocess = false,
  }) async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot run sandbox tests for custom tool candidates',
    );
  }

  Future<List<XToolRevision>> listXToolRevisions({
    required String candidateId,
  }) async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot list custom tool revisions',
    );
  }

  Future<XToolRollbackResult> rollbackXToolCandidate({
    required String candidateId,
    required String targetRevisionId,
    required String expectedCurrentSourceSha256,
  }) async {
    throw const TuringApiException(
      code: 'xtools_unsupported',
      message: 'This client cannot roll back custom tool candidates',
    );
  }

  // --- PRO-001 Proactive GitHub Watches & Proposals ---

  /// Lists all owner-authored proactive GitHub watches plus whether server
  /// auto mode is enabled and whether the quiet switch is holding polls.
  Future<WatchListSnapshot> listWatches() async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot read proactive GitHub watches',
    );
  }

  Future<GitHubWatch> createWatch({
    required String name,
    required String connectionId,
    required List<String> repositories,
    required List<String> eventKinds,
    WatchActorScope actorScope = WatchActorScope.listed,
    List<String> listedActorLogins = const [],
    List<String> listedBotLogins = const [],
    int pollIntervalSeconds = 300,
    int maxAdmittedPerHour = 60,
  }) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot create proactive GitHub watches',
    );
  }

  Future<GitHubWatch> updateWatch({
    required String watchId,
    required String name,
    required List<String> repositories,
    required List<String> eventKinds,
    WatchActorScope actorScope = WatchActorScope.listed,
    List<String> listedActorLogins = const [],
    List<String> listedBotLogins = const [],
    int pollIntervalSeconds = 300,
    int maxAdmittedPerHour = 60,
  }) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot update proactive GitHub watches',
    );
  }

  Future<GitHubWatch> setWatchEnabled({
    required String watchId,
    required bool enabled,
  }) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot enable or disable proactive GitHub watches',
    );
  }

  Future<GitHubWatch> setWatchMode({
    required String watchId,
    required WatchMode mode,
    bool autoAcknowledged = false,
  }) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot change proactive watch mode',
    );
  }

  Future<GitHubWatch> resumeWatch({required String watchId}) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot resume a suspended watch',
    );
  }

  Future<void> deleteWatch({required String watchId}) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot delete proactive GitHub watches',
    );
  }

  Future<WatchProposal> getWatchProposal({required String threadId}) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot inspect a watch proposal',
    );
  }

  Future<WatchProposalAcceptResult> acceptWatchProposal({
    required String threadId,
    required String excerptRevision,
    String automationId = '',
  }) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot start a watch proposal',
    );
  }

  Future<void> dismissWatchProposal({required String threadId}) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot dismiss a watch proposal',
    );
  }

  Future<List<WatchThread>> listWatchThreads({required String watchId}) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot list watch threads',
    );
  }

  Future<WatchThread> rewatchThread({required String threadId}) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot rewatch a dismissed thread',
    );
  }

  Future<void> detachWatchThreadSession({required String sessionId}) async {
    throw const TuringApiException(
      code: 'watches_unsupported',
      message: 'This client cannot detach a watch thread session',
    );
  }

  // --- PRS-001 Prospective Memory & Reminders ---

  Future<List<Reminder>> listReminders({
    List<ReminderStatus> statuses = const [],
    bool includeTerminal = false,
    int limit = 100,
  }) async {
    throw const TuringApiException(
      code: 'reminders_unsupported',
      message: 'This client cannot list reminders',
    );
  }

  Future<Reminder> getReminder({required String reminderId}) async {
    throw const TuringApiException(
      code: 'reminders_unsupported',
      message: 'This client cannot read a reminder',
    );
  }

  Future<Reminder> createReminder({
    required String title,
    String body = '',
    DateTime? dueAt,
    String timezone = 'UTC',
    String localDueWall = '',
    String sessionId = '',
    String automationId = '',
    String channelBindingId = '',
  }) async {
    throw const TuringApiException(
      code: 'reminders_unsupported',
      message: 'This client cannot create reminders',
    );
  }

  Future<Reminder> updateReminder({
    required String reminderId,
    String title = '',
    String body = '',
    DateTime? dueAt,
    String timezone = '',
    String localDueWall = '',
    bool preserveWallTime = false,
    String sessionId = '',
    String automationId = '',
    String channelBindingId = '',
    bool clearSessionId = false,
    bool clearAutomationId = false,
    bool clearChannelBindingId = false,
  }) async {
    throw const TuringApiException(
      code: 'reminders_unsupported',
      message: 'This client cannot update reminders',
    );
  }

  Future<Reminder> snoozeReminder({
    required String reminderId,
    DateTime? snoozeUntil,
    int durationMinutes = 0,
  }) async {
    throw const TuringApiException(
      code: 'reminders_unsupported',
      message: 'This client cannot snooze reminders',
    );
  }

  Future<Reminder> completeReminder({required String reminderId}) async {
    throw const TuringApiException(
      code: 'reminders_unsupported',
      message: 'This client cannot complete reminders',
    );
  }

  Future<Reminder> cancelReminder({required String reminderId}) async {
    throw const TuringApiException(
      code: 'reminders_unsupported',
      message: 'This client cannot cancel reminders',
    );
  }

  Future<void> deleteReminder({required String reminderId}) async {
    throw const TuringApiException(
      code: 'reminders_unsupported',
      message: 'This client cannot delete reminders',
    );
  }
}

abstract interface class RemoteEgressApi {
  Future<RemoteEgressDisclosure?> prepareRemoteEgress({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
  });

  Future<Map<String, dynamic>> sendMessageWithRemoteEgressConsent({
    required String sessionId,
    required String content,
    String modelProvider = localModelProvider,
    required String idempotencyKey,
    required RemoteEgressConsent consent,
  });
}

abstract interface class PseudoServerPolicyApi {
  Future<List<ToolDescriptor>> listPseudoServerTools({
    required String serverName,
  });

  Future<ToolDescriptor> updateToolPolicyByName({
    required String serverName,
    required String toolName,
    required ToolPolicy policy,
  });
}

/// Opt-in health probe interface so Settings and Telemetry can verify a
/// backend URL/API key and inspect structured readiness without breaking test
/// fakes that implement [TuringApi].
abstract interface class BackendHealthApi {
  Future<BackendHealth> checkHealth();
}

class TuringApiException implements Exception {
  const TuringApiException({
    required this.code,
    required this.message,
    this.requestId,
  });

  final String code;
  final String message;
  final String? requestId;

  @override
  String toString() {
    final suffix = requestId == null ? '' : ' ($requestId)';
    return 'TuringApiException: $message$suffix';
  }
}

/// Returns true when [error] indicates an older backend or fake client does
/// not implement an optional RPC identified by [clientCode].
bool isUnsupportedRpcError(Object error, {required String clientCode}) {
  if (error is GrpcError && error.code == StatusCode.unimplemented) return true;
  if (error is TuringApiException &&
      (error.code == 'unimplemented' || error.code == clientCode)) {
    return true;
  }
  return error is UnimplementedError || error is UnsupportedError;
}
