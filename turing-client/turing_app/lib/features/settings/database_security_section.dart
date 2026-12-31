import 'dart:async';

import 'package:material_ui/material_ui.dart';

import '../../constants/app_colors.dart';
import '../../models/database_security.dart';
import '../../networking/api_client.dart';
import '../../networking/database_unlock_agent.dart';

/// Database at-rest encryption, non-destructive key-loss recovery (G5),
/// in-process legacy skill recovery cleanup (G13), and fail-closed whole-database
/// cryptographic retirement UI (G11/G12).
///
/// Product text requirements (TUR-022 G12):
/// - Clearly distinguishes whole-database cryptographic retirement from
///   per-session logical withdrawal (TUR-004).
/// - Explicitly discloses separately governed `skills/imported/*/SKILL.md`
///   files, sandbox artifacts, session/memory exports, and user-created copies.
/// - Never claims forensic erasure or "permanently erased".
class DatabaseSecuritySection extends StatefulWidget {
  const DatabaseSecuritySection({
    super.key,
    required this.apiClient,
    this.unlockAgent,
  });

  final TuringApi apiClient;
  final DatabaseUnlockAgent? unlockAgent;

  @override
  State<DatabaseSecuritySection> createState() =>
      _DatabaseSecuritySectionState();
}

class _DatabaseSecuritySectionState extends State<DatabaseSecuritySection> {
  DatabaseSecurityStatus? _status;
  DatabaseRetirementReceipt? _receipt;
  Object? _error;
  bool _loading = true;
  bool _unsupported = false;
  bool _busy = false;
  bool _migrating = false;
  bool _cancelling = false;
  Timer? _migrationPollTimer;
  String? _actionMessage;

  @override
  void initState() {
    super.initState();
    _load();
  }

  @override
  void dispose() {
    _migrationPollTimer?.cancel();
    super.dispose();
  }

  void _startMigrationPolling() {
    _migrationPollTimer?.cancel();
    _migrationPollTimer = Timer.periodic(
      const Duration(milliseconds: 500),
      (_) async {
        if (!mounted || !_migrating) return;
        try {
          final polled = await widget.apiClient.getDatabaseSecurityStatus();
          if (!mounted || !_migrating) return;
          setState(() => _status = polled);
        } catch (_) {
          // Ignore transient polling failures while migration runs.
        }
      },
    );
  }

  void _stopMigrationPolling() {
    _migrationPollTimer?.cancel();
    _migrationPollTimer = null;
  }

  Future<void> _load() async {
    setState(() {
      _loading = true;
      _error = null;
      _unsupported = false;
    });
    try {
      final status = await widget.apiClient.getDatabaseSecurityStatus();
      if (!mounted) return;
      setState(() {
        _status = status;
        _loading = false;
      });
    } on TuringApiException catch (err) {
      if (!mounted) return;
      if (err.code == 'database_security_unsupported' ||
          err.code == 'unimplemented') {
        setState(() {
          _unsupported = true;
          _loading = false;
        });
        return;
      }
      setState(() {
        _error = err;
        _loading = false;
      });
    } catch (err) {
      if (!mounted) return;
      setState(() {
        _error = err;
        _loading = false;
      });
    }
  }

  Future<void> _handleUnlock() async {
    final agent = widget.unlockAgent;
    if (agent == null || _busy) return;
    setState(() {
      _busy = true;
      _actionMessage = null;
    });
    try {
      final next = await agent.unlock();
      if (!mounted) return;
      setState(() {
        _status = next;
        _actionMessage = 'Database unlocked.';
      });
    } on HostKeystoreUnavailableException catch (err) {
      if (!mounted) return;
      setState(() {
        _status = _status == null
            ? null
            : DatabaseSecurityStatus(
                lifecycleState: _status!.lifecycleState,
                encryptionMode: _status!.encryptionMode,
                lockedReason: DatabaseLockedReason.keystoreUnavailable,
                custodyClass: _status!.custodyClass,
                externalWrapperState: _status!.externalWrapperState,
                retirementEligible: _status!.retirementEligible,
                retirementBlockers: _status!.retirementBlockers,
                hasPlaintextPredecessor: _status!.hasPlaintextPredecessor,
                predecessorDisplayName: _status!.predecessorDisplayName,
                cipherVersion: _status!.cipherVersion,
                migrationProgress: _status!.migrationProgress,
                legacySkillRecoveryRowCount:
                    _status!.legacySkillRecoveryRowCount,
                lockedAutomationFailures: _status!.lockedAutomationFailures,
                honestyNotice: _status!.honestyNotice,
              );
        _actionMessage = 'Host keystore unavailable: ${err.message}';
      });
    } catch (err) {
      if (!mounted) return;
      setState(() => _actionMessage = 'Unlock failed: $err');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _handleRecoverKeyLoss(KeyLossRecoveryAction action) async {
    if (_busy) return;
    final isPromote = action == KeyLossRecoveryAction.promotePredecessor;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(
          isPromote
              ? 'Promote retained plaintext predecessor?'
              : 'Create a new database?',
        ),
        content: Text(
          isPromote
              ? 'Everything written since encryption was enabled is absent '
                    'from the retained plaintext predecessor and will be lost. '
                    'The unreadable encrypted database will be renamed aside, '
                    'not deleted.'
              : 'This starts a fresh empty database. The unreadable encrypted '
                    'database will be renamed aside, never deleted.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(ctx).pop(true),
            child: Text(isPromote ? 'Promote predecessor' : 'Create new database'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;

    setState(() {
      _busy = true;
      _actionMessage = null;
    });
    try {
      final result = await widget.apiClient.recoverFromKeyLoss(
        action: action,
        confirmed: true,
        acknowledgedDataLossWindow: isPromote,
      );
      if (!mounted) return;
      setState(() {
        _status = result.status;
        _actionMessage = result.archivedUnreadablePath.isNotEmpty
            ? 'Recovered. Unreadable file preserved at ${result.archivedUnreadablePath}.'
            : 'Recovery completed.';
      });
    } catch (err) {
      if (!mounted) return;
      setState(() => _actionMessage = 'Recovery failed: $err');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _handleDropLegacySkillRecovery(int rowCount) async {
    if (_busy || rowCount <= 0) return;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Drop legacy skill recovery table?'),
        content: Text(
          'This verifies a fresh managed backup and checks all $rowCount '
          'recovery row(s) byte-for-byte against skills/imported/*/SKILL.md '
          'before dropping legacy_skill_export_recovery. Exported files on '
          'disk remain untouched.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(ctx).pop(true),
            child: Text('Verify & drop $rowCount row(s)'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;

    setState(() {
      _busy = true;
      _actionMessage = null;
    });
    try {
      final result = await widget.apiClient.dropLegacySkillRecovery(
        expectedRowCount: rowCount,
        confirmed: true,
      );
      if (!mounted) return;
      setState(() {
        _actionMessage =
            'Dropped ${result.droppedRows} verified recovery row(s) '
            '(backup ${result.verifiedBackupId}).';
      });
      await _load();
    } catch (err) {
      if (!mounted) return;
      setState(() => _actionMessage = 'Cleanup refused: $err');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _handleEnableEncryption() async {
    final agent = widget.unlockAgent;
    if (agent == null || _busy) return;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Enable database encryption?'),
        content: const Text(
          'This copies your managed SQLite database into a SQLCipher-encrypted '
          'file using a key wrapped in your host OS keystore, then verifies '
          'and swaps it atomically. A plaintext predecessor is retained until '
          'you explicitly remove it.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(ctx).pop(true),
            child: const Text('Enable encryption'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    setState(() {
      _migrating = true;
      _actionMessage = null;
    });
    _startMigrationPolling();
    try {
      final next = await agent.enableEncryption();
      if (!mounted) return;
      setState(() {
        _status = next;
        _actionMessage = 'Database encrypted and verified.';
      });
    } catch (err) {
      if (!mounted) return;
      setState(() => _actionMessage = 'Encryption failed: $err');
    } finally {
      _stopMigrationPolling();
      if (mounted) setState(() => _migrating = false);
    }
  }

  Future<void> _handleRotateKek() async {
    final agent = widget.unlockAgent;
    if (agent == null || _busy) return;
    setState(() {
      _busy = true;
      _actionMessage = null;
    });
    try {
      await agent.rotateKek();
      if (!mounted) return;
      setState(() {
        _actionMessage = 'Wrapping key (KEK) rotated without rewriting database.';
      });
      await _load();
    } catch (err) {
      if (!mounted) return;
      setState(() => _actionMessage = 'KEK rotation failed: $err');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _handleRollbackToPlaintext() async {
    if (_busy) return;
    var ackBackups = false;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) => AlertDialog(
          title: const Text('Roll back database to plaintext?'),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const Text(
                'This stages an unencrypted copy of your database, verifies '
                'row counts and integrity, and atomically swaps back to '
                'plaintext mode. Existing encrypted backups remain bound to '
                'their previous key.',
              ),
              const SizedBox(height: 8),
              CheckboxListTile(
                contentPadding: EdgeInsets.zero,
                value: ackBackups,
                onChanged: (v) => setDialogState(() => ackBackups = v ?? false),
                title: const Text(
                  'I understand existing encrypted backups stay bound to the old key',
                  style: TextStyle(fontSize: 12),
                ),
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.of(ctx).pop(false),
              child: const Text('Cancel'),
            ),
            FilledButton(
              onPressed: () => Navigator.of(ctx).pop(true),
              child: const Text('Roll back to plaintext'),
            ),
          ],
        ),
      ),
    );
    if (confirmed != true || !mounted) return;
    setState(() {
      _migrating = true;
      _actionMessage = null;
    });
    _startMigrationPolling();
    try {
      final next = await widget.apiClient.startEncryptionMigration(
        direction: EncryptionMigrationDirection.rollback,
        acknowledgeExistingEncryptedBackups: ackBackups,
      );
      if (!mounted) return;
      setState(() {
        _status = next;
        _actionMessage = 'Rolled back database to plaintext.';
      });
    } catch (err) {
      if (!mounted) return;
      setState(() => _actionMessage = 'Rollback failed: $err');
    } finally {
      _stopMigrationPolling();
      if (mounted) setState(() => _migrating = false);
    }
  }

  Future<void> _handleCancelMigration() async {
    if (_cancelling) return;
    setState(() {
      _cancelling = true;
      _actionMessage = null;
    });
    try {
      final next = await widget.apiClient.cancelEncryptionMigration();
      if (!mounted) return;
      setState(() {
        _status = next;
        _actionMessage = 'Migration cancelled; original database preserved.';
      });
    } catch (err) {
      if (!mounted) return;
      setState(() => _actionMessage = 'Cancel failed: $err');
    } finally {
      if (mounted) setState(() => _cancelling = false);
    }
  }

  Future<void> _handleCreateManagedBackup() async {
    if (_busy) return;
    setState(() {
      _busy = true;
      _actionMessage = null;
    });
    try {
      final res = await widget.apiClient.createManagedBackup();
      if (!mounted) return;
      setState(() {
        _actionMessage =
            'Created ${res.encrypted ? "encrypted" : "plaintext"} backup '
            '${res.backupId}.';
      });
    } catch (err) {
      if (!mounted) return;
      setState(() => _actionMessage = 'Backup failed: $err');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _handleDestroyPlaintextPredecessors() async {
    if (_busy) return;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Remove legacy plaintext predecessor?'),
        content: const Text(
          'This removes retained plaintext predecessor files '
          '(turing.db.pre-encryption*) now that your live database is '
          'encrypted and verified. Make sure you have a verified encrypted '
          'backup first.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(ctx).pop(true),
            child: const Text('Remove predecessor'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;
    setState(() {
      _busy = true;
      _actionMessage = null;
    });
    try {
      final res = await widget.apiClient.destroyPlaintextPredecessors(
        confirmed: true,
      );
      if (!mounted) return;
      setState(() {
        _status = res.status;
        _actionMessage =
            'Removed ${res.removedPaths.length} plaintext predecessor file(s).';
      });
    } catch (err) {
      if (!mounted) return;
      setState(() => _actionMessage = 'Predecessor removal refused: $err');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _handleRetireDatabase() async {
    final agent = widget.unlockAgent;
    if (agent == null || _busy) return;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('Retire entire managed database?'),
        content: const Text(
          'Whole-database cryptographic retirement destroys every managed key '
          'wrapper and the hardware-bound keystore key so managed database '
          'files and managed backups become unreadable. This does not erase '
          'individual sessions selectively, does not perform forensic media '
          'wiping, and does not withdraw separately governed '
          'skills/imported/*/SKILL.md files, sandbox files, exports, or '
          'user-created copies.',
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(ctx).pop(false),
            child: const Text('Cancel'),
          ),
          FilledButton(
            onPressed: () => Navigator.of(ctx).pop(true),
            child: const Text('Retire database'),
          ),
        ],
      ),
    );
    if (confirmed != true || !mounted) return;

    setState(() {
      _busy = true;
      _actionMessage = null;
    });
    try {
      final result = await agent.retireDatabase();
      if (!mounted) return;
      setState(() {
        _status = result.status;
        _receipt = result.receipt;
        _actionMessage = 'Cryptographic database retirement completed.';
      });
    } catch (err) {
      if (!mounted) return;
      setState(() => _actionMessage = 'Retirement refused: $err');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    if (_unsupported) {
      return const SizedBox.shrink();
    }
    final palette = AppColors.of(context);
    final status = _status;

    return Container(
      key: const Key('database-security-section'),
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: palette.surface,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: palette.border, width: 1.25),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(Icons.lock_outline, size: 16, color: palette.violet),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  'Database Encryption & Retirement',
                  style: TextStyle(
                    fontSize: 14.5,
                    fontWeight: FontWeight.w600,
                    color: palette.text,
                  ),
                ),
              ),
              IconButton(
                onPressed: _loading ? null : _load,
                icon: const Icon(Icons.refresh, size: 18),
                tooltip: 'Refresh database security status',
              ),
            ],
          ),
          const SizedBox(height: 8),
          if (_loading)
            const Padding(
              padding: EdgeInsets.symmetric(vertical: 8),
              child: LinearProgressIndicator(),
            )
          else if (_error != null)
            Text(
              'Could not load database security status: $_error',
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            )
          else if (status != null) ...[
            Text(
              'State: ${status.lifecycleState.name} · '
              'Mode: ${status.encryptionMode} · '
              'Custody: ${status.custodyClass == KeyCustodyClass.retirementEligible ? "retirement-eligible" : "encryption-only"}'
              '${status.cipherVersion.isNotEmpty ? " · SQLCipher ${status.cipherVersion}" : ""}',
              style: TextStyle(fontSize: 12, color: palette.textMuted),
            ),
            if (_actionMessage != null) ...[
              const SizedBox(height: 8),
              Text(
                _actionMessage!,
                style: TextStyle(
                  fontSize: 12,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
            ],
            if (status.lifecycleState == DatabaseLifecycleState.locked) ...[
              const SizedBox(height: 12),
              _buildLockedRecoveryCard(palette, status),
            ],
            if (_migrating ||
                status.lifecycleState == DatabaseLifecycleState.migrating) ...[
              const SizedBox(height: 12),
              Container(
                key: const Key('db-migration-active-card'),
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: palette.border),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Encryption migration in progress',
                      style: TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                    if (status.migrationProgress != null) ...[
                      const SizedBox(height: 4),
                      Text(
                        'Table: ${status.migrationProgress!.currentTable} · '
                        '${status.migrationProgress!.tablesCompleted}/${status.migrationProgress!.tablesTotal} tables · '
                        '${status.migrationProgress!.rowsCopied} rows',
                        style: TextStyle(
                          fontSize: 11.5,
                          color: palette.textMuted,
                        ),
                      ),
                    ],
                    const SizedBox(height: 8),
                    OutlinedButton(
                      key: const Key('db-cancel-migration-button'),
                      onPressed: _cancelling ? null : _handleCancelMigration,
                      child: const Text('Cancel migration'),
                    ),
                  ],
                ),
              ),
            ],
            if (!_migrating &&
                status.lifecycleState == DatabaseLifecycleState.open) ...[
              const SizedBox(height: 12),
              Wrap(
                spacing: 8,
                runSpacing: 8,
                children: [
                  if (status.encryptionMode == 'off' ||
                      status.encryptionMode ==
                          'plaintext_pending_encryption') ...[
                    FilledButton(
                      key: const Key('db-enable-encryption-button'),
                      onPressed: _busy || widget.unlockAgent == null
                          ? null
                          : _handleEnableEncryption,
                      child: const Text('Enable encryption'),
                    ),
                  ] else ...[
                    OutlinedButton(
                      key: const Key('db-rotate-kek-button'),
                      onPressed: _busy || widget.unlockAgent == null
                          ? null
                          : _handleRotateKek,
                      child: const Text('Rotate KEK'),
                    ),
                    OutlinedButton(
                      key: const Key('db-rollback-plaintext-button'),
                      onPressed: _busy ? null : _handleRollbackToPlaintext,
                      child: const Text('Roll back to plaintext'),
                    ),
                  ],
                  OutlinedButton(
                    key: const Key('db-create-backup-button'),
                    onPressed: _busy ? null : _handleCreateManagedBackup,
                    child: const Text('Create managed backup'),
                  ),
                  if (status.hasPlaintextPredecessor)
                    OutlinedButton(
                      key: const Key('db-destroy-predecessor-button'),
                      onPressed: _busy
                          ? null
                          : _handleDestroyPlaintextPredecessors,
                      child: const Text('Remove plaintext predecessor'),
                    ),
                ],
              ),
            ],
            if (status.legacySkillRecoveryRowCount > 0 &&
                status.lifecycleState == DatabaseLifecycleState.open) ...[
              const SizedBox(height: 12),
              Container(
                key: const Key('legacy-skill-recovery-cleanup-card'),
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: palette.border),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Legacy skill recovery table '
                      '(${status.legacySkillRecoveryRowCount} row(s))',
                      style: TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                    const SizedBox(height: 4),
                    Text(
                      'Drop in-process after verifying a fresh backup and '
                      'byte-identical skills/imported/*/SKILL.md files.',
                      style: TextStyle(fontSize: 11.5, color: palette.textMuted),
                    ),
                    const SizedBox(height: 8),
                    OutlinedButton(
                      key: const Key('drop-legacy-skill-recovery-button'),
                      onPressed: _busy
                          ? null
                          : () => _handleDropLegacySkillRecovery(
                              status.legacySkillRecoveryRowCount,
                            ),
                      child: const Text('Verify & drop recovery table'),
                    ),
                  ],
                ),
              ),
            ],
            const SizedBox(height: 12),
            _buildRetirementCard(palette, status),
            if (_receipt != null) ...[
              const SizedBox(height: 12),
              Container(
                key: const Key('database-retirement-receipt'),
                padding: const EdgeInsets.all(12),
                decoration: BoxDecoration(
                  color: palette.raised,
                  borderRadius: BorderRadius.circular(10),
                  border: Border.all(color: palette.border),
                ),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      'Retirement receipt (${_receipt!.retiredAt})',
                      style: TextStyle(
                        fontSize: 12.5,
                        fontWeight: FontWeight.w600,
                        color: palette.text,
                      ),
                    ),
                    const SizedBox(height: 4),
                    Text(
                      'Zero live key holders confirmed: '
                      '${_receipt!.zeroLiveKeyHolders ? "yes" : "no"} · '
                      'Destroyed wrappers: ${_receipt!.destroyedWrappers.length} · '
                      'Residual storage bytes: ${_receipt!.residualStorageBytes}',
                      style: TextStyle(fontSize: 11.5, color: palette.textMuted),
                    ),
                    if (_receipt!.disclosedExternalArtifacts.isNotEmpty) ...[
                      const SizedBox(height: 4),
                      Text(
                        'Disclosed (not retired): '
                        '${_receipt!.disclosedExternalArtifacts.join(", ")}',
                        style: TextStyle(
                          fontSize: 11.5,
                          color: palette.textMuted,
                        ),
                      ),
                    ],
                  ],
                ),
              ),
            ],
          ],
        ],
      ),
    );
  }

  /// Renders the three distinct, non-destructive recovery states mandated by
  /// TUR-022 gate G5: locked, keystore unavailable, and key loss.
  Widget _buildLockedRecoveryCard(
    AppPalette palette,
    DatabaseSecurityStatus status,
  ) {
    switch (status.lockedReason) {
      case DatabaseLockedReason.keystoreUnavailable:
        return Container(
          key: const Key('db-recovery-state-keystore-unavailable'),
          padding: const EdgeInsets.all(12),
          decoration: BoxDecoration(
            color: palette.raised,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: palette.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                'Keystore unavailable',
                style: TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 4),
              Text(
                'The wrapped database key is present, but the host OS keystore '
                'could not unwrap it. Unlock your host keychain or grant '
                'access, then retry. Your database file has not been modified.',
                style: TextStyle(fontSize: 12, color: palette.textMuted),
              ),
              const SizedBox(height: 8),
              FilledButton(
                key: const Key('db-recovery-retry-unlock'),
                onPressed: _busy || widget.unlockAgent == null
                    ? null
                    : _handleUnlock,
                child: const Text('Retry unlock'),
              ),
            ],
          ),
        );

      case DatabaseLockedReason.keyLoss:
      case DatabaseLockedReason.wrapperCorrupt:
        return Container(
          key: const Key('db-recovery-state-key-loss'),
          padding: const EdgeInsets.all(12),
          decoration: BoxDecoration(
            color: palette.raised,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: palette.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                'Database key unavailable (key loss)',
                style: TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 4),
              Text(
                'The encrypted database cannot be opened because its key '
                'wrapper is missing or corrupt, or the keystore key was '
                'destroyed. Nothing has been deleted or recreated. Choose an '
                'explicit recovery path in order:',
                style: TextStyle(fontSize: 12, color: palette.textMuted),
              ),
              const SizedBox(height: 8),
              Text(
                '1. Restore from a managed backup (if you have a plaintext '
                'backup or a separately saved database key for an encrypted '
                'backup): stop Turing and run ./turing restore --yes '
                '<backup-id> (adding --key-stdin for encrypted backups) in '
                'turing-backend.',
                key: const Key('db-recovery-option-backup'),
                style: TextStyle(fontSize: 12, color: palette.text),
              ),
              if (status.hasPlaintextPredecessor) ...[
                const SizedBox(height: 8),
                Text(
                  '2. Last resort: promote retained plaintext predecessor '
                  '(${status.predecessorDisplayName}). Everything written '
                  'since the encryption swap is absent from this predecessor.',
                  style: TextStyle(fontSize: 12, color: palette.textMuted),
                ),
                const SizedBox(height: 4),
                OutlinedButton(
                  key: const Key('db-recovery-option-promote-predecessor'),
                  onPressed: _busy
                      ? null
                      : () => _handleRecoverKeyLoss(
                          KeyLossRecoveryAction.promotePredecessor,
                        ),
                  child: const Text('Promote plaintext predecessor'),
                ),
              ],
              const SizedBox(height: 8),
              Text(
                '${status.hasPlaintextPredecessor ? "3" : "2"}. Last resort '
                '(never default): create a new database. The unreadable '
                'encrypted file is renamed aside, never deleted.',
                style: TextStyle(fontSize: 12, color: palette.textMuted),
              ),
              const SizedBox(height: 4),
              OutlinedButton(
                key: const Key('db-recovery-option-create-fresh'),
                onPressed: _busy
                    ? null
                    : () => _handleRecoverKeyLoss(
                        KeyLossRecoveryAction.createFreshDatabase,
                      ),
                child: const Text('Create new database (rename unreadable aside)'),
              ),
            ],
          ),
        );

      default:
        return Container(
          key: const Key('db-recovery-state-locked'),
          padding: const EdgeInsets.all(12),
          decoration: BoxDecoration(
            color: palette.raised,
            borderRadius: BorderRadius.circular(10),
            border: Border.all(color: palette.border),
          ),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                'Database locked',
                style: TextStyle(
                  fontSize: 13,
                  fontWeight: FontWeight.w600,
                  color: palette.text,
                ),
              ),
              const SizedBox(height: 4),
              Text(
                status.lockedReason == DatabaseLockedReason.wrongKey
                    ? 'The supplied database key was rejected. The database '
                          'file was not modified.'
                    : 'Your encrypted database is locked. Unlock it using your '
                          'host keystore to resume normal operation.',
                style: TextStyle(fontSize: 12, color: palette.textMuted),
              ),
              const SizedBox(height: 8),
              FilledButton(
                key: const Key('db-recovery-unlock-button'),
                onPressed: _busy || widget.unlockAgent == null
                    ? null
                    : _handleUnlock,
                child: const Text('Unlock database'),
              ),
            ],
          ),
        );
    }
  }

  Widget _buildRetirementCard(
    AppPalette palette,
    DatabaseSecurityStatus status,
  ) {
    final eligible = status.retirementEligible;
    return Container(
      key: const Key('database-retirement-card'),
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: palette.raised,
        borderRadius: BorderRadius.circular(10),
        border: Border.all(color: palette.border),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            'Whole-database cryptographic retirement',
            style: TextStyle(
              fontSize: 12.5,
              fontWeight: FontWeight.w600,
              color: palette.text,
            ),
          ),
          const SizedBox(height: 4),
          Text(
            status.honestyNotice,
            key: const Key('database-honesty-notice'),
            style: TextStyle(fontSize: 11.5, color: palette.textMuted),
          ),
          if (!eligible) ...[
            const SizedBox(height: 8),
            Text(
              status.custodyClass != KeyCustodyClass.retirementEligible
                  ? 'Retirement unavailable on this platform\'s key custody.'
                  : 'Retirement is currently blocked:',
              key: const Key('database-retirement-unavailable'),
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w600,
                color: palette.text,
              ),
            ),
            for (final blocker in status.retirementBlockers)
              Padding(
                padding: const EdgeInsets.only(top: 2),
                child: Text(
                  '• $blocker',
                  style: TextStyle(fontSize: 11.5, color: palette.textMuted),
                ),
              ),
          ] else ...[
            const SizedBox(height: 8),
            OutlinedButton(
              key: const Key('database-retire-button'),
              onPressed: _busy || widget.unlockAgent == null
                  ? null
                  : _handleRetireDatabase,
              child: const Text('Retire managed database'),
            ),
          ],
        ],
      ),
    );
  }
}
