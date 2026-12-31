// This is a generated file - do not edit.
//
// Generated from turing/v1/reminders.proto.

// @dart = 3.3

// ignore_for_file: annotate_overrides, camel_case_types, comment_references
// ignore_for_file: constant_identifier_names
// ignore_for_file: curly_braces_in_flow_control_structures
// ignore_for_file: deprecated_member_use_from_same_package, library_prefixes
// ignore_for_file: non_constant_identifier_names, prefer_relative_imports

import 'dart:async' as $async;
import 'dart:core' as $core;

import 'package:grpc/service_api.dart' as $grpc;
import 'package:protobuf/protobuf.dart' as $pb;

import 'reminders.pb.dart' as $0;

export 'reminders.pb.dart';

/// Public-only owner prospective-memory and reminders service (PRS-001).
/// Never registered on the internal server, so no model run or internal
/// identity can fabricate reminders or smuggle unattended execution.
@$pb.GrpcServiceName('turing.v1.ReminderService')
class ReminderServiceClient extends $grpc.Client {
  /// The hostname for this service.
  static const $core.String defaultHost = '';

  /// OAuth scopes needed for the client.
  static const $core.List<$core.String> oauthScopes = [
    '',
  ];

  ReminderServiceClient(super.channel, {super.options, super.interceptors});

  $grpc.ResponseFuture<$0.Reminder> createReminder(
    $0.CreateReminderRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$createReminder, request, options: options);
  }

  $grpc.ResponseFuture<$0.Reminder> getReminder(
    $0.GetReminderRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$getReminder, request, options: options);
  }

  $grpc.ResponseFuture<$0.ListRemindersResponse> listReminders(
    $0.ListRemindersRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$listReminders, request, options: options);
  }

  $grpc.ResponseFuture<$0.Reminder> updateReminder(
    $0.UpdateReminderRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$updateReminder, request, options: options);
  }

  $grpc.ResponseFuture<$0.Reminder> snoozeReminder(
    $0.SnoozeReminderRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$snoozeReminder, request, options: options);
  }

  $grpc.ResponseFuture<$0.Reminder> completeReminder(
    $0.CompleteReminderRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$completeReminder, request, options: options);
  }

  $grpc.ResponseFuture<$0.Reminder> cancelReminder(
    $0.CancelReminderRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$cancelReminder, request, options: options);
  }

  $grpc.ResponseFuture<$0.DeleteReminderResponse> deleteReminder(
    $0.DeleteReminderRequest request, {
    $grpc.CallOptions? options,
  }) {
    return $createUnaryCall(_$deleteReminder, request, options: options);
  }

  // method descriptors

  static final _$createReminder =
      $grpc.ClientMethod<$0.CreateReminderRequest, $0.Reminder>(
          '/turing.v1.ReminderService/CreateReminder',
          ($0.CreateReminderRequest value) => value.writeToBuffer(),
          $0.Reminder.fromBuffer);
  static final _$getReminder =
      $grpc.ClientMethod<$0.GetReminderRequest, $0.Reminder>(
          '/turing.v1.ReminderService/GetReminder',
          ($0.GetReminderRequest value) => value.writeToBuffer(),
          $0.Reminder.fromBuffer);
  static final _$listReminders =
      $grpc.ClientMethod<$0.ListRemindersRequest, $0.ListRemindersResponse>(
          '/turing.v1.ReminderService/ListReminders',
          ($0.ListRemindersRequest value) => value.writeToBuffer(),
          $0.ListRemindersResponse.fromBuffer);
  static final _$updateReminder =
      $grpc.ClientMethod<$0.UpdateReminderRequest, $0.Reminder>(
          '/turing.v1.ReminderService/UpdateReminder',
          ($0.UpdateReminderRequest value) => value.writeToBuffer(),
          $0.Reminder.fromBuffer);
  static final _$snoozeReminder =
      $grpc.ClientMethod<$0.SnoozeReminderRequest, $0.Reminder>(
          '/turing.v1.ReminderService/SnoozeReminder',
          ($0.SnoozeReminderRequest value) => value.writeToBuffer(),
          $0.Reminder.fromBuffer);
  static final _$completeReminder =
      $grpc.ClientMethod<$0.CompleteReminderRequest, $0.Reminder>(
          '/turing.v1.ReminderService/CompleteReminder',
          ($0.CompleteReminderRequest value) => value.writeToBuffer(),
          $0.Reminder.fromBuffer);
  static final _$cancelReminder =
      $grpc.ClientMethod<$0.CancelReminderRequest, $0.Reminder>(
          '/turing.v1.ReminderService/CancelReminder',
          ($0.CancelReminderRequest value) => value.writeToBuffer(),
          $0.Reminder.fromBuffer);
  static final _$deleteReminder =
      $grpc.ClientMethod<$0.DeleteReminderRequest, $0.DeleteReminderResponse>(
          '/turing.v1.ReminderService/DeleteReminder',
          ($0.DeleteReminderRequest value) => value.writeToBuffer(),
          $0.DeleteReminderResponse.fromBuffer);
}

@$pb.GrpcServiceName('turing.v1.ReminderService')
abstract class ReminderServiceBase extends $grpc.Service {
  $core.String get $name => 'turing.v1.ReminderService';

  ReminderServiceBase() {
    $addMethod($grpc.ServiceMethod<$0.CreateReminderRequest, $0.Reminder>(
        'CreateReminder',
        createReminder_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CreateReminderRequest.fromBuffer(value),
        ($0.Reminder value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.GetReminderRequest, $0.Reminder>(
        'GetReminder',
        getReminder_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.GetReminderRequest.fromBuffer(value),
        ($0.Reminder value) => value.writeToBuffer()));
    $addMethod(
        $grpc.ServiceMethod<$0.ListRemindersRequest, $0.ListRemindersResponse>(
            'ListReminders',
            listReminders_Pre,
            false,
            false,
            ($core.List<$core.int> value) =>
                $0.ListRemindersRequest.fromBuffer(value),
            ($0.ListRemindersResponse value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.UpdateReminderRequest, $0.Reminder>(
        'UpdateReminder',
        updateReminder_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.UpdateReminderRequest.fromBuffer(value),
        ($0.Reminder value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.SnoozeReminderRequest, $0.Reminder>(
        'SnoozeReminder',
        snoozeReminder_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.SnoozeReminderRequest.fromBuffer(value),
        ($0.Reminder value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CompleteReminderRequest, $0.Reminder>(
        'CompleteReminder',
        completeReminder_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CompleteReminderRequest.fromBuffer(value),
        ($0.Reminder value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.CancelReminderRequest, $0.Reminder>(
        'CancelReminder',
        cancelReminder_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.CancelReminderRequest.fromBuffer(value),
        ($0.Reminder value) => value.writeToBuffer()));
    $addMethod($grpc.ServiceMethod<$0.DeleteReminderRequest,
            $0.DeleteReminderResponse>(
        'DeleteReminder',
        deleteReminder_Pre,
        false,
        false,
        ($core.List<$core.int> value) =>
            $0.DeleteReminderRequest.fromBuffer(value),
        ($0.DeleteReminderResponse value) => value.writeToBuffer()));
  }

  $async.Future<$0.Reminder> createReminder_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CreateReminderRequest> $request) async {
    return createReminder($call, await $request);
  }

  $async.Future<$0.Reminder> createReminder(
      $grpc.ServiceCall call, $0.CreateReminderRequest request);

  $async.Future<$0.Reminder> getReminder_Pre($grpc.ServiceCall $call,
      $async.Future<$0.GetReminderRequest> $request) async {
    return getReminder($call, await $request);
  }

  $async.Future<$0.Reminder> getReminder(
      $grpc.ServiceCall call, $0.GetReminderRequest request);

  $async.Future<$0.ListRemindersResponse> listReminders_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.ListRemindersRequest> $request) async {
    return listReminders($call, await $request);
  }

  $async.Future<$0.ListRemindersResponse> listReminders(
      $grpc.ServiceCall call, $0.ListRemindersRequest request);

  $async.Future<$0.Reminder> updateReminder_Pre($grpc.ServiceCall $call,
      $async.Future<$0.UpdateReminderRequest> $request) async {
    return updateReminder($call, await $request);
  }

  $async.Future<$0.Reminder> updateReminder(
      $grpc.ServiceCall call, $0.UpdateReminderRequest request);

  $async.Future<$0.Reminder> snoozeReminder_Pre($grpc.ServiceCall $call,
      $async.Future<$0.SnoozeReminderRequest> $request) async {
    return snoozeReminder($call, await $request);
  }

  $async.Future<$0.Reminder> snoozeReminder(
      $grpc.ServiceCall call, $0.SnoozeReminderRequest request);

  $async.Future<$0.Reminder> completeReminder_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CompleteReminderRequest> $request) async {
    return completeReminder($call, await $request);
  }

  $async.Future<$0.Reminder> completeReminder(
      $grpc.ServiceCall call, $0.CompleteReminderRequest request);

  $async.Future<$0.Reminder> cancelReminder_Pre($grpc.ServiceCall $call,
      $async.Future<$0.CancelReminderRequest> $request) async {
    return cancelReminder($call, await $request);
  }

  $async.Future<$0.Reminder> cancelReminder(
      $grpc.ServiceCall call, $0.CancelReminderRequest request);

  $async.Future<$0.DeleteReminderResponse> deleteReminder_Pre(
      $grpc.ServiceCall $call,
      $async.Future<$0.DeleteReminderRequest> $request) async {
    return deleteReminder($call, await $request);
  }

  $async.Future<$0.DeleteReminderResponse> deleteReminder(
      $grpc.ServiceCall call, $0.DeleteReminderRequest request);
}
