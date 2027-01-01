import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/model_provider.dart';

/// Selects between Local model providers (DS4, Ollama, local OpenAI-compatible,
/// or host default) and the non-local Cloud OpenAI-compatible fallback.
class ModelProviderSelector extends StatelessWidget {
  const ModelProviderSelector({
    super.key,
    required this.value,
    required this.onChanged,
    this.localEngineLabel,
    this.localEngines = const [],
    this.defaultLocalEngineId = '',
    this.selectedLocalEngineId,
    this.onLocalEngineChanged,
  });

  final String value;
  final ValueChanged<String> onChanged;

  /// The engine serving the local route, when the backend has said; the
  /// generic local entry reads "Local" without it.
  final String? localEngineLabel;

  /// All local engines advertised by the backend (or empty when offline).
  final List<LocalEngineDescriptor> localEngines;

  /// Canonical engine ID of the host's default local engine.
  final String defaultLocalEngineId;

  /// Selected canonical local engine ID (`'ds4'`, `'ollama'`, `'openai'`), or
  /// null/empty to follow the host's default local engine.
  final String? selectedLocalEngineId;

  /// Called when the user selects a specific local engine (or null for host
  /// default). When provided alongside [localEngines], the dropdown lists
  /// individual configured local engines in addition to the Cloud fallback.
  final ValueChanged<String?>? onLocalEngineChanged;

  static const String _localPrefix = 'local:';
  static const String _cloudOpenAi = 'cloud:$cloudOpenAiCompatibleProvider';

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    if (onLocalEngineChanged == null && localEngines.isEmpty) {
      return _buildSimpleDropdown(context, palette);
    }
    return _buildSplitDropdown(context, palette);
  }

  Widget _buildSimpleDropdown(BuildContext context, AppPalette palette) {
    final normalizedValue =
        value == cloudOpenAiCompatibleProvider
            ? cloudOpenAiCompatibleProvider
            : localModelProvider;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: palette.border, width: 1.25),
      ),
      child: DropdownButtonHideUnderline(
        child: DropdownButton<String>(
          value: normalizedValue,
          isExpanded: true,
          dropdownColor: palette.surface,
          iconEnabledColor: palette.textMuted,
          borderRadius: BorderRadius.circular(8),
          style: Theme.of(
            context,
          ).textTheme.bodyMedium?.copyWith(color: palette.text),
          items: [
            DropdownMenuItem(
              value: localModelProvider,
              child: Text(
                localEngineLabel == null || localEngineLabel!.isEmpty
                    ? 'Local'
                    : 'Local · $localEngineLabel',
                overflow: TextOverflow.ellipsis,
              ),
            ),
            const DropdownMenuItem(
              value: cloudOpenAiCompatibleProvider,
              child: Text(
                'Cloud · OpenAI-compatible',
                overflow: TextOverflow.ellipsis,
              ),
            ),
          ],
          onChanged: (next) {
            if (next != null) onChanged(next);
          },
        ),
      ),
    );
  }

  Widget _buildSplitDropdown(BuildContext context, AppPalette palette) {
    final config = LocalEnginesConfig(
      engines: localEngines,
      defaultEngineId: defaultLocalEngineId,
    );
    final availableEngines = config.availableEngines
        .where((e) => e.engineId.isNotEmpty)
        .toList(growable: false);
    final selectedEngine = selectedLocalEngineId?.trim() ?? '';

    final defaultDescriptor = config.defaultEngine;
    final defaultLabel = defaultDescriptor != null
        ? 'Local · ${defaultDescriptor.effectiveLabel}'
        : (localEngineLabel != null && localEngineLabel!.trim().isNotEmpty
              ? 'Local · ${localEngineLabel!.trim()}'
              : 'Local');

    final items = <DropdownMenuItem<String>>[];
    final seenValues = <String>{};

    void addItem(String itemValue, String label) {
      if (!seenValues.add(itemValue)) return;
      items.add(
        DropdownMenuItem<String>(
          value: itemValue,
          child: Text(label, overflow: TextOverflow.ellipsis),
        ),
      );
    }

    if (availableEngines.length <= 1) {
      // Single-engine (or offline) hosts need only one host-default entry so
      // the dropdown never repeats the same label or silently hard-pins it.
      addItem(_localPrefix, defaultLabel);
    } else {
      addItem(
        _localPrefix,
        defaultDescriptor != null
            ? 'Local · Host default (${defaultDescriptor.effectiveLabel})'
            : 'Local · Host default',
      );
      for (final engine in availableEngines) {
        final suffix = config.isDefaultEngine(engine) ? ' (default)' : '';
        addItem(
          '$_localPrefix${engine.engineId}',
          'Local · ${engine.effectiveLabel}$suffix',
        );
      }
    }

    if (value == localModelProvider && selectedEngine.isNotEmpty) {
      final target = '$_localPrefix$selectedEngine';
      if (!seenValues.contains(target)) {
        final matched = config.engineById(selectedEngine);
        final label = matched != null
            ? matched.effectiveLabel
            : localEngineDisplayLabel(selectedEngine);
        addItem(target, 'Local · $label');
      }
    }

    addItem(_cloudOpenAi, 'Cloud · OpenAI-compatible');

    final currentValue = value == cloudOpenAiCompatibleProvider
        ? _cloudOpenAi
        : '$_localPrefix$selectedEngine';

    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: palette.border, width: 1.25),
      ),
      child: DropdownButtonHideUnderline(
        child: DropdownButton<String>(
          value: seenValues.contains(currentValue) ? currentValue : _localPrefix,
          isExpanded: true,
          dropdownColor: palette.surface,
          iconEnabledColor: palette.textMuted,
          borderRadius: BorderRadius.circular(8),
          style: Theme.of(
            context,
          ).textTheme.bodyMedium?.copyWith(color: palette.text),
          items: items,
          onChanged: (next) {
            if (next == null) return;
            if (next == _cloudOpenAi) {
              onChanged(cloudOpenAiCompatibleProvider);
              return;
            }
            if (next.startsWith(_localPrefix)) {
              final engineId = next.substring(_localPrefix.length);
              onChanged(localModelProvider);
              onLocalEngineChanged?.call(engineId.isEmpty ? null : engineId);
            }
          },
        ),
      ),
    );
  }
}
