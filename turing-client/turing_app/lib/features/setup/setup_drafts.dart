import 'package:flutter/foundation.dart';

import '../../networking/api_client.dart';
import '../../networking/blind_relay_crypto.dart';
import '../../networking/tls_config.dart';

/// Active first-run connection path preserved across viewport width,
/// orientation, and foldable posture transitions.
enum SetupPath { direct, pair, relay }

/// Teardown-safe listener mixin for lifted setup drafts shared between
/// [SetupFlowScreen] and sibling [Navigator] modal routes whose unmount order
/// may trail [SetupFlowScreen.dispose].
mixin _SafeDraftListenable {
  final List<VoidCallback> _listeners = <VoidCallback>[];
  bool _closed = false;

  void addListener(VoidCallback listener) {
    if (_closed || _listeners.contains(listener)) return;
    _listeners.add(listener);
  }

  void removeListener(VoidCallback listener) {
    _listeners.remove(listener);
  }

  /// Notifies attached form views after a state mutation.
  void notifyChanged() {
    if (_closed || _listeners.isEmpty) return;
    for (final listener in List<VoidCallback>.of(_listeners)) {
      listener();
    }
  }

  void _markClosed() {
    _closed = true;
    _listeners.clear();
  }
}

/// Single-source-of-truth unsubmitted draft state for [SetupConnectionForm] /
/// [SetupConnectionScreen], owned by [SetupFlowScreen] (or locally by the form
/// when standalone) so crossing `840dp` or folding/unfolding never drops typed
/// credentials, TLS pins, disclosure state, or connection probe results.
///
/// Each mounted form owns its own [TextEditingController] instances so a
/// popping sibling [Navigator] route never reads a controller disposed by
/// [SetupFlowScreen].
class SetupDirectDraft with _SafeDraftListenable {
  String backendUrl = '';
  bool backendUrlInitialized = false;
  bool userEditedUrl = false;

  String apiKey = '';
  bool obscureApiKey = true;

  String tlsFingerprint = '';
  String tlsCaPem = '';
  bool tlsInitialized = false;
  bool userEditedTls = false;
  bool userToggledTls = false;
  bool tlsExpanded = false;

  BackendHealth? healthResult;
  String? healthError;
  String? formError;

  /// Populates saved storage defaults without clobbering fields the user has
  /// already edited or reopening a TLS section the user explicitly collapsed.
  void hydrateSaved({
    String? backendUrl,
    TuringTlsConfig? tlsConfig,
  }) {
    if (_closed) return;
    var changed = false;
    final trimmedUrl = backendUrl?.trim() ?? '';
    if (!userEditedUrl && trimmedUrl.isNotEmpty) {
      if (this.backendUrl != trimmedUrl || !backendUrlInitialized) {
        this.backendUrl = trimmedUrl;
        backendUrlInitialized = true;
        changed = true;
      }
    }
    if (!userEditedTls && tlsConfig != null) {
      final pin = tlsConfig.certificateFingerprintSha256 ?? '';
      final pem = tlsConfig.trustedCaPem ?? '';
      final hasTls = pin.trim().isNotEmpty || pem.trim().isNotEmpty;
      final textChanged = tlsFingerprint != pin || tlsCaPem != pem;
      final shouldExpand = !tlsInitialized && !userToggledTls && hasTls;
      if (textChanged || !tlsInitialized || shouldExpand) {
        tlsFingerprint = pin;
        tlsCaPem = pem;
        if (!userToggledTls) {
          tlsExpanded = hasTls;
        }
        tlsInitialized = true;
        changed = true;
      }
    }
    if (changed) {
      notifyChanged();
    }
  }

  /// Clears sensitive draft credentials once setup completes or is closed.
  void clearSensitive() {
    backendUrl = '';
    backendUrlInitialized = false;
    userEditedUrl = false;
    apiKey = '';
    obscureApiKey = true;
    tlsFingerprint = '';
    tlsCaPem = '';
    tlsInitialized = false;
    userEditedTls = false;
    userToggledTls = false;
    tlsExpanded = false;
    healthResult = null;
    healthError = null;
    formError = null;
  }

  /// Detaches listeners and wipes sensitive draft fields on teardown.
  void close() {
    _markClosed();
    clearSensitive();
  }
}

/// Single-source-of-truth unsubmitted draft state for [DevicePairingDialog],
/// owned by [SetupFlowScreen] (or locally by the dialog when standalone) so
/// pasted bundles, device name edits, manual challenge fields, disclosure
/// states, and TLS pins survive `< 840dp` ↔ `>= 840dp` and foldable posture
/// transitions.
class SetupPairingDraft with _SafeDraftListenable {
  String bundle = '';
  String backendUrl = '';
  bool backendUrlInitialized = false;
  bool userEditedUrl = false;

  String displayName = '';
  bool displayNameInitialized = false;
  bool deviceNameEditedByUser = false;

  String challengeId = '';
  String pairingCode = '';
  String challengeNonce = '';

  String tlsFingerprint = '';
  String tlsCaPem = '';
  bool tlsInitialized = false;
  bool userEditedTls = false;
  bool userToggledTls = false;

  bool obscureCode = true;
  bool manualExpanded = false;
  bool tlsExpanded = false;
  bool bundleLoaded = false;
  bool needsDedicatedHubUrl = false;
  String? error;
  String? bundleFeedback;
  BlindRelayPublicIdentity? detectedRelayHubBundle;

  /// Populates saved storage defaults without clobbering fields the user has
  /// already edited or reopening a TLS section the user explicitly collapsed.
  void hydrateSaved({
    String? backendUrl,
    TuringTlsConfig? tlsConfig,
  }) {
    if (_closed) return;
    var changed = false;
    final trimmedUrl = backendUrl?.trim() ?? '';
    if (!userEditedUrl && trimmedUrl.isNotEmpty) {
      if (this.backendUrl != trimmedUrl || !backendUrlInitialized) {
        this.backendUrl = trimmedUrl;
        backendUrlInitialized = true;
        if (bundleLoaded) {
          needsDedicatedHubUrl = false;
        }
        changed = true;
      }
    }
    if (!userEditedTls && tlsConfig != null) {
      final pin = tlsConfig.certificateFingerprintSha256 ?? '';
      final pem = tlsConfig.trustedCaPem ?? '';
      final hasTls = pin.trim().isNotEmpty || pem.trim().isNotEmpty;
      final textChanged = tlsFingerprint != pin || tlsCaPem != pem;
      final shouldExpand = !tlsInitialized && !userToggledTls && hasTls;
      if (textChanged || !tlsInitialized || shouldExpand) {
        tlsFingerprint = pin;
        tlsCaPem = pem;
        if (!userToggledTls) {
          tlsExpanded = hasTls;
        }
        tlsInitialized = true;
        changed = true;
      }
    }
    if (changed) {
      notifyChanged();
    }
  }

  /// Clears sensitive pairing fields once setup completes or is closed.
  void clearSensitive() {
    bundle = '';
    backendUrl = '';
    backendUrlInitialized = false;
    userEditedUrl = false;
    displayName = '';
    displayNameInitialized = false;
    deviceNameEditedByUser = false;
    challengeId = '';
    pairingCode = '';
    challengeNonce = '';
    tlsFingerprint = '';
    tlsCaPem = '';
    tlsInitialized = false;
    userEditedTls = false;
    userToggledTls = false;
    obscureCode = true;
    manualExpanded = false;
    tlsExpanded = false;
    bundleLoaded = false;
    needsDedicatedHubUrl = false;
    error = null;
    bundleFeedback = null;
    detectedRelayHubBundle = null;
  }

  /// Detaches listeners and wipes sensitive draft fields on teardown.
  void close() {
    _markClosed();
    clearSensitive();
  }
}
