import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../l10n/generated/app_localizations.dart';
import '../../l10n/memory_localizations.dart';
import '../../models/agent_harness.dart';
import '../../models/attachment.dart';
import '../../models/memory.dart';
import '../../models/model_provider.dart';
import '../../models/remote_egress.dart';

/// [requester] names the specialist asking, when the disclosure is for a
/// delegated task and not for a send; the user then allows rather than sends.
Future<bool> showRemoteEgressDialog(
  BuildContext context,
  RemoteEgressDisclosure disclosure, {
  String? requester,
}) async {
  return await showDialog<bool>(
        context: context,
        barrierDismissible: false,
        builder: (context) {
          final l10n = AppLocalizations.of(context);
          final small = Theme.of(context).textTheme.bodySmall;
          return AlertDialog(
            title: Text(
              disclosure.endpointHost.isEmpty
                  ? l10n.egressDialogTitleUnknownHost
                  : l10n.egressDialogTitle(disclosure.endpointHost),
            ),
            content: ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 520),
              child: SingleChildScrollView(
                child: Column(
                  mainAxisSize: MainAxisSize.min,
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    if (requester != null) ...[
                      Text(
                        disclosure.provider == localModelProvider
                            ? l10n.egressDialogRequester(requester)
                            : disclosure.endpointHost.isNotEmpty
                            ? l10n.egressDialogRequesterRemoteHost(
                                requester,
                                disclosure.endpointHost,
                              )
                            : l10n.egressDialogRequesterRemote(requester),
                      ),
                      const SizedBox(height: 8),
                    ],
                    Text(
                      disclosure.hasAgentHarness
                          ? '${_agentHarnessVendorLabel(disclosure)}'
                                ' / ${disclosure.model == 'default' ? l10n.egressDialogAgentHarnessDefaultModel : disclosure.model}\n'
                                '${disclosure.endpoint.isNotEmpty ? disclosure.endpoint : disclosure.endpointHost}'
                          : '${disclosure.provider == localModelProvider ? l10n.egressDialogLocalProvider : disclosure.provider}'
                                ' / ${disclosure.model}\n'
                                '${disclosure.endpoint}',
                    ),
                    if (disclosure.hasAgentHarness) ...[
                      const SizedBox(height: 12),
                      _AgentHarnessSection(disclosure: disclosure),
                    ],
                    const SizedBox(height: 16),
                    _Heading(l10n.egressDialogMaySendHeading),
                    const SizedBox(height: 8),
                    if (disclosure.remoteMcpServers.isNotEmpty) ...[
                      _Heading(l10n.egressDialogMcpHeading),
                      const SizedBox(height: 8),
                      for (final server in disclosure.remoteMcpServers)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 6),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text('${server.serverName} · ${server.endpoint}'),
                              for (final tool in disclosure.selectedTools.where(
                                (tool) =>
                                    tool.startsWith('${server.serverName}/'),
                              ))
                                Padding(
                                  padding: const EdgeInsets.only(
                                    left: 12,
                                    top: 2,
                                  ),
                                  child: Text(tool),
                                ),
                            ],
                          ),
                        ),
                      if (disclosure.remoteMcpDeferredPolling)
                        Padding(
                          padding: const EdgeInsets.only(top: 2, bottom: 4),
                          child: Text(
                            l10n.egressDialogMcpDeferredPollingNotice,
                            style: small,
                          ),
                        ),
                      const SizedBox(height: 8),
                    ],
                    if (disclosure.integrationEndpoints.isNotEmpty) ...[
                      _Heading(l10n.egressDialogIntegrationHeading),
                      const SizedBox(height: 8),
                      for (final destination in disclosure.integrationEndpoints)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 6),
                          child: Text(
                            '${destination.displayName} · '
                            '${destination.endpointHost}\n'
                            '${destination.connectionId}',
                          ),
                        ),
                      const SizedBox(height: 8),
                    ],
                    if (disclosure.webDestinations.isNotEmpty) ...[
                      _Heading(l10n.egressDialogWebHeading),
                      const SizedBox(height: 8),
                      for (final destination in disclosure.webDestinations)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 6),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                '${destination.displayName} · '
                                '${destination.endpoint.isNotEmpty ? destination.endpoint : destination.endpointHost}',
                              ),
                              for (final tool in destination.tools)
                                Padding(
                                  padding: const EdgeInsets.only(
                                    left: 12,
                                    top: 2,
                                  ),
                                  child: Text('web/$tool'),
                                ),
                              if (destination.allowedDomains.isNotEmpty)
                                Padding(
                                  padding: const EdgeInsets.only(
                                    left: 12,
                                    top: 2,
                                  ),
                                  child: Text(
                                    l10n.egressDialogWebAllowedDomains(
                                      destination.allowedDomains.join(', '),
                                    ),
                                    style: small,
                                  ),
                                ),
                              if (destination.deniedDomains.isNotEmpty)
                                Padding(
                                  padding: const EdgeInsets.only(
                                    left: 12,
                                    top: 2,
                                  ),
                                  child: Text(
                                    l10n.egressDialogWebDeniedDomains(
                                      destination.deniedDomains.join(', '),
                                    ),
                                    style: small,
                                  ),
                                ),
                            ],
                          ),
                        ),
                      const SizedBox(height: 8),
                    ],
                    if (disclosure.webhookEndpoints.isNotEmpty) ...[
                      _Heading(l10n.egressDialogWebhookHeading),
                      const SizedBox(height: 8),
                      for (final destination in disclosure.webhookEndpoints)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 6),
                          child: Text(
                            '${destination.displayName} · '
                            '${destination.endpointHost}\n'
                            '${destination.name}',
                          ),
                        ),
                      const SizedBox(height: 8),
                    ],
                    if (disclosure.a2aPeers.isNotEmpty) ...[
                      _Heading(l10n.egressDialogA2aHeading),
                      const SizedBox(height: 8),
                      for (final peer in disclosure.a2aPeers)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 6),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(
                                '${peer.displayName.isEmpty ? peer.peerName : peer.displayName} · '
                                '${peer.endpointHost.isEmpty ? peer.endpoint : peer.endpointHost}',
                              ),
                              if (peer.endpoint.isNotEmpty &&
                                  peer.endpoint != peer.endpointHost)
                                Padding(
                                  padding: const EdgeInsets.only(
                                    left: 12,
                                    top: 2,
                                  ),
                                  child: Text(peer.endpoint, style: small),
                                ),
                              if (peer.toolName.isNotEmpty)
                                Padding(
                                  padding: const EdgeInsets.only(
                                    left: 12,
                                    top: 2,
                                  ),
                                  child: Text(
                                    peer.toolName.startsWith('a2a/')
                                        ? peer.toolName
                                        : 'a2a/${peer.toolName}',
                                  ),
                                ),
                            ],
                          ),
                        ),
                      const SizedBox(height: 8),
                    ],
                    for (final category in disclosure.dataCategories)
                      Padding(
                        padding: const EdgeInsets.only(bottom: 6),
                        child: Row(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            const Text('• '),
                            Expanded(
                              child: Text(
                                localizedEgressCategoryCopy(l10n, category),
                              ),
                            ),
                          ],
                        ),
                      ),
                    if (disclosure.dataCategories.contains(
                          EgressDataCategory.skillContent,
                        ) &&
                        disclosure.skills.isNotEmpty) ...[
                      const SizedBox(height: 8),
                      _Heading(l10n.egressDialogSkillsHeading),
                      const SizedBox(height: 6),
                      for (final skill in disclosure.skills)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 8),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(skill.displayName),
                              Text(
                                skill.bodyMayBeSent
                                    ? l10n.egressSkillBodyMayBeSent
                                    : l10n.egressSkillNameOnly,
                                style: small,
                              ),
                            ],
                          ),
                        ),
                    ],
                    if (disclosure.attachments case final attDisclosure?
                        when attDisclosure.totalCount > 0) ...[
                      const SizedBox(height: 8),
                      _Heading(l10n.egressDialogAttachmentsHeading),
                      const SizedBox(height: 4),
                      Text(
                        _attachmentCountsSummary(l10n, attDisclosure),
                        key: const Key('egress-attachments-summary'),
                        style: small,
                      ),
                      const SizedBox(height: 6),
                      for (final item in attDisclosure.items)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 6),
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: [
                              Text(item.displayName),
                              Text(
                                '${item.mimeType} · '
                                '${formatAttachmentBytes(item.sizeBytes)}'
                                '${item.metadataStripped ? ' · ${l10n.egressAttachmentExifStripped}' : ''}'
                                '${item.hasTranscript ? ' · ${l10n.egressAttachmentIncludesTranscript}' : ''}',
                                style: small,
                              ),
                            ],
                          ),
                        ),
                    ],
                    if (disclosure.mentionsMemory)
                      _MemorySection(disclosure: disclosure),
                    if (disclosure.provider != localModelProvider &&
                        disclosure.selectedTools.contains(
                          'team/team.delegate',
                        )) ...[
                      const SizedBox(height: 8),
                      _Heading(l10n.egressDialogLocalDelegationHeading),
                      const SizedBox(height: 4),
                      Text(
                        l10n.egressDialogLocalDelegationDetail,
                        style: small,
                      ),
                    ],
                    const SizedBox(height: 8),
                    Text(l10n.egressDialogSingleRunNotice),
                    const SizedBox(height: 4),
                    Text(
                      l10n.egressDialogExpiry(
                        disclosure.expiresAt.toLocal(),
                        disclosure.expiresAt.toLocal(),
                      ),
                      style: small,
                    ),
                  ],
                ),
              ),
            ),
            actions: [
              TextButton(
                onPressed: () => Navigator.of(context).pop(false),
                child: Text(l10n.egressDialogCancel),
              ),
              FilledButton(
                onPressed: () => Navigator.of(context).pop(true),
                child: Text(
                  requester == null
                      ? l10n.egressDialogSend
                      : l10n.egressDialogAllow,
                ),
              ),
            ],
          );
        },
      ) ??
      false;
}

/// What this run does with memory, in the two shapes memory actually takes.
///
/// Pinned means the words are already in the prompt. Reachable means a tool
/// call would have to go and get them, and might never. Collapsing the two into
/// one "pinned into this run" heading — which is what a single list of every
/// disclosed row amounts to — tells a person their accepted beliefs are already
/// on their way to a remote model when they are not, and that is the exact
/// claim this dialog exists to get right.
///
/// Neither the snapshot fingerprint nor any content hash appears here: a person
/// cannot check a digest, and showing one only teaches them to click past it.
class _MemorySection extends StatelessWidget {
  const _MemorySection({required this.disclosure});

  final RemoteEgressDisclosure disclosure;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final small = Theme.of(context).textTheme.bodySmall;
    final pinned = disclosure.pinnedMemory;
    final reachable = disclosure.toolReachableMemory;
    final tools = disclosure.memoryTools;

    return Column(
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        const SizedBox(height: 8),
        if (pinned.isNotEmpty) ...[
          _Heading(l10n.memoryEgressPinnedHeading),
          const SizedBox(height: 4),
          Text(l10n.memoryEgressPinnedDetail, style: small),
          const SizedBox(height: 6),
          for (final note in pinned) _MemoryRow(note: note),
        ],
        if (reachable.isNotEmpty) ...[
          _Heading(l10n.memoryEgressReachableHeading),
          const SizedBox(height: 4),
          Text(l10n.memoryEgressReachableDetail, style: small),
          const SizedBox(height: 6),
          for (final note in reachable) _MemoryRow(note: note),
        ],
        if (tools.isNotEmpty) ...[
          _Heading(l10n.memoryEgressToolsHeading),
          const SizedBox(height: 6),
          for (final tool in tools)
            Padding(
              padding: const EdgeInsets.only(bottom: 4),
              child: Text(tool),
            ),
          Text(l10n.memoryEgressToolsDetail, style: small),
        ],
        // The category was disclosed and nothing was named under it. Saying
        // that out loud beats an empty space, which reads as "nothing".
        if (pinned.isEmpty && reachable.isEmpty && tools.isEmpty)
          Text(l10n.memoryEgressUnnamed, style: small),
      ],
    );
  }
}

class _MemoryRow extends StatelessWidget {
  /// Two beliefs can carry the same title, so a title is not an identity.
  /// Keying on the id the server named keeps each row its own thing rather
  /// than one Flutter is free to recycle into another. The shipped server
  /// always sets an id — pinned documents carry their vault path in it — so
  /// the vault-path fallback is defence against a server that leaves the
  /// field empty, not a case any current wire produces.
  _MemoryRow({required this.note})
    : super(
        key: ValueKey(
          'egress-memory-${note.noteId.isEmpty ? note.vaultPath : note.noteId}',
        ),
      );

  final MemoryEgressDisclosure note;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final small = Theme.of(context).textTheme.bodySmall;
    final tierCopy = localizedEgressMemoryTierCopy(l10n, note.tier);
    final title = note.title.isEmpty ? note.vaultPath : note.title;
    // A pinned document's server title is its tier said again — "Persona"
    // under MEMORY_TIER_PERSONA — and "Persona · Persona" reads as a glitch
    // in the one dialog that must read as deliberate. Keyed on the tier, not
    // on string equality: the title is server-side English while the tier
    // copy is localized, so an equality check holds only while there is one
    // locale — and a belief titled "Belief" must not have its title
    // swallowed.
    final repeatsTier =
        note.tier == MemoryEgressTier.persona ||
        note.tier == MemoryEgressTier.profile;
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          // When the title repeats the tier, say it once; the vault path
          // below still names the file.
          Text(repeatsTier ? tierCopy : '$tierCopy · $title'),
          Text(note.vaultPath, style: small),
          Text(
            note.bodyMayBeSent
                ? l10n.memoryEgressBodyMayBeSent
                : l10n.memoryEgressNameOnly,
            style: small,
          ),
          if (note.sensitivity != MemorySensitivity.unspecified)
            Text(
              '${l10n.memorySensitivityLabel}: ${localizedMemorySensitivityCopy(l10n, note.sensitivity)}',
              style: small,
            ),
        ],
      ),
    );
  }
}

class _Heading extends StatelessWidget {
  const _Heading(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    return Text(text, style: const TextStyle(fontWeight: FontWeight.bold));
  }
}

String _agentHarnessVendorLabel(RemoteEgressDisclosure disclosure) {
  final parsed = disclosure.parsedAgentHarnessVendor;
  if (parsed != AgentHarnessVendor.unknown) return parsed.label;
  if (disclosure.agentHarnessVendor.isNotEmpty) {
    return disclosure.agentHarnessVendor;
  }
  return parsed.label;
}

class _AgentHarnessSection extends StatelessWidget {
  const _AgentHarnessSection({required this.disclosure});

  final RemoteEgressDisclosure disclosure;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context);
    final palette = AppColors.of(context);
    final small = Theme.of(context).textTheme.bodySmall;

    final vendorLabel = _agentHarnessVendorLabel(disclosure);

    final parsedTransport = disclosure.parsedAgentHarnessTransport;
    final transportLabel = parsedTransport != AgentHarnessTransport.unknown
        ? parsedTransport.label
        : (disclosure.agentHarnessTransport.isNotEmpty
              ? disclosure.agentHarnessTransport
              : parsedTransport.label);

    final governance = disclosure.parsedAgentHarnessGovernanceMode;

    return Column(
      key: const Key('egress-agent-harness-section'),
      mainAxisSize: MainAxisSize.min,
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        _Heading(l10n.egressDialogAgentHarnessHeading),
        const SizedBox(height: 6),
        Text(
          l10n.egressDialogAgentHarnessProfileLine(
            vendorLabel,
            disclosure.agentHarnessProfileId,
            transportLabel,
          ),
        ),
        const SizedBox(height: 6),
        if (governance == AgentHarnessGovernanceMode.turingMcpOnly)
          Text(
            l10n.egressDialogAgentHarnessGovernanceTuringMcpOnly,
            style: small,
          )
        else
          _EgressWarningBanner(
            key: const Key('egress-harness-governance-warning'),
            palette: palette,
            title:
                governance == AgentHarnessGovernanceMode.harnessManagedDisclosed
                ? l10n.egressDialogAgentHarnessGovernanceElevatedTitle
                : l10n.egressDialogAgentHarnessGovernanceUnknownTitle(
                    disclosure.agentHarnessGovernanceMode,
                  ),
            detail:
                governance == AgentHarnessGovernanceMode.harnessManagedDisclosed
                ? l10n.egressDialogAgentHarnessGovernanceElevatedDetail
                : l10n.egressDialogAgentHarnessGovernanceUnknownDetail,
          ),
        const SizedBox(height: 6),
        Text(
          disclosure.agentHarnessMcpBridgeEnabled
              ? l10n.egressDialogAgentHarnessMcpBridgeEnabled
              : l10n.egressDialogAgentHarnessMcpBridgeDisabled,
          style: small,
        ),
        const SizedBox(height: 6),
        if (disclosure.agentHarnessEphemeralSession)
          Text(l10n.egressDialogAgentHarnessEphemeral, style: small)
        else
          _EgressWarningBanner(
            key: const Key('egress-harness-persistence-warning'),
            palette: palette,
            title: l10n.egressDialogAgentHarnessPersistentTitle,
            detail: l10n.egressDialogAgentHarnessPersistentDetail,
          ),
      ],
    );
  }
}

class _EgressWarningBanner extends StatelessWidget {
  const _EgressWarningBanner({
    super.key,
    required this.palette,
    required this.title,
    required this.detail,
  });

  final AppPalette palette;
  final String title;
  final String detail;

  @override
  Widget build(BuildContext context) {
    final warning = palette.warning;
    final small = Theme.of(context).textTheme.bodySmall;
    return Container(
      padding: const EdgeInsets.all(10),
      decoration: BoxDecoration(
        color: warning.withValues(alpha: palette.isDark ? 0.16 : 0.11),
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: warning.withValues(alpha: 0.5)),
      ),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Icon(Icons.warning_amber_rounded, size: 17, color: warning),
          const SizedBox(width: 8),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  title,
                  style: const TextStyle(fontWeight: FontWeight.w600),
                ),
                const SizedBox(height: 2),
                Text(detail, style: small),
              ],
            ),
          ),
        ],
      ),
    );
  }
}

String _attachmentCountsSummary(
  AppLocalizations l10n,
  AttachmentEgressDisclosure disclosure,
) {
  final parts = <String>[];
  if (disclosure.imageCount > 0) {
    parts.add(l10n.egressAttachmentImagesCount(disclosure.imageCount));
  }
  if (disclosure.audioCount > 0) {
    parts.add(l10n.egressAttachmentAudioCount(disclosure.audioCount));
  }
  if (disclosure.fileCount > 0) {
    parts.add(l10n.egressAttachmentFilesCount(disclosure.fileCount));
  }
  return '${parts.join(', ')} (${formatAttachmentBytes(disclosure.totalBytes)})';
}
