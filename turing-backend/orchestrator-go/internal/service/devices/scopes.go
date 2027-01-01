package devices

import (
	"slices"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/orchestrator-go/internal/repository"
)

// UnauthenticatedMethods returns the exact public gRPC methods that perform
// their own cryptographic authentication (one-time pairing code + Ed25519
// proof of possession, or Ed25519 refresh challenge proof) instead of bearer
// token auth.
func UnauthenticatedMethods() map[string]struct{} {
	return map[string]struct{}{
		turingv1.DeviceService_CompletePairing_FullMethodName:              {},
		turingv1.DeviceService_RequestTokenRefreshChallenge_FullMethodName: {},
		turingv1.DeviceService_RefreshDeviceToken_FullMethodName:           {},
	}
}

// publicMethodScopes maps every public gRPC method requiring bearer auth to
// the set of DeviceScopes that authorize a paired device to invoke it.
//
// Any method absent from this table (including internal-only methods on split
// services and future unreviewed methods) is denied by default for paired
// device tokens.
var publicMethodScopes = map[string][]string{
	// HealthService
	turingv1.HealthService_Check_FullMethodName:   {repository.DeviceScopeRead},
	turingv1.HealthService_Version_FullMethodName: {repository.DeviceScopeRead},

	// SessionService
	turingv1.SessionService_ListSessions_FullMethodName:                {repository.DeviceScopeRead},
	turingv1.SessionService_GetSession_FullMethodName:                  {repository.DeviceScopeRead},
	turingv1.SessionService_ListSessionDeletionReceipts_FullMethodName: {repository.DeviceScopeRead},
	turingv1.SessionService_ListMessages_FullMethodName:                {repository.DeviceScopeRead},
	turingv1.SessionService_ListSessionSummaries_FullMethodName:        {repository.DeviceScopeRead},
	turingv1.SessionService_DeleteMessage_FullMethodName:               {repository.DeviceScopeChat},
	turingv1.SessionService_SearchMessages_FullMethodName:              {repository.DeviceScopeRead},
	turingv1.SessionService_RecallMessages_FullMethodName:              {repository.DeviceScopeRead},
	turingv1.SessionService_GetConfig_FullMethodName:                   {repository.DeviceScopeRead},
	turingv1.SessionService_ListAgents_FullMethodName:                  {repository.DeviceScopeRead},
	turingv1.SessionService_ListTools_FullMethodName:                   {repository.DeviceScopeRead},
	turingv1.SessionService_CreateSession_FullMethodName:               {repository.DeviceScopeChat},
	turingv1.SessionService_DeleteSession_FullMethodName:               {repository.DeviceScopeChat},
	turingv1.SessionService_RenameSession_FullMethodName:               {repository.DeviceScopeChat},
	turingv1.SessionService_ArchiveSession_FullMethodName:              {repository.DeviceScopeChat},
	turingv1.SessionService_RestoreSession_FullMethodName:              {repository.DeviceScopeChat},
	turingv1.SessionService_GetSessionLocalEngine_FullMethodName:       {repository.DeviceScopeRead},
	turingv1.SessionService_SetSessionLocalEngine_FullMethodName:       {repository.DeviceScopeChat},
	turingv1.SessionService_ClearSessionLocalEngine_FullMethodName:     {repository.DeviceScopeChat},

	// EventService
	turingv1.EventService_ListEvents_FullMethodName:              {repository.DeviceScopeRead},
	turingv1.EventService_SubscribeSessionEvents_FullMethodName:  {repository.DeviceScopeRead},
	turingv1.EventService_SubscribeSessionUpdates_FullMethodName: {repository.DeviceScopeRead},

	// ChatService
	turingv1.ChatService_GetRunCancellation_FullMethodName:  {repository.DeviceScopeRead},
	turingv1.ChatService_CancelRun_FullMethodName:           {repository.DeviceScopeChat},
	turingv1.ChatService_PrepareRemoteEgress_FullMethodName: {repository.DeviceScopeChat},
	turingv1.ChatService_SendMessage_FullMethodName:         {repository.DeviceScopeChat},

	// ApprovalService (public facet only; internal methods stay unmapped -> denied)
	turingv1.ApprovalService_GetApprovalDetails_FullMethodName: {repository.DeviceScopeRead, repository.DeviceScopeApprovals},
	turingv1.ApprovalService_ApproveApproval_FullMethodName:    {repository.DeviceScopeApprovals},
	turingv1.ApprovalService_DenyApproval_FullMethodName:       {repository.DeviceScopeApprovals},

	// SkillService (public facet only; ListSkillTools/CallSkillTool stay unmapped -> denied)
	turingv1.SkillService_ListSkills_FullMethodName:               {repository.DeviceScopeRead},
	turingv1.SkillService_GetSkill_FullMethodName:                 {repository.DeviceScopeRead},
	turingv1.SkillService_ListStagedSkillImports_FullMethodName:   {repository.DeviceScopeRead},
	turingv1.SkillService_GetSkillDocument_FullMethodName:         {repository.DeviceScopeRead},
	turingv1.SkillService_ListCuratedSkillCatalog_FullMethodName:  {repository.DeviceScopeRead},
	turingv1.SkillService_ListSkillProposals_FullMethodName:       {repository.DeviceScopeRead},
	turingv1.SkillService_GetSkillProposal_FullMethodName:         {repository.DeviceScopeRead},
	turingv1.SkillService_SetSkillEnabled_FullMethodName:          {repository.DeviceScopeWorkspace},
	turingv1.SkillService_SetSkillCapabilityGrant_FullMethodName:  {repository.DeviceScopeWorkspace},
	turingv1.SkillService_StageSkillImport_FullMethodName:         {repository.DeviceScopeWorkspace},
	turingv1.SkillService_InstallStagedSkill_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.SkillService_DiscardStagedSkillImport_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.SkillService_RollbackSkillInstall_FullMethodName:     {repository.DeviceScopeWorkspace},
	turingv1.SkillService_PreviewSkillEdit_FullMethodName:         {repository.DeviceScopeWorkspace},
	turingv1.SkillService_SaveSkillDocument_FullMethodName:        {repository.DeviceScopeWorkspace},
	turingv1.SkillService_StageCuratedSkill_FullMethodName:        {repository.DeviceScopeWorkspace},
	turingv1.SkillService_AcceptSkillProposal_FullMethodName:      {repository.DeviceScopeWorkspace},
	turingv1.SkillService_RejectSkillProposal_FullMethodName:      {repository.DeviceScopeWorkspace},
	turingv1.SkillService_RollbackSkillProposal_FullMethodName:    {repository.DeviceScopeWorkspace},

	// ExternalAgentService
	turingv1.ExternalAgentService_ListExternalAgents_FullMethodName:  {repository.DeviceScopeRead},
	turingv1.ExternalAgentService_GetSessionAgent_FullMethodName:     {repository.DeviceScopeRead},
	turingv1.ExternalAgentService_SetSessionAgent_FullMethodName:     {repository.DeviceScopeChat},
	turingv1.ExternalAgentService_ClearSessionAgent_FullMethodName:   {repository.DeviceScopeChat},
	turingv1.ExternalAgentService_CreateExternalAgent_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.ExternalAgentService_UpdateExternalAgent_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.ExternalAgentService_DeleteExternalAgent_FullMethodName: {repository.DeviceScopeWorkspace},

	// AgentHarnessService (public-only; worker profiles come from internal ConnectWorker capabilities)
	turingv1.AgentHarnessService_ListAgentHarnesses_FullMethodName:           {repository.DeviceScopeRead},
	turingv1.AgentHarnessService_ListAvailableHarnessProfiles_FullMethodName: {repository.DeviceScopeRead},
	turingv1.AgentHarnessService_GetSessionAgentHarness_FullMethodName:       {repository.DeviceScopeRead},
	turingv1.AgentHarnessService_SetSessionAgentHarness_FullMethodName:       {repository.DeviceScopeChat},
	turingv1.AgentHarnessService_ClearSessionAgentHarness_FullMethodName:     {repository.DeviceScopeChat},
	turingv1.AgentHarnessService_CreateAgentHarness_FullMethodName:           {repository.DeviceScopeWorkspace},
	turingv1.AgentHarnessService_UpdateAgentHarness_FullMethodName:           {repository.DeviceScopeWorkspace},
	turingv1.AgentHarnessService_DeleteAgentHarness_FullMethodName:           {repository.DeviceScopeWorkspace},

	// IntegrationService (public facet only)
	turingv1.IntegrationService_ListProviders_FullMethodName:                    {repository.DeviceScopeRead},
	turingv1.IntegrationService_ListConnections_FullMethodName:                  {repository.DeviceScopeRead},
	turingv1.IntegrationService_GetConnection_FullMethodName:                    {repository.DeviceScopeRead},
	turingv1.IntegrationService_ConnectAccount_FullMethodName:                   {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_RevokeConnection_FullMethodName:                 {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_DeleteConnection_FullMethodName:                 {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_RegisterOAuthClient_FullMethodName:              {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_ListOAuthClients_FullMethodName:                 {repository.DeviceScopeRead},
	turingv1.IntegrationService_RevokeOAuthClient_FullMethodName:                {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_DeleteOAuthClient_FullMethodName:                {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_BeginOAuthAuthorization_FullMethodName:          {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_CompleteOAuthAuthorization_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_RotateConnectionCredential_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_GetConnectorLifecycle_FullMethodName:            {repository.DeviceScopeRead},
	turingv1.IntegrationService_PropagateConnectorSourceDeletion_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_PreviewLocalImport_FullMethodName:               {repository.DeviceScopeRead},
	turingv1.IntegrationService_CommitLocalImport_FullMethodName:                {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_ListLocalImports_FullMethodName:                 {repository.DeviceScopeRead},
	turingv1.IntegrationService_PromoteLocalImportItem_FullMethodName:           {repository.DeviceScopeWorkspace},
	turingv1.IntegrationService_RollbackLocalImport_FullMethodName:              {repository.DeviceScopeWorkspace},

	// A2aService (public facet only; internal tool RPCs stay unmapped -> denied)
	turingv1.A2AService_ListA2APeers_FullMethodName:            {repository.DeviceScopeRead},
	turingv1.A2AService_GetA2APeer_FullMethodName:              {repository.DeviceScopeRead},
	turingv1.A2AService_RegisterA2APeer_FullMethodName:         {repository.DeviceScopeWorkspace},
	turingv1.A2AService_SetA2APeerEnabled_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.A2AService_RefreshA2APeerCard_FullMethodName:      {repository.DeviceScopeWorkspace},
	turingv1.A2AService_RotateA2APeerCredential_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.A2AService_DeleteA2APeer_FullMethodName:           {repository.DeviceScopeWorkspace},

	// McpRegistryService (public facet only)
	turingv1.McpRegistryService_ListMcpServers_FullMethodName:            {repository.DeviceScopeRead},
	turingv1.McpRegistryService_ListPseudoServerTools_FullMethodName:     {repository.DeviceScopeRead},
	turingv1.McpRegistryService_ListRemoteOperations_FullMethodName:      {repository.DeviceScopeRead},
	turingv1.McpRegistryService_GetRemoteOperation_FullMethodName:        {repository.DeviceScopeRead},
	turingv1.McpRegistryService_CancelRemoteOperation_FullMethodName:     {repository.DeviceScopeChat},
	turingv1.McpRegistryService_ListPendingElicitations_FullMethodName:   {repository.DeviceScopeRead, repository.DeviceScopeApprovals},
	turingv1.McpRegistryService_GetElicitation_FullMethodName:            {repository.DeviceScopeRead, repository.DeviceScopeApprovals},
	turingv1.McpRegistryService_SubmitElicitationResponse_FullMethodName: {repository.DeviceScopeApprovals},
	turingv1.McpRegistryService_DeclineElicitation_FullMethodName:        {repository.DeviceScopeApprovals},
	turingv1.McpRegistryService_SetMcpServerEnabled_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.McpRegistryService_UpdateMcpToolPolicy_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.McpRegistryService_UpdateToolPolicyByName_FullMethodName:    {repository.DeviceScopeWorkspace},
	turingv1.McpRegistryService_DeleteMcpServer_FullMethodName:           {repository.DeviceScopeWorkspace},
	turingv1.McpRegistryService_RegisterMcpServer_FullMethodName:         {repository.DeviceScopeWorkspace},
	turingv1.McpRegistryService_ReimportMcpJson_FullMethodName:           {repository.DeviceScopeWorkspace},
	turingv1.McpRegistryService_RotateMcpServerToken_FullMethodName:      {repository.DeviceScopeWorkspace},
	turingv1.McpRegistryService_SetMcpServerCustomHeaders_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.McpRegistryService_SetMcpServerOAuthConfig_FullMethodName:   {repository.DeviceScopeWorkspace},
	turingv1.McpRegistryService_ListCuratedMcpCatalog_FullMethodName:     {repository.DeviceScopeRead},
	turingv1.McpRegistryService_ImportCuratedMcpServer_FullMethodName:    {repository.DeviceScopeWorkspace},

	// MemoryService (public facet only)
	turingv1.MemoryService_ListMemoryState_FullMethodName:                 {repository.DeviceScopeRead},
	turingv1.MemoryService_GetMemorySettings_FullMethodName:               {repository.DeviceScopeRead},
	turingv1.MemoryService_ListMemoryCandidates_FullMethodName:            {repository.DeviceScopeRead},
	turingv1.MemoryService_GetMemoryCandidate_FullMethodName:              {repository.DeviceScopeRead},
	turingv1.MemoryService_GetMemoryProfile_FullMethodName:                {repository.DeviceScopeRead},
	turingv1.MemoryService_GetMemoryPersona_FullMethodName:                {repository.DeviceScopeRead},
	turingv1.MemoryService_SetMemoryEnabled_FullMethodName:                {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_PromoteMemoryCandidate_FullMethodName:          {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_RejectMemoryCandidate_FullMethodName:           {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_ApplyMemoryProfile_FullMethodName:              {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_SaveMemoryPersona_FullMethodName:               {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_SaveMemoryProfile_FullMethodName:               {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_GetSessionMemorySettings_FullMethodName:        {repository.DeviceScopeRead},
	turingv1.MemoryService_SetSessionMemorySettings_FullMethodName:        {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_SetMemoryNoteSensitivity_FullMethodName:        {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_SetMemoryTierSensitivity_FullMethodName:        {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_ListMemorySensitivityOverrides_FullMethodName:  {repository.DeviceScopeRead},
	turingv1.MemoryService_SetMemorySensitivityOverride_FullMethodName:    {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_DeleteMemorySensitivityOverride_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_SetMemoryAutoExtractEnabled_FullMethodName:     {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_ListMemoryNoteRevisions_FullMethodName:         {repository.DeviceScopeRead},
	turingv1.MemoryService_SupersedeMemoryNote_FullMethodName:             {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_RevertMemoryNoteRevision_FullMethodName:        {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_DeleteMemoryNote_FullMethodName:                {repository.DeviceScopeWorkspace},
	turingv1.MemoryService_ListMemoryTraces_FullMethodName:                {repository.DeviceScopeRead},

	// AutomationService
	turingv1.AutomationService_ListAutomations_FullMethodName:      {repository.DeviceScopeRead},
	turingv1.AutomationService_GetUnattendedQuiet_FullMethodName:   {repository.DeviceScopeRead},
	turingv1.AutomationService_CreateAutomation_FullMethodName:     {repository.DeviceScopeWorkspace},
	turingv1.AutomationService_UpdateAutomation_FullMethodName:     {repository.DeviceScopeWorkspace},
	turingv1.AutomationService_SetAutomationEnabled_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.AutomationService_DeleteAutomation_FullMethodName:     {repository.DeviceScopeWorkspace},
	turingv1.AutomationService_SetUnattendedQuiet_FullMethodName:   {repository.DeviceScopeWorkspace},

	// TelemetryService
	turingv1.TelemetryService_GetTelemetrySummary_FullMethodName: {repository.DeviceScopeRead},

	// TeamService (public facet only)
	turingv1.TeamService_ListAgentProfiles_FullMethodName:        {repository.DeviceScopeRead},
	turingv1.TeamService_GetAgentProfileDocument_FullMethodName:  {repository.DeviceScopeRead},
	turingv1.TeamService_ListDelegations_FullMethodName:          {repository.DeviceScopeRead},
	turingv1.TeamService_GetDelegation_FullMethodName:            {repository.DeviceScopeRead},
	turingv1.TeamService_SetAgentProfileEnabled_FullMethodName:   {repository.DeviceScopeWorkspace},
	turingv1.TeamService_GrantAgentProfile_FullMethodName:        {repository.DeviceScopeWorkspace},
	turingv1.TeamService_PreviewAgentProfileEdit_FullMethodName:  {repository.DeviceScopeWorkspace},
	turingv1.TeamService_SaveAgentProfileDocument_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.TeamService_PrepareDelegationEgress_FullMethodName:  {repository.DeviceScopeApprovals},
	turingv1.TeamService_DecideDelegationEgress_FullMethodName:   {repository.DeviceScopeApprovals},

	// SettingsService (public-only orchestrator settings, OPS-002 / TUR-017)
	turingv1.SettingsService_GetServerSettings_FullMethodName:         {repository.DeviceScopeRead},
	turingv1.SettingsService_UpdateServerSettingsGroup_FullMethodName: {repository.DeviceScopeWorkspace},

	// DatabaseSecurityService (public-only TUR-022 encryption, unlock, inventory,
	// recovery, and retirement surface; UnlockDatabase additionally enforces
	// loopback-only peer verification).
	turingv1.DatabaseSecurityService_GetDatabaseSecurityStatus_FullMethodName:    {repository.DeviceScopeRead},
	turingv1.DatabaseSecurityService_GetArtifactInventory_FullMethodName:         {repository.DeviceScopeRead},
	turingv1.DatabaseSecurityService_FetchWrapper_FullMethodName:                 {repository.DeviceScopeWorkspace},
	turingv1.DatabaseSecurityService_StoreWrapper_FullMethodName:                 {repository.DeviceScopeWorkspace},
	turingv1.DatabaseSecurityService_UnlockDatabase_FullMethodName:               {repository.DeviceScopeWorkspace},
	turingv1.DatabaseSecurityService_StartEncryptionMigration_FullMethodName:     {repository.DeviceScopeWorkspace},
	turingv1.DatabaseSecurityService_CancelEncryptionMigration_FullMethodName:    {repository.DeviceScopeWorkspace},
	turingv1.DatabaseSecurityService_DropLegacySkillRecovery_FullMethodName:      {repository.DeviceScopeWorkspace},
	turingv1.DatabaseSecurityService_RecoverFromKeyLoss_FullMethodName:           {repository.DeviceScopeWorkspace},
	turingv1.DatabaseSecurityService_RetireDatabase_FullMethodName:               {repository.DeviceScopeWorkspace},
	turingv1.DatabaseSecurityService_CreateManagedBackup_FullMethodName:          {repository.DeviceScopeWorkspace},
	turingv1.DatabaseSecurityService_DestroyPlaintextPredecessors_FullMethodName: {repository.DeviceScopeWorkspace},

	// AuditService
	turingv1.AuditService_ListAuditEntries_FullMethodName: {repository.DeviceScopeRead},

	// AttentionService
	turingv1.AttentionService_ListAttention_FullMethodName:    {repository.DeviceScopeRead},
	turingv1.AttentionService_DismissAttention_FullMethodName: {repository.DeviceScopeApprovals},

	// DeviceService (authenticated management RPCs)
	turingv1.DeviceService_ListDevices_FullMethodName:            {repository.DeviceScopeRead, repository.DeviceScopeDevicesManage},
	turingv1.DeviceService_CreatePairingChallenge_FullMethodName: {repository.DeviceScopeDevicesManage},
	turingv1.DeviceService_RevokeDevice_FullMethodName:           {repository.DeviceScopeDevicesManage},

	// InboundMcpService (public management RPCs for MCPX-001/MCPX-002 clients, OAuth, and subscriptions)
	turingv1.InboundMcpService_ListInboundMcpClients_FullMethodName:              {repository.DeviceScopeRead},
	turingv1.InboundMcpService_GetInboundMcpClient_FullMethodName:                {repository.DeviceScopeRead},
	turingv1.InboundMcpService_ListInboundMcpEventSubscriptions_FullMethodName:   {repository.DeviceScopeRead},
	turingv1.InboundMcpService_ListInboundMcpOAuthRequests_FullMethodName:        {repository.DeviceScopeRead},
	turingv1.InboundMcpService_CreateInboundMcpClient_FullMethodName:             {repository.DeviceScopeWorkspace},
	turingv1.InboundMcpService_UpdateInboundMcpClientScopes_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.InboundMcpService_UpdateInboundMcpClientEgressPolicy_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.InboundMcpService_RotateInboundMcpClientToken_FullMethodName:        {repository.DeviceScopeWorkspace},
	turingv1.InboundMcpService_RevokeInboundMcpClient_FullMethodName:             {repository.DeviceScopeWorkspace},
	turingv1.InboundMcpService_DeleteInboundMcpClient_FullMethodName:             {repository.DeviceScopeWorkspace},
	turingv1.InboundMcpService_RevokeInboundMcpEventSubscription_FullMethodName:  {repository.DeviceScopeWorkspace},
	turingv1.InboundMcpService_ApproveInboundMcpOAuthRequest_FullMethodName:      {repository.DeviceScopeWorkspace},
	turingv1.InboundMcpService_DenyInboundMcpOAuthRequest_FullMethodName:         {repository.DeviceScopeApprovals, repository.DeviceScopeWorkspace},

	// InboundA2aService (public management RPCs for opt-in A2A-002 inbound peers)
	turingv1.InboundA2AService_ListInboundA2APeers_FullMethodName:        {repository.DeviceScopeRead},
	turingv1.InboundA2AService_GetInboundA2APeer_FullMethodName:          {repository.DeviceScopeRead},
	turingv1.InboundA2AService_CreateInboundA2APeer_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.InboundA2AService_UpdateInboundA2APeerPolicy_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.InboundA2AService_RotateInboundA2APeerToken_FullMethodName:  {repository.DeviceScopeWorkspace},
	turingv1.InboundA2AService_RevokeInboundA2APeer_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.InboundA2AService_DeleteInboundA2APeer_FullMethodName:       {repository.DeviceScopeWorkspace},

	// WebhookService (public facet only; ListWebhookTools/CallWebhookTool stay unmapped -> denied)
	turingv1.WebhookService_ListWebhooks_FullMethodName:  {repository.DeviceScopeRead},
	turingv1.WebhookService_GetWebhook_FullMethodName:    {repository.DeviceScopeRead},
	turingv1.WebhookService_CreateWebhook_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.WebhookService_RevokeWebhook_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.WebhookService_DeleteWebhook_FullMethodName: {repository.DeviceScopeWorkspace},

	// XToolService (public facet only; ListXTools/CallXTool stay unmapped -> denied)
	turingv1.XToolService_ListToolCandidates_FullMethodName:      {repository.DeviceScopeRead},
	turingv1.XToolService_GetToolCandidate_FullMethodName:        {repository.DeviceScopeRead, repository.DeviceScopeApprovals},
	turingv1.XToolService_CreateToolCandidate_FullMethodName:     {repository.DeviceScopeWorkspace},
	turingv1.XToolService_UpdateToolCandidate_FullMethodName:     {repository.DeviceScopeWorkspace},
	turingv1.XToolService_ApproveToolCandidate_FullMethodName:    {repository.DeviceScopeApprovals, repository.DeviceScopeWorkspace},
	turingv1.XToolService_RejectToolCandidate_FullMethodName:     {repository.DeviceScopeApprovals, repository.DeviceScopeWorkspace},
	turingv1.XToolService_SetToolCandidateEnabled_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.XToolService_DeleteToolCandidate_FullMethodName:     {repository.DeviceScopeWorkspace},
	turingv1.XToolService_TestXToolCandidate_FullMethodName:      {repository.DeviceScopeWorkspace},
	turingv1.XToolService_ListXToolRevisions_FullMethodName:      {repository.DeviceScopeRead, repository.DeviceScopeApprovals},
	turingv1.XToolService_RollbackXToolCandidate_FullMethodName:  {repository.DeviceScopeWorkspace},

	// ChannelService (public owner management facet only; internal channel-gateway
	// ingest/poll/report RPCs stay unmapped -> denied for devices)
	turingv1.ChannelService_ListChannelBindings_FullMethodName:        {repository.DeviceScopeRead},
	turingv1.ChannelService_GetChannelBinding_FullMethodName:          {repository.DeviceScopeRead},
	turingv1.ChannelService_ListChannelDeliveries_FullMethodName:      {repository.DeviceScopeRead},
	turingv1.ChannelService_CreateChannelBinding_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.ChannelService_RotateChannelBindingTokens_FullMethodName: {repository.DeviceScopeWorkspace},
	turingv1.ChannelService_RevokeChannelBinding_FullMethodName:       {repository.DeviceScopeWorkspace},
	turingv1.ChannelService_DeleteChannelBinding_FullMethodName:       {repository.DeviceScopeWorkspace},

	// WatchService (public only; PRO-001 proactive GitHub watches & proposals)
	turingv1.WatchService_ListWatches_FullMethodName:              {repository.DeviceScopeRead},
	turingv1.WatchService_GetWatch_FullMethodName:                 {repository.DeviceScopeRead},
	turingv1.WatchService_ListWatchProposals_FullMethodName:       {repository.DeviceScopeRead},
	turingv1.WatchService_GetWatchProposal_FullMethodName:         {repository.DeviceScopeRead, repository.DeviceScopeApprovals},
	turingv1.WatchService_ListWatchThreads_FullMethodName:         {repository.DeviceScopeRead},
	turingv1.WatchService_AcceptWatchProposal_FullMethodName:      {repository.DeviceScopeApprovals, repository.DeviceScopeWorkspace},
	turingv1.WatchService_DismissWatchProposal_FullMethodName:     {repository.DeviceScopeApprovals, repository.DeviceScopeWorkspace},
	turingv1.WatchService_CreateWatch_FullMethodName:              {repository.DeviceScopeWorkspace},
	turingv1.WatchService_UpdateWatch_FullMethodName:              {repository.DeviceScopeWorkspace},
	turingv1.WatchService_SetWatchEnabled_FullMethodName:          {repository.DeviceScopeWorkspace},
	turingv1.WatchService_SetWatchMode_FullMethodName:             {repository.DeviceScopeWorkspace},
	turingv1.WatchService_ResumeWatch_FullMethodName:              {repository.DeviceScopeWorkspace},
	turingv1.WatchService_DeleteWatch_FullMethodName:              {repository.DeviceScopeWorkspace},
	turingv1.WatchService_RewatchThread_FullMethodName:            {repository.DeviceScopeWorkspace},
	turingv1.WatchService_DetachWatchThreadSession_FullMethodName: {repository.DeviceScopeWorkspace},

	// AttachmentService (public facet only; FetchAttachmentForRuntime stays unmapped -> denied)
	turingv1.AttachmentService_UploadAttachment_FullMethodName:     {repository.DeviceScopeChat},
	turingv1.AttachmentService_ListAttachments_FullMethodName:      {repository.DeviceScopeRead},
	turingv1.AttachmentService_GetAttachment_FullMethodName:        {repository.DeviceScopeRead},
	turingv1.AttachmentService_DeleteAttachment_FullMethodName:     {repository.DeviceScopeChat},
	turingv1.AttachmentService_GetVoiceCapabilities_FullMethodName: {repository.DeviceScopeRead},
	turingv1.AttachmentService_TranscribeAudio_FullMethodName:      {repository.DeviceScopeChat},
	turingv1.AttachmentService_SynthesizeSpeech_FullMethodName:     {repository.DeviceScopeChat},

	// ReminderService (public only; PRS-001 prospective memory & reminders)
	turingv1.ReminderService_ListReminders_FullMethodName:    {repository.DeviceScopeRead},
	turingv1.ReminderService_GetReminder_FullMethodName:      {repository.DeviceScopeRead},
	turingv1.ReminderService_CreateReminder_FullMethodName:   {repository.DeviceScopeWorkspace},
	turingv1.ReminderService_UpdateReminder_FullMethodName:   {repository.DeviceScopeWorkspace},
	turingv1.ReminderService_SnoozeReminder_FullMethodName:   {repository.DeviceScopeApprovals, repository.DeviceScopeWorkspace},
	turingv1.ReminderService_CompleteReminder_FullMethodName: {repository.DeviceScopeApprovals, repository.DeviceScopeWorkspace},
	turingv1.ReminderService_CancelReminder_FullMethodName:   {repository.DeviceScopeApprovals, repository.DeviceScopeWorkspace},
	turingv1.ReminderService_DeleteReminder_FullMethodName:   {repository.DeviceScopeWorkspace},
}

// MethodAllowedScopes returns the read-only slice of scopes that permit a
// paired device to call fullMethod, or (nil, false) if the method is denied by
// default. Callers must not mutate the returned slice.
func MethodAllowedScopes(fullMethod string) ([]string, bool) {
	scopes, ok := publicMethodScopes[fullMethod]
	if !ok {
		return nil, false
	}
	return scopes, true
}

// HasAnyScope reports whether granted contains at least one scope in allowed.
func HasAnyScope(granted []string, allowed []string) bool {
	return slices.ContainsFunc(allowed, func(want string) bool {
		return slices.Contains(granted, want)
	})
}

// HasAllScopes reports whether granted contains every scope in requested.
func HasAllScopes(granted []string, requested []string) bool {
	for _, want := range requested {
		if !slices.Contains(granted, want) {
			return false
		}
	}
	return true
}
