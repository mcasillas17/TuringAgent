import 'package:fixnum/fixnum.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart'
    as timestamppb;
import 'package:turing_flutter_app/generated/turing/v1/health.pb.dart'
    as healthpb;
import 'package:turing_flutter_app/generated/turing/v1/telemetry.pb.dart'
    as telemetrypb;
import 'package:turing_flutter_app/models/backend_health.dart';
import 'package:turing_flutter_app/models/grpc_mappers.dart';
import 'package:turing_flutter_app/models/telemetry.dart';

void main() {
  // The mapper's whole job on this message is to preserve a distinction
  // protobuf makes very easy to lose: an unset int64 reads as 0 through the
  // ordinary getter. If that collapse happens here, every "not reported" on
  // the page silently becomes a measured zero, and no widget test would catch
  // it because the widget would be told the truth it was given.
  test('an unset count arrives as null, not as protobuf zero', () {
    final summary = GrpcMappers.telemetrySummaryToModel(
      telemetrypb.GetTelemetrySummaryResponse(
        window: telemetrypb.TelemetryWindow(
          days: 7,
          start: timestamppb.Timestamp(seconds: Int64(1772000000)),
          end: timestamppb.Timestamp(seconds: Int64(1772604800)),
        ),
        runs: telemetrypb.RunTotals(total: Int64(3), completed: Int64(3)),
        tokens: telemetrypb.TokenTotals(runsWithoutUsage: Int64(3)),
        tools: [
          telemetrypb.ToolUsage(
            serverName: 'files',
            toolName: 'files.create',
            calls: Int64(1),
            denied: Int64(1),
          ),
        ],
        models: [
          telemetrypb.ModelUsage(
            provider: 'ollama',
            model: 'qwen2.5:7b',
            runs: Int64(3),
            runsWithoutUsage: Int64(3),
          ),
        ],
        daily: [telemetrypb.DailyActivity(date: '2026-03-08', runs: Int64(1))],
      ),
    );

    expect(summary.tokens.inputTokens, isNull);
    expect(summary.tokens.outputTokens, isNull);
    expect(summary.tokens.reported, isFalse);
    expect(summary.tokens.runsWithoutUsage, 3);
    expect(summary.runs.averageDurationMs, isNull);
    expect(summary.tools.single.averageDurationMs, isNull);
    expect(summary.models.single.inputTokens, isNull);
    expect(summary.daily.single.inputTokens, isNull);
  });

  test('a reported zero survives as a reported zero', () {
    final summary = GrpcMappers.telemetrySummaryToModel(
      telemetrypb.GetTelemetrySummaryResponse(
        window: telemetrypb.TelemetryWindow(days: 7),
        tokens: telemetrypb.TokenTotals(
          inputTokens: Int64(0),
          outputTokens: Int64(0),
          runsWithUsage: Int64(1),
        ),
      ),
    );

    // Set-to-zero and never-set are the same bytes on the wire only if
    // presence is dropped, which is exactly what the proto's `optional` is
    // there to prevent.
    expect(summary.tokens.inputTokens, 0);
    expect(summary.tokens.outputTokens, 0);
    expect(summary.tokens.reported, isTrue);
  });

  test('measured counts and the window come through intact', () {
    final summary = GrpcMappers.telemetrySummaryToModel(
      telemetrypb.GetTelemetrySummaryResponse(
        window: telemetrypb.TelemetryWindow(
          days: 30,
          start: timestamppb.Timestamp(seconds: Int64(1772000000)),
          end: timestamppb.Timestamp(seconds: Int64(1774592000)),
        ),
        runs: telemetrypb.RunTotals(
          total: Int64(10),
          completed: Int64(7),
          failed: Int64(2),
          cancelled: Int64(1),
          inFlight: Int64(0),
          averageDurationMs: Int64(1500),
        ),
        tokens: telemetrypb.TokenTotals(
          inputTokens: Int64(4000),
          outputTokens: Int64(500),
          runsWithUsage: Int64(7),
        ),
        externalAgents: [
          telemetrypb.ExternalAgentUsage(
            displayName: 'Claude',
            endpointHost: 'api.anthropic.com',
            runs: Int64(4),
            inputTokens: Int64(3000),
          ),
        ],
        automations: telemetrypb.AutomationTotals(
          runs: Int64(2),
          completed: Int64(2),
          unattendedApprovals: Int64(5),
        ),
        integrations: telemetrypb.IntegrationTotals(
          connected: Int64(1),
          revoked: Int64(2),
        ),
      ),
    );

    expect(summary.window.days, 30);
    expect(summary.window.start.isUtc, isTrue);
    expect(summary.runs.averageDurationMs, 1500);
    expect(summary.tokens.inputTokens, 4000);
    expect(summary.tokens.partial, isFalse);
    expect(summary.externalAgents.single.endpointHost, 'api.anthropic.com');
    expect(summary.externalAgents.single.outputTokens, isNull);
    expect(summary.automations.unattendedApprovals, 5);
    expect(summary.integrations.revoked, 2);
    expect(summary.hasActivity, isTrue);
  });

  test('maps cache tokens, provider timings, provenance, and queue pressure', () {
    final summary = GrpcMappers.telemetrySummaryToModel(
      telemetrypb.GetTelemetrySummaryResponse(
        window: telemetrypb.TelemetryWindow(days: 7),
        runs: telemetrypb.RunTotals(
          total: Int64(2),
          completed: Int64(2),
          averageQueueWaitMs: Int64(180),
          averageProviderDurationMs: Int64(640),
          averageFirstTokenMs: Int64(95),
        ),
        tokens: telemetrypb.TokenTotals(
          inputTokens: Int64(1000),
          outputTokens: Int64(200),
          cacheReadTokens: Int64(450),
          cacheCreationTokens: Int64(50),
          runsWithUsage: Int64(2),
          provenance:
              telemetrypb.UsageProvenance.USAGE_PROVENANCE_PROVIDER_REPORTED,
        ),
        models: [
          telemetrypb.ModelUsage(
            provider: 'ollama',
            model: 'qwen2.5:7b',
            runs: Int64(2),
            cacheReadTokens: Int64(450),
            averageProviderDurationMs: Int64(640),
            averageFirstTokenMs: Int64(95),
          ),
        ],
        queuePressure: healthpb.QueuePressure(
          queuedTotal: Int64(3),
          queuedAttended: Int64(1),
          queuedUnattended: Int64(2),
          inFlightRuns: Int64(1),
          unroutableQueued: Int64(1),
          oldestQueuedAgeMs: Int64(5000),
          maxConcurrentRuns: 2,
          attendedReserveSlots: 1,
          connectedWorkers: 1,
        ),
      ),
    );

    expect(summary.runs.averageQueueWaitMs, 180);
    expect(summary.runs.averageProviderDurationMs, 640);
    expect(summary.runs.averageFirstTokenMs, 95);
    expect(summary.tokens.cacheReadTokens, 450);
    expect(summary.tokens.cacheCreationTokens, 50);
    expect(summary.tokens.provenance, UsageProvenance.providerReported);
    expect(summary.models.single.cacheReadTokens, 450);
    expect(summary.models.single.cacheCreationTokens, isNull);
    expect(summary.queuePressure?.queuedTotal, 3);
    expect(summary.queuePressure?.oldestQueuedAgeMs, 5000);
  });

  test('maps structured BackendHealth components and remediation cleanly', () {
    final health = GrpcMappers.backendHealthToModel(
      healthpb.HealthCheckResponse(
        ok: false,
        readiness: healthpb.ReadinessStatus.READINESS_STATUS_UNHEALTHY,
        components: [
          healthpb.ComponentHealth(
            id: 'local_engine',
            required: true,
            state: healthpb.ComponentHealthState.COMPONENT_HEALTH_STATE_ERROR,
            remediation:
                healthpb.HealthRemediation.HEALTH_REMEDIATION_NEEDS_PERSON,
            reasonCode: 'auth_failed',
            summary: 'Authentication with the provider or source failed.',
            consecutiveFailures: 1,
            metrics: [
              healthpb.ComponentMetric(key: 'http_status', value: Int64(401)),
            ],
          ),
          healthpb.ComponentHealth(
            id: 'scheduler',
            required: false,
            state: healthpb.ComponentHealthState.COMPONENT_HEALTH_STATE_PAUSED,
            remediation: healthpb.HealthRemediation.HEALTH_REMEDIATION_NONE,
            reasonCode: 'owner_quiet',
            summary: 'Paused while the owner quiet switch is on.',
          ),
        ],
        queuePressure: healthpb.QueuePressure(connectedWorkers: 1),
      ),
      version: '1.0.0-go',
      schemaVersion: '0045',
    );

    expect(health.ok, isFalse);
    expect(health.readiness, BackendReadinessStatus.unhealthy);
    expect(health.components, hasLength(2));
    expect(health.components.first.state, ComponentHealthState.error);
    expect(health.components.first.remediation, HealthRemediation.needsPerson);
    expect(health.components.first.metrics['http_status'], 401);
    expect(health.components.last.state, ComponentHealthState.paused);
    expect(health.queuePressure?.oldestQueuedAgeMs, isNull);
  });
}
