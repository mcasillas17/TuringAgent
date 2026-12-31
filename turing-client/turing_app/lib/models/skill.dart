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
    this.contentHash = '',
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
  final String contentHash;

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
    String? contentHash,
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
    contentHash: contentHash ?? this.contentHash,
  );
}

class SkillLibrarySnapshot {
  const SkillLibrarySnapshot({
    required this.skills,
    required this.skillsRootWritable,
  });

  final List<Skill> skills;
  final bool skillsRootWritable;
}

class SkillBundleFile {
  const SkillBundleFile({
    required this.path,
    required this.content,
    this.executable = false,
  });

  final String path;
  final List<int> content;
  final bool executable;
}

enum SkillImportFindingSeverity { info, warning, unknown }

class SkillImportFinding {
  const SkillImportFinding({
    required this.severity,
    required this.code,
    required this.path,
    required this.message,
  });

  final SkillImportFindingSeverity severity;
  final String code;
  final String path;
  final String message;
}

class SkillFileDiff {
  const SkillFileDiff({required this.path, required this.diff});

  final String path;
  final String diff;
}

class SkillImportDiff {
  const SkillImportDiff({
    required this.isNewSkill,
    required this.existingBundleHash,
    required this.stagedBundleHash,
    required this.skillMdDiff,
    this.addedFiles = const [],
    this.modifiedFiles = const [],
    this.removedFiles = const [],
    this.addedRequires = const [],
    this.removedRequires = const [],
    this.fileDiffs = const [],
  });

  final bool isNewSkill;
  final String existingBundleHash;
  final String stagedBundleHash;
  final String skillMdDiff;
  final List<String> addedFiles;
  final List<String> modifiedFiles;
  final List<String> removedFiles;
  final List<String> addedRequires;
  final List<String> removedRequires;
  final List<SkillFileDiff> fileDiffs;
}

class StagedSkillImport {
  const StagedSkillImport({
    required this.importId,
    required this.skillId,
    required this.bundleHash,
    required this.sourceUrl,
    required this.license,
    required this.origin,
    required this.stagedAt,
    required this.idempotentNoChange,
    required this.preview,
    required this.findings,
    required this.diff,
  });

  final String importId;
  final String skillId;
  final String bundleHash;
  final String sourceUrl;
  final String license;
  final String origin;
  final String stagedAt;
  final bool idempotentNoChange;
  final Skill preview;
  final List<SkillImportFinding> findings;
  final SkillImportDiff diff;
}

class SkillRollbackRecord {
  const SkillRollbackRecord({
    required this.rollbackId,
    required this.skillId,
    required this.previousBundleHash,
    required this.installedBundleHash,
    required this.hadPrevious,
    required this.createdAt,
  });

  final String rollbackId;
  final String skillId;
  final String previousBundleHash;
  final String installedBundleHash;
  final bool hadPrevious;
  final String createdAt;
}

class StagedSkillImportsSnapshot {
  const StagedSkillImportsSnapshot({
    this.imports = const [],
    this.rollbacks = const [],
  });

  final List<StagedSkillImport> imports;
  final List<SkillRollbackRecord> rollbacks;
}

class InstallStagedSkillResult {
  const InstallStagedSkillResult({
    required this.skill,
    required this.rollbackId,
    required this.idempotentNoChange,
  });

  final Skill skill;
  final String rollbackId;
  final bool idempotentNoChange;
}

class RollbackSkillInstallResult {
  const RollbackSkillInstallResult({this.skill, required this.removed});

  final Skill? skill;
  final bool removed;
}

class SkillDocument {
  const SkillDocument({
    this.skill,
    required this.rawContent,
    required this.contentHash,
    required this.writable,
  });

  final Skill? skill;
  final String rawContent;
  final String contentHash;
  final bool writable;
}

class PreviewSkillEditResult {
  const PreviewSkillEditResult({
    required this.preview,
    required this.findings,
    required this.diff,
    required this.stale,
    required this.currentContentHash,
    required this.writable,
  });

  final Skill preview;
  final List<SkillImportFinding> findings;
  final SkillImportDiff diff;
  final bool stale;
  final String currentContentHash;
  final bool writable;
}

class SaveSkillDocumentResult {
  const SaveSkillDocumentResult({
    required this.document,
    required this.stale,
    required this.changed,
    this.rollbackId = '',
  });

  final SkillDocument document;
  final bool stale;
  final bool changed;
  final String rollbackId;
}
