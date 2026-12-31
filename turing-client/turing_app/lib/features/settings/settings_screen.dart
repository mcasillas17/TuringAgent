import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/model_provider.dart';
import '../../networking/api_client.dart';
import '../../networking/auth_storage.dart';
import '../../ui/widgets/turing_mark.dart';
import '../chat/model_provider_selector.dart';
import 'devices_section.dart';

class SettingsScreen extends StatefulWidget {
  const SettingsScreen({
    super.key,
    required this.authStorage,
    this.onSaved,
    this.initialBackendUrl = 'http://localhost:3000',
    this.initialApiKey = '',
    this.embedded = false,
    this.loadLocalEngine,
    this.apiClient,
  });

  final ClientAuthStorage authStorage;
  final VoidCallback? onSaved;
  final String initialBackendUrl;
  final String initialApiKey;
  final bool embedded;

  /// Reads which engine and model serve the local route. Absent before the
  /// app has a backend to ask; the local entry then reads only "Local".
  final Future<LocalEngine?> Function()? loadLocalEngine;

  /// Authenticated backend API for managing paired remote devices. Absent
  /// before the app is configured.
  final TuringApi? apiClient;

  @override
  State<SettingsScreen> createState() => _SettingsScreenState();
}

class _SettingsScreenState extends State<SettingsScreen> {
  late final TextEditingController _backendUrl;
  late final TextEditingController _apiKey;
  String _modelProvider = localModelProvider;
  LocalEngine? _localEngine;
  bool _saving = false;
  bool _obscureApiKey = true;

  @override
  void initState() {
    super.initState();
    _backendUrl = TextEditingController(text: widget.initialBackendUrl);
    _apiKey = TextEditingController(text: widget.initialApiKey);
    unawaited(_loadModelProvider());
    unawaited(_loadLocalEngine());
  }

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    final body = SingleChildScrollView(
      padding: const EdgeInsets.fromLTRB(24, 24, 24, 36),
      child: Center(
        child: ConstrainedBox(
          constraints: const BoxConstraints(maxWidth: 640),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: [
              if (!widget.embedded) ...[
                Row(
                  children: [
                    const TuringMark(size: 32),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            'Connect to your Turing backend',
                            style: TextStyle(
                              fontSize: 18,
                              fontWeight: FontWeight.w700,
                              letterSpacing: -0.2,
                              color: palette.text,
                            ),
                          ),
                          const SizedBox(height: 2),
                          Text(
                            'Stored locally on this machine. Run ./turing connect '
                            'in turing-backend to view your URL and client key.',
                            style: TextStyle(
                              fontSize: 12.5,
                              height: 1.45,
                              color: palette.textMuted,
                            ),
                          ),
                        ],
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 20),
              ],
              Container(
                padding: const EdgeInsets.all(18),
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
                          Icons.dns_outlined,
                          size: 16,
                          color: palette.brand,
                        ),
                        const SizedBox(width: 8),
                        Text(
                          'Connection',
                          style: TextStyle(
                            fontSize: 14.5,
                            fontWeight: FontWeight.w600,
                            color: palette.text,
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 14),
                    TextField(
                      controller: _backendUrl,
                      decoration: const InputDecoration(
                        labelText: 'Backend URL',
                        hintText: 'http://localhost:3000',
                      ),
                      keyboardType: TextInputType.url,
                    ),
                    const SizedBox(height: 12),
                    TextField(
                      controller: _apiKey,
                      decoration: InputDecoration(
                        labelText: 'API key',
                        suffixIcon: IconButton(
                          tooltip: _obscureApiKey
                              ? 'Show API key'
                              : 'Hide API key',
                          icon: Icon(
                            _obscureApiKey
                                ? Icons.visibility_outlined
                                : Icons.visibility_off_outlined,
                            size: 18,
                          ),
                          onPressed: () =>
                              setState(() => _obscureApiKey = !_obscureApiKey),
                        ),
                      ),
                      obscureText: _obscureApiKey,
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 14),
              Container(
                padding: const EdgeInsets.all(18),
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
                        Expanded(
                          child: Text(
                            'Model provider',
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                        ),
                        // The full label is in the note below; the selector only
                        // has to fit beside its heading.
                        Flexible(
                          child: ModelProviderSelector(
                            value: _modelProvider,
                            localEngineLabel: _localEngine?.label,
                            onChanged: (value) =>
                                setState(() => _modelProvider = value),
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 8),
                    Text(
                      '${_localNote()} An OpenAI-compatible provider requires a '
                      'destination and data-category confirmation for every send.',
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ],
                ),
              ),
              const SizedBox(height: 20),
              Align(
                alignment: Alignment.centerLeft,
                child: FilledButton.icon(
                  onPressed: _saving ? null : _save,
                  icon: const Icon(Icons.save, size: 18),
                  label: Text(_saving ? 'Saving...' : 'Save'),
                ),
              ),
              if (widget.apiClient != null) ...[
                const SizedBox(height: 24),
                DevicesSection(apiClient: widget.apiClient!),
              ],
            ],
          ),
        ),
      ),
    );

    if (widget.embedded) {
      return body;
    }

    return Scaffold(
      appBar: AppBar(title: const Text('Project Turing Settings')),
      body: body,
    );
  }

  /// Where the local route runs, naming the engine and model once known.
  String _localNote() {
    final engine = _localEngine;
    if (engine == null) return 'Local runs entirely on this machine.';
    final serving = engine.label.isEmpty
        ? engine.model
        : '${engine.label} serving ${engine.model}';
    return 'Local runs on this machine: $serving.';
  }

  Future<void> _loadLocalEngine() async {
    final load = widget.loadLocalEngine;
    if (load == null) return;
    try {
      final engine = await load();
      if (!mounted) return;
      setState(() => _localEngine = engine);
    } on Exception {
      // The note and the entry stay generic; settings must work offline.
    }
  }

  Future<void> _loadModelProvider() async {
    final stored = await widget.authStorage.readModelProvider();
    if (!mounted || stored == null || stored.isEmpty) return;
    setState(() => _modelProvider = stored);
  }

  Future<void> _save() async {
    setState(() => _saving = true);
    // Without this the button just flashes and nothing else happens: any
    // failure below escapes as an unhandled async error, leaving the user with
    // no result and no reason.
    try {
      await widget.authStorage.save(
        backendUrl: _backendUrl.text,
        apiKey: _apiKey.text,
      );
      await widget.authStorage.saveModelProvider(_modelProvider);
      if (!mounted) return;
      widget.onSaved?.call();
      if (Navigator.of(context).canPop()) {
        Navigator.of(context).pop();
      }
    } catch (error) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text('Could not save settings: $error')),
      );
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  @override
  void dispose() {
    _backendUrl.dispose();
    _apiKey.dispose();
    super.dispose();
  }
}
