/// An unsupported executable or script file detected inside a skill bundle.
///
/// TuringAgent never executes skill bundle files; scripts and non-reference
/// files are also excluded from prompts.
class SkillUnsupportedContent {
  const SkillUnsupportedContent({required this.path, required this.reason});

  final String path;
  final String reason;
}

/// A file-backed skill and the local decisions that control whether it loads.
///
/// The descriptive fields and body are read from `SKILL.md`. Only [enabled]
/// and the capability grants are stored by TuringAgent.
class Skill {
  const Skill({
    required this.skillId,
    required this.name,
    required this.description,
    required this.body,
    required this.category,
    required this.version,
    required this.author,
    required this.license,
    required this.requires,
    required this.grantedCapabilities,
    required this.missingCapabilities,
    required this.enabled,
    required this.parseError,
    required this.folderPath,
    this.compatibility = '',
    this.metadata = const {},
    this.allowedTools = const [],
    this.unsupportedContent = const [],
  });

  final String skillId;
  final String name;
  final String description;
  final String body;
  final String category;
  final String version;
  final String author;
  final String license;
  final List<String> requires;
  final List<String> grantedCapabilities;
  final List<String> missingCapabilities;
  final bool enabled;
  final String parseError;
  final String folderPath;
  final String compatibility;
  final Map<String, String> metadata;
  final List<String> allowedTools;
  final List<SkillUnsupportedContent> unsupportedContent;

  Skill copyWith({
    String? skillId,
    String? name,
    String? description,
    String? body,
    String? category,
    String? version,
    String? author,
    String? license,
    List<String>? requires,
    List<String>? grantedCapabilities,
    List<String>? missingCapabilities,
    bool? enabled,
    String? parseError,
    String? folderPath,
    String? compatibility,
    Map<String, String>? metadata,
    List<String>? allowedTools,
    List<SkillUnsupportedContent>? unsupportedContent,
  }) => Skill(
    skillId: skillId ?? this.skillId,
    name: name ?? this.name,
    description: description ?? this.description,
    body: body ?? this.body,
    category: category ?? this.category,
    version: version ?? this.version,
    author: author ?? this.author,
    license: license ?? this.license,
    requires: requires ?? this.requires,
    grantedCapabilities: grantedCapabilities ?? this.grantedCapabilities,
    missingCapabilities: missingCapabilities ?? this.missingCapabilities,
    enabled: enabled ?? this.enabled,
    parseError: parseError ?? this.parseError,
    folderPath: folderPath ?? this.folderPath,
    compatibility: compatibility ?? this.compatibility,
    metadata: metadata ?? this.metadata,
    allowedTools: allowedTools ?? this.allowedTools,
    unsupportedContent: unsupportedContent ?? this.unsupportedContent,
  );
}
