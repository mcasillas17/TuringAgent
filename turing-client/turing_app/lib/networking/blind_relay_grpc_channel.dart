import 'dart:async';
import 'dart:typed_data';

import 'package:grpc/grpc.dart' as grpc;
import 'package:grpc/grpc_connection_interface.dart' as grpc_conn;
import 'package:grpc/service_api.dart' as grpc_api;

import 'blind_relay_client.dart';

/// gRPC [grpc_api.ClientChannel] implementation that transparently tunnels
/// unary public `/turing.v1.*` RPCs over [BlindRelayClient] inside E2E-encrypted
/// opaque envelopes (MOB-002).
///
/// Streaming RPCs fail closed with `UNIMPLEMENTED` because the orchestrator's
/// `relaybridge.UnaryGRPCDispatcher` strictly permits unary public RPCs.
class BlindRelayGrpcChannel extends grpc_conn.ClientChannelBase {
  BlindRelayGrpcChannel(this.relayClient, {this.ownsClient = true});

  final BlindRelayClient relayClient;
  final bool ownsClient;

  /// Long-lived server/client-streaming public RPCs refused fail-closed on the
  /// blind relay channel. `/turing.v1.ChatService/SendMessage` is supported as
  /// a bounded single-ack (`RunQueued`) enqueue when `idempotency_key` is set.
  static const Set<String> streamingMethods = {
    '/turing.v1.EventService/SubscribeSessionEvents',
    '/turing.v1.EventService/SubscribeSessionUpdates',
    '/turing.v1.RuntimeService/ConnectWorker',
  };

  /// Server-streaming public RPCs intentionally bridged as single-ack unary
  /// requests by `relaybridge.UnaryGRPCDispatcher`.
  static const Set<String> singleAckStreamMethods = {
    '/turing.v1.ChatService/SendMessage',
  };

  @override
  grpc_conn.ClientConnection createConnection() =>
      _BlindRelayGrpcConnection(relayClient, ownsClient: ownsClient);
}

class _BlindRelayGrpcConnection implements grpc_conn.ClientConnection {
  _BlindRelayGrpcConnection(this._relayClient, {required this.ownsClient});

  final BlindRelayClient _relayClient;
  final bool ownsClient;
  bool _closed = false;
  void Function(grpc.ConnectionState)? _onStateChanged;

  @override
  String get authority => 'turing-blind-relay';

  @override
  String get scheme => 'https';

  @override
  set onStateChanged(void Function(grpc.ConnectionState) cb) {
    _onStateChanged = cb;
  }

  @override
  void dispatchCall(grpc_conn.ClientCall call) {
    if (_closed) {
      call.onConnectionError(
        const grpc.GrpcError.unavailable('Blind relay channel is closed.'),
      );
      return;
    }
    call.onConnectionReady(this);
  }

  @override
  grpc_conn.GrpcTransportStream makeRequest(
    String path,
    Duration? timeout,
    Map<String, String> metadata,
    grpc_conn.ErrorHandler onRequestFailure, {
    required grpc_api.CallOptions callOptions,
  }) {
    if (_closed) {
      throw const grpc.GrpcError.unavailable('Blind relay channel is closed.');
    }
    if (BlindRelayGrpcChannel.streamingMethods.contains(path)) {
      throw const grpc.GrpcError.unimplemented(
        'Streaming RPCs are not supported over the blind relay.',
      );
    }
    return _BlindRelayUnaryStream(
      relayClient: _relayClient,
      fullMethod: path,
      timeout: timeout,
      metadata: metadata,
    );
  }

  @override
  Future<void> shutdown() async {
    if (_closed) return;
    _closed = true;
    _onStateChanged?.call(grpc.ConnectionState.shutdown);
    if (ownsClient) {
      await _relayClient.close();
    }
  }

  @override
  Future<void> terminate() => shutdown();
}

class _BlindRelayUnaryStream implements grpc_conn.GrpcTransportStream {
  _BlindRelayUnaryStream({
    required this.relayClient,
    required this.fullMethod,
    required this.timeout,
    required this.metadata,
  }) {
    _outgoing.stream.listen(
      (chunk) {
        _messageCount++;
        if (_messageCount > 1) {
          _fail(
            const grpc.GrpcError.unimplemented(
              'Client-streaming RPCs are not supported over the blind relay.',
            ),
          );
          return;
        }
        _requestBody = Uint8List.fromList(chunk);
      },
      onError: (Object error, StackTrace stackTrace) {
        _fail(error, stackTrace);
      },
      onDone: () {
        if (!_terminated) {
          unawaited(_execute());
        }
      },
      cancelOnError: true,
    );
  }

  final BlindRelayClient relayClient;
  final String fullMethod;
  final Duration? timeout;
  final Map<String, String> metadata;

  final StreamController<grpc.GrpcMessage> _incoming = StreamController();
  final StreamController<List<int>> _outgoing = StreamController();

  Uint8List _requestBody = Uint8List(0);
  int _messageCount = 0;
  bool _terminated = false;

  @override
  Stream<grpc.GrpcMessage> get incomingMessages => _incoming.stream;

  @override
  StreamSink<List<int>> get outgoingMessages => _outgoing.sink;

  Future<void> _execute() async {
    try {
      final resp = await relayClient.invokeUnaryGrpc(
        fullMethod: fullMethod,
        requestBody: _requestBody,
        metadata: metadata,
        timeout: timeout,
      );
      if (_terminated || _incoming.isClosed) return;
      if (resp.grpcCode != grpc.StatusCode.ok) {
        final message = resp.grpcMessage.isNotEmpty
            ? resp.grpcMessage
            : (resp.errorCode.isNotEmpty
                  ? resp.errorCode
                  : 'Blind relay RPC failed with code ${resp.grpcCode}');
        _fail(grpc.GrpcError.custom(resp.grpcCode, message));
        return;
      }
      _incoming.add(grpc.GrpcMetadata(const {'content-type': 'application/grpc'}));
      _incoming.add(grpc.GrpcData(resp.body, isCompressed: false));
      _incoming.add(grpc.GrpcMetadata(const {'grpc-status': '0'}));
      await _incoming.close();
    } catch (error, stackTrace) {
      _fail(error, stackTrace);
    }
  }

  void _fail(Object error, [StackTrace? stackTrace]) {
    if (_terminated || _incoming.isClosed) return;
    _terminated = true;
    final grpcError = error is grpc.GrpcError
        ? error
        : grpc.GrpcError.unavailable('$error');
    _incoming.addError(grpcError, stackTrace);
    unawaited(_incoming.close());
  }

  @override
  Future<void> terminate() async {
    _terminated = true;
    if (!_outgoing.isClosed) {
      await _outgoing.close();
    }
    if (!_incoming.isClosed) {
      await _incoming.close();
    }
  }
}
