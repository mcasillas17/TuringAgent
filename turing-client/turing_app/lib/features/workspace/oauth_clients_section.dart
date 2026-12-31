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
                  'Register your own Google Workspace (Gmail, Calendar, Drive), '
                  'Microsoft 365 (Entra ID), Slack account, Notion, or CalDAV '
                  'OAuth client before starting PKCE authorization.',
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
  final TextEditingController _entraTenant = TextEditingController(
    text: 'common',
  );
  final TextEditingController _authUrl = TextEditingController();
  final TextEditingController _tokenUrl = TextEditingController();
  bool _saving = false;
  String? _error;

  static const _googleScopePresets = <(String, String)>[
    ('Gmail read', 'https://www.googleapis.com/auth/gmail.readonly'),
    ('Gmail draft', 'https://www.googleapis.com/auth/gmail.compose'),
    ('Calendar read', 'https://www.googleapis.com/auth/calendar.readonly'),
    ('Calendar write', 'https://www.googleapis.com/auth/calendar.events'),
    ('Drive read', 'https://www.googleapis.com/auth/drive.readonly'),
  ];

  static const _m365ScopePresets = <(String, String)>[
    ('Mail read', 'Mail.Read'),
    ('Mail draft', 'Mail.ReadWrite'),
    ('Calendar read', 'Calendars.Read'),
    ('OneDrive read', 'Files.Read'),
    ('Offline refresh', 'offline_access'),
  ];

  static const _slackScopePresets = <(String, String)>[
    ('Channels', 'channels:read'),
    ('Private channels', 'groups:read'),
    ('Search', 'search:read'),
    ('Threads', 'channels:history'),
    ('Post message', 'chat:write'),
  ];

  List<(String, String)> get _activeScopePresets => switch (_provider) {
    IntegrationProviderKind.googleWorkspace => _googleScopePresets,
    IntegrationProviderKind.microsoft365 => _m365ScopePresets,
    IntegrationProviderKind.slack => _slackScopePresets,
    _ => const [],
  };

  List<String> _parsedScopes() => _scopes.text
      .split(RegExp(r'[\s,]+'))
      .map((s) => s.trim())
      .where((s) => s.isNotEmpty)
      .toList();

  void _toggleScopePreset(String scope) {
    final current = _parsedScopes();
    if (current.contains(scope)) {
      current.remove(scope);
    } else {
      current.add(scope);
    }
    setState(() {
      _scopes.text = current.join(' ');
    });
  }

  @override
  void dispose() {
    _name.dispose();
    _clientId.dispose();
    _clientSecret.dispose();
    _redirectUri.dispose();
    _scopes.dispose();
    _entraTenant.dispose();
    _authUrl.dispose();
    _tokenUrl.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (_saving) return;
    final name = _name.text.trim();
    final clientId = _clientId.text.trim();
    final redirectUri = _redirectUri.text.trim();
    final scopes = _parsedScopes();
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
    var authUrl = _authUrl.text.trim();
    var tokenUrl = _tokenUrl.text.trim();
    if (_provider == IntegrationProviderKind.microsoft365) {
      final tenant = _entraTenant.text.trim().isEmpty
          ? 'common'
          : _entraTenant.text.trim();
      if (authUrl.isEmpty) {
        authUrl =
            'https://login.microsoftonline.com/$tenant/oauth2/v2.0/authorize';
      }
      if (tokenUrl.isEmpty) {
        tokenUrl =
            'https://login.microsoftonline.com/$tenant/oauth2/v2.0/token';
      }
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
        authUrl: authUrl,
        tokenUrl: tokenUrl,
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
    final selectedScopes = _parsedScopes().toSet();
    final presets = _activeScopePresets;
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
                    (
                      IntegrationProviderKind.googleWorkspace,
                      'Google Workspace',
                    ),
                    (IntegrationProviderKind.microsoft365, 'Microsoft 365'),
                    (IntegrationProviderKind.slack, 'Slack (account)'),
                    (IntegrationProviderKind.notion, 'Notion'),
                    (IntegrationProviderKind.caldav, 'CalDAV'),
                  ])
                    ChoiceChip(
                      label: Text(entry.$2),
                      selected: _provider == entry.$1,
                      onSelected: (_) => setState(() {
                        _provider = entry.$1;
                        _authUrl.clear();
                        _tokenUrl.clear();
                        if (entry.$1 == IntegrationProviderKind.notion) {
                          _scopes.text = 'read_content';
                        } else if (entry.$1 == IntegrationProviderKind.caldav) {
                          _scopes.text = 'calendar';
                        } else if (entry.$1 ==
                            IntegrationProviderKind.microsoft365) {
                          _scopes.text = 'Mail.Read Calendars.Read offline_access';
                        } else if (entry.$1 == IntegrationProviderKind.slack) {
                          _scopes.text =
                              'channels:read search:read channels:history';
                        } else {
                          _scopes.text =
                              'https://www.googleapis.com/auth/gmail.readonly';
                        }
                      }),
                    ),
                ],
              ),
              if (_provider == IntegrationProviderKind.slack) ...[
                const SizedBox(height: 8),
                Text(
                  'Slack workspace account tools are strictly separate from '
                  'the Slack DM Channel Gateway (never reuse xapp- Socket Mode '
                  'credentials here).',
                  style: TextStyle(fontSize: 12, color: palette.textMuted),
                ),
              ],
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
              if (_provider == IntegrationProviderKind.microsoft365) ...[
                const SizedBox(height: 10),
                TextField(
                  controller: _entraTenant,
                  decoration: const InputDecoration(
                    labelText: 'Entra tenant ID or domain',
                    helperText:
                        'Use your Entra tenant GUID/domain (for example contoso.onmicrosoft.com) or common.',
                    helperMaxLines: 2,
                  ),
                ),
              ],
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
              if (presets.isNotEmpty) ...[
                const SizedBox(height: 10),
                Text(
                  'Product & scope presets (toggle independently)',
                  style: TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w600,
                    color: palette.textMuted,
                  ),
                ),
                const SizedBox(height: 6),
                Wrap(
                  spacing: 6,
                  runSpacing: 4,
                  children: [
                    for (final preset in presets)
                      FilterChip(
                        label: Text(preset.$1),
                        selected: selectedScopes.contains(preset.$2),
                        onSelected: (_) => _toggleScopePreset(preset.$2),
                      ),
                  ],
                ),
              ],
              const SizedBox(height: 10),
              TextField(
                controller: _scopes,
                onChanged: (_) => setState(() {}),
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

  bool get _needsM365Account =>
      widget.registration.provider == IntegrationProviderKind.microsoft365 &&
      widget.existingConnection == null;

  String get _accountFieldLabel => switch (widget.registration.provider) {
    IntegrationProviderKind.microsoft365 =>
      'Microsoft 365 account email (UPN, required)',
    IntegrationProviderKind.slack => 'Slack workspace name or domain',
    IntegrationProviderKind.googleWorkspace => 'Google account email',
    _ => 'Account email or workspace',
  };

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
    if (_needsM365Account && _accountLabel.text.trim().isEmpty) {
      setState(
        () => _error =
            'Enter the Microsoft 365 account email (UPN) for explicit identity.',
      );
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
                    decoration: InputDecoration(
                      labelText: _accountFieldLabel,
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
                if (started.providerRevokeLimit.isNotEmpty) ...[
                  Text(
                    started.providerRevokeLimit,
                    style: TextStyle(fontSize: 12, color: palette.textMuted),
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
