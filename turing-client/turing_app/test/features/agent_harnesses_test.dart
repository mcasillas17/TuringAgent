import 'dart:async';
import 'dart:typed_data';

import 'package:fixnum/fixnum.dart';
import 'package:material_ui/material_ui.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:protobuf/protobuf.dart' as pb;
import 'package:turing_flutter_app/features/chat/chat_screen.dart';
import 'package:turing_flutter_app/features/chat/remote_egress_dialog.dart';
import 'package:turing_flutter_app/features/settings/settings_screen.dart';
import 'package:turing_flutter_app/features/workspace/providers_page.dart';
import 'package:turing_flutter_app/features/workspace/session_agent_bar.dart';
import 'package:turing_flutter_app/generated/turing/v1/harnesses.pb.dart'
    as harnesspb;
import 'package:turing_flutter_app/l10n/generated/app_localizations.dart';
import 'package:turing_flutter_app/models/agent_descriptor.dart';
import 'package:turing_flutter_app/models/agent_harness.dart';
import 'package:turing_flutter_app/models/attachment.dart';
import 'package:turing_flutter_app/models/external_agent.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/memory.dart';
import 'package:turing_flutter_app/models/message.dart';
import 'package:turing_flutter_app/models/model_provider.dart';
import 'package:turing_flutter_app/models/remote_egress.dart';
import 'package:turing_flutter_app/models/search_hit.dart';
import 'package:turing_flutter_app/models/session.dart';
import 'package:turing_flutter_app/models/session_deletion.dart';
import 'package:turing_flutter_app/models/tool_descriptor.dart';
import 'package:turing_flutter_app/models/turing_event.dart';
import 'package:turing_flutter_app/networking/api_client.dart';
import 'package:turing_flutter_app/networking/auth_storage.dart';
import 'package:turing_flutter_app/networking/event_source.dart';
import 'package:turing_flutter_app/ui/shell/responsive_shell.dart';

import '../support/no_automations_api.dart';
import '../support/no_integrations_api.dart';
import '../support/no_session_lifecycle_api.dart';
import '../support/no_skills_api.dart';
import '../support/no_team_api.dart';
import '../support/no_telemetry_api.dart';

void main() {
  group('AgentHarness models & mappers', () {
    test('enforces backend vendor/transport rules (antigravity & acp_custom require ACP)', () {
      expect(
        AgentHarnessVendor.antigravity.defaultTransport,
        AgentHarnessTransport.acpStdio,
      );
      expect(
        AgentHarnessVendor.antigravity.supportsTransport(
          AgentHarnessTransport.cliExec,
        ),
        isFalse,
      );
      expect(
        AgentHarnessVendor.antigravity.supportsTransport(
          AgentHarnessTransport.acpStdio,
        ),
        isTrue,
      );
      expect(
        AgentHarnessVendor.antigravity.supportsTransport(
          AgentHarnessTransport.httpAcp,
        ),
        isTrue,
      );

      expect(
        AgentHarnessVendor.acpCustom.defaultTransport,
        AgentHarnessTransport.acpStdio,
      );
      expect(
        AgentHarnessVendor.acpCustom.supportsTransport(
          AgentHarnessTransport.cliExec,
        ),
        isFalse,
      );

      expect(
        AgentHarnessVendor.claude.defaultTransport,
        AgentHarnessTransport.cliExec,
      );
      expect(
        AgentHarnessVendor.codex.defaultTransport,
        AgentHarnessTransport.cliExec,
      );
      expect(
        AgentHarnessVendor.copilot.defaultTransport,
        AgentHarnessTransport.acpStdio,
      );
      expect(
        AgentHarnessVendor.claude.supportsTransport(
          AgentHarnessTransport.cliExec,
        ),
        isTrue,
      );
    });

    test('validates host profile IDs and model overrides like the backend', () {
      expect(validateHarnessProfileId('claude-local'), isNull);
      expect(validateHarnessProfileId('ag_1.2-prod'), isNull);
      expect(validateHarnessProfileId(''), isNotNull);
      expect(validateHarnessProfileId('-leading-dash'), isNotNull);
      expect(validateHarnessProfileId('has space'), isNotNull);
      expect(validateHarnessProfileId('a' * 65), isNotNull);

      expect(validateHarnessModelOverride(''), isNull);
      expect(validateHarnessModelOverride('claude-sonnet-4-5'), isNull);
      expect(validateHarnessModelOverride('-flag'), isNotNull);
      expect(validateHarnessModelOverride('model name'), isNotNull);
      expect(validateHarnessModelOverride('a' * 129), isNotNull);
    });

    test('maps unrecognised enum wire values to unknown safely', () {
      final proto = harnesspb.AgentHarness(
        harnessId: 'h_future',
        displayName: 'Future Harness',
        profileId: 'future-1',
        enabled: true,
      );
      proto.unknownFields.addField(
        3,
        pb.UnknownFieldSetField()..addVarint(Int64(99)),
      );
      proto.unknownFields.addField(
        4,
        pb.UnknownFieldSetField()..addVarint(Int64(99)),
      );
      proto.unknownFields.addField(
        7,
        pb.UnknownFieldSetField()..addVarint(Int64(99)),
      );

      final mapped = GrpcMappers.agentHarnessToModel(proto);
      expect(mapped.vendor, AgentHarnessVendor.unknown);
      expect(mapped.transport, AgentHarnessTransport.unknown);
      expect(mapped.governanceMode, AgentHarnessGovernanceMode.unknown);
    });

    test('maps AdvertisedHarnessProfile.supportsMcpBridge for true and false', () {
      final ready = GrpcMappers.advertisedHarnessProfileToModel(
        harnesspb.AdvertisedHarnessProfile(
          profileId: 'claude-bridge',
          vendor: harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_CLAUDE,
          transport:
              harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_CLI_EXEC,
          supportsTuringMcpOnly: true,
          supportsMcpBridge: true,
        ),
      );
      expect(ready.supportsMcpBridge, isTrue);

      final noBridge = GrpcMappers.advertisedHarnessProfileToModel(
        harnesspb.AdvertisedHarnessProfile(
          profileId: 'claude-plain',
          vendor: harnesspb.AgentHarnessVendor.AGENT_HARNESS_VENDOR_CLAUDE,
          transport:
              harnesspb.AgentHarnessTransport.AGENT_HARNESS_TRANSPORT_CLI_EXEC,
          supportsTuringMcpOnly: true,
        ),
      );
      expect(noBridge.supportsMcpBridge, isFalse);
    });
  });

  group('CloudAgentHarnessesSection & AgentHarnessEditor', () {
    testWidgets(
      'shows opt-in feature-disabled notice with CLI/env guidance while keeping saved harnesses visible',
      (tester) async {
        final api = _HarnessApi(
          featureEnabled: false,
          harnesses: [
            _claudeHarness(profileAvailable: false),
          ],
        );

        await _pumpSection(tester, api);

        expect(
          find.byKey(const Key('harnesses-feature-disabled-notice')),
          findsOneWidget,
        );
        expect(
          find.textContaining('TURING_AGENT_HARNESS_ENABLED=true'),
          findsOneWidget,
        );
        expect(
          find.textContaining('TURING_HARNESS_PROFILES_JSON'),
          findsOneWidget,
        );
        expect(
          find.textContaining('./turing harness detect'),
          findsOneWidget,
        );
        expect(
          find.textContaining('turing-harness-worker'),
          findsOneWidget,
        );
        expect(find.text('Claude Code'), findsOneWidget);
        expect(find.text('Feature off on host'), findsOneWidget);
      },
    );

    testWidgets(
      'displays live available host profiles, CRUD cards, enable toggle, edit, and delete',
      (tester) async {
        final api = _HarnessApi(
          featureEnabled: true,
          profiles: const [
            AdvertisedHarnessProfile(
              profileId: 'claude-local',
              vendor: AgentHarnessVendor.claude,
              transport: AgentHarnessTransport.cliExec,
              displayName: 'Claude Code CLI',
              defaultModel: 'claude-sonnet-4-5',
              supportsTuringMcpOnly: true,
              supportsMcpBridge: true,
            ),
            AdvertisedHarnessProfile(
              profileId: 'ag-http',
              vendor: AgentHarnessVendor.antigravity,
              transport: AgentHarnessTransport.httpAcp,
              displayName: 'Antigravity Remote ACP',
              supportsTuringMcpOnly: false,
              endpointHost: 'acp.example.com',
              supportsMcpBridge: false,
            ),
          ],
          harnesses: [
            _claudeHarness(
              profileAvailable: true,
              turingMcpBridgeEnabled: true,
              ephemeralSessionMode: false,
              governanceMode:
                  AgentHarnessGovernanceMode.harnessManagedDisclosed,
            ),
          ],
        );

        await _pumpSection(tester, api);

        expect(
          find.byKey(const Key('harnesses-feature-disabled-notice')),
          findsNothing,
        );
        expect(
          find.byKey(const Key('harnesses-available-profiles')),
          findsOneWidget,
        );
        expect(find.text('Claude Code CLI'), findsOneWidget);
        expect(find.text('Turing MCP only supported'), findsOneWidget);
        expect(find.text('Harness-managed only'), findsOneWidget);
        expect(find.text('MCP bridge ready'), findsOneWidget);
        expect(find.text('No MCP bridge'), findsOneWidget);
        expect(find.text('acp.example.com'), findsOneWidget);

        // Configured harness card badges (no bridge mismatch when profile supports it).
        expect(find.text('Claude Code'), findsOneWidget);
        expect(find.text('Profile available'), findsOneWidget);
        expect(find.text('Harness-managed (disclosed)'), findsOneWidget);
        expect(find.text('Turing MCP bridge'), findsOneWidget);
        expect(find.text('Vendor session persists'), findsOneWidget);
        expect(
          find.byKey(const Key('harness-card-mcp-bridge-mismatch-harness_1')),
          findsNothing,
        );

        // Toggle enabled switch calls updateAgentHarness.
        await tester.tap(
          find.byKey(const Key('harness-enabled-switch-harness_1')),
        );
        await tester.pumpAndSettle();
        expect(api.harnesses.single.enabled, isFalse);
        expect(find.text('Disabled'), findsOneWidget);

        // Edit existing harness calls updateAgentHarness with changed fields.
        await tester.tap(find.byKey(const Key('harness-edit-harness_1')));
        await tester.pumpAndSettle();
        await tester.enterText(
          find.byKey(const Key('harness-editor-name')),
          'Claude Code Edited',
        );
        await tester.tap(find.byKey(const Key('harness-editor-save')));
        await tester.pumpAndSettle();
        expect(api.harnesses.single.displayName, 'Claude Code Edited');
        expect(find.text('Claude Code Edited'), findsOneWidget);

        // Delete harness asks for confirmation (accurate Settings-default copy) and removes it.
        await tester.tap(find.byKey(const Key('harness-delete-harness_1')));
        await tester.pumpAndSettle();
        expect(find.text('Remove "Claude Code Edited"?'), findsOneWidget);
        expect(
          find.textContaining('returns to your Settings default'),
          findsOneWidget,
        );
        await tester.tap(find.text('Remove'));
        await tester.pumpAndSettle();
        expect(api.harnesses, isEmpty);
      },
    );

    testWidgets(
      'handles duplicate profile IDs across distinct hosts without key collisions and never silently elevates governance on profile pick',
      (tester) async {
        const profileA = AdvertisedHarnessProfile(
          profileId: 'shared-acp',
          vendor: AgentHarnessVendor.antigravity,
          transport: AgentHarnessTransport.httpAcp,
          displayName: 'Shared ACP East',
          supportsTuringMcpOnly: false,
          endpointHost: 'east.acp.example',
        );
        const profileB = AdvertisedHarnessProfile(
          profileId: 'shared-acp',
          vendor: AgentHarnessVendor.antigravity,
          transport: AgentHarnessTransport.httpAcp,
          displayName: 'Shared ACP West',
          supportsTuringMcpOnly: true,
          endpointHost: 'west.acp.example',
        );
        final api = _HarnessApi(
          featureEnabled: true,
          profiles: const [profileA, profileB],
        );

        await _pumpSection(tester, api);
        expect(tester.takeException(), isNull);
        expect(find.text('east.acp.example'), findsOneWidget);
        expect(find.text('west.acp.example'), findsOneWidget);

        // Clicking "Use profile" on profileA opens editor prefilled WITHOUT silently elevating governance.
        await tester.tap(
          find.byKey(Key('harness-use-profile-${profileA.compositeKey}')),
        );
        await tester.pumpAndSettle();
        expect(tester.takeException(), isNull);
        expect(find.text('Turing MCP only'), findsOneWidget);
        expect(
          find.byKey(const Key('harness-editor-governance-warning')),
          findsNothing,
        );

        // Switching to a profile that supports Turing MCP only stays at Turing MCP only.
        await tester.tap(
          find.byKey(Key('harness-editor-pick-${profileB.compositeKey}')),
        );
        await tester.pumpAndSettle();
        expect(find.text('Turing MCP only'), findsOneWidget);
        await tester.tap(find.byKey(const Key('harness-editor-save')));
        await tester.pumpAndSettle();
        expect(api.harnesses, hasLength(1));
        expect(
          api.harnesses.single.governanceMode,
          AgentHarnessGovernanceMode.turingMcpOnly,
        );
      },
    );

    testWidgets(
      'surfaces exact profile mismatch chips, disables toggle on unknown governance, and validates editor inputs',
      (tester) async {
        final api = _HarnessApi(
          featureEnabled: true,
          profiles: const [
            AdvertisedHarnessProfile(
              profileId: 'claude-hm',
              vendor: AgentHarnessVendor.claude,
              transport: AgentHarnessTransport.cliExec,
              supportsTuringMcpOnly: false,
            ),
            AdvertisedHarnessProfile(
              profileId: 'codex-acp',
              vendor: AgentHarnessVendor.codex,
              transport: AgentHarnessTransport.acpStdio,
              supportsTuringMcpOnly: true,
            ),
          ],
          harnesses: [
            _claudeHarness(
              harnessId: 'h_gov_mismatch',
              displayName: 'Governance Mismatch',
              profileId: 'claude-hm',
              governanceMode: AgentHarnessGovernanceMode.turingMcpOnly,
              profileAvailable: false,
            ),
            _claudeHarness(
              harnessId: 'h_transport_mismatch',
              displayName: 'Transport Mismatch',
              vendor: AgentHarnessVendor.codex,
              transport: AgentHarnessTransport.cliExec,
              profileId: 'codex-acp',
              profileAvailable: false,
            ),
            _claudeHarness(
              harnessId: 'h_unknown_gov',
              displayName: 'Future Gov Harness',
              governanceMode: AgentHarnessGovernanceMode.unknown,
              profileAvailable: false,
            ),
          ],
        );

        await _pumpSection(tester, api);
        expect(find.text('Profile requires harness-managed'), findsOneWidget);
        expect(find.text('Profile vendor/transport mismatch'), findsOneWidget);
        expect(find.text('Profile offline'), findsOneWidget);

        final unknownSwitch = tester.widget<Switch>(
          find.byKey(const Key('harness-enabled-switch-h_unknown_gov')),
        );
        expect(unknownSwitch.onChanged, isNull);

        // Open editor and test client validation errors.
        await tester.tap(
          find.byKey(const Key('providers-add-harness-button')),
        );
        await tester.pumpAndSettle();
        await tester.tap(find.byKey(const Key('harness-editor-save')));
        await tester.pumpAndSettle();
        expect(find.text('Display name is required.'), findsOneWidget);

        await tester.enterText(
          find.byKey(const Key('harness-editor-name')),
          'Bad Profile Test',
        );
        await tester.enterText(
          find.byKey(const Key('harness-editor-profile-id')),
          '-invalid id',
        );
        await tester.tap(find.byKey(const Key('harness-editor-save')));
        await tester.pumpAndSettle();
        expect(
          find.textContaining('Profile ID must start with a letter or digit'),
          findsOneWidget,
        );

        // Selecting a live profile that lacks supportsTuringMcpOnly shows mismatch warning without silently elevating.
        await tester.enterText(
          find.byKey(const Key('harness-editor-profile-id')),
          'claude-hm',
        );
        await tester.pumpAndSettle();
        expect(
          find.byKey(const Key('harness-editor-profile-governance-mismatch')),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'surfaces supportsMcpBridge chips, card mismatch diagnostics, split-worker detection, and live editor warnings',
      (tester) async {
        const noBridgeProfile = AdvertisedHarnessProfile(
          profileId: 'claude-no-bridge',
          vendor: AgentHarnessVendor.claude,
          transport: AgentHarnessTransport.cliExec,
          displayName: 'Claude Plain',
          supportsTuringMcpOnly: true,
          supportsMcpBridge: false,
        );
        const bridgeReadyProfile = AdvertisedHarnessProfile(
          profileId: 'claude-bridge-ready',
          vendor: AgentHarnessVendor.claude,
          transport: AgentHarnessTransport.cliExec,
          displayName: 'Claude Bridge Ready',
          supportsTuringMcpOnly: true,
          supportsMcpBridge: true,
        );
        const splitGovOnly = AdvertisedHarnessProfile(
          profileId: 'split-profile',
          vendor: AgentHarnessVendor.antigravity,
          transport: AgentHarnessTransport.httpAcp,
          displayName: 'Split Gov Only',
          supportsTuringMcpOnly: true,
          supportsMcpBridge: false,
          endpointHost: 'gov.acp.example',
        );
        const splitBridgeOnly = AdvertisedHarnessProfile(
          profileId: 'split-profile',
          vendor: AgentHarnessVendor.antigravity,
          transport: AgentHarnessTransport.httpAcp,
          displayName: 'Split Bridge Only',
          supportsTuringMcpOnly: false,
          supportsMcpBridge: true,
          endpointHost: 'bridge.acp.example',
        );

        final api = _HarnessApi(
          featureEnabled: true,
          profiles: const [
            noBridgeProfile,
            bridgeReadyProfile,
            splitGovOnly,
            splitBridgeOnly,
          ],
          harnesses: [
            _claudeHarness(
              harnessId: 'h_bridge_mismatch',
              displayName: 'Claude Bridge Needed',
              profileId: 'claude-no-bridge',
              turingMcpBridgeEnabled: true,
              profileAvailable: false,
            ),
            _claudeHarness(
              harnessId: 'h_bridge_off',
              displayName: 'Claude Bridge Off',
              profileId: 'claude-no-bridge',
              turingMcpBridgeEnabled: false,
              profileAvailable: true,
            ),
            _claudeHarness(
              harnessId: 'h_bridge_ok',
              displayName: 'Claude Bridge OK',
              profileId: 'claude-bridge-ready',
              turingMcpBridgeEnabled: true,
              profileAvailable: true,
            ),
            _claudeHarness(
              harnessId: 'h_split_worker',
              displayName: 'Split Antigravity',
              vendor: AgentHarnessVendor.antigravity,
              transport: AgentHarnessTransport.httpAcp,
              profileId: 'split-profile',
              governanceMode: AgentHarnessGovernanceMode.turingMcpOnly,
              turingMcpBridgeEnabled: true,
              profileAvailable: false,
            ),
          ],
        );

        await _pumpSection(tester, api);

        // Advertised profiles display explicit MCP bridge chips.
        expect(find.text('MCP bridge ready'), findsNWidgets(2));
        expect(find.text('No MCP bridge'), findsNWidgets(2));

        // Card with turingMcpBridgeEnabled=true on a supportsMcpBridge=false profile shows chip + inline warning.
        expect(find.text('Profile lacks MCP bridge'), findsOneWidget);
        final mismatchCardWarning = find.byKey(
          const Key('harness-card-mcp-bridge-mismatch-h_bridge_mismatch'),
        );
        expect(mismatchCardWarning, findsOneWidget);
        expect(
          find.descendant(
            of: mismatchCardWarning,
            matching: find.textContaining('TURING_HARNESS_MCP_BRIDGE_*'),
          ),
          findsOneWidget,
        );
        expect(
          find.descendant(
            of: mismatchCardWarning,
            matching: find.textContaining('fail closed'),
          ),
          findsOneWidget,
        );

        // Card with bridge disabled OR matching bridge-ready profile does NOT show mismatch warning.
        expect(
          find.byKey(const Key('harness-card-mcp-bridge-mismatch-h_bridge_off')),
          findsNothing,
        );
        expect(
          find.byKey(const Key('harness-card-mcp-bridge-mismatch-h_bridge_ok')),
          findsNothing,
        );

        // Split-worker card where no single profile supports both governance and MCP bridge surfaces diagnostic.
        expect(
          find.text('No profile offers MCP-only + bridge'),
          findsOneWidget,
        );
        expect(
          find.byKey(
            const Key('harness-card-mcp-bridge-mismatch-h_split_worker'),
          ),
          findsOneWidget,
        );

        // Editor live diagnostic: edit the mismatch harness -> warning shows immediately.
        await tester.ensureVisible(
          find.byKey(const Key('harness-edit-h_bridge_mismatch')),
        );
        await tester.tap(
          find.byKey(const Key('harness-edit-h_bridge_mismatch')),
        );
        await tester.pumpAndSettle();

        final editorWarning = find.byKey(
          const Key('harness-editor-mcp-bridge-mismatch'),
        );
        expect(editorWarning, findsOneWidget);
        expect(
          find.descendant(
            of: editorWarning,
            matching: find.textContaining('TURING_HARNESS_MCP_BRIDGE_*'),
          ),
          findsOneWidget,
        );

        // Switching to a bridge-ready profile clears the editor warning immediately.
        await tester.ensureVisible(
          find.byKey(
            Key('harness-editor-pick-${bridgeReadyProfile.compositeKey}'),
          ),
        );
        await tester.tap(
          find.byKey(
            Key('harness-editor-pick-${bridgeReadyProfile.compositeKey}'),
          ),
        );
        await tester.pumpAndSettle();
        expect(editorWarning, findsNothing);

        // Typing a profile ID without MCP bridge brings the warning back live.
        await tester.ensureVisible(
          find.byKey(const Key('harness-editor-profile-id')),
        );
        await tester.enterText(
          find.byKey(const Key('harness-editor-profile-id')),
          'claude-no-bridge',
        );
        await tester.pumpAndSettle();
        expect(editorWarning, findsOneWidget);

        // Typing an offline/unlisted profile ID clears the mismatch warning.
        await tester.enterText(
          find.byKey(const Key('harness-editor-profile-id')),
          'unlisted-offline-profile',
        );
        await tester.pumpAndSettle();
        expect(editorWarning, findsNothing);

        // Switching back to the no-bridge profile via chip restores the warning.
        await tester.ensureVisible(
          find.byKey(
            Key('harness-editor-pick-${noBridgeProfile.compositeKey}'),
          ),
        );
        await tester.tap(
          find.byKey(
            Key('harness-editor-pick-${noBridgeProfile.compositeKey}'),
          ),
        );
        await tester.pumpAndSettle();
        expect(editorWarning, findsOneWidget);

        // Turning off the MCP bridge toggle clears the warning.
        await tester.ensureVisible(
          find.byKey(const Key('harness-editor-mcp-bridge')),
        );
        await tester.tap(find.byKey(const Key('harness-editor-mcp-bridge')));
        await tester.pumpAndSettle();
        expect(editorWarning, findsNothing);
      },
    );

    testWidgets(
      'suppresses false-positive bridge warning when backend reports profileAvailable=true, feature is off, or profile is offline, and updates live on governance switch',
      (tester) async {
        const mergedSharedProfile = AdvertisedHarnessProfile(
          profileId: 'claude-shared',
          vendor: AgentHarnessVendor.claude,
          transport: AgentHarnessTransport.cliExec,
          displayName: 'Claude Shared',
          supportsTuringMcpOnly: true,
          supportsMcpBridge: false,
        );
        const splitGovOnly = AdvertisedHarnessProfile(
          profileId: 'split-acp',
          vendor: AgentHarnessVendor.antigravity,
          transport: AgentHarnessTransport.httpAcp,
          displayName: 'Split Gov Only',
          supportsTuringMcpOnly: true,
          supportsMcpBridge: false,
          endpointHost: 'gov.acp.example',
        );
        const splitBridgeOnly = AdvertisedHarnessProfile(
          profileId: 'split-acp',
          vendor: AgentHarnessVendor.antigravity,
          transport: AgentHarnessTransport.httpAcp,
          displayName: 'Split Bridge Only',
          supportsTuringMcpOnly: false,
          supportsMcpBridge: true,
          endpointHost: 'bridge.acp.example',
        );

        final api = _HarnessApi(
          featureEnabled: true,
          profiles: const [
            mergedSharedProfile,
            splitGovOnly,
            splitBridgeOnly,
          ],
          harnesses: [
            // Backend-merged split-worker case: another worker serves
            // harness_managed_disclosed + bridge, so backend reports available.
            _claudeHarness(
              harnessId: 'h_available_merged',
              displayName: 'Merged Available',
              profileId: 'claude-shared',
              governanceMode:
                  AgentHarnessGovernanceMode.harnessManagedDisclosed,
              turingMcpBridgeEnabled: true,
              profileAvailable: true,
            ),
            // Offline profile: never advertised by any worker.
            _claudeHarness(
              harnessId: 'h_offline',
              displayName: 'Offline Bridge Harness',
              profileId: 'missing-profile',
              turingMcpBridgeEnabled: true,
              profileAvailable: false,
            ),
            // Disabled harness on feature-enabled host still surfaces mismatch
            // before re-enabling.
            _claudeHarness(
              harnessId: 'h_disabled_mismatch',
              displayName: 'Disabled Mismatch',
              profileId: 'claude-shared',
              turingMcpBridgeEnabled: true,
              enabled: false,
              profileAvailable: false,
            ),
          ],
        );

        await _pumpSection(tester, api);

        // Backend-available merged harness shows Profile available and NO false-positive warning.
        expect(find.text('Profile available'), findsOneWidget);
        expect(
          find.byKey(
            const Key('harness-card-mcp-bridge-mismatch-h_available_merged'),
          ),
          findsNothing,
        );

        // Offline profile shows Profile offline and NO mismatch warning.
        expect(find.text('Profile offline'), findsOneWidget);
        expect(
          find.byKey(const Key('harness-card-mcp-bridge-mismatch-h_offline')),
          findsNothing,
        );

        // Disabled harness with profileAvailable=false still warns before enabling.
        expect(find.text('Disabled'), findsOneWidget);
        expect(
          find.byKey(
            const Key('harness-card-mcp-bridge-mismatch-h_disabled_mismatch'),
          ),
          findsOneWidget,
        );

        // Editing the backend-available harness keeps warning hidden while unchanged,
        // then surfaces it immediately if governance is switched to Turing MCP only.
        await tester.ensureVisible(
          find.byKey(const Key('harness-edit-h_available_merged')),
        );
        await tester.tap(
          find.byKey(const Key('harness-edit-h_available_merged')),
        );
        await tester.pumpAndSettle();
        final editorWarning = find.byKey(
          const Key('harness-editor-mcp-bridge-mismatch'),
        );
        expect(editorWarning, findsNothing);

        await tester.ensureVisible(
          find.byKey(const Key('harness-editor-governance')),
        );
        await tester.tap(find.byKey(const Key('harness-editor-governance')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Turing MCP only').last);
        await tester.pumpAndSettle();
        expect(editorWarning, findsOneWidget);

        // Switching to split-acp with Turing MCP only keeps warning on; changing
        // governance to Harness-managed (disclosed) clears it via splitBridgeOnly.
        await tester.ensureVisible(
          find.byKey(Key('harness-editor-pick-${splitGovOnly.compositeKey}')),
        );
        await tester.tap(
          find.byKey(Key('harness-editor-pick-${splitGovOnly.compositeKey}')),
        );
        await tester.pumpAndSettle();
        expect(editorWarning, findsOneWidget);

        await tester.ensureVisible(
          find.byKey(const Key('harness-editor-governance')),
        );
        await tester.tap(find.byKey(const Key('harness-editor-governance')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Harness-managed (disclosed)').last);
        await tester.pumpAndSettle();
        expect(editorWarning, findsNothing);
      },
    );

    testWidgets(
      'feature-off host suppresses card MCP bridge mismatch warning even when live profiles are advertised',
      (tester) async {
        const mergedSharedProfile = AdvertisedHarnessProfile(
          profileId: 'claude-shared',
          vendor: AgentHarnessVendor.claude,
          transport: AgentHarnessTransport.cliExec,
          displayName: 'Claude Shared',
          supportsTuringMcpOnly: true,
          supportsMcpBridge: false,
        );
        final featureOffApi = _HarnessApi(
          featureEnabled: false,
          profiles: const [mergedSharedProfile],
          harnesses: [
            _claudeHarness(
              harnessId: 'h_feature_off',
              displayName: 'Feature Off Bridge',
              profileId: 'claude-shared',
              turingMcpBridgeEnabled: true,
              profileAvailable: false,
            ),
          ],
        );
        await _pumpSection(tester, featureOffApi);
        expect(find.text('Feature off on host'), findsOneWidget);
        expect(
          find.byKey(
            const Key('harness-card-mcp-bridge-mismatch-h_feature_off'),
          ),
          findsNothing,
        );
      },
    );

    testWidgets(
      'surfaces listAgentHarnesses failure with retry and profilesError notice without hiding saved harnesses',
      (tester) async {
        final api = _HarnessApi(
          featureEnabled: true,
          harnesses: [_claudeHarness()],
        )..listHarnessesError = const TuringApiException(
            code: 'unavailable',
            message: 'harness backend offline',
          );

        await _pumpSection(tester, api);
        expect(find.text('Could not load agent harnesses'), findsOneWidget);

        api.listHarnessesError = null;
        api.listProfilesError = const TuringApiException(
          code: 'unavailable',
          message: 'worker list unavailable',
        );
        await tester.tap(find.text('Try again'));
        await tester.pumpAndSettle();

        expect(find.text('Could not load live host profiles'), findsOneWidget);
        expect(find.text('Claude Code'), findsOneWidget);
      },
    );

    testWidgets(
      'AgentHarnessEditor defaults Antigravity to ACP (stdio), omits CLI exec, and shows governance + deletion warnings',
      (tester) async {
        final api = _HarnessApi(featureEnabled: true);
        await _pumpDialog(
          tester,
          AgentHarnessEditor(
            apiClient: api,
            availableProfiles: const [
              AdvertisedHarnessProfile(
                profileId: 'antigravity-local',
                vendor: AgentHarnessVendor.antigravity,
                transport: AgentHarnessTransport.acpStdio,
                displayName: 'Antigravity Local',
                supportsTuringMcpOnly: true,
              ),
            ],
          ),
        );

        // Switch vendor to Antigravity.
        await tester.tap(find.byKey(const Key('harness-editor-vendor')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Antigravity').last);
        await tester.pumpAndSettle();

        expect(
          find.textContaining('ACP (stdio or HTTP ACP) is required'),
          findsOneWidget,
        );
        expect(find.text('ACP (stdio)'), findsOneWidget);

        // Open transport dropdown and verify CLI exec is NOT offered.
        await tester.tap(find.byKey(const Key('harness-editor-transport')));
        await tester.pumpAndSettle();
        expect(find.text('CLI exec'), findsNothing);
        expect(find.text('HTTP ACP'), findsWidgets);
        await tester.tap(find.text('ACP (stdio)').last);
        await tester.pumpAndSettle();

        // Enter display name and switch governance to Harness-managed.
        await tester.enterText(
          find.byKey(const Key('harness-editor-name')),
          'Antigravity Team',
        );
        await tester.ensureVisible(
          find.byKey(const Key('harness-editor-governance')),
        );
        await tester.tap(find.byKey(const Key('harness-editor-governance')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Harness-managed (disclosed)').last);
        await tester.pumpAndSettle();

        expect(
          find.byKey(const Key('harness-editor-governance-warning')),
          findsOneWidget,
        );
        expect(find.text('Elevated tool authority'), findsOneWidget);

        // Enable MCP bridge and turn off Ephemeral session mode.
        await tester.ensureVisible(
          find.byKey(const Key('harness-editor-mcp-bridge')),
        );
        await tester.tap(find.byKey(const Key('harness-editor-mcp-bridge')));
        await tester.pumpAndSettle();

        await tester.ensureVisible(
          find.byKey(const Key('harness-editor-ephemeral')),
        );
        await tester.tap(find.byKey(const Key('harness-editor-ephemeral')));
        await tester.pumpAndSettle();

        expect(
          find.byKey(const Key('harness-editor-ephemeral-warning')),
          findsOneWidget,
        );
        expect(
          find.textContaining('Deleting a chat in Turing cannot withdraw'),
          findsOneWidget,
        );

        await tester.tap(find.byKey(const Key('harness-editor-save')));
        await tester.pumpAndSettle();

        expect(api.harnesses, hasLength(1));
        final saved = api.harnesses.single;
        expect(saved.displayName, 'Antigravity Team');
        expect(saved.vendor, AgentHarnessVendor.antigravity);
        expect(saved.transport, AgentHarnessTransport.acpStdio);
        expect(saved.profileId, 'antigravity-local');
        expect(
          saved.governanceMode,
          AgentHarnessGovernanceMode.harnessManagedDisclosed,
        );
        expect(saved.turingMcpBridgeEnabled, isTrue);
        expect(saved.ephemeralSessionMode, isFalse);
        expect(saved.enabled, isTrue);
      },
    );

    testWidgets(
      'ProvidersPage mounts Local -> Cloud Model -> Cloud Agent Providers in order',
      (tester) async {
        final api = _HarnessApi(
          featureEnabled: true,
          harnesses: [_claudeHarness()],
        );
        tester.view.physicalSize = const Size(1200, 1200);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);
        await tester.pumpWidget(
          MaterialApp(home: Scaffold(body: ProvidersPage(apiClient: api))),
        );
        await tester.pumpAndSettle();

        final localY = tester
            .getTopLeft(find.byKey(const Key('providers-local-section')))
            .dy;
        final cloudY = tester
            .getTopLeft(find.byKey(const Key('providers-cloud-section')))
            .dy;
        final harnessesY = tester
            .getTopLeft(find.byKey(const Key('providers-harnesses-section')))
            .dy;
        expect(localY, lessThan(cloudY));
        expect(cloudY, lessThan(harnessesY));
        expect(find.text('Cloud Agent Providers (Harnesses)'), findsOneWidget);
      },
    );
  });

  group('SessionAgentBar & ChatScreen harness routing', () {
    testWidgets(
      'displays active AgentHarness, reports routing info, and switches across Local <-> Cloud Model <-> Harness',
      (tester) async {
        final claudeHarness = _claudeHarness(
          governanceMode: AgentHarnessGovernanceMode.harnessManagedDisclosed,
        );
        final api = _HarnessApi(
          featureEnabled: true,
          localConfig: const LocalEnginesConfig(
            defaultEngineId: localEngineIdOllama,
            engines: [
              LocalEngineDescriptor(
                engineId: localEngineIdOllama,
                kind: LocalEngineKind.ollama,
                displayName: 'Ollama',
                model: 'qwen2.5:7b',
                available: true,
                isDefault: true,
              ),
              LocalEngineDescriptor(
                engineId: localEngineIdDs4,
                kind: LocalEngineKind.ds4,
                displayName: 'DS4',
                model: 'deepseek-r1',
                available: true,
              ),
            ],
          ),
          cloudProviders: const [
            ExternalAgent(
              agentId: 'cloud_1',
              displayName: 'Anthropic API',
              provider: ExternalAgentProvider.anthropic,
              baseUrl: 'https://api.anthropic.com/v1',
              model: 'claude-sonnet-4-5',
              credentialRef: 'anthropic',
              credentialAvailable: true,
            ),
          ],
          harnesses: [claudeHarness],
        );

        SessionRoutingInfo? latestRouting;
        tester.view.physicalSize = const Size(1200, 900);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);
        await tester.pumpWidget(
          MaterialApp(
            home: Scaffold(
              body: SessionAgentBar(
                apiClient: api,
                sessionId: 'sess_1',
                onRoutingChanged: (info) => latestRouting = info,
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(latestRouting?.isAgentHarness, isFalse);
        expect(latestRouting?.isNonLocal, isFalse);

        // Open picker and route to Claude Code harness.
        await tester.tap(find.text('Change'));
        await tester.pumpAndSettle();
        final sheetScrollable = find.descendant(
          of: find.byType(ListView),
          matching: find.byType(Scrollable),
        );
        await tester.scrollUntilVisible(
          find.byKey(const Key('destination-harness-harness_1')),
          200,
          scrollable: sheetScrollable,
        );
        expect(
          find.text(
            'CLOUD AGENT PROVIDERS (HARNESSES) · VENDOR AGENT RUNS THIS CHAT',
          ),
          findsOneWidget,
        );
        await tester.tap(
          find.byKey(const Key('destination-harness-harness_1')),
        );
        await tester.pumpAndSettle();
        await tester.tap(find.text('Done'));
        await tester.pumpAndSettle();

        expect(api.harnessRoutes['sess_1'], 'harness_1');
        expect(latestRouting?.isAgentHarness, isTrue);
        expect(latestRouting?.isExternalAgent, isFalse);
        expect(latestRouting?.isNonLocal, isTrue);
        expect(
          find.text(
            'Agent provider: Claude Code (Claude, harness-managed) — '
            'messages leave your machine',
          ),
          findsOneWidget,
        );

        // Switch from Harness directly to Cloud Model Provider.
        await tester.tap(find.text('Change'));
        await tester.pumpAndSettle();
        await tester.scrollUntilVisible(
          find.text('Anthropic API'),
          200,
          scrollable: find.descendant(
            of: find.byType(ListView),
            matching: find.byType(Scrollable),
          ),
        );
        await tester.tap(find.text('Anthropic API'));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Done'));
        await tester.pumpAndSettle();

        expect(api.harnessRoutes.containsKey('sess_1'), isFalse);
        expect(api.externalRoutes['sess_1'], 'cloud_1');
        expect(latestRouting?.isExternalAgent, isTrue);
        expect(latestRouting?.isAgentHarness, isFalse);

        // Switch to Harness again, then directly to DS4 local engine.
        await tester.tap(find.text('Change'));
        await tester.pumpAndSettle();
        final sheetScrollable2 = find.descendant(
          of: find.byType(ListView),
          matching: find.byType(Scrollable),
        );
        await tester.scrollUntilVisible(
          find.byKey(const Key('destination-harness-harness_1')),
          200,
          scrollable: sheetScrollable2,
        );
        await tester.tap(
          find.byKey(const Key('destination-harness-harness_1')),
        );
        await tester.pumpAndSettle();
        await tester.scrollUntilVisible(
          find.byKey(const Key('destination-local-ds4')),
          -200,
          scrollable: sheetScrollable2,
        );
        await tester.tap(find.byKey(const Key('destination-local-ds4')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Done'));
        await tester.pumpAndSettle();

        expect(api.harnessRoutes.containsKey('sess_1'), isFalse);
        expect(api.localEngineRoutes['sess_1'], localEngineIdDs4);
        expect(latestRouting?.isNonLocal, isFalse);
        expect(
          find.text('Turing (DS4) — this conversation stays on your machine'),
          findsOneWidget,
        );

        // Route to harness and then choose Turing default -> calls clearSessionAgentHarness.
        await tester.tap(find.text('Change'));
        await tester.pumpAndSettle();
        final sheetScrollable3 = find.descendant(
          of: find.byType(ListView),
          matching: find.byType(Scrollable),
        );
        await tester.scrollUntilVisible(
          find.byKey(const Key('destination-harness-harness_1')),
          200,
          scrollable: sheetScrollable3,
        );
        await tester.tap(
          find.byKey(const Key('destination-harness-harness_1')),
        );
        await tester.pumpAndSettle();
        await tester.scrollUntilVisible(
          find.byKey(const Key('destination-local-default')),
          -200,
          scrollable: sheetScrollable3,
        );
        await tester.tap(find.byKey(const Key('destination-local-default')));
        await tester.pumpAndSettle();
        await tester.tap(find.text('Done'));
        await tester.pumpAndSettle();

        expect(api.clearHarnessCalls, 1);
        expect(api.harnessRoutes.containsKey('sess_1'), isFalse);
      },
    );

    testWidgets(
      'SessionAgentBar fails closed on transient getSessionAgentHarness error and picker disables harnesses when feature is off',
      (tester) async {
        final api = _HarnessApi(
          featureEnabled: false,
          harnesses: [_claudeHarness(profileAvailable: false)],
        )..sessionHarnessError = const TuringApiException(
            code: 'unavailable',
            message: 'backend unreachable',
          );

        await tester.pumpWidget(
          MaterialApp(
            home: Scaffold(
              body: SessionAgentBar(apiClient: api, sessionId: 'sess_1'),
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(
          find.text('Could not tell where this conversation goes'),
          findsOneWidget,
        );
        expect(find.textContaining('stays on your machine'), findsNothing);

        // Clear error and retry -> loads cleanly, picker disables harness while feature is off.
        api.sessionHarnessError = null;
        await tester.tap(find.text('Retry'));
        await tester.pumpAndSettle();

        await tester.tap(find.text('Change'));
        await tester.pumpAndSettle();
        await tester.scrollUntilVisible(
          find.byKey(const Key('destination-harness-harness_1')),
          200,
          scrollable: find.descendant(
            of: find.byType(ListView),
            matching: find.byType(Scrollable),
          ),
        );
        final tile = tester.widget<ListTile>(
          find.descendant(
            of: find.byKey(const Key('destination-harness-harness_1')),
            matching: find.byType(ListTile),
          ),
        );
        expect(tile.enabled, isFalse);
        expect(find.textContaining('feature disabled on host'), findsOneWidget);
      },
    );

    testWidgets(
      'ChatScreen disables attachment button and aborts send on prepareRemoteEgress failure when routed to an agent harness',
      (tester) async {
        final api = _HarnessApi(featureEnabled: true)
          ..prepareEgressError = const TuringApiException(
            code: 'failed_precondition',
            message: 'harness profile offline',
          );
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: Scaffold(
              body: ChatScreen(
                sessionId: 'sess_1',
                apiClient: api,
                eventSource: _OpenEventSource(),
                embedded: true,
                isNonLocalRouted: true,
                isAgentHarness: true,
              ),
            ),
          ),
        );
        await tester.pumpAndSettle();

        final attachInkWell = tester.widget<InkWell>(
          find.byKey(const Key('chat-attach-button')),
        );
        expect(attachInkWell.onTap, isNull);

        await tester.enterText(find.byType(TextField), 'Run tests');
        await tester.pump();
        await tester.tap(find.byTooltip('Send'));
        await tester.pumpAndSettle();

        expect(api.sendMessageCalls, 0);
        expect(
          find.textContaining('check that it is enabled and its host profile'),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'ChatScreen aborts send on preflight failure for non-local cloud route and blocks staged attachments after switching to harness',
      (tester) async {
        final api = _HarnessApi(featureEnabled: true)
          ..prepareEgressError = const TuringApiException(
            code: 'unavailable',
            message: 'egress check down',
          );
        var isHarness = false;
        late StateSetter setHostState;
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: StatefulBuilder(
              builder: (context, setState) {
                setHostState = setState;
                return Scaffold(
                  body: ChatScreen(
                    sessionId: 'sess_1',
                    apiClient: api,
                    eventSource: _OpenEventSource(),
                    embedded: true,
                    isNonLocalRouted: true,
                    isAgentHarness: isHarness,
                    onPickAttachment: () async => PendingAttachmentInput(
                      displayName: 'notes.txt',
                      declaredMimeType: 'text/plain',
                      bytes: Uint8List.fromList([104, 105]),
                    ),
                  ),
                );
              },
            ),
          ),
        );
        await tester.pumpAndSettle();

        // 1. Standalone isNonLocalRouted (without isAgentHarness) aborts send on preflight failure.
        await tester.enterText(find.byType(TextField), 'Hello cloud');
        await tester.pump();
        await tester.tap(find.byTooltip('Send'));
        await tester.pumpAndSettle();
        expect(api.sendMessageCalls, 0);
        expect(find.text('Could not prepare remote send'), findsOneWidget);

        // Dismiss the snackbar before tapping the composer row underneath it.
        await tester.pump(const Duration(seconds: 5));
        await tester.pumpAndSettle();

        // 2. Stage an attachment while not harness, then switch to harness -> send is blocked with snackbar.
        await tester.tap(find.byKey(const Key('chat-attach-button')));
        await tester.pumpAndSettle();
        setHostState(() => isHarness = true);
        await tester.pumpAndSettle();

        await tester.tap(find.byTooltip('Send'));
        await tester.pumpAndSettle();
        expect(api.sendMessageCalls, 0);
        expect(
          find.textContaining('Attachments are not supported on agent harness'),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'ResponsiveShell propagates harness routing to ChatScreen',
      (tester) async {
        final api = _HarnessApi(
          featureEnabled: true,
          sessions: [
            Session(
              sessionId: 'sess_1',
              title: 'Harness chat',
              updatedAt: DateTime.utc(2027, 1, 1),
            ),
          ],
          harnesses: [_claudeHarness()],
        )
          ..harnessRoutes['sess_1'] = 'harness_1'
          ..prepareEgressError = const TuringApiException(
            code: 'failed_precondition',
            message: 'profile offline',
          );

        tester.view.physicalSize = const Size(1200, 900);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ResponsiveShell(
              apiClient: api,
              eventSourceFactory: () => _OpenEventSource(),
              authStorage: _FakeAuthStorage(),
            ),
          ),
        );
        await tester.pumpAndSettle();

        // Open the harness-routed conversation from the sidebar.
        await tester.tap(find.text('Harness chat'));
        await tester.pumpAndSettle();

        // SessionAgentBar routed to harness -> ChatScreen disables attach button and aborts send.
        final attachInkWell = tester.widget<InkWell>(
          find.byKey(const Key('chat-attach-button')),
        );
        expect(attachInkWell.onTap, isNull);

        await tester.enterText(find.byType(TextField), 'Ping harness');
        await tester.pump();
        await tester.tap(find.byTooltip('Send'));
        await tester.pumpAndSettle();
        expect(api.prepareEgressCalls, 1);
        expect(api.sendMessageCalls, 0);
        expect(
          find.textContaining('check that it is enabled and its host profile'),
          findsOneWidget,
        );
      },
    );

    testWidgets(
      'ResponsiveShell fails closed on prepareRemoteEgress error when session routing is unknown',
      (tester) async {
        final offlineApi = _HarnessApi(
          featureEnabled: true,
          sessions: [
            Session(
              sessionId: 'sess_2',
              title: 'Unknown route chat',
              updatedAt: DateTime.utc(2027, 1, 1),
            ),
          ],
        )
          ..sessionHarnessError = const TuringApiException(
            code: 'unavailable',
            message: 'offline',
          )
          ..prepareEgressError = const TuringApiException(
            code: 'unavailable',
            message: 'offline',
          );

        tester.view.physicalSize = const Size(1200, 900);
        tester.view.devicePixelRatio = 1;
        addTearDown(tester.view.resetPhysicalSize);
        addTearDown(tester.view.resetDevicePixelRatio);
        await tester.pumpWidget(
          MaterialApp(
            localizationsDelegates: AppLocalizations.localizationsDelegates,
            supportedLocales: AppLocalizations.supportedLocales,
            home: ResponsiveShell(
              apiClient: offlineApi,
              eventSourceFactory: () => _OpenEventSource(),
              authStorage: _FakeAuthStorage(),
            ),
          ),
        );
        await tester.pumpAndSettle();

        await tester.tap(find.text('Unknown route chat'));
        await tester.pumpAndSettle();

        await tester.enterText(find.byType(TextField), 'Must not leak');
        await tester.pump();
        await tester.tap(find.byTooltip('Send'));
        await tester.pumpAndSettle();
        expect(offlineApi.prepareEgressCalls, 1);
        expect(offlineApi.sendMessageCalls, 0);
        expect(find.text('Could not prepare remote send'), findsOneWidget);
      },
    );

    testWidgets(
      'SessionAgentBar memory sheet for harness chats offers cross-session recall opt-in and omits specialist delegation',
      (tester) async {
        final api = _HarnessApi(
          featureEnabled: true,
          harnesses: [_claudeHarness()],
        )..harnessRoutes['sess_1'] = 'harness_1';

        await tester.pumpWidget(
          MaterialApp(
            home: Scaffold(
              body: SessionAgentBar(apiClient: api, sessionId: 'sess_1'),
            ),
          ),
        );
        await tester.pumpAndSettle();

        await tester.tap(
          find.byKey(const Key('session-memory-controls-button')),
        );
        await tester.pumpAndSettle();

        expect(
          find.byKey(const Key('session-external-recall-toggle')),
          findsOneWidget,
        );
        expect(
          find.byKey(const Key('session-external-delegation-toggle')),
          findsNothing,
        );
        expect(
          find.textContaining('specialist delegation is omitted on agent'),
          findsOneWidget,
        );
      },
    );
  });

  group('RemoteEgressDialog harness disclosure', () {
    testWidgets(
      'renders safe Turing MCP only + ephemeral harness disclosure without elevated warnings',
      (tester) async {
        final disclosure = RemoteEgressDisclosure(
          challenge: 'ch_1',
          provider: 'openai_compatible',
          model: 'default',
          endpoint: '',
          endpointHost: 'harness:claude/claude-local',
          dataCategories: const [
            EgressDataCategory.currentMessage,
            EgressDataCategory.conversationHistory,
          ],
          agentHarnessId: 'harness_1',
          agentHarnessVendor: 'claude',
          agentHarnessProfileId: 'claude-local',
          agentHarnessGovernanceMode: 'turing_mcp_only',
          agentHarnessEphemeralSession: true,
          agentHarnessMcpBridgeEnabled: false,
          agentHarnessTransport: 'cli_exec',
          expiresAt: DateTime.utc(2027, 1, 1, 12),
        );

        await _openEgressDialog(tester, disclosure);

        expect(
          find.byKey(const Key('egress-agent-harness-section')),
          findsOneWidget,
        );
        expect(
          find.textContaining('Claude / host profile default'),
          findsOneWidget,
        );
        expect(find.textContaining('openai_compatible'), findsNothing);
        expect(find.text('Agent provider (harness):'), findsOneWidget);
        expect(
          find.text('Claude · profile claude-local · CLI exec'),
          findsOneWidget,
        );
        expect(
          find.textContaining('Governance: Turing MCP only'),
          findsOneWidget,
        );
        expect(
          find.text('Turing MCP bridge: Disabled'),
          findsOneWidget,
        );
        expect(
          find.textContaining('Ephemeral per-turn'),
          findsOneWidget,
        );
        expect(
          find.byKey(const Key('egress-harness-governance-warning')),
          findsNothing,
        );
        expect(
          find.byKey(const Key('egress-harness-persistence-warning')),
          findsNothing,
        );
      },
    );

    testWidgets(
      'renders elevated warnings for harness_managed_disclosed + non-ephemeral + MCP bridge enabled',
      (tester) async {
        final disclosure = RemoteEgressDisclosure(
          challenge: 'ch_2',
          provider: 'openai_compatible',
          model: 'claude-opus-4',
          endpoint: '',
          endpointHost: 'harness:antigravity/ag-remote@acp.example.com',
          dataCategories: const [
            EgressDataCategory.currentMessage,
            EgressDataCategory.toolSchemas,
            EgressDataCategory.toolArguments,
            EgressDataCategory.toolResults,
          ],
          agentHarnessId: 'harness_2',
          agentHarnessVendor: 'antigravity',
          agentHarnessProfileId: 'ag-remote',
          agentHarnessGovernanceMode: 'harness_managed_disclosed',
          agentHarnessEphemeralSession: false,
          agentHarnessMcpBridgeEnabled: true,
          agentHarnessTransport: 'http_acp',
          expiresAt: DateTime.utc(2027, 1, 1, 12),
        );

        await _openEgressDialog(tester, disclosure);

        expect(
          find.text('Antigravity · profile ag-remote · HTTP ACP'),
          findsOneWidget,
        );
        expect(
          find.byKey(const Key('egress-harness-governance-warning')),
          findsOneWidget,
        );
        expect(
          find.text('Elevated authority: Harness-managed (disclosed)'),
          findsOneWidget,
        );
        expect(
          find.textContaining('Turing MCP bridge: Enabled'),
          findsOneWidget,
        );
        expect(
          find.byKey(const Key('egress-harness-persistence-warning')),
          findsOneWidget,
        );
        expect(
          find.text('Vendor session state may persist outside Turing'),
          findsOneWidget,
        );
        expect(
          find.textContaining('DeleteSession withdrawal lifecycle'),
          findsOneWidget,
        );
      },
    );

    testWidgets('omits harness section when agentHarnessId is empty', (
      tester,
    ) async {
      final disclosure = RemoteEgressDisclosure(
        challenge: 'ch_plain',
        provider: 'openai_compatible',
        model: 'gpt-5',
        endpoint: 'https://api.openai.com/v1',
        endpointHost: 'api.openai.com',
        dataCategories: const [EgressDataCategory.currentMessage],
        expiresAt: DateTime.utc(2027, 1, 1, 12),
      );

      await _openEgressDialog(tester, disclosure);
      expect(
        find.byKey(const Key('egress-agent-harness-section')),
        findsNothing,
      );
    });

    testWidgets(
      'renders fail-closed warning banner for unrecognised harness governance mode',
      (tester) async {
        final disclosure = RemoteEgressDisclosure(
          challenge: 'ch_unknown_gov',
          provider: 'openai_compatible',
          model: 'default',
          endpoint: '',
          endpointHost: 'harness:codex/codex-future',
          dataCategories: const [EgressDataCategory.currentMessage],
          agentHarnessId: 'harness_future',
          agentHarnessVendor: 'codex',
          agentHarnessProfileId: 'codex-future',
          agentHarnessGovernanceMode: 'future_mode_v2',
          agentHarnessEphemeralSession: true,
          agentHarnessMcpBridgeEnabled: false,
          agentHarnessTransport: 'cli_exec',
          expiresAt: DateTime.utc(2027, 1, 1, 12),
        );

        await _openEgressDialog(tester, disclosure);

        expect(
          find.byKey(const Key('egress-harness-governance-warning')),
          findsOneWidget,
        );
        expect(
          find.text('Unrecognised governance mode: future_mode_v2'),
          findsOneWidget,
        );
        expect(
          find.textContaining('treat tool execution authority as elevated'),
          findsOneWidget,
        );
      },
    );
  });

  group('SettingsScreen summary note', () {
    testWidgets(
      'mentions Local engines (DS4, Ollama), Cloud model providers, and Cloud agent providers on Providers page',
      (tester) async {
        await tester.pumpWidget(
          MaterialApp(
            home: SettingsScreen(
              authStorage: _FakeAuthStorage(),
              onOpenProviders: () {},
            ),
          ),
        );
        await tester.pumpAndSettle();

        expect(
          find.textContaining('Local engines (DS4, Ollama)'),
          findsOneWidget,
        );
        expect(
          find.textContaining('cloud agent providers (Claude, Codex, Copilot, Antigravity)'),
          findsOneWidget,
        );
      },
    );
  });

  group('Compact mobile viewport overflow checks', () {
    for (final size in const [
      Size(360, 780),
      Size(390, 844),
      Size(740, 360),
    ]) {
      testWidgets(
        'ProvidersPage with harnesses and live profiles fits ${size.width}x${size.height} without overflow',
        (tester) async {
          final api = _HarnessApi(
            featureEnabled: true,
            profiles: const [
              AdvertisedHarnessProfile(
                profileId: 'antigravity-very-long-profile-name-01',
                vendor: AgentHarnessVendor.antigravity,
                transport: AgentHarnessTransport.httpAcp,
                displayName: 'Antigravity Remote Enterprise Harness Profile',
                defaultModel: 'gemini-3-pro-preview',
                supportsTuringMcpOnly: false,
                endpointHost: 'acp-gateway.internal.example.com:8443',
              ),
            ],
            harnesses: [
              _claudeHarness(
                displayName:
                    'Very Long Agent Harness Provider Name That Must Ellipsize Cleanly',
                profileAvailable: true,
                turingMcpBridgeEnabled: true,
                ephemeralSessionMode: false,
                governanceMode:
                    AgentHarnessGovernanceMode.harnessManagedDisclosed,
              ),
            ],
          );

          tester.view.physicalSize = size;
          tester.view.devicePixelRatio = 1;
          addTearDown(tester.view.resetPhysicalSize);
          addTearDown(tester.view.resetDevicePixelRatio);
          await tester.pumpWidget(
            MaterialApp(home: Scaffold(body: ProvidersPage(apiClient: api))),
          );
          await tester.pumpAndSettle();
          expect(tester.takeException(), isNull);
        },
      );

      testWidgets(
        'AgentHarnessEditor with elevated warnings fits ${size.width}x${size.height} without overflow',
        (tester) async {
          final api = _HarnessApi(featureEnabled: true);
          await _pumpDialog(
            tester,
            AgentHarnessEditor(
              apiClient: api,
              existing: _claudeHarness(
                vendor: AgentHarnessVendor.antigravity,
                transport: AgentHarnessTransport.acpStdio,
                governanceMode:
                    AgentHarnessGovernanceMode.harnessManagedDisclosed,
                turingMcpBridgeEnabled: true,
                ephemeralSessionMode: false,
              ),
              availableProfiles: const [
                AdvertisedHarnessProfile(
                  profileId: 'antigravity-local',
                  vendor: AgentHarnessVendor.antigravity,
                  transport: AgentHarnessTransport.acpStdio,
                  displayName: 'Antigravity Local',
                  supportsTuringMcpOnly: true,
                ),
              ],
            ),
            size: size,
          );
          expect(tester.takeException(), isNull);
        },
      );

      testWidgets(
        'RemoteEgressDialog with harness warnings fits ${size.width}x${size.height} without overflow',
        (tester) async {
          final disclosure = RemoteEgressDisclosure(
            challenge: 'ch_mobile',
            provider: 'openai_compatible',
            model: 'default',
            endpoint: '',
            endpointHost: 'harness:copilot/copilot-local',
            dataCategories: const [
              EgressDataCategory.currentMessage,
              EgressDataCategory.toolSchemas,
              EgressDataCategory.toolArguments,
              EgressDataCategory.toolResults,
            ],
            agentHarnessId: 'harness_mob',
            agentHarnessVendor: 'copilot',
            agentHarnessProfileId: 'copilot-local',
            agentHarnessGovernanceMode: 'harness_managed_disclosed',
            agentHarnessEphemeralSession: false,
            agentHarnessMcpBridgeEnabled: true,
            agentHarnessTransport: 'acp_stdio',
            expiresAt: DateTime.utc(2027, 1, 1, 12),
          );

          await _openEgressDialog(tester, disclosure, size: size);
          expect(tester.takeException(), isNull);
        },
      );

      testWidgets(
        'SessionAgentBar and destination picker with harnesses fit ${size.width}x${size.height} without overflow',
        (tester) async {
          final api = _HarnessApi(
            featureEnabled: true,
            harnesses: [
              _claudeHarness(
                displayName: 'Very Long Claude Code Harness Name',
                governanceMode:
                    AgentHarnessGovernanceMode.harnessManagedDisclosed,
                profileAvailable: false,
              ),
            ],
          )..harnessRoutes['sess_1'] = 'harness_1';

          tester.view.physicalSize = size;
          tester.view.devicePixelRatio = 1;
          addTearDown(tester.view.resetPhysicalSize);
          addTearDown(tester.view.resetDevicePixelRatio);
          await tester.pumpWidget(
            MaterialApp(
              home: Scaffold(
                body: SessionAgentBar(apiClient: api, sessionId: 'sess_1'),
              ),
            ),
          );
          await tester.pumpAndSettle();
          expect(tester.takeException(), isNull);

          await tester.tap(find.text('Change'));
          await tester.pumpAndSettle();
          expect(tester.takeException(), isNull);
        },
      );
    }
  });
}

AgentHarness _claudeHarness({
  String harnessId = 'harness_1',
  String displayName = 'Claude Code',
  AgentHarnessVendor vendor = AgentHarnessVendor.claude,
  AgentHarnessTransport transport = AgentHarnessTransport.cliExec,
  String profileId = 'claude-local',
  String modelOverride = '',
  AgentHarnessGovernanceMode governanceMode =
      AgentHarnessGovernanceMode.turingMcpOnly,
  bool turingMcpBridgeEnabled = false,
  bool ephemeralSessionMode = true,
  bool enabled = true,
  bool profileAvailable = true,
}) {
  return AgentHarness(
    harnessId: harnessId,
    displayName: displayName,
    vendor: vendor,
    transport: transport,
    profileId: profileId,
    modelOverride: modelOverride,
    governanceMode: governanceMode,
    turingMcpBridgeEnabled: turingMcpBridgeEnabled,
    ephemeralSessionMode: ephemeralSessionMode,
    enabled: enabled,
    profileAvailable: profileAvailable,
  );
}

Future<void> _pumpSection(WidgetTester tester, _HarnessApi api) async {
  tester.view.physicalSize = const Size(1200, 1200);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: SingleChildScrollView(
          padding: const EdgeInsets.all(24),
          child: CloudAgentHarnessesSection(apiClient: api),
        ),
      ),
    ),
  );
  await tester.pumpAndSettle();
}

Future<void> _pumpDialog(
  WidgetTester tester,
  Widget dialog, {
  Size size = const Size(1200, 900),
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      home: Scaffold(
        body: Builder(
          builder: (context) => Center(
            child: ElevatedButton(
              onPressed: () =>
                  showDialog<bool>(context: context, builder: (_) => dialog),
              child: const Text('Open'),
            ),
          ),
        ),
      ),
    ),
  );
  await tester.tap(find.text('Open'));
  await tester.pumpAndSettle();
}

Future<void> _openEgressDialog(
  WidgetTester tester,
  RemoteEgressDisclosure disclosure, {
  Size size = const Size(1200, 900),
}) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.resetPhysicalSize);
  addTearDown(tester.view.resetDevicePixelRatio);
  await tester.pumpWidget(
    MaterialApp(
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      supportedLocales: AppLocalizations.supportedLocales,
      home: Scaffold(
        body: Builder(
          builder: (context) => Center(
            child: ElevatedButton(
              onPressed: () => showRemoteEgressDialog(context, disclosure),
              child: const Text('Open'),
            ),
          ),
        ),
      ),
    ),
  );
  await tester.tap(find.text('Open'));
  await tester.pumpAndSettle();
}

class _OpenEventSource implements TuringEventSource {
  final StreamController<TuringEvent> _controller =
      StreamController<TuringEvent>.broadcast();

  @override
  Stream<TuringEvent> connect({required String sessionId, int? lastSequence}) =>
      _controller.stream;

  @override
  void close() {
    if (!_controller.isClosed) _controller.close();
  }
}

class _FakeAuthStorage implements ClientAuthStorage {
  @override
  Future<String?> readModelProvider() async => localModelProvider;

  @override
  Future<void> saveModelProvider(String provider) async {}

  @override
  Future<String?> readLocalEngineId() async => null;

  @override
  Future<void> saveLocalEngineId(String? engineId) async {}

  @override
  Future<String?> readApiKey() async => 'test-key';

  @override
  Future<String?> readBackendUrl() async => 'http://127.0.0.1:3000';

  @override
  Future<void> save({
    required String backendUrl,
    required String apiKey,
  }) async {}
}

class _HarnessApi extends TuringApi
    with
        NoSkillsApi,
        NoIntegrationsApi,
        NoSessionLifecycleApi,
        NoAutomationsApi,
        NoTeamApi,
        NoTelemetryApi {
  _HarnessApi({
    this.featureEnabled = false,
    this.localConfig = const LocalEnginesConfig(),
    List<Session> sessions = const [],
    List<ExternalAgent> cloudProviders = const [],
    List<AgentHarness> harnesses = const [],
    List<AdvertisedHarnessProfile> profiles = const [],
  }) : sessions = List<Session>.of(sessions),
       cloudProviders = List<ExternalAgent>.of(cloudProviders),
       harnesses = List<AgentHarness>.of(harnesses),
       profiles = List<AdvertisedHarnessProfile>.of(profiles);

  bool featureEnabled;
  LocalEnginesConfig localConfig;
  final List<Session> sessions;
  final List<ExternalAgent> cloudProviders;
  final List<AgentHarness> harnesses;
  final List<AdvertisedHarnessProfile> profiles;
  final Map<String, String> externalRoutes = {};
  final Map<String, String> harnessRoutes = {};
  final Map<String, String> localEngineRoutes = {};
  Object? sessionHarnessError;
  Object? listHarnessesError;
  Object? listProfilesError;
  Object? prepareEgressError;
  int clearHarnessCalls = 0;
  int prepareEgressCalls = 0;
  int sendMessageCalls = 0;

  @override
  Future<LocalEnginesConfig> getLocalEnginesConfig() async => localConfig;

  @override
  Future<SessionLocalEngine> getSessionLocalEngine({
    required String sessionId,
  }) async {
    final pinned = localEngineRoutes[sessionId] ?? '';
    final effective = pinned.isNotEmpty
        ? pinned
        : (localConfig.defaultEngineId.isNotEmpty
              ? localConfig.defaultEngineId
              : '');
    return SessionLocalEngine(
      localEngineId: pinned,
      effectiveLocalEngineId: effective,
      engine: effective.isNotEmpty ? localConfig.engineById(effective) : null,
    );
  }

  @override
  Future<SessionLocalEngine> setSessionLocalEngine({
    required String sessionId,
    required String localEngineId,
  }) async {
    externalRoutes.remove(sessionId);
    harnessRoutes.remove(sessionId);
    localEngineRoutes[sessionId] = localEngineId;
    return SessionLocalEngine(
      localEngineId: localEngineId,
      effectiveLocalEngineId: localEngineId,
      engine: localConfig.engineById(localEngineId),
    );
  }

  @override
  Future<SessionLocalEngine> clearSessionLocalEngine({
    required String sessionId,
  }) async {
    localEngineRoutes.remove(sessionId);
    return getSessionLocalEngine(sessionId: sessionId);
  }

  @override
  Future<List<ExternalAgent>> listExternalAgents() async =>
      List.unmodifiable(cloudProviders);

  @override
  Future<ExternalAgent> createExternalAgent({
    required String displayName,
    required ExternalAgentProvider provider,
    required String baseUrl,
    required String model,
    required String credentialRef,
    ExternalAgentWireProtocol wireProtocol = ExternalAgentWireProtocol.auto,
    int contextWindowTokens = 0,
    int maxOutputTokens = 0,
    bool supportsVision = false,
  }) => throw UnimplementedError();

  @override
  Future<ExternalAgent> updateExternalAgent({
    required String agentId,
    required String displayName,
    required ExternalAgentProvider provider,
    required String baseUrl,
    required String model,
    required String credentialRef,
    ExternalAgentWireProtocol wireProtocol = ExternalAgentWireProtocol.auto,
    int contextWindowTokens = 0,
    int maxOutputTokens = 0,
    bool supportsVision = false,
  }) => throw UnimplementedError();

  @override
  Future<void> deleteExternalAgent({required String agentId}) async {}

  @override
  Future<ExternalAgent?> getSessionAgent({required String sessionId}) async {
    final id = externalRoutes[sessionId];
    if (id == null) return null;
    return cloudProviders.firstWhere((a) => a.agentId == id);
  }

  @override
  Future<ExternalAgent?> setSessionAgent({
    required String sessionId,
    required String agentId,
  }) async {
    harnessRoutes.remove(sessionId);
    localEngineRoutes.remove(sessionId);
    externalRoutes[sessionId] = agentId;
    return cloudProviders.firstWhere((a) => a.agentId == agentId);
  }

  @override
  Future<ExternalAgent?> clearSessionAgent({required String sessionId}) async {
    externalRoutes.remove(sessionId);
    return null;
  }

  @override
  Future<AgentHarnessListResult> listAgentHarnesses() async {
    final err = listHarnessesError;
    if (err != null) throw err;
    return AgentHarnessListResult(
      harnesses: List.unmodifiable(harnesses),
      featureEnabled: featureEnabled,
    );
  }

  @override
  Future<AvailableHarnessProfilesResult> listAvailableHarnessProfiles() async {
    final err = listProfilesError;
    if (err != null) throw err;
    return AvailableHarnessProfilesResult(
      profiles: List.unmodifiable(profiles),
      featureEnabled: featureEnabled,
    );
  }

  @override
  Future<AgentHarness> createAgentHarness({
    required String displayName,
    required AgentHarnessVendor vendor,
    required AgentHarnessTransport transport,
    required String profileId,
    String modelOverride = '',
    AgentHarnessGovernanceMode governanceMode =
        AgentHarnessGovernanceMode.turingMcpOnly,
    bool turingMcpBridgeEnabled = false,
    bool ephemeralSessionMode = true,
    bool enabled = true,
  }) async {
    final created = AgentHarness(
      harnessId: 'harness_${harnesses.length + 1}',
      displayName: displayName,
      vendor: vendor,
      transport: transport,
      profileId: profileId,
      modelOverride: modelOverride,
      governanceMode: governanceMode,
      turingMcpBridgeEnabled: turingMcpBridgeEnabled,
      ephemeralSessionMode: ephemeralSessionMode,
      enabled: enabled,
      profileAvailable: profiles.any(
        (p) =>
            p.profileId == profileId &&
            p.vendor == vendor &&
            p.transport == transport,
      ),
    );
    harnesses.add(created);
    return created;
  }

  @override
  Future<AgentHarness> updateAgentHarness({
    required String harnessId,
    required String displayName,
    required AgentHarnessVendor vendor,
    required AgentHarnessTransport transport,
    required String profileId,
    String modelOverride = '',
    AgentHarnessGovernanceMode governanceMode =
        AgentHarnessGovernanceMode.turingMcpOnly,
    bool turingMcpBridgeEnabled = false,
    bool ephemeralSessionMode = true,
    bool enabled = true,
  }) async {
    final updated = AgentHarness(
      harnessId: harnessId,
      displayName: displayName,
      vendor: vendor,
      transport: transport,
      profileId: profileId,
      modelOverride: modelOverride,
      governanceMode: governanceMode,
      turingMcpBridgeEnabled: turingMcpBridgeEnabled,
      ephemeralSessionMode: ephemeralSessionMode,
      enabled: enabled,
      profileAvailable: profiles.any(
        (p) =>
            p.profileId == profileId &&
            p.vendor == vendor &&
            p.transport == transport,
      ),
    );
    final idx = harnesses.indexWhere((h) => h.harnessId == harnessId);
    if (idx >= 0) harnesses[idx] = updated;
    return updated;
  }

  @override
  Future<void> deleteAgentHarness({required String harnessId}) async {
    harnesses.removeWhere((h) => h.harnessId == harnessId);
    harnessRoutes.removeWhere((_, id) => id == harnessId);
  }

  @override
  Future<AgentHarness?> getSessionAgentHarness({
    required String sessionId,
  }) async {
    final err = sessionHarnessError;
    if (err != null) throw err;
    final id = harnessRoutes[sessionId];
    if (id == null) return null;
    for (final h in harnesses) {
      if (h.harnessId == id) return h;
    }
    return null;
  }

  @override
  Future<AgentHarness?> setSessionAgentHarness({
    required String sessionId,
    required String harnessId,
  }) async {
    externalRoutes.remove(sessionId);
    localEngineRoutes.remove(sessionId);
    harnessRoutes[sessionId] = harnessId;
    return harnesses.firstWhere((h) => h.harnessId == harnessId);
  }

  @override
  Future<AgentHarness?> clearSessionAgentHarness({
    required String sessionId,
  }) async {
    clearHarnessCalls++;
    harnessRoutes.remove(sessionId);
    return null;
  }

  @override
  Future<RemoteEgressDisclosure?> prepareRemoteEgress({
    required String sessionId,
    required String content,
    String modelProvider = 'ollama',
    String? idempotencyKey,
  }) async {
    prepareEgressCalls++;
    final err = prepareEgressError;
    if (err != null) throw err;
    return null;
  }

  @override
  Future<List<AgentDescriptor>> listAgents() async => const [];

  @override
  Future<List<ToolDescriptor>> listTools() async => const [];

  @override
  Future<Map<String, dynamic>> createSession({String? title}) async => {
    'sessionId': 'sess_1',
    'createdAt': '2027-01-01T00:00:00Z',
  };

  @override
  Future<Attachment> uploadAttachment({
    required String sessionId,
    required String displayName,
    required Uint8List content,
    String declaredMimeType = '',
    AttachmentRetention retention = AttachmentRetention.unspecified,
  }) async {
    return Attachment(
      attachmentId: 'att_1',
      sessionId: sessionId,
      kind: AttachmentKind.file,
      mimeType: declaredMimeType.isEmpty ? 'text/plain' : declaredMimeType,
      displayName: displayName,
      sizeBytes: content.length,
      sha256: 'deadbeef',
      retention: retention,
    );
  }

  @override
  Future<SessionMemorySettings> getSessionMemorySettings({
    required String sessionId,
  }) async => SessionMemorySettings(
    sessionId: sessionId,
    control: const MemoryControl(),
  );

  @override
  Future<List<Session>> listSessions({int limit = 50, String? after}) async =>
      List.unmodifiable(sessions);

  @override
  Future<Session> getSession({required String sessionId}) async => Session(
    sessionId: sessionId,
    title: 'Test',
    updatedAt: DateTime.utc(2027),
  );

  @override
  Future<SessionDeletionReceipt> deleteSession({
    required String sessionId,
  }) async => SessionDeletionReceipt(
    sessionId: sessionId,
    state: SessionDeletionState.completed,
    retryable: false,
    lifecycleVersion: 1,
  );

  @override
  Future<Map<String, dynamic>> denyApproval(
    String approvalId, {
    String? reason,
  }) async => const {};

  @override
  Future<TuringEventPage> listEvents({
    required String sessionId,
    int? after,
    int limit = 500,
  }) async => const TuringEventPage(events: [], latestSequence: 0);

  @override
  Future<List<Message>> listMessages({
    required String sessionId,
    int limit = 50,
    String? before,
  }) async => const [];

  @override
  Future<List<SearchHit>> searchMessages({
    required String query,
    int limit = 50,
  }) async => const [];

  @override
  Future<Map<String, dynamic>> sendMessage({
    required String sessionId,
    required String content,
    String modelProvider = 'ollama',
    String? idempotencyKey,
  }) async {
    sendMessageCalls++;
    return {'runId': 'run_1'};
  }
}
