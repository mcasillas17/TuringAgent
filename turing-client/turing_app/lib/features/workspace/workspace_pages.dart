import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/mcp_server.dart';
import '../../models/tool_descriptor.dart';
import '../../networking/api_client.dart';
import 'curated_catalog_sections.dart';
import 'custom_tools_section.dart';
import 'inbound_mcp_section.dart';

/// Shared page scaffolding so every destination gets the same measure,
/// heading rhythm and scroll behaviour.
class WorkspacePage extends StatelessWidget {
  const WorkspacePage({
    super.key,
    required this.title,
    required this.subtitle,
    required this.child,
  });

  final String title;
  final String subtitle;
  final Widget child;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return SingleChildScrollView(
      padding: const EdgeInsets.fromLTRB(28, 28, 28, 40),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 760),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: TextStyle(
                  fontSize: 24,
                  fontWeight: FontWeight.w700,
                  letterSpacing: -0.3,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 8),
              Text(
                subtitle,
                style: TextStyle(
                  fontSize: 14,
                  height: 1.55,
                  color: palette.textMuted,
                ),
              ),
              const SizedBox(height: 26),
              child,
            ],
          ),
        ),
      ),
    );
  }
}

/// Every tool the backend discovered, grouped by the MCP server offering it.
class McpsPage extends StatefulWidget {
  const McpsPage({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<McpsPage> createState() => _McpsPageState();
}

class _McpsPageState extends State<McpsPage> {
  late Future<McpRegistrySnapshot> _registry;
  final Set<String> _pendingToolPolicies = {};
  // Keyed by serverId so a pending enable/disable or delete for one server
  // disables only that server's Switch/popup, never a different server's.
  final Set<String> _pendingServerMutations = {};
  bool _reimporting = false;

  @override
  void initState() {
    super.initState();
    _registry = widget.apiClient.listMcpServers();
  }

  void _reload() {
    // Guards every caller uniformly — including the rotate dialog's own
    // catch path, which can only check its own (the dialog's) `mounted`
    // before invoking this callback, not this page's. Without this guard,
    // a rotation erroring out after this page has already been disposed
    // (e.g. navigation away while the modal rotation was in flight) would
    // call setState on a disposed State.
    if (!mounted) return;
    setState(() {
      _registry = widget.apiClient.listMcpServers();
    });
  }

  Future<void> _reimport() async {
    if (_reimporting) return;
    setState(() => _reimporting = true);
    try {
      final report = await widget.apiClient.reimportMcpJson();
      if (!mounted) return;
      _reload();
      await showDialog<void>(
        context: context,
        builder: (_) => _ImportReportDialog(report: report),
      );
    } catch (error) {
      // A reimport can commit some entries on the backend and still have
      // the RPC response itself fail (e.g. a post-commit audit write
      // erroring out), so the displayed state can no longer be trusted
      // as-is: reload before showing the error, the same way
      // _setServerEnabled's catch already does.
      if (mounted) _reload();
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('$error')));
    } finally {
      if (mounted) setState(() => _reimporting = false);
    }
  }

  Future<void> _rotateToken(McpServer server) async {
    final rotated = await showDialog<bool>(
      context: context,
      // The dialog manages its own dismissal via PopScope so it cannot be
      // dismissed by the barrier while a rotation is in flight.
      barrierDismissible: false,
      builder: (_) => _RotateTokenDialog(
        apiClient: widget.apiClient,
        server: server,
        onReloadRequested: _reload,
      ),
    );
    if (rotated == true && mounted) _reload();
  }

  Future<void> _manageCustomHeaders(McpServer server) async {
    final updated = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (_) => _CustomHeadersDialog(
        apiClient: widget.apiClient,
        server: server,
        onReloadRequested: _reload,
      ),
    );
    if (updated == true && mounted) _reload();
  }

  Future<void> _manageOAuthConfig(McpServer server) async {
    final updated = await showDialog<bool>(
      context: context,
      barrierDismissible: false,
      builder: (_) => _OAuthConfigDialog(
        apiClient: widget.apiClient,
        server: server,
        onReloadRequested: _reload,
      ),
    );
    if (updated == true && mounted) _reload();
  }

  // Confirms before turning ON a remote-url server specifically: unlike
  // every other enable/disable transition (disabling any server, or
  // enabling a local-container/bundled one), flipping a remote server on
  // makes this app contact an endpoint outside this machine immediately
  // — to discover its tools — and sends that server's own stored bearer
  // token along, if one is configured. Dismissing the dialog any way
  // other than the explicit "Enable and discover" confirm — Cancel, the
  // barrier, or the platform back gesture — is equally safe: none of
  // them call _setServerEnabled, since only `confirmed == true` does.
  Future<void> _handleEnabledChanged(McpServer server, bool enabled) async {
    if (enabled && server.tier == McpServerTier.remoteUrl) {
      final confirmed = await showDialog<bool>(
        context: context,
        builder: (_) => _EnableRemoteServerConfirmationDialog(server: server),
      );
      if (confirmed != true || !mounted) return;
    }
    await _setServerEnabled(server, enabled);
  }

  Future<void> _setServerEnabled(McpServer server, bool enabled) async {
    if (_pendingServerMutations.contains(server.serverId)) return;
    setState(() => _pendingServerMutations.add(server.serverId));
    try {
      await widget.apiClient.setMcpServerEnabled(
        serverId: server.serverId,
        enabled: enabled,
      );
      if (mounted) _reload();
    } catch (error) {
      // A mutation can commit on the backend and still have its RPC
      // response fail (e.g. a post-commit audit write erroring out), so
      // the displayed state can no longer be trusted as-is: reload before
      // showing the error, so the registry — and this server's Switch —
      // reflect whatever actually happened, not the pre-mutation snapshot.
      if (mounted) _reload();
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('$error')));
    } finally {
      if (mounted) {
        setState(() => _pendingServerMutations.remove(server.serverId));
      }
    }
  }

  Future<void> _setToolPolicy(
    McpServer server,
    ToolDescriptor tool,
    ToolPolicy policy,
  ) async {
    final mutationKey = '${server.serverId}/${tool.toolName}';
    if (_pendingToolPolicies.contains(mutationKey)) return;
    setState(() => _pendingToolPolicies.add(mutationKey));
    try {
      await widget.apiClient.updateMcpToolPolicy(
        serverId: server.serverId,
        toolName: tool.toolName,
        policy: policy,
      );
      if (mounted) _reload();
    } catch (error) {
      // Same reasoning as _setServerEnabled's catch: a policy update can
      // commit on the backend and still have its RPC response fail (e.g. a
      // post-commit audit write erroring out), so the displayed state can
      // no longer be trusted as-is. Reload before showing the error so the
      // registry — and this tool's picker — reflect whatever actually
      // happened, not the pre-mutation snapshot.
      if (mounted) _reload();
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('$error')));
    } finally {
      if (mounted) {
        setState(() => _pendingToolPolicies.remove(mutationKey));
      }
    }
  }

  // Shows a confirmation dialog naming the server and what removing it
  // does before ever dispatching the destructive call: a stray or
  // mis-tapped popup-menu selection must not be enough on its own to
  // delete a server's stored token, its per-tool policies, and (if
  // mcp.json still declares it) suppress it against reimport until it is
  // explicitly added again. Dismissing this dialog any way other than the
  // explicit "Remove server" confirm — Cancel, the barrier, or the
  // platform back gesture — is equally safe: none of them call
  // _deleteServer, since only `confirmed == true` does.
  Future<void> _confirmAndDeleteServer(McpServer server) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (_) => _RemoveServerConfirmationDialog(server: server),
    );
    if (confirmed != true || !mounted) return;
    await _deleteServer(server);
  }

  Future<void> _deleteServer(McpServer server) async {
    if (_pendingServerMutations.contains(server.serverId)) return;
    setState(() => _pendingServerMutations.add(server.serverId));
    try {
      await widget.apiClient.deleteMcpServer(serverId: server.serverId);
      if (mounted) _reload();
    } catch (error) {
      // A delete can commit on the backend and still have its RPC response
      // fail (e.g. a post-commit audit write erroring out), so the
      // displayed state can no longer be trusted as-is: reload before
      // showing the error, the same way _setServerEnabled's catch already
      // does.
      if (mounted) _reload();
      if (!mounted) return;
      ScaffoldMessenger.of(
        context,
      ).showSnackBar(SnackBar(content: Text('$error')));
    } finally {
      if (mounted) {
        setState(() => _pendingServerMutations.remove(server.serverId));
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return WorkspacePage(
      title: 'MCPs',
      subtitle:
          'Registered tool servers and their policies. Registering a server '
          'here does not turn it on — every server, added or imported, stays '
          'disabled until you enable it. Enabling a remote server contacts '
          'its endpoint to discover its tools; every run still asks before '
          'sending a tool call\'s arguments/results, the same per-run '
          'egress confirmation as any other destination off this machine.',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          _AddServerCard(apiClient: widget.apiClient, onRegistered: _reload),
          const SizedBox(height: 16),
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              key: const Key('mcpsReimportButton'),
              onPressed: _reimporting ? null : _reimport,
              icon: const Icon(Icons.sync, size: 16),
              label: Text(_reimporting ? 'Reimporting…' : 'Re-import mcp.json'),
            ),
          ),
          const SizedBox(height: 12),
          FutureBuilder<McpRegistrySnapshot>(
            future: _registry,
            builder: (context, snapshot) {
              if (snapshot.connectionState != ConnectionState.done) {
                return const WorkspaceLoading();
              }
              if (snapshot.hasError) {
                return _PageError(
                  message: '${snapshot.error}',
                  onRetry: _reload,
                );
              }
              final registry =
                  snapshot.data ??
                  McpRegistrySnapshot(servers: const [], unsupported: const []);
              if (registry.servers.isEmpty &&
                  registry.unsupported.isEmpty &&
                  !registry.registryDegraded) {
                return WorkspaceNotice(
                  icon: Icons.hub_outlined,
                  title: 'No MCP servers registered',
                  body:
                      'Add a server here to register it immediately. For '
                      'bulk setup, edit the mounted mcp.json file and choose '
                      'Re-import mcp.json. Neither path needs a backend '
                      'restart.',
                  onRetry: _reload,
                );
              }
              final servers = registry.servers.toList()
                ..sort((a, b) => a.name.compareTo(b.name));
              return Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: [
                  // A systemic, registry-wide degraded condition (see
                  // ListMcpServersResponse.registry_degraded/
                  // registry_degradation_reason) is an explicit, structured
                  // signal — never a synthetic entry mixed into
                  // `unsupported` below, which describes only ordinary
                  // per-entry mcp.json import refusals. Rendered once,
                  // outside that loop, with its own key so it can never
                  // collide with (or be confused for) any entry's own
                  // per-name key.
                  if (registry.registryDegraded) ...[
                    WorkspaceNotice(
                      key: const Key('mcpRegistryDegradedNotice'),
                      icon: Icons.warning_amber_outlined,
                      title: 'MCP registry is running in a degraded state',
                      body: registry.registryDegradationReason,
                      tone: AppColors.warning,
                      compact: true,
                    ),
                    const SizedBox(height: 12),
                  ],
                  for (final unsupported in registry.unsupported) ...[
                    WorkspaceNotice(
                      key: Key('mcpUnsupportedNotice-${unsupported.name}'),
                      icon: Icons.block_outlined,
                      title: '${unsupported.name} was not imported',
                      body: unsupported.reason,
                      tone: AppColors.warning,
                    ),
                    const SizedBox(height: 12),
                  ],
                  for (final server in servers) ...[
                    _ServerCard(
                      server: server,
                      palette: palette,
                      onEnabledChanged: server.tier == McpServerTier.bundled
                          ? null
                          : (enabled) => _handleEnabledChanged(server, enabled),
                      onDelete: server.tier == McpServerTier.bundled
                          ? null
                          : () => _confirmAndDeleteServer(server),
                      // Backend refuses setting a static bearer token while
                      // OAuth is active; hide the action when OAuth is
                      // configured so the menu only offers valid mutations.
                      onRotateToken:
                          server.tier == McpServerTier.bundled ||
                              (server.oauth?.configured ?? false)
                          ? null
                          : () => _rotateToken(server),
                      onCustomHeaders: server.tier == McpServerTier.bundled
                          ? null
                          : () => _manageCustomHeaders(server),
                      onOAuthConfig: server.tier == McpServerTier.remoteUrl
                          ? () => _manageOAuthConfig(server)
                          : null,
                      onPolicyChanged: (tool, policy) =>
                          _setToolPolicy(server, tool, policy),
                      pendingToolPolicies: _pendingToolPolicies,
                      busy: _pendingServerMutations.contains(server.serverId),
                    ),
                    const SizedBox(height: 12),
                  ],
                ],
              );
            },
          ),
          CuratedMcpCatalogSection(
            apiClient: widget.apiClient,
            onImported: _reload,
          ),
          InboundMcpSection(apiClient: widget.apiClient),
          const SizedBox(height: 24),
          CustomToolsSection(apiClient: widget.apiClient),
        ],
      ),
    );
  }
}

class _ServerCard extends StatelessWidget {
  const _ServerCard({
    required this.server,
    required this.palette,
    required this.onEnabledChanged,
    required this.onDelete,
    required this.onRotateToken,
    required this.onCustomHeaders,
    required this.onOAuthConfig,
    required this.onPolicyChanged,
    required this.pendingToolPolicies,
    required this.busy,
  });

  final McpServer server;
  final AppPalette palette;
  final ValueChanged<bool>? onEnabledChanged;
  final VoidCallback? onDelete;
  final VoidCallback? onRotateToken;
  final VoidCallback? onCustomHeaders;
  final VoidCallback? onOAuthConfig;
  final void Function(ToolDescriptor tool, ToolPolicy policy) onPolicyChanged;
  final Set<String> pendingToolPolicies;
  // True while an enable/disable or delete for this server is in flight, so
  // the Switch and popup can be disabled and a rapid second tap cannot
  // submit a duplicate write.
  final bool busy;

  @override
  Widget build(BuildContext context) {
    final tools = server.tools.toList()
      ..sort((a, b) => a.toolName.compareTo(b.toolName));
    // A non-bundled server with no configured endpoint (a migration-0016
    // legacy placeholder, or any other server that has not yet been
    // pointed at a real url) can never be enabled — the backend itself
    // refuses SetMcpServerEnabled with FailedPrecondition for one — so the
    // switch is disabled here too, rather than only surfacing that
    // refusal after a round trip. Bundled servers are excluded: their url
    // is never empty in practice, and their switch is already disabled
    // for the separate bundled reason (see onEnabledChanged below), which
    // gets its own semantics rather than this placeholder-specific one.
    final bool isUnconfiguredPlaceholder =
        server.tier != McpServerTier.bundled && server.url.isEmpty;
    final ValueChanged<bool>? effectiveOnEnabledChanged =
        isUnconfiguredPlaceholder ? null : onEnabledChanged;
    Widget enableSwitch = Switch(
      value: server.enabled,
      onChanged: busy ? null : effectiveOnEnabledChanged,
    );
    if (isUnconfiguredPlaceholder) {
      enableSwitch = Tooltip(
        message:
            'This server has no endpoint configured yet; register or '
            'import one before enabling it',
        child: enableSwitch,
      );
    }
    return Container(
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(16, 14, 16, 12),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                // Split across two lines rather than one crowded Row: the
                // name needs to be able to take all available width and
                // ellipsize on its own line, while the trailing controls
                // (count/switch/menu) wrap onto a new line instead of
                // overflowing at compact widths.
                Row(
                  children: [
                    Icon(Icons.dns_outlined, size: 16, color: palette.brand),
                    const SizedBox(width: 9),
                    Expanded(
                      child: Text(
                        server.name,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: TextStyle(
                          fontSize: 14.5,
                          fontWeight: FontWeight.w600,
                          color: palette.text,
                        ),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 4),
                // The canonical, already-registered endpoint — never the
                // token, which this model never carries — so an operator
                // can verify the exact destination they registered. A
                // migration-0016 (or otherwise legacy) placeholder never
                // had a real url, so an empty one is rendered as an honest
                // warning rather than silently as blank space.
                Row(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Icon(
                      server.url.isEmpty ? Icons.link_off : Icons.link,
                      size: 13,
                      color: server.url.isEmpty
                          ? palette.warning
                          : palette.textMuted,
                    ),
                    const SizedBox(width: 6),
                    Expanded(
                      child: server.url.isEmpty
                          ? Text(
                              'Endpoint not configured',
                              maxLines: 1,
                              overflow: TextOverflow.ellipsis,
                              style: TextStyle(
                                fontSize: 12,
                                color: palette.warning,
                              ),
                            )
                          : Tooltip(
                              message: server.url,
                              // A SelectionArea makes the Text selectable
                              // (so the endpoint can still be copied)
                              // without SelectableText's lack of an
                              // `overflow` param, which let a long
                              // endpoint clip raw instead of ellipsizing;
                              // the Tooltip above still surfaces the full
                              // value on hover/long-press regardless of
                              // how much is visually truncated.
                              child: SelectionArea(
                                child: Text(
                                  server.url,
                                  maxLines: 1,
                                  overflow: TextOverflow.ellipsis,
                                  style: TextStyle(
                                    fontSize: 12,
                                    fontFamily: 'monospace',
                                    color: palette.textMuted,
                                  ),
                                ),
                              ),
                            ),
                    ),
                  ],
                ),
                const SizedBox(height: 6),
                Wrap(
                  alignment: WrapAlignment.spaceBetween,
                  crossAxisAlignment: WrapCrossAlignment.center,
                  spacing: 8,
                  runSpacing: 6,
                  children: [
                    Text(
                      tools.length == 1 ? '1 tool' : '${tools.length} tools',
                      style: TextStyle(
                        fontSize: 12.5,
                        color: palette.textMuted,
                      ),
                    ),
                    Wrap(
                      spacing: 4,
                      runSpacing: 4,
                      crossAxisAlignment: WrapCrossAlignment.center,
                      children: [
                        if (busy)
                          // A remote enable/disable can involve a
                          // tools/list round trip; without this, the
                          // disabled Switch alone can look like the tap
                          // was simply ignored.
                          Padding(
                            padding: const EdgeInsets.symmetric(horizontal: 2),
                            child: Semantics(
                              label: 'Updating ${server.name}',
                              child: const SizedBox(
                                width: 16,
                                height: 16,
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                ),
                              ),
                            ),
                          ),
                        enableSwitch,
                        if (onRotateToken != null ||
                            onCustomHeaders != null ||
                            onOAuthConfig != null ||
                            onDelete != null)
                          PopupMenuButton<String>(
                            enabled: !busy,
                            tooltip: 'Actions for ${server.name}',
                            icon: const Icon(Icons.more_vert, size: 18),
                            onSelected: (value) {
                              if (value == 'rotate') onRotateToken?.call();
                              if (value == 'headers') onCustomHeaders?.call();
                              if (value == 'oauth') onOAuthConfig?.call();
                              if (value == 'delete') onDelete?.call();
                            },
                            itemBuilder: (context) => [
                              if (onRotateToken != null)
                                const PopupMenuItem(
                                  value: 'rotate',
                                  child: Text('Rotate token'),
                                ),
                              if (onCustomHeaders != null)
                                const PopupMenuItem(
                                  value: 'headers',
                                  child: Text('Custom headers'),
                                ),
                              if (onOAuthConfig != null)
                                const PopupMenuItem(
                                  value: 'oauth',
                                  child: Text('OAuth'),
                                ),
                              if (onDelete != null)
                                const PopupMenuItem(
                                  value: 'delete',
                                  child: Text('Remove'),
                                ),
                            ],
                          ),
                      ],
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                Wrap(
                  spacing: 6,
                  runSpacing: 6,
                  children: [
                    _ServerBadge(label: _tierLabel(server.tier)),
                    _ServerBadge(
                      label: _livenessLabel(server),
                      tone: server.liveness == McpServerLiveness.down
                          ? AppColors.danger
                          : null,
                    ),
                    _ServerBadge(
                      label: server.sandboxConfined
                          ? 'Sandbox-confined'
                          : 'Not sandbox-confined',
                      tone: server.sandboxConfined
                          ? AppColors.success
                          : AppColors.warning,
                    ),
                    if (server.oauth case final oauth? when oauth.configured)
                      _ServerBadge(
                        key: Key('mcpServerOAuthBadge-${server.serverId}'),
                        label: _oauthLabel(oauth),
                        tooltip: _oauthTooltip(oauth),
                      ),
                    if (server.customHeaderNames.isNotEmpty)
                      _ServerBadge(
                        key: Key(
                          'mcpServerCustomHeadersBadge-${server.serverId}',
                        ),
                        label: _customHeadersLabel(server.customHeaderNames),
                        tooltip: server.customHeaderNames.join(', '),
                      ),
                  ],
                ),
                if (server.statusMessage.isNotEmpty) ...[
                  const SizedBox(height: 8),
                  Text(
                    server.statusMessage,
                    style: TextStyle(fontSize: 12, color: palette.danger),
                  ),
                ],
              ],
            ),
          ),
          Divider(height: 1, color: palette.border),
          for (final tool in tools)
            Padding(
              padding: const EdgeInsets.fromLTRB(16, 11, 16, 11),
              child: Wrap(
                spacing: 12,
                runSpacing: 8,
                alignment: WrapAlignment.spaceBetween,
                crossAxisAlignment: WrapCrossAlignment.center,
                children: [
                  ConstrainedBox(
                    // Bounded so a long tool name ellipsizes instead of
                    // pushing the policy picker off the card at compact
                    // widths, matching the name treatment in the header.
                    constraints: const BoxConstraints(maxWidth: 150),
                    child: Text(
                      tool.toolName,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontSize: 13.5,
                        fontFamily: 'monospace',
                        color: palette.text,
                      ),
                    ),
                  ),
                  ToolPolicyPicker(
                    policy: tool.policy,
                    present:
                        tool.present || server.tier == McpServerTier.bundled,
                    busy: pendingToolPolicies.contains(
                      '${server.serverId}/${tool.toolName}',
                    ),
                    onChanged: (policy) {
                      if (policy != null) onPolicyChanged(tool, policy);
                    },
                  ),
                ],
              ),
            ),
        ],
      ),
    );
  }
}

/// Lets a server be registered directly from the page — no file edit or
/// restart needed. Kept as a single vertically stacked card (rather than a
/// row of fields) so it cannot overflow even at very narrow widths.
class _AddServerCard extends StatefulWidget {
  const _AddServerCard({required this.apiClient, required this.onRegistered});

  final TuringApi apiClient;
  final VoidCallback onRegistered;

  @override
  State<_AddServerCard> createState() => _AddServerCardState();
}

class _AddServerCardState extends State<_AddServerCard> {
  final _name = TextEditingController();
  final _url = TextEditingController();
  final _token = TextEditingController();
  McpServerTier _tier = McpServerTier.localContainer;
  // True once the user has explicitly picked a tier from the dropdown
  // themselves. Until then, typing in the URL field auto-selects the
  // tier its own scheme implies (see _autoSelectTierFromUrl) — but never
  // overrides an explicit choice the user already made, and the backend
  // still independently validates whatever tier is finally submitted
  // against the URL regardless of how it got selected (see
  // classifyImportedURL/validateServerDefinition), so this is purely a
  // convenience default, never a trust boundary.
  bool _tierManuallySet = false;
  bool _submitting = false;
  String? _error;
  String? _status;

  @override
  void initState() {
    super.initState();
    _url.addListener(_autoSelectTierFromUrl);
  }

  @override
  void dispose() {
    _url.removeListener(_autoSelectTierFromUrl);
    _name.dispose();
    _url.dispose();
    _token.dispose();
    super.dispose();
  }

  // Mirrors the backend's own URL-scheme tier derivation (see
  // classifyImportedURL) closely enough that a first-time `https://`
  // paste selects "Remote URL" and a first-time `http://` paste selects
  // "Local container" without the user needing to also open the tier
  // dropdown themselves — so a first submission of either shape succeeds
  // without a manual correction. This only ever runs before the user has
  // manually chosen a tier (_tierManuallySet); once they have, typing in
  // the URL field never silently changes their choice back. The field's
  // raw text is trimmed (matching what _submit already does to the URL
  // it actually sends) and lower-cased (matching classifyImportedURL's
  // own case-insensitive strings.ToLower(parsed.Scheme) check) before the
  // scheme comparison, so a pasted URL with leading/trailing whitespace
  // or an upper/mixed-case scheme (e.g. "HTTPS://…", common from a
  // browser's address bar or a copy-pasted curl command) still
  // auto-selects the correct tier on the very first submission, rather
  // than silently falling through to whatever tier the field already
  // happened to show.
  void _autoSelectTierFromUrl() {
    if (_tierManuallySet) return;
    final normalized = _url.text.trim().toLowerCase();
    final McpServerTier? detected;
    if (normalized.startsWith('https://')) {
      detected = McpServerTier.remoteUrl;
    } else if (normalized.startsWith('http://')) {
      detected = McpServerTier.localContainer;
    } else {
      detected = null;
    }
    if (detected != null && detected != _tier) {
      setState(() => _tier = detected!);
    }
  }

  Future<void> _submit() async {
    if (_submitting) return;
    final name = _name.text.trim();
    final url = _url.text.trim();
    // Checked here so the reason appears next to the fields instead of a
    // failed round trip, and so the token is never sent for an otherwise
    // invalid submission.
    if (name.isEmpty || url.isEmpty) {
      setState(() {
        _error = 'Name and URL are required.';
        _status = null;
      });
      return;
    }
    setState(() {
      _submitting = true;
      _error = null;
      _status = null;
    });
    try {
      await widget.apiClient.registerMcpServer(
        name: name,
        url: url,
        tier: _tier,
        bearerToken: _token.text,
      );
      if (!mounted) return;
      // Cleared on success — especially the token, which this app never
      // shows again once it has been sent.
      _name.clear();
      _url.clear();
      _token.clear();
      setState(() {
        _submitting = false;
        _tier = McpServerTier.localContainer;
        _tierManuallySet = false;
        _status = '"$name" added. It stays disabled until you turn it on.';
      });
      widget.onRegistered();
    } catch (error) {
      if (!mounted) return;
      // The token is cleared even on failure: once it has been sent for an
      // attempt, this app does not hold onto it or offer it back — the user
      // retypes it if they retry, rather than it sitting in memory or being
      // resubmitted silently.
      _token.clear();
      setState(() {
        _submitting = false;
        _error = '$error';
      });
      // A registration can commit on the backend and still have its RPC
      // response fail (e.g. a post-commit audit write erroring out), so
      // the displayed state can no longer be trusted as-is: reload through
      // the same callback the success path uses, the same way
      // _setServerEnabled's catch already reloads before showing its own
      // error.
      widget.onRegistered();
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Container(
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      padding: const EdgeInsets.fromLTRB(16, 14, 16, 16),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Icon(Icons.add_circle_outline, size: 18, color: palette.brand),
              const SizedBox(width: 8),
              Text(
                'Add server',
                style: TextStyle(
                  fontSize: 14.5,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            'Registers immediately — no file edit or restart needed. It '
            'stays disabled until you turn it on.',
            style: TextStyle(fontSize: 12.5, color: palette.textMuted),
          ),
          const SizedBox(height: 12),
          TextField(
            key: const Key('mcpsAddName'),
            controller: _name,
            decoration: const InputDecoration(
              labelText: 'Name',
              isDense: true,
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 10),
          TextField(
            key: const Key('mcpsAddUrl'),
            controller: _url,
            decoration: const InputDecoration(
              labelText: 'URL',
              isDense: true,
              border: OutlineInputBorder(),
            ),
          ),
          const SizedBox(height: 10),
          DropdownButtonFormField<McpServerTier>(
            key: const Key('mcpsAddTier'),
            initialValue: _tier,
            isExpanded: true,
            decoration: const InputDecoration(
              labelText: 'Server type',
              isDense: true,
              border: OutlineInputBorder(),
            ),
            // Bundled servers ship with the backend and are never offered
            // here — only tiers a user can actually register are listed.
            items: const [
              DropdownMenuItem(
                value: McpServerTier.localContainer,
                child: Text('Local container'),
              ),
              DropdownMenuItem(
                value: McpServerTier.remoteUrl,
                child: Text('Remote URL'),
              ),
            ],
            onChanged: _submitting
                ? null
                : (value) {
                    if (value != null) {
                      setState(() {
                        _tier = value;
                        _tierManuallySet = true;
                      });
                    }
                  },
          ),
          const SizedBox(height: 10),
          _ObscuredTokenField(
            fieldKey: const Key('mcpsAddToken'),
            controller: _token,
            labelText: 'Bearer token (optional)',
            helperText:
                'Stored sealed. Never shown again \u2014 rotate to replace.',
          ),
          const SizedBox(height: 12),
          Align(
            alignment: Alignment.centerLeft,
            child: FilledButton(
              key: const Key('mcpsAddSubmit'),
              onPressed: _submitting ? null : _submit,
              child: Text(_submitting ? 'Adding…' : 'Add server'),
            ),
          ),
          if (_error != null) ...[
            const SizedBox(height: 10),
            Semantics(
              liveRegion: true,
              child: Text(
                _error!,
                style: TextStyle(fontSize: 12.5, color: palette.danger),
              ),
            ),
          ],
          if (_status != null) ...[
            const SizedBox(height: 10),
            Semantics(
              liveRegion: true,
              child: Text(
                _status!,
                style: TextStyle(fontSize: 12.5, color: palette.success),
              ),
            ),
          ],
        ],
      ),
    );
  }
}

/// Bounds dialog content to a sane width on desktop while staying scrollable
/// and shrinking down safely on compact/mobile viewports.
///
/// The subtracted amount is derived from what [AlertDialog] itself actually
/// reserves outside the content area — its `insetPadding` (dialog margin
/// from the screen edges) plus the default `contentPadding` it applies
/// around content (see `AlertDialog`'s defaults in the Flutter SDK) — rather
/// than a single opaque constant, so it tracks the dialog's real chrome
/// instead of an estimate that can drift out of sync with it.
double _dialogWidth(BuildContext context, double preferred) {
  final theme = Theme.of(context);
  final insetPadding =
      theme.dialogTheme.insetPadding ??
      const EdgeInsets.symmetric(horizontal: 40, vertical: 24);
  final contentPadding = EdgeInsets.only(
    left: 24,
    top: theme.useMaterial3 ? 16 : 20,
    right: 24,
    bottom: 24,
  );
  final horizontalChrome = insetPadding.horizontal + contentPadding.horizontal;
  final available = MediaQuery.of(context).size.width - horizontalChrome;
  final width = available < 0 ? 0.0 : available;
  return width < preferred ? width : preferred;
}

/// A token entry field with the security-sensitive configuration — obscured,
/// no autocorrect, no suggestions — kept in one place so the add-server form
/// and the rotate-token dialog can't drift out of sync with each other.
class _ObscuredTokenField extends StatelessWidget {
  const _ObscuredTokenField({
    required this.fieldKey,
    required this.controller,
    required this.labelText,
    this.helperText,
    this.enabled = true,
  });

  final Key fieldKey;
  final TextEditingController controller;
  final String labelText;
  // Optional explanatory text shown under the field — used by the
  // add-server form to make explicit what "sealed" means for a token
  // that, once sent, this app never reads back or displays again.
  final String? helperText;
  final bool enabled;

  @override
  Widget build(BuildContext context) {
    return TextField(
      key: fieldKey,
      controller: controller,
      enabled: enabled,
      obscureText: true,
      autocorrect: false,
      enableSuggestions: false,
      decoration: InputDecoration(
        labelText: labelText,
        helperText: helperText,
        helperMaxLines: 2,
        isDense: true,
        border: const OutlineInputBorder(),
      ),
    );
  }
}

class _ImportReportDialog extends StatelessWidget {
  const _ImportReportDialog({required this.report});

  final McpImportReport report;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return AlertDialog(
      title: const Text('mcp.json re-imported'),
      content: SizedBox(
        width: _dialogWidth(context, 420),
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              _ReportSection(title: 'Imported', entries: report.imported),
              const SizedBox(height: 12),
              _ReportSection(
                title: 'Skipped',
                // A bare name here could be mistaken for "nothing changed,
                // safe to ignore" — but this server was already registered
                // under that exact name, and whatever mcp.json currently
                // says about its url/token/policy was NOT applied: the
                // previously registered settings were kept as-is. Naming
                // that explicitly guards against an operator assuming an
                // mcp.json edit took effect just because the name shows up
                // here.
                entries: report.skipped.map(
                  (name) =>
                      '$name — already registered; existing settings '
                      'were kept',
                ),
              ),
              if (report.skipped.isNotEmpty) ...[
                const SizedBox(height: 6),
                Text(
                  'To point a skipped server at a new endpoint: remove it, '
                  'then add it again with the new URL.',
                  style: TextStyle(fontSize: 12, color: palette.textMuted),
                ),
              ],
              const SizedBox(height: 12),
              _ReportSection(
                title: 'Refused',
                entries: report.refused.map((r) => '${r.name} — ${r.reason}'),
              ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('Close'),
        ),
      ],
    );
  }
}

class _ReportSection extends StatelessWidget {
  const _ReportSection({required this.title, required this.entries});

  final String title;
  final Iterable<String> entries;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final list = entries.toList();
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        Text(
          title,
          style: TextStyle(fontWeight: FontWeight.w600, color: palette.text),
        ),
        const SizedBox(height: 4),
        if (list.isEmpty)
          Text('None', style: TextStyle(color: palette.textMuted))
        else
          for (final entry in list)
            Padding(
              padding: const EdgeInsets.only(bottom: 2),
              child: Text(entry, style: TextStyle(color: palette.text)),
            ),
      ],
    );
  }
}

/// Confirms a destructive Remove before _McpsPageState._confirmAndDeleteServer
/// ever calls _deleteServer: names the server and states exactly what
/// removing it does, so a single popup-menu tap is never enough on its own
/// to delete a server's stored token and per-tool policies. Stateless: the
/// only work here is choosing which boolean to pop with, so — unlike
/// _RotateTokenDialog, which has an in-flight network call to guard against
/// early dismissal — there is no in-flight state to protect, and the
/// barrier/platform-back gesture are left free to dismiss it (equivalent to
/// Cancel: only an explicit "Remove server" tap ever pops `true`).
class _RemoveServerConfirmationDialog extends StatelessWidget {
  const _RemoveServerConfirmationDialog({required this.server});

  final McpServer server;

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text('Remove ${server.name}?'),
      content: SizedBox(
        width: _dialogWidth(context, 420),
        child: SingleChildScrollView(
          child: Text(
            'Removing "${server.name}" deletes its stored token and '
            'per-tool policies. If mcp.json still declares it, that entry '
            'stays suppressed on reimport — add it again from this page to '
            'restore it.',
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(false),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('mcpsConfirmRemove'),
          onPressed: () => Navigator.of(context).pop(true),
          child: const Text('Remove server'),
        ),
      ],
    );
  }
}

/// Confirms before a remote server's Switch flips from off to on: unlike
/// a local-container or bundled server (never confirmed) or turning any
/// server off (never confirmed either), this is the one transition that
/// makes the app contact a destination outside this machine immediately
/// — to discover its tools — and, if a bearer token is stored for it,
/// send that token along with the request. Naming the exact endpoint and
/// host lets an operator double check they mean to enable *this*
/// server, specifically, before that happens. Every run still asks
/// separately, afterward, before sending any one tool call's own
/// arguments or results — this dialog is only about the immediate
/// discovery contact enabling itself makes.
class _EnableRemoteServerConfirmationDialog extends StatelessWidget {
  const _EnableRemoteServerConfirmationDialog({required this.server});

  final McpServer server;

  @override
  Widget build(BuildContext context) {
    final host = Uri.tryParse(server.url)?.host ?? '';
    return AlertDialog(
      title: Text('Enable ${server.name}?'),
      content: SizedBox(
        // Compact: this dialog's own content is short (endpoint, host,
        // and one explanatory paragraph), so it does not need as wide a
        // dialog as the longer prose the remove/rotate dialogs show.
        width: _dialogWidth(context, 300),
        child: SingleChildScrollView(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                'Enabling "${server.name}" contacts its endpoint '
                'immediately to discover its tools:',
              ),
              const SizedBox(height: 8),
              SelectionArea(
                child: Text(
                  server.url,
                  style: const TextStyle(fontFamily: 'monospace'),
                ),
              ),
              if (host.isNotEmpty) ...[
                const SizedBox(height: 4),
                Text('Host: $host'),
              ],
              const SizedBox(height: 12),
              Text(
                'If a token is stored for this server, it is sent with '
                'that request. Each run still asks separately before '
                'sending any tool call\'s own arguments or results.',
              ),
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(false),
          child: const Text('Cancel'),
        ),
        FilledButton(
          key: const Key('mcpsConfirmEnableRemote'),
          onPressed: () => Navigator.of(context).pop(true),
          child: const Text('Enable and discover'),
        ),
      ],
    );
  }
}

/// Always opens with a fresh, empty, obscured token field — never
/// pre-filled with the current token, which this app never reads back.
class _RotateTokenDialog extends StatefulWidget {
  const _RotateTokenDialog({
    required this.apiClient,
    required this.server,
    required this.onReloadRequested,
  });

  final TuringApi apiClient;
  final McpServer server;
  // Invoked from the catch path only — a rotation can commit on the
  // backend and still have its RPC response fail, so the parent's
  // registry can no longer be trusted as-is even while this dialog stays
  // open with the error. The success path pops with `true` instead, and
  // the parent (_McpsPageState._rotateToken) reloads from that result, so
  // the two paths never both trigger a reload for the same attempt.
  final VoidCallback onReloadRequested;

  @override
  State<_RotateTokenDialog> createState() => _RotateTokenDialogState();
}

class _RotateTokenDialogState extends State<_RotateTokenDialog> {
  final _token = TextEditingController();
  bool _submitting = false;
  String? _error;

  @override
  void dispose() {
    _token.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_submitting) return;
    setState(() {
      _submitting = true;
      _error = null;
    });
    try {
      await widget.apiClient.rotateMcpServerToken(
        serverId: widget.server.serverId,
        bearerToken: _token.text,
      );
      if (!mounted) return;
      _token.clear();
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      // Cleared even on failure, matching the add-server form: once a
      // token has been sent for an attempt, this app does not hold onto it
      // or offer it back — the user retypes it if they retry.
      _token.clear();
      // A rotation can commit on the backend and still have its RPC
      // response fail (e.g. a post-commit audit write erroring out), so
      // the parent's displayed state can no longer be trusted as-is: ask
      // it to reload while this dialog stays open with the error, the
      // same way _setServerEnabled's catch already reloads before showing
      // its own error.
      widget.onReloadRequested();
      setState(() {
        _submitting = false;
        _error = '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    return PopScope(
      // Blocks the platform back gesture/button while a rotation is in
      // flight, matching the barrier (`barrierDismissible: false`, set by
      // the caller) and the disabled Cancel button below — the only way
      // out while pending is for the request to finish.
      canPop: !_submitting,
      child: AlertDialog(
        title: Text('Rotate token for ${widget.server.name}'),
        content: SizedBox(
          width: _dialogWidth(context, 420),
          child: SingleChildScrollView(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  'Enter a new bearer token, or leave it empty to clear the '
                  'token for this server.',
                ),
                const SizedBox(height: 12),
                _ObscuredTokenField(
                  fieldKey: const Key('mcpsRotateToken'),
                  controller: _token,
                  labelText: 'New bearer token',
                ),
                if (_error != null) ...[
                  const SizedBox(height: 10),
                  Semantics(
                    liveRegion: true,
                    child: Text(
                      _error!,
                      style: TextStyle(
                        fontSize: 12.5,
                        color: AppColors.of(context).danger,
                      ),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
        actions: [
          TextButton(
            onPressed: _submitting
                ? null
                : () => Navigator.of(context).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            key: const Key('mcpsRotateSubmit'),
            onPressed: _submitting ? null : _submit,
            child: Text(_submitting ? 'Rotating…' : 'Rotate token'),
          ),
        ],
      ),
    );
  }
}

class _HeaderEntry {
  _HeaderEntry()
    : name = TextEditingController(),
      value = TextEditingController();

  final TextEditingController name;
  final TextEditingController value;

  void clear() {
    name.clear();
    value.clear();
  }

  void dispose() {
    clear();
    name.dispose();
    value.dispose();
  }
}

/// Write-only custom HTTP header management dialog for a non-bundled MCP
/// server. Never echoes or pre-fills stored header values; clears all value
/// controllers on submit, error, cancel, and dispose.
class _CustomHeadersDialog extends StatefulWidget {
  const _CustomHeadersDialog({
    required this.apiClient,
    required this.server,
    required this.onReloadRequested,
  });

  final TuringApi apiClient;
  final McpServer server;
  final VoidCallback onReloadRequested;

  @override
  State<_CustomHeadersDialog> createState() => _CustomHeadersDialogState();
}

class _CustomHeadersDialogState extends State<_CustomHeadersDialog> {
  final List<_HeaderEntry> _entries = [_HeaderEntry()];
  bool _submitting = false;
  String? _error;

  @override
  void dispose() {
    for (final entry in _entries) {
      entry.dispose();
    }
    super.dispose();
  }

  void _clearValues() {
    for (final entry in _entries) {
      entry.value.clear();
    }
  }

  void _clearAll() {
    for (final entry in _entries) {
      entry.clear();
    }
  }

  void _addRow() {
    setState(() {
      _entries.add(_HeaderEntry());
      _error = null;
    });
  }

  void _removeRow(int index) {
    if (_entries.length <= 1) return;
    setState(() {
      final removed = _entries.removeAt(index);
      removed.dispose();
      _error = null;
    });
  }

  Future<void> _save() async {
    if (_submitting) return;
    final headers = <String, String>{};
    final seenLower = <String>{};
    for (final entry in _entries) {
      final name = entry.name.text.trim();
      final value = entry.value.text;
      if (name.isEmpty && value.isEmpty) continue;
      if (name.isEmpty || value.isEmpty) {
        setState(() {
          _error = 'Enter both a header name and value for every row.';
        });
        return;
      }
      final lower = name.toLowerCase();
      if (!seenLower.add(lower)) {
        setState(() {
          _error = 'Duplicate header name: $name.';
        });
        return;
      }
      headers[name] = value;
    }
    if (headers.isEmpty) {
      setState(() {
        _error =
            'Enter at least one header, or choose Clear headers to remove '
            'stored headers.';
      });
      return;
    }
    await _submitHeaders(headers);
  }

  Future<void> _clearHeaders() async {
    if (_submitting) return;
    await _submitHeaders(const {});
  }

  Future<void> _submitHeaders(Map<String, String> headers) async {
    setState(() {
      _submitting = true;
      _error = null;
    });
    try {
      await widget.apiClient.setMcpServerCustomHeaders(
        serverId: widget.server.serverId,
        customHeaders: headers,
      );
      if (!mounted) return;
      _clearAll();
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      _clearValues();
      widget.onReloadRequested();
      setState(() {
        _submitting = false;
        _error = '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return PopScope(
      canPop: !_submitting,
      child: AlertDialog(
        title: Text('Custom headers for ${widget.server.name}'),
        content: SizedBox(
          width: _dialogWidth(context, 460),
          child: SingleChildScrollView(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  'Saving replaces all custom HTTP headers stored for this '
                  'server. Header values are write-only and never shown again.',
                  style: TextStyle(fontSize: 13, color: palette.textMuted),
                ),
                if (widget.server.customHeaderNames.isNotEmpty) ...[
                  const SizedBox(height: 8),
                  Text(
                    'Currently configured: '
                    '${widget.server.customHeaderNames.join(', ')}',
                    style: TextStyle(fontSize: 12, color: palette.textMuted),
                  ),
                ],
                const SizedBox(height: 12),
                for (var i = 0; i < _entries.length; i++) ...[
                  if (i > 0) const SizedBox(height: 12),
                  Row(
                    children: [
                      Expanded(
                        child: Text(
                          'Header ${i + 1}',
                          style: TextStyle(
                            fontSize: 12,
                            fontWeight: FontWeight.w600,
                            color: palette.textMuted,
                          ),
                        ),
                      ),
                      if (_entries.length > 1)
                        IconButton(
                          key: Key('mcpsHeaderRemove-$i'),
                          tooltip: 'Remove header ${i + 1}',
                          onPressed: _submitting ? null : () => _removeRow(i),
                          icon: const Icon(Icons.close, size: 16),
                          visualDensity: VisualDensity.compact,
                        ),
                    ],
                  ),
                  const SizedBox(height: 6),
                  TextField(
                    key: Key('mcpsHeaderName-$i'),
                    controller: _entries[i].name,
                    enabled: !_submitting,
                    autocorrect: false,
                    enableSuggestions: false,
                    decoration: const InputDecoration(
                      labelText: 'Header name',
                      hintText: 'X-API-Key',
                      isDense: true,
                      border: OutlineInputBorder(),
                    ),
                  ),
                  const SizedBox(height: 8),
                  _ObscuredTokenField(
                    fieldKey: Key('mcpsHeaderValue-$i'),
                    controller: _entries[i].value,
                    enabled: !_submitting,
                    labelText: 'Header value',
                  ),
                ],
                const SizedBox(height: 8),
                Align(
                  alignment: Alignment.centerLeft,
                  child: TextButton.icon(
                    key: const Key('mcpsHeadersAddRow'),
                    onPressed: _submitting ? null : _addRow,
                    icon: const Icon(Icons.add, size: 16),
                    label: const Text('Add header'),
                  ),
                ),
                if (_error != null) ...[
                  const SizedBox(height: 8),
                  Semantics(
                    liveRegion: true,
                    child: Text(
                      _error!,
                      style: TextStyle(fontSize: 12.5, color: palette.danger),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
        actions: [
          TextButton(
            onPressed: _submitting
                ? null
                : () {
                    _clearAll();
                    Navigator.of(context).pop(false);
                  },
            child: const Text('Cancel'),
          ),
          TextButton(
            key: const Key('mcpsHeadersClear'),
            onPressed: _submitting ? null : _clearHeaders,
            child: const Text('Clear headers'),
          ),
          FilledButton(
            key: const Key('mcpsHeadersSave'),
            onPressed: _submitting ? null : _save,
            child: Text(_submitting ? 'Saving…' : 'Save headers'),
          ),
        ],
      ),
    );
  }
}

/// Write-only OAuth 2.0/2.1 client configuration dialog for a remote MCP
/// server. Non-sensitive summary fields (grant type, token URL, client ID,
/// scopes, resource) may be pre-filled for convenience; secrets (client secret
/// and refresh token) are never pre-filled and are cleared on submit, error,
/// cancel, grant switch, and dispose.
class _OAuthConfigDialog extends StatefulWidget {
  const _OAuthConfigDialog({
    required this.apiClient,
    required this.server,
    required this.onReloadRequested,
  });

  final TuringApi apiClient;
  final McpServer server;
  final VoidCallback onReloadRequested;

  @override
  State<_OAuthConfigDialog> createState() => _OAuthConfigDialogState();
}

class _OAuthConfigDialogState extends State<_OAuthConfigDialog> {
  late McpOAuthGrantType _grantType;
  late final TextEditingController _tokenUrl;
  late final TextEditingController _clientId;
  final _clientSecret = TextEditingController();
  final _refreshToken = TextEditingController();
  late final TextEditingController _scopes;
  late final TextEditingController _resource;
  bool _submitting = false;
  String? _error;

  @override
  void initState() {
    super.initState();
    final existing = widget.server.oauth;
    final configured = existing != null && existing.configured;
    _grantType =
        configured && existing.grantType != McpOAuthGrantType.unspecified
        ? existing.grantType
        : McpOAuthGrantType.clientCredentials;
    _tokenUrl = TextEditingController(
      text: configured ? existing.tokenUrl : '',
    );
    _clientId = TextEditingController(
      text: configured ? existing.clientId : '',
    );
    _scopes = TextEditingController(
      text: configured ? existing.scopes.join(' ') : '',
    );
    _resource = TextEditingController(
      text: configured ? existing.resource : '',
    );
  }

  void _clearSecrets() {
    _clientSecret.clear();
    _refreshToken.clear();
  }

  @override
  void dispose() {
    _clearSecrets();
    _tokenUrl.dispose();
    _clientId.dispose();
    _clientSecret.dispose();
    _refreshToken.dispose();
    _scopes.dispose();
    _resource.dispose();
    super.dispose();
  }

  Future<void> _save() async {
    if (_submitting) return;
    final tokenUrl = _tokenUrl.text.trim();
    final clientId = _clientId.text.trim();
    final clientSecret = _clientSecret.text;
    final refreshToken = _grantType == McpOAuthGrantType.refreshToken
        ? _refreshToken.text
        : '';
    if (tokenUrl.isEmpty) {
      setState(() => _error = 'Enter the OAuth token URL.');
      return;
    }
    if (clientId.isEmpty) {
      setState(() => _error = 'Enter the OAuth client ID.');
      return;
    }
    if (_grantType == McpOAuthGrantType.clientCredentials &&
        clientSecret.isEmpty) {
      setState(
        () => _error = 'Enter the client secret for client credentials.',
      );
      return;
    }
    if (_grantType == McpOAuthGrantType.refreshToken && refreshToken.isEmpty) {
      setState(
        () => _error = 'Enter the refresh token for refresh-token grant.',
      );
      return;
    }
    final scopes = _scopes.text
        .split(RegExp(r'[\s,]+'))
        .map((s) => s.trim())
        .where((s) => s.isNotEmpty)
        .toList();
    final resource = _resource.text.trim();

    setState(() {
      _submitting = true;
      _error = null;
    });
    try {
      await widget.apiClient.setMcpServerOAuthConfig(
        serverId: widget.server.serverId,
        oauth: McpOAuthConfigInput(
          grantType: _grantType,
          tokenUrl: tokenUrl,
          clientId: clientId,
          clientSecret: clientSecret,
          refreshToken: refreshToken,
          scopes: scopes,
          resource: resource,
        ),
      );
      if (!mounted) return;
      _clearSecrets();
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      _clearSecrets();
      widget.onReloadRequested();
      setState(() {
        _submitting = false;
        _error = '$error';
      });
    }
  }

  Future<void> _clearOAuth() async {
    if (_submitting) return;
    setState(() {
      _submitting = true;
      _error = null;
    });
    try {
      await widget.apiClient.setMcpServerOAuthConfig(
        serverId: widget.server.serverId,
        clear: true,
      );
      if (!mounted) return;
      _clearSecrets();
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      _clearSecrets();
      widget.onReloadRequested();
      setState(() {
        _submitting = false;
        _error = '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return PopScope(
      canPop: !_submitting,
      child: AlertDialog(
        title: Text('OAuth for ${widget.server.name}'),
        content: SizedBox(
          width: _dialogWidth(context, 460),
          child: SingleChildScrollView(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  'OAuth secrets are write-only, sealed on the backend, and '
                  'never shown again. Configuring OAuth clears any stored '
                  'static bearer token.',
                  style: TextStyle(fontSize: 13, color: palette.textMuted),
                ),
                const SizedBox(height: 12),
                DropdownButtonFormField<McpOAuthGrantType>(
                  key: const Key('mcpsOAuthGrantType'),
                  initialValue: _grantType,
                  isExpanded: true,
                  decoration: const InputDecoration(
                    labelText: 'Grant type',
                    isDense: true,
                    border: OutlineInputBorder(),
                  ),
                  items: const [
                    DropdownMenuItem(
                      value: McpOAuthGrantType.clientCredentials,
                      child: Text('Client credentials'),
                    ),
                    DropdownMenuItem(
                      value: McpOAuthGrantType.refreshToken,
                      child: Text('Refresh token'),
                    ),
                  ],
                  onChanged: _submitting
                      ? null
                      : (value) {
                          if (value != null && value != _grantType) {
                            if (value != McpOAuthGrantType.refreshToken) {
                              _refreshToken.clear();
                            }
                            setState(() {
                              _grantType = value;
                              _error = null;
                            });
                          }
                        },
                ),
                const SizedBox(height: 10),
                TextField(
                  key: const Key('mcpsOAuthTokenUrl'),
                  controller: _tokenUrl,
                  enabled: !_submitting,
                  autocorrect: false,
                  enableSuggestions: false,
                  decoration: const InputDecoration(
                    labelText: 'Token URL',
                    hintText: 'https://auth.example.com/oauth/token',
                    isDense: true,
                    border: OutlineInputBorder(),
                  ),
                ),
                const SizedBox(height: 10),
                TextField(
                  key: const Key('mcpsOAuthClientId'),
                  controller: _clientId,
                  enabled: !_submitting,
                  autocorrect: false,
                  enableSuggestions: false,
                  decoration: const InputDecoration(
                    labelText: 'Client ID',
                    isDense: true,
                    border: OutlineInputBorder(),
                  ),
                ),
                const SizedBox(height: 10),
                _ObscuredTokenField(
                  fieldKey: const Key('mcpsOAuthClientSecret'),
                  controller: _clientSecret,
                  enabled: !_submitting,
                  labelText: _grantType == McpOAuthGrantType.clientCredentials
                      ? 'Client secret'
                      : 'Client secret (optional)',
                ),
                if (_grantType == McpOAuthGrantType.refreshToken) ...[
                  const SizedBox(height: 10),
                  _ObscuredTokenField(
                    fieldKey: const Key('mcpsOAuthRefreshToken'),
                    controller: _refreshToken,
                    enabled: !_submitting,
                    labelText: 'Refresh token',
                  ),
                ],
                const SizedBox(height: 10),
                TextField(
                  key: const Key('mcpsOAuthScopes'),
                  controller: _scopes,
                  enabled: !_submitting,
                  autocorrect: false,
                  enableSuggestions: false,
                  decoration: const InputDecoration(
                    labelText: 'Scopes (optional)',
                    helperText: 'Space- or comma-separated scopes',
                    isDense: true,
                    border: OutlineInputBorder(),
                  ),
                ),
                const SizedBox(height: 10),
                TextField(
                  key: const Key('mcpsOAuthResource'),
                  controller: _resource,
                  enabled: !_submitting,
                  autocorrect: false,
                  enableSuggestions: false,
                  decoration: const InputDecoration(
                    labelText: 'Resource URL (optional)',
                    isDense: true,
                    border: OutlineInputBorder(),
                  ),
                ),
                if (_error != null) ...[
                  const SizedBox(height: 10),
                  Semantics(
                    liveRegion: true,
                    child: Text(
                      _error!,
                      style: TextStyle(fontSize: 12.5, color: palette.danger),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
        actions: [
          TextButton(
            onPressed: _submitting
                ? null
                : () {
                    _clearSecrets();
                    Navigator.of(context).pop(false);
                  },
            child: const Text('Cancel'),
          ),
          TextButton(
            key: const Key('mcpsOAuthClear'),
            onPressed: _submitting ? null : _clearOAuth,
            child: const Text('Clear OAuth'),
          ),
          FilledButton(
            key: const Key('mcpsOAuthSave'),
            onPressed: _submitting ? null : _save,
            child: Text(_submitting ? 'Saving…' : 'Save OAuth'),
          ),
        ],
      ),
    );
  }
}

/// Compact semantic policy selector shared by MCP server tools and
/// orchestrator-owned pseudo-server tools (such as `team.delegate`).
class ToolPolicyPicker extends StatelessWidget {
  const ToolPolicyPicker({
    super.key,
    this.dropdownKey,
    this.semanticLabel,
    required this.policy,
    required this.present,
    required this.busy,
    required this.onChanged,
  });

  final Key? dropdownKey;
  final String? semanticLabel;
  final ToolPolicy policy;
  final bool present;
  final bool busy;
  final ValueChanged<ToolPolicy?> onChanged;

  // A bounded max width so the dropdown row (item text + arrow icon) never
  // has to size itself to more than this, even at very narrow card widths.
  // `isExpanded` then lets the selected/hint text shrink to whatever's left
  // and ellipsize instead of overflowing the row.
  static const double _maxWidth = 168;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final policyColor = palette.resolveSemantic(_policyColor(policy));
    final picker = ConstrainedBox(
      constraints: const BoxConstraints(maxWidth: _maxWidth),
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 9),
        decoration: BoxDecoration(
          color: policyColor.withValues(alpha: 0.13),
          borderRadius: BorderRadius.circular(20),
        ),
        child: DropdownButtonHideUnderline(
          child: DropdownButton<ToolPolicy>(
            key: dropdownKey,
            value: !present || policy == ToolPolicy.unspecified ? null : policy,
            hint: Text(
              present ? 'Unknown policy' : 'Unavailable',
              overflow: TextOverflow.ellipsis,
              style: TextStyle(color: palette.warning, fontSize: 11.5),
            ),
            isDense: true,
            isExpanded: true,
            onChanged: present && !busy ? onChanged : null,
            items: const [
              DropdownMenuItem(
                value: ToolPolicy.safe,
                child: Text('Runs freely', overflow: TextOverflow.ellipsis),
              ),
              DropdownMenuItem(
                value: ToolPolicy.approvalRequired,
                child: Text('Asks first', overflow: TextOverflow.ellipsis),
              ),
              DropdownMenuItem(
                value: ToolPolicy.disabled,
                child: Text('Disabled', overflow: TextOverflow.ellipsis),
              ),
            ],
          ),
        ),
      ),
    );
    if (semanticLabel == null) return picker;
    return Semantics(label: semanticLabel, child: picker);
  }
}

class _ServerBadge extends StatelessWidget {
  const _ServerBadge({super.key, required this.label, this.tone, this.tooltip});

  final String label;
  final Color? tone;
  final String? tooltip;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final color = tone == null
        ? palette.textMuted
        : palette.resolveSemantic(tone!);
    final badge = Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(20),
      ),
      child: Text(
        label,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(fontSize: 11, color: color),
      ),
    );
    if (tooltip == null || tooltip!.isEmpty) return badge;
    return Tooltip(message: tooltip!, child: badge);
  }
}

Color _policyColor(ToolPolicy policy) => switch (policy) {
  ToolPolicy.safe => AppColors.success,
  ToolPolicy.approvalRequired => AppColors.warning,
  ToolPolicy.disabled => AppColors.danger,
  ToolPolicy.unspecified => AppColors.warning,
};

String _tierLabel(McpServerTier tier) => switch (tier) {
  McpServerTier.bundled => 'Bundled',
  McpServerTier.localContainer => 'Local third-party',
  McpServerTier.remoteUrl => 'Remote · enable + per-run egress',
  McpServerTier.unspecified => 'Unknown tier',
};

String _livenessLabel(McpServer server) {
  if (!server.enabled) return 'Disabled';
  return switch (server.liveness) {
    McpServerLiveness.up => 'Up',
    McpServerLiveness.down => 'Down',
    McpServerLiveness.unknown => 'Not checked',
    McpServerLiveness.unspecified => 'Unknown status',
  };
}

/// Selectable filter or window pill shared across workspace pages, with
/// button/selected semantics for assistive technologies.
class WorkspaceChoicePill extends StatelessWidget {
  const WorkspaceChoicePill({
    super.key,
    required this.label,
    required this.selected,
    required this.palette,
    required this.onTap,
    this.monospace = false,
    this.padding = const EdgeInsets.symmetric(horizontal: 11, vertical: 6),
    this.fontSize = 12.5,
  });

  final String label;
  final bool selected;
  final AppPalette palette;
  final VoidCallback? onTap;
  final bool monospace;
  final EdgeInsetsGeometry padding;
  final double fontSize;

  @override
  Widget build(BuildContext context) {
    final enabled = onTap != null;
    final textStyle = monospace
        ? TextStyle(
            fontFamily: 'Menlo',
            fontFamilyFallback: const ['monospace'],
            fontSize: fontSize,
          )
        : TextStyle(fontSize: fontSize);
    final labelColor = !enabled
        ? palette.textMuted.withValues(alpha: 0.5)
        : (selected ? palette.text : palette.textMuted);
    return Semantics(
      button: true,
      enabled: enabled ? null : false,
      selected: selected,
      child: Material(
        color: selected
            ? palette.brand.withValues(alpha: palette.isDark ? 0.16 : 0.11)
            : palette.raised,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(8),
          side: BorderSide(
            color: selected
                ? palette.brand.withValues(alpha: enabled ? 0.45 : 0.22)
                : palette.border,
          ),
        ),
        child: InkWell(
          onTap: onTap,
          borderRadius: BorderRadius.circular(8),
          child: Padding(
            padding: padding,
            child: Text(
              label,
              style: textStyle.copyWith(
                fontWeight: selected ? FontWeight.w600 : FontWeight.w400,
                color: labelColor,
                fontFeatures: const [FontFeature.tabularFigures()],
              ),
            ),
          ),
        ),
      ),
    );
  }
}

String _oauthLabel(McpOAuthConfigSummary oauth) => switch (oauth.grantType) {
  McpOAuthGrantType.clientCredentials => 'OAuth · client credentials',
  McpOAuthGrantType.refreshToken => 'OAuth · refresh token',
  McpOAuthGrantType.unspecified => 'OAuth',
};

String? _oauthTooltip(McpOAuthConfigSummary oauth) {
  final parts = <String>[
    if (oauth.clientId.isNotEmpty) 'Client ID: ${oauth.clientId}',
    if (oauth.tokenUrl.isNotEmpty) 'Token URL: ${oauth.tokenUrl}',
    if (oauth.scopes.isNotEmpty) 'Scopes: ${oauth.scopes.join(', ')}',
    if (oauth.resource.isNotEmpty) 'Resource: ${oauth.resource}',
  ];
  return parts.isEmpty ? null : parts.join('\n');
}

String _customHeadersLabel(List<String> names) {
  if (names.length == 1) {
    return 'Custom header · ${names.single}';
  }
  if (names.length <= 2) {
    return '${names.length} custom headers · ${names.join(', ')}';
  }
  return '${names.length} custom headers · '
      '${names.take(2).join(', ')}, +${names.length - 2}';
}

/// Shared by every destination page, including ones in sibling files.
class WorkspaceLoading extends StatelessWidget {
  const WorkspaceLoading({super.key});

  @override
  Widget build(BuildContext context) => const Padding(
    padding: EdgeInsets.symmetric(vertical: 40),
    child: Center(
      child: SizedBox.square(
        dimension: 22,
        child: CircularProgressIndicator(strokeWidth: 2),
      ),
    ),
  );
}

class _PageError extends StatelessWidget {
  const _PageError({required this.message, required this.onRetry});

  final String message;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) => WorkspaceNotice(
    icon: Icons.error_outline,
    title: 'Could not reach the backend',
    body: message,
    onRetry: onRetry,
    tone: AppColors.danger,
  );
}

class WorkspaceNotice extends StatelessWidget {
  const WorkspaceNotice({
    super.key,
    required this.icon,
    required this.title,
    required this.body,
    this.onRetry,
    this.tone,
    this.compact = false,
  });

  final IconData icon;
  final String title;
  final String body;
  final VoidCallback? onRetry;
  final Color? tone;
  // A tighter, lower-emphasis rendering — smaller padding and spacing —
  // for a notice that reports ambient/systemic status (e.g. the MCP
  // registry's own over-budget notice) rather than one specific failure
  // an operator needs to visually stop on.
  final bool compact;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final resolved = tone == null ? null : palette.resolveSemantic(tone!);
    final color = resolved ?? palette.textMuted;
    final fill = resolved == null
        ? palette.raised
        : Color.alphaBlend(
            resolved.withValues(alpha: palette.isDark ? 0.06 : 0.05),
            palette.raised,
          );
    final borderColor = resolved == null
        ? palette.border
        : resolved.withValues(alpha: palette.isDark ? 0.32 : 0.28);
    return Container(
      padding: EdgeInsets.all(compact ? 12 : 18),
      decoration: BoxDecoration(
        color: fill,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: borderColor),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(icon, size: compact ? 15 : 17, color: color),
              const SizedBox(width: 9),
              Expanded(
                child: Text(
                  title,
                  style: TextStyle(
                    fontSize: 13,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
            ],
          ),
          SizedBox(height: compact ? 6 : 11),
          Text(
            body,
            style: TextStyle(
              fontSize: 13.5,
              height: 1.6,
              color: palette.textMuted,
            ),
          ),
          if (onRetry != null) ...[
            const SizedBox(height: 14),
            Align(
              alignment: Alignment.centerLeft,
              child: TextButton.icon(
                onPressed: onRetry,
                icon: const Icon(Icons.refresh, size: 16),
                label: const Text('Try again'),
              ),
            ),
          ],
        ],
      ),
    );
  }
}
