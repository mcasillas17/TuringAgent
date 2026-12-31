import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/integration.dart';
import '../../networking/api_client.dart';
import 'workspace_pages.dart';

/// User-owned OAuth 2.0/2.1 client registrations and PKCE authorization flow
/// (INT-002), embedded on [IntegrationsPage].
///
/// Loads independently so failures here never disturb account management.
/// Test fakes or older backends returning `oauth_clients_unsupported` /
/// `unimplemented` keep this section hidden.
class OAuthClientsSection extends StatefulWidget {
  const OAuthClientsSection({
    super.key,
    required this.apiClient,
    required this.onConnectionChanged,
    this.connections = const [],
  });

  final TuringApi apiClient;
  final VoidCallback onConnectionChanged;
  final List<IntegrationConnection> connections;

  @override
  State<OAuthClientsSection> createState() => _OAuthClientsSectionState();
}

class _OAuthClientsSectionState extends State<OAuthClientsSection> {
  List<OAuthClientInfo> _clients = const [];
  Object? _error;
  bool _loading = true;
  bool _unsupported = false;
  bool _busy = false;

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
      final clients = await widget.apiClient.listOAuthClients();
      if (!mounted) return;
      setState(() {
        _clients = clients;
        _loading = false;
      });
    } on TuringApiException catch (error) {
      if (!mounted) return;
      if (error.code == 'oauth_clients_unsupported' ||
          error.code == 'unimplemented') {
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

  Future<void> _openRegisterDialog() async {
    if (_busy) return;
    final created = await showDialog<bool>(
      context: context,
      builder: (_) => _RegisterOAuthClientDialog(apiClient: widget.apiClient),
    );
    if (created == true && mounted) {
      await _load();
    }
  }

  Future<void> _openAuthorizeDialog(
    OAuthClientInfo client, {
    IntegrationConnection? existingConnection,
  }) async {
    if (_busy) return;
    final authorized = await showDialog<bool>(
      context: context,
      builder: (_) => _OAuthAuthorizeDialog(
        apiClient: widget.apiClient,
        registration: client,
        existingConnection: existingConnection,
      ),
    );
    if (authorized == true && mounted) {
      widget.onConnectionChanged();
      await _load();
    }
  }

  Future<void> _revoke(OAuthClientInfo client) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Revoke OAuth client "${client.displayName}"?'),
        content: Text(
          'This destroys any stored client secret and cancels pending '
          'authorization sessions.\n\n${client.providerRevokeLimit}',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: const Text('Cancel'),
          ),
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: const Text('Revoke'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    setState(() => _busy = true);
    try {
      await widget.apiClient.revokeOAuthClient(
        registrationId: client.registrationId,
      );
      if (!mounted) return;
      await _load();
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not revoke OAuth client: $error')),
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _delete(OAuthClientInfo client) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text('Remove OAuth client "${client.displayName}"?'),
        content: Text(
          'Deletes the saved OAuth client registration and any sealed secret '
          'from this machine.\n\n${client.providerRevokeLimit}',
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
    setState(() => _busy = true);
    try {
      await widget.apiClient.deleteOAuthClient(
        registrationId: client.registrationId,
      );
      if (!mounted) return;
      await _load();
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not remove OAuth client: $error')),
      );
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) return const SizedBox.shrink();
    final palette = AppColors.of(context);
    return Column(
      crossAxisAlignment: CrossAxisAlignment.stretch,
      children: [
        const SizedBox(height: 26),
        Text(
          'User-owned OAuth clients',
          style: TextStyle(
            fontSize: 16,
            fontWeight: FontWeight.w600,
            color: palette.text,
          ),
        ),
        const SizedBox(height: 6),
        Text(
          'Register your own OAuth 2.0/2.1 client credentials with PKCE (S256) '
          'and a loopback or native redirect URI. Turing never operates a '
          'shared multi-tenant credential broker.',
          style: TextStyle(
            fontSize: 12.5,
            height: 1.45,
            color: palette.textMuted,
          ),
        ),
        const SizedBox(height: 12),
        if (_loading)
          const WorkspaceLoading()
        else if (_error != null)
          WorkspaceNotice(
            icon: Icons.error_outline,
            title: 'OAuth client registrations unavailable',
            body: '$_error',
            onRetry: _load,
            tone: AppColors.warning,
          )
        else ...[
          Align(
            alignment: Alignment.centerLeft,
            child: FilledButton.icon(
              key: const Key('registerOAuthClientButton'),
              onPressed: _busy ? null : _openRegisterDialog,
              icon: const Icon(Icons.vpn_key_outlined, size: 18),
              label: const Text('Register OAuth client'),
            ),
          ),
          const SizedBox(height: 12),
          if (_clients.isEmpty)
            WorkspaceNotice(
              icon: Icons.lock_outline,
              title: 'No OAuth clients registered',
              body:
                  'Register your own Google, Notion, or CalDAV OAuth client '
                  'before starting PKCE authorization.',
            )
          else
            for (final client in _clients)
              Padding(
                padding: const EdgeInsets.only(bottom: 10),
                child: Container(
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
                          Icon(
                            Icons.vpn_key_outlined,
                            size: 18,
                            color: palette.brand,
                          ),
                          const SizedBox(width: 8),
                          Expanded(
                            child: Text(
                              client.displayName,
                              style: TextStyle(
                                fontSize: 14.5,
                                fontWeight: FontWeight.w600,
                                color: palette.text,
                              ),
                            ),
                          ),
                          Container(
                            padding: const EdgeInsets.symmetric(
                              horizontal: 9,
                              vertical: 4,
                            ),
                            decoration: BoxDecoration(
                              color:
                                  (client.isActive
                                          ? palette.brand
                                          : palette.textMuted)
                                      .withValues(alpha: 0.13),
                              borderRadius: BorderRadius.circular(20),
                            ),
                            child: Text(
                              client.isActive ? 'Active' : 'Revoked',
                              style: TextStyle(
                                fontSize: 11.5,
                                fontWeight: FontWeight.w600,
                                color: client.isActive
                                    ? palette.brand
                                    : palette.textMuted,
                              ),
                            ),
                          ),
                        ],
                      ),
                      const SizedBox(height: 8),
                      Text(
                        'Client ID: ${client.clientId}',
                        style: TextStyle(
                          fontSize: 12.5,
                          fontFamily: 'monospace',
                          color: palette.text,
                        ),
                      ),
                      const SizedBox(height: 2),
                      Text(
                        'Redirect URI: ${client.redirectUri}',
                        style: TextStyle(
                          fontSize: 12.5,
                          color: palette.textMuted,
                        ),
                      ),
                      if (client.scopes.isNotEmpty) ...[
                        const SizedBox(height: 2),
                        Text(
                          'Scopes: ${client.scopes.join(', ')}',
                          style: TextStyle(
                            fontSize: 12.5,
                            color: palette.textMuted,
                          ),
                        ),
                      ],
                      if (client.hasClientSecret) ...[
                        const SizedBox(height: 2),
                        Text(
                          'Client secret: ${client.credentialUnreadable ? 'Unreadable key' : client.clientSecretHint}',
                          style: TextStyle(
                            fontSize: 12.5,
                            color: palette.textMuted,
                          ),
                        ),
                      ],
                      const SizedBox(height: 8),
                      Wrap(
                        spacing: 6,
                        children: [
                          if (client.isActive)
                            TextButton.icon(
                              onPressed: _busy
                                  ? null
                                  : () => _openAuthorizeDialog(client),
                              icon: const Icon(Icons.login, size: 16),
                              label: const Text('Authorize with PKCE'),
                            ),
                          if (client.isActive)
                            for (final existing in widget.connections.where(
                              (c) =>
                                  c.isConnected &&
                                  c.oauthRegistrationId ==
                                      client.registrationId,
                            ))
                              TextButton.icon(
                                onPressed: _busy
                                    ? null
                                    : () => _openAuthorizeDialog(
                                        client,
                                        existingConnection: existing,
                                      ),
                                icon: const Icon(Icons.refresh, size: 16),
                                label: Text(
                                  'Re-authorize ${existing.displayName}',
                                ),
                              ),
                          if (client.isActive)
                            TextButton.icon(
                              onPressed: _busy ? null : () => _revoke(client),
                              icon: const Icon(Icons.link_off, size: 16),
                              label: const Text('Revoke'),
                            ),
                          TextButton.icon(
                            onPressed: _busy ? null : () => _delete(client),
                            icon: const Icon(Icons.delete_outline, size: 16),
                            label: const Text('Remove'),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
              ),
        ],
      ],
    );
  }
}

class _RegisterOAuthClientDialog extends StatefulWidget {
  const _RegisterOAuthClientDialog({required this.apiClient});

  final TuringApi apiClient;

  @override
  State<_RegisterOAuthClientDialog> createState() =>
      _RegisterOAuthClientDialogState();
}

class _RegisterOAuthClientDialogState
    extends State<_RegisterOAuthClientDialog> {
  IntegrationProviderKind _provider = IntegrationProviderKind.googleWorkspace;
  final TextEditingController _name = TextEditingController();
  final TextEditingController _clientId = TextEditingController();
  final TextEditingController _clientSecret = TextEditingController();
  final TextEditingController _redirectUri = TextEditingController(
    text: 'http://127.0.0.1:41234/oauth/callback',
  );
  final TextEditingController _scopes = TextEditingController(
    text: 'https://www.googleapis.com/auth/gmail.readonly',
  );
  final TextEditingController _authUrl = TextEditingController();
  final TextEditingController _tokenUrl = TextEditingController();
  bool _saving = false;
  String? _error;

  @override
  void dispose() {
    _name.dispose();
    _clientId.dispose();
    _clientSecret.dispose();
    _redirectUri.dispose();
    _scopes.dispose();
    _authUrl.dispose();
    _tokenUrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_saving) return;
    final name = _name.text.trim();
    final clientId = _clientId.text.trim();
    final redirectUri = _redirectUri.text.trim();
    final scopes = _scopes.text
        .split(RegExp(r'[\s,]+'))
        .map((s) => s.trim())
        .where((s) => s.isNotEmpty)
        .toList();
    if (name.isEmpty || clientId.isEmpty || redirectUri.isEmpty) {
      setState(
        () => _error = 'Name, Client ID, and Redirect URI are required.',
      );
      return;
    }
    if (scopes.isEmpty) {
      setState(() => _error = 'Enter at least one OAuth scope.');
      return;
    }
    setState(() {
      _saving = true;
      _error = null;
    });
    try {
      await widget.apiClient.registerOAuthClient(
        provider: _provider,
        displayName: name,
        clientId: clientId,
        clientSecret: _clientSecret.text.trim(),
        redirectUri: redirectUri,
        scopes: scopes,
        authUrl: _authUrl.text.trim(),
        tokenUrl: _tokenUrl.text.trim(),
      );
      if (!mounted) return;
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _saving = false;
        _error = '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return AlertDialog(
      title: const Text('Register user-owned OAuth client'),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 480),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Wrap(
                spacing: 8,
                runSpacing: 4,
                children: [
                  for (final entry in const [
                    (IntegrationProviderKind.googleWorkspace, 'Google (Gmail)'),
                    (IntegrationProviderKind.notion, 'Notion'),
                    (IntegrationProviderKind.caldav, 'CalDAV'),
                  ])
                    ChoiceChip(
                      label: Text(entry.$2),
                      selected: _provider == entry.$1,
                      onSelected: (_) => setState(() {
                        _provider = entry.$1;
                        if (entry.$1 == IntegrationProviderKind.notion) {
                          _scopes.text = 'read_content';
                        } else if (entry.$1 == IntegrationProviderKind.caldav) {
                          _scopes.text = 'calendar';
                        } else {
                          _scopes.text =
                              'https://www.googleapis.com/auth/gmail.readonly';
                        }
                      }),
                    ),
                ],
              ),
              const SizedBox(height: 12),
              TextField(
                controller: _name,
                decoration: const InputDecoration(
                  labelText: 'Registration name',
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: _clientId,
                decoration: const InputDecoration(labelText: 'OAuth client ID'),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: _clientSecret,
                obscureText: true,
                decoration: const InputDecoration(
                  labelText: 'OAuth client secret (optional for PKCE public)',
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: _redirectUri,
                decoration: const InputDecoration(
                  labelText: 'Loopback or native redirect URI',
                  helperText:
                      'Must be http://127.0.0.1[:port]/..., http://localhost[:port]/..., or a custom native scheme.',
                  helperMaxLines: 2,
                ),
              ),
              const SizedBox(height: 10),
              TextField(
                controller: _scopes,
                decoration: const InputDecoration(
                  labelText: 'Scopes (space or comma separated)',
                ),
              ),
              if (_provider == IntegrationProviderKind.caldav) ...[
                const SizedBox(height: 10),
                TextField(
                  controller: _authUrl,
                  decoration: const InputDecoration(
                    labelText: 'Authorization URL (HTTPS)',
                  ),
                ),
                const SizedBox(height: 10),
                TextField(
                  controller: _tokenUrl,
                  decoration: const InputDecoration(
                    labelText: 'Token URL (HTTPS)',
                  ),
                ),
              ],
              if (_error != null) ...[
                const SizedBox(height: 12),
                Text(
                  _error!,
                  style: TextStyle(fontSize: 13, color: palette.danger),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: _saving ? null : () => Navigator.of(context).pop(false),
          child: const Text('Cancel'),
        ),
        FilledButton(
          onPressed: _saving ? null : _submit,
          child: const Text('Register client'),
        ),
      ],
    );
  }
}

class _OAuthAuthorizeDialog extends StatefulWidget {
  const _OAuthAuthorizeDialog({
    required this.apiClient,
    required this.registration,
    this.existingConnection,
  });

  final TuringApi apiClient;
  final OAuthClientInfo registration;
  final IntegrationConnection? existingConnection;

  @override
  State<_OAuthAuthorizeDialog> createState() => _OAuthAuthorizeDialogState();
}

class _OAuthAuthorizeDialogState extends State<_OAuthAuthorizeDialog> {
  late final TextEditingController _displayName = TextEditingController(
    text: widget.existingConnection?.displayName ?? '',
  );
  late final TextEditingController _accountLabel = TextEditingController(
    text: widget.existingConnection?.accountLabel ?? '',
  );
  late final TextEditingController _endpoint = TextEditingController(
    text: widget.existingConnection?.endpoint ?? '',
  );
  late final TextEditingController _scopes = TextEditingController(
    text: widget.registration.scopes.join(' '),
  );
  final TextEditingController _redirectCallback = TextEditingController();
  bool _consented = false;
  bool _busy = false;
  OAuthAuthorizationStart? _started;
  String? _error;

  bool get _needsCaldavEndpoint =>
      widget.registration.provider == IntegrationProviderKind.caldav &&
      widget.existingConnection == null;

  @override
  void dispose() {
    _displayName.dispose();
    _accountLabel.dispose();
    _endpoint.dispose();
    _scopes.dispose();
    _redirectCallback.dispose();
    super.dispose();
  }

  Future<void> _begin() async {
    if (_busy) return;
    if (widget.existingConnection == null && _displayName.text.trim().isEmpty) {
      setState(() => _error = 'Enter a connection name first.');
      return;
    }
    if (_needsCaldavEndpoint && _endpoint.text.trim().isEmpty) {
      setState(() => _error = 'Enter the CalDAV HTTPS server URL or host.');
      return;
    }
    final requestedScopes = _scopes.text
        .split(RegExp(r'[\s,]+'))
        .map((s) => s.trim())
        .where((s) => s.isNotEmpty)
        .toList();
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      final started = await widget.apiClient.beginOAuthAuthorization(
        registrationId: widget.registration.registrationId,
        connectionId: widget.existingConnection?.connectionId ?? '',
        displayName: _displayName.text.trim(),
        accountLabel: _accountLabel.text.trim(),
        endpoint: _endpoint.text.trim(),
        requestedScopes: requestedScopes,
        consentAcknowledged: _consented,
      );
      if (!mounted) return;
      setState(() {
        _started = started;
        _busy = false;
      });
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _error = '$error';
      });
    }
  }

  Future<void> _complete() async {
    final started = _started;
    if (_busy || started == null) return;
    final rawCallback = _redirectCallback.text.trim();
    if (rawCallback.isEmpty) {
      setState(
        () => _error =
            'Paste the full redirect callback URL containing code and state.',
      );
      return;
    }
    final parsed = Uri.tryParse(rawCallback);
    final code = parsed?.queryParameters['code']?.trim() ?? '';
    final returnedState = parsed?.queryParameters['state']?.trim() ?? '';
    if (code.isEmpty || returnedState.isEmpty) {
      setState(
        () => _error =
            'Redirect callback URL must include both code and state query parameters.',
      );
      return;
    }
    setState(() {
      _busy = true;
      _error = null;
    });
    try {
      await widget.apiClient.completeOAuthAuthorization(
        authSessionId: started.authSessionId,
        code: code,
        state: returnedState,
        nonce: started.nonce,
      );
      if (!mounted) return;
      Navigator.of(context).pop(true);
    } catch (error) {
      if (!mounted) return;
      setState(() {
        _busy = false;
        _error = '$error';
      });
    }
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final started = _started;
    return AlertDialog(
      title: Text(
        widget.existingConnection == null
            ? 'Authorize via "${widget.registration.displayName}"'
            : 'Re-authorize "${widget.existingConnection!.displayName}"',
      ),
      content: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 480),
        child: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              if (started == null) ...[
                if (widget.existingConnection == null) ...[
                  TextField(
                    controller: _displayName,
                    decoration: const InputDecoration(
                      labelText: 'Connection name',
                    ),
                  ),
                  const SizedBox(height: 10),
                  TextField(
                    controller: _accountLabel,
                    decoration: const InputDecoration(
                      labelText: 'Account email or workspace',
                    ),
                  ),
                ],
                if (_needsCaldavEndpoint) ...[
                  const SizedBox(height: 10),
                  TextField(
                    controller: _endpoint,
                    decoration: const InputDecoration(
                      labelText: 'CalDAV HTTPS server URL or host',
                    ),
                  ),
                ],
                const SizedBox(height: 10),
                TextField(
                  controller: _scopes,
                  decoration: const InputDecoration(
                    labelText: 'Requested OAuth scopes',
                  ),
                ),
                const SizedBox(height: 6),
                CheckboxListTile(
                  value: _consented,
                  onChanged: _busy
                      ? null
                      : (v) => setState(() => _consented = v ?? false),
                  controlAffinity: ListTileControlAffinity.leading,
                  contentPadding: EdgeInsets.zero,
                  title: Text(
                    'I consent to these scopes and understand widening them '
                    'later requires fresh authorization.',
                    style: TextStyle(fontSize: 12.5, color: palette.text),
                  ),
                ),
              ] else ...[
                if (started.requiresReconsent) ...[
                  Text(
                    'Scope widening detected: completing this flow records fresh '
                    'consent to the widened scope snapshot.',
                    style: TextStyle(fontSize: 12.5, color: palette.warning),
                  ),
                  const SizedBox(height: 8),
                ],
                Text(
                  'Open this PKCE (S256) authorization URL in your browser, '
                  'approve access, and paste the full redirect URL returned '
                  'to your loopback/native callback (so both code and state '
                  'are verified):',
                  style: TextStyle(fontSize: 12.5, color: palette.textMuted),
                ),
                const SizedBox(height: 8),
                SelectableText(
                  started.authorizationUrl,
                  style: TextStyle(
                    fontSize: 12,
                    fontFamily: 'monospace',
                    color: palette.text,
                  ),
                ),
                const SizedBox(height: 12),
                TextField(
                  controller: _redirectCallback,
                  obscureText: true,
                  decoration: const InputDecoration(
                    labelText: 'Full redirect callback URL (with code & state)',
                  ),
                ),
              ],
              if (_error != null) ...[
                const SizedBox(height: 10),
                Text(
                  _error!,
                  style: TextStyle(fontSize: 13, color: palette.danger),
                ),
              ],
            ],
          ),
        ),
      ),
      actions: [
        TextButton(
          onPressed: _busy ? null : () => Navigator.of(context).pop(false),
          child: const Text('Cancel'),
        ),
        if (started == null)
          FilledButton(
            onPressed: (_busy || !_consented) ? null : _begin,
            child: const Text('Generate PKCE URL'),
          )
        else
          FilledButton(
            onPressed: _busy ? null : _complete,
            child: const Text('Complete authorization'),
          ),
      ],
    );
  }
}
