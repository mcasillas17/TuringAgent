import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/a2a_peer.dart';
import '../../networking/api_client.dart';
import 'workspace_pages.dart';

final RegExp _a2aPeerNamePattern = RegExp(r'^[a-z][a-z0-9_-]{1,31}$');

/// Outbound Agent2Agent (A2A) v1.0 peers managed on the Agents page.
///
/// Loads independently so a failure or mutation here never disturbs local
/// agents, external agents, or Turing's team. Older backends or test fakes
/// that do not implement A2A return `a2a_unsupported`/`unimplemented` and
/// leave this section hidden.
class A2aPeersSection extends StatefulWidget {
  const A2aPeersSection({super.key, required this.apiClient});

  final TuringApi apiClient;

  @override
  State<A2aPeersSection> createState() => _A2aPeersSectionState();
}

class _A2aPeersSectionState extends State<A2aPeersSection> {
  A2aPeersCatalog? _catalog;
  Object? _error;
  bool _loading = true;
  bool _unsupported = false;
  bool _changing = false;

  bool get _locked => _loading || _changing;

  @override
  void initState() {
    super.initState();
    _load();
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
      _unsupported = false;
    });
    try {
      final catalog = await widget.apiClient.listA2aPeers();
      if (!mounted) return;
      setState(() {
        _catalog = catalog;
        _loading = false;
      });
    } on TuringApiException catch (error) {
      if (!mounted) return;
      if (error.code == 'a2a_unsupported' || error.code == 'unimplemented') {
        setState(() {
          _unsupported = true;
          _loading = false;
        });
        return;
      }
      setState(() {
        _error = error;
        _loading = false;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _error = error;
        _loading = false;
      });
    }
  }

  void _replace(A2aPeer updated) {
    final catalog = _catalog;
    if (catalog == null) return;
    final replaced = [
      for (final peer in catalog.peers)
        peer.peerId == updated.peerId ? updated : peer,
    ];
    setState(() {
      _catalog = A2aPeersCatalog(
        peers: replaced,
        credentialStorageConfigured: catalog.credentialStorageConfigured,
        storageUnconfiguredReason: catalog.storageUnconfiguredReason,
      );
    });
  }

  Future<void> _openRegister() async {
    if (_locked) return;
    final catalog = _catalog;
    final created = await showDialog<A2aPeer>(
      context: context,
      barrierDismissible: false,
      builder: (_) => A2aPeerRegistrationDialog(
        apiClient: widget.apiClient,
        credentialStorageConfigured:
            catalog?.credentialStorageConfigured ?? false,
        storageUnconfiguredReason: catalog?.storageUnconfiguredReason ?? '',
      ),
    );
    if (created != null && mounted) {
      await _load();
    }
  }

  Future<void> _toggleEnabled(A2aPeer peer, bool enabled) async {
    await _runPeerMutation(
      peer,
      () => widget.apiClient.setA2aPeerEnabled(
        peerId: peer.peerId,
        enabled: enabled,
      ),
      'Could not update ${peer.label}',
    );
  }

  Future<void> _refreshCard(A2aPeer peer) async {
    await _runPeerMutation(
      peer,
      () => widget.apiClient.refreshA2aPeerCard(peerId: peer.peerId),
      'Could not refresh ${peer.label}',
    );
  }

  Future<void> _rotateCredential(A2aPeer peer) async {
    if (_locked) return;
    final catalog = _catalog;
    final updated = await showDialog<A2aPeer>(
      context: context,
      barrierDismissible: false,
      builder: (_) => A2aPeerCredentialDialog(
        apiClient: widget.apiClient,
        peer: peer,
        credentialStorageConfigured:
            catalog?.credentialStorageConfigured ?? false,
        storageUnconfiguredReason: catalog?.storageUnconfiguredReason ?? '',
      ),
    );
    if (updated != null && mounted) {
      _replace(updated);
    }
  }

  Future<void> _confirmAndDelete(A2aPeer peer) async {
    if (_locked) return;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Remove "${peer.label}"?'),
        content: const Text(
          'This deletes the registered A2A peer, its cached Agent Card, and '
          'any sealed credential stored for it. Audit records remain.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Remove'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    setState(() => _changing = true);
    try {
      await widget.apiClient.deleteA2aPeer(peerId: peer.peerId);
      if (!mounted) return;
      await _load();
    } catch (error) {
      if (!mounted) return;
      final detail = error is TuringApiException ? error.message : '$error';
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not remove ${peer.label}: $detail')),
      );
      await _load();
    } finally {
      if (mounted) setState(() => _changing = false);
    }
  }

  Future<void> _runPeerMutation(
    A2aPeer peer,
    Future<A2aPeer> Function() action,
    String failurePrefix,
  ) async {
    if (_locked) return;
    setState(() => _changing = true);
    try {
      final updated = await action();
      if (!mounted) return;
      _replace(updated);
    } catch (error) {
      if (!mounted) return;
      final detail = error is TuringApiException ? error.message : '$error';
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text('$failurePrefix: $detail')));
      await _load();
    } finally {
      if (mounted) setState(() => _changing = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: [
          Row(
            children: [
              Expanded(
                child: Text(
                  'A2A peers',
                  style: TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w700,
                    color: palette.text,
                  ),
                ),
              ),
              IconButton(
                icon: const Icon(Icons.refresh, size: 18),
                tooltip: 'Refresh A2A peers',
                color: palette.textMuted,
                visualDensity: VisualDensity.compact,
                onPressed: _locked ? null : _load,
              ),
            ],
          ),
          const SizedBox(height: 4),
          Text(
            'Outbound Agent2Agent v1.0 peers. Agent Cards and responses are '
            'treated as untrusted data; peers never inherit Turing\'s memory, '
            'tools, approvals, or session consent, and every run asks for '
            'consent before data leaves this machine.',
            style: TextStyle(
              fontSize: 13,
              height: 1.55,
              color: palette.textMuted,
            ),
          ),
          const SizedBox(height: 12),
          ..._body(palette),
        ],
      ),
    );
  }

  List<Widget> _body(AppPalette palette) {
    final catalog = _catalog;
    if (_loading && catalog == null) {
      return const [WorkspaceLoading()];
    }
    final error = _error;
    if (error != null) {
      return [
        WorkspaceNotice(
          icon: Icons.error_outline,
          title: 'Could not load A2A peers',
          body: error is TuringApiException ? error.message : '$error',
          onRetry: _load,
          tone: AppColors.danger,
        ),
      ];
    }
    if (catalog == null) return const [];
    return [
      if (!catalog.credentialStorageConfigured) ...[
        WorkspaceNotice(
          icon: Icons.key_off_outlined,
          title: 'Credential storage is not configured',
          body: catalog.storageUnconfiguredReason.isEmpty
              ? 'The backend has no key to seal credentials. You can still '
                    'register peers with no authentication, or configure '
                    'credential storage to use Bearer tokens or API keys.'
              : catalog.storageUnconfiguredReason,
          tone: AppColors.warning,
        ),
        const SizedBox(height: 12),
      ],
      Align(
        alignment: Alignment.centerLeft,
        child: FilledButton.icon(
          onPressed: _locked ? null : _openRegister,
          icon: const Icon(Icons.add, size: 18),
          label: const Text('Add A2A peer'),
        ),
      ),
      const SizedBox(height: 12),
      if (catalog.peers.isEmpty)
        const WorkspaceNotice(
          icon: Icons.hub_outlined,
          title: 'No A2A peers registered',
          body:
              'Add an outbound Agent2Agent v1.0 peer over HTTPS to expose it '
              'as an a2a.<name> tool. Registered peers stay off until you '
              'enable them.',
        )
      else
        for (final peer in catalog.peers)
          Padding(
            padding: const EdgeInsets.only(bottom: 10),
            child: _A2aPeerCard(
              peer: peer,
              palette: palette,
              busy: _locked,
              onToggle: (enabled) => _toggleEnabled(peer, enabled),
              onRefreshCard: () => _refreshCard(peer),
              onRotateCredential: () => _rotateCredential(peer),
              onDelete: () => _confirmAndDelete(peer),
            ),
          ),
    ];
  }
}

class _A2aPeerCard extends StatelessWidget {
  const _A2aPeerCard({
    required this.peer,
    required this.palette,
    required this.busy,
    required this.onToggle,
    required this.onRefreshCard,
    required this.onRotateCredential,
    required this.onDelete,
  });

  final A2aPeer peer;
  final AppPalette palette;
  final bool busy;
  final ValueChanged<bool> onToggle;
  final VoidCallback onRefreshCard;
  final VoidCallback onRotateCredential;
  final VoidCallback onDelete;

  @override
  Widget build(BuildContext context) {
    final liveness = _livenessBadge(peer.liveness);
    final url = peer.interfaceUrl.isNotEmpty ? peer.interfaceUrl : peer.baseUrl;
    final endpointLine =
        peer.endpointHost.isNotEmpty && peer.endpointHost != url
        ? '${peer.endpointHost} · $url'
        : url;
    return Container(
      key: ValueKey('a2a-peer-${peer.peerId}'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(Icons.hub_outlined, size: 18, color: palette.brand),
              const SizedBox(width: 10),
              Expanded(
                child: Text(
                  peer.label,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: TextStyle(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              const SizedBox(width: 6),
              Semantics(
                label: 'Enable ${peer.label}',
                child: Switch(
                  value: peer.enabled,
                  onChanged: busy ? null : onToggle,
                ),
              ),
            ],
          ),
          const SizedBox(height: 4),
          Wrap(
            spacing: 6,
            runSpacing: 6,
            children: [
              _PeerChip(
                label: liveness.$1,
                color: liveness.$2 ?? palette.textMuted,
              ),
              _PeerChip(
                label: peer.effectiveToolName,
                color: palette.textMuted,
                monospace: true,
              ),
              if (peer.protocolVersion.isNotEmpty)
                _PeerChip(
                  label: peer.protocolVersion.startsWith('v')
                      ? 'A2A ${peer.protocolVersion}'
                      : 'A2A v${peer.protocolVersion}',
                  color: palette.textMuted,
                ),
            ],
          ),
          if (endpointLine.isNotEmpty) ...[
            const SizedBox(height: 8),
            Text(
              endpointLine,
              style: TextStyle(
                fontSize: 12.5,
                height: 1.5,
                color: palette.textMuted,
              ),
            ),
          ],
          if (peer.description.isNotEmpty) ...[
            const SizedBox(height: 4),
            Text(
              peer.description,
              style: TextStyle(
                fontSize: 12.5,
                height: 1.5,
                color: palette.text,
              ),
            ),
          ],
          if (peer.skills.isNotEmpty) ...[
            const SizedBox(height: 8),
            Wrap(
              spacing: 6,
              runSpacing: 4,
              children: [
                for (final skill in peer.skills)
                  Tooltip(
                    message: skill.description.isEmpty
                        ? skill.label
                        : skill.description,
                    child: _PeerChip(label: skill.label, color: palette.brand),
                  ),
              ],
            ),
          ],
          const SizedBox(height: 8),
          Text(
            _authText(peer),
            style: TextStyle(
              fontSize: 12.5,
              height: 1.5,
              color: palette.textMuted,
            ),
          ),
          if (peer.credentialUnreadable) ...[
            const SizedBox(height: 6),
            Text(
              'Stored credential cannot be read with the backend\'s current '
              'key. Rotate the credential or remove this peer.',
              style: TextStyle(
                fontSize: 12.5,
                height: 1.5,
                color: palette.danger,
              ),
            ),
          ],
          if (peer.statusMessage.isNotEmpty) ...[
            const SizedBox(height: 6),
            Text(
              peer.statusMessage,
              style: TextStyle(
                fontSize: 12.5,
                height: 1.5,
                color: peer.liveness == A2aPeerLiveness.down
                    ? palette.danger
                    : palette.textMuted,
              ),
            ),
          ],
          const SizedBox(height: 6),
          Wrap(
            spacing: 4,
            runSpacing: 4,
            children: [
              TextButton.icon(
                onPressed: busy ? null : onRefreshCard,
                icon: const Icon(Icons.sync, size: 16),
                label: const Text('Refresh card'),
              ),
              TextButton.icon(
                onPressed: busy ? null : onRotateCredential,
                icon: const Icon(Icons.key_outlined, size: 16),
                label: const Text('Rotate credential'),
              ),
              TextButton.icon(
                onPressed: busy ? null : onDelete,
                icon: const Icon(Icons.delete_outline, size: 16),
                label: const Text('Remove'),
              ),
            ],
          ),
        ],
      ),
    );
  }

  static (String, Color?) _livenessBadge(A2aPeerLiveness liveness) =>
      switch (liveness) {
        A2aPeerLiveness.up => ('Up', AppColors.success),
        A2aPeerLiveness.down => ('Down', AppColors.danger),
        A2aPeerLiveness.unknown => ('Unknown', null),
      };

  static String _authText(A2aPeer peer) {
    final hint = peer.credentialUnreadable || peer.credentialHint.isEmpty
        ? ''
        : ' · ${peer.credentialHint}';
    return switch (peer.authScheme) {
      A2aAuthScheme.none => 'Auth: None',
      A2aAuthScheme.bearer => 'Auth: Bearer token$hint',
      A2aAuthScheme.apiKey =>
        'Auth: API key (${peer.authHeader.isEmpty ? 'X-API-Key' : peer.authHeader})$hint',
      A2aAuthScheme.unknown => 'Auth: Unknown$hint',
    };
  }
}

class _PeerChip extends StatelessWidget {
  const _PeerChip({
    required this.label,
    required this.color,
    this.monospace = false,
  });

  final String label;
  final Color color;
  final bool monospace;

  @override
  Widget build(BuildContext context) {
    final resolved = AppColors.of(context).resolveSemantic(color);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 9, vertical: 4),
      decoration: BoxDecoration(
        color: resolved.withValues(alpha: 0.13),
        borderRadius: BorderRadius.circular(20),
      ),
      child: Text(
        label,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
        style: TextStyle(
          fontSize: 11.5,
          fontWeight: FontWeight.w600,
          fontFamily: monospace ? 'monospace' : null,
          color: resolved,
        ),
      ),
    );
  }
}

/// Registers an outbound A2A v1.0 peer over HTTPS with explicit consent.
/// Public so widget tests can exercise it directly.
class A2aPeerRegistrationDialog extends StatefulWidget {
  const A2aPeerRegistrationDialog({
    super.key,
    required this.apiClient,
    required this.credentialStorageConfigured,
    this.storageUnconfiguredReason = '',
  });

  final TuringApi apiClient;
  final bool credentialStorageConfigured;
  final String storageUnconfiguredReason;

  @override
  State<A2aPeerRegistrationDialog> createState() =>
      _A2aPeerRegistrationDialogState();
}

class _A2aPeerRegistrationDialogState extends State<A2aPeerRegistrationDialog> {
  final TextEditingController _name = TextEditingController();
  final TextEditingController _baseUrl = TextEditingController();
  final TextEditingController _authHeader = TextEditingController();
  final TextEditingController _credential = TextEditingController();
  A2aAuthScheme _authScheme = A2aAuthScheme.none;
  bool _consented = false;
  bool _saving = false;
  String? _error;

  bool get _storageBlocksSelection =>
      _authScheme.requiresCredential && !widget.credentialStorageConfigured;

  @override
  void dispose() {
    _name.dispose();
    _baseUrl.dispose();
    _authHeader.dispose();
    _credential.clear();
    _credential.dispose();
    super.dispose();
  }

  void _selectScheme(A2aAuthScheme scheme) {
    setState(() {
      _authScheme = scheme;
      _credential.clear();
      _error = null;
    });
  }

  Future<void> _submit() async {
    if (_saving || !_consented || _storageBlocksSelection) return;
    final name = _name.text.trim().toLowerCase();
    final baseUrl = _baseUrl.text.trim();
    final authHeader = _authScheme == A2aAuthScheme.apiKey
        ? _authHeader.text.trim()
        : '';
    final credential = _authScheme.requiresCredential
        ? _credential.text.trim()
        : '';

    if (!_a2aPeerNamePattern.hasMatch(name)) {
      setState(
        () => _error =
            'Peer name must start with a letter and use 2–32 lowercase '
            'letters, digits, underscores, or hyphens.',
      );
      return;
    }
    final parsed = Uri.tryParse(baseUrl);
    if (parsed == null ||
        parsed.scheme.toLowerCase() != 'https' ||
        parsed.host.isEmpty) {
      setState(() => _error = 'Base URL must be an absolute HTTPS URL.');
      return;
    }
    if (_authScheme.requiresCredential && credential.isEmpty) {
      setState(
        () => _error = _authScheme == A2aAuthScheme.bearer
            ? 'Enter a bearer token.'
            : 'Enter an API key.',
      );
      return;
    }

    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final peer = await widget.apiClient.registerA2aPeer(
        name: name,
        baseUrl: baseUrl,
        authScheme: _authScheme,
        authHeader: authHeader,
        credential: credential,
        consentAcknowledged: _consented,
      );
      _credential.clear();
      if (!mounted) return;
      Navigator.of(context).pop(peer);
    } catch (error) {
      _credential.clear();
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = error is TuringApiException ? error.message : '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return PopScope(
      canPop: !_saving,
      child: AlertDialog(
        title: const Text('Add A2A peer'),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                TextField(
                  key: const Key('a2aRegisterName'),
                  controller: _name,
                  autofocus: true,
                  enabled: !_saving,
                  decoration: const InputDecoration(
                    labelText: 'Peer name',
                    helperText:
                        'Lowercase slug (2–32 chars); exposed as a2a.<name>',
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  key: const Key('a2aRegisterBaseUrl'),
                  controller: _baseUrl,
                  enabled: !_saving,
                  decoration: const InputDecoration(
                    labelText: 'Base URL',
                    helperText: 'Absolute HTTPS URL of the A2A v1.0 peer',
                  ),
                ),
                const SizedBox(height: 12),
                DropdownButtonFormField<A2aAuthScheme>(
                  key: const Key('a2aRegisterAuthScheme'),
                  initialValue: _authScheme,
                  isExpanded: true,
                  decoration: const InputDecoration(
                    labelText: 'Authentication',
                  ),
                  items: [
                    for (final scheme in A2aAuthScheme.selectable)
                      DropdownMenuItem(
                        value: scheme,
                        child: Text(scheme.label),
                      ),
                  ],
                  onChanged: _saving
                      ? null
                      : (value) {
                          if (value != null) _selectScheme(value);
                        },
                ),
                if (_authScheme == A2aAuthScheme.apiKey) ...[
                  const SizedBox(height: 12),
                  TextField(
                    key: const Key('a2aRegisterAuthHeader'),
                    controller: _authHeader,
                    enabled: !_saving && widget.credentialStorageConfigured,
                    decoration: const InputDecoration(
                      labelText: 'Header name (optional)',
                      helperText: 'Defaults to X-API-Key',
                    ),
                  ),
                ],
                if (_authScheme.requiresCredential) ...[
                  if (!widget.credentialStorageConfigured) ...[
                    const SizedBox(height: 12),
                    Text(
                      widget.storageUnconfiguredReason.isEmpty
                          ? 'Credential storage is not configured on the '
                                'backend. Choose None or configure credential '
                                'storage before saving a secret.'
                          : widget.storageUnconfiguredReason,
                      style: TextStyle(
                        fontSize: 12.5,
                        height: 1.5,
                        color: palette.danger,
                      ),
                    ),
                  ],
                  const SizedBox(height: 12),
                  TextField(
                    key: const Key('a2aRegisterCredential'),
                    controller: _credential,
                    obscureText: true,
                    enableSuggestions: false,
                    autocorrect: false,
                    enabled: !_saving && widget.credentialStorageConfigured,
                    decoration: InputDecoration(
                      labelText: _authScheme == A2aAuthScheme.bearer
                          ? 'Bearer token'
                          : 'API key',
                      helperText:
                          'Write-only. Sealed on the backend and never shown '
                          'again.',
                    ),
                  ),
                ],
                const SizedBox(height: 12),
                CheckboxListTile(
                  key: const Key('a2aRegisterConsent'),
                  value: _consented,
                  onChanged: _saving
                      ? null
                      : (value) => setState(() => _consented = value ?? false),
                  controlAffinity: ListTileControlAffinity.leading,
                  contentPadding: EdgeInsets.zero,
                  title: Text(
                    'I understand Turing will fetch this peer\'s Agent Card '
                    'over HTTPS and no secret is ever shown again.',
                    style: TextStyle(fontSize: 12.5, color: palette.text),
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
            onPressed: _saving ? null : () => Navigator.of(context).pop(),
            child: const Text('Cancel'),
          ),
          FilledButton(
            key: const Key('a2aRegisterSubmit'),
            onPressed: _saving || !_consented || _storageBlocksSelection
                ? null
                : _submit,
            child: Text(_saving ? 'Registering…' : 'Register'),
          ),
        ],
      ),
    );
  }
}

/// Replaces the authentication scheme and/or write-only credential for a peer.
/// Public so widget tests can exercise it directly.
class A2aPeerCredentialDialog extends StatefulWidget {
  const A2aPeerCredentialDialog({
    super.key,
    required this.apiClient,
    required this.peer,
    required this.credentialStorageConfigured,
    this.storageUnconfiguredReason = '',
  });

  final TuringApi apiClient;
  final A2aPeer peer;
  final bool credentialStorageConfigured;
  final String storageUnconfiguredReason;

  @override
  State<A2aPeerCredentialDialog> createState() =>
      _A2aPeerCredentialDialogState();
}

class _A2aPeerCredentialDialogState extends State<A2aPeerCredentialDialog> {
  late A2aAuthScheme _authScheme =
      widget.peer.authScheme == A2aAuthScheme.unknown
      ? A2aAuthScheme.none
      : widget.peer.authScheme;
  late final TextEditingController _authHeader = TextEditingController(
    text: widget.peer.authHeader,
  );
  final TextEditingController _credential = TextEditingController();
  bool _saving = false;
  String? _error;

  bool get _storageBlocksSelection =>
      _authScheme.requiresCredential && !widget.credentialStorageConfigured;

  @override
  void dispose() {
    _authHeader.dispose();
    _credential.clear();
    _credential.dispose();
    super.dispose();
  }

  void _selectScheme(A2aAuthScheme scheme) {
    setState(() {
      _authScheme = scheme;
      _credential.clear();
      _error = null;
    });
  }

  Future<void> _submit() async {
    if (_saving || _storageBlocksSelection) return;
    final authHeader = _authScheme == A2aAuthScheme.apiKey
        ? _authHeader.text.trim()
        : '';
    final credential = _authScheme.requiresCredential
        ? _credential.text.trim()
        : '';
    if (_authScheme.requiresCredential && credential.isEmpty) {
      setState(
        () => _error =
            'Enter a replacement ${_authScheme == A2aAuthScheme.bearer ? 'bearer token' : 'API key'}.',
      );
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      final updated = await widget.apiClient.rotateA2aPeerCredential(
        peerId: widget.peer.peerId,
        authScheme: _authScheme,
        authHeader: authHeader,
        credential: credential,
      );
      _credential.clear();
      if (!mounted) return;
      Navigator.of(context).pop(updated);
    } catch (error) {
      _credential.clear();
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = error is TuringApiException ? error.message : '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return PopScope(
      canPop: !_saving,
      child: AlertDialog(
        title: Text('Rotate credential for "${widget.peer.label}"'),
        content: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 460),
          child: SingleChildScrollView(
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                DropdownButtonFormField<A2aAuthScheme>(
                  key: const Key('a2aRotateAuthScheme'),
                  initialValue: _authScheme,
                  isExpanded: true,
                  decoration: const InputDecoration(
                    labelText: 'Authentication',
                  ),
                  items: [
                    for (final scheme in A2aAuthScheme.selectable)
                      DropdownMenuItem(
                        value: scheme,
                        child: Text(scheme.label),
                      ),
                  ],
                  onChanged: _saving
                      ? null
                      : (value) {
                          if (value != null) _selectScheme(value);
                        },
                ),
                if (_authScheme == A2aAuthScheme.none) ...[
                  const SizedBox(height: 10),
                  Text(
                    'Switching to None removes any credential currently '
                    'stored for this peer.',
                    style: TextStyle(
                      fontSize: 12.5,
                      height: 1.5,
                      color: palette.textMuted,
                    ),
                  ),
                ],
                if (_authScheme == A2aAuthScheme.apiKey) ...[
                  const SizedBox(height: 12),
                  TextField(
                    key: const Key('a2aRotateAuthHeader'),
                    controller: _authHeader,
                    enabled: !_saving && widget.credentialStorageConfigured,
                    decoration: const InputDecoration(
                      labelText: 'Header name (optional)',
                      helperText: 'Defaults to X-API-Key',
                    ),
                  ),
                ],
                if (_authScheme.requiresCredential) ...[
                  if (!widget.credentialStorageConfigured) ...[
                    const SizedBox(height: 12),
                    Text(
                      widget.storageUnconfiguredReason.isEmpty
                          ? 'Credential storage is not configured on the '
                                'backend. Choose None or configure credential '
                                'storage before saving a secret.'
                          : widget.storageUnconfiguredReason,
                      style: TextStyle(
                        fontSize: 12.5,
                        height: 1.5,
                        color: palette.danger,
                      ),
                    ),
                  ],
                  const SizedBox(height: 12),
                  TextField(
                    key: const Key('a2aRotateCredential'),
                    controller: _credential,
                    obscureText: true,
                    enableSuggestions: false,
                    autocorrect: false,
                    enabled: !_saving && widget.credentialStorageConfigured,
                    decoration: InputDecoration(
                      labelText: _authScheme == A2aAuthScheme.bearer
                          ? 'New bearer token'
                          : 'New API key',
                      helperText:
                          'Write-only. Replaces the stored secret and is '
                          'never shown again.',
                    ),
                  ),
                ],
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
            onPressed: _saving ? null : () => Navigator.of(context).pop(),
            child: const Text('Cancel'),
          ),
          FilledButton(
            key: const Key('a2aRotateSubmit'),
            onPressed: _saving || _storageBlocksSelection ? null : _submit,
            child: Text(_saving ? 'Saving…' : 'Save'),
          ),
        ],
      ),
    );
  }
}
