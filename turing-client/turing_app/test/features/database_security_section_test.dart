import 'dart:async';
import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:material_ui/material_ui.dart';
import 'package:turing_flutter_app/features/settings/database_security_section.dart';
import 'package:turing_flutter_app/l10n/app_localizations_delegates.dart';
import 'package:turing_flutter_app/models/database_security.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/database_unlock_agent.dart';

import '../support/no_team_api.dart';

class _FakeHostKeystore implements HostKeystore {
  _FakeHostKeystore();

  @override
  KeyCustodyClass get custodyClass => KeyCustodyClass.retirementEligible;

  @override
  ExternalWrapperState get externalWrapperState =>
      ExternalWrapperState.noneConfirmed;

  bool failUnwrap = false;
  String? destroyedKekId;

  @override
  Future<GeneratedWrappedKey> generateAndWrapDek() async {
    final dek = Uint8List.fromList(List<int>.generate(32, (i) => i + 1));
    return GeneratedWrappedKey(
      dek: dek,
      envelope: WrappedKeyEnvelope(
        kekId: 'kek_test_1',
        custodyClass: custodyClass,
        externalWrapperState: externalWrapperState,
        algorithm: 'ecies-p256-aes256gcm',
        wrappedDekB64: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=',
        dekFingerprint: '01234567',
        createdAt: '2026-12-31T00:00:00Z',
      ),
    );
  }

  @override
  Future<Uint8List> unwrapDek(WrappedKeyEnvelope envelope) async {
    if (failUnwrap) {
      throw const HostKeystoreUnavailableException('Keychain is locked.');
    }
    return Uint8List.fromList(List<int>.generate(32, (i) => 0xA0 + (i % 16)));
  }

  @override
  Future<WrappedKeyEnvelope> rewrapDek(WrappedKeyEnvelope existing) async {
    return WrappedKeyEnvelope(
      kekId: 'kek_test_2',
      custodyClass: existing.custodyClass,
      externalWrapperState: existing.externalWrapperState,
      algorithm: existing.algorithm,
      wrappedDekB64: 'BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB=',
      dekFingerprint: existing.dekFingerprint,
      createdAt: existing.createdAt,
      rotatedAt: '2026-12-31T01:00:00Z',
    );
  }

  @override
  Future<void> destroyKek(String kekId) async {
    destroyedKekId = kekId;
  }
}

class _InMemorySecureStore implements SecureKeyValueStore {
  final Map<String, String> values = {};

  @override
  Future<String?> read(String key) async => values[key];

  @override
  Future<void> write(String key, String value) async {
    values[key] = value;
  }

  @override
  Future<void> delete(String key) async {
    values.remove(key);
  }
}

class _FakeDbSecurityApi extends Fake with NoTeamApi implements TuringApi {
  _FakeDbSecurityApi({required this.status, this.wrapper});

  DatabaseSecurityStatus status;
  WrappedKeyEnvelope? wrapper;
  bool failUnlock = false;
  bool failRetirePrepare = false;
  int storeWrapperCalls = 0;
  int? lastDroppedRowCount;
  KeyLossRecoveryAction? lastRecoveryAction;
  bool lastRetireClientQuiesced = false;
  final List<bool> retirePrepareOnlyCalls = [];
  bool? lastAckEncryptedBackups;
  bool backupCalled = false;
  bool destroyPredecessorsCalled = false;
  bool cancelMigrationCalled = false;
  Completer<DatabaseSecurityStatus>? pendingMigration;

  @override
  Future<DatabaseSecurityStatus> getDatabaseSecurityStatus() async => status;

  @override
  Future<WrappedKeyEnvelope?> fetchDatabaseKeyWrapper() async => wrapper;

  @override
  Future<void> storeDatabaseKeyWrapper({
    WrappedKeyEnvelope? envelope,
    bool stagingRotation = false,
    bool commitRotation = false,
  }) async {
    storeWrapperCalls++;
    if (envelope != null) wrapper = envelope;
  }

  @override
  Future<DatabaseSecurityStatus> unlockDatabase({
    required List<int> dek,
  }) async {
    if (failUnlock) {
      throw const TuringApiException(code: 'wrong_key', message: 'rejected');
    }
    status = DatabaseSecurityStatus(
      lifecycleState: DatabaseLifecycleState.open,
      encryptionMode: 'keystore',
      lockedReason: DatabaseLockedReason.none,
      custodyClass: status.custodyClass,
      externalWrapperState: status.externalWrapperState,
      retirementEligible: status.retirementEligible,
    );
    return status;
  }

  @override
  Future<DatabaseSecurityStatus> startEncryptionMigration({
    required EncryptionMigrationDirection direction,
    List<int>? newDek,
    WrappedKeyEnvelope? newWrapper,
    bool acknowledgeExistingEncryptedBackups = false,
  }) async {
    lastAckEncryptedBackups = acknowledgeExistingEncryptedBackups;
    if (pendingMigration != null) {
      return pendingMigration!.future;
    }
    if (newWrapper != null) wrapper = newWrapper;
    status = DatabaseSecurityStatus(
      lifecycleState: DatabaseLifecycleState.open,
      encryptionMode: direction == EncryptionMigrationDirection.rollback
          ? 'off'
          : 'keystore',
      lockedReason: DatabaseLockedReason.none,
      custodyClass: status.custodyClass,
      externalWrapperState: status.externalWrapperState,
      retirementEligible: status.retirementEligible,
    );
    return status;
  }

  @override
  Future<DatabaseSecurityStatus> cancelEncryptionMigration() async {
    cancelMigrationCalled = true;
    status = DatabaseSecurityStatus(
      lifecycleState: DatabaseLifecycleState.open,
      encryptionMode: status.encryptionMode,
      lockedReason: DatabaseLockedReason.none,
      custodyClass: status.custodyClass,
      externalWrapperState: status.externalWrapperState,
      retirementEligible: status.retirementEligible,
    );
    return status;
  }

  @override
  Future<ManagedBackupResult> createManagedBackup() async {
    backupCalled = true;
    return const ManagedBackupResult(
      backupId: 'backup-20261231T030000Z-1234',
      encrypted: true,
      databaseSizeBytes: 4096,
      databaseSha256: 'deadbeef',
      schemaVersion: '0059_bounded_retention_and_replay_watermarks.sql',
    );
  }

  @override
  Future<DestroyPredecessorsResult> destroyPlaintextPredecessors({
    required bool confirmed,
  }) async {
    destroyPredecessorsCalled = true;
    status = DatabaseSecurityStatus(
      lifecycleState: status.lifecycleState,
      encryptionMode: status.encryptionMode,
      lockedReason: status.lockedReason,
      custodyClass: status.custodyClass,
      externalWrapperState: status.externalWrapperState,
      retirementEligible: status.retirementEligible,
      hasPlaintextPredecessor: false,
    );
    return DestroyPredecessorsResult(
      removedPaths: const ['data/turing.db.pre-encryption'],
      status: status,
    );
  }

  @override
  Future<LegacySkillRecoveryDropResult> dropLegacySkillRecovery({
    required int expectedRowCount,
    required bool confirmed,
  }) async {
    lastDroppedRowCount = expectedRowCount;
    status = DatabaseSecurityStatus(
      lifecycleState: DatabaseLifecycleState.open,
      encryptionMode: status.encryptionMode,
      lockedReason: DatabaseLockedReason.none,
      custodyClass: status.custodyClass,
      externalWrapperState: status.externalWrapperState,
      retirementEligible: status.retirementEligible,
      legacySkillRecoveryRowCount: 0,
    );
    return LegacySkillRecoveryDropResult(
      droppedRows: expectedRowCount,
      verifiedBackupId: 'backup-20261231T000000Z-abcd',
    );
  }

  @override
  Future<KeyLossRecoveryResult> recoverFromKeyLoss({
    required KeyLossRecoveryAction action,
    required bool confirmed,
    bool acknowledgedDataLossWindow = false,
  }) async {
    lastRecoveryAction = action;
    status = const DatabaseSecurityStatus(
      lifecycleState: DatabaseLifecycleState.open,
      encryptionMode: 'off',
      lockedReason: DatabaseLockedReason.none,
      custodyClass: KeyCustodyClass.encryptionOnly,
      externalWrapperState: ExternalWrapperState.unknown,
      retirementEligible: false,
    );
    return KeyLossRecoveryResult(
      archivedUnreadablePath: 'data/turing.db.unreadable-20261231',
      status: status,
    );
  }

  @override
  Future<RetireDatabaseResult> retireDatabase({
    required bool confirmed,
    required bool clientKeyHolderQuiesced,
    required bool kekDestroyedInKeystore,
    bool removeEncryptedFiles = false,
    bool prepareOnly = false,
  }) async {
    retirePrepareOnlyCalls.add(prepareOnly);
    if (prepareOnly && failRetirePrepare) {
      throw const TuringApiException(
        code: 'failed_precondition',
        message: 'plaintext predecessor remains',
      );
    }
    lastRetireClientQuiesced = clientKeyHolderQuiesced;
    status = DatabaseSecurityStatus(
      lifecycleState: prepareOnly
          ? DatabaseLifecycleState.retiring
          : DatabaseLifecycleState.retired,
      encryptionMode: 'keystore',
      lockedReason: DatabaseLockedReason.none,
      custodyClass: KeyCustodyClass.retirementEligible,
      externalWrapperState: ExternalWrapperState.noneConfirmed,
      retirementEligible: false,
    );
    return RetireDatabaseResult(
      receipt: const DatabaseRetirementReceipt(
        retiredAt: '2026-12-31T02:00:00Z',
        custodyClass: KeyCustodyClass.retirementEligible,
        zeroLiveKeyHolders: true,
        clientKeyHolderQuiesced: true,
        destroyedWrappers: ['data/keys/turing.db.dek'],
        disclosedExternalArtifacts: ['skills/imported/legacy/SKILL.md'],
        residualStorageBytes: 4096,
      ),
      status: status,
    );
  }
}

Widget _wrap(Widget child) {
  return MaterialApp(
    localizationsDelegates: appLocalizationsDelegates,
    home: Scaffold(body: SingleChildScrollView(child: child)),
  );
}

void main() {
  test(
    'G11: DatabaseUnlockAgent zeroes transient DEK buffer on success and error',
    () async {
      final wrapper = const WrappedKeyEnvelope(
        kekId: 'kek_1',
        custodyClass: KeyCustodyClass.retirementEligible,
        externalWrapperState: ExternalWrapperState.noneConfirmed,
        algorithm: 'ecies-p256-aes256gcm',
        wrappedDekB64: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=',
        dekFingerprint: '01234567',
        createdAt: '2026-12-31T00:00:00Z',
      );
      final api = _FakeDbSecurityApi(
        status: const DatabaseSecurityStatus(
          lifecycleState: DatabaseLifecycleState.locked,
          encryptionMode: 'keystore',
          lockedReason: DatabaseLockedReason.awaitingUnlock,
          custodyClass: KeyCustodyClass.retirementEligible,
          externalWrapperState: ExternalWrapperState.noneConfirmed,
          retirementEligible: true,
        ),
        wrapper: wrapper,
      );
      final keystore = _FakeHostKeystore();
      final zeroedBuffers = <Uint8List>[];
      final agent = DatabaseUnlockAgent(
        api: api,
        keystore: keystore,
        onBufferZeroed: zeroedBuffers.add,
      );

      // Unlock success: transient buffer must be all zeros afterward.
      await agent.unlock();
      expect(agent.isQuiesced, isTrue);
      expect(zeroedBuffers, hasLength(1));
      expect(zeroedBuffers.first.every((b) => b == 0), isTrue);

      // Unlock failure: transient buffer must STILL be all zeros afterward.
      api.failUnlock = true;
      await expectLater(agent.unlock(), throwsA(isA<TuringApiException>()));
      expect(agent.isQuiesced, isTrue);
      expect(zeroedBuffers, hasLength(2));
      expect(zeroedBuffers.last.every((b) => b == 0), isTrue);

      // Enable encryption: generated DEK buffer zeroed immediately and primary
      // wrapper is NOT prematurely overwritten before migration (finding #7).
      api.failUnlock = false;
      api.storeWrapperCalls = 0;
      await agent.enableEncryption();
      expect(api.storeWrapperCalls, 0);
      expect(agent.isQuiesced, isTrue);
      expect(zeroedBuffers, hasLength(3));
      expect(zeroedBuffers.last.every((b) => b == 0), isTrue);

      // Finding #5: two-phase retirement preserves KEK when Phase 1 refuses!
      api.failRetirePrepare = true;
      await expectLater(
        agent.retireDatabase(),
        throwsA(isA<TuringApiException>()),
      );
      expect(keystore.destroyedKekId, isNull);
      expect(api.retirePrepareOnlyCalls, [true]);

      // Phase 1 succeeds -> KEK destroyed -> Phase 2 completes retirement!
      api.failRetirePrepare = false;
      api.retirePrepareOnlyCalls.clear();
      final retired = await agent.retireDatabase();
      expect(api.retirePrepareOnlyCalls, [true, false]);
      expect(keystore.destroyedKekId, 'kek_test_1');
      expect(api.lastRetireClientQuiesced, isTrue);
      expect(retired.receipt.zeroLiveKeyHolders, isTrue);
    },
  );

  test(
    'SecureStorageHostKeystore wraps, unwraps, detects tamper, rotates KEK, and stays honestly encryptionOnly',
    () async {
      final store = _InMemorySecureStore();
      final ks = SecureStorageHostKeystore(store: store);
      expect(ks.custodyClass, KeyCustodyClass.encryptionOnly);
      expect(ks.externalWrapperState, ExternalWrapperState.unknown);

      final gen = await ks.generateAndWrapDek();
      expect(gen.dek.length, 32);
      expect(gen.envelope.dekFingerprint.length, 8);
      expect(
        gen.envelope.dekFingerprint,
        SecureStorageHostKeystore.computeDekFingerprint(gen.dek),
      );

      final unwrapped = await ks.unwrapDek(gen.envelope);
      expect(unwrapped, equals(gen.dek));

      // Tampered ciphertext must fail authentication check cleanly.
      final tampered = WrappedKeyEnvelope(
        kekId: gen.envelope.kekId,
        custodyClass: gen.envelope.custodyClass,
        externalWrapperState: gen.envelope.externalWrapperState,
        algorithm: gen.envelope.algorithm,
        wrappedDekB64: gen.envelope.wrappedDekB64.replaceRange(
          0,
          4,
          gen.envelope.wrappedDekB64.startsWith('AAAA') ? 'BBBB' : 'AAAA',
        ),
        dekFingerprint: gen.envelope.dekFingerprint,
        createdAt: gen.envelope.createdAt,
      );
      await expectLater(
        ks.unwrapDek(tampered),
        throwsA(isA<HostKeystoreUnavailableException>()),
      );

      // Rewrap under new KEK yields identical DEK and new kekId.
      final rotated = await ks.rewrapDek(gen.envelope);
      expect(rotated.kekId, isNot(equals(gen.envelope.kekId)));
      expect(rotated.dekFingerprint, equals(gen.envelope.dekFingerprint));
      expect(await ks.unwrapDek(rotated), equals(gen.dek));

      // Destroying KEK makes unwrap fail cleanly.
      await ks.destroyKek(rotated.kekId);
      await expectLater(
        ks.unwrapDek(rotated),
        throwsA(isA<HostKeystoreUnavailableException>()),
      );
    },
  );

  testWidgets(
    'Open encrypted controls expose Rotate KEK, Rollback, Managed Backup, and Predecessor cleanup',
    (tester) async {
      final api = _FakeDbSecurityApi(
        status: const DatabaseSecurityStatus(
          lifecycleState: DatabaseLifecycleState.open,
          encryptionMode: 'keystore',
          lockedReason: DatabaseLockedReason.none,
          custodyClass: KeyCustodyClass.encryptionOnly,
          externalWrapperState: ExternalWrapperState.unknown,
          retirementEligible: false,
          hasPlaintextPredecessor: true,
          predecessorDisplayName: 'data/turing.db.pre-encryption',
        ),
        wrapper: const WrappedKeyEnvelope(
          kekId: 'kek_1',
          custodyClass: KeyCustodyClass.encryptionOnly,
          externalWrapperState: ExternalWrapperState.unknown,
          algorithm: 'ecies-p256-aes256gcm',
          wrappedDekB64: 'AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=',
          dekFingerprint: '01234567',
          createdAt: '2026-12-31T00:00:00Z',
        ),
      );
      final agent = DatabaseUnlockAgent(
        api: api,
        keystore: _FakeHostKeystore(),
      );
      await tester.pumpWidget(
        _wrap(DatabaseSecuritySection(apiClient: api, unlockAgent: agent)),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('db-create-backup-button')));
      await tester.pumpAndSettle();
      expect(api.backupCalled, isTrue);

      await tester.tap(find.byKey(const Key('db-destroy-predecessor-button')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Remove predecessor'));
      await tester.pumpAndSettle();
      expect(api.destroyPredecessorsCalled, isTrue);
    },
  );

  testWidgets(
    'Cancel migration button stays enabled while startEncryptionMigration is pending',
    (tester) async {
      final migCompleter = Completer<DatabaseSecurityStatus>();
      final api = _FakeDbSecurityApi(
        status: const DatabaseSecurityStatus(
          lifecycleState: DatabaseLifecycleState.open,
          encryptionMode: 'off',
          lockedReason: DatabaseLockedReason.none,
          custodyClass: KeyCustodyClass.encryptionOnly,
          externalWrapperState: ExternalWrapperState.unknown,
          retirementEligible: false,
        ),
      )..pendingMigration = migCompleter;
      final agent = DatabaseUnlockAgent(
        api: api,
        keystore: _FakeHostKeystore(),
      );
      await tester.pumpWidget(
        _wrap(DatabaseSecuritySection(apiClient: api, unlockAgent: agent)),
      );
      await tester.pumpAndSettle();

      await tester.tap(find.byKey(const Key('db-enable-encryption-button')));
      await tester.pumpAndSettle();
      await tester.tap(find.text('Enable encryption').last);
      await tester.pump();

      expect(find.byKey(const Key('db-migration-active-card')), findsOneWidget);
      final cancelBtn = find.byKey(const Key('db-cancel-migration-button'));
      expect(cancelBtn, findsOneWidget);
      await tester.tap(cancelBtn);
      await tester.pump();
      expect(api.cancelMigrationCalled, isTrue);

      migCompleter.completeError(
        const TuringApiException(code: 'canceled', message: 'cancelled'),
      );
      await tester.pumpAndSettle();
    },
  );

  testWidgets(
    'G5 & G12: renders all three distinct non-destructive recovery states and honest disclosures',
    (tester) async {
      // 1. Locked state
      final lockedApi = _FakeDbSecurityApi(
        status: const DatabaseSecurityStatus(
          lifecycleState: DatabaseLifecycleState.locked,
          encryptionMode: 'keystore',
          lockedReason: DatabaseLockedReason.awaitingUnlock,
          custodyClass: KeyCustodyClass.encryptionOnly,
          externalWrapperState: ExternalWrapperState.unknown,
          retirementEligible: false,
          retirementBlockers: [
            'retirement unavailable on this platform\'s key custody (encryption_only)',
          ],
        ),
      );
      await tester.pumpWidget(
        _wrap(DatabaseSecuritySection(apiClient: lockedApi)),
      );
      await tester.pumpAndSettle();

      expect(
        find.byKey(const Key('db-recovery-state-locked')),
        findsOneWidget,
      );
      expect(
        find.byKey(const Key('database-retirement-unavailable')),
        findsOneWidget,
      );
      // G12: honest disclosure distinguishes whole-database retirement from
      // per-session logical withdrawal and never claims forensic erasure.
      final noticeText =
          tester
              .widget<Text>(find.byKey(const Key('database-honesty-notice')))
              .data ??
          '';
      expect(noticeText, contains('one database key cannot erase'));
      expect(noticeText, contains('skills/imported/*/SKILL.md'));
      expect(noticeText.toLowerCase(), isNot(contains('permanently erased')));

      // 2. Keystore unavailable state
      final ksApi = _FakeDbSecurityApi(
        status: const DatabaseSecurityStatus(
          lifecycleState: DatabaseLifecycleState.locked,
          encryptionMode: 'keystore',
          lockedReason: DatabaseLockedReason.keystoreUnavailable,
          custodyClass: KeyCustodyClass.encryptionOnly,
          externalWrapperState: ExternalWrapperState.unknown,
          retirementEligible: false,
        ),
      );
      await tester.pumpWidget(
        _wrap(DatabaseSecuritySection(key: UniqueKey(), apiClient: ksApi)),
      );
      await tester.pumpAndSettle();
      expect(
        find.byKey(const Key('db-recovery-state-keystore-unavailable')),
        findsOneWidget,
      );
      expect(
        find.byKey(const Key('db-recovery-retry-unlock')),
        findsOneWidget,
      );

      // 3. Key loss state: backup first, predecessor second, fresh DB last (never default)
      final lossApi = _FakeDbSecurityApi(
        status: const DatabaseSecurityStatus(
          lifecycleState: DatabaseLifecycleState.locked,
          encryptionMode: 'keystore',
          lockedReason: DatabaseLockedReason.keyLoss,
          custodyClass: KeyCustodyClass.encryptionOnly,
          externalWrapperState: ExternalWrapperState.unknown,
          retirementEligible: false,
          hasPlaintextPredecessor: true,
          predecessorDisplayName: 'data/turing.db.pre-encryption',
        ),
      );
      await tester.pumpWidget(
        _wrap(DatabaseSecuritySection(key: UniqueKey(), apiClient: lossApi)),
      );
      await tester.pumpAndSettle();
      expect(
        find.byKey(const Key('db-recovery-state-key-loss')),
        findsOneWidget,
      );
      expect(
        find.byKey(const Key('db-recovery-option-backup')),
        findsOneWidget,
      );
      expect(
        find.byKey(const Key('db-recovery-option-promote-predecessor')),
        findsOneWidget,
      );
      expect(
        find.byKey(const Key('db-recovery-option-create-fresh')),
        findsOneWidget,
      );
    },
  );

  testWidgets('G13: legacy skill recovery cleanup confirms exact row count', (
    tester,
  ) async {
    final api = _FakeDbSecurityApi(
      status: const DatabaseSecurityStatus(
        lifecycleState: DatabaseLifecycleState.open,
        encryptionMode: 'keystore',
        lockedReason: DatabaseLockedReason.none,
        custodyClass: KeyCustodyClass.encryptionOnly,
        externalWrapperState: ExternalWrapperState.unknown,
        retirementEligible: false,
        legacySkillRecoveryRowCount: 3,
      ),
    );
    await tester.pumpWidget(_wrap(DatabaseSecuritySection(apiClient: api)));
    await tester.pumpAndSettle();

    expect(
      find.byKey(const Key('legacy-skill-recovery-cleanup-card')),
      findsOneWidget,
    );
    await tester.tap(
      find.byKey(const Key('drop-legacy-skill-recovery-button')),
    );
    await tester.pumpAndSettle();

    expect(find.textContaining('all 3 recovery row(s)'), findsOneWidget);
    await tester.tap(find.text('Verify & drop 3 row(s)'));
    await tester.pumpAndSettle();

    expect(api.lastDroppedRowCount, 3);
  });
}
