import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/model_provider.dart';

class ModelProviderSelector extends StatelessWidget {
  const ModelProviderSelector({
    super.key,
    required this.value,
    required this.onChanged,
    this.localEngineLabel,
  });

  final String value;
  final ValueChanged<String> onChanged;

  /// The engine serving the local route, when the backend has said; the
  /// local entry reads "Local" without it.
  final String? localEngineLabel;

  @override
  Widget build(BuildContext context) {
    final palette = AppColors.of(context);
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 12),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(8),
        border: Border.all(color: palette.border, width: 1.25),
      ),
      child: DropdownButtonHideUnderline(
        child: DropdownButton<String>(
          value: value,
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
              value: 'openai_compatible',
              child: Text('OpenAI-compatible'),
            ),
          ],
          onChanged: (value) {
            if (value != null) onChanged(value);
          },
        ),
      ),
    );
  }
}
