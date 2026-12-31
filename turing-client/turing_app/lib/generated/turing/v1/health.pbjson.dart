// This is a generated file - do not edit.
//
// Generated from turing/v1/health.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports
// ignore_for_file: unused_import

import 'dart:convert' as $convert;
import 'dart:core' as $core;
import 'dart:typed_data' as $typed_data;

@$core.Deprecated('Use readinessStatusDescriptor instead')
const ReadinessStatus$json = {
  '1': 'ReadinessStatus',
  '2': [
    {'1': 'READINESS_STATUS_UNSPECIFIED', '2': 0},
    {'1': 'READINESS_STATUS_READY', '2': 1},
    {'1': 'READINESS_STATUS_STARTING', '2': 2},
    {'1': 'READINESS_STATUS_DEGRADED', '2': 3},
    {'1': 'READINESS_STATUS_UNHEALTHY', '2': 4},
  ],
};

/// Descriptor for `ReadinessStatus`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List readinessStatusDescriptor = $convert.base64Decode(
    'Cg9SZWFkaW5lc3NTdGF0dXMSIAocUkVBRElORVNTX1NUQVRVU19VTlNQRUNJRklFRBAAEhoKFl'
    'JFQURJTkVTU19TVEFUVVNfUkVBRFkQARIdChlSRUFESU5FU1NfU1RBVFVTX1NUQVJUSU5HEAIS'
    'HQoZUkVBRElORVNTX1NUQVRVU19ERUdSQURFRBADEh4KGlJFQURJTkVTU19TVEFUVVNfVU5IRU'
    'FMVEhZEAQ=');

@$core.Deprecated('Use componentHealthStateDescriptor instead')
const ComponentHealthState$json = {
  '1': 'ComponentHealthState',
  '2': [
    {'1': 'COMPONENT_HEALTH_STATE_UNSPECIFIED', '2': 0},
    {'1': 'COMPONENT_HEALTH_STATE_STARTING', '2': 1},
    {'1': 'COMPONENT_HEALTH_STATE_READY', '2': 2},
    {'1': 'COMPONENT_HEALTH_STATE_PAUSED', '2': 3},
    {'1': 'COMPONENT_HEALTH_STATE_DEGRADED', '2': 4},
    {'1': 'COMPONENT_HEALTH_STATE_ERROR', '2': 5},
  ],
};

/// Descriptor for `ComponentHealthState`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List componentHealthStateDescriptor = $convert.base64Decode(
    'ChRDb21wb25lbnRIZWFsdGhTdGF0ZRImCiJDT01QT05FTlRfSEVBTFRIX1NUQVRFX1VOU1BFQ0'
    'lGSUVEEAASIwofQ09NUE9ORU5UX0hFQUxUSF9TVEFURV9TVEFSVElORxABEiAKHENPTVBPTkVO'
    'VF9IRUFMVEhfU1RBVEVfUkVBRFkQAhIhCh1DT01QT05FTlRfSEVBTFRIX1NUQVRFX1BBVVNFRB'
    'ADEiMKH0NPTVBPTkVOVF9IRUFMVEhfU1RBVEVfREVHUkFERUQQBBIgChxDT01QT05FTlRfSEVB'
    'TFRIX1NUQVRFX0VSUk9SEAU=');

@$core.Deprecated('Use healthRemediationDescriptor instead')
const HealthRemediation$json = {
  '1': 'HealthRemediation',
  '2': [
    {'1': 'HEALTH_REMEDIATION_UNSPECIFIED', '2': 0},
    {'1': 'HEALTH_REMEDIATION_NONE', '2': 1},
    {'1': 'HEALTH_REMEDIATION_RESTART_MAY_FIX', '2': 2},
    {'1': 'HEALTH_REMEDIATION_NEEDS_PERSON', '2': 3},
  ],
};

/// Descriptor for `HealthRemediation`. Decode as a `google.protobuf.EnumDescriptorProto`.
final $typed_data.Uint8List healthRemediationDescriptor = $convert.base64Decode(
    'ChFIZWFsdGhSZW1lZGlhdGlvbhIiCh5IRUFMVEhfUkVNRURJQVRJT05fVU5TUEVDSUZJRUQQAB'
    'IbChdIRUFMVEhfUkVNRURJQVRJT05fTk9ORRABEiYKIkhFQUxUSF9SRU1FRElBVElPTl9SRVNU'
    'QVJUX01BWV9GSVgQAhIjCh9IRUFMVEhfUkVNRURJQVRJT05fTkVFRFNfUEVSU09OEAM=');

@$core.Deprecated('Use componentMetricDescriptor instead')
const ComponentMetric$json = {
  '1': 'ComponentMetric',
  '2': [
    {'1': 'key', '3': 1, '4': 1, '5': 9, '10': 'key'},
    {'1': 'value', '3': 2, '4': 1, '5': 3, '10': 'value'},
  ],
};

/// Descriptor for `ComponentMetric`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List componentMetricDescriptor = $convert.base64Decode(
    'Cg9Db21wb25lbnRNZXRyaWMSEAoDa2V5GAEgASgJUgNrZXkSFAoFdmFsdWUYAiABKANSBXZhbH'
    'Vl');

@$core.Deprecated('Use componentHealthDescriptor instead')
const ComponentHealth$json = {
  '1': 'ComponentHealth',
  '2': [
    {'1': 'id', '3': 1, '4': 1, '5': 9, '10': 'id'},
    {'1': 'required', '3': 2, '4': 1, '5': 8, '10': 'required'},
    {
      '1': 'state',
      '3': 3,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ComponentHealthState',
      '10': 'state'
    },
    {
      '1': 'remediation',
      '3': 4,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.HealthRemediation',
      '10': 'remediation'
    },
    {'1': 'reason_code', '3': 5, '4': 1, '5': 9, '10': 'reasonCode'},
    {'1': 'summary', '3': 6, '4': 1, '5': 9, '10': 'summary'},
    {
      '1': 'consecutive_failures',
      '3': 7,
      '4': 1,
      '5': 5,
      '10': 'consecutiveFailures'
    },
    {
      '1': 'metrics',
      '3': 8,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ComponentMetric',
      '10': 'metrics'
    },
    {
      '1': 'updated_at',
      '3': 9,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'updatedAt'
    },
  ],
};

/// Descriptor for `ComponentHealth`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List componentHealthDescriptor = $convert.base64Decode(
    'Cg9Db21wb25lbnRIZWFsdGgSDgoCaWQYASABKAlSAmlkEhoKCHJlcXVpcmVkGAIgASgIUghyZX'
    'F1aXJlZBI1CgVzdGF0ZRgDIAEoDjIfLnR1cmluZy52MS5Db21wb25lbnRIZWFsdGhTdGF0ZVIF'
    'c3RhdGUSPgoLcmVtZWRpYXRpb24YBCABKA4yHC50dXJpbmcudjEuSGVhbHRoUmVtZWRpYXRpb2'
    '5SC3JlbWVkaWF0aW9uEh8KC3JlYXNvbl9jb2RlGAUgASgJUgpyZWFzb25Db2RlEhgKB3N1bW1h'
    'cnkYBiABKAlSB3N1bW1hcnkSMQoUY29uc2VjdXRpdmVfZmFpbHVyZXMYByABKAVSE2NvbnNlY3'
    'V0aXZlRmFpbHVyZXMSNAoHbWV0cmljcxgIIAMoCzIaLnR1cmluZy52MS5Db21wb25lbnRNZXRy'
    'aWNSB21ldHJpY3MSOQoKdXBkYXRlZF9hdBgJIAEoCzIaLmdvb2dsZS5wcm90b2J1Zi5UaW1lc3'
    'RhbXBSCXVwZGF0ZWRBdA==');

@$core.Deprecated('Use queuePressureDescriptor instead')
const QueuePressure$json = {
  '1': 'QueuePressure',
  '2': [
    {'1': 'queued_total', '3': 1, '4': 1, '5': 3, '10': 'queuedTotal'},
    {'1': 'queued_attended', '3': 2, '4': 1, '5': 3, '10': 'queuedAttended'},
    {
      '1': 'queued_unattended',
      '3': 3,
      '4': 1,
      '5': 3,
      '10': 'queuedUnattended'
    },
    {'1': 'in_flight_runs', '3': 4, '4': 1, '5': 3, '10': 'inFlightRuns'},
    {
      '1': 'waiting_approval_runs',
      '3': 5,
      '4': 1,
      '5': 3,
      '10': 'waitingApprovalRuns'
    },
    {
      '1': 'unroutable_queued',
      '3': 6,
      '4': 1,
      '5': 3,
      '10': 'unroutableQueued'
    },
    {
      '1': 'oldest_queued_age_ms',
      '3': 7,
      '4': 1,
      '5': 3,
      '9': 0,
      '10': 'oldestQueuedAgeMs',
      '17': true
    },
    {
      '1': 'max_concurrent_runs',
      '3': 8,
      '4': 1,
      '5': 5,
      '10': 'maxConcurrentRuns'
    },
    {
      '1': 'attended_reserve_slots',
      '3': 9,
      '4': 1,
      '5': 5,
      '10': 'attendedReserveSlots'
    },
    {
      '1': 'connected_workers',
      '3': 10,
      '4': 1,
      '5': 5,
      '10': 'connectedWorkers'
    },
  ],
  '8': [
    {'1': '_oldest_queued_age_ms'},
  ],
};

/// Descriptor for `QueuePressure`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List queuePressureDescriptor = $convert.base64Decode(
    'Cg1RdWV1ZVByZXNzdXJlEiEKDHF1ZXVlZF90b3RhbBgBIAEoA1ILcXVldWVkVG90YWwSJwoPcX'
    'VldWVkX2F0dGVuZGVkGAIgASgDUg5xdWV1ZWRBdHRlbmRlZBIrChFxdWV1ZWRfdW5hdHRlbmRl'
    'ZBgDIAEoA1IQcXVldWVkVW5hdHRlbmRlZBIkCg5pbl9mbGlnaHRfcnVucxgEIAEoA1IMaW5GbG'
    'lnaHRSdW5zEjIKFXdhaXRpbmdfYXBwcm92YWxfcnVucxgFIAEoA1ITd2FpdGluZ0FwcHJvdmFs'
    'UnVucxIrChF1bnJvdXRhYmxlX3F1ZXVlZBgGIAEoA1IQdW5yb3V0YWJsZVF1ZXVlZBI0ChRvbG'
    'Rlc3RfcXVldWVkX2FnZV9tcxgHIAEoA0gAUhFvbGRlc3RRdWV1ZWRBZ2VNc4gBARIuChNtYXhf'
    'Y29uY3VycmVudF9ydW5zGAggASgFUhFtYXhDb25jdXJyZW50UnVucxI0ChZhdHRlbmRlZF9yZX'
    'NlcnZlX3Nsb3RzGAkgASgFUhRhdHRlbmRlZFJlc2VydmVTbG90cxIrChFjb25uZWN0ZWRfd29y'
    'a2VycxgKIAEoBVIQY29ubmVjdGVkV29ya2Vyc0IXChVfb2xkZXN0X3F1ZXVlZF9hZ2VfbXM=');

@$core.Deprecated('Use healthCheckRequestDescriptor instead')
const HealthCheckRequest$json = {
  '1': 'HealthCheckRequest',
};

/// Descriptor for `HealthCheckRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List healthCheckRequestDescriptor =
    $convert.base64Decode('ChJIZWFsdGhDaGVja1JlcXVlc3Q=');

@$core.Deprecated('Use healthCheckResponseDescriptor instead')
const HealthCheckResponse$json = {
  '1': 'HealthCheckResponse',
  '2': [
    {'1': 'ok', '3': 1, '4': 1, '5': 8, '10': 'ok'},
    {
      '1': 'readiness',
      '3': 2,
      '4': 1,
      '5': 14,
      '6': '.turing.v1.ReadinessStatus',
      '10': 'readiness'
    },
    {
      '1': 'components',
      '3': 3,
      '4': 3,
      '5': 11,
      '6': '.turing.v1.ComponentHealth',
      '10': 'components'
    },
    {
      '1': 'queue_pressure',
      '3': 4,
      '4': 1,
      '5': 11,
      '6': '.turing.v1.QueuePressure',
      '10': 'queuePressure'
    },
    {
      '1': 'checked_at',
      '3': 5,
      '4': 1,
      '5': 11,
      '6': '.google.protobuf.Timestamp',
      '10': 'checkedAt'
    },
  ],
};

/// Descriptor for `HealthCheckResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List healthCheckResponseDescriptor = $convert.base64Decode(
    'ChNIZWFsdGhDaGVja1Jlc3BvbnNlEg4KAm9rGAEgASgIUgJvaxI4CglyZWFkaW5lc3MYAiABKA'
    '4yGi50dXJpbmcudjEuUmVhZGluZXNzU3RhdHVzUglyZWFkaW5lc3MSOgoKY29tcG9uZW50cxgD'
    'IAMoCzIaLnR1cmluZy52MS5Db21wb25lbnRIZWFsdGhSCmNvbXBvbmVudHMSPwoOcXVldWVfcH'
    'Jlc3N1cmUYBCABKAsyGC50dXJpbmcudjEuUXVldWVQcmVzc3VyZVINcXVldWVQcmVzc3VyZRI5'
    'CgpjaGVja2VkX2F0GAUgASgLMhouZ29vZ2xlLnByb3RvYnVmLlRpbWVzdGFtcFIJY2hlY2tlZE'
    'F0');

@$core.Deprecated('Use versionRequestDescriptor instead')
const VersionRequest$json = {
  '1': 'VersionRequest',
};

/// Descriptor for `VersionRequest`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List versionRequestDescriptor =
    $convert.base64Decode('Cg5WZXJzaW9uUmVxdWVzdA==');

@$core.Deprecated('Use versionResponseDescriptor instead')
const VersionResponse$json = {
  '1': 'VersionResponse',
  '2': [
    {'1': 'version', '3': 1, '4': 1, '5': 9, '10': 'version'},
    {'1': 'schema_version', '3': 2, '4': 1, '5': 9, '10': 'schemaVersion'},
  ],
};

/// Descriptor for `VersionResponse`. Decode as a `google.protobuf.DescriptorProto`.
final $typed_data.Uint8List versionResponseDescriptor = $convert.base64Decode(
    'Cg9WZXJzaW9uUmVzcG9uc2USGAoHdmVyc2lvbhgBIAEoCVIHdmVyc2lvbhIlCg5zY2hlbWFfdm'
    'Vyc2lvbhgCIAEoCVINc2NoZW1hVmVyc2lvbg==');
