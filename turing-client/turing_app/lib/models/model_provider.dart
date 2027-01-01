import 'external_agent.dart';

/// The local route's wire identity: a model running on this machine, whichever
/// engine serves it. Spelled 'ollama' because it was named before other engines
/// existed; the backend stores and routes on it that way.
const localModelProvider = 'ollama';

/// Legacy global cloud fallback provider wire value.
const cloudOpenAiCompatibleProvider = 'openai_compatible';

/// Canonical local engine identifiers matching the backend runtime contract.
const localEngineIdOllama = 'ollama';
const localEngineIdDs4 = 'ds4';
const localEngineIdOpenAi = 'openai';

/// A model provider's name as the app shows it: the local route is "Local",
/// whichever engine serves it; any other provider keeps its identity.
String modelProviderLabel(String provider) =>
    provider == localModelProvider ? 'Local' : provider;

/// Closed kind for a local inference engine running on this machine.
enum LocalEngineKind {
  ollama(
    'Ollama',
    canonicalEngineId: localEngineIdOllama,
    setupCommand: './turing engine use ollama --model <model>',
    sideBySideEnvVars: 'TURING_OLLAMA_URL / TURING_OLLAMA_MODEL',
  ),
  ds4(
    'DS4',
    canonicalEngineId: localEngineIdDs4,
    setupCommand: './turing engine use ds4 --model <model>',
    sideBySideEnvVars: 'TURING_DS4_URL / TURING_DS4_MODEL',
  ),
  openaiCompatible(
    'Local OpenAI-compatible',
    canonicalEngineId: localEngineIdOpenAi,
    setupCommand: './turing engine use openai --url <url> --model <model>',
    sideBySideEnvVars: '',
  ),
  unknown(
    'Local engine',
    canonicalEngineId: '',
    setupCommand: './turing engine detect',
    sideBySideEnvVars: '',
  );

  const LocalEngineKind(
    this.label, {
    required this.canonicalEngineId,
    required this.setupCommand,
    required this.sideBySideEnvVars,
  });

  final String label;
  final String canonicalEngineId;
  final String setupCommand;
  final String sideBySideEnvVars;
}

/// Maps a canonical local engine ID or display label to its [LocalEngineKind].
LocalEngineKind inferLocalEngineKind(String value) {
  final normalized = value.trim().toLowerCase();
  if (normalized == localEngineIdDs4 || normalized.contains('ds4')) {
    return LocalEngineKind.ds4;
  }
  if (normalized == localEngineIdOllama || normalized.contains('ollama')) {
    return LocalEngineKind.ollama;
  }
  if (normalized == localEngineIdOpenAi ||
      normalized.contains('openai') ||
      normalized.contains('llama') ||
      normalized.contains('lm studio') ||
      normalized.contains('vllm') ||
      normalized.contains('lemonade')) {
    return LocalEngineKind.openaiCompatible;
  }
  return LocalEngineKind.unknown;
}

/// Human-readable display label for a canonical local engine ID.
String localEngineDisplayLabel(String engineId) {
  final trimmed = engineId.trim();
  if (trimmed.isEmpty) return '';
  return switch (trimmed.toLowerCase()) {
    localEngineIdDs4 => 'DS4',
    localEngineIdOllama => 'Ollama',
    localEngineIdOpenAi => 'Local OpenAI-compatible',
    _ => trimmed,
  };
}

/// One local inference engine advertised by the runtime on this machine (or a
/// first-class local engine stub when not yet configured/running).
class LocalEngineDescriptor {
  const LocalEngineDescriptor({
    required this.engineId,
    required this.kind,
    required this.displayName,
    this.model = '',
    this.available = false,
    this.isDefault = false,
    this.maxContextTokens = 0,
    this.supportsVision = false,
    this.capabilities,
  });

  final String engineId;
  final LocalEngineKind kind;
  final String displayName;
  final String model;
  final bool available;
  final bool isDefault;
  final int maxContextTokens;
  final bool supportsVision;
  final ProviderCapabilitySummary? capabilities;

  String get effectiveLabel {
    final trimmed = displayName.trim();
    if (trimmed.isNotEmpty) return trimmed;
    if (kind != LocalEngineKind.unknown) return kind.label;
    final id = engineId.trim();
    if (id.isNotEmpty) return id;
    return 'Local';
  }

  String get setupHint {
    if (kind.sideBySideEnvVars.isNotEmpty) {
      return 'Not available on host — switch primary with '
          '`${kind.setupCommand}`, or configure ${kind.sideBySideEnvVars} in '
          'turing-backend/.env to run side-by-side';
    }
    return 'Not available on host — run `${kind.setupCommand}`';
  }
}

/// Local engines advertised by the backend's `GetConfig` RPC.
class LocalEnginesConfig {
  const LocalEnginesConfig({
    this.engines = const [],
    this.defaultEngineId = '',
  });

  /// Converts a legacy single-engine [LocalEngine] snapshot into a
  /// [LocalEnginesConfig] so older backends and legacy test fakes share one
  /// canonical conversion path.
  factory LocalEnginesConfig.fromLegacyLocalEngine(LocalEngine? legacy) {
    if (legacy == null) return const LocalEnginesConfig();
    final kind = inferLocalEngineKind(legacy.label);
    final engineId = kind.canonicalEngineId.isNotEmpty
        ? kind.canonicalEngineId
        : localEngineIdOllama;
    return LocalEnginesConfig(
      engines: [
        LocalEngineDescriptor(
          engineId: engineId,
          kind: kind,
          displayName: legacy.label.isNotEmpty
              ? legacy.label
              : localEngineDisplayLabel(engineId),
          model: legacy.model,
          available: true,
          isDefault: true,
        ),
      ],
      defaultEngineId: engineId,
    );
  }

  final List<LocalEngineDescriptor> engines;
  final String defaultEngineId;

  List<LocalEngineDescriptor> get availableEngines =>
      engines.where((e) => e.available).toList(growable: false);

  /// Whether [engine] is the host's default local engine according to either
  /// its own flag or [defaultEngineId].
  bool isDefaultEngine(LocalEngineDescriptor engine) =>
      engine.isDefault ||
      (defaultEngineId.isNotEmpty && defaultEngineId == engine.engineId);

  LocalEngineDescriptor? engineById(String engineId) {
    final trimmed = engineId.trim();
    if (trimmed.isEmpty) return null;
    for (final engine in engines) {
      if (engine.engineId == trimmed) return engine;
    }
    return null;
  }

  LocalEngineDescriptor? get defaultEngine {
    if (defaultEngineId.isNotEmpty) {
      final matched = engineById(defaultEngineId);
      if (matched != null) return matched;
    }
    for (final engine in engines) {
      if (engine.isDefault) return engine;
    }
    for (final engine in engines) {
      if (engine.available) return engine;
    }
    return null;
  }

  /// Ensures first-class local engines (DS4 and Ollama) are always listed and
  /// discoverable even when only one is currently configured on the host or an
  /// older backend does not populate `local_engines`.
  static List<LocalEngineDescriptor> withFirstClassEngines(
    List<LocalEngineDescriptor> engines,
  ) {
    final result = List<LocalEngineDescriptor>.of(engines);
    final hasDs4 = result.any(
      (e) => e.kind == LocalEngineKind.ds4 || e.engineId == localEngineIdDs4,
    );
    final hasOllama = result.any(
      (e) =>
          e.kind == LocalEngineKind.ollama || e.engineId == localEngineIdOllama,
    );
    if (!hasDs4) {
      result.add(
        const LocalEngineDescriptor(
          engineId: localEngineIdDs4,
          kind: LocalEngineKind.ds4,
          displayName: 'DS4',
          available: false,
        ),
      );
    }
    if (!hasOllama) {
      result.add(
        const LocalEngineDescriptor(
          engineId: localEngineIdOllama,
          kind: LocalEngineKind.ollama,
          displayName: 'Ollama',
          available: false,
        ),
      );
    }
    return List.unmodifiable(result);
  }
}

/// Session-scoped local engine override and effective resolution returned by
/// `SessionService.{Get,Set,Clear}SessionLocalEngine`.
class SessionLocalEngine {
  const SessionLocalEngine({
    this.localEngineId = '',
    this.effectiveLocalEngineId = '',
    this.engine,
  });

  /// Explicit local engine ID pinned on this session, or empty when inheriting
  /// the runtime's default local engine.
  final String localEngineId;

  /// Resolved local engine ID serving local turns in this session.
  final String effectiveLocalEngineId;

  /// Descriptor for [effectiveLocalEngineId] when known.
  final LocalEngineDescriptor? engine;

  bool get isPinned => localEngineId.trim().isNotEmpty;

  String get effectiveDisplayLabel {
    final descriptor = engine;
    if (descriptor != null && descriptor.effectiveLabel.isNotEmpty) {
      return descriptor.effectiveLabel;
    }
    return localEngineDisplayLabel(effectiveLocalEngineId);
  }
}

/// The engine and model serving the local route, as the backend reports them.
/// [label] is display text the backend's runtime advertises, such as "Ollama"
/// or "ds4"; it may be empty.
class LocalEngine {
  const LocalEngine({required this.label, required this.model});

  final String label;
  final String model;
}
