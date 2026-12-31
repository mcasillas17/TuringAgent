import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/l10n/audit_localizations.dart';
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/audit.dart';

void main() {
  late AppLocalizations l10n;

  Future<void> loadCopy(WidgetTester tester) async {
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        home: Builder(
          builder: (context) {
            l10n = AppLocalizations.of(context);
            return const SizedBox.shrink();
          },
        ),
      ),
    );
  }

  testWidgets('every audit payload state and sort order has non-empty localized copy', (
    tester,
  ) async {
    await loadCopy(tester);

    for (final state in AuditPayloadState.values) {
      expect(
        localizedAuditPayloadStateLabel(
          l10n,
          state,
          hasDisclosedFields: false,
        ),
        isNotEmpty,
        reason: '$state (no fields) label must not be empty',
      );
      expect(
        localizedAuditPayloadStateLabel(l10n, state, hasDisclosedFields: true),
        isNotEmpty,
        reason: '$state (with fields) label must not be empty',
      );
      expect(
        localizedAuditPayloadStateDetail(l10n, state),
        isNotEmpty,
        reason: '$state detail must not be empty',
      );
    }

    for (final order in AuditOrder.values) {
      expect(localizedAuditOrderLabel(l10n, order), isNotEmpty);
    }
  });

  testWidgets('scrubbed, absent, unspecified, and metadata-only states have distinct labels and explanations', (
    tester,
  ) async {
    await loadCopy(tester);

    final labels = {
      for (final state in AuditPayloadState.values)
        state: localizedAuditPayloadStateLabel(
          l10n,
          state,
          hasDisclosedFields: false,
        ),
    };
    expect(labels.values.toSet(), hasLength(AuditPayloadState.values.length));
    expect(
      localizedAuditPayloadStateLabel(
        l10n,
        AuditPayloadState.present,
        hasDisclosedFields: true,
      ),
      isNot(labels[AuditPayloadState.present]),
    );

    final details = {
      for (final state in AuditPayloadState.values)
        state: localizedAuditPayloadStateDetail(l10n, state),
    };
    expect(details.values.toSet(), hasLength(AuditPayloadState.values.length));
  });

  test('the audit page holds no hardcoded English prose', () {
    final source = File(
      'lib/features/workspace/audit_page.dart',
    ).readAsStringSync();
    final offenders = <String>[];
    for (final match in RegExp(r"'([^'\\\n]{4,})'").allMatches(source)) {
      final literal = match.group(1)!;
      if (!RegExp(r'[A-Za-z] [A-Za-z]').hasMatch(literal)) continue;
      if (literal.startsWith('package:')) continue;
      offenders.add(literal);
    }
    expect(
      offenders,
      isEmpty,
      reason: 'audit_page.dart still spells prose in Dart instead of in the ARB',
    );
  });
}
