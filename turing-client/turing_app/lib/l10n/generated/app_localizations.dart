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

  /// No description provided for @auditActorFilterScopeNote.
  ///
  /// In en, this message translates to:
  /// **'Actor filter applies to loaded entries only — load more to check additional pages.'**
  String get auditActorFilterScopeNote;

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

  /// No description provided for @auditFieldDisplayName.
  ///
  /// In en, this message translates to:
  /// **'Display name'**
  String get auditFieldDisplayName;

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

  /// No description provided for @auditFieldRequestId.
  ///
  /// In en, this message translates to:
  /// **'Request ID'**
  String get auditFieldRequestId;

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
