import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:turing_flutter_app/features/chat/model_provider_selector.dart';
import 'package:turing_flutter_app/models/model_provider.dart';

void main() {
  testWidgets(
    'model provider selector changes between Ollama and OpenAI-compatible',
    (tester) async {
      var selected = 'ollama';
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: ModelProviderSelector(
              value: selected,
              onChanged: (value) => selected = value,
            ),
          ),
        ),
      );

      await tester.tap(find.byType(DropdownButton<String>));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Cloud · OpenAI-compatible').last);

      expect(selected, 'openai_compatible');
    },
  );

  testWidgets('the local route is named by the engine serving it', (
    tester,
  ) async {
    Future<void> pump(String? engine) => tester.pumpWidget(
      MaterialApp(
        home: Scaffold(
          body: ModelProviderSelector(
            value: localModelProvider,
            localEngineLabel: engine,
            onChanged: (_) {},
          ),
        ),
      ),
    );
    await pump('ds4');
    expect(find.text('Local · ds4'), findsOneWidget);
    await pump(null);
    expect(find.text('Local'), findsOneWidget);
    await pump('');
    expect(find.text('Local'), findsOneWidget);
  });

  testWidgets(
    'split mode lists DS4, Ollama, host default, and Cloud OpenAI-compatible',
    (tester) async {
      var provider = localModelProvider;
      String? localEngine;
      const engines = [
        LocalEngineDescriptor(
          engineId: localEngineIdDs4,
          kind: LocalEngineKind.ds4,
          displayName: 'DS4',
          model: 'deepseek-r1',
          available: true,
          isDefault: true,
        ),
        LocalEngineDescriptor(
          engineId: localEngineIdOllama,
          kind: LocalEngineKind.ollama,
          displayName: 'Ollama',
          model: 'qwen2.5:7b',
          available: true,
        ),
      ];

      Future<void> pump() => tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: StatefulBuilder(
              builder: (context, setState) => ModelProviderSelector(
                value: provider,
                localEngines: engines,
                defaultLocalEngineId: localEngineIdDs4,
                selectedLocalEngineId: localEngine,
                onChanged: (next) => setState(() => provider = next),
                onLocalEngineChanged: (next) =>
                    setState(() => localEngine = next),
              ),
            ),
          ),
        ),
      );

      await pump();
      expect(find.text('Local · Host default (DS4)'), findsOneWidget);

      await tester.tap(find.byType(DropdownButton<String>));
      await tester.pumpAndSettle();
      expect(find.text('Local · DS4 (default)'), findsWidgets);
      expect(find.text('Local · Ollama'), findsWidgets);
      expect(find.text('Cloud · OpenAI-compatible'), findsWidgets);

      await tester.tap(find.text('Local · Ollama').last);
      await tester.pumpAndSettle();
      expect(provider, localModelProvider);
      expect(localEngine, localEngineIdOllama);

      await tester.tap(find.byType(DropdownButton<String>));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Cloud · OpenAI-compatible').last);
      await tester.pumpAndSettle();
      expect(provider, cloudOpenAiCompatibleProvider);
    },
  );

  testWidgets(
    'single-engine host lists no duplicate labels and selects host default (null)',
    (tester) async {
      String? localEngine = 'sentinel';
      await tester.pumpWidget(
        MaterialApp(
          home: Scaffold(
            body: ModelProviderSelector(
              value: localModelProvider,
              localEngines: const [
                LocalEngineDescriptor(
                  engineId: localEngineIdOllama,
                  kind: LocalEngineKind.ollama,
                  displayName: 'Ollama',
                  model: 'qwen2.5:7b',
                  available: true,
                  isDefault: true,
                ),
              ],
              defaultLocalEngineId: localEngineIdOllama,
              onChanged: (_) {},
              onLocalEngineChanged: (next) => localEngine = next,
            ),
          ),
        ),
      );

      final dropdown = tester.widget<DropdownButton<String>>(
        find.byType(DropdownButton<String>),
      );
      expect(dropdown.items, hasLength(2));
      await tester.tap(find.byType(DropdownButton<String>));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Local · Ollama').last);
      await tester.pumpAndSettle();
      expect(localEngine, isNull);
    },
  );
}
