// ignore_for_file: deprecated_member_use
import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'app_localizations_en.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of AppLocalizations
/// returned by `AppLocalizations.of(context)`.
///
/// Applications need to include `AppLocalizations.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'generated/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: AppLocalizations.localizationsDelegates,
///   supportedLocales: AppLocalizations.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the AppLocalizations.supportedLocales
/// property.
abstract class AppLocalizations {
  AppLocalizations(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static AppLocalizations of(BuildContext context) {
    return Localizations.of<AppLocalizations>(context, AppLocalizations)!;
  }

  static const LocalizationsDelegate<AppLocalizations> delegate =
      _AppLocalizationsDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegate, GlobalCupertinoLocalizations.delegate,
  /// and GlobalWidgetsLocalizations.delegate.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        GlobalMaterialLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[Locale('en')];

  /// No description provided for @approvalRequested.
  ///
  /// In en, this message translates to:
  /// **'Approval requested: {tool}'**
  String approvalRequested(String tool);

  /// No description provided for @approvalRequestedBy.
  ///
  /// In en, this message translates to:
  /// **'{requester} wants to use {tool}'**
  String approvalRequestedBy(String requester, String tool);

  /// No description provided for @approvalLoading.
  ///
  /// In en, this message translates to:
  /// **'Loading approval preview'**
  String get approvalLoading;

  /// No description provided for @approvalUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Preview unavailable. Retry or deny this request.'**
  String get approvalUnavailable;

  /// No description provided for @approvalReviewInstructions.
  ///
  /// In en, this message translates to:
  /// **'Review the complete change below. Scroll to inspect all content.'**
  String get approvalReviewInstructions;

  /// No description provided for @approvalUnsupported.
  ///
  /// In en, this message translates to:
  /// **'Structured arguments only. This service cannot preview third-party effects.'**
  String get approvalUnsupported;

  /// No description provided for @approvalRedacted.
  ///
  /// In en, this message translates to:
  /// **'Sensitive content is redacted. This file change cannot be approved here.'**
  String get approvalRedacted;

  /// No description provided for @approvalOversized.
  ///
  /// In en, this message translates to:
  /// **'Content exceeds the preview limits. No partial preview can authorize this file change.'**
  String get approvalOversized;

  /// No description provided for @approvalBinary.
  ///
  /// In en, this message translates to:
  /// **'This file is not previewable text. The change cannot be approved here.'**
  String get approvalBinary;

  /// No description provided for @approvalExpired.
  ///
  /// In en, this message translates to:
  /// **'This approval has expired.'**
  String get approvalExpired;

  /// No description provided for @approvalStale.
  ///
  /// In en, this message translates to:
  /// **'The file changed. Refresh and review the new preview before approving.'**
  String get approvalStale;

  /// No description provided for @approvalTerminal.
  ///
  /// In en, this message translates to:
  /// **'This approval is no longer pending.'**
  String get approvalTerminal;

  /// No description provided for @approvalTarget.
  ///
  /// In en, this message translates to:
  /// **'Target: {path}'**
  String approvalTarget(String path);

  /// No description provided for @approvalExistingFile.
  ///
  /// In en, this message translates to:
  /// **'Before: existing file'**
  String get approvalExistingFile;

  /// No description provided for @approvalAbsentFile.
  ///
  /// In en, this message translates to:
  /// **'Before: file absent. Creation will not overwrite an existing file.'**
  String get approvalAbsentFile;

  /// No description provided for @approvalBeforeAfter.
  ///
  /// In en, this message translates to:
  /// **'Before and after content'**
  String get approvalBeforeAfter;

  /// No description provided for @approvalBefore.
  ///
  /// In en, this message translates to:
  /// **'Before:\n{content}'**
  String approvalBefore(String content);

  /// No description provided for @approvalAfter.
  ///
  /// In en, this message translates to:
  /// **'After:\n{content}'**
  String approvalAfter(String content);

  /// No description provided for @approvalBinding.
  ///
  /// In en, this message translates to:
  /// **'Reviewed content identity'**
  String get approvalBinding;

  /// No description provided for @approvalArgumentsHash.
  ///
  /// In en, this message translates to:
  /// **'Arguments hash: {hash}'**
  String approvalArgumentsHash(String hash);

  /// No description provided for @approvalPreviewHash.
  ///
  /// In en, this message translates to:
  /// **'Preview hash: {hash}'**
  String approvalPreviewHash(String hash);

  /// No description provided for @approvalBeforeHash.
  ///
  /// In en, this message translates to:
  /// **'Before hash: {hash}'**
  String approvalBeforeHash(String hash);

  /// No description provided for @approvalAfterHash.
  ///
  /// In en, this message translates to:
  /// **'After hash: {hash}'**
  String approvalAfterHash(String hash);

  /// No description provided for @approvalApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get approvalApprove;

  /// No description provided for @approvalDeny.
  ///
  /// In en, this message translates to:
  /// **'Deny'**
  String get approvalDeny;

  /// No description provided for @approvalRetry.
  ///
  /// In en, this message translates to:
  /// **'Retry preview'**
  String get approvalRetry;

  /// No description provided for @approvalRefresh.
  ///
  /// In en, this message translates to:
  /// **'Refresh preview'**
  String get approvalRefresh;

  /// No description provided for @runStatusUnavailableTitle.
  ///
  /// In en, this message translates to:
  /// **'Run status unavailable'**
  String get runStatusUnavailableTitle;

  /// No description provided for @runStatusUnavailableDetail.
  ///
  /// In en, this message translates to:
  /// **'This app cannot identify the run\'s current status.'**
  String get runStatusUnavailableDetail;

  /// No description provided for @runQueuedTitle.
  ///
  /// In en, this message translates to:
  /// **'Queued'**
  String get runQueuedTitle;

  /// No description provided for @runQueuedDetail.
  ///
  /// In en, this message translates to:
  /// **'The run is waiting to start.'**
  String get runQueuedDetail;

  /// No description provided for @runQueuedNoWorkerTitle.
  ///
  /// In en, this message translates to:
  /// **'Waiting for an assistant'**
  String get runQueuedNoWorkerTitle;

  /// No description provided for @runQueuedNoWorkerDetail.
  ///
  /// In en, this message translates to:
  /// **'Nothing connected right now can run this. It will start on its own if one becomes available.'**
  String get runQueuedNoWorkerDetail;

  /// No description provided for @runQueueNoWorkerExpiredTitle.
  ///
  /// In en, this message translates to:
  /// **'No assistant became available'**
  String get runQueueNoWorkerExpiredTitle;

  /// No description provided for @runQueueNoWorkerExpiredDetail.
  ///
  /// In en, this message translates to:
  /// **'This never started: nothing able to run it connected in time. Send it again once your assistant is running.'**
  String get runQueueNoWorkerExpiredDetail;

  /// No description provided for @runQueueTimeoutTitle.
  ///
  /// In en, this message translates to:
  /// **'Waited too long to start'**
  String get runQueueTimeoutTitle;

  /// No description provided for @runQueueTimeoutDetail.
  ///
  /// In en, this message translates to:
  /// **'This never started: it stayed in the queue past the time allowed. Send it again when things are less busy.'**
  String get runQueueTimeoutDetail;

  /// No description provided for @runRunningTitle.
  ///
  /// In en, this message translates to:
  /// **'Working'**
  String get runRunningTitle;

  /// No description provided for @runRunningDetail.
  ///
  /// In en, this message translates to:
  /// **'The assistant is working on this run.'**
  String get runRunningDetail;

  /// No description provided for @runWaitingApprovalTitle.
  ///
  /// In en, this message translates to:
  /// **'Waiting for approval'**
  String get runWaitingApprovalTitle;

  /// No description provided for @runWaitingApprovalDetail.
  ///
  /// In en, this message translates to:
  /// **'The run is paused until an approval is decided.'**
  String get runWaitingApprovalDetail;

  /// No description provided for @runRecoveringTitle.
  ///
  /// In en, this message translates to:
  /// **'Recovering'**
  String get runRecoveringTitle;

  /// No description provided for @runRecoveringDetail.
  ///
  /// In en, this message translates to:
  /// **'The app is recovering this run after an interruption.'**
  String get runRecoveringDetail;

  /// No description provided for @runCompletedTitle.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get runCompletedTitle;

  /// No description provided for @runCompletedDetail.
  ///
  /// In en, this message translates to:
  /// **'The assistant response is complete.'**
  String get runCompletedDetail;

  /// No description provided for @runCompletedContentUnavailableTitle.
  ///
  /// In en, this message translates to:
  /// **'Response unavailable'**
  String get runCompletedContentUnavailableTitle;

  /// No description provided for @runCompletedContentUnavailableDetail.
  ///
  /// In en, this message translates to:
  /// **'The run completed, but the saved assistant response could not be loaded.'**
  String get runCompletedContentUnavailableDetail;

  /// No description provided for @runCompletedNoContentTitle.
  ///
  /// In en, this message translates to:
  /// **'Completed'**
  String get runCompletedNoContentTitle;

  /// No description provided for @runCompletedNoContentDetail.
  ///
  /// In en, this message translates to:
  /// **'No assistant response was recorded.'**
  String get runCompletedNoContentDetail;

  /// No description provided for @runFailedTitle.
  ///
  /// In en, this message translates to:
  /// **'Run failed'**
  String get runFailedTitle;

  /// No description provided for @runFailedDetail.
  ///
  /// In en, this message translates to:
  /// **'The run ended before it could complete.'**
  String get runFailedDetail;

  /// No description provided for @runCancelledTitle.
  ///
  /// In en, this message translates to:
  /// **'Run interrupted'**
  String get runCancelledTitle;

  /// No description provided for @runCancelledDetail.
  ///
  /// In en, this message translates to:
  /// **'The run ended before it could finish.'**
  String get runCancelledDetail;

  /// No description provided for @runOutcomeUnavailableTitle.
  ///
  /// In en, this message translates to:
  /// **'Outcome unavailable'**
  String get runOutcomeUnavailableTitle;

  /// No description provided for @runOutcomeUnavailableDetail.
  ///
  /// In en, this message translates to:
  /// **'This app cannot identify why the run ended.'**
  String get runOutcomeUnavailableDetail;

  /// No description provided for @runNoResponseTitle.
  ///
  /// In en, this message translates to:
  /// **'No response recorded'**
  String get runNoResponseTitle;

  /// No description provided for @runNoResponseDetail.
  ///
  /// In en, this message translates to:
  /// **'No assistant response was recorded for this run.'**
  String get runNoResponseDetail;

  /// No description provided for @runOutcomeNoneTitle.
  ///
  /// In en, this message translates to:
  /// **'No terminal outcome'**
  String get runOutcomeNoneTitle;

  /// No description provided for @runOutcomeNoneDetail.
  ///
  /// In en, this message translates to:
  /// **'The run has no terminal outcome.'**
  String get runOutcomeNoneDetail;

  /// No description provided for @runUserCancelledTitle.
  ///
  /// In en, this message translates to:
  /// **'Run cancelled'**
  String get runUserCancelledTitle;

  /// No description provided for @runUserCancelledDetail.
  ///
  /// In en, this message translates to:
  /// **'You cancelled this run.'**
  String get runUserCancelledDetail;

  /// No description provided for @runStop.
  ///
  /// In en, this message translates to:
  /// **'Stop'**
  String get runStop;

  /// No description provided for @runCancelRetry.
  ///
  /// In en, this message translates to:
  /// **'Retry cancellation'**
  String get runCancelRetry;

  /// No description provided for @runCancelCheck.
  ///
  /// In en, this message translates to:
  /// **'Check status'**
  String get runCancelCheck;

  /// No description provided for @runCancelChecking.
  ///
  /// In en, this message translates to:
  /// **'Checking cancellation'**
  String get runCancelChecking;

  /// No description provided for @runCancelUnconfirmed.
  ///
  /// In en, this message translates to:
  /// **'Cancellation not yet confirmed.'**
  String get runCancelUnconfirmed;

  /// No description provided for @runCancelRejected.
  ///
  /// In en, this message translates to:
  /// **'Cancellation was not accepted. Check status before trying again.'**
  String get runCancelRejected;

  /// No description provided for @runCancelUnsupported.
  ///
  /// In en, this message translates to:
  /// **'Stopping runs is not supported by this backend.'**
  String get runCancelUnsupported;

  /// No description provided for @runCancelUnavailable.
  ///
  /// In en, this message translates to:
  /// **'This run is unavailable.'**
  String get runCancelUnavailable;

  /// No description provided for @runCancelStatusFailed.
  ///
  /// In en, this message translates to:
  /// **'Cancellation status could not be confirmed.'**
  String get runCancelStatusFailed;

  /// No description provided for @runCancelAlreadyTerminal.
  ///
  /// In en, this message translates to:
  /// **'The run had already ended.'**
  String get runCancelAlreadyTerminal;

  /// No description provided for @runCancelStopping.
  ///
  /// In en, this message translates to:
  /// **'Worker shutdown is not yet confirmed. Completed effects are not undone.'**
  String get runCancelStopping;

  /// No description provided for @runCancelReconciled.
  ///
  /// In en, this message translates to:
  /// **'Execution is no longer held for this run. Completed effects are not undone.'**
  String get runCancelReconciled;

  /// No description provided for @runCancelShutdownUnknown.
  ///
  /// In en, this message translates to:
  /// **'The run is cancelled. Worker shutdown status is not yet confirmed.'**
  String get runCancelShutdownUnknown;

  /// No description provided for @runAbandonedTitle.
  ///
  /// In en, this message translates to:
  /// **'Run interrupted'**
  String get runAbandonedTitle;

  /// No description provided for @runAbandonedDetail.
  ///
  /// In en, this message translates to:
  /// **'The run ended before it could finish.'**
  String get runAbandonedDetail;

  /// No description provided for @runExpiredTitle.
  ///
  /// In en, this message translates to:
  /// **'Run expired'**
  String get runExpiredTitle;

  /// No description provided for @runExpiredDetail.
  ///
  /// In en, this message translates to:
  /// **'The run expired before it could finish.'**
  String get runExpiredDetail;

  /// No description provided for @runContextLimitTitle.
  ///
  /// In en, this message translates to:
  /// **'Context limit reached'**
  String get runContextLimitTitle;

  /// No description provided for @runContextLimitDetail.
  ///
  /// In en, this message translates to:
  /// **'The run could not continue within its context limit.'**
  String get runContextLimitDetail;

  /// No description provided for @runProviderFailureTitle.
  ///
  /// In en, this message translates to:
  /// **'Provider unavailable'**
  String get runProviderFailureTitle;

  /// No description provided for @runProviderFailureDetail.
  ///
  /// In en, this message translates to:
  /// **'The model provider could not complete this run.'**
  String get runProviderFailureDetail;

  /// No description provided for @runToolFailureTitle.
  ///
  /// In en, this message translates to:
  /// **'Tool failed'**
  String get runToolFailureTitle;

  /// No description provided for @runToolFailureDetail.
  ///
  /// In en, this message translates to:
  /// **'A tool could not complete this run.'**
  String get runToolFailureDetail;

  /// No description provided for @runPolicyDeniedTitle.
  ///
  /// In en, this message translates to:
  /// **'Action not allowed'**
  String get runPolicyDeniedTitle;

  /// No description provided for @runPolicyDeniedDetail.
  ///
  /// In en, this message translates to:
  /// **'A policy prevented this run from continuing.'**
  String get runPolicyDeniedDetail;

  /// No description provided for @runRetriesExhaustedTitle.
  ///
  /// In en, this message translates to:
  /// **'Retries exhausted'**
  String get runRetriesExhaustedTitle;

  /// No description provided for @runRetriesExhaustedDetail.
  ///
  /// In en, this message translates to:
  /// **'The run could not recover after its retry attempts.'**
  String get runRetriesExhaustedDetail;

  /// No description provided for @runRecoveryInterruptedTitle.
  ///
  /// In en, this message translates to:
  /// **'Recovery interrupted'**
  String get runRecoveryInterruptedTitle;

  /// No description provided for @runRecoveryInterruptedDetail.
  ///
  /// In en, this message translates to:
  /// **'The run ended while the app was recovering it.'**
  String get runRecoveryInterruptedDetail;

  /// No description provided for @runSideEffectUncertainTitle.
  ///
  /// In en, this message translates to:
  /// **'Result uncertain'**
  String get runSideEffectUncertainTitle;

  /// No description provided for @runSideEffectUncertainDetail.
  ///
  /// In en, this message translates to:
  /// **'The app could not confirm whether an action completed.'**
  String get runSideEffectUncertainDetail;

  /// No description provided for @runApprovalDeliveryFailedTitle.
  ///
  /// In en, this message translates to:
  /// **'Approval could not resume'**
  String get runApprovalDeliveryFailedTitle;

  /// No description provided for @runApprovalDeliveryFailedDetail.
  ///
  /// In en, this message translates to:
  /// **'The approved action could not be delivered safely.'**
  String get runApprovalDeliveryFailedDetail;

  /// No description provided for @runInternalFailureTitle.
  ///
  /// In en, this message translates to:
  /// **'Internal failure'**
  String get runInternalFailureTitle;

  /// No description provided for @runInternalFailureDetail.
  ///
  /// In en, this message translates to:
  /// **'The app could not complete this run.'**
  String get runInternalFailureDetail;

  /// No description provided for @runDispatchRetryNotice.
  ///
  /// In en, this message translates to:
  /// **'Starting attempt {attempt} of {maxAttempts}.'**
  String runDispatchRetryNotice(int attempt, int maxAttempts);

  /// No description provided for @runRecoveryRetryNotice.
  ///
  /// In en, this message translates to:
  /// **'Recovering with attempt {attempt} of {maxAttempts}.'**
  String runRecoveryRetryNotice(int attempt, int maxAttempts);

  /// No description provided for @runRecoveryExhaustedNotice.
  ///
  /// In en, this message translates to:
  /// **'Recovery stopped after attempt {attempt} of {maxAttempts}.'**
  String runRecoveryExhaustedNotice(int attempt, int maxAttempts);

  /// No description provided for @memoryPageTitle.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get memoryPageTitle;

  /// No description provided for @memoryPageSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Memory is a vault of Markdown files you can open and edit yourself. Turing reads it, proposes additions into the inbox, and writes nothing you have not accepted. persona.md is yours alone.'**
  String get memoryPageSubtitle;

  /// No description provided for @memoryEnabledTitle.
  ///
  /// In en, this message translates to:
  /// **'Memory is on'**
  String get memoryEnabledTitle;

  /// No description provided for @memoryDisabledTitle.
  ///
  /// In en, this message translates to:
  /// **'Memory is off'**
  String get memoryDisabledTitle;

  /// No description provided for @memoryEnabledDetail.
  ///
  /// In en, this message translates to:
  /// **'Turing pins persona.md and profile.md into each run and can search accepted beliefs.'**
  String get memoryEnabledDetail;

  /// No description provided for @memoryDisabledDetail.
  ///
  /// In en, this message translates to:
  /// **'Memory tools are unavailable while memory is off, and nothing is pinned into a run. The vault stays on disk and stays readable here.'**
  String get memoryDisabledDetail;

  /// Label above the vault's path on the memory page. It names the machine the path is on because the orchestrator may be running in a container, where the path it opens the vault at exists nowhere the user can go.
  ///
  /// In en, this message translates to:
  /// **'The vault is a folder on this computer:'**
  String get memoryVaultLocation;

  /// No description provided for @memoryReasonUnspecified.
  ///
  /// In en, this message translates to:
  /// **'The server did not say whether this could be read.'**
  String get memoryReasonUnspecified;

  /// No description provided for @memoryReasonNone.
  ///
  /// In en, this message translates to:
  /// **'Readable.'**
  String get memoryReasonNone;

  /// No description provided for @memoryReasonDisabled.
  ///
  /// In en, this message translates to:
  /// **'Memory is off, so this is not in use.'**
  String get memoryReasonDisabled;

  /// No description provided for @memoryReasonVaultMissing.
  ///
  /// In en, this message translates to:
  /// **'This is not in the vault yet.'**
  String get memoryReasonVaultMissing;

  /// No description provided for @memoryReasonVaultUnreadable.
  ///
  /// In en, this message translates to:
  /// **'This could not be read from the vault.'**
  String get memoryReasonVaultUnreadable;

  /// No description provided for @memoryReasonContentParseFailed.
  ///
  /// In en, this message translates to:
  /// **'This could not be parsed.'**
  String get memoryReasonContentParseFailed;

  /// No description provided for @memoryReasonContentTooLarge.
  ///
  /// In en, this message translates to:
  /// **'This is too large to read.'**
  String get memoryReasonContentTooLarge;

  /// Shown above a persona.md or profile.md editor whose document is longer than the runtime pin budget. The editor holds the whole file; this says how much of it a model actually sees.
  ///
  /// In en, this message translates to:
  /// **'Longer than a run carries: only the first {bytes} bytes reach a conversation. The whole document is here, and saving keeps all of it.'**
  String memoryPinnedTruncated(int bytes);

  /// No description provided for @memoryStatusUnspecified.
  ///
  /// In en, this message translates to:
  /// **'The server did not say who may write this.'**
  String get memoryStatusUnspecified;

  /// No description provided for @memoryStatusManaged.
  ///
  /// In en, this message translates to:
  /// **'Turing may rewrite this file.'**
  String get memoryStatusManaged;

  /// No description provided for @memoryStatusUnmanaged.
  ///
  /// In en, this message translates to:
  /// **'You have taken this note over; Turing reads it and never writes it.'**
  String get memoryStatusUnmanaged;

  /// No description provided for @memoryStatusWithdrawn.
  ///
  /// In en, this message translates to:
  /// **'Withdrawn.'**
  String get memoryStatusWithdrawn;

  /// No description provided for @memoryCandidateStateUnspecified.
  ///
  /// In en, this message translates to:
  /// **'The server did not say where this proposal stands.'**
  String get memoryCandidateStateUnspecified;

  /// No description provided for @memoryCandidateStatePending.
  ///
  /// In en, this message translates to:
  /// **'Waiting for you.'**
  String get memoryCandidateStatePending;

  /// No description provided for @memoryCandidateStatePromoted.
  ///
  /// In en, this message translates to:
  /// **'Accepted.'**
  String get memoryCandidateStatePromoted;

  /// No description provided for @memoryCandidateStateRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected.'**
  String get memoryCandidateStateRejected;

  /// No description provided for @memoryCandidateStateWithdrawn.
  ///
  /// In en, this message translates to:
  /// **'The conversation behind this was deleted, so it can no longer be accepted.'**
  String get memoryCandidateStateWithdrawn;

  /// No description provided for @memoryCandidateStateProfileApplying.
  ///
  /// In en, this message translates to:
  /// **'You accepted this and it is being applied to profile.md. Turing is finishing it; there is nothing to decide here.'**
  String get memoryCandidateStateProfileApplying;

  /// No description provided for @memoryCandidateKindUnspecified.
  ///
  /// In en, this message translates to:
  /// **'Proposal'**
  String get memoryCandidateKindUnspecified;

  /// No description provided for @memoryCandidateKindBelief.
  ///
  /// In en, this message translates to:
  /// **'Proposed belief'**
  String get memoryCandidateKindBelief;

  /// No description provided for @memoryCandidateKindProfileEdit.
  ///
  /// In en, this message translates to:
  /// **'Proposed change to profile.md'**
  String get memoryCandidateKindProfileEdit;

  /// No description provided for @memoryPersonaHeading.
  ///
  /// In en, this message translates to:
  /// **'persona.md'**
  String get memoryPersonaHeading;

  /// No description provided for @memoryPersonaDescription.
  ///
  /// In en, this message translates to:
  /// **'Who Turing is. You are its only author: Turing never writes it, and no proposal can reach it. It is pinned into every run as written.'**
  String get memoryPersonaDescription;

  /// No description provided for @memoryProfileHeading.
  ///
  /// In en, this message translates to:
  /// **'profile.md'**
  String get memoryProfileHeading;

  /// No description provided for @memoryProfileDescription.
  ///
  /// In en, this message translates to:
  /// **'What Turing knows about you. You write it here; Turing can only propose changes into the inbox for you to accept.'**
  String get memoryProfileDescription;

  /// No description provided for @memorySaveAction.
  ///
  /// In en, this message translates to:
  /// **'Save'**
  String get memorySaveAction;

  /// No description provided for @memoryRereadAction.
  ///
  /// In en, this message translates to:
  /// **'Re-read from the vault'**
  String get memoryRereadAction;

  /// No description provided for @memoryUnmanagedDraftTitle.
  ///
  /// In en, this message translates to:
  /// **'Your own draft'**
  String get memoryUnmanagedDraftTitle;

  /// No description provided for @memoryUnmanagedDraftDetail.
  ///
  /// In en, this message translates to:
  /// **'Turing did not create this file and will not move it. To accept it, move the file into beliefs/ in your vault.'**
  String get memoryUnmanagedDraftDetail;

  /// No description provided for @memoryUntrackedInboxTitle.
  ///
  /// In en, this message translates to:
  /// **'Turing wrote this file and lost track of it'**
  String get memoryUntrackedInboxTitle;

  /// No description provided for @memoryUntrackedInboxDetail.
  ///
  /// In en, this message translates to:
  /// **'Turing wrote this proposal but has no record of it, so it cannot be accepted or rejected here. Read it in your vault and either move it into beliefs/ to keep it, or delete it.'**
  String get memoryUntrackedInboxDetail;

  /// No description provided for @memoryProposalDiscardOnly.
  ///
  /// In en, this message translates to:
  /// **'This proposal could not be read in full, so there is nothing here to accept. You can still throw it away.'**
  String get memoryProposalDiscardOnly;

  /// No description provided for @memoryProfileAppliedCleanupPending.
  ///
  /// In en, this message translates to:
  /// **'Your profile was updated. The proposal it came from could not be removed from the inbox yet, so it is still listed below; Turing will clear it.'**
  String get memoryProfileAppliedCleanupPending;

  /// No description provided for @memoryNoteUnsearchable.
  ///
  /// In en, this message translates to:
  /// **'This note is not searchable until the problem above is fixed.'**
  String get memoryNoteUnsearchable;

  /// No description provided for @memoryNoteWithdrawnEvidence.
  ///
  /// In en, this message translates to:
  /// **'The evidence behind this was withdrawn with its conversation.'**
  String get memoryNoteWithdrawnEvidence;

  /// No description provided for @memoryNoteNoEvidence.
  ///
  /// In en, this message translates to:
  /// **'Kept with no evidence behind it.'**
  String get memoryNoteNoEvidence;

  /// No description provided for @memoryEvidenceCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 piece of evidence} other{{count} pieces of evidence}}'**
  String memoryEvidenceCount(int count);

  /// No description provided for @memoryInboxHeading.
  ///
  /// In en, this message translates to:
  /// **'Inbox'**
  String get memoryInboxHeading;

  /// No description provided for @memoryInboxEmpty.
  ///
  /// In en, this message translates to:
  /// **'Nothing is waiting for you.'**
  String get memoryInboxEmpty;

  /// No description provided for @memoryBeliefsHeading.
  ///
  /// In en, this message translates to:
  /// **'Beliefs'**
  String get memoryBeliefsHeading;

  /// No description provided for @memoryBeliefsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No accepted beliefs yet.'**
  String get memoryBeliefsEmpty;

  /// No description provided for @memoryPromoteAction.
  ///
  /// In en, this message translates to:
  /// **'Promote'**
  String get memoryPromoteAction;

  /// No description provided for @memoryRejectAction.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get memoryRejectAction;

  /// No description provided for @memoryApplyAction.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get memoryApplyAction;

  /// No description provided for @memoryProposalUnreadable.
  ///
  /// In en, this message translates to:
  /// **'This proposal could not be read in full, so there is nothing here to accept.'**
  String get memoryProposalUnreadable;

  /// No description provided for @memoryProposalUnopenable.
  ///
  /// In en, this message translates to:
  /// **'Turing could not read this file, so there is nothing here to decide. If it cannot open the file at all it cannot throw it away for you either: removing a file safely means proving which file is going, and that needs one Turing can open. Make it readable in your vault — or delete it there — and Turing will catch up.'**
  String get memoryProposalUnopenable;

  /// No description provided for @memoryProposalUndecidable.
  ///
  /// In en, this message translates to:
  /// **'This proposal is in a shape this version of Turing does not understand, so there is nothing safe to offer here. Open it in your vault, or update Turing.'**
  String get memoryProposalUndecidable;

  /// No description provided for @memoryProfileResultHeading.
  ///
  /// In en, this message translates to:
  /// **'The profile after applying this'**
  String get memoryProfileResultHeading;

  /// No description provided for @memoryProfileResultDescription.
  ///
  /// In en, this message translates to:
  /// **'This is what profile.md will say. It starts as your profile with the proposal added; edit it here and Apply writes exactly what you see.'**
  String get memoryProfileResultDescription;

  /// No description provided for @memoryProfileResultEmpty.
  ///
  /// In en, this message translates to:
  /// **'Add the text you want profile.md to hold before applying.'**
  String get memoryProfileResultEmpty;

  /// No description provided for @memoryExpectedProposalHash.
  ///
  /// In en, this message translates to:
  /// **'Applies only while the proposal still matches {hash}.'**
  String memoryExpectedProposalHash(String hash);

  /// No description provided for @memoryExpectedProfileHash.
  ///
  /// In en, this message translates to:
  /// **'Applies only while profile.md still matches {hash}.'**
  String memoryExpectedProfileHash(String hash);

  /// No description provided for @memoryBackendUnreachable.
  ///
  /// In en, this message translates to:
  /// **'Could not reach the backend'**
  String get memoryBackendUnreachable;

  /// No description provided for @memoryEditingVersion.
  ///
  /// In en, this message translates to:
  /// **'Editing version {hash}'**
  String memoryEditingVersion(String hash);

  /// No description provided for @memoryLastChanged.
  ///
  /// In en, this message translates to:
  /// **'Last changed {date} at {time}'**
  String memoryLastChanged(DateTime date, DateTime time);

  /// No description provided for @memoryProvenanceFrom.
  ///
  /// In en, this message translates to:
  /// **'From {source}'**
  String memoryProvenanceFrom(String source);

  /// No description provided for @memoryNoProfileYet.
  ///
  /// In en, this message translates to:
  /// **'(no profile yet)'**
  String get memoryNoProfileYet;

  /// No description provided for @memorySaveUnavailable.
  ///
  /// In en, this message translates to:
  /// **'This document cannot be saved from here until the problem above is fixed.'**
  String get memorySaveUnavailable;

  /// No description provided for @memorySaveNeedsVault.
  ///
  /// In en, this message translates to:
  /// **'The memory vault is not writable right now, so this cannot be saved.'**
  String get memorySaveNeedsVault;

  /// No description provided for @memoryTierItemCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{Nothing is in this tier.} =1{1 item in this tier.} other{{count} items in this tier.}}'**
  String memoryTierItemCount(int count);

  /// No description provided for @memoryTierPendingCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =0{No proposals are waiting for this tier.} =1{1 proposal is waiting for this tier.} other{{count} proposals are waiting for this tier.}}'**
  String memoryTierPendingCount(int count);

  /// No description provided for @egressDialogTitleUnknownHost.
  ///
  /// In en, this message translates to:
  /// **'Send data off this machine?'**
  String get egressDialogTitleUnknownHost;

  /// No description provided for @egressDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Send data to {host}?'**
  String egressDialogTitle(String host);

  /// No description provided for @egressDialogMaySendHeading.
  ///
  /// In en, this message translates to:
  /// **'This run may send:'**
  String get egressDialogMaySendHeading;

  /// No description provided for @egressDialogMcpHeading.
  ///
  /// In en, this message translates to:
  /// **'Remote MCP destinations:'**
  String get egressDialogMcpHeading;

  /// No description provided for @egressDialogMcpDeferredPollingNotice.
  ///
  /// In en, this message translates to:
  /// **'If a remote MCP tool returns a long-running task, Turing may continue sending status checks (tasks/get) and cancellation requests (tasks/cancel) to the exact disclosed endpoint after this turn completes, up to the operation deadline.'**
  String get egressDialogMcpDeferredPollingNotice;

  /// No description provided for @egressDialogIntegrationHeading.
  ///
  /// In en, this message translates to:
  /// **'Connected-account destinations:'**
  String get egressDialogIntegrationHeading;

  /// No description provided for @egressDialogWebHeading.
  ///
  /// In en, this message translates to:
  /// **'Web destinations:'**
  String get egressDialogWebHeading;

  /// No description provided for @egressDialogWebAllowedDomains.
  ///
  /// In en, this message translates to:
  /// **'Allowed domains: {domains}'**
  String egressDialogWebAllowedDomains(String domains);

  /// No description provided for @egressDialogWebDeniedDomains.
  ///
  /// In en, this message translates to:
  /// **'Blocked domains: {domains}'**
  String egressDialogWebDeniedDomains(String domains);

  /// No description provided for @egressDialogWebhookHeading.
  ///
  /// In en, this message translates to:
  /// **'Outbound webhook destinations:'**
  String get egressDialogWebhookHeading;

  /// No description provided for @egressDialogA2aHeading.
  ///
  /// In en, this message translates to:
  /// **'A2A peer destinations:'**
  String get egressDialogA2aHeading;

  /// No description provided for @egressDialogSkillsHeading.
  ///
  /// In en, this message translates to:
  /// **'Skills that may be sent:'**
  String get egressDialogSkillsHeading;

  /// No description provided for @egressSkillBodyMayBeSent.
  ///
  /// In en, this message translates to:
  /// **'full content may be sent'**
  String get egressSkillBodyMayBeSent;

  /// No description provided for @egressSkillNameOnly.
  ///
  /// In en, this message translates to:
  /// **'name and description only'**
  String get egressSkillNameOnly;

  /// No description provided for @egressDialogSingleRunNotice.
  ///
  /// In en, this message translates to:
  /// **'This consent applies only to this exact run.'**
  String get egressDialogSingleRunNotice;

  /// No description provided for @egressDialogExpiry.
  ///
  /// In en, this message translates to:
  /// **'Confirm before {date} at {time}.'**
  String egressDialogExpiry(DateTime date, DateTime time);

  /// No description provided for @egressDialogCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get egressDialogCancel;

  /// No description provided for @egressDialogSend.
  ///
  /// In en, this message translates to:
  /// **'Send'**
  String get egressDialogSend;

  /// No description provided for @egressDialogLocalProvider.
  ///
  /// In en, this message translates to:
  /// **'Local'**
  String get egressDialogLocalProvider;

  /// No description provided for @egressDialogAllow.
  ///
  /// In en, this message translates to:
  /// **'Allow'**
  String get egressDialogAllow;

  /// No description provided for @egressDialogRequester.
  ///
  /// In en, this message translates to:
  /// **'{requester} asks to use these tools for this one task.'**
  String egressDialogRequester(String requester);

  /// No description provided for @egressDialogRequesterRemoteHost.
  ///
  /// In en, this message translates to:
  /// **'{requester} asks to run this task on {host}.'**
  String egressDialogRequesterRemoteHost(String requester, String host);

  /// No description provided for @egressDialogRequesterRemote.
  ///
  /// In en, this message translates to:
  /// **'{requester} asks to run this task off this machine.'**
  String egressDialogRequesterRemote(String requester);

  /// No description provided for @egressCategoryCurrentMessage.
  ///
  /// In en, this message translates to:
  /// **'Current message'**
  String get egressCategoryCurrentMessage;

  /// No description provided for @egressCategoryConversationHistory.
  ///
  /// In en, this message translates to:
  /// **'Conversation history'**
  String get egressCategoryConversationHistory;

  /// No description provided for @egressCategoryCrossSessionRecall.
  ///
  /// In en, this message translates to:
  /// **'Cross-session recall'**
  String get egressCategoryCrossSessionRecall;

  /// No description provided for @egressCategoryMemoryProfile.
  ///
  /// In en, this message translates to:
  /// **'Memory and profile'**
  String get egressCategoryMemoryProfile;

  /// No description provided for @egressCategorySkillContent.
  ///
  /// In en, this message translates to:
  /// **'Enabled skill content'**
  String get egressCategorySkillContent;

  /// No description provided for @egressCategoryToolSchemas.
  ///
  /// In en, this message translates to:
  /// **'Tool schemas'**
  String get egressCategoryToolSchemas;

  /// No description provided for @egressCategoryToolArguments.
  ///
  /// In en, this message translates to:
  /// **'Tool arguments'**
  String get egressCategoryToolArguments;

  /// No description provided for @egressCategoryToolResults.
  ///
  /// In en, this message translates to:
  /// **'Tool results'**
  String get egressCategoryToolResults;

  /// No description provided for @egressCategoryAttachments.
  ///
  /// In en, this message translates to:
  /// **'Attachments'**
  String get egressCategoryAttachments;

  /// No description provided for @egressCategoryImages.
  ///
  /// In en, this message translates to:
  /// **'Image attachments (vision)'**
  String get egressCategoryImages;

  /// No description provided for @egressCategoryAudio.
  ///
  /// In en, this message translates to:
  /// **'Audio attachments and transcripts'**
  String get egressCategoryAudio;

  /// No description provided for @egressCategoryFiles.
  ///
  /// In en, this message translates to:
  /// **'Document and text file attachments'**
  String get egressCategoryFiles;

  /// No description provided for @egressDialogAttachmentsHeading.
  ///
  /// In en, this message translates to:
  /// **'Attachments that may leave this machine:'**
  String get egressDialogAttachmentsHeading;

  /// No description provided for @egressAttachmentImagesCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 image} other{{count} images}}'**
  String egressAttachmentImagesCount(int count);

  /// No description provided for @egressAttachmentAudioCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 audio clip} other{{count} audio clips}}'**
  String egressAttachmentAudioCount(int count);

  /// No description provided for @egressAttachmentFilesCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 file} other{{count} files}}'**
  String egressAttachmentFilesCount(int count);

  /// No description provided for @egressAttachmentExifStripped.
  ///
  /// In en, this message translates to:
  /// **'EXIF stripped'**
  String get egressAttachmentExifStripped;

  /// No description provided for @egressAttachmentIncludesTranscript.
  ///
  /// In en, this message translates to:
  /// **'includes transcript'**
  String get egressAttachmentIncludesTranscript;

  /// No description provided for @egressMemoryTierUnspecified.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get egressMemoryTierUnspecified;

  /// No description provided for @egressMemoryTierPersona.
  ///
  /// In en, this message translates to:
  /// **'Persona'**
  String get egressMemoryTierPersona;

  /// No description provided for @egressMemoryTierProfile.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get egressMemoryTierProfile;

  /// No description provided for @egressMemoryTierBelief.
  ///
  /// In en, this message translates to:
  /// **'Belief'**
  String get egressMemoryTierBelief;

  /// No description provided for @egressMemoryTierNote.
  ///
  /// In en, this message translates to:
  /// **'Note'**
  String get egressMemoryTierNote;

  /// No description provided for @memoryEgressPinnedHeading.
  ///
  /// In en, this message translates to:
  /// **'Memory pinned into this run:'**
  String get memoryEgressPinnedHeading;

  /// No description provided for @memoryEgressPinnedDetail.
  ///
  /// In en, this message translates to:
  /// **'These documents are in the prompt as written.'**
  String get memoryEgressPinnedDetail;

  /// No description provided for @memoryEgressReachableHeading.
  ///
  /// In en, this message translates to:
  /// **'Memory the memory tools can reach:'**
  String get memoryEgressReachableHeading;

  /// No description provided for @memoryEgressReachableDetail.
  ///
  /// In en, this message translates to:
  /// **'Nothing here is in the prompt. A tool call would have to go and read it, and whatever it read would then be part of this run.'**
  String get memoryEgressReachableDetail;

  /// No description provided for @memoryEgressToolsHeading.
  ///
  /// In en, this message translates to:
  /// **'The memory tools this run may call:'**
  String get memoryEgressToolsHeading;

  /// No description provided for @memoryEgressToolsDetail.
  ///
  /// In en, this message translates to:
  /// **'What those tools return is part of this run and may be sent with it.'**
  String get memoryEgressToolsDetail;

  /// No description provided for @memoryEgressUnnamed.
  ///
  /// In en, this message translates to:
  /// **'The server did not name which memory this run may send.'**
  String get memoryEgressUnnamed;

  /// No description provided for @memoryEgressBodyMayBeSent.
  ///
  /// In en, this message translates to:
  /// **'full content may be sent'**
  String get memoryEgressBodyMayBeSent;

  /// No description provided for @memoryEgressNameOnly.
  ///
  /// In en, this message translates to:
  /// **'name and location only'**
  String get memoryEgressNameOnly;

  /// No description provided for @auditPageTitle.
  ///
  /// In en, this message translates to:
  /// **'Audit'**
  String get auditPageTitle;

  /// No description provided for @auditPageSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Redacted record of actions taken on this machine. Only allowlisted fields are disclosed — raw payloads, tokens, and tool arguments are not returned; human approval comments and denial reasons appear as typed.'**
  String get auditPageSubtitle;

  /// No description provided for @auditFilterActionLabel.
  ///
  /// In en, this message translates to:
  /// **'Action'**
  String get auditFilterActionLabel;

  /// No description provided for @auditFilterActionHint.
  ///
  /// In en, this message translates to:
  /// **'Exact action (e.g. tool.call.after)'**
  String get auditFilterActionHint;

  /// No description provided for @auditFilterActionPickTooltip.
  ///
  /// In en, this message translates to:
  /// **'Pick a known action'**
  String get auditFilterActionPickTooltip;

  /// No description provided for @auditFilterActionAll.
  ///
  /// In en, this message translates to:
  /// **'All actions'**
  String get auditFilterActionAll;

  /// No description provided for @auditFilterCorrelationLabel.
  ///
  /// In en, this message translates to:
  /// **'Correlation / run ID'**
  String get auditFilterCorrelationLabel;

  /// No description provided for @auditFilterCorrelationHint.
  ///
  /// In en, this message translates to:
  /// **'Exact correlation or run ID'**
  String get auditFilterCorrelationHint;

  /// No description provided for @auditFilterApply.
  ///
  /// In en, this message translates to:
  /// **'Apply'**
  String get auditFilterApply;

  /// No description provided for @auditFilterClear.
  ///
  /// In en, this message translates to:
  /// **'Clear filters'**
  String get auditFilterClear;

  /// No description provided for @auditRefreshAction.
  ///
  /// In en, this message translates to:
  /// **'Refresh'**
  String get auditRefreshAction;

  /// No description provided for @auditTimeRangeAll.
  ///
  /// In en, this message translates to:
  /// **'All time'**
  String get auditTimeRangeAll;

  /// No description provided for @auditTimeRange24h.
  ///
  /// In en, this message translates to:
  /// **'Last 24h'**
  String get auditTimeRange24h;

  /// No description provided for @auditTimeRange7d.
  ///
  /// In en, this message translates to:
  /// **'Last 7d'**
  String get auditTimeRange7d;

  /// No description provided for @auditTimeRange30d.
  ///
  /// In en, this message translates to:
  /// **'Last 30d'**
  String get auditTimeRange30d;

  /// No description provided for @auditTimeRangeCustom.
  ///
  /// In en, this message translates to:
  /// **'Custom'**
  String get auditTimeRangeCustom;

  /// No description provided for @auditTimeStartLabel.
  ///
  /// In en, this message translates to:
  /// **'From (inclusive, UTC)'**
  String get auditTimeStartLabel;

  /// No description provided for @auditTimeEndLabel.
  ///
  /// In en, this message translates to:
  /// **'To (exclusive, UTC)'**
  String get auditTimeEndLabel;

  /// No description provided for @auditTimeInputHint.
  ///
  /// In en, this message translates to:
  /// **'YYYY-MM-DD HH:MM'**
  String get auditTimeInputHint;

  /// No description provided for @auditTimePickTooltip.
  ///
  /// In en, this message translates to:
  /// **'Pick date and time'**
  String get auditTimePickTooltip;

  /// No description provided for @auditTimeFormatInvalid.
  ///
  /// In en, this message translates to:
  /// **'Use YYYY-MM-DD or YYYY-MM-DD HH:MM (UTC).'**
  String get auditTimeFormatInvalid;

  /// No description provided for @auditTimeRangeInvalid.
  ///
  /// In en, this message translates to:
  /// **'Start time must be strictly before end time.'**
  String get auditTimeRangeInvalid;

  /// No description provided for @auditTimestampUtc.
  ///
  /// In en, this message translates to:
  /// **'{date} {time} UTC'**
  String auditTimestampUtc(String date, String time);

  /// No description provided for @auditDurationMs.
  ///
  /// In en, this message translates to:
  /// **'{ms} ms'**
  String auditDurationMs(int ms);

  /// No description provided for @auditDurationSeconds.
  ///
  /// In en, this message translates to:
  /// **'{seconds} s'**
  String auditDurationSeconds(String seconds);

  /// No description provided for @auditDurationMinutes.
  ///
  /// In en, this message translates to:
  /// **'{minutes} min'**
  String auditDurationMinutes(String minutes);

  /// No description provided for @auditOrderNewest.
  ///
  /// In en, this message translates to:
  /// **'Newest first'**
  String get auditOrderNewest;

  /// No description provided for @auditOrderOldest.
  ///
  /// In en, this message translates to:
  /// **'Oldest first'**
  String get auditOrderOldest;

  /// No description provided for @auditActorAll.
  ///
  /// In en, this message translates to:
  /// **'All actors'**
  String get auditActorAll;

  /// No description provided for @auditActorClient.
  ///
  /// In en, this message translates to:
  /// **'Client'**
  String get auditActorClient;

  /// No description provided for @auditActorDevice.
  ///
  /// In en, this message translates to:
  /// **'Paired device'**
  String get auditActorDevice;

  /// No description provided for @auditActorRuntime.
  ///
  /// In en, this message translates to:
  /// **'Runtime'**
  String get auditActorRuntime;

  /// No description provided for @auditActorAutomation.
  ///
  /// In en, this message translates to:
  /// **'Automation'**
  String get auditActorAutomation;

  /// No description provided for @auditActorMcp.
  ///
  /// In en, this message translates to:
  /// **'MCP client'**
  String get auditActorMcp;

  /// No description provided for @auditActorChannelGateway.
  ///
  /// In en, this message translates to:
  /// **'Channel gateway'**
  String get auditActorChannelGateway;

  /// No description provided for @auditActorSystem.
  ///
  /// In en, this message translates to:
  /// **'System'**
  String get auditActorSystem;

  /// No description provided for @auditActorApprovalConsumer.
  ///
  /// In en, this message translates to:
  /// **'Approval consumer'**
  String get auditActorApprovalConsumer;

  /// No description provided for @auditActorInternalUnknown.
  ///
  /// In en, this message translates to:
  /// **'Internal service'**
  String get auditActorInternalUnknown;

  /// No description provided for @auditActorFilterScopeNote.
  ///
  /// In en, this message translates to:
  /// **'Actor filter applies to loaded entries only — load more to check additional pages.'**
  String get auditActorFilterScopeNote;

  /// No description provided for @auditActionFamilyInboundMcpOAuth.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP OAuth'**
  String get auditActionFamilyInboundMcpOAuth;

  /// No description provided for @auditActionFamilyInboundMcp.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP'**
  String get auditActionFamilyInboundMcp;

  /// No description provided for @auditActionFamilyInboundA2a.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A'**
  String get auditActionFamilyInboundA2a;

  /// No description provided for @auditActionFamilyBlindRelay.
  ///
  /// In en, this message translates to:
  /// **'Blind relay'**
  String get auditActionFamilyBlindRelay;

  /// No description provided for @auditActionFamilyChannel.
  ///
  /// In en, this message translates to:
  /// **'Channel gateway'**
  String get auditActionFamilyChannel;

  /// No description provided for @auditActionFamilyWebhook.
  ///
  /// In en, this message translates to:
  /// **'Outbound webhook'**
  String get auditActionFamilyWebhook;

  /// No description provided for @auditActionFamilyA2a.
  ///
  /// In en, this message translates to:
  /// **'A2A peer'**
  String get auditActionFamilyA2a;

  /// No description provided for @auditActionFamilyMemorySensitivity.
  ///
  /// In en, this message translates to:
  /// **'Memory sensitivity'**
  String get auditActionFamilyMemorySensitivity;

  /// No description provided for @auditActionFamilyMemory.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get auditActionFamilyMemory;

  /// No description provided for @auditActionFamilyMessage.
  ///
  /// In en, this message translates to:
  /// **'Message'**
  String get auditActionFamilyMessage;

  /// No description provided for @auditActionFamilyWeb.
  ///
  /// In en, this message translates to:
  /// **'Web tools'**
  String get auditActionFamilyWeb;

  /// No description provided for @auditActionFamilyMcpElicitation.
  ///
  /// In en, this message translates to:
  /// **'MCP elicitation'**
  String get auditActionFamilyMcpElicitation;

  /// No description provided for @auditActionFamilyMcpOperation.
  ///
  /// In en, this message translates to:
  /// **'Remote MCP operation'**
  String get auditActionFamilyMcpOperation;

  /// No description provided for @auditActionFamilyMcpOAuth.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth'**
  String get auditActionFamilyMcpOAuth;

  /// No description provided for @auditActionFamilyMcpHeaders.
  ///
  /// In en, this message translates to:
  /// **'MCP headers'**
  String get auditActionFamilyMcpHeaders;

  /// No description provided for @auditActionFamilyMcp.
  ///
  /// In en, this message translates to:
  /// **'MCP registry'**
  String get auditActionFamilyMcp;

  /// No description provided for @auditActionFamilyWatch.
  ///
  /// In en, this message translates to:
  /// **'Proactive watch'**
  String get auditActionFamilyWatch;

  /// No description provided for @auditActionFamilyTeam.
  ///
  /// In en, this message translates to:
  /// **'Specialist team'**
  String get auditActionFamilyTeam;

  /// No description provided for @auditActionFamilySkill.
  ///
  /// In en, this message translates to:
  /// **'Skill'**
  String get auditActionFamilySkill;

  /// No description provided for @auditActionFamilyServerSettings.
  ///
  /// In en, this message translates to:
  /// **'Server settings'**
  String get auditActionFamilyServerSettings;

  /// No description provided for @auditActionFamilyDevice.
  ///
  /// In en, this message translates to:
  /// **'Device identity'**
  String get auditActionFamilyDevice;

  /// No description provided for @auditActionFamilyApproval.
  ///
  /// In en, this message translates to:
  /// **'Approval'**
  String get auditActionFamilyApproval;

  /// No description provided for @auditActionFamilyToolCall.
  ///
  /// In en, this message translates to:
  /// **'Tool call'**
  String get auditActionFamilyToolCall;

  /// No description provided for @auditActionFamilyEgress.
  ///
  /// In en, this message translates to:
  /// **'Remote egress'**
  String get auditActionFamilyEgress;

  /// No description provided for @auditActionFamilyAutomation.
  ///
  /// In en, this message translates to:
  /// **'Automation'**
  String get auditActionFamilyAutomation;

  /// No description provided for @auditActionFamilyIntegration.
  ///
  /// In en, this message translates to:
  /// **'Integration'**
  String get auditActionFamilyIntegration;

  /// No description provided for @auditActionFamilySessionSummary.
  ///
  /// In en, this message translates to:
  /// **'Session summary'**
  String get auditActionFamilySessionSummary;

  /// No description provided for @auditActionFamilySession.
  ///
  /// In en, this message translates to:
  /// **'Conversation'**
  String get auditActionFamilySession;

  /// No description provided for @auditActionFamilyAuth.
  ///
  /// In en, this message translates to:
  /// **'Authentication'**
  String get auditActionFamilyAuth;

  /// No description provided for @auditActionFamilyRun.
  ///
  /// In en, this message translates to:
  /// **'Run lifecycle'**
  String get auditActionFamilyRun;

  /// No description provided for @auditActionFamilyXTool.
  ///
  /// In en, this message translates to:
  /// **'Custom tool'**
  String get auditActionFamilyXTool;

  /// No description provided for @auditActionFamilyRetention.
  ///
  /// In en, this message translates to:
  /// **'Retention'**
  String get auditActionFamilyRetention;

  /// No description provided for @auditActionFamilyDatabaseSecurity.
  ///
  /// In en, this message translates to:
  /// **'Database security'**
  String get auditActionFamilyDatabaseSecurity;

  /// No description provided for @auditActionFamilyVoice.
  ///
  /// In en, this message translates to:
  /// **'Local voice'**
  String get auditActionFamilyVoice;

  /// No description provided for @auditActionFamilyAttachment.
  ///
  /// In en, this message translates to:
  /// **'Attachment'**
  String get auditActionFamilyAttachment;

  /// No description provided for @auditActionFamilyReminder.
  ///
  /// In en, this message translates to:
  /// **'Reminder'**
  String get auditActionFamilyReminder;

  /// No description provided for @auditActionFamilyLocalImport.
  ///
  /// In en, this message translates to:
  /// **'Local import'**
  String get auditActionFamilyLocalImport;

  /// No description provided for @auditActionFamilyAgentHarness.
  ///
  /// In en, this message translates to:
  /// **'Agent harness'**
  String get auditActionFamilyAgentHarness;

  /// No description provided for @auditActionFamilyLocalEngine.
  ///
  /// In en, this message translates to:
  /// **'Local engine'**
  String get auditActionFamilyLocalEngine;

  /// No description provided for @auditActionInboundMcpClientCreated.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP client created'**
  String get auditActionInboundMcpClientCreated;

  /// No description provided for @auditActionInboundMcpClientScopesUpdated.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP client scopes updated'**
  String get auditActionInboundMcpClientScopesUpdated;

  /// No description provided for @auditActionInboundMcpClientTokenRotated.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP client token rotated'**
  String get auditActionInboundMcpClientTokenRotated;

  /// No description provided for @auditActionInboundMcpClientRevoked.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP client revoked'**
  String get auditActionInboundMcpClientRevoked;

  /// No description provided for @auditActionInboundMcpClientDeleted.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP client deleted'**
  String get auditActionInboundMcpClientDeleted;

  /// No description provided for @auditActionInboundMcpClientEgressPolicyUpdated.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP egress policy updated'**
  String get auditActionInboundMcpClientEgressPolicyUpdated;

  /// No description provided for @auditActionInboundMcpAuthFailed.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP authentication failed'**
  String get auditActionInboundMcpAuthFailed;

  /// No description provided for @auditActionInboundMcpOriginRejected.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP origin rejected'**
  String get auditActionInboundMcpOriginRejected;

  /// No description provided for @auditActionInboundMcpToolCalled.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP tool called'**
  String get auditActionInboundMcpToolCalled;

  /// No description provided for @auditActionInboundMcpToolDenied.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP tool denied'**
  String get auditActionInboundMcpToolDenied;

  /// No description provided for @auditActionInboundMcpTaskRead.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP task read'**
  String get auditActionInboundMcpTaskRead;

  /// No description provided for @auditActionInboundMcpTaskDenied.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP task denied'**
  String get auditActionInboundMcpTaskDenied;

  /// No description provided for @auditActionInboundMcpTaskCancelled.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP task cancelled'**
  String get auditActionInboundMcpTaskCancelled;

  /// No description provided for @auditActionInboundMcpOAuthDcrRejected.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth registration rejected'**
  String get auditActionInboundMcpOAuthDcrRejected;

  /// No description provided for @auditActionInboundMcpOAuthClientRegistered.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth client registered'**
  String get auditActionInboundMcpOAuthClientRegistered;

  /// No description provided for @auditActionInboundMcpOAuthAuthorizeRateLimited.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth authorize rate limited'**
  String get auditActionInboundMcpOAuthAuthorizeRateLimited;

  /// No description provided for @auditActionInboundMcpOAuthAuthorizeRequested.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth authorization requested'**
  String get auditActionInboundMcpOAuthAuthorizeRequested;

  /// No description provided for @auditActionInboundMcpOAuthAuthorizeApproved.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth authorization approved'**
  String get auditActionInboundMcpOAuthAuthorizeApproved;

  /// No description provided for @auditActionInboundMcpOAuthAuthorizeDenied.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth authorization denied'**
  String get auditActionInboundMcpOAuthAuthorizeDenied;

  /// No description provided for @auditActionInboundMcpOAuthTokenRejected.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth token rejected'**
  String get auditActionInboundMcpOAuthTokenRejected;

  /// No description provided for @auditActionInboundMcpOAuthTokenIssued.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth token issued'**
  String get auditActionInboundMcpOAuthTokenIssued;

  /// No description provided for @auditActionInboundMcpOAuthTokenRefreshed.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth token refreshed'**
  String get auditActionInboundMcpOAuthTokenRefreshed;

  /// No description provided for @auditActionInboundMcpOAuthRefreshReuseDetected.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth refresh token reuse detected'**
  String get auditActionInboundMcpOAuthRefreshReuseDetected;

  /// No description provided for @auditActionInboundMcpOAuthTokenRevoked.
  ///
  /// In en, this message translates to:
  /// **'MCP OAuth token revoked'**
  String get auditActionInboundMcpOAuthTokenRevoked;

  /// No description provided for @auditActionInboundMcpSubscriptionCreated.
  ///
  /// In en, this message translates to:
  /// **'MCP Events subscription created'**
  String get auditActionInboundMcpSubscriptionCreated;

  /// No description provided for @auditActionInboundMcpSubscriptionRevoked.
  ///
  /// In en, this message translates to:
  /// **'MCP Events subscription revoked'**
  String get auditActionInboundMcpSubscriptionRevoked;

  /// No description provided for @auditActionInboundMcpEventDelivered.
  ///
  /// In en, this message translates to:
  /// **'MCP Event delivered'**
  String get auditActionInboundMcpEventDelivered;

  /// No description provided for @auditActionInboundMcpEventDeliveryFailed.
  ///
  /// In en, this message translates to:
  /// **'MCP Event delivery failed'**
  String get auditActionInboundMcpEventDeliveryFailed;

  /// No description provided for @auditActionInboundA2aPeerCreated.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A peer created'**
  String get auditActionInboundA2aPeerCreated;

  /// No description provided for @auditActionInboundA2aPeerPolicyUpdated.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A peer policy updated'**
  String get auditActionInboundA2aPeerPolicyUpdated;

  /// No description provided for @auditActionInboundA2aPeerTokenRotated.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A peer token rotated'**
  String get auditActionInboundA2aPeerTokenRotated;

  /// No description provided for @auditActionInboundA2aPeerRevoked.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A peer revoked'**
  String get auditActionInboundA2aPeerRevoked;

  /// No description provided for @auditActionInboundA2aPeerDeleted.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A peer deleted'**
  String get auditActionInboundA2aPeerDeleted;

  /// No description provided for @auditActionInboundA2aOriginRejected.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A origin rejected'**
  String get auditActionInboundA2aOriginRejected;

  /// No description provided for @auditActionInboundA2aAuthFailed.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A authentication failed'**
  String get auditActionInboundA2aAuthFailed;

  /// No description provided for @auditActionInboundA2aRateLimited.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A request rate limited'**
  String get auditActionInboundA2aRateLimited;

  /// No description provided for @auditActionInboundA2aDenied.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A request denied'**
  String get auditActionInboundA2aDenied;

  /// No description provided for @auditActionInboundA2aCardRead.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A agent card read'**
  String get auditActionInboundA2aCardRead;

  /// No description provided for @auditActionInboundA2aTaskSubmitted.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A task submitted'**
  String get auditActionInboundA2aTaskSubmitted;

  /// No description provided for @auditActionInboundA2aTaskRead.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A task read'**
  String get auditActionInboundA2aTaskRead;

  /// No description provided for @auditActionInboundA2aTaskCancelled.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A task cancelled'**
  String get auditActionInboundA2aTaskCancelled;

  /// No description provided for @auditActionChannelBindingCreated.
  ///
  /// In en, this message translates to:
  /// **'Channel binding created'**
  String get auditActionChannelBindingCreated;

  /// No description provided for @auditActionChannelBindingTokensRotated.
  ///
  /// In en, this message translates to:
  /// **'Channel binding tokens rotated'**
  String get auditActionChannelBindingTokensRotated;

  /// No description provided for @auditActionChannelBindingRevoked.
  ///
  /// In en, this message translates to:
  /// **'Channel binding revoked'**
  String get auditActionChannelBindingRevoked;

  /// No description provided for @auditActionChannelBindingDeleted.
  ///
  /// In en, this message translates to:
  /// **'Channel binding deleted'**
  String get auditActionChannelBindingDeleted;

  /// No description provided for @auditActionChannelInboundAccepted.
  ///
  /// In en, this message translates to:
  /// **'Channel inbound message accepted'**
  String get auditActionChannelInboundAccepted;

  /// No description provided for @auditActionChannelInboundRejected.
  ///
  /// In en, this message translates to:
  /// **'Channel inbound message rejected'**
  String get auditActionChannelInboundRejected;

  /// No description provided for @auditActionChannelDeliverySent.
  ///
  /// In en, this message translates to:
  /// **'Channel reply delivered'**
  String get auditActionChannelDeliverySent;

  /// No description provided for @auditActionChannelDeliveryDropped.
  ///
  /// In en, this message translates to:
  /// **'Channel reply dropped'**
  String get auditActionChannelDeliveryDropped;

  /// No description provided for @auditActionChannelDeliveryGone.
  ///
  /// In en, this message translates to:
  /// **'Channel destination gone'**
  String get auditActionChannelDeliveryGone;

  /// No description provided for @auditActionChannelDeliveryUncertain.
  ///
  /// In en, this message translates to:
  /// **'Channel delivery outcome uncertain'**
  String get auditActionChannelDeliveryUncertain;

  /// No description provided for @auditActionWebhookCreated.
  ///
  /// In en, this message translates to:
  /// **'Outbound webhook created'**
  String get auditActionWebhookCreated;

  /// No description provided for @auditActionWebhookRevoked.
  ///
  /// In en, this message translates to:
  /// **'Outbound webhook revoked'**
  String get auditActionWebhookRevoked;

  /// No description provided for @auditActionWebhookDeleted.
  ///
  /// In en, this message translates to:
  /// **'Outbound webhook deleted'**
  String get auditActionWebhookDeleted;

  /// No description provided for @auditActionWebhookTriggered.
  ///
  /// In en, this message translates to:
  /// **'Outbound webhook triggered'**
  String get auditActionWebhookTriggered;

  /// No description provided for @auditActionA2aPeerRegistered.
  ///
  /// In en, this message translates to:
  /// **'A2A peer registered'**
  String get auditActionA2aPeerRegistered;

  /// No description provided for @auditActionA2aPeerEnabled.
  ///
  /// In en, this message translates to:
  /// **'A2A peer enabled'**
  String get auditActionA2aPeerEnabled;

  /// No description provided for @auditActionA2aPeerDisabled.
  ///
  /// In en, this message translates to:
  /// **'A2A peer disabled'**
  String get auditActionA2aPeerDisabled;

  /// No description provided for @auditActionA2aPeerCardRefreshed.
  ///
  /// In en, this message translates to:
  /// **'A2A peer card refreshed'**
  String get auditActionA2aPeerCardRefreshed;

  /// No description provided for @auditActionA2aPeerCredentialRotated.
  ///
  /// In en, this message translates to:
  /// **'A2A peer credential rotated'**
  String get auditActionA2aPeerCredentialRotated;

  /// No description provided for @auditActionA2aPeerCredentialCleared.
  ///
  /// In en, this message translates to:
  /// **'A2A peer credential cleared'**
  String get auditActionA2aPeerCredentialCleared;

  /// No description provided for @auditActionA2aPeerDeleted.
  ///
  /// In en, this message translates to:
  /// **'A2A peer deleted'**
  String get auditActionA2aPeerDeleted;

  /// No description provided for @auditActionMemorySensitivityChanged.
  ///
  /// In en, this message translates to:
  /// **'Memory sensitivity changed'**
  String get auditActionMemorySensitivityChanged;

  /// No description provided for @auditActionMemorySensitivityOverrideSet.
  ///
  /// In en, this message translates to:
  /// **'Memory sensitivity override saved'**
  String get auditActionMemorySensitivityOverrideSet;

  /// No description provided for @auditActionMemorySensitivityOverrideRevoked.
  ///
  /// In en, this message translates to:
  /// **'Memory sensitivity override revoked'**
  String get auditActionMemorySensitivityOverrideRevoked;

  /// No description provided for @auditActionMemorySensitivityOverrideUsed.
  ///
  /// In en, this message translates to:
  /// **'Memory sensitivity override used'**
  String get auditActionMemorySensitivityOverrideUsed;

  /// No description provided for @auditActionMemorySessionSettingsChanged.
  ///
  /// In en, this message translates to:
  /// **'Conversation memory settings changed'**
  String get auditActionMemorySessionSettingsChanged;

  /// No description provided for @auditActionMemoryCandidateExtracted.
  ///
  /// In en, this message translates to:
  /// **'Memory candidate auto-extracted'**
  String get auditActionMemoryCandidateExtracted;

  /// No description provided for @auditActionMemoryCandidateExpired.
  ///
  /// In en, this message translates to:
  /// **'Auto-extracted memory candidate expired'**
  String get auditActionMemoryCandidateExpired;

  /// No description provided for @auditActionMemoryAutoExtractChanged.
  ///
  /// In en, this message translates to:
  /// **'Memory auto-extraction setting changed'**
  String get auditActionMemoryAutoExtractChanged;

  /// No description provided for @auditActionMemoryNoteSuperseded.
  ///
  /// In en, this message translates to:
  /// **'Memory belief superseded'**
  String get auditActionMemoryNoteSuperseded;

  /// No description provided for @auditActionMemoryNoteReverted.
  ///
  /// In en, this message translates to:
  /// **'Memory belief reverted'**
  String get auditActionMemoryNoteReverted;

  /// No description provided for @auditActionMemoryNoteDeleted.
  ///
  /// In en, this message translates to:
  /// **'Memory belief deleted'**
  String get auditActionMemoryNoteDeleted;

  /// No description provided for @auditActionMessageDeleted.
  ///
  /// In en, this message translates to:
  /// **'Conversation message deleted'**
  String get auditActionMessageDeleted;

  /// No description provided for @auditActionMcpOperationStarted.
  ///
  /// In en, this message translates to:
  /// **'Remote MCP operation started'**
  String get auditActionMcpOperationStarted;

  /// No description provided for @auditActionMcpOperationUpdated.
  ///
  /// In en, this message translates to:
  /// **'Remote MCP operation updated'**
  String get auditActionMcpOperationUpdated;

  /// No description provided for @auditActionMcpOperationCancelRequested.
  ///
  /// In en, this message translates to:
  /// **'Remote MCP operation cancel requested'**
  String get auditActionMcpOperationCancelRequested;

  /// No description provided for @auditActionMcpOperationFinished.
  ///
  /// In en, this message translates to:
  /// **'Remote MCP operation finished'**
  String get auditActionMcpOperationFinished;

  /// No description provided for @auditActionMcpElicitationRequested.
  ///
  /// In en, this message translates to:
  /// **'MCP form input requested'**
  String get auditActionMcpElicitationRequested;

  /// No description provided for @auditActionMcpElicitationSubmitted.
  ///
  /// In en, this message translates to:
  /// **'MCP form input submitted'**
  String get auditActionMcpElicitationSubmitted;

  /// No description provided for @auditActionMcpElicitationDeclined.
  ///
  /// In en, this message translates to:
  /// **'MCP form input declined'**
  String get auditActionMcpElicitationDeclined;

  /// No description provided for @auditActionMcpElicitationRefused.
  ///
  /// In en, this message translates to:
  /// **'MCP form input refused'**
  String get auditActionMcpElicitationRefused;

  /// No description provided for @auditActionWatchCreated.
  ///
  /// In en, this message translates to:
  /// **'Watch created'**
  String get auditActionWatchCreated;

  /// No description provided for @auditActionWatchUpdated.
  ///
  /// In en, this message translates to:
  /// **'Watch updated'**
  String get auditActionWatchUpdated;

  /// No description provided for @auditActionWatchEnabled.
  ///
  /// In en, this message translates to:
  /// **'Watch enabled'**
  String get auditActionWatchEnabled;

  /// No description provided for @auditActionWatchDisabled.
  ///
  /// In en, this message translates to:
  /// **'Watch disabled'**
  String get auditActionWatchDisabled;

  /// No description provided for @auditActionWatchModeChanged.
  ///
  /// In en, this message translates to:
  /// **'Watch mode changed'**
  String get auditActionWatchModeChanged;

  /// No description provided for @auditActionWatchAutoEnabled.
  ///
  /// In en, this message translates to:
  /// **'Watch auto mode enabled'**
  String get auditActionWatchAutoEnabled;

  /// No description provided for @auditActionWatchResumed.
  ///
  /// In en, this message translates to:
  /// **'Watch resumed'**
  String get auditActionWatchResumed;

  /// No description provided for @auditActionWatchDeleted.
  ///
  /// In en, this message translates to:
  /// **'Watch deleted'**
  String get auditActionWatchDeleted;

  /// No description provided for @auditActionWatchSuspended.
  ///
  /// In en, this message translates to:
  /// **'Watch suspended'**
  String get auditActionWatchSuspended;

  /// No description provided for @auditActionWatchProposalAccepted.
  ///
  /// In en, this message translates to:
  /// **'Watch proposal accepted'**
  String get auditActionWatchProposalAccepted;

  /// No description provided for @auditActionWatchProposalDismissed.
  ///
  /// In en, this message translates to:
  /// **'Watch proposal dismissed'**
  String get auditActionWatchProposalDismissed;

  /// No description provided for @auditActionWatchThreadRewatched.
  ///
  /// In en, this message translates to:
  /// **'Watch thread re-watched'**
  String get auditActionWatchThreadRewatched;

  /// No description provided for @auditActionWatchThreadDetached.
  ///
  /// In en, this message translates to:
  /// **'Watch thread detached'**
  String get auditActionWatchThreadDetached;

  /// No description provided for @auditActionWatchThreadSessionFull.
  ///
  /// In en, this message translates to:
  /// **'Watch thread reached run limit'**
  String get auditActionWatchThreadSessionFull;

  /// No description provided for @auditActionTeamDelegate.
  ///
  /// In en, this message translates to:
  /// **'Task delegated to specialist'**
  String get auditActionTeamDelegate;

  /// No description provided for @auditActionTeamAsk.
  ///
  /// In en, this message translates to:
  /// **'Specialist brokered peer request'**
  String get auditActionTeamAsk;

  /// No description provided for @auditActionTeamHandoffCompleted.
  ///
  /// In en, this message translates to:
  /// **'Sandbox handoff ready'**
  String get auditActionTeamHandoffCompleted;

  /// No description provided for @auditActionTeamHandoffFailed.
  ///
  /// In en, this message translates to:
  /// **'Sandbox handoff failed'**
  String get auditActionTeamHandoffFailed;

  /// No description provided for @auditActionTeamProfileSaved.
  ///
  /// In en, this message translates to:
  /// **'Specialist profile saved'**
  String get auditActionTeamProfileSaved;

  /// No description provided for @auditActionSkillImportStaged.
  ///
  /// In en, this message translates to:
  /// **'Skill import staged'**
  String get auditActionSkillImportStaged;

  /// No description provided for @auditActionSkillImportInstalled.
  ///
  /// In en, this message translates to:
  /// **'Skill installed from quarantine'**
  String get auditActionSkillImportInstalled;

  /// No description provided for @auditActionSkillImportDiscarded.
  ///
  /// In en, this message translates to:
  /// **'Staged skill import discarded'**
  String get auditActionSkillImportDiscarded;

  /// No description provided for @auditActionSkillImportRolledBack.
  ///
  /// In en, this message translates to:
  /// **'Skill import rolled back'**
  String get auditActionSkillImportRolledBack;

  /// No description provided for @auditActionSkillDocumentSaved.
  ///
  /// In en, this message translates to:
  /// **'Skill document saved'**
  String get auditActionSkillDocumentSaved;

  /// No description provided for @auditActionServerSettingsUpdated.
  ///
  /// In en, this message translates to:
  /// **'Server settings updated'**
  String get auditActionServerSettingsUpdated;

  /// No description provided for @auditActionMcpServerHeadersUpdated.
  ///
  /// In en, this message translates to:
  /// **'MCP server headers updated'**
  String get auditActionMcpServerHeadersUpdated;

  /// No description provided for @auditActionMcpServerHeadersCleared.
  ///
  /// In en, this message translates to:
  /// **'MCP server headers cleared'**
  String get auditActionMcpServerHeadersCleared;

  /// No description provided for @auditActionMcpServerOAuthUpdated.
  ///
  /// In en, this message translates to:
  /// **'MCP server OAuth updated'**
  String get auditActionMcpServerOAuthUpdated;

  /// No description provided for @auditActionMcpServerOAuthCleared.
  ///
  /// In en, this message translates to:
  /// **'MCP server OAuth cleared'**
  String get auditActionMcpServerOAuthCleared;

  /// No description provided for @auditActionDevicePaired.
  ///
  /// In en, this message translates to:
  /// **'Device paired'**
  String get auditActionDevicePaired;

  /// No description provided for @auditActionDeviceTokenIssued.
  ///
  /// In en, this message translates to:
  /// **'Device token issued'**
  String get auditActionDeviceTokenIssued;

  /// No description provided for @auditActionDeviceRevoked.
  ///
  /// In en, this message translates to:
  /// **'Device revoked'**
  String get auditActionDeviceRevoked;

  /// No description provided for @auditActionBlindRelayConnected.
  ///
  /// In en, this message translates to:
  /// **'Blind relay connected'**
  String get auditActionBlindRelayConnected;

  /// No description provided for @auditActionBlindRelayOutage.
  ///
  /// In en, this message translates to:
  /// **'Blind relay outage'**
  String get auditActionBlindRelayOutage;

  /// No description provided for @auditActionBlindRelayEnvelopeRejected.
  ///
  /// In en, this message translates to:
  /// **'Blind relay envelope rejected'**
  String get auditActionBlindRelayEnvelopeRejected;

  /// No description provided for @auditActionBlindRelayPeerRevoked.
  ///
  /// In en, this message translates to:
  /// **'Blind relay peer revoked'**
  String get auditActionBlindRelayPeerRevoked;

  /// No description provided for @auditActionSessionSummarySaved.
  ///
  /// In en, this message translates to:
  /// **'Session summary saved'**
  String get auditActionSessionSummarySaved;

  /// No description provided for @auditActionSessionSummaryInvalidated.
  ///
  /// In en, this message translates to:
  /// **'Session summary invalidated'**
  String get auditActionSessionSummaryInvalidated;

  /// No description provided for @auditActionXToolCandidateCreated.
  ///
  /// In en, this message translates to:
  /// **'Custom tool candidate created'**
  String get auditActionXToolCandidateCreated;

  /// No description provided for @auditActionXToolCandidateProposed.
  ///
  /// In en, this message translates to:
  /// **'Custom tool candidate proposed'**
  String get auditActionXToolCandidateProposed;

  /// No description provided for @auditActionXToolCandidateUpdated.
  ///
  /// In en, this message translates to:
  /// **'Custom tool candidate updated'**
  String get auditActionXToolCandidateUpdated;

  /// No description provided for @auditActionXToolCandidateApproved.
  ///
  /// In en, this message translates to:
  /// **'Custom tool candidate approved'**
  String get auditActionXToolCandidateApproved;

  /// No description provided for @auditActionXToolCandidateRejected.
  ///
  /// In en, this message translates to:
  /// **'Custom tool candidate rejected'**
  String get auditActionXToolCandidateRejected;

  /// No description provided for @auditActionXToolCandidateEnabled.
  ///
  /// In en, this message translates to:
  /// **'Custom tool enabled'**
  String get auditActionXToolCandidateEnabled;

  /// No description provided for @auditActionXToolCandidateDisabled.
  ///
  /// In en, this message translates to:
  /// **'Custom tool disabled'**
  String get auditActionXToolCandidateDisabled;

  /// No description provided for @auditActionXToolCandidateDeleted.
  ///
  /// In en, this message translates to:
  /// **'Custom tool candidate deleted'**
  String get auditActionXToolCandidateDeleted;

  /// No description provided for @auditActionXToolCandidateTested.
  ///
  /// In en, this message translates to:
  /// **'Custom tool sandbox tests run'**
  String get auditActionXToolCandidateTested;

  /// No description provided for @auditActionXToolCandidateRolledBack.
  ///
  /// In en, this message translates to:
  /// **'Custom tool rolled back'**
  String get auditActionXToolCandidateRolledBack;

  /// No description provided for @auditActionXToolExecuted.
  ///
  /// In en, this message translates to:
  /// **'Custom tool executed'**
  String get auditActionXToolExecuted;

  /// No description provided for @auditActionSkillCatalogStaged.
  ///
  /// In en, this message translates to:
  /// **'Curated skill staged'**
  String get auditActionSkillCatalogStaged;

  /// No description provided for @auditActionSkillProposalCreated.
  ///
  /// In en, this message translates to:
  /// **'Skill proposal created'**
  String get auditActionSkillProposalCreated;

  /// No description provided for @auditActionSkillProposalAccepted.
  ///
  /// In en, this message translates to:
  /// **'Skill proposal accepted'**
  String get auditActionSkillProposalAccepted;

  /// No description provided for @auditActionSkillProposalRejected.
  ///
  /// In en, this message translates to:
  /// **'Skill proposal rejected'**
  String get auditActionSkillProposalRejected;

  /// No description provided for @auditActionSkillProposalRolledBack.
  ///
  /// In en, this message translates to:
  /// **'Skill proposal rolled back'**
  String get auditActionSkillProposalRolledBack;

  /// No description provided for @auditActionMcpCatalogImported.
  ///
  /// In en, this message translates to:
  /// **'Curated MCP server imported'**
  String get auditActionMcpCatalogImported;

  /// No description provided for @auditActionRetentionSweepCompleted.
  ///
  /// In en, this message translates to:
  /// **'Retention sweep completed'**
  String get auditActionRetentionSweepCompleted;

  /// No description provided for @auditActionDatabaseEncryptionMigrated.
  ///
  /// In en, this message translates to:
  /// **'Database encryption migrated'**
  String get auditActionDatabaseEncryptionMigrated;

  /// No description provided for @auditActionDatabaseEncryptionRolledBack.
  ///
  /// In en, this message translates to:
  /// **'Database encryption rolled back'**
  String get auditActionDatabaseEncryptionRolledBack;

  /// No description provided for @auditActionDatabaseKeyRotated.
  ///
  /// In en, this message translates to:
  /// **'Database encryption key rotated'**
  String get auditActionDatabaseKeyRotated;

  /// No description provided for @auditActionDatabaseLegacySkillRecoveryDropped.
  ///
  /// In en, this message translates to:
  /// **'Legacy skill recovery dropped'**
  String get auditActionDatabaseLegacySkillRecoveryDropped;

  /// No description provided for @auditActionDatabaseKeyLossRecovered.
  ///
  /// In en, this message translates to:
  /// **'Database key-loss recovery completed'**
  String get auditActionDatabaseKeyLossRecovered;

  /// No description provided for @auditActionDatabaseRetired.
  ///
  /// In en, this message translates to:
  /// **'Database cryptographically retired'**
  String get auditActionDatabaseRetired;

  /// No description provided for @auditActionDatabaseBackupCreated.
  ///
  /// In en, this message translates to:
  /// **'Database backup created'**
  String get auditActionDatabaseBackupCreated;

  /// No description provided for @auditActionDatabasePredecessorDestroyed.
  ///
  /// In en, this message translates to:
  /// **'Predecessor database destroyed'**
  String get auditActionDatabasePredecessorDestroyed;

  /// No description provided for @auditActionAutomationBlockedDatabaseLocked.
  ///
  /// In en, this message translates to:
  /// **'Automation skipped (database locked)'**
  String get auditActionAutomationBlockedDatabaseLocked;

  /// No description provided for @auditActionVoiceTranscribed.
  ///
  /// In en, this message translates to:
  /// **'Local audio transcribed'**
  String get auditActionVoiceTranscribed;

  /// No description provided for @auditActionVoiceSynthesized.
  ///
  /// In en, this message translates to:
  /// **'Local speech synthesized'**
  String get auditActionVoiceSynthesized;

  /// No description provided for @auditActionAttachmentUploaded.
  ///
  /// In en, this message translates to:
  /// **'Attachment uploaded'**
  String get auditActionAttachmentUploaded;

  /// No description provided for @auditActionAttachmentDeleted.
  ///
  /// In en, this message translates to:
  /// **'Attachment deleted'**
  String get auditActionAttachmentDeleted;

  /// No description provided for @auditActionAttachmentExpired.
  ///
  /// In en, this message translates to:
  /// **'Attachment expired'**
  String get auditActionAttachmentExpired;

  /// No description provided for @auditActionAttachmentCleanupFailed.
  ///
  /// In en, this message translates to:
  /// **'Attachment cleanup failed'**
  String get auditActionAttachmentCleanupFailed;

  /// No description provided for @auditActionReminderCreated.
  ///
  /// In en, this message translates to:
  /// **'Reminder created'**
  String get auditActionReminderCreated;

  /// No description provided for @auditActionReminderUpdated.
  ///
  /// In en, this message translates to:
  /// **'Reminder updated'**
  String get auditActionReminderUpdated;

  /// No description provided for @auditActionReminderSnoozed.
  ///
  /// In en, this message translates to:
  /// **'Reminder snoozed'**
  String get auditActionReminderSnoozed;

  /// No description provided for @auditActionReminderCompleted.
  ///
  /// In en, this message translates to:
  /// **'Reminder completed'**
  String get auditActionReminderCompleted;

  /// No description provided for @auditActionReminderCancelled.
  ///
  /// In en, this message translates to:
  /// **'Reminder cancelled'**
  String get auditActionReminderCancelled;

  /// No description provided for @auditActionReminderDeleted.
  ///
  /// In en, this message translates to:
  /// **'Reminder deleted'**
  String get auditActionReminderDeleted;

  /// No description provided for @auditActionIntegrationOAuthClientRegistered.
  ///
  /// In en, this message translates to:
  /// **'OAuth client registered'**
  String get auditActionIntegrationOAuthClientRegistered;

  /// No description provided for @auditActionIntegrationOAuthClientRevoked.
  ///
  /// In en, this message translates to:
  /// **'OAuth client revoked'**
  String get auditActionIntegrationOAuthClientRevoked;

  /// No description provided for @auditActionIntegrationOAuthClientDeleted.
  ///
  /// In en, this message translates to:
  /// **'OAuth client deleted'**
  String get auditActionIntegrationOAuthClientDeleted;

  /// No description provided for @auditActionIntegrationOAuthAuthStarted.
  ///
  /// In en, this message translates to:
  /// **'Integration OAuth started'**
  String get auditActionIntegrationOAuthAuthStarted;

  /// No description provided for @auditActionIntegrationOAuthAuthorized.
  ///
  /// In en, this message translates to:
  /// **'Integration OAuth authorized'**
  String get auditActionIntegrationOAuthAuthorized;

  /// No description provided for @auditActionIntegrationCredentialRotated.
  ///
  /// In en, this message translates to:
  /// **'Integration credential rotated'**
  String get auditActionIntegrationCredentialRotated;

  /// No description provided for @auditActionConnectorSourceDeleted.
  ///
  /// In en, this message translates to:
  /// **'Connector source items deleted'**
  String get auditActionConnectorSourceDeleted;

  /// No description provided for @auditActionLocalImportCommitted.
  ///
  /// In en, this message translates to:
  /// **'Local memory import committed'**
  String get auditActionLocalImportCommitted;

  /// No description provided for @auditActionLocalImportItemPromoted.
  ///
  /// In en, this message translates to:
  /// **'Local import item promoted'**
  String get auditActionLocalImportItemPromoted;

  /// No description provided for @auditActionLocalImportRolledBack.
  ///
  /// In en, this message translates to:
  /// **'Local memory import rolled back'**
  String get auditActionLocalImportRolledBack;

  /// No description provided for @auditActionAgentHarnessCreated.
  ///
  /// In en, this message translates to:
  /// **'Agent harness created'**
  String get auditActionAgentHarnessCreated;

  /// No description provided for @auditActionAgentHarnessUpdated.
  ///
  /// In en, this message translates to:
  /// **'Agent harness updated'**
  String get auditActionAgentHarnessUpdated;

  /// No description provided for @auditActionAgentHarnessDeleted.
  ///
  /// In en, this message translates to:
  /// **'Agent harness deleted'**
  String get auditActionAgentHarnessDeleted;

  /// No description provided for @auditActionSessionAgentHarnessSet.
  ///
  /// In en, this message translates to:
  /// **'Conversation routed to agent harness'**
  String get auditActionSessionAgentHarnessSet;

  /// No description provided for @auditActionSessionAgentHarnessCleared.
  ///
  /// In en, this message translates to:
  /// **'Conversation agent harness cleared'**
  String get auditActionSessionAgentHarnessCleared;

  /// No description provided for @auditActionSessionLocalEngineSet.
  ///
  /// In en, this message translates to:
  /// **'Conversation local engine set'**
  String get auditActionSessionLocalEngineSet;

  /// No description provided for @auditActionSessionLocalEngineCleared.
  ///
  /// In en, this message translates to:
  /// **'Conversation local engine cleared'**
  String get auditActionSessionLocalEngineCleared;

  /// No description provided for @auditPayloadStateUnspecifiedLabel.
  ///
  /// In en, this message translates to:
  /// **'State unknown'**
  String get auditPayloadStateUnspecifiedLabel;

  /// No description provided for @auditPayloadStateAbsentLabel.
  ///
  /// In en, this message translates to:
  /// **'No payload'**
  String get auditPayloadStateAbsentLabel;

  /// No description provided for @auditPayloadStatePresentLabel.
  ///
  /// In en, this message translates to:
  /// **'Redacted payload'**
  String get auditPayloadStatePresentLabel;

  /// No description provided for @auditPayloadStatePresentMetadataOnlyLabel.
  ///
  /// In en, this message translates to:
  /// **'Metadata only'**
  String get auditPayloadStatePresentMetadataOnlyLabel;

  /// No description provided for @auditPayloadStateScrubbedLabel.
  ///
  /// In en, this message translates to:
  /// **'Scrubbed'**
  String get auditPayloadStateScrubbedLabel;

  /// No description provided for @auditPayloadStateUnspecifiedDetail.
  ///
  /// In en, this message translates to:
  /// **'The server did not report a recognized payload state for this entry.'**
  String get auditPayloadStateUnspecifiedDetail;

  /// No description provided for @auditPayloadStateAbsentDetail.
  ///
  /// In en, this message translates to:
  /// **'No payload was ever stored for this entry.'**
  String get auditPayloadStateAbsentDetail;

  /// No description provided for @auditPayloadStatePresentMetadataOnlyDetail.
  ///
  /// In en, this message translates to:
  /// **'A payload was recorded, but no fields are disclosed under the read allowlist — either this action is metadata-only, or the stored payload could not be projected.'**
  String get auditPayloadStatePresentMetadataOnlyDetail;

  /// No description provided for @auditPayloadStateScrubbedTitle.
  ///
  /// In en, this message translates to:
  /// **'Payload scrubbed'**
  String get auditPayloadStateScrubbedTitle;

  /// No description provided for @auditPayloadStateScrubbedDetail.
  ///
  /// In en, this message translates to:
  /// **'Stored payload content was intentionally replaced with a deletion tombstone when its conversation or record was withdrawn. Structural metadata above is preserved.'**
  String get auditPayloadStateScrubbedDetail;

  /// No description provided for @auditExpandTooltip.
  ///
  /// In en, this message translates to:
  /// **'Inspect details'**
  String get auditExpandTooltip;

  /// No description provided for @auditCollapseTooltip.
  ///
  /// In en, this message translates to:
  /// **'Hide details'**
  String get auditCollapseTooltip;

  /// No description provided for @auditMetadataHeading.
  ///
  /// In en, this message translates to:
  /// **'Metadata'**
  String get auditMetadataHeading;

  /// No description provided for @auditPayloadHeading.
  ///
  /// In en, this message translates to:
  /// **'Allowlisted payload'**
  String get auditPayloadHeading;

  /// No description provided for @auditPayloadFooterNote.
  ///
  /// In en, this message translates to:
  /// **'Only allowlisted fields are shown. Raw payloads, tokens, and tool arguments are not returned. Approval comments and denial reasons appear as typed.'**
  String get auditPayloadFooterNote;

  /// No description provided for @auditFieldAuditId.
  ///
  /// In en, this message translates to:
  /// **'Audit ID'**
  String get auditFieldAuditId;

  /// No description provided for @auditFieldTimestamp.
  ///
  /// In en, this message translates to:
  /// **'Recorded at'**
  String get auditFieldTimestamp;

  /// No description provided for @auditFieldActorType.
  ///
  /// In en, this message translates to:
  /// **'Actor type'**
  String get auditFieldActorType;

  /// No description provided for @auditFieldActorId.
  ///
  /// In en, this message translates to:
  /// **'Actor ID'**
  String get auditFieldActorId;

  /// No description provided for @auditFieldCorrelationId.
  ///
  /// In en, this message translates to:
  /// **'Correlation ID'**
  String get auditFieldCorrelationId;

  /// No description provided for @auditFieldTarget.
  ///
  /// In en, this message translates to:
  /// **'Target'**
  String get auditFieldTarget;

  /// No description provided for @auditFilterByCorrelationAction.
  ///
  /// In en, this message translates to:
  /// **'Filter by correlation'**
  String get auditFilterByCorrelationAction;

  /// No description provided for @auditFilterByActionAction.
  ///
  /// In en, this message translates to:
  /// **'Filter by action'**
  String get auditFilterByActionAction;

  /// No description provided for @auditValueUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Unavailable'**
  String get auditValueUnavailable;

  /// No description provided for @auditValueEmpty.
  ///
  /// In en, this message translates to:
  /// **'(empty)'**
  String get auditValueEmpty;

  /// No description provided for @auditBoolYes.
  ///
  /// In en, this message translates to:
  /// **'Yes'**
  String get auditBoolYes;

  /// No description provided for @auditBoolNo.
  ///
  /// In en, this message translates to:
  /// **'No'**
  String get auditBoolNo;

  /// No description provided for @auditFieldToolName.
  ///
  /// In en, this message translates to:
  /// **'Tool'**
  String get auditFieldToolName;

  /// No description provided for @auditFieldServerName.
  ///
  /// In en, this message translates to:
  /// **'Server'**
  String get auditFieldServerName;

  /// No description provided for @auditFieldPhase.
  ///
  /// In en, this message translates to:
  /// **'Phase'**
  String get auditFieldPhase;

  /// No description provided for @auditFieldMemoryTarget.
  ///
  /// In en, this message translates to:
  /// **'Memory target'**
  String get auditFieldMemoryTarget;

  /// No description provided for @auditFieldCandidateKind.
  ///
  /// In en, this message translates to:
  /// **'Candidate kind'**
  String get auditFieldCandidateKind;

  /// No description provided for @auditFieldRevision.
  ///
  /// In en, this message translates to:
  /// **'Revision'**
  String get auditFieldRevision;

  /// No description provided for @auditFieldSettingsGroup.
  ///
  /// In en, this message translates to:
  /// **'Settings group'**
  String get auditFieldSettingsGroup;

  /// No description provided for @auditFieldElicitationRound.
  ///
  /// In en, this message translates to:
  /// **'Round'**
  String get auditFieldElicitationRound;

  /// No description provided for @auditFieldWatchActorScope.
  ///
  /// In en, this message translates to:
  /// **'Actor scope'**
  String get auditFieldWatchActorScope;

  /// No description provided for @auditFieldWatchConsent.
  ///
  /// In en, this message translates to:
  /// **'Auto consent'**
  String get auditFieldWatchConsent;

  /// No description provided for @auditFieldStatus.
  ///
  /// In en, this message translates to:
  /// **'Status'**
  String get auditFieldStatus;

  /// No description provided for @auditFieldReason.
  ///
  /// In en, this message translates to:
  /// **'Policy reason'**
  String get auditFieldReason;

  /// No description provided for @auditFieldDetailReason.
  ///
  /// In en, this message translates to:
  /// **'Reason'**
  String get auditFieldDetailReason;

  /// No description provided for @auditFieldSuspensionCause.
  ///
  /// In en, this message translates to:
  /// **'Suspension cause'**
  String get auditFieldSuspensionCause;

  /// No description provided for @auditFieldDuration.
  ///
  /// In en, this message translates to:
  /// **'Duration'**
  String get auditFieldDuration;

  /// No description provided for @auditFieldErrorCode.
  ///
  /// In en, this message translates to:
  /// **'Error code'**
  String get auditFieldErrorCode;

  /// No description provided for @auditFieldProvider.
  ///
  /// In en, this message translates to:
  /// **'Provider'**
  String get auditFieldProvider;

  /// No description provided for @auditFieldSummaryProvider.
  ///
  /// In en, this message translates to:
  /// **'Summary provider'**
  String get auditFieldSummaryProvider;

  /// No description provided for @auditFieldPlatform.
  ///
  /// In en, this message translates to:
  /// **'Platform'**
  String get auditFieldPlatform;

  /// No description provided for @auditFieldHostProfile.
  ///
  /// In en, this message translates to:
  /// **'Host profile'**
  String get auditFieldHostProfile;

  /// No description provided for @auditFieldDestinationType.
  ///
  /// In en, this message translates to:
  /// **'Destination type'**
  String get auditFieldDestinationType;

  /// No description provided for @auditFieldDisplayName.
  ///
  /// In en, this message translates to:
  /// **'Display name'**
  String get auditFieldDisplayName;

  /// No description provided for @auditFieldSpecialist.
  ///
  /// In en, this message translates to:
  /// **'Specialist'**
  String get auditFieldSpecialist;

  /// No description provided for @auditFieldSkillId.
  ///
  /// In en, this message translates to:
  /// **'Skill'**
  String get auditFieldSkillId;

  /// No description provided for @auditFieldWatchId.
  ///
  /// In en, this message translates to:
  /// **'Watch ID'**
  String get auditFieldWatchId;

  /// No description provided for @auditFieldUnattended.
  ///
  /// In en, this message translates to:
  /// **'Unattended'**
  String get auditFieldUnattended;

  /// No description provided for @auditFieldAutomationId.
  ///
  /// In en, this message translates to:
  /// **'Automation ID'**
  String get auditFieldAutomationId;

  /// No description provided for @auditFieldAutomationName.
  ///
  /// In en, this message translates to:
  /// **'Automation'**
  String get auditFieldAutomationName;

  /// No description provided for @auditFieldMethod.
  ///
  /// In en, this message translates to:
  /// **'Method'**
  String get auditFieldMethod;

  /// No description provided for @auditFieldRelayStageOrTarget.
  ///
  /// In en, this message translates to:
  /// **'Relay stage or target'**
  String get auditFieldRelayStageOrTarget;

  /// No description provided for @auditFieldElicitationMode.
  ///
  /// In en, this message translates to:
  /// **'Elicitation mode'**
  String get auditFieldElicitationMode;

  /// No description provided for @auditFieldEventName.
  ///
  /// In en, this message translates to:
  /// **'Event'**
  String get auditFieldEventName;

  /// No description provided for @auditFieldOAuthGrant.
  ///
  /// In en, this message translates to:
  /// **'OAuth grant'**
  String get auditFieldOAuthGrant;

  /// No description provided for @auditFieldAuthMode.
  ///
  /// In en, this message translates to:
  /// **'Auth mode'**
  String get auditFieldAuthMode;

  /// No description provided for @auditFieldRequestId.
  ///
  /// In en, this message translates to:
  /// **'Request ID'**
  String get auditFieldRequestId;

  /// No description provided for @auditFieldSummaryId.
  ///
  /// In en, this message translates to:
  /// **'Summary ID'**
  String get auditFieldSummaryId;

  /// No description provided for @auditFieldOperationId.
  ///
  /// In en, this message translates to:
  /// **'Operation ID'**
  String get auditFieldOperationId;

  /// No description provided for @auditFieldConnectionId.
  ///
  /// In en, this message translates to:
  /// **'Connection ID'**
  String get auditFieldConnectionId;

  /// No description provided for @auditFieldWatchEventId.
  ///
  /// In en, this message translates to:
  /// **'Watch event ID'**
  String get auditFieldWatchEventId;

  /// No description provided for @auditFieldWatchThreadId.
  ///
  /// In en, this message translates to:
  /// **'Watch thread ID'**
  String get auditFieldWatchThreadId;

  /// No description provided for @auditFieldRevisionRef.
  ///
  /// In en, this message translates to:
  /// **'Reference ID'**
  String get auditFieldRevisionRef;

  /// No description provided for @auditFieldImportOrRollbackId.
  ///
  /// In en, this message translates to:
  /// **'Import / rollback ID'**
  String get auditFieldImportOrRollbackId;

  /// No description provided for @auditFieldDeletedRuns.
  ///
  /// In en, this message translates to:
  /// **'Deleted runs'**
  String get auditFieldDeletedRuns;

  /// No description provided for @auditFieldDeletedMessages.
  ///
  /// In en, this message translates to:
  /// **'Deleted messages'**
  String get auditFieldDeletedMessages;

  /// No description provided for @auditFieldDecisionComment.
  ///
  /// In en, this message translates to:
  /// **'Decision comment'**
  String get auditFieldDecisionComment;

  /// No description provided for @auditFieldDenialReason.
  ///
  /// In en, this message translates to:
  /// **'Denial reason'**
  String get auditFieldDenialReason;

  /// No description provided for @auditRationaleEmpty.
  ///
  /// In en, this message translates to:
  /// **'No comment entered'**
  String get auditRationaleEmpty;

  /// No description provided for @auditDenialReasonEmpty.
  ///
  /// In en, this message translates to:
  /// **'No reason entered'**
  String get auditDenialReasonEmpty;

  /// No description provided for @auditRationaleTruncated.
  ///
  /// In en, this message translates to:
  /// **'Truncated to 512 bytes when recorded'**
  String get auditRationaleTruncated;

  /// No description provided for @auditFieldEndpointHost.
  ///
  /// In en, this message translates to:
  /// **'Endpoint host'**
  String get auditFieldEndpointHost;

  /// No description provided for @auditFieldRelayHost.
  ///
  /// In en, this message translates to:
  /// **'Relay host'**
  String get auditFieldRelayHost;

  /// No description provided for @auditFieldWatchDestination.
  ///
  /// In en, this message translates to:
  /// **'Destination'**
  String get auditFieldWatchDestination;

  /// No description provided for @auditFieldRedirectHost.
  ///
  /// In en, this message translates to:
  /// **'Redirect host'**
  String get auditFieldRedirectHost;

  /// No description provided for @auditFieldTokenFamily.
  ///
  /// In en, this message translates to:
  /// **'Token family'**
  String get auditFieldTokenFamily;

  /// No description provided for @auditFieldChangedFields.
  ///
  /// In en, this message translates to:
  /// **'Changed fields'**
  String get auditFieldChangedFields;

  /// No description provided for @auditFieldRequiredScope.
  ///
  /// In en, this message translates to:
  /// **'Required scope'**
  String get auditFieldRequiredScope;

  /// No description provided for @auditFieldRequestedFields.
  ///
  /// In en, this message translates to:
  /// **'Requested fields'**
  String get auditFieldRequestedFields;

  /// No description provided for @auditFieldAnsweredFields.
  ///
  /// In en, this message translates to:
  /// **'Answered fields'**
  String get auditFieldAnsweredFields;

  /// No description provided for @auditFieldEgressCategories.
  ///
  /// In en, this message translates to:
  /// **'Data categories'**
  String get auditFieldEgressCategories;

  /// No description provided for @auditFieldEgressCategoryUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unrecognized category'**
  String get auditFieldEgressCategoryUnknown;

  /// No description provided for @auditFieldEgressDecisionVersion.
  ///
  /// In en, this message translates to:
  /// **'Consent version'**
  String get auditFieldEgressDecisionVersion;

  /// No description provided for @auditFieldEgressConsentGrantedAt.
  ///
  /// In en, this message translates to:
  /// **'Consent granted at'**
  String get auditFieldEgressConsentGrantedAt;

  /// No description provided for @auditFieldMcpServerTier.
  ///
  /// In en, this message translates to:
  /// **'MCP server tier'**
  String get auditFieldMcpServerTier;

  /// No description provided for @auditFieldMcpServerUrl.
  ///
  /// In en, this message translates to:
  /// **'MCP server URL'**
  String get auditFieldMcpServerUrl;

  /// No description provided for @auditFieldAdopted.
  ///
  /// In en, this message translates to:
  /// **'Adopted'**
  String get auditFieldAdopted;

  /// No description provided for @auditFieldTokenConfigured.
  ///
  /// In en, this message translates to:
  /// **'Token configured'**
  String get auditFieldTokenConfigured;

  /// No description provided for @auditFieldRemoteDiscoveryAttempted.
  ///
  /// In en, this message translates to:
  /// **'Remote discovery attempted'**
  String get auditFieldRemoteDiscoveryAttempted;

  /// No description provided for @auditFieldDiscoverySucceeded.
  ///
  /// In en, this message translates to:
  /// **'Discovery succeeded'**
  String get auditFieldDiscoverySucceeded;

  /// No description provided for @auditFieldImportedServers.
  ///
  /// In en, this message translates to:
  /// **'Imported servers'**
  String get auditFieldImportedServers;

  /// No description provided for @auditFieldSkippedServers.
  ///
  /// In en, this message translates to:
  /// **'Skipped servers'**
  String get auditFieldSkippedServers;

  /// No description provided for @auditFieldRefusedServers.
  ///
  /// In en, this message translates to:
  /// **'Refused servers'**
  String get auditFieldRefusedServers;

  /// No description provided for @auditFieldToolPolicy.
  ///
  /// In en, this message translates to:
  /// **'Tool policy'**
  String get auditFieldToolPolicy;

  /// No description provided for @auditFieldDeviceId.
  ///
  /// In en, this message translates to:
  /// **'Device ID'**
  String get auditFieldDeviceId;

  /// No description provided for @auditFieldPublicKeyFingerprint.
  ///
  /// In en, this message translates to:
  /// **'Public key fingerprint'**
  String get auditFieldPublicKeyFingerprint;

  /// No description provided for @auditFieldTokenId.
  ///
  /// In en, this message translates to:
  /// **'Token ID'**
  String get auditFieldTokenId;

  /// No description provided for @auditFieldScopes.
  ///
  /// In en, this message translates to:
  /// **'Scopes'**
  String get auditFieldScopes;

  /// No description provided for @auditFieldToolRuntime.
  ///
  /// In en, this message translates to:
  /// **'Tool runtime'**
  String get auditFieldToolRuntime;

  /// No description provided for @auditFieldProposalKind.
  ///
  /// In en, this message translates to:
  /// **'Proposal kind'**
  String get auditFieldProposalKind;

  /// No description provided for @auditFieldProposalId.
  ///
  /// In en, this message translates to:
  /// **'Proposal ID'**
  String get auditFieldProposalId;

  /// No description provided for @auditFieldCatalogEntryId.
  ///
  /// In en, this message translates to:
  /// **'Catalog entry'**
  String get auditFieldCatalogEntryId;

  /// No description provided for @auditFieldOperationStage.
  ///
  /// In en, this message translates to:
  /// **'Operation'**
  String get auditFieldOperationStage;

  /// No description provided for @auditFieldBackupId.
  ///
  /// In en, this message translates to:
  /// **'Backup ID'**
  String get auditFieldBackupId;

  /// No description provided for @auditFieldRetention.
  ///
  /// In en, this message translates to:
  /// **'Retention'**
  String get auditFieldRetention;

  /// No description provided for @auditFieldRetentionSummary.
  ///
  /// In en, this message translates to:
  /// **'Sweep summary'**
  String get auditFieldRetentionSummary;

  /// No description provided for @auditFieldMimeType.
  ///
  /// In en, this message translates to:
  /// **'MIME type'**
  String get auditFieldMimeType;

  /// No description provided for @auditFieldAttachmentKind.
  ///
  /// In en, this message translates to:
  /// **'Attachment kind'**
  String get auditFieldAttachmentKind;

  /// No description provided for @auditFieldTimezone.
  ///
  /// In en, this message translates to:
  /// **'Timezone'**
  String get auditFieldTimezone;

  /// No description provided for @auditFieldOAuthRegistrationId.
  ///
  /// In en, this message translates to:
  /// **'OAuth registration ID'**
  String get auditFieldOAuthRegistrationId;

  /// No description provided for @auditFieldImportFormat.
  ///
  /// In en, this message translates to:
  /// **'Import format'**
  String get auditFieldImportFormat;

  /// No description provided for @auditFieldImportId.
  ///
  /// In en, this message translates to:
  /// **'Import ID'**
  String get auditFieldImportId;

  /// No description provided for @auditFieldHarnessVendor.
  ///
  /// In en, this message translates to:
  /// **'Harness vendor'**
  String get auditFieldHarnessVendor;

  /// No description provided for @auditFieldGovernanceMode.
  ///
  /// In en, this message translates to:
  /// **'Governance mode'**
  String get auditFieldGovernanceMode;

  /// No description provided for @auditFieldLocalEngine.
  ///
  /// In en, this message translates to:
  /// **'Local engine'**
  String get auditFieldLocalEngine;

  /// No description provided for @auditUnsupportedTitle.
  ///
  /// In en, this message translates to:
  /// **'Audit log unavailable'**
  String get auditUnsupportedTitle;

  /// No description provided for @auditUnsupportedBody.
  ///
  /// In en, this message translates to:
  /// **'This backend does not support reading the audit trail.'**
  String get auditUnsupportedBody;

  /// No description provided for @auditErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load the audit log'**
  String get auditErrorTitle;

  /// No description provided for @auditLoadMoreErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load more entries'**
  String get auditLoadMoreErrorTitle;

  /// No description provided for @auditEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No audit entries yet'**
  String get auditEmptyTitle;

  /// No description provided for @auditEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Actions recorded by the backend — approvals, tool calls, connections, MCP changes, and session deletions — will appear here.'**
  String get auditEmptyBody;

  /// No description provided for @auditEmptyFilteredTitle.
  ///
  /// In en, this message translates to:
  /// **'No matching audit entries'**
  String get auditEmptyFilteredTitle;

  /// No description provided for @auditEmptyFilteredBody.
  ///
  /// In en, this message translates to:
  /// **'No entries matched the active filters. Adjust or clear your filters to view the full trail.'**
  String get auditEmptyFilteredBody;

  /// No description provided for @auditEmptyActorFilteredTitle.
  ///
  /// In en, this message translates to:
  /// **'No loaded entries match actor \"{actor}\"'**
  String auditEmptyActorFilteredTitle(String actor);

  /// No description provided for @auditEmptyActorFilteredBody.
  ///
  /// In en, this message translates to:
  /// **'Clear the actor filter to view the other entries in this result.'**
  String get auditEmptyActorFilteredBody;

  /// No description provided for @auditEmptyActorFilteredBodyWithMore.
  ///
  /// In en, this message translates to:
  /// **'Clear the actor filter or load more pages to inspect additional entries.'**
  String get auditEmptyActorFilteredBodyWithMore;

  /// No description provided for @auditClearActorFilter.
  ///
  /// In en, this message translates to:
  /// **'Show all actors'**
  String get auditClearActorFilter;

  /// No description provided for @auditLoadMore.
  ///
  /// In en, this message translates to:
  /// **'Load more'**
  String get auditLoadMore;

  /// No description provided for @auditLoadingMore.
  ///
  /// In en, this message translates to:
  /// **'Loading...'**
  String get auditLoadingMore;

  /// No description provided for @auditCountShowing.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Showing 1 entry} other{Showing {count} entries}}'**
  String auditCountShowing(int count);

  /// No description provided for @auditCountShowingMore.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Showing 1 entry — more available} other{Showing {count} entries — more available}}'**
  String auditCountShowingMore(int count);

  /// No description provided for @auditCountShowingFiltered.
  ///
  /// In en, this message translates to:
  /// **'Showing {visible} of {loaded} loaded entries'**
  String auditCountShowingFiltered(int visible, int loaded);

  /// No description provided for @memorySensitivityLabel.
  ///
  /// In en, this message translates to:
  /// **'Sensitivity'**
  String get memorySensitivityLabel;

  /// No description provided for @memorySensitivityLocalOnly.
  ///
  /// In en, this message translates to:
  /// **'Local only'**
  String get memorySensitivityLocalOnly;

  /// No description provided for @memorySensitivityRemoteOk.
  ///
  /// In en, this message translates to:
  /// **'Remote OK'**
  String get memorySensitivityRemoteOk;

  /// No description provided for @memorySensitivityAgentShareable.
  ///
  /// In en, this message translates to:
  /// **'Agent shareable'**
  String get memorySensitivityAgentShareable;

  /// No description provided for @memorySensitivityUnspecified.
  ///
  /// In en, this message translates to:
  /// **'Local only (default)'**
  String get memorySensitivityUnspecified;

  /// No description provided for @memoryTierTogglePersona.
  ///
  /// In en, this message translates to:
  /// **'Use persona'**
  String get memoryTierTogglePersona;

  /// No description provided for @memoryTierToggleProfile.
  ///
  /// In en, this message translates to:
  /// **'Use profile'**
  String get memoryTierToggleProfile;

  /// No description provided for @memoryTierToggleBeliefs.
  ///
  /// In en, this message translates to:
  /// **'Use beliefs'**
  String get memoryTierToggleBeliefs;

  /// No description provided for @memoryTurnOffTooltip.
  ///
  /// In en, this message translates to:
  /// **'Turn off memory for this turn'**
  String get memoryTurnOffTooltip;

  /// No description provided for @memoryTurnOffActiveTooltip.
  ///
  /// In en, this message translates to:
  /// **'Memory is off for this turn (tap to restore)'**
  String get memoryTurnOffActiveTooltip;

  /// No description provided for @memorySessionControlsTitle.
  ///
  /// In en, this message translates to:
  /// **'Conversation memory'**
  String get memorySessionControlsTitle;

  /// No description provided for @memorySessionControlsAction.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get memorySessionControlsAction;

  /// No description provided for @memoryOverridesHeading.
  ///
  /// In en, this message translates to:
  /// **'Destination sensitivity overrides'**
  String get memoryOverridesHeading;

  /// No description provided for @memoryOverridesDescription.
  ///
  /// In en, this message translates to:
  /// **'Override sensitivity defaults for specific hosts or export targets. Every override creation, use, and revocation is recorded in the audit log.'**
  String get memoryOverridesDescription;

  /// No description provided for @memoryOverridesEmpty.
  ///
  /// In en, this message translates to:
  /// **'No destination sensitivity overrides configured.'**
  String get memoryOverridesEmpty;

  /// No description provided for @memoryOverrideTargetPersona.
  ///
  /// In en, this message translates to:
  /// **'Persona'**
  String get memoryOverrideTargetPersona;

  /// No description provided for @memoryOverrideTargetProfile.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get memoryOverrideTargetProfile;

  /// No description provided for @memoryOverrideTargetBelief.
  ///
  /// In en, this message translates to:
  /// **'Belief note'**
  String get memoryOverrideTargetBelief;

  /// No description provided for @memoryOverrideTargetBeliefWithId.
  ///
  /// In en, this message translates to:
  /// **'Belief {id}'**
  String memoryOverrideTargetBeliefWithId(String id);

  /// No description provided for @memoryOverrideDestRemoteModel.
  ///
  /// In en, this message translates to:
  /// **'Remote model'**
  String get memoryOverrideDestRemoteModel;

  /// No description provided for @memoryOverrideDestChannel.
  ///
  /// In en, this message translates to:
  /// **'Channel'**
  String get memoryOverrideDestChannel;

  /// No description provided for @memoryOverrideDestMcpExport.
  ///
  /// In en, this message translates to:
  /// **'MCP export'**
  String get memoryOverrideDestMcpExport;

  /// No description provided for @memoryOverrideDestA2A.
  ///
  /// In en, this message translates to:
  /// **'Agent-to-agent'**
  String get memoryOverrideDestA2A;

  /// No description provided for @memoryOverrideDestUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get memoryOverrideDestUnknown;

  /// No description provided for @memoryOverrideRowSummary.
  ///
  /// In en, this message translates to:
  /// **'{target} → {destinationKind} ({destination})'**
  String memoryOverrideRowSummary(
    String target,
    String destinationKind,
    String destination,
  );

  /// No description provided for @memoryOverrideAllowed.
  ///
  /// In en, this message translates to:
  /// **'Explicitly allowed'**
  String get memoryOverrideAllowed;

  /// No description provided for @memoryOverrideBlocked.
  ///
  /// In en, this message translates to:
  /// **'Explicitly blocked'**
  String get memoryOverrideBlocked;

  /// No description provided for @memoryOverrideRevoke.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get memoryOverrideRevoke;

  /// No description provided for @memoryOverrideNoteIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Note ID'**
  String get memoryOverrideNoteIdLabel;

  /// No description provided for @memoryOverrideDestinationLabel.
  ///
  /// In en, this message translates to:
  /// **'Destination (e.g. api.openai.com)'**
  String get memoryOverrideDestinationLabel;

  /// No description provided for @memoryOverrideAllowAction.
  ///
  /// In en, this message translates to:
  /// **'Allow'**
  String get memoryOverrideAllowAction;

  /// No description provided for @memoryOverrideBlockAction.
  ///
  /// In en, this message translates to:
  /// **'Block'**
  String get memoryOverrideBlockAction;

  /// No description provided for @memoryOverrideSaveAction.
  ///
  /// In en, this message translates to:
  /// **'Save override'**
  String get memoryOverrideSaveAction;

  /// No description provided for @inboundMcpSectionTitle.
  ///
  /// In en, this message translates to:
  /// **'Inbound MCP clients & events'**
  String get inboundMcpSectionTitle;

  /// No description provided for @inboundMcpSectionSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Scoped bearer credentials for external MCP hosts connecting to Turing\'s opt-in loopback server (for example OpenAI Dots, Claude Duet, Grok Bot, or Gemini Spark). Clients start with zero scopes; raw tokens are shown once and never stored.'**
  String get inboundMcpSectionSubtitle;

  /// No description provided for @inboundMcpRefreshTooltip.
  ///
  /// In en, this message translates to:
  /// **'Refresh inbound MCP clients'**
  String get inboundMcpRefreshTooltip;

  /// No description provided for @inboundMcpLoadErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load inbound MCP clients'**
  String get inboundMcpLoadErrorTitle;

  /// No description provided for @inboundMcpAddClientAction.
  ///
  /// In en, this message translates to:
  /// **'New inbound client'**
  String get inboundMcpAddClientAction;

  /// No description provided for @inboundMcpEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No inbound MCP clients'**
  String get inboundMcpEmptyTitle;

  /// No description provided for @inboundMcpEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Create a scoped client when you want an external agent host on this machine (or over a local tunnel) to call Turing\'s bounded MCP tools or subscribe to MCP Events.'**
  String get inboundMcpEmptyBody;

  /// No description provided for @inboundMcpStatusActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get inboundMcpStatusActive;

  /// No description provided for @inboundMcpStatusRevoked.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get inboundMcpStatusRevoked;

  /// No description provided for @inboundMcpStatusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get inboundMcpStatusUnknown;

  /// No description provided for @inboundMcpScopeMemoryRead.
  ///
  /// In en, this message translates to:
  /// **'Read memory'**
  String get inboundMcpScopeMemoryRead;

  /// No description provided for @inboundMcpScopeMemoryReadHint.
  ///
  /// In en, this message translates to:
  /// **'Search and read accepted memory notes (turing.memory.search, turing.memory.read)'**
  String get inboundMcpScopeMemoryReadHint;

  /// No description provided for @inboundMcpScopeMemoryPropose.
  ///
  /// In en, this message translates to:
  /// **'Propose memory'**
  String get inboundMcpScopeMemoryPropose;

  /// No description provided for @inboundMcpScopeMemoryProposeHint.
  ///
  /// In en, this message translates to:
  /// **'Draft untrusted proposals in inbox/ only — never changes active memory'**
  String get inboundMcpScopeMemoryProposeHint;

  /// No description provided for @inboundMcpScopeTasksSubmit.
  ///
  /// In en, this message translates to:
  /// **'Submit tasks'**
  String get inboundMcpScopeTasksSubmit;

  /// No description provided for @inboundMcpScopeTasksSubmitHint.
  ///
  /// In en, this message translates to:
  /// **'Start runs only in explicitly allowed conversation IDs under Turing\'s approval policy'**
  String get inboundMcpScopeTasksSubmitHint;

  /// No description provided for @inboundMcpScopeTasksRead.
  ///
  /// In en, this message translates to:
  /// **'Read task status'**
  String get inboundMcpScopeTasksRead;

  /// No description provided for @inboundMcpScopeTasksReadHint.
  ///
  /// In en, this message translates to:
  /// **'Inspect run status only for explicitly allowed conversation IDs'**
  String get inboundMcpScopeTasksReadHint;

  /// No description provided for @inboundMcpScopeEventsSubscribe.
  ///
  /// In en, this message translates to:
  /// **'Subscribe to MCP Events'**
  String get inboundMcpScopeEventsSubscribe;

  /// No description provided for @inboundMcpScopeEventsSubscribeHint.
  ///
  /// In en, this message translates to:
  /// **'Register signed HTTPS webhook callbacks for Turing events (max 16 per client)'**
  String get inboundMcpScopeEventsSubscribeHint;

  /// No description provided for @inboundMcpScopeTeamRead.
  ///
  /// In en, this message translates to:
  /// **'List specialist profiles'**
  String get inboundMcpScopeTeamRead;

  /// No description provided for @inboundMcpScopeTeamReadHint.
  ///
  /// In en, this message translates to:
  /// **'Inspect bounded metadata of active local specialists (turing.team.list) — never exposes raw instructions or secrets'**
  String get inboundMcpScopeTeamReadHint;

  /// No description provided for @inboundMcpScopeTeamDelegate.
  ///
  /// In en, this message translates to:
  /// **'Delegate to specialists'**
  String get inboundMcpScopeTeamDelegate;

  /// No description provided for @inboundMcpScopeTeamDelegateHint.
  ///
  /// In en, this message translates to:
  /// **'Queue tasks for active local specialists in explicitly allowed conversation IDs under Turing\'s approval policy (turing.tasks.delegate)'**
  String get inboundMcpScopeTeamDelegateHint;

  /// No description provided for @inboundMcpScopeMemoryTracesRead.
  ///
  /// In en, this message translates to:
  /// **'Read memory traces'**
  String get inboundMcpScopeMemoryTracesRead;

  /// No description provided for @inboundMcpScopeMemoryTracesReadHint.
  ///
  /// In en, this message translates to:
  /// **'Inspect content-free MEM-012 memory traces strictly for this client\'s own runs (turing.memory.traces)'**
  String get inboundMcpScopeMemoryTracesReadHint;

  /// No description provided for @inboundMcpScopeUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unrecognized scope'**
  String get inboundMcpScopeUnknown;

  /// No description provided for @inboundMcpNoScopesChip.
  ///
  /// In en, this message translates to:
  /// **'No scopes granted'**
  String get inboundMcpNoScopesChip;

  /// No description provided for @inboundMcpTokenHintLabel.
  ///
  /// In en, this message translates to:
  /// **'Token: {hint}'**
  String inboundMcpTokenHintLabel(String hint);

  /// No description provided for @inboundMcpActiveSubscriptionsCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 active subscription} other{{count} active subscriptions}}'**
  String inboundMcpActiveSubscriptionsCount(int count);

  /// No description provided for @inboundMcpAllowedSessionsLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed sessions: {sessions}'**
  String inboundMcpAllowedSessionsLabel(String sessions);

  /// No description provided for @inboundMcpLastUsedLabel.
  ///
  /// In en, this message translates to:
  /// **'Last used {timestamp}'**
  String inboundMcpLastUsedLabel(String timestamp);

  /// No description provided for @inboundMcpLastUsedNever.
  ///
  /// In en, this message translates to:
  /// **'Never used'**
  String get inboundMcpLastUsedNever;

  /// No description provided for @inboundMcpRevokedAtLabel.
  ///
  /// In en, this message translates to:
  /// **'Revoked {timestamp}'**
  String inboundMcpRevokedAtLabel(String timestamp);

  /// No description provided for @inboundMcpEditScopesAction.
  ///
  /// In en, this message translates to:
  /// **'Edit scopes'**
  String get inboundMcpEditScopesAction;

  /// No description provided for @inboundMcpRotateTokenAction.
  ///
  /// In en, this message translates to:
  /// **'Rotate token'**
  String get inboundMcpRotateTokenAction;

  /// No description provided for @inboundMcpRevokeAction.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get inboundMcpRevokeAction;

  /// No description provided for @inboundMcpDeleteAction.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get inboundMcpDeleteAction;

  /// No description provided for @inboundMcpCancelAction.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get inboundMcpCancelAction;

  /// No description provided for @inboundMcpCreateDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'New inbound MCP client'**
  String get inboundMcpCreateDialogTitle;

  /// No description provided for @inboundMcpNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Client name'**
  String get inboundMcpNameLabel;

  /// No description provided for @inboundMcpNameHelper.
  ///
  /// In en, this message translates to:
  /// **'For example \"OpenAI Dots\" or \"Claude Duet\" (up to 120 characters)'**
  String get inboundMcpNameHelper;

  /// No description provided for @inboundMcpScopesHeading.
  ///
  /// In en, this message translates to:
  /// **'Granted scopes (none selected by default)'**
  String get inboundMcpScopesHeading;

  /// No description provided for @inboundMcpAllowedSessionsFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed session IDs (optional)'**
  String get inboundMcpAllowedSessionsFieldLabel;

  /// No description provided for @inboundMcpAllowedSessionsFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'Comma- or newline-separated conversation IDs for tasks and session-scoped events (max 64)'**
  String get inboundMcpAllowedSessionsFieldHelper;

  /// No description provided for @inboundMcpCreateSubmit.
  ///
  /// In en, this message translates to:
  /// **'Create client'**
  String get inboundMcpCreateSubmit;

  /// No description provided for @inboundMcpCreatingSubmit.
  ///
  /// In en, this message translates to:
  /// **'Creating…'**
  String get inboundMcpCreatingSubmit;

  /// No description provided for @inboundMcpUpdateScopesTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit scopes for \"{name}\"'**
  String inboundMcpUpdateScopesTitle(String name);

  /// No description provided for @inboundMcpSaveScopesSubmit.
  ///
  /// In en, this message translates to:
  /// **'Save scopes'**
  String get inboundMcpSaveScopesSubmit;

  /// No description provided for @inboundMcpSavingSubmit.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get inboundMcpSavingSubmit;

  /// No description provided for @inboundMcpRotatingSubmit.
  ///
  /// In en, this message translates to:
  /// **'Rotating…'**
  String get inboundMcpRotatingSubmit;

  /// No description provided for @inboundMcpEditUnknownScopesWarning.
  ///
  /// In en, this message translates to:
  /// **'This client holds unrecognized scopes from a newer backend. Saving changes here will remove them.'**
  String get inboundMcpEditUnknownScopesWarning;

  /// No description provided for @inboundMcpNameRequiredError.
  ///
  /// In en, this message translates to:
  /// **'Enter a client name.'**
  String get inboundMcpNameRequiredError;

  /// No description provided for @inboundMcpNameTooLongError.
  ///
  /// In en, this message translates to:
  /// **'Client name must be 120 characters or fewer.'**
  String get inboundMcpNameTooLongError;

  /// No description provided for @inboundMcpAllowedSessionsTooManyError.
  ///
  /// In en, this message translates to:
  /// **'At most 64 allowed session IDs may be listed.'**
  String get inboundMcpAllowedSessionsTooManyError;

  /// No description provided for @inboundMcpAllowedSessionIdTooLongError.
  ///
  /// In en, this message translates to:
  /// **'Each session ID must be 256 characters or fewer.'**
  String get inboundMcpAllowedSessionIdTooLongError;

  /// No description provided for @inboundMcpRotateConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Rotate token for \"{name}\"?'**
  String inboundMcpRotateConfirmTitle(String name);

  /// No description provided for @inboundMcpRotateConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Rotating immediately invalidates the previous bearer token and returns a new token once. Update the external client with the new token.'**
  String get inboundMcpRotateConfirmBody;

  /// No description provided for @inboundMcpRevokeConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Revoke \"{name}\"?'**
  String inboundMcpRevokeConfirmTitle(String name);

  /// No description provided for @inboundMcpRevokeConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Revoking immediately invalidates this client\'s bearer token and stops delivery for its event subscriptions. The metadata record remains for audit visibility.'**
  String get inboundMcpRevokeConfirmBody;

  /// No description provided for @inboundMcpDeleteConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete \"{name}\"?'**
  String inboundMcpDeleteConfirmTitle(String name);

  /// No description provided for @inboundMcpDeleteConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Deleting permanently removes this client and all of its persisted MCP Events subscriptions. Audit records remain.'**
  String get inboundMcpDeleteConfirmBody;

  /// No description provided for @inboundMcpOneTimeTokenCreatedTitle.
  ///
  /// In en, this message translates to:
  /// **'Bearer token for \"{name}\"'**
  String inboundMcpOneTimeTokenCreatedTitle(String name);

  /// No description provided for @inboundMcpOneTimeTokenRotatedTitle.
  ///
  /// In en, this message translates to:
  /// **'New bearer token for \"{name}\"'**
  String inboundMcpOneTimeTokenRotatedTitle(String name);

  /// No description provided for @inboundMcpOneTimeTokenWarning.
  ///
  /// In en, this message translates to:
  /// **'Copy this bearer token now. Turing stores only its SHA-256 digest and can never display it again after you close this dialog.'**
  String get inboundMcpOneTimeTokenWarning;

  /// No description provided for @inboundMcpCopyTokenAction.
  ///
  /// In en, this message translates to:
  /// **'Copy token'**
  String get inboundMcpCopyTokenAction;

  /// No description provided for @inboundMcpTokenCopiedMessage.
  ///
  /// In en, this message translates to:
  /// **'Bearer token copied to clipboard.'**
  String get inboundMcpTokenCopiedMessage;

  /// No description provided for @inboundMcpDoneAction.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get inboundMcpDoneAction;

  /// No description provided for @inboundMcpMutationError.
  ///
  /// In en, this message translates to:
  /// **'Could not update \"{name}\": {error}'**
  String inboundMcpMutationError(String name, String error);

  /// No description provided for @inboundMcpSubscriptionsHeading.
  ///
  /// In en, this message translates to:
  /// **'MCP Events subscriptions'**
  String get inboundMcpSubscriptionsHeading;

  /// No description provided for @inboundMcpSubscriptionsLoadErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load MCP Events subscriptions'**
  String get inboundMcpSubscriptionsLoadErrorTitle;

  /// No description provided for @inboundMcpSubscriptionsEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'No persisted MCP Events webhook subscriptions.'**
  String get inboundMcpSubscriptionsEmptyBody;

  /// No description provided for @inboundMcpSubscriptionClientLabel.
  ///
  /// In en, this message translates to:
  /// **'Client: {client}'**
  String inboundMcpSubscriptionClientLabel(String client);

  /// No description provided for @inboundMcpSubscriptionExpiresLabel.
  ///
  /// In en, this message translates to:
  /// **'Expires {timestamp}'**
  String inboundMcpSubscriptionExpiresLabel(String timestamp);

  /// No description provided for @inboundMcpSubscriptionRevokeTitle.
  ///
  /// In en, this message translates to:
  /// **'Revoke \"{eventName}\" subscription?'**
  String inboundMcpSubscriptionRevokeTitle(String eventName);

  /// No description provided for @inboundMcpSubscriptionRevokeBody.
  ///
  /// In en, this message translates to:
  /// **'Turing will immediately stop delivering \"{eventName}\" webhooks to {callbackUrl}.'**
  String inboundMcpSubscriptionRevokeBody(String eventName, String callbackUrl);

  /// No description provided for @inboundMcpSubscriptionRevokeError.
  ///
  /// In en, this message translates to:
  /// **'Could not revoke subscription: {error}'**
  String inboundMcpSubscriptionRevokeError(String error);

  /// No description provided for @webhooksSectionTitle.
  ///
  /// In en, this message translates to:
  /// **'Outbound webhooks'**
  String get webhooksSectionTitle;

  /// No description provided for @webhooksSectionSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Governed HTTPS webhook targets (for example Grok Bot routines or Standard Webhooks receivers). Credentials are write-only and sealed on the backend; every run asks for remote egress consent and triggers default to \"Asks first\".'**
  String get webhooksSectionSubtitle;

  /// No description provided for @webhooksRefreshTooltip.
  ///
  /// In en, this message translates to:
  /// **'Refresh outbound webhooks'**
  String get webhooksRefreshTooltip;

  /// No description provided for @webhooksLoadErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load outbound webhooks'**
  String get webhooksLoadErrorTitle;

  /// No description provided for @webhooksStorageUnconfiguredTitle.
  ///
  /// In en, this message translates to:
  /// **'Webhook credential storage is not configured'**
  String get webhooksStorageUnconfiguredTitle;

  /// No description provided for @webhooksStorageUnconfiguredFallback.
  ///
  /// In en, this message translates to:
  /// **'Set TURING_INTEGRATION_KEY on the backend so outbound webhook credentials can be stored sealed.'**
  String get webhooksStorageUnconfiguredFallback;

  /// No description provided for @webhooksAddAction.
  ///
  /// In en, this message translates to:
  /// **'Add webhook'**
  String get webhooksAddAction;

  /// No description provided for @webhooksEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No outbound webhooks registered'**
  String get webhooksEmptyTitle;

  /// No description provided for @webhooksEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Register a public HTTPS webhook endpoint with Bearer or Standard Webhooks HMAC-SHA256 authentication to expose it through the governed webhooks.trigger tool.'**
  String get webhooksEmptyBody;

  /// No description provided for @webhooksStatusActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get webhooksStatusActive;

  /// No description provided for @webhooksStatusRevoked.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get webhooksStatusRevoked;

  /// No description provided for @webhooksStatusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get webhooksStatusUnknown;

  /// No description provided for @webhooksAuthBearer.
  ///
  /// In en, this message translates to:
  /// **'Bearer token'**
  String get webhooksAuthBearer;

  /// No description provided for @webhooksAuthStandardWebhooksHmac.
  ///
  /// In en, this message translates to:
  /// **'Standard Webhooks HMAC-SHA256'**
  String get webhooksAuthStandardWebhooksHmac;

  /// No description provided for @webhooksAuthUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown auth'**
  String get webhooksAuthUnknown;

  /// No description provided for @webhooksCredentialHintLabel.
  ///
  /// In en, this message translates to:
  /// **'Secret: {hint}'**
  String webhooksCredentialHintLabel(String hint);

  /// No description provided for @webhooksCredentialUnreadableWarning.
  ///
  /// In en, this message translates to:
  /// **'Stored credential cannot be decrypted with the backend\'s current key. Revoke or delete this webhook and register it again.'**
  String get webhooksCredentialUnreadableWarning;

  /// No description provided for @webhooksRevokedAtLabel.
  ///
  /// In en, this message translates to:
  /// **'Revoked {timestamp}'**
  String webhooksRevokedAtLabel(String timestamp);

  /// No description provided for @webhooksRevokeAction.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get webhooksRevokeAction;

  /// No description provided for @webhooksDeleteAction.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get webhooksDeleteAction;

  /// No description provided for @webhooksCancelAction.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get webhooksCancelAction;

  /// No description provided for @webhooksCreateDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Add outbound webhook'**
  String get webhooksCreateDialogTitle;

  /// No description provided for @webhooksNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Webhook slug'**
  String get webhooksNameLabel;

  /// No description provided for @webhooksNameHelper.
  ///
  /// In en, this message translates to:
  /// **'Lowercase letters, digits, \'.\', \'_\' or \'-\' (1–64 chars); passed as webhook_name'**
  String get webhooksNameHelper;

  /// No description provided for @webhooksDisplayNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Display name'**
  String get webhooksDisplayNameLabel;

  /// No description provided for @webhooksDisplayNameHelper.
  ///
  /// In en, this message translates to:
  /// **'Human-friendly label shown in egress disclosures (up to 64 chars)'**
  String get webhooksDisplayNameHelper;

  /// No description provided for @webhooksEndpointLabel.
  ///
  /// In en, this message translates to:
  /// **'Target HTTPS URL'**
  String get webhooksEndpointLabel;

  /// No description provided for @webhooksEndpointHelper.
  ///
  /// In en, this message translates to:
  /// **'Public HTTPS URL with no query string, fragment, or embedded credentials'**
  String get webhooksEndpointHelper;

  /// No description provided for @webhooksAuthModeLabel.
  ///
  /// In en, this message translates to:
  /// **'Authentication'**
  String get webhooksAuthModeLabel;

  /// No description provided for @webhooksBearerSecretLabel.
  ///
  /// In en, this message translates to:
  /// **'Bearer token'**
  String get webhooksBearerSecretLabel;

  /// No description provided for @webhooksBearerSecretHelper.
  ///
  /// In en, this message translates to:
  /// **'Write-only. Sent as Authorization: Bearer and never shown again.'**
  String get webhooksBearerSecretHelper;

  /// No description provided for @webhooksHmacSecretLabel.
  ///
  /// In en, this message translates to:
  /// **'Signing secret (whsec_…)'**
  String get webhooksHmacSecretLabel;

  /// No description provided for @webhooksHmacSecretHelper.
  ///
  /// In en, this message translates to:
  /// **'Write-only Standard Webhooks secret starting with whsec_. Never shown again.'**
  String get webhooksHmacSecretHelper;

  /// No description provided for @webhooksConsentLabel.
  ///
  /// In en, this message translates to:
  /// **'I acknowledge Turing may send JSON POST payloads to this remote HTTPS endpoint after per-run egress consent, and that this secret is write-only.'**
  String get webhooksConsentLabel;

  /// No description provided for @webhooksCreateSubmit.
  ///
  /// In en, this message translates to:
  /// **'Register webhook'**
  String get webhooksCreateSubmit;

  /// No description provided for @webhooksCreatingSubmit.
  ///
  /// In en, this message translates to:
  /// **'Registering…'**
  String get webhooksCreatingSubmit;

  /// No description provided for @webhooksNameInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Webhook slug must be 1–64 lowercase letters, digits, \'.\', \'_\' or \'-\', starting with a letter or digit.'**
  String get webhooksNameInvalidError;

  /// No description provided for @webhooksDisplayNameInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Display name must be 1–64 characters.'**
  String get webhooksDisplayNameInvalidError;

  /// No description provided for @webhooksEndpointInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Endpoint must be a public HTTPS URL without query parameters, fragments, or credentials.'**
  String get webhooksEndpointInvalidError;

  /// No description provided for @webhooksSecretRequiredError.
  ///
  /// In en, this message translates to:
  /// **'Enter a webhook secret.'**
  String get webhooksSecretRequiredError;

  /// No description provided for @webhooksHmacPrefixError.
  ///
  /// In en, this message translates to:
  /// **'Standard Webhooks signing secrets must start with whsec_.'**
  String get webhooksHmacPrefixError;

  /// No description provided for @webhooksRevokeConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Revoke \"{name}\"?'**
  String webhooksRevokeConfirmTitle(String name);

  /// No description provided for @webhooksRevokeConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Revoking destroys the sealed credential stored for this webhook immediately. The metadata record remains visible until deleted.'**
  String get webhooksRevokeConfirmBody;

  /// No description provided for @webhooksDeleteConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete \"{name}\"?'**
  String webhooksDeleteConfirmTitle(String name);

  /// No description provided for @webhooksDeleteConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Deleting permanently removes this webhook record and destroys any stored credential. Audit records remain.'**
  String get webhooksDeleteConfirmBody;

  /// No description provided for @webhooksMutationError.
  ///
  /// In en, this message translates to:
  /// **'Could not update \"{name}\": {error}'**
  String webhooksMutationError(String name, String error);

  /// No description provided for @webhooksToolPolicyHeading.
  ///
  /// In en, this message translates to:
  /// **'Webhook tool policy'**
  String get webhooksToolPolicyHeading;

  /// No description provided for @webhooksPolicySafe.
  ///
  /// In en, this message translates to:
  /// **'Runs freely'**
  String get webhooksPolicySafe;

  /// No description provided for @webhooksPolicyApprovalRequired.
  ///
  /// In en, this message translates to:
  /// **'Asks first'**
  String get webhooksPolicyApprovalRequired;

  /// No description provided for @webhooksPolicyDisabled.
  ///
  /// In en, this message translates to:
  /// **'Disabled'**
  String get webhooksPolicyDisabled;

  /// No description provided for @webhooksPolicyUpdateError.
  ///
  /// In en, this message translates to:
  /// **'Could not update webhook tool policy: {error}'**
  String webhooksPolicyUpdateError(String error);

  /// No description provided for @memoryAutoExtractTitle.
  ///
  /// In en, this message translates to:
  /// **'Local post-run candidate extraction'**
  String get memoryAutoExtractTitle;

  /// No description provided for @memoryAutoExtractDetail.
  ///
  /// In en, this message translates to:
  /// **'Extract candidate proposals strictly locally from your own messages after completed chats. Zero network egress; proposals land in Inbox as local-only drafts and never activate automatically.'**
  String get memoryAutoExtractDetail;

  /// No description provided for @memoryCandidateOriginAutoExtract.
  ///
  /// In en, this message translates to:
  /// **'Auto-extracted locally'**
  String get memoryCandidateOriginAutoExtract;

  /// No description provided for @memoryCandidateOriginTool.
  ///
  /// In en, this message translates to:
  /// **'Proposed during chat'**
  String get memoryCandidateOriginTool;

  /// No description provided for @memoryCandidateOriginExternalMcp.
  ///
  /// In en, this message translates to:
  /// **'Proposed via external MCP'**
  String get memoryCandidateOriginExternalMcp;

  /// No description provided for @memoryCandidateOriginUnspecified.
  ///
  /// In en, this message translates to:
  /// **'Proposal'**
  String get memoryCandidateOriginUnspecified;

  /// No description provided for @memoryEditBeforePromoteAction.
  ///
  /// In en, this message translates to:
  /// **'Edit before promoting'**
  String get memoryEditBeforePromoteAction;

  /// No description provided for @memoryCancelEditAction.
  ///
  /// In en, this message translates to:
  /// **'Cancel edit'**
  String get memoryCancelEditAction;

  /// No description provided for @memoryEditedProposalEmpty.
  ///
  /// In en, this message translates to:
  /// **'Enter the belief text you want to promote.'**
  String get memoryEditedProposalEmpty;

  /// No description provided for @memoryNoteSuperseded.
  ///
  /// In en, this message translates to:
  /// **'Superseded (excluded from current search and recall).'**
  String get memoryNoteSuperseded;

  /// No description provided for @memoryNoteSupersededBy.
  ///
  /// In en, this message translates to:
  /// **'Superseded by belief {noteId} (excluded from current search and recall).'**
  String memoryNoteSupersededBy(String noteId);

  /// No description provided for @memoryNoteRevisionCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 revision} other{{count} revisions}}'**
  String memoryNoteRevisionCount(int count);

  /// No description provided for @memoryNoteSupersedeAction.
  ///
  /// In en, this message translates to:
  /// **'Supersede'**
  String get memoryNoteSupersedeAction;

  /// No description provided for @memoryNoteRevisionsAction.
  ///
  /// In en, this message translates to:
  /// **'Revisions'**
  String get memoryNoteRevisionsAction;

  /// No description provided for @memoryNoteDeleteAction.
  ///
  /// In en, this message translates to:
  /// **'Delete belief'**
  String get memoryNoteDeleteAction;

  /// No description provided for @memorySupersedeDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Supersede belief'**
  String get memorySupersedeDialogTitle;

  /// No description provided for @memorySupersedeContentLabel.
  ///
  /// In en, this message translates to:
  /// **'Replacement belief text'**
  String get memorySupersedeContentLabel;

  /// No description provided for @memorySupersedeReasonLabel.
  ///
  /// In en, this message translates to:
  /// **'Reason for change (optional)'**
  String get memorySupersedeReasonLabel;

  /// No description provided for @memorySupersedeOtherLabel.
  ///
  /// In en, this message translates to:
  /// **'Also mark another belief superseded (optional)'**
  String get memorySupersedeOtherLabel;

  /// No description provided for @memorySupersedeNoneOption.
  ///
  /// In en, this message translates to:
  /// **'None'**
  String get memorySupersedeNoneOption;

  /// No description provided for @memoryRevisionsDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Revision history'**
  String get memoryRevisionsDialogTitle;

  /// No description provided for @memoryRevisionsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No revisions recorded yet.'**
  String get memoryRevisionsEmpty;

  /// No description provided for @memoryRevisionHeading.
  ///
  /// In en, this message translates to:
  /// **'Revision #{number} — {action}'**
  String memoryRevisionHeading(int number, String action);

  /// No description provided for @memoryRevisionCurrentBadge.
  ///
  /// In en, this message translates to:
  /// **'Current'**
  String get memoryRevisionCurrentBadge;

  /// No description provided for @memoryRevisionRevertAction.
  ///
  /// In en, this message translates to:
  /// **'Revert to this revision'**
  String get memoryRevisionRevertAction;

  /// No description provided for @memoryRevisionActionPromoted.
  ///
  /// In en, this message translates to:
  /// **'Promoted'**
  String get memoryRevisionActionPromoted;

  /// No description provided for @memoryRevisionActionSuperseded.
  ///
  /// In en, this message translates to:
  /// **'Superseded'**
  String get memoryRevisionActionSuperseded;

  /// No description provided for @memoryRevisionActionReverted.
  ///
  /// In en, this message translates to:
  /// **'Reverted'**
  String get memoryRevisionActionReverted;

  /// No description provided for @memoryRevisionActionReconciled.
  ///
  /// In en, this message translates to:
  /// **'Reconciled'**
  String get memoryRevisionActionReconciled;

  /// No description provided for @memoryRevisionActionUnspecified.
  ///
  /// In en, this message translates to:
  /// **'Updated'**
  String get memoryRevisionActionUnspecified;

  /// No description provided for @memoryDeleteNoteDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete belief?'**
  String get memoryDeleteNoteDialogTitle;

  /// No description provided for @memoryDeleteNoteDialogBody.
  ///
  /// In en, this message translates to:
  /// **'This removes the belief file from your vault along with its search index, provenance, and revision history. Deleted beliefs cannot be recalled after restart.'**
  String get memoryDeleteNoteDialogBody;

  /// No description provided for @memoryConfirmDeleteAction.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get memoryConfirmDeleteAction;

  /// No description provided for @chatDeleteMessageTooltip.
  ///
  /// In en, this message translates to:
  /// **'Delete message'**
  String get chatDeleteMessageTooltip;

  /// No description provided for @chatDeleteMessageDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete message?'**
  String get chatDeleteMessageDialogTitle;

  /// No description provided for @chatDeleteUserMessageDialogBody.
  ///
  /// In en, this message translates to:
  /// **'Deleting this message withdraws the turn, removes it from search, deletes inbox proposals derived from it, and withdraws beliefs whose only evidence came from it.'**
  String get chatDeleteUserMessageDialogBody;

  /// No description provided for @chatDeleteAssistantMessageDialogBody.
  ///
  /// In en, this message translates to:
  /// **'Deleting this reply removes it from the conversation and search index while keeping your prompt.'**
  String get chatDeleteAssistantMessageDialogBody;

  /// No description provided for @egressDialogLocalDelegationHeading.
  ///
  /// In en, this message translates to:
  /// **'Local specialist delegation'**
  String get egressDialogLocalDelegationHeading;

  /// No description provided for @egressDialogLocalDelegationDetail.
  ///
  /// In en, this message translates to:
  /// **'team/team.delegate is enabled for local-only specialists. Specialist work and joined results stay on this machine.'**
  String get egressDialogLocalDelegationDetail;

  /// No description provided for @inboundMcpAuthBearer.
  ///
  /// In en, this message translates to:
  /// **'Bearer token'**
  String get inboundMcpAuthBearer;

  /// No description provided for @inboundMcpAuthOAuthPublic.
  ///
  /// In en, this message translates to:
  /// **'OAuth 2.1 (PKCE public)'**
  String get inboundMcpAuthOAuthPublic;

  /// No description provided for @inboundMcpAuthOAuthConfidential.
  ///
  /// In en, this message translates to:
  /// **'OAuth 2.1 (confidential)'**
  String get inboundMcpAuthOAuthConfidential;

  /// No description provided for @inboundMcpAuthUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown auth'**
  String get inboundMcpAuthUnknown;

  /// No description provided for @inboundMcpHostProfileChip.
  ///
  /// In en, this message translates to:
  /// **'Host: {profile}'**
  String inboundMcpHostProfileChip(String profile);

  /// No description provided for @inboundMcpEgressGrantedChip.
  ///
  /// In en, this message translates to:
  /// **'Host egress granted'**
  String get inboundMcpEgressGrantedChip;

  /// No description provided for @inboundMcpEgressBlockedChip.
  ///
  /// In en, this message translates to:
  /// **'Host egress blocked'**
  String get inboundMcpEgressBlockedChip;

  /// No description provided for @inboundMcpMaxResponseBytesChip.
  ///
  /// In en, this message translates to:
  /// **'Max {bytes} B'**
  String inboundMcpMaxResponseBytesChip(String bytes);

  /// No description provided for @inboundMcpAllowedToolsLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed tools: {tools}'**
  String inboundMcpAllowedToolsLabel(String tools);

  /// No description provided for @inboundMcpRedirectUrisLabel.
  ///
  /// In en, this message translates to:
  /// **'Redirect URIs: {uris}'**
  String inboundMcpRedirectUrisLabel(String uris);

  /// No description provided for @inboundMcpEditEgressPolicyAction.
  ///
  /// In en, this message translates to:
  /// **'Edit egress & policy'**
  String get inboundMcpEditEgressPolicyAction;

  /// No description provided for @inboundMcpHostProfileFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'Host profile (optional)'**
  String get inboundMcpHostProfileFieldLabel;

  /// No description provided for @inboundMcpHostProfileFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'Preset or custom host identifier (up to 64 characters)'**
  String get inboundMcpHostProfileFieldHelper;

  /// No description provided for @inboundMcpHostPresetOpenAiDots.
  ///
  /// In en, this message translates to:
  /// **'OpenAI Dots'**
  String get inboundMcpHostPresetOpenAiDots;

  /// No description provided for @inboundMcpHostPresetClaudeDuet.
  ///
  /// In en, this message translates to:
  /// **'Claude Duet'**
  String get inboundMcpHostPresetClaudeDuet;

  /// No description provided for @inboundMcpHostPresetGrokBot.
  ///
  /// In en, this message translates to:
  /// **'Grok Bot'**
  String get inboundMcpHostPresetGrokBot;

  /// No description provided for @inboundMcpHostPresetGeminiSpark.
  ///
  /// In en, this message translates to:
  /// **'Gemini Spark'**
  String get inboundMcpHostPresetGeminiSpark;

  /// No description provided for @inboundMcpEgressGrantedFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'Allow responses to leave this machine for this host'**
  String get inboundMcpEgressGrantedFieldLabel;

  /// No description provided for @inboundMcpEgressGrantedFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'Required before remote OAuth hosts (OpenAI Dots, Claude Duet, Grok Bot, Gemini Spark) can call tools or keep MCP Events subscriptions active.'**
  String get inboundMcpEgressGrantedFieldHelper;

  /// No description provided for @inboundMcpMaxResponseBytesFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'Max response size (bytes)'**
  String get inboundMcpMaxResponseBytesFieldLabel;

  /// No description provided for @inboundMcpMaxResponseBytesFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'Bounded between 1,024 and 16,384 bytes (default 16,384)'**
  String get inboundMcpMaxResponseBytesFieldHelper;

  /// No description provided for @inboundMcpAllowedToolsFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed tools (optional)'**
  String get inboundMcpAllowedToolsFieldLabel;

  /// No description provided for @inboundMcpAllowedToolsFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'Comma- or newline-separated server/tool entries (max 64). Remote/recursive servers (integrations, web, webhooks, a2a, team) are refused.'**
  String get inboundMcpAllowedToolsFieldHelper;

  /// No description provided for @inboundMcpRedirectUrisFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'OAuth 2.1 redirect URIs (optional)'**
  String get inboundMcpRedirectUrisFieldLabel;

  /// No description provided for @inboundMcpRedirectUrisFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact HTTPS redirect URIs with no wildcards, queries, or fragments (max 8). Adding one configures OAuth 2.1 + PKCE.'**
  String get inboundMcpRedirectUrisFieldHelper;

  /// No description provided for @inboundMcpHostProfileTooLongError.
  ///
  /// In en, this message translates to:
  /// **'Host profile must be 64 characters or fewer.'**
  String get inboundMcpHostProfileTooLongError;

  /// No description provided for @inboundMcpMaxResponseBytesInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Max response size must be a whole number between 1,024 and 16,384 bytes.'**
  String get inboundMcpMaxResponseBytesInvalidError;

  /// No description provided for @inboundMcpAllowedToolsTooManyError.
  ///
  /// In en, this message translates to:
  /// **'At most 64 allowed tools may be listed.'**
  String get inboundMcpAllowedToolsTooManyError;

  /// No description provided for @inboundMcpAllowedToolInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Each allowed tool must use server/tool format (up to 256 bytes) without spaces or control characters.'**
  String get inboundMcpAllowedToolInvalidError;

  /// No description provided for @inboundMcpAllowedToolForbiddenServerError.
  ///
  /// In en, this message translates to:
  /// **'Server \"{server}\" cannot be allowlisted for inbound clients.'**
  String inboundMcpAllowedToolForbiddenServerError(String server);

  /// No description provided for @inboundMcpRedirectUrisTooManyError.
  ///
  /// In en, this message translates to:
  /// **'At most 8 OAuth redirect URIs may be listed.'**
  String get inboundMcpRedirectUrisTooManyError;

  /// No description provided for @inboundMcpRedirectUriInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Each redirect URI must be an exact HTTPS URL with no wildcards, query string, fragment, or credentials.'**
  String get inboundMcpRedirectUriInvalidError;

  /// No description provided for @inboundMcpUpdateEgressPolicyTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit egress & policy for \"{name}\"'**
  String inboundMcpUpdateEgressPolicyTitle(String name);

  /// No description provided for @inboundMcpSavePolicySubmit.
  ///
  /// In en, this message translates to:
  /// **'Save policy'**
  String get inboundMcpSavePolicySubmit;

  /// No description provided for @inboundMcpOAuthRequestsHeading.
  ///
  /// In en, this message translates to:
  /// **'OAuth 2.1 authorization requests'**
  String get inboundMcpOAuthRequestsHeading;

  /// No description provided for @inboundMcpOAuthPendingCount.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{1 pending} other{{count} pending}}'**
  String inboundMcpOAuthPendingCount(int count);

  /// No description provided for @inboundMcpOAuthLoadErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load OAuth 2.1 authorization requests'**
  String get inboundMcpOAuthLoadErrorTitle;

  /// No description provided for @inboundMcpOAuthEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'No pending or recent OAuth 2.1 + PKCE authorization requests. When an external host like OpenAI Dots, Claude Duet, Grok Bot, or Gemini Spark starts OAuth, approve or deny it here.'**
  String get inboundMcpOAuthEmptyBody;

  /// No description provided for @inboundMcpOAuthStatusPending.
  ///
  /// In en, this message translates to:
  /// **'Pending'**
  String get inboundMcpOAuthStatusPending;

  /// No description provided for @inboundMcpOAuthStatusApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get inboundMcpOAuthStatusApproved;

  /// No description provided for @inboundMcpOAuthStatusDenied.
  ///
  /// In en, this message translates to:
  /// **'Denied'**
  String get inboundMcpOAuthStatusDenied;

  /// No description provided for @inboundMcpOAuthStatusExpired.
  ///
  /// In en, this message translates to:
  /// **'Expired'**
  String get inboundMcpOAuthStatusExpired;

  /// No description provided for @inboundMcpOAuthStatusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get inboundMcpOAuthStatusUnknown;

  /// No description provided for @inboundMcpOAuthPkceChip.
  ///
  /// In en, this message translates to:
  /// **'PKCE S256'**
  String get inboundMcpOAuthPkceChip;

  /// No description provided for @inboundMcpOAuthRedirectUriLabel.
  ///
  /// In en, this message translates to:
  /// **'Redirect URI: {uri}'**
  String inboundMcpOAuthRedirectUriLabel(String uri);

  /// No description provided for @inboundMcpOAuthResourceLabel.
  ///
  /// In en, this message translates to:
  /// **'Resource: {resource}'**
  String inboundMcpOAuthResourceLabel(String resource);

  /// No description provided for @inboundMcpOAuthRequestedScopesLabel.
  ///
  /// In en, this message translates to:
  /// **'Requested scopes'**
  String get inboundMcpOAuthRequestedScopesLabel;

  /// No description provided for @inboundMcpOAuthApprovedScopesLabel.
  ///
  /// In en, this message translates to:
  /// **'Approved scopes'**
  String get inboundMcpOAuthApprovedScopesLabel;

  /// No description provided for @inboundMcpOAuthExpiresLabel.
  ///
  /// In en, this message translates to:
  /// **'Expires {timestamp}'**
  String inboundMcpOAuthExpiresLabel(String timestamp);

  /// No description provided for @inboundMcpOAuthDecidedLabel.
  ///
  /// In en, this message translates to:
  /// **'Decided {timestamp}'**
  String inboundMcpOAuthDecidedLabel(String timestamp);

  /// No description provided for @inboundMcpOAuthApproveAction.
  ///
  /// In en, this message translates to:
  /// **'Review & approve'**
  String get inboundMcpOAuthApproveAction;

  /// No description provided for @inboundMcpOAuthDenyAction.
  ///
  /// In en, this message translates to:
  /// **'Deny'**
  String get inboundMcpOAuthDenyAction;

  /// No description provided for @inboundMcpOAuthApproveDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Approve OAuth 2.1 request for \"{name}\"'**
  String inboundMcpOAuthApproveDialogTitle(String name);

  /// No description provided for @inboundMcpOAuthConsentDisclosure.
  ///
  /// In en, this message translates to:
  /// **'Approving issues a single-use PKCE S256 authorization code bound strictly to this redirect URI. Only grant the scopes, sessions, tools, and host egress you intend this external host to use.'**
  String get inboundMcpOAuthConsentDisclosure;

  /// No description provided for @inboundMcpOAuthRequestedUnknownScopesWarning.
  ///
  /// In en, this message translates to:
  /// **'This request asked for unrecognized scopes from a newer backend. Unrecognized scopes cannot be granted here.'**
  String get inboundMcpOAuthRequestedUnknownScopesWarning;

  /// No description provided for @inboundMcpOAuthApproveSubmit.
  ///
  /// In en, this message translates to:
  /// **'Approve & issue code'**
  String get inboundMcpOAuthApproveSubmit;

  /// No description provided for @inboundMcpOAuthApprovingSubmit.
  ///
  /// In en, this message translates to:
  /// **'Approving…'**
  String get inboundMcpOAuthApprovingSubmit;

  /// No description provided for @inboundMcpOAuthDenyConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Deny OAuth request for \"{name}\"?'**
  String inboundMcpOAuthDenyConfirmTitle(String name);

  /// No description provided for @inboundMcpOAuthDenyConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Denying cancels this pending authorization request immediately. No authorization code or token will be issued.'**
  String get inboundMcpOAuthDenyConfirmBody;

  /// No description provided for @inboundMcpOAuthDenyError.
  ///
  /// In en, this message translates to:
  /// **'Could not deny OAuth request: {error}'**
  String inboundMcpOAuthDenyError(String error);

  /// No description provided for @inboundMcpOAuthApprovedResultTitle.
  ///
  /// In en, this message translates to:
  /// **'Authorization code issued for \"{name}\"'**
  String inboundMcpOAuthApprovedResultTitle(String name);

  /// No description provided for @inboundMcpOAuthApprovedResultWarning.
  ///
  /// In en, this message translates to:
  /// **'Copy the authorization code or callback URL now if completing authorization manually. Turing stores only its SHA-256 digest and never displays this authorization code again.'**
  String get inboundMcpOAuthApprovedResultWarning;

  /// No description provided for @inboundMcpOAuthAuthCodeLabel.
  ///
  /// In en, this message translates to:
  /// **'Authorization code'**
  String get inboundMcpOAuthAuthCodeLabel;

  /// No description provided for @inboundMcpOAuthCallbackUrlLabel.
  ///
  /// In en, this message translates to:
  /// **'Callback URL'**
  String get inboundMcpOAuthCallbackUrlLabel;

  /// No description provided for @inboundMcpOAuthCopyCodeAction.
  ///
  /// In en, this message translates to:
  /// **'Copy code'**
  String get inboundMcpOAuthCopyCodeAction;

  /// No description provided for @inboundMcpOAuthCopyCallbackAction.
  ///
  /// In en, this message translates to:
  /// **'Copy callback URL'**
  String get inboundMcpOAuthCopyCallbackAction;

  /// No description provided for @inboundMcpOAuthCodeCopiedMessage.
  ///
  /// In en, this message translates to:
  /// **'Authorization code copied to clipboard.'**
  String get inboundMcpOAuthCodeCopiedMessage;

  /// No description provided for @inboundMcpOAuthCallbackCopiedMessage.
  ///
  /// In en, this message translates to:
  /// **'Callback URL copied to clipboard.'**
  String get inboundMcpOAuthCallbackCopiedMessage;

  /// No description provided for @inboundA2aSectionTitle.
  ///
  /// In en, this message translates to:
  /// **'Inbound A2A v1.0 peers'**
  String get inboundA2aSectionTitle;

  /// No description provided for @inboundA2aSectionSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Registered peer credentials for external Agent2Agent v1.0 callers reaching Turing\'s opt-in loopback server (A2A-002). Anonymous callers receive zero capability; peers start with zero scopes, run under MEM-017 agent_shareable memory isolation, and keep mutating approvals in Turing.'**
  String get inboundA2aSectionSubtitle;

  /// No description provided for @inboundA2aRefreshTooltip.
  ///
  /// In en, this message translates to:
  /// **'Refresh inbound A2A peers'**
  String get inboundA2aRefreshTooltip;

  /// No description provided for @inboundA2aLoadErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load inbound A2A peers'**
  String get inboundA2aLoadErrorTitle;

  /// No description provided for @inboundA2aAgentCardLabel.
  ///
  /// In en, this message translates to:
  /// **'Local Agent Card path'**
  String get inboundA2aAgentCardLabel;

  /// No description provided for @inboundA2aAgentCardHelper.
  ///
  /// In en, this message translates to:
  /// **'Served on the loopback A2A listener (default 127.0.0.1:3003) at /.well-known/agent-card.json and /v1/card. Requires a registered peer with card:read scope and A2A-Version: 1.0.'**
  String get inboundA2aAgentCardHelper;

  /// No description provided for @inboundA2aCopyCardPathAction.
  ///
  /// In en, this message translates to:
  /// **'Copy path'**
  String get inboundA2aCopyCardPathAction;

  /// No description provided for @inboundA2aCardPathCopiedMessage.
  ///
  /// In en, this message translates to:
  /// **'Agent Card path copied to clipboard.'**
  String get inboundA2aCardPathCopiedMessage;

  /// No description provided for @inboundA2aAddPeerAction.
  ///
  /// In en, this message translates to:
  /// **'New inbound A2A peer'**
  String get inboundA2aAddPeerAction;

  /// No description provided for @inboundA2aEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No inbound A2A peers'**
  String get inboundA2aEmptyTitle;

  /// No description provided for @inboundA2aEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Register a scoped bearer credential when you want an external A2A v1.0 agent to read Turing\'s Agent Card or submit bounded tasks to explicitly allowed conversations.'**
  String get inboundA2aEmptyBody;

  /// No description provided for @inboundA2aStatusActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get inboundA2aStatusActive;

  /// No description provided for @inboundA2aStatusRevoked.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get inboundA2aStatusRevoked;

  /// No description provided for @inboundA2aStatusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get inboundA2aStatusUnknown;

  /// No description provided for @inboundA2aScopeCardRead.
  ///
  /// In en, this message translates to:
  /// **'Read Agent Card'**
  String get inboundA2aScopeCardRead;

  /// No description provided for @inboundA2aScopeCardReadHint.
  ///
  /// In en, this message translates to:
  /// **'Fetch /.well-known/agent-card.json and /v1/card'**
  String get inboundA2aScopeCardReadHint;

  /// No description provided for @inboundA2aScopeTasksSubmit.
  ///
  /// In en, this message translates to:
  /// **'Submit tasks'**
  String get inboundA2aScopeTasksSubmit;

  /// No description provided for @inboundA2aScopeTasksSubmitHint.
  ///
  /// In en, this message translates to:
  /// **'Send messages via POST /message:send only in explicitly allowed sessions'**
  String get inboundA2aScopeTasksSubmitHint;

  /// No description provided for @inboundA2aScopeTasksRead.
  ///
  /// In en, this message translates to:
  /// **'Read task status'**
  String get inboundA2aScopeTasksRead;

  /// No description provided for @inboundA2aScopeTasksReadHint.
  ///
  /// In en, this message translates to:
  /// **'Poll task status via GET /tasks/<id> for this peer\'s tasks'**
  String get inboundA2aScopeTasksReadHint;

  /// No description provided for @inboundA2aScopeTasksCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel tasks'**
  String get inboundA2aScopeTasksCancel;

  /// No description provided for @inboundA2aScopeTasksCancelHint.
  ///
  /// In en, this message translates to:
  /// **'Cancel in-flight tasks via POST /tasks/<id>:cancel for this peer'**
  String get inboundA2aScopeTasksCancelHint;

  /// No description provided for @inboundA2aScopeUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unrecognized scope'**
  String get inboundA2aScopeUnknown;

  /// No description provided for @inboundA2aNoScopesChip.
  ///
  /// In en, this message translates to:
  /// **'No scopes granted'**
  String get inboundA2aNoScopesChip;

  /// No description provided for @inboundA2aTokenHintLabel.
  ///
  /// In en, this message translates to:
  /// **'Token: {hint}'**
  String inboundA2aTokenHintLabel(String hint);

  /// No description provided for @inboundA2aRateLimitChip.
  ///
  /// In en, this message translates to:
  /// **'{rpm} req/min'**
  String inboundA2aRateLimitChip(int rpm);

  /// No description provided for @inboundA2aMaxResponseBytesChip.
  ///
  /// In en, this message translates to:
  /// **'Max {bytes} B'**
  String inboundA2aMaxResponseBytesChip(String bytes);

  /// No description provided for @inboundA2aAllowedSessionsLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed sessions: {sessions}'**
  String inboundA2aAllowedSessionsLabel(String sessions);

  /// No description provided for @inboundA2aAllowedToolsLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed tools: {tools}'**
  String inboundA2aAllowedToolsLabel(String tools);

  /// No description provided for @inboundA2aAllowedSkillsLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed skills: {skills}'**
  String inboundA2aAllowedSkillsLabel(String skills);

  /// No description provided for @inboundA2aLastUsedLabel.
  ///
  /// In en, this message translates to:
  /// **'Last used {timestamp}'**
  String inboundA2aLastUsedLabel(String timestamp);

  /// No description provided for @inboundA2aLastUsedNever.
  ///
  /// In en, this message translates to:
  /// **'Never used'**
  String get inboundA2aLastUsedNever;

  /// No description provided for @inboundA2aRevokedAtLabel.
  ///
  /// In en, this message translates to:
  /// **'Revoked {timestamp}'**
  String inboundA2aRevokedAtLabel(String timestamp);

  /// No description provided for @inboundA2aEditPolicyAction.
  ///
  /// In en, this message translates to:
  /// **'Edit policy'**
  String get inboundA2aEditPolicyAction;

  /// No description provided for @inboundA2aRotateTokenAction.
  ///
  /// In en, this message translates to:
  /// **'Rotate token'**
  String get inboundA2aRotateTokenAction;

  /// No description provided for @inboundA2aRevokeAction.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get inboundA2aRevokeAction;

  /// No description provided for @inboundA2aDeleteAction.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get inboundA2aDeleteAction;

  /// No description provided for @inboundA2aCancelAction.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get inboundA2aCancelAction;

  /// No description provided for @inboundA2aDoneAction.
  ///
  /// In en, this message translates to:
  /// **'Done'**
  String get inboundA2aDoneAction;

  /// No description provided for @inboundA2aCreateDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'New inbound A2A peer'**
  String get inboundA2aCreateDialogTitle;

  /// No description provided for @inboundA2aUpdatePolicyTitle.
  ///
  /// In en, this message translates to:
  /// **'Edit policy for \"{name}\"'**
  String inboundA2aUpdatePolicyTitle(String name);

  /// No description provided for @inboundA2aNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Peer name'**
  String get inboundA2aNameLabel;

  /// No description provided for @inboundA2aNameHelper.
  ///
  /// In en, this message translates to:
  /// **'Unique label for the calling A2A agent (up to 120 characters)'**
  String get inboundA2aNameHelper;

  /// No description provided for @inboundA2aScopesHeading.
  ///
  /// In en, this message translates to:
  /// **'Granted scopes (none selected by default)'**
  String get inboundA2aScopesHeading;

  /// No description provided for @inboundA2aAllowedSessionsFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed session IDs (optional)'**
  String get inboundA2aAllowedSessionsFieldLabel;

  /// No description provided for @inboundA2aAllowedSessionsFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'Comma- or newline-separated chat session IDs this peer may target (max 64)'**
  String get inboundA2aAllowedSessionsFieldHelper;

  /// No description provided for @inboundA2aAllowedToolsFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed tools (optional)'**
  String get inboundA2aAllowedToolsFieldLabel;

  /// No description provided for @inboundA2aAllowedToolsFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'Comma- or newline-separated server/tool entries (max 64). Remote/recursive servers (integrations, web, webhooks, a2a, team) are refused.'**
  String get inboundA2aAllowedToolsFieldHelper;

  /// No description provided for @inboundA2aAllowedSkillsFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'Allowed skills (optional)'**
  String get inboundA2aAllowedSkillsFieldLabel;

  /// No description provided for @inboundA2aAllowedSkillsFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'One relative skill ID per line (max 64), e.g. dev/review'**
  String get inboundA2aAllowedSkillsFieldHelper;

  /// No description provided for @inboundA2aRateLimitFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'Rate limit (requests per minute)'**
  String get inboundA2aRateLimitFieldLabel;

  /// No description provided for @inboundA2aRateLimitFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'Between 1 and 600 requests per minute (default 30)'**
  String get inboundA2aRateLimitFieldHelper;

  /// No description provided for @inboundA2aMaxResponseBytesFieldLabel.
  ///
  /// In en, this message translates to:
  /// **'Max response size (bytes)'**
  String get inboundA2aMaxResponseBytesFieldLabel;

  /// No description provided for @inboundA2aMaxResponseBytesFieldHelper.
  ///
  /// In en, this message translates to:
  /// **'Between 1,024 and 16,384 bytes (default 4,096)'**
  String get inboundA2aMaxResponseBytesFieldHelper;

  /// No description provided for @inboundA2aCreateSubmit.
  ///
  /// In en, this message translates to:
  /// **'Create peer'**
  String get inboundA2aCreateSubmit;

  /// No description provided for @inboundA2aCreatingSubmit.
  ///
  /// In en, this message translates to:
  /// **'Creating…'**
  String get inboundA2aCreatingSubmit;

  /// No description provided for @inboundA2aSavePolicySubmit.
  ///
  /// In en, this message translates to:
  /// **'Save policy'**
  String get inboundA2aSavePolicySubmit;

  /// No description provided for @inboundA2aSavingSubmit.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get inboundA2aSavingSubmit;

  /// No description provided for @inboundA2aRotatingSubmit.
  ///
  /// In en, this message translates to:
  /// **'Rotating…'**
  String get inboundA2aRotatingSubmit;

  /// No description provided for @inboundA2aEditUnknownScopesWarning.
  ///
  /// In en, this message translates to:
  /// **'This peer holds unrecognized scopes from a newer backend. Saving changes here will remove them.'**
  String get inboundA2aEditUnknownScopesWarning;

  /// No description provided for @inboundA2aNameRequiredError.
  ///
  /// In en, this message translates to:
  /// **'Enter a peer name.'**
  String get inboundA2aNameRequiredError;

  /// No description provided for @inboundA2aNameTooLongError.
  ///
  /// In en, this message translates to:
  /// **'Peer name must be 120 characters or fewer.'**
  String get inboundA2aNameTooLongError;

  /// No description provided for @inboundA2aAllowedSessionsTooManyError.
  ///
  /// In en, this message translates to:
  /// **'At most 64 allowed session IDs may be listed.'**
  String get inboundA2aAllowedSessionsTooManyError;

  /// No description provided for @inboundA2aAllowedSessionIdTooLongError.
  ///
  /// In en, this message translates to:
  /// **'Each session ID must be 256 characters or fewer.'**
  String get inboundA2aAllowedSessionIdTooLongError;

  /// No description provided for @inboundA2aAllowedSkillsTooManyError.
  ///
  /// In en, this message translates to:
  /// **'At most 64 allowed skills may be listed.'**
  String get inboundA2aAllowedSkillsTooManyError;

  /// No description provided for @inboundA2aAllowedSkillInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Each skill ID must be a relative path (up to 256 bytes) without leading slash, \'..\', backslash, or control characters.'**
  String get inboundA2aAllowedSkillInvalidError;

  /// No description provided for @inboundA2aRateLimitInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Rate limit must be a whole number between 1 and 600 requests per minute.'**
  String get inboundA2aRateLimitInvalidError;

  /// No description provided for @inboundA2aMaxResponseBytesInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Max response size must be a whole number between 1,024 and 16,384 bytes.'**
  String get inboundA2aMaxResponseBytesInvalidError;

  /// No description provided for @inboundA2aRotateConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Rotate token for \"{name}\"?'**
  String inboundA2aRotateConfirmTitle(String name);

  /// No description provided for @inboundA2aRotateConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Rotating immediately invalidates the previous bearer token and displays a new token once. Update the external A2A peer with the replacement token.'**
  String get inboundA2aRotateConfirmBody;

  /// No description provided for @inboundA2aRevokeConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Revoke \"{name}\"?'**
  String inboundA2aRevokeConfirmTitle(String name);

  /// No description provided for @inboundA2aRevokeConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Revoking immediately invalidates this peer\'s bearer token and refuses all future A2A calls. Audit records remain.'**
  String get inboundA2aRevokeConfirmBody;

  /// No description provided for @inboundA2aDeleteConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete \"{name}\"?'**
  String inboundA2aDeleteConfirmTitle(String name);

  /// No description provided for @inboundA2aDeleteConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Deleting permanently removes this inbound A2A peer credential. Audit records remain.'**
  String get inboundA2aDeleteConfirmBody;

  /// No description provided for @inboundA2aOneTimeTokenCreatedTitle.
  ///
  /// In en, this message translates to:
  /// **'Bearer token for \"{name}\"'**
  String inboundA2aOneTimeTokenCreatedTitle(String name);

  /// No description provided for @inboundA2aOneTimeTokenRotatedTitle.
  ///
  /// In en, this message translates to:
  /// **'New bearer token for \"{name}\"'**
  String inboundA2aOneTimeTokenRotatedTitle(String name);

  /// No description provided for @inboundA2aOneTimeTokenWarning.
  ///
  /// In en, this message translates to:
  /// **'Copy this bearer token now. Turing stores only its SHA-256 digest and can never display it again after you close this dialog.'**
  String get inboundA2aOneTimeTokenWarning;

  /// No description provided for @inboundA2aCopyTokenAction.
  ///
  /// In en, this message translates to:
  /// **'Copy token'**
  String get inboundA2aCopyTokenAction;

  /// No description provided for @inboundA2aTokenCopiedMessage.
  ///
  /// In en, this message translates to:
  /// **'Bearer token copied to clipboard.'**
  String get inboundA2aTokenCopiedMessage;

  /// No description provided for @inboundA2aMutationError.
  ///
  /// In en, this message translates to:
  /// **'Could not update \"{name}\": {error}'**
  String inboundA2aMutationError(String name, String error);

  /// No description provided for @channelsSectionTitle.
  ///
  /// In en, this message translates to:
  /// **'Channels (Slack, Telegram, WhatsApp & Teams)'**
  String get channelsSectionTitle;

  /// No description provided for @channelsSectionSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Owner-only direct-message bindings over Slack Socket Mode, Telegram Bot API long-polling, or blind-relay webhook ingress for WhatsApp Cloud and Microsoft Teams — zero public ports on Turing. Group chats, channels, and unbound senders are refused before any model run or message storage.'**
  String get channelsSectionSubtitle;

  /// No description provided for @channelsRefreshTooltip.
  ///
  /// In en, this message translates to:
  /// **'Refresh channel bindings and deliveries'**
  String get channelsRefreshTooltip;

  /// No description provided for @channelsLoadErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load channel bindings'**
  String get channelsLoadErrorTitle;

  /// No description provided for @channelsCustodyNoticeTitle.
  ///
  /// In en, this message translates to:
  /// **'Third-party platform custody — not end-to-end encrypted'**
  String get channelsCustodyNoticeTitle;

  /// No description provided for @channelsCustodyNoticeBody.
  ///
  /// In en, this message translates to:
  /// **'Slack, Telegram, WhatsApp Business Cloud API (Meta), and Microsoft Teams receive and process direct-message traffic under each platform\'s third-party custody; Turing never claims consumer end-to-end encryption over any third-party messaging platform. Channel turns exclude local_only memory with cross-session recall off by default, and all mutating tool approvals remain strictly in Turing\'s native app.'**
  String get channelsCustodyNoticeBody;

  /// No description provided for @channelsStorageUnconfiguredTitle.
  ///
  /// In en, this message translates to:
  /// **'Channel token storage is not configured'**
  String get channelsStorageUnconfiguredTitle;

  /// No description provided for @channelsStorageUnconfiguredFallback.
  ///
  /// In en, this message translates to:
  /// **'Set TURING_INTEGRATION_KEY on the backend so write-only channel tokens can be stored sealed.'**
  String get channelsStorageUnconfiguredFallback;

  /// No description provided for @channelsAddBindingAction.
  ///
  /// In en, this message translates to:
  /// **'Bind channel DM'**
  String get channelsAddBindingAction;

  /// No description provided for @channelsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No channel bindings configured'**
  String get channelsEmptyTitle;

  /// No description provided for @channelsEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Bind your exact Slack DM, Telegram private DM, WhatsApp Cloud business number + phone number, or Microsoft Teams 1:1 personal chat to talk to Turing using write-only sealed credentials.'**
  String get channelsEmptyBody;

  /// No description provided for @channelsPlatformSlack.
  ///
  /// In en, this message translates to:
  /// **'Slack Socket Mode DM'**
  String get channelsPlatformSlack;

  /// No description provided for @channelsPlatformTelegram.
  ///
  /// In en, this message translates to:
  /// **'Telegram long-polling DM'**
  String get channelsPlatformTelegram;

  /// No description provided for @channelsPlatformWhatsApp.
  ///
  /// In en, this message translates to:
  /// **'WhatsApp Cloud DM'**
  String get channelsPlatformWhatsApp;

  /// No description provided for @channelsPlatformTeams.
  ///
  /// In en, this message translates to:
  /// **'Microsoft Teams 1:1 DM'**
  String get channelsPlatformTeams;

  /// No description provided for @channelsPlatformUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown platform'**
  String get channelsPlatformUnknown;

  /// No description provided for @channelsBindingStatusActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get channelsBindingStatusActive;

  /// No description provided for @channelsBindingStatusRevoked.
  ///
  /// In en, this message translates to:
  /// **'Revoked'**
  String get channelsBindingStatusRevoked;

  /// No description provided for @channelsBindingStatusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get channelsBindingStatusUnknown;

  /// No description provided for @channelsWorkspaceLabel.
  ///
  /// In en, this message translates to:
  /// **'Workspace: {id}'**
  String channelsWorkspaceLabel(String id);

  /// No description provided for @channelsOwnerUserLabel.
  ///
  /// In en, this message translates to:
  /// **'Owner: {id}'**
  String channelsOwnerUserLabel(String id);

  /// No description provided for @channelsDmChannelLabel.
  ///
  /// In en, this message translates to:
  /// **'DM channel: {id}'**
  String channelsDmChannelLabel(String id);

  /// No description provided for @channelsTelegramChatLabel.
  ///
  /// In en, this message translates to:
  /// **'Private chat: {id}'**
  String channelsTelegramChatLabel(String id);

  /// No description provided for @channelsWhatsAppPhoneNumberIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Phone Number ID: {id}'**
  String channelsWhatsAppPhoneNumberIdLabel(String id);

  /// No description provided for @channelsWhatsAppOwnerPhoneLabel.
  ///
  /// In en, this message translates to:
  /// **'Owner WhatsApp ID: {id}'**
  String channelsWhatsAppOwnerPhoneLabel(String id);

  /// No description provided for @channelsTeamsTenantLabel.
  ///
  /// In en, this message translates to:
  /// **'Entra tenant: {id}'**
  String channelsTeamsTenantLabel(String id);

  /// No description provided for @channelsTeamsOwnerAadLabel.
  ///
  /// In en, this message translates to:
  /// **'Owner AAD ID: {id}'**
  String channelsTeamsOwnerAadLabel(String id);

  /// No description provided for @channelsTeamsConversationLabel.
  ///
  /// In en, this message translates to:
  /// **'1:1 conversation: {id}'**
  String channelsTeamsConversationLabel(String id);

  /// No description provided for @channelsSessionLabel.
  ///
  /// In en, this message translates to:
  /// **'Session: {id}'**
  String channelsSessionLabel(String id);

  /// No description provided for @channelsAppTokenHintLabel.
  ///
  /// In en, this message translates to:
  /// **'App token: {hint}'**
  String channelsAppTokenHintLabel(String hint);

  /// No description provided for @channelsBotTokenHintLabel.
  ///
  /// In en, this message translates to:
  /// **'Bot token: {hint}'**
  String channelsBotTokenHintLabel(String hint);

  /// No description provided for @channelsSigningSecretHintLabel.
  ///
  /// In en, this message translates to:
  /// **'Signing secret: {hint}'**
  String channelsSigningSecretHintLabel(String hint);

  /// No description provided for @channelsPointerFallbackEnabledChip.
  ///
  /// In en, this message translates to:
  /// **'Oversize: app pointer'**
  String get channelsPointerFallbackEnabledChip;

  /// No description provided for @channelsPointerFallbackDisabledChip.
  ///
  /// In en, this message translates to:
  /// **'Oversize: drop content-free'**
  String get channelsPointerFallbackDisabledChip;

  /// No description provided for @channelsCredentialsUnreadableWarning.
  ///
  /// In en, this message translates to:
  /// **'Stored tokens cannot be decrypted with the backend\'s current key. Rotate the tokens or revoke and recreate this binding.'**
  String get channelsCredentialsUnreadableWarning;

  /// No description provided for @channelsConsentGrantedAtLabel.
  ///
  /// In en, this message translates to:
  /// **'Consent granted {timestamp}'**
  String channelsConsentGrantedAtLabel(String timestamp);

  /// No description provided for @channelsRevokedAtLabel.
  ///
  /// In en, this message translates to:
  /// **'Revoked {timestamp}'**
  String channelsRevokedAtLabel(String timestamp);

  /// No description provided for @channelsRotateTokensAction.
  ///
  /// In en, this message translates to:
  /// **'Rotate tokens'**
  String get channelsRotateTokensAction;

  /// No description provided for @channelsRevokeAction.
  ///
  /// In en, this message translates to:
  /// **'Revoke'**
  String get channelsRevokeAction;

  /// No description provided for @channelsDeleteAction.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get channelsDeleteAction;

  /// No description provided for @channelsCancelAction.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get channelsCancelAction;

  /// No description provided for @channelsCreateDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Bind direct-message channel'**
  String get channelsCreateDialogTitle;

  /// No description provided for @channelsCreatePlatformLabel.
  ///
  /// In en, this message translates to:
  /// **'Channel platform'**
  String get channelsCreatePlatformLabel;

  /// No description provided for @channelsDisplayNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Binding name'**
  String get channelsDisplayNameLabel;

  /// No description provided for @channelsDisplayNameHelper.
  ///
  /// In en, this message translates to:
  /// **'Human-friendly label (up to 120 characters), e.g. \"Personal Slack DM\"'**
  String get channelsDisplayNameHelper;

  /// No description provided for @channelsTelegramDisplayNameHelper.
  ///
  /// In en, this message translates to:
  /// **'Human-friendly label (up to 120 characters), e.g. \"Personal Telegram DM\"'**
  String get channelsTelegramDisplayNameHelper;

  /// No description provided for @channelsWhatsAppDisplayNameHelper.
  ///
  /// In en, this message translates to:
  /// **'Human-friendly label (up to 120 characters), e.g. \"Personal WhatsApp DM\"'**
  String get channelsWhatsAppDisplayNameHelper;

  /// No description provided for @channelsTeamsDisplayNameHelper.
  ///
  /// In en, this message translates to:
  /// **'Human-friendly label (up to 120 characters), e.g. \"Personal Teams DM\"'**
  String get channelsTeamsDisplayNameHelper;

  /// No description provided for @channelsWorkspaceIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Slack workspace ID'**
  String get channelsWorkspaceIdLabel;

  /// No description provided for @channelsWorkspaceIdHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact Slack team or enterprise ID starting with T or E (e.g. T01234567)'**
  String get channelsWorkspaceIdHelper;

  /// No description provided for @channelsWhatsAppPhoneNumberIdInputLabel.
  ///
  /// In en, this message translates to:
  /// **'WhatsApp Phone Number ID'**
  String get channelsWhatsAppPhoneNumberIdInputLabel;

  /// No description provided for @channelsWhatsAppPhoneNumberIdInputHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact Meta WhatsApp Cloud Phone Number ID (5–32 digits from Meta Developer Portal).'**
  String get channelsWhatsAppPhoneNumberIdInputHelper;

  /// No description provided for @channelsTeamsTenantIdInputLabel.
  ///
  /// In en, this message translates to:
  /// **'Entra ID tenant UUID'**
  String get channelsTeamsTenantIdInputLabel;

  /// No description provided for @channelsTeamsTenantIdInputHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact Microsoft Entra ID tenant UUID (xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx). Tenant install alone grants nothing.'**
  String get channelsTeamsTenantIdInputHelper;

  /// No description provided for @channelsOwnerUserIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Owner Slack user ID'**
  String get channelsOwnerUserIdLabel;

  /// No description provided for @channelsOwnerUserIdHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact Slack member ID starting with U or W (e.g. U01234567)'**
  String get channelsOwnerUserIdHelper;

  /// No description provided for @channelsTelegramOwnerUserIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Owner Telegram user ID'**
  String get channelsTelegramOwnerUserIdLabel;

  /// No description provided for @channelsTelegramOwnerUserIdHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact positive numeric Telegram user ID (from.id, e.g. 123456789).'**
  String get channelsTelegramOwnerUserIdHelper;

  /// No description provided for @channelsWhatsAppOwnerWaIdInputLabel.
  ///
  /// In en, this message translates to:
  /// **'Owner WhatsApp ID (E.164 digits)'**
  String get channelsWhatsAppOwnerWaIdInputLabel;

  /// No description provided for @channelsWhatsAppOwnerWaIdInputHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact owner phone number in E.164 digits without \'+\' (7–15 digits, e.g. 15551234567). Unknown numbers run no model.'**
  String get channelsWhatsAppOwnerWaIdInputHelper;

  /// No description provided for @channelsTeamsOwnerAadInputLabel.
  ///
  /// In en, this message translates to:
  /// **'Owner Entra/AAD user object ID'**
  String get channelsTeamsOwnerAadInputLabel;

  /// No description provided for @channelsTeamsOwnerAadInputHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact Microsoft Entra user object ID UUID (from.aadObjectId). Unknown users in the tenant run no model.'**
  String get channelsTeamsOwnerAadInputHelper;

  /// No description provided for @channelsDmChannelIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Direct-message channel ID'**
  String get channelsDmChannelIdLabel;

  /// No description provided for @channelsDmChannelIdHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact 1:1 DM channel ID starting with D (e.g. D01234567). Group channels are refused.'**
  String get channelsDmChannelIdHelper;

  /// No description provided for @channelsTelegramDmChannelIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Private DM chat ID'**
  String get channelsTelegramDmChannelIdLabel;

  /// No description provided for @channelsTelegramDmChannelIdHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact positive numeric private chat ID (chat.id) matching your owner Telegram user ID. Group chats and channels are refused.'**
  String get channelsTelegramDmChannelIdHelper;

  /// No description provided for @channelsTeamsConversationIdInputLabel.
  ///
  /// In en, this message translates to:
  /// **'Teams 1:1 personal conversation ID'**
  String get channelsTeamsConversationIdInputLabel;

  /// No description provided for @channelsTeamsConversationIdInputHelper.
  ///
  /// In en, this message translates to:
  /// **'Exact 1:1 personal conversation ID (e.g. a:1…). Team channels (@thread.tacv2) and group chats (@thread.v2) are refused.'**
  String get channelsTeamsConversationIdInputHelper;

  /// No description provided for @channelsSessionIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Chat session ID (optional)'**
  String get channelsSessionIdLabel;

  /// No description provided for @channelsSessionIdHelper.
  ///
  /// In en, this message translates to:
  /// **'Leave empty to create a dedicated chat session with minimal-context defaults'**
  String get channelsSessionIdHelper;

  /// No description provided for @channelsAppTokenLabel.
  ///
  /// In en, this message translates to:
  /// **'Socket Mode app token (xapp-…)'**
  String get channelsAppTokenLabel;

  /// No description provided for @channelsAppTokenHelper.
  ///
  /// In en, this message translates to:
  /// **'Write-only Slack app-level token starting with xapp-. Sealed on the backend and never shown again. Requires TURING_SLACK_SOCKET_MODE_ENABLED=true on the backend to connect.'**
  String get channelsAppTokenHelper;

  /// No description provided for @channelsBotTokenLabel.
  ///
  /// In en, this message translates to:
  /// **'Slack bot token (xoxb-…)'**
  String get channelsBotTokenLabel;

  /// No description provided for @channelsBotTokenHelper.
  ///
  /// In en, this message translates to:
  /// **'Write-only Slack bot token starting with xoxb-. Sealed on the backend and never shown again.'**
  String get channelsBotTokenHelper;

  /// No description provided for @channelsTelegramBotTokenLabel.
  ///
  /// In en, this message translates to:
  /// **'Telegram Bot API token'**
  String get channelsTelegramBotTokenLabel;

  /// No description provided for @channelsTelegramBotTokenHelper.
  ///
  /// In en, this message translates to:
  /// **'Write-only token from BotFather in <bot_id>:<secret> format. Sealed on the backend and never shown again. Only one active poller per bot is allowed; requires TURING_TELEGRAM_POLLING_ENABLED=true on the backend to poll.'**
  String get channelsTelegramBotTokenHelper;

  /// No description provided for @channelsWhatsAppAccessTokenLabel.
  ///
  /// In en, this message translates to:
  /// **'WhatsApp Cloud API access token'**
  String get channelsWhatsAppAccessTokenLabel;

  /// No description provided for @channelsWhatsAppAccessTokenHelper.
  ///
  /// In en, this message translates to:
  /// **'Write-only Meta Cloud API access token (20+ chars). Sealed on the backend and never shown again. Requires TURING_WHATSAPP_ENABLED=true and a paired blind webhook ingress (CHN-RELAY-001).'**
  String get channelsWhatsAppAccessTokenHelper;

  /// No description provided for @channelsWhatsAppAppSecretLabel.
  ///
  /// In en, this message translates to:
  /// **'Meta App Secret (required)'**
  String get channelsWhatsAppAppSecretLabel;

  /// No description provided for @channelsWhatsAppAppSecretHelper.
  ///
  /// In en, this message translates to:
  /// **'Write-only Meta App Secret used to verify X-Hub-Signature-256 on every inbound WhatsApp webhook inside Turing. Sealed on the backend and never shown again.'**
  String get channelsWhatsAppAppSecretHelper;

  /// No description provided for @channelsTeamsAppIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Bot Entra App/Client ID (UUID)'**
  String get channelsTeamsAppIdLabel;

  /// No description provided for @channelsTeamsAppIdHelper.
  ///
  /// In en, this message translates to:
  /// **'Write-only Microsoft Entra Application/Client ID UUID for the Teams bot. Sealed on the backend and used for single-tenant Entra OAuth and Bot Framework JWT audience checks.'**
  String get channelsTeamsAppIdHelper;

  /// No description provided for @channelsTeamsClientSecretLabel.
  ///
  /// In en, this message translates to:
  /// **'Entra client secret'**
  String get channelsTeamsClientSecretLabel;

  /// No description provided for @channelsTeamsClientSecretHelper.
  ///
  /// In en, this message translates to:
  /// **'Write-only Microsoft Entra client secret for single-tenant OAuth token acquisition. Sealed on the backend and never shown again. Requires TURING_TEAMS_ENABLED=true and a paired blind webhook ingress.'**
  String get channelsTeamsClientSecretHelper;

  /// No description provided for @channelsSigningSecretLabel.
  ///
  /// In en, this message translates to:
  /// **'Signing secret (optional)'**
  String get channelsSigningSecretLabel;

  /// No description provided for @channelsSigningSecretHelper.
  ///
  /// In en, this message translates to:
  /// **'Optional write-only Slack signing secret. Sealed on the backend and never shown again.'**
  String get channelsSigningSecretHelper;

  /// No description provided for @channelsPointerFallbackCheckboxTitle.
  ///
  /// In en, this message translates to:
  /// **'Send a short pointer to the Turing app when replies exceed Slack size limits'**
  String get channelsPointerFallbackCheckboxTitle;

  /// No description provided for @channelsTelegramPointerFallbackCheckboxTitle.
  ///
  /// In en, this message translates to:
  /// **'Send a short pointer to the Turing app when replies exceed Telegram size limits'**
  String get channelsTelegramPointerFallbackCheckboxTitle;

  /// No description provided for @channelsWhatsAppPointerFallbackCheckboxTitle.
  ///
  /// In en, this message translates to:
  /// **'Send a short pointer to the Turing app when replies exceed WhatsApp size limits'**
  String get channelsWhatsAppPointerFallbackCheckboxTitle;

  /// No description provided for @channelsTeamsPointerFallbackCheckboxTitle.
  ///
  /// In en, this message translates to:
  /// **'Send a short pointer to the Turing app when replies exceed Microsoft Teams size limits'**
  String get channelsTeamsPointerFallbackCheckboxTitle;

  /// No description provided for @channelsPointerFallbackCheckboxSubtitle.
  ///
  /// In en, this message translates to:
  /// **'When unchecked, oversize deliverables are refused and recorded as content-free drops (never silently truncated or split).'**
  String get channelsPointerFallbackCheckboxSubtitle;

  /// No description provided for @channelsConsentCheckboxTitle.
  ///
  /// In en, this message translates to:
  /// **'I acknowledge Slack holds DM traffic under third-party platform custody (Turing does not claim end-to-end encryption over Slack), group chats are refused, and all tokens are write-only.'**
  String get channelsConsentCheckboxTitle;

  /// No description provided for @channelsTelegramConsentCheckboxTitle.
  ///
  /// In en, this message translates to:
  /// **'I acknowledge Telegram Bot API holds DM traffic under Telegram\'s third-party platform custody (Bot API DMs are not end-to-end encrypted; Turing does not claim end-to-end encryption over Telegram), group chats and channels are refused, only one active binding per bot is allowed, and the bot token is write-only.'**
  String get channelsTelegramConsentCheckboxTitle;

  /// No description provided for @channelsWhatsAppConsentCheckboxTitle.
  ///
  /// In en, this message translates to:
  /// **'I acknowledge WhatsApp Business Cloud API traffic is processed by Meta under Meta\'s third-party custody (Turing does NOT claim consumer end-to-end encryption to Turing), outbound free-form replies are subject to Meta\'s 24-hour customer service window, unknown numbers run no model, and revoking in Turing does not erase messages already retained by WhatsApp/Meta.'**
  String get channelsWhatsAppConsentCheckboxTitle;

  /// No description provided for @channelsTeamsConsentCheckboxTitle.
  ///
  /// In en, this message translates to:
  /// **'I acknowledge Microsoft Teams traffic is processed by Microsoft 365 / Bot Framework under Microsoft\'s custody (Turing does not claim end-to-end encryption over Teams), tenant installation alone grants no access, channels/group chats and unknown users run no model, and revoking in Turing does not remove the Entra app registration or messages retained in Microsoft 365.'**
  String get channelsTeamsConsentCheckboxTitle;

  /// No description provided for @channelsCreateSubmit.
  ///
  /// In en, this message translates to:
  /// **'Create binding'**
  String get channelsCreateSubmit;

  /// No description provided for @channelsCreatingSubmit.
  ///
  /// In en, this message translates to:
  /// **'Binding…'**
  String get channelsCreatingSubmit;

  /// No description provided for @channelsRotateDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Rotate tokens for \"{name}\"'**
  String channelsRotateDialogTitle(String name);

  /// No description provided for @channelsRotateTelegramDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Rotate bot token for \"{name}\"'**
  String channelsRotateTelegramDialogTitle(String name);

  /// No description provided for @channelsRotateDialogHelper.
  ///
  /// In en, this message translates to:
  /// **'Enter one or more replacement secrets. Leave any field empty to keep its existing sealed token. All values are write-only and never shown again.'**
  String get channelsRotateDialogHelper;

  /// No description provided for @channelsRotateTelegramDialogHelper.
  ///
  /// In en, this message translates to:
  /// **'Enter a replacement Telegram Bot API token (<bot_id>:<secret>). The value is write-only, sealed on the backend, and never shown again.'**
  String get channelsRotateTelegramDialogHelper;

  /// No description provided for @channelsRotateAppTokenLabel.
  ///
  /// In en, this message translates to:
  /// **'New app token (xapp-…, optional)'**
  String get channelsRotateAppTokenLabel;

  /// No description provided for @channelsRotateBotTokenLabel.
  ///
  /// In en, this message translates to:
  /// **'New bot token (xoxb-…, optional)'**
  String get channelsRotateBotTokenLabel;

  /// No description provided for @channelsRotateTelegramBotTokenLabel.
  ///
  /// In en, this message translates to:
  /// **'New Telegram bot token (<bot_id>:<secret>)'**
  String get channelsRotateTelegramBotTokenLabel;

  /// No description provided for @channelsRotateSigningSecretLabel.
  ///
  /// In en, this message translates to:
  /// **'New signing secret (optional)'**
  String get channelsRotateSigningSecretLabel;

  /// No description provided for @channelsRotateWhatsAppAccessTokenLabel.
  ///
  /// In en, this message translates to:
  /// **'New WhatsApp Cloud API access token (optional)'**
  String get channelsRotateWhatsAppAccessTokenLabel;

  /// No description provided for @channelsRotateWhatsAppAppSecretLabel.
  ///
  /// In en, this message translates to:
  /// **'New Meta App Secret (optional)'**
  String get channelsRotateWhatsAppAppSecretLabel;

  /// No description provided for @channelsRotateTeamsAppIdLabel.
  ///
  /// In en, this message translates to:
  /// **'New Bot Entra App/Client ID UUID (optional)'**
  String get channelsRotateTeamsAppIdLabel;

  /// No description provided for @channelsRotateTeamsClientSecretLabel.
  ///
  /// In en, this message translates to:
  /// **'New Entra client secret (optional)'**
  String get channelsRotateTeamsClientSecretLabel;

  /// No description provided for @channelsRotateSubmit.
  ///
  /// In en, this message translates to:
  /// **'Save tokens'**
  String get channelsRotateSubmit;

  /// No description provided for @channelsRotatingSubmit.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get channelsRotatingSubmit;

  /// No description provided for @channelsDisplayNameInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Binding name must be 1–120 characters.'**
  String get channelsDisplayNameInvalidError;

  /// No description provided for @channelsWorkspaceIdInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Workspace ID must be a Slack ID starting with T or E followed by letters or digits.'**
  String get channelsWorkspaceIdInvalidError;

  /// No description provided for @channelsOwnerUserIdInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Owner user ID must be a Slack ID starting with U or W followed by letters or digits.'**
  String get channelsOwnerUserIdInvalidError;

  /// No description provided for @channelsTelegramOwnerUserIdInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Owner user ID must be a positive numeric Telegram user ID.'**
  String get channelsTelegramOwnerUserIdInvalidError;

  /// No description provided for @channelsWhatsAppPhoneNumberIdInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Phone Number ID must be 5–32 digits from Meta WhatsApp Cloud.'**
  String get channelsWhatsAppPhoneNumberIdInvalidError;

  /// No description provided for @channelsWhatsAppOwnerWaIdInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Owner WhatsApp ID must be 7–15 E.164 digits without \'+\'.'**
  String get channelsWhatsAppOwnerWaIdInvalidError;

  /// No description provided for @channelsWhatsAppAccessTokenInvalidError.
  ///
  /// In en, this message translates to:
  /// **'WhatsApp Cloud API access token must be 20–4096 characters with no spaces or control characters.'**
  String get channelsWhatsAppAccessTokenInvalidError;

  /// No description provided for @channelsWhatsAppAppSecretInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Meta App Secret must be 16–512 characters with no spaces or control characters.'**
  String get channelsWhatsAppAppSecretInvalidError;

  /// No description provided for @channelsTeamsTenantIdInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Entra tenant ID must be a canonical UUID (xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx).'**
  String get channelsTeamsTenantIdInvalidError;

  /// No description provided for @channelsTeamsOwnerAadInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Owner AAD user object ID must be a canonical UUID.'**
  String get channelsTeamsOwnerAadInvalidError;

  /// No description provided for @channelsTeamsConversationIdInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Only Teams 1:1 personal conversation IDs are supported; team channels (@thread.tacv2) and group chats (@thread.v2) are refused.'**
  String get channelsTeamsConversationIdInvalidError;

  /// No description provided for @channelsTeamsAppIdInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Bot Entra App/Client ID must be a canonical UUID.'**
  String get channelsTeamsAppIdInvalidError;

  /// No description provided for @channelsTeamsClientSecretInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Entra client secret must be 8–4096 characters with no spaces or control characters.'**
  String get channelsTeamsClientSecretInvalidError;

  /// No description provided for @channelsDmChannelIdInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Only direct-message channel IDs starting with D are supported; group chats are refused.'**
  String get channelsDmChannelIdInvalidError;

  /// No description provided for @channelsTelegramDmChannelIdInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Only positive numeric Telegram private chat IDs are supported; group chats and channels are refused.'**
  String get channelsTelegramDmChannelIdInvalidError;

  /// No description provided for @channelsTelegramIdMismatchError.
  ///
  /// In en, this message translates to:
  /// **'For Telegram private direct messages, owner user ID and private DM chat ID must match.'**
  String get channelsTelegramIdMismatchError;

  /// No description provided for @channelsAppTokenInvalidError.
  ///
  /// In en, this message translates to:
  /// **'App token must start with xapp- and contain no spaces or control characters.'**
  String get channelsAppTokenInvalidError;

  /// No description provided for @channelsBotTokenInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Bot token must start with xoxb- and contain no spaces or control characters.'**
  String get channelsBotTokenInvalidError;

  /// No description provided for @channelsTelegramBotTokenInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Bot token must match Telegram Bot API format (<bot_id>:<secret>) with a 20–256 character secret.'**
  String get channelsTelegramBotTokenInvalidError;

  /// No description provided for @channelsSigningSecretInvalidError.
  ///
  /// In en, this message translates to:
  /// **'Signing secret is too long or contains forbidden characters.'**
  String get channelsSigningSecretInvalidError;

  /// No description provided for @channelsRotateRequiresTokenError.
  ///
  /// In en, this message translates to:
  /// **'Enter at least one token or signing secret to rotate.'**
  String get channelsRotateRequiresTokenError;

  /// No description provided for @channelsRotateTelegramRequiresTokenError.
  ///
  /// In en, this message translates to:
  /// **'Enter a replacement Telegram bot token to rotate.'**
  String get channelsRotateTelegramRequiresTokenError;

  /// No description provided for @channelsRevokeConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Revoke \"{name}\"?'**
  String channelsRevokeConfirmTitle(String name);

  /// No description provided for @channelsRevokeConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Revoking immediately destroys the sealed Slack tokens and stops Socket Mode ingestion and delivery for this binding. Revoking here does not delete the app or tokens inside Slack.'**
  String get channelsRevokeConfirmBody;

  /// No description provided for @channelsRevokeConfirmBodyTelegram.
  ///
  /// In en, this message translates to:
  /// **'Revoking immediately destroys the sealed Telegram bot token and stops long-polling ingestion and delivery for this binding. Revoking here does not revoke the bot token in BotFather.'**
  String get channelsRevokeConfirmBodyTelegram;

  /// No description provided for @channelsRevokeConfirmBodyWhatsApp.
  ///
  /// In en, this message translates to:
  /// **'Revoking immediately destroys the sealed WhatsApp Cloud API access token and Meta App Secret and stops ingestion and delivery for this binding. Revoking here does not revoke the token in Meta Business Manager or erase messages already retained by WhatsApp/Meta.'**
  String get channelsRevokeConfirmBodyWhatsApp;

  /// No description provided for @channelsRevokeConfirmBodyTeams.
  ///
  /// In en, this message translates to:
  /// **'Revoking immediately destroys the sealed Entra credentials and stops Microsoft Teams ingestion and delivery for this binding. Revoking here does not remove the bot app or client secret in Microsoft Entra / Teams admin.'**
  String get channelsRevokeConfirmBodyTeams;

  /// No description provided for @channelsRevokeConfirmBodyGeneric.
  ///
  /// In en, this message translates to:
  /// **'Revoking immediately destroys the sealed tokens and stops channel ingestion and delivery for this binding.'**
  String get channelsRevokeConfirmBodyGeneric;

  /// No description provided for @channelsDeleteConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete \"{name}\"?'**
  String channelsDeleteConfirmTitle(String name);

  /// No description provided for @channelsDeleteConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Deleting permanently removes this binding record, its sealed tokens, and its delivery ledger rows. Audit records remain.'**
  String get channelsDeleteConfirmBody;

  /// No description provided for @channelsMutationError.
  ///
  /// In en, this message translates to:
  /// **'Could not update \"{name}\": {error}'**
  String channelsMutationError(String name, String error);

  /// No description provided for @channelsDeliveriesHeading.
  ///
  /// In en, this message translates to:
  /// **'Outbound delivery ledger'**
  String get channelsDeliveriesHeading;

  /// No description provided for @channelsDeliveriesFilterAll.
  ///
  /// In en, this message translates to:
  /// **'All bindings'**
  String get channelsDeliveriesFilterAll;

  /// No description provided for @channelsDeliveriesLoadErrorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load channel deliveries'**
  String get channelsDeliveriesLoadErrorTitle;

  /// No description provided for @channelsDeliveriesEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'No outbound channel deliveries recorded yet.'**
  String get channelsDeliveriesEmptyBody;

  /// No description provided for @channelsDeliveryStatusQueued.
  ///
  /// In en, this message translates to:
  /// **'Queued'**
  String get channelsDeliveryStatusQueued;

  /// No description provided for @channelsDeliveryStatusInFlight.
  ///
  /// In en, this message translates to:
  /// **'In flight'**
  String get channelsDeliveryStatusInFlight;

  /// No description provided for @channelsDeliveryStatusSent.
  ///
  /// In en, this message translates to:
  /// **'Sent'**
  String get channelsDeliveryStatusSent;

  /// No description provided for @channelsDeliveryStatusDeferred.
  ///
  /// In en, this message translates to:
  /// **'Deferred'**
  String get channelsDeliveryStatusDeferred;

  /// No description provided for @channelsDeliveryStatusDropped.
  ///
  /// In en, this message translates to:
  /// **'Dropped'**
  String get channelsDeliveryStatusDropped;

  /// No description provided for @channelsDeliveryStatusGone.
  ///
  /// In en, this message translates to:
  /// **'Gone'**
  String get channelsDeliveryStatusGone;

  /// No description provided for @channelsDeliveryStatusUncertain.
  ///
  /// In en, this message translates to:
  /// **'Uncertain'**
  String get channelsDeliveryStatusUncertain;

  /// No description provided for @channelsDeliveryStatusExpired.
  ///
  /// In en, this message translates to:
  /// **'Expired'**
  String get channelsDeliveryStatusExpired;

  /// No description provided for @channelsDeliveryStatusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown'**
  String get channelsDeliveryStatusUnknown;

  /// No description provided for @channelsDeliveryReasonTurnReply.
  ///
  /// In en, this message translates to:
  /// **'Turn reply'**
  String get channelsDeliveryReasonTurnReply;

  /// No description provided for @channelsDeliveryReasonUsableResult.
  ///
  /// In en, this message translates to:
  /// **'Usable result'**
  String get channelsDeliveryReasonUsableResult;

  /// No description provided for @channelsDeliveryReasonActionableObligation.
  ///
  /// In en, this message translates to:
  /// **'Actionable obligation'**
  String get channelsDeliveryReasonActionableObligation;

  /// No description provided for @channelsDeliveryReasonDueReminder.
  ///
  /// In en, this message translates to:
  /// **'Due reminder'**
  String get channelsDeliveryReasonDueReminder;

  /// No description provided for @channelsDeliveryReasonRequestedStatus.
  ///
  /// In en, this message translates to:
  /// **'Requested status'**
  String get channelsDeliveryReasonRequestedStatus;

  /// No description provided for @channelsDeliveryReasonUnknown.
  ///
  /// In en, this message translates to:
  /// **'Unknown reason'**
  String get channelsDeliveryReasonUnknown;

  /// No description provided for @channelsDeliveryPointerOnlyChip.
  ///
  /// In en, this message translates to:
  /// **'App pointer'**
  String get channelsDeliveryPointerOnlyChip;

  /// No description provided for @channelsDeliveryBindingLabel.
  ///
  /// In en, this message translates to:
  /// **'Binding: {binding}'**
  String channelsDeliveryBindingLabel(String binding);

  /// No description provided for @channelsDeliveryMetaLine.
  ///
  /// In en, this message translates to:
  /// **'Seq #{sequence} · Gen {generation} · {attempts}/{maxAttempts} attempts'**
  String channelsDeliveryMetaLine(
    int sequence,
    int generation,
    int attempts,
    int maxAttempts,
  );

  /// No description provided for @channelsDeliveryContentFreeNote.
  ///
  /// In en, this message translates to:
  /// **'Content-free ledger entry (no message text retained).'**
  String get channelsDeliveryContentFreeNote;

  /// No description provided for @channelsDeliveryUncertainWarning.
  ///
  /// In en, this message translates to:
  /// **'Outcome could not be confirmed after an interrupted send. Turing never silently replays uncertain deliveries.'**
  String get channelsDeliveryUncertainWarning;

  /// No description provided for @channelsDeliveryTerminalReasonLabel.
  ///
  /// In en, this message translates to:
  /// **'Reason: {code}'**
  String channelsDeliveryTerminalReasonLabel(String code);

  /// No description provided for @channelsDeliveryPlatformMsgLabel.
  ///
  /// In en, this message translates to:
  /// **'Slack message ID: {id}'**
  String channelsDeliveryPlatformMsgLabel(String id);

  /// No description provided for @channelsDeliveryTelegramMsgLabel.
  ///
  /// In en, this message translates to:
  /// **'Telegram message ID: {id}'**
  String channelsDeliveryTelegramMsgLabel(String id);

  /// No description provided for @channelsDeliveryWhatsAppMsgLabel.
  ///
  /// In en, this message translates to:
  /// **'WhatsApp message ID: {id}'**
  String channelsDeliveryWhatsAppMsgLabel(String id);

  /// No description provided for @channelsDeliveryTeamsMsgLabel.
  ///
  /// In en, this message translates to:
  /// **'Teams activity ID: {id}'**
  String channelsDeliveryTeamsMsgLabel(String id);

  /// No description provided for @channelsDeliveryGenericMsgLabel.
  ///
  /// In en, this message translates to:
  /// **'Platform message ID: {id}'**
  String channelsDeliveryGenericMsgLabel(String id);

  /// No description provided for @channelsDeliveryLastAttemptLabel.
  ///
  /// In en, this message translates to:
  /// **'Last attempt {timestamp}'**
  String channelsDeliveryLastAttemptLabel(String timestamp);

  /// No description provided for @channelsDeliveryNextAttemptLabel.
  ///
  /// In en, this message translates to:
  /// **'Next attempt {timestamp}'**
  String channelsDeliveryNextAttemptLabel(String timestamp);

  /// No description provided for @channelsDeliveryCreatedAtLabel.
  ///
  /// In en, this message translates to:
  /// **'Queued {timestamp}'**
  String channelsDeliveryCreatedAtLabel(String timestamp);

  /// No description provided for @inboundMcpClientIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Client ID: {clientId}'**
  String inboundMcpClientIdLabel(String clientId);

  /// No description provided for @inboundMcpClientIdFieldHeading.
  ///
  /// In en, this message translates to:
  /// **'OAuth client ID'**
  String get inboundMcpClientIdFieldHeading;

  /// No description provided for @inboundMcpCopyClientIdAction.
  ///
  /// In en, this message translates to:
  /// **'Copy client ID'**
  String get inboundMcpCopyClientIdAction;

  /// No description provided for @inboundMcpClientIdCopiedMessage.
  ///
  /// In en, this message translates to:
  /// **'Client ID copied to clipboard.'**
  String get inboundMcpClientIdCopiedMessage;

  /// No description provided for @inboundMcpOneTimeOAuthClientTokenWarning.
  ///
  /// In en, this message translates to:
  /// **'Configure your external OAuth host with this client ID. The static bearer token below also grants direct access and cannot be rotated for OAuth clients — revoking the client is the only way to invalidate it. Copy anything you need now; Turing never shows the bearer token again.'**
  String get inboundMcpOneTimeOAuthClientTokenWarning;

  /// No description provided for @inboundMcpOAuthUnrequestedScopesWarning.
  ///
  /// In en, this message translates to:
  /// **'You selected scopes this host did not request: {scopes}. Only grant capabilities the host actually needs.'**
  String inboundMcpOAuthUnrequestedScopesWarning(String scopes);

  /// No description provided for @inboundMcpOAuthReplaceScopesWarning.
  ///
  /// In en, this message translates to:
  /// **'Approving replaces this client\'s existing scopes and will remove: {scopes}.'**
  String inboundMcpOAuthReplaceScopesWarning(String scopes);

  /// No description provided for @inboundMcpOAuthRevokeSubscriptionsWarning.
  ///
  /// In en, this message translates to:
  /// **'{count, plural, =1{Approving without host egress and Subscribe to MCP Events will immediately revoke 1 active MCP Events subscription.} other{Approving without host egress and Subscribe to MCP Events will immediately revoke {count} active MCP Events subscriptions.}}'**
  String inboundMcpOAuthRevokeSubscriptionsWarning(int count);

  /// No description provided for @channelsDeliveriesStatusFilterAll.
  ///
  /// In en, this message translates to:
  /// **'All statuses'**
  String get channelsDeliveriesStatusFilterAll;

  /// No description provided for @channelsDeliveriesTruncatedNote.
  ///
  /// In en, this message translates to:
  /// **'Showing the most recent {limit} deliveries.'**
  String channelsDeliveriesTruncatedNote(int limit);

  /// No description provided for @memoryActivityHeading.
  ///
  /// In en, this message translates to:
  /// **'Memory activity'**
  String get memoryActivityHeading;

  /// No description provided for @memoryActivitySubtitle.
  ///
  /// In en, this message translates to:
  /// **'Content-free trace of why memory was retrieved, injected, suppressed, or changed. Private prose is never logged here.'**
  String get memoryActivitySubtitle;

  /// No description provided for @memoryActivityEmpty.
  ///
  /// In en, this message translates to:
  /// **'No memory activity recorded yet.'**
  String get memoryActivityEmpty;

  /// No description provided for @memoryActivityFilterLabel.
  ///
  /// In en, this message translates to:
  /// **'Filter activity'**
  String get memoryActivityFilterLabel;

  /// No description provided for @memoryActivityFilterAll.
  ///
  /// In en, this message translates to:
  /// **'All events'**
  String get memoryActivityFilterAll;

  /// No description provided for @memoryActivityRefreshAction.
  ///
  /// In en, this message translates to:
  /// **'Refresh'**
  String get memoryActivityRefreshAction;

  /// No description provided for @memoryActivityLoadMoreAction.
  ///
  /// In en, this message translates to:
  /// **'Load more'**
  String get memoryActivityLoadMoreAction;

  /// No description provided for @memoryNoteWhyUsedAction.
  ///
  /// In en, this message translates to:
  /// **'Why used?'**
  String get memoryNoteWhyUsedAction;

  /// No description provided for @memoryNoteWhyUsedDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Why was this belief used?'**
  String get memoryNoteWhyUsedDialogTitle;

  /// No description provided for @memoryNoteWhyUsedEmpty.
  ///
  /// In en, this message translates to:
  /// **'No activity recorded for this belief yet.'**
  String get memoryNoteWhyUsedEmpty;

  /// No description provided for @memoryTraceEventUnspecified.
  ///
  /// In en, this message translates to:
  /// **'Activity'**
  String get memoryTraceEventUnspecified;

  /// No description provided for @memoryTraceEventRetrieved.
  ///
  /// In en, this message translates to:
  /// **'Retrieved'**
  String get memoryTraceEventRetrieved;

  /// No description provided for @memoryTraceEventInjected.
  ///
  /// In en, this message translates to:
  /// **'Injected'**
  String get memoryTraceEventInjected;

  /// No description provided for @memoryTraceEventSuppressed.
  ///
  /// In en, this message translates to:
  /// **'Suppressed'**
  String get memoryTraceEventSuppressed;

  /// No description provided for @memoryTraceEventExtracted.
  ///
  /// In en, this message translates to:
  /// **'Extracted'**
  String get memoryTraceEventExtracted;

  /// No description provided for @memoryTraceEventPromoted.
  ///
  /// In en, this message translates to:
  /// **'Promoted'**
  String get memoryTraceEventPromoted;

  /// No description provided for @memoryTraceEventRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get memoryTraceEventRejected;

  /// No description provided for @memoryTraceEventSuperseded.
  ///
  /// In en, this message translates to:
  /// **'Superseded'**
  String get memoryTraceEventSuperseded;

  /// No description provided for @memoryTraceEventReverted.
  ///
  /// In en, this message translates to:
  /// **'Reverted'**
  String get memoryTraceEventReverted;

  /// No description provided for @memoryTraceEventDeleted.
  ///
  /// In en, this message translates to:
  /// **'Deleted'**
  String get memoryTraceEventDeleted;

  /// No description provided for @memoryTraceSourceUnspecified.
  ///
  /// In en, this message translates to:
  /// **'Memory'**
  String get memoryTraceSourceUnspecified;

  /// No description provided for @memoryTraceSourcePinned.
  ///
  /// In en, this message translates to:
  /// **'Pinned'**
  String get memoryTraceSourcePinned;

  /// No description provided for @memoryTraceSourceLexical.
  ///
  /// In en, this message translates to:
  /// **'Lexical'**
  String get memoryTraceSourceLexical;

  /// No description provided for @memoryTraceSourceCjk.
  ///
  /// In en, this message translates to:
  /// **'CJK'**
  String get memoryTraceSourceCjk;

  /// No description provided for @memoryTraceSourceSemantic.
  ///
  /// In en, this message translates to:
  /// **'Semantic'**
  String get memoryTraceSourceSemantic;

  /// No description provided for @memoryTraceSourceToolEvidence.
  ///
  /// In en, this message translates to:
  /// **'External tool evidence'**
  String get memoryTraceSourceToolEvidence;

  /// No description provided for @memoryTraceSourceVault.
  ///
  /// In en, this message translates to:
  /// **'Vault'**
  String get memoryTraceSourceVault;

  /// No description provided for @memoryTraceScoreHigh.
  ///
  /// In en, this message translates to:
  /// **'High match'**
  String get memoryTraceScoreHigh;

  /// No description provided for @memoryTraceScoreMedium.
  ///
  /// In en, this message translates to:
  /// **'Medium match'**
  String get memoryTraceScoreMedium;

  /// No description provided for @memoryTraceScoreLow.
  ///
  /// In en, this message translates to:
  /// **'Low match'**
  String get memoryTraceScoreLow;

  /// No description provided for @memoryTraceScorePinned.
  ///
  /// In en, this message translates to:
  /// **'Pinned'**
  String get memoryTraceScorePinned;

  /// No description provided for @memoryTraceScoreUnspecified.
  ///
  /// In en, this message translates to:
  /// **''**
  String get memoryTraceScoreUnspecified;

  /// No description provided for @memoryTraceReasonPinnedPersona.
  ///
  /// In en, this message translates to:
  /// **'Pinned persona included in run prompt'**
  String get memoryTraceReasonPinnedPersona;

  /// No description provided for @memoryTraceReasonPinnedProfile.
  ///
  /// In en, this message translates to:
  /// **'Pinned profile included in run prompt'**
  String get memoryTraceReasonPinnedProfile;

  /// No description provided for @memoryTraceReasonMemorySearch.
  ///
  /// In en, this message translates to:
  /// **'Matched belief during memory.search'**
  String get memoryTraceReasonMemorySearch;

  /// No description provided for @memoryTraceReasonMemoryRead.
  ///
  /// In en, this message translates to:
  /// **'Belief read via memory.read'**
  String get memoryTraceReasonMemoryRead;

  /// No description provided for @memoryTraceReasonConversationRecall.
  ///
  /// In en, this message translates to:
  /// **'Matched earlier conversation during recall'**
  String get memoryTraceReasonConversationRecall;

  /// No description provided for @memoryTraceReasonToolEvidenceRecall.
  ///
  /// In en, this message translates to:
  /// **'Matched attributed external tool evidence during recall'**
  String get memoryTraceReasonToolEvidenceRecall;

  /// No description provided for @memoryTraceReasonSessionSummary.
  ///
  /// In en, this message translates to:
  /// **'Earlier conversation summary injected for trimmed history'**
  String get memoryTraceReasonSessionSummary;

  /// No description provided for @memoryTraceReasonSessionSummaryOmitted.
  ///
  /// In en, this message translates to:
  /// **'Earlier conversation summary omitted because the model context budget was full'**
  String get memoryTraceReasonSessionSummaryOmitted;

  /// No description provided for @memoryTraceReasonMemoryDisabled.
  ///
  /// In en, this message translates to:
  /// **'Suppressed because memory is turned off globally'**
  String get memoryTraceReasonMemoryDisabled;

  /// No description provided for @memoryTraceReasonTierDisabled.
  ///
  /// In en, this message translates to:
  /// **'Suppressed because this memory tier is turned off'**
  String get memoryTraceReasonTierDisabled;

  /// No description provided for @memoryTraceReasonSessionControlOff.
  ///
  /// In en, this message translates to:
  /// **'Suppressed by this conversation\'s memory settings'**
  String get memoryTraceReasonSessionControlOff;

  /// No description provided for @memoryTraceReasonTurnControlOff.
  ///
  /// In en, this message translates to:
  /// **'Suppressed by this turn\'s memory controls'**
  String get memoryTraceReasonTurnControlOff;

  /// No description provided for @memoryTraceReasonSensitivityLocalOnly.
  ///
  /// In en, this message translates to:
  /// **'Suppressed because local-only sensitivity excludes this destination'**
  String get memoryTraceReasonSensitivityLocalOnly;

  /// No description provided for @memoryTraceReasonSensitivityRemoteOk.
  ///
  /// In en, this message translates to:
  /// **'Suppressed because remote-ok sensitivity excludes this destination'**
  String get memoryTraceReasonSensitivityRemoteOk;

  /// No description provided for @memoryTraceReasonSensitivityBlocked.
  ///
  /// In en, this message translates to:
  /// **'Suppressed by destination sensitivity policy'**
  String get memoryTraceReasonSensitivityBlocked;

  /// No description provided for @memoryTraceReasonRemoteEgressExcluded.
  ///
  /// In en, this message translates to:
  /// **'Suppressed because external tool evidence is excluded from remote egress'**
  String get memoryTraceReasonRemoteEgressExcluded;

  /// No description provided for @memoryTraceReasonContextBudgetOmitted.
  ///
  /// In en, this message translates to:
  /// **'Omitted because the model context budget was full'**
  String get memoryTraceReasonContextBudgetOmitted;

  /// No description provided for @memoryTraceReasonWithdrawn.
  ///
  /// In en, this message translates to:
  /// **'Suppressed because supporting evidence was withdrawn'**
  String get memoryTraceReasonWithdrawn;

  /// No description provided for @memoryTraceReasonSuperseded.
  ///
  /// In en, this message translates to:
  /// **'Suppressed because a newer belief superseded it'**
  String get memoryTraceReasonSuperseded;

  /// No description provided for @memoryTraceReasonContentUnreadable.
  ///
  /// In en, this message translates to:
  /// **'Suppressed because the vault document could not be read'**
  String get memoryTraceReasonContentUnreadable;

  /// No description provided for @memoryTraceReasonAutoExtract.
  ///
  /// In en, this message translates to:
  /// **'Proposed locally from your message after the run'**
  String get memoryTraceReasonAutoExtract;

  /// No description provided for @memoryTraceReasonMemoryRemember.
  ///
  /// In en, this message translates to:
  /// **'Proposed via memory.remember during chat'**
  String get memoryTraceReasonMemoryRemember;

  /// No description provided for @memoryTraceReasonUserPromoted.
  ///
  /// In en, this message translates to:
  /// **'Promoted to an active belief by you'**
  String get memoryTraceReasonUserPromoted;

  /// No description provided for @memoryTraceReasonProfileApplied.
  ///
  /// In en, this message translates to:
  /// **'Applied to your profile by you'**
  String get memoryTraceReasonProfileApplied;

  /// No description provided for @memoryTraceReasonUserRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected from your inbox by you'**
  String get memoryTraceReasonUserRejected;

  /// No description provided for @memoryTraceReasonUserSuperseded.
  ///
  /// In en, this message translates to:
  /// **'Updated with a new belief revision'**
  String get memoryTraceReasonUserSuperseded;

  /// No description provided for @memoryTraceReasonSupersededByNewer.
  ///
  /// In en, this message translates to:
  /// **'Marked superseded by another belief'**
  String get memoryTraceReasonSupersededByNewer;

  /// No description provided for @memoryTraceReasonUserReverted.
  ///
  /// In en, this message translates to:
  /// **'Reverted to an earlier revision'**
  String get memoryTraceReasonUserReverted;

  /// No description provided for @memoryTraceReasonUserDeleted.
  ///
  /// In en, this message translates to:
  /// **'Deleted from your vault and search index'**
  String get memoryTraceReasonUserDeleted;

  /// No description provided for @memoryTraceReasonExpiredAutoExtract.
  ///
  /// In en, this message translates to:
  /// **'Expired unreviewed auto-extracted draft removed'**
  String get memoryTraceReasonExpiredAutoExtract;

  /// No description provided for @memoryTraceReasonUnknown.
  ///
  /// In en, this message translates to:
  /// **'Recorded memory lifecycle decision'**
  String get memoryTraceReasonUnknown;

  /// No description provided for @memoryTraceMetaTier.
  ///
  /// In en, this message translates to:
  /// **'Tier: {value}'**
  String memoryTraceMetaTier(String value);

  /// No description provided for @memoryTraceMetaDestination.
  ///
  /// In en, this message translates to:
  /// **'Destination: {value}'**
  String memoryTraceMetaDestination(String value);

  /// No description provided for @memoryTraceMetaNote.
  ///
  /// In en, this message translates to:
  /// **'Belief: {id}'**
  String memoryTraceMetaNote(String id);

  /// No description provided for @memoryTraceMetaCandidate.
  ///
  /// In en, this message translates to:
  /// **'Proposal: {id}'**
  String memoryTraceMetaCandidate(String id);

  /// No description provided for @memoryTraceMetaRevision.
  ///
  /// In en, this message translates to:
  /// **'Revision: {id}'**
  String memoryTraceMetaRevision(String id);

  /// No description provided for @memoryTraceMetaEvidence.
  ///
  /// In en, this message translates to:
  /// **'Evidence: {id}'**
  String memoryTraceMetaEvidence(String id);

  /// No description provided for @memoryTraceMetaRun.
  ///
  /// In en, this message translates to:
  /// **'Run: {id}'**
  String memoryTraceMetaRun(String id);

  /// No description provided for @memoryTraceMetaSession.
  ///
  /// In en, this message translates to:
  /// **'Session: {id}'**
  String memoryTraceMetaSession(String id);

  /// No description provided for @memoryTraceTierPersona.
  ///
  /// In en, this message translates to:
  /// **'Persona'**
  String get memoryTraceTierPersona;

  /// No description provided for @memoryTraceTierProfile.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get memoryTraceTierProfile;

  /// No description provided for @memoryTraceTierBelief.
  ///
  /// In en, this message translates to:
  /// **'Belief'**
  String get memoryTraceTierBelief;

  /// No description provided for @memoryTraceTierRecall.
  ///
  /// In en, this message translates to:
  /// **'Recall'**
  String get memoryTraceTierRecall;

  /// No description provided for @memoryTraceTierToolEvidence.
  ///
  /// In en, this message translates to:
  /// **'Tool evidence'**
  String get memoryTraceTierToolEvidence;

  /// No description provided for @memoryTraceDestLocal.
  ///
  /// In en, this message translates to:
  /// **'Local'**
  String get memoryTraceDestLocal;

  /// No description provided for @memoryTraceDestRemoteModel.
  ///
  /// In en, this message translates to:
  /// **'Remote model'**
  String get memoryTraceDestRemoteModel;

  /// No description provided for @memoryTraceDestChannel.
  ///
  /// In en, this message translates to:
  /// **'Channel'**
  String get memoryTraceDestChannel;

  /// No description provided for @memoryTraceDestMcpExport.
  ///
  /// In en, this message translates to:
  /// **'MCP export'**
  String get memoryTraceDestMcpExport;

  /// No description provided for @memoryTraceDestA2a.
  ///
  /// In en, this message translates to:
  /// **'A2A'**
  String get memoryTraceDestA2a;

  /// No description provided for @elicitationCardTitle.
  ///
  /// In en, this message translates to:
  /// **'Input requested by {tool}'**
  String elicitationCardTitle(String tool);

  /// No description provided for @elicitationRoundBadge.
  ///
  /// In en, this message translates to:
  /// **'Round {round} of {maxRounds}'**
  String elicitationRoundBadge(int round, int maxRounds);

  /// No description provided for @elicitationDisclosureHeading.
  ///
  /// In en, this message translates to:
  /// **'Destination disclosure'**
  String get elicitationDisclosureHeading;

  /// No description provided for @elicitationDisclosureDestination.
  ///
  /// In en, this message translates to:
  /// **'Answers will leave this machine and be sent to MCP server {server} ({host}).'**
  String elicitationDisclosureDestination(String server, String host);

  /// No description provided for @elicitationDisclosureAcknowledge.
  ///
  /// In en, this message translates to:
  /// **'I understand my form answers will be sent to {server} at {host}.'**
  String elicitationDisclosureAcknowledge(String server, String host);

  /// No description provided for @elicitationSubmitAction.
  ///
  /// In en, this message translates to:
  /// **'Submit answers'**
  String get elicitationSubmitAction;

  /// No description provided for @elicitationSubmittingAction.
  ///
  /// In en, this message translates to:
  /// **'Submitting…'**
  String get elicitationSubmittingAction;

  /// No description provided for @elicitationDeclineAction.
  ///
  /// In en, this message translates to:
  /// **'Decline'**
  String get elicitationDeclineAction;

  /// No description provided for @elicitationDecliningAction.
  ///
  /// In en, this message translates to:
  /// **'Declining…'**
  String get elicitationDecliningAction;

  /// No description provided for @elicitationFieldRequired.
  ///
  /// In en, this message translates to:
  /// **'This field is required.'**
  String get elicitationFieldRequired;

  /// No description provided for @elicitationFieldInvalidInteger.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid whole number.'**
  String get elicitationFieldInvalidInteger;

  /// No description provided for @elicitationFieldInvalidNumber.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid number.'**
  String get elicitationFieldInvalidNumber;

  /// No description provided for @elicitationFieldBelowMinimum.
  ///
  /// In en, this message translates to:
  /// **'Value must be at least {min}.'**
  String elicitationFieldBelowMinimum(String min);

  /// No description provided for @elicitationFieldAboveMaximum.
  ///
  /// In en, this message translates to:
  /// **'Value must be at most {max}.'**
  String elicitationFieldAboveMaximum(String max);

  /// No description provided for @elicitationFieldTooShort.
  ///
  /// In en, this message translates to:
  /// **'Enter at least {min} characters.'**
  String elicitationFieldTooShort(int min);

  /// No description provided for @elicitationFieldTooLong.
  ///
  /// In en, this message translates to:
  /// **'Enter at most {max} characters.'**
  String elicitationFieldTooLong(int max);

  /// No description provided for @elicitationFieldMinItems.
  ///
  /// In en, this message translates to:
  /// **'Select at least {min} option(s).'**
  String elicitationFieldMinItems(int min);

  /// No description provided for @elicitationFieldMaxItems.
  ///
  /// In en, this message translates to:
  /// **'Select at most {max} option(s).'**
  String elicitationFieldMaxItems(int max);

  /// No description provided for @elicitationFieldInvalidEmail.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid email address.'**
  String get elicitationFieldInvalidEmail;

  /// No description provided for @elicitationFieldInvalidUri.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid URI (including scheme, e.g. https://...).'**
  String get elicitationFieldInvalidUri;

  /// No description provided for @elicitationFieldInvalidDate.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid date (YYYY-MM-DD).'**
  String get elicitationFieldInvalidDate;

  /// No description provided for @elicitationFieldInvalidDateTime.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid ISO date-time (e.g. 2026-12-31T12:00:00Z).'**
  String get elicitationFieldInvalidDateTime;

  /// No description provided for @elicitationExpiresAt.
  ///
  /// In en, this message translates to:
  /// **'Expires: {timestamp}'**
  String elicitationExpiresAt(String timestamp);

  /// No description provided for @elicitationSubmitGenericError.
  ///
  /// In en, this message translates to:
  /// **'Could not submit your form answers. Try again.'**
  String get elicitationSubmitGenericError;

  /// No description provided for @elicitationDeclineGenericError.
  ///
  /// In en, this message translates to:
  /// **'Could not decline this input request. Try again.'**
  String get elicitationDeclineGenericError;

  /// No description provided for @elicitationRemoteOpWaitingBadge.
  ///
  /// In en, this message translates to:
  /// **'Waiting for input'**
  String get elicitationRemoteOpWaitingBadge;

  /// No description provided for @elicitationRemoteOpWaitingUrlBadge.
  ///
  /// In en, this message translates to:
  /// **'Waiting for browser step'**
  String get elicitationRemoteOpWaitingUrlBadge;

  /// No description provided for @elicitationNeedsYouHeadline.
  ///
  /// In en, this message translates to:
  /// **'Input requested by MCP tool'**
  String get elicitationNeedsYouHeadline;

  /// No description provided for @elicitationNeedsYouDetail.
  ///
  /// In en, this message translates to:
  /// **'A safe MCP tool is waiting for your input or external browser step.'**
  String get elicitationNeedsYouDetail;

  /// No description provided for @elicitationLoadError.
  ///
  /// In en, this message translates to:
  /// **'This input request could not be loaded.'**
  String get elicitationLoadError;

  /// No description provided for @elicitationUrlCardTitle.
  ///
  /// In en, this message translates to:
  /// **'External browser step requested by {tool}'**
  String elicitationUrlCardTitle(String tool);

  /// No description provided for @elicitationUrlWarningHeading.
  ///
  /// In en, this message translates to:
  /// **'External link — verify destination before opening'**
  String get elicitationUrlWarningHeading;

  /// No description provided for @elicitationUrlWarningDetail.
  ///
  /// In en, this message translates to:
  /// **'MCP server {server} ({host}) wants you to open an external HTTPS link. Turing will never open links automatically. Only open this link if you trust the verified destination host below.'**
  String elicitationUrlWarningDetail(String server, String host);

  /// No description provided for @elicitationUrlVerifiedHostLabel.
  ///
  /// In en, this message translates to:
  /// **'Verified destination host'**
  String get elicitationUrlVerifiedHostLabel;

  /// No description provided for @elicitationUrlAddressLabel.
  ///
  /// In en, this message translates to:
  /// **'HTTPS URL'**
  String get elicitationUrlAddressLabel;

  /// No description provided for @elicitationUrlOpenInBrowserAction.
  ///
  /// In en, this message translates to:
  /// **'Open in browser'**
  String get elicitationUrlOpenInBrowserAction;

  /// No description provided for @elicitationUrlCopyAction.
  ///
  /// In en, this message translates to:
  /// **'Copy URL'**
  String get elicitationUrlCopyAction;

  /// No description provided for @elicitationUrlCopiedNotice.
  ///
  /// In en, this message translates to:
  /// **'URL copied to clipboard.'**
  String get elicitationUrlCopiedNotice;

  /// No description provided for @elicitationUrlOpenFailedError.
  ///
  /// In en, this message translates to:
  /// **'Could not launch your browser automatically. Copy the URL above and open it manually.'**
  String get elicitationUrlOpenFailedError;

  /// No description provided for @elicitationUrlAcknowledge.
  ///
  /// In en, this message translates to:
  /// **'I verified destination host {targetHost} and want to confirm completion to {server}.'**
  String elicitationUrlAcknowledge(String targetHost, String server);

  /// No description provided for @elicitationUrlConfirmAction.
  ///
  /// In en, this message translates to:
  /// **'I completed this — continue'**
  String get elicitationUrlConfirmAction;

  /// No description provided for @elicitationUrlConfirmingAction.
  ///
  /// In en, this message translates to:
  /// **'Confirming…'**
  String get elicitationUrlConfirmingAction;

  /// No description provided for @elicitationUrlSubmitGenericError.
  ///
  /// In en, this message translates to:
  /// **'Could not confirm external browser completion. Try again.'**
  String get elicitationUrlSubmitGenericError;

  /// No description provided for @voiceButtonLocalInputLabel.
  ///
  /// In en, this message translates to:
  /// **'Record voice note (tap or hold to talk)'**
  String get voiceButtonLocalInputLabel;

  /// No description provided for @voiceButtonRecordingLabel.
  ///
  /// In en, this message translates to:
  /// **'Stop voice recording'**
  String get voiceButtonRecordingLabel;

  /// No description provided for @voiceButtonBusyLabel.
  ///
  /// In en, this message translates to:
  /// **'Stop local voice'**
  String get voiceButtonBusyLabel;

  /// No description provided for @voiceButtonUnconfiguredLabel.
  ///
  /// In en, this message translates to:
  /// **'Local voice not configured'**
  String get voiceButtonUnconfiguredLabel;

  /// No description provided for @voiceNotConfiguredDetail.
  ///
  /// In en, this message translates to:
  /// **'Local voice is not configured.'**
  String get voiceNotConfiguredDetail;

  /// No description provided for @voiceRequestingPermission.
  ///
  /// In en, this message translates to:
  /// **'Checking microphone permission…'**
  String get voiceRequestingPermission;

  /// No description provided for @voiceRecordingLabel.
  ///
  /// In en, this message translates to:
  /// **'Recording locally'**
  String get voiceRecordingLabel;

  /// No description provided for @voiceRecordingTimer.
  ///
  /// In en, this message translates to:
  /// **'{elapsed} / {max}'**
  String voiceRecordingTimer(String elapsed, String max);

  /// No description provided for @voiceRecordingSize.
  ///
  /// In en, this message translates to:
  /// **'{recorded} / {max}'**
  String voiceRecordingSize(String recorded, String max);

  /// No description provided for @voiceCancelAction.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get voiceCancelAction;

  /// No description provided for @voiceStopAndTranscribeAction.
  ///
  /// In en, this message translates to:
  /// **'Stop & transcribe'**
  String get voiceStopAndTranscribeAction;

  /// No description provided for @voiceImportAudioFallbackAction.
  ///
  /// In en, this message translates to:
  /// **'Import audio file'**
  String get voiceImportAudioFallbackAction;

  /// No description provided for @voiceStopAction.
  ///
  /// In en, this message translates to:
  /// **'Stop voice'**
  String get voiceStopAction;

  /// No description provided for @voiceTranscribingLabel.
  ///
  /// In en, this message translates to:
  /// **'Transcribing audio locally…'**
  String get voiceTranscribingLabel;

  /// No description provided for @voiceTranscribingAttachmentLabel.
  ///
  /// In en, this message translates to:
  /// **'Transcribing {name} locally…'**
  String voiceTranscribingAttachmentLabel(String name);

  /// No description provided for @voiceTranscribedReviewBanner.
  ///
  /// In en, this message translates to:
  /// **'Transcribed locally ({durationMs} ms) — review before sending.'**
  String voiceTranscribedReviewBanner(int durationMs);

  /// No description provided for @voiceTranscribedCappedReviewBanner.
  ///
  /// In en, this message translates to:
  /// **'Recording reached the {capReason} limit. Transcribed locally ({durationMs} ms) — review before sending.'**
  String voiceTranscribedCappedReviewBanner(String capReason, int durationMs);

  /// No description provided for @voiceCapReasonDuration.
  ///
  /// In en, this message translates to:
  /// **'maximum duration'**
  String get voiceCapReasonDuration;

  /// No description provided for @voiceCapReasonSize.
  ///
  /// In en, this message translates to:
  /// **'2 MB audio size'**
  String get voiceCapReasonSize;

  /// No description provided for @voiceNoSpeechDetected.
  ///
  /// In en, this message translates to:
  /// **'No speech detected in audio clip.'**
  String get voiceNoSpeechDetected;

  /// No description provided for @voiceTranscriptionFailed.
  ///
  /// In en, this message translates to:
  /// **'Local transcription failed: {error}'**
  String voiceTranscriptionFailed(String error);

  /// No description provided for @voicePermissionDeniedMessage.
  ///
  /// In en, this message translates to:
  /// **'Microphone permission was denied. Grant access in system settings to record live audio, or import an audio file instead.'**
  String get voicePermissionDeniedMessage;

  /// No description provided for @voicePermissionPermanentlyDeniedMessage.
  ///
  /// In en, this message translates to:
  /// **'Microphone access is blocked in system settings. Enable microphone permission for Turing to record live audio, or import an audio file instead.'**
  String get voicePermissionPermanentlyDeniedMessage;

  /// No description provided for @voiceCaptureUnavailableMessage.
  ///
  /// In en, this message translates to:
  /// **'Live microphone capture is unavailable on this device. You can still import a local audio clip for transcription.'**
  String get voiceCaptureUnavailableMessage;

  /// No description provided for @voiceCaptureOversizedMessage.
  ///
  /// In en, this message translates to:
  /// **'Recording exceeded the {limit} attachment limit and was discarded.'**
  String voiceCaptureOversizedMessage(String limit);

  /// No description provided for @voiceCaptureEmptyMessage.
  ///
  /// In en, this message translates to:
  /// **'No audio was captured. Try speaking while recording.'**
  String get voiceCaptureEmptyMessage;

  /// No description provided for @voiceCaptureFailedMessage.
  ///
  /// In en, this message translates to:
  /// **'Could not record audio: {error}'**
  String voiceCaptureFailedMessage(String error);

  /// No description provided for @voiceOperationStopped.
  ///
  /// In en, this message translates to:
  /// **'Voice operation stopped.'**
  String get voiceOperationStopped;

  /// No description provided for @voiceSynthesizingLabel.
  ///
  /// In en, this message translates to:
  /// **'Synthesizing speech locally…'**
  String get voiceSynthesizingLabel;

  /// No description provided for @voicePlayingLabel.
  ///
  /// In en, this message translates to:
  /// **'Playing local speech'**
  String get voicePlayingLabel;

  /// No description provided for @voicePlayingElapsedLabel.
  ///
  /// In en, this message translates to:
  /// **'Playing local speech ({elapsed})'**
  String voicePlayingElapsedLabel(String elapsed);

  /// No description provided for @voicePlayedLocallyLabel.
  ///
  /// In en, this message translates to:
  /// **'Speech played locally ({size})'**
  String voicePlayedLocallyLabel(String size);

  /// No description provided for @voicePlaybackUnavailableLabel.
  ///
  /// In en, this message translates to:
  /// **'Speech synthesized locally ({size}; local audio playback unavailable)'**
  String voicePlaybackUnavailableLabel(String size);

  /// No description provided for @voiceSpeechFailedLabel.
  ///
  /// In en, this message translates to:
  /// **'Local speech failed: {error}'**
  String voiceSpeechFailedLabel(String error);

  /// No description provided for @voiceReadAloudTooltip.
  ///
  /// In en, this message translates to:
  /// **'Read aloud'**
  String get voiceReadAloudTooltip;

  /// No description provided for @voiceStopReadingTooltip.
  ///
  /// In en, this message translates to:
  /// **'Stop reading'**
  String get voiceStopReadingTooltip;

  /// No description provided for @voiceHoldHint.
  ///
  /// In en, this message translates to:
  /// **'Hold or tap mic to speak locally'**
  String get voiceHoldHint;

  /// No description provided for @xtoolRunSandboxTestsButton.
  ///
  /// In en, this message translates to:
  /// **'Run sandbox tests'**
  String get xtoolRunSandboxTestsButton;

  /// No description provided for @xtoolRevisionsButton.
  ///
  /// In en, this message translates to:
  /// **'Revisions ({count})'**
  String xtoolRevisionsButton(int count);

  /// No description provided for @xtoolTestPassBadge.
  ///
  /// In en, this message translates to:
  /// **'Tests passed ({passed}/{total})'**
  String xtoolTestPassBadge(int passed, int total);

  /// No description provided for @xtoolTestFailBadge.
  ///
  /// In en, this message translates to:
  /// **'Tests failed ({failed}/{total})'**
  String xtoolTestFailBadge(int failed, int total);

  /// No description provided for @xtoolTestDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Run sandbox tests: {name}'**
  String xtoolTestDialogTitle(String name);

  /// No description provided for @xtoolTestDialogSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Executes bounded fixture inputs in the configured sandbox before approval without consuming approvals. Output is redacted and bound to this exact SHA-256.'**
  String get xtoolTestDialogSubtitle;

  /// No description provided for @xtoolRevisionsDialogTitle.
  ///
  /// In en, this message translates to:
  /// **'Revisions: {name}'**
  String xtoolRevisionsDialogTitle(String name);

  /// No description provided for @xtoolRevisionsEmpty.
  ///
  /// In en, this message translates to:
  /// **'No approved revisions recorded yet. Approve a revision to snapshot it for rollback.'**
  String get xtoolRevisionsEmpty;

  /// No description provided for @xtoolRollbackButton.
  ///
  /// In en, this message translates to:
  /// **'Roll back'**
  String get xtoolRollbackButton;

  /// No description provided for @xtoolRollbackConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Roll back {name} to revision #{revisionNumber}?'**
  String xtoolRollbackConfirmTitle(String name, int revisionNumber);

  /// No description provided for @xtoolRollbackConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'Restores the approved source and settings from revision #{revisionNumber} ({shortHash}) with execution disabled by default and clears prior test passes.'**
  String xtoolRollbackConfirmBody(int revisionNumber, String shortHash);

  /// No description provided for @xtoolSandboxContainerChip.
  ///
  /// In en, this message translates to:
  /// **'Isolated container · read-only root · no network'**
  String get xtoolSandboxContainerChip;

  /// No description provided for @xtoolSandboxSubprocessChip.
  ///
  /// In en, this message translates to:
  /// **'Same-UID subprocess · ephemeral 0700 workspace'**
  String get xtoolSandboxSubprocessChip;

  /// No description provided for @egressDialogAgentHarnessHeading.
  ///
  /// In en, this message translates to:
  /// **'Agent provider (harness):'**
  String get egressDialogAgentHarnessHeading;

  /// No description provided for @egressDialogAgentHarnessDefaultModel.
  ///
  /// In en, this message translates to:
  /// **'host profile default'**
  String get egressDialogAgentHarnessDefaultModel;

  /// No description provided for @egressDialogAgentHarnessProfileLine.
  ///
  /// In en, this message translates to:
  /// **'{vendor} · profile {profileId} · {transport}'**
  String egressDialogAgentHarnessProfileLine(
    String vendor,
    String profileId,
    String transport,
  );

  /// No description provided for @egressDialogAgentHarnessGovernanceTuringMcpOnly.
  ///
  /// In en, this message translates to:
  /// **'Governance: Turing MCP only — Turing governs tool permissions.'**
  String get egressDialogAgentHarnessGovernanceTuringMcpOnly;

  /// No description provided for @egressDialogAgentHarnessGovernanceElevatedTitle.
  ///
  /// In en, this message translates to:
  /// **'Elevated authority: Harness-managed (disclosed)'**
  String get egressDialogAgentHarnessGovernanceElevatedTitle;

  /// No description provided for @egressDialogAgentHarnessGovernanceElevatedDetail.
  ///
  /// In en, this message translates to:
  /// **'This external agent harness may invoke its own built-in tools outside Turing\'s per-call approval gate. Tool schemas, arguments, and results may leave your machine.'**
  String get egressDialogAgentHarnessGovernanceElevatedDetail;

  /// No description provided for @egressDialogAgentHarnessGovernanceUnknownTitle.
  ///
  /// In en, this message translates to:
  /// **'Unrecognised governance mode: {mode}'**
  String egressDialogAgentHarnessGovernanceUnknownTitle(String mode);

  /// No description provided for @egressDialogAgentHarnessGovernanceUnknownDetail.
  ///
  /// In en, this message translates to:
  /// **'This harness governance mode is not recognised by this app version; treat tool execution authority as elevated.'**
  String get egressDialogAgentHarnessGovernanceUnknownDetail;

  /// No description provided for @egressDialogAgentHarnessMcpBridgeEnabled.
  ///
  /// In en, this message translates to:
  /// **'Turing MCP bridge: Enabled — Turing MCP tool schemas, arguments, and results may be shared with this harness.'**
  String get egressDialogAgentHarnessMcpBridgeEnabled;

  /// No description provided for @egressDialogAgentHarnessMcpBridgeDisabled.
  ///
  /// In en, this message translates to:
  /// **'Turing MCP bridge: Disabled'**
  String get egressDialogAgentHarnessMcpBridgeDisabled;

  /// No description provided for @egressDialogAgentHarnessEphemeral.
  ///
  /// In en, this message translates to:
  /// **'Session persistence: Ephemeral per-turn — no persistent vendor harness session.'**
  String get egressDialogAgentHarnessEphemeral;

  /// No description provided for @egressDialogAgentHarnessPersistentTitle.
  ///
  /// In en, this message translates to:
  /// **'Vendor session state may persist outside Turing'**
  String get egressDialogAgentHarnessPersistentTitle;

  /// No description provided for @egressDialogAgentHarnessPersistentDetail.
  ///
  /// In en, this message translates to:
  /// **'Ephemeral session mode is off. The vendor harness may retain conversation state outside Turing\'s DeleteSession withdrawal lifecycle.'**
  String get egressDialogAgentHarnessPersistentDetail;
}

class _AppLocalizationsDelegate
    extends LocalizationsDelegate<AppLocalizations> {
  const _AppLocalizationsDelegate();

  @override
  Future<AppLocalizations> load(Locale locale) {
    return SynchronousFuture<AppLocalizations>(lookupAppLocalizations(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['en'].contains(locale.languageCode);

  @override
  bool shouldReload(_AppLocalizationsDelegate old) => false;
}

AppLocalizations lookupAppLocalizations(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'en':
      return AppLocalizationsEn();
  }

  throw FlutterError(
    'AppLocalizations.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}
