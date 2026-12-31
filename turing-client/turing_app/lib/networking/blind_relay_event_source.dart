import 'dart:async';

import 'package:grpc/grpc.dart' as grpc;

import '../models/turing_event.dart';
import 'api_client.dart';
import 'device_auth_controller.dart';
import 'event_source.dart';

/// Unary polling [TuringEventSource] used when connected through the MOB-002
/// blind relay (whose orchestrator bridge serves unary public gRPC only).
///
/// Polls `EventService.ListEvents` for the active conversation with:
/// - adaptive page-size halving on `RESOURCE_EXHAUSTED` (surfacing an explicit
///   error if even a single event exceeds the relay envelope cap),
/// - immediate multi-page catch-up while `latestSequence > cursor`,
/// - bounded exponential backoff on transient failures, and
/// - clean termination on `resyncRequired`, `UNAUTHENTICATED`, or `close()`.
class BlindRelayEventSource
    implements TuringEventSource, TuringSessionUpdateSource {
  BlindRelayEventSource({
    required this.apiClient,
    this.pollInterval = const Duration(seconds: 2),
    this.maxBackoff = const Duration(seconds: 30),
    this.pageLimit = 100,
  });

  final TuringApi apiClient;
  final Duration pollInterval;
  final Duration maxBackoff;
  final int pageLimit;

  bool _closed = false;
  final List<StreamController<TuringEvent>> _controllers = [];

  @override
  Stream<TuringEvent> connect({required String sessionId, int? lastSequence}) {
    late final StreamController<TuringEvent> controller;
    var cancelled = false;
    var cursor = lastSequence ?? 0;

    controller = StreamController<TuringEvent>(
      onCancel: () {
        cancelled = true;
        _controllers.remove(controller);
      },
    );
    _controllers.add(controller);

    unawaited(() async {
      var backoff = pollInterval;
      final maxLimit = pageLimit < 1 ? 1 : pageLimit;
      var currentLimit = maxLimit;
      var cleanPagesSinceHalve = 0;
      while (!_closed && !cancelled && !controller.isClosed) {
        var fetchNextImmediately = false;
        try {
          final page = await apiClient.listEvents(
            sessionId: sessionId,
            after: cursor > 0 ? cursor : null,
            limit: currentLimit,
          );
          if (_closed || cancelled || controller.isClosed) return;
          backoff = pollInterval;
          if (currentLimit < maxLimit) {
            cleanPagesSinceHalve++;
            if (cleanPagesSinceHalve >= 2) {
              cleanPagesSinceHalve = 0;
              final grown = currentLimit * 2;
              currentLimit = grown > maxLimit ? maxLimit : grown;
            }
          }
          if (page.resyncRequired) {
            controller.addError(
              const TuringApiException(
                code: 'failed_precondition',
                message: 'resync required',
              ),
            );
            await controller.close();
            return;
          }
          var advanced = false;
          for (final event in page.events) {
            if (_closed || cancelled || controller.isClosed) return;
            if (event.sequence > cursor) {
              cursor = event.sequence;
              advanced = true;
            }
            controller.add(event);
          }
          // Catch up immediately across multi-page backlogs without waiting
          // a full pollInterval between consecutive pages.
          if (advanced && page.latestSequence > cursor) {
            fetchNextImmediately = true;
          }
        } catch (error, stackTrace) {
          if (_closed || cancelled || controller.isClosed) return;
          if (DeviceAuthController.isAuthFailure(error)) {
            controller.addError(error, stackTrace);
            await controller.close();
            return;
          }
          if (_isPayloadTooLarge(error)) {
            cleanPagesSinceHalve = 0;
            if (currentLimit > 1) {
              currentLimit = (currentLimit ~/ 2).clamp(1, currentLimit - 1);
              fetchNextImmediately = true;
            } else {
              controller.addError(
                const TuringApiException(
                  code: 'resource_exhausted',
                  message:
                      'Event exceeds the blind relay envelope payload limit.',
                ),
                stackTrace,
              );
              await controller.close();
              return;
            }
          } else {
            final doubled = backoff * 2;
            backoff = doubled > maxBackoff ? maxBackoff : doubled;
          }
        }
        if (_closed || cancelled || controller.isClosed) return;
        if (!fetchNextImmediately) {
          await Future<void>.delayed(backoff);
        }
      }
    }());

    return controller.stream;
  }

  static bool _isPayloadTooLarge(Object error) {
    if (error is grpc.GrpcError) {
      if (error.code != grpc.StatusCode.resourceExhausted) return false;
      final msg = (error.message ?? '').toLowerCase();
      return !msg.contains('hub_busy') && !msg.contains('queue_full');
    }
    if (error is TuringApiException) {
      if (error.code != 'resource_exhausted') return false;
      final msg = error.message.toLowerCase();
      return !msg.contains('hub_busy') && !msg.contains('queue_full');
    }
    return false;
  }

  @override
  Stream<TuringEvent> connectSessionUpdates() {
    // Blind-relay sessions rely on unary refresh (initial load, send, resume,
    // and AttentionQueue coalescing) rather than holding an open stream.
    final controller = StreamController<TuringEvent>();
    _controllers.add(controller);
    controller.onCancel = () => _controllers.remove(controller);
    return controller.stream;
  }

  @override
  void close() {
    if (_closed) return;
    _closed = true;
    final active = List<StreamController<TuringEvent>>.of(_controllers);
    _controllers.clear();
    for (final controller in active) {
      if (!controller.isClosed) {
        unawaited(controller.close());
      }
    }
  }
}
