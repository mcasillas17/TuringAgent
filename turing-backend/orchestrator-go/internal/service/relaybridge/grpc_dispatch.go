package relaybridge

import (
	"context"
	"errors"
	"fmt"
	"net"
	"sync"

	turingv1 "github.com/mcasillas17/TuringAgent/gen/turing/v1/go/turing/v1"
	"github.com/mcasillas17/TuringAgent/turing-backend/internal/blindrelay"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/encoding"
	"google.golang.org/grpc/mem"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

// ErrGRPCMethodNotAllowed is returned when a remote peer attempts to invoke an
// unregistered, internal-only, or streaming gRPC method over the blind relay.
var ErrGRPCMethodNotAllowed = errors.New("gRPC method is not an allowed unary public RPC")

// UnaryGRPCDispatcher invokes unary public gRPC methods on a dedicated
// in-process grpc.Server backed by net.Pipe() (zero TCP ports opened).
// Every connection carries a synthetic non-loopback peer address so
// auth.IsLoopbackPeer(ctx) is always false, and the server is configured with
// requiredToken="" so TURING_CLIENT_API_KEY can never authenticate over the
// blind relay — only SEC-001 paired device tokens (tdt_...) and Ed25519
// self-authenticated pairing/refresh RPCs are accepted.
//
// In addition to unary methods, ChatService/SendMessage is supported strictly
// as a single-acknowledgment enqueue when idempotency_key is non-empty: it reads
// only the initial RunQueued ChatStreamEvent and closes the stream so the
// durable run executes asynchronously and clients poll EventService/ListEvents.
type UnaryGRPCDispatcher struct {
	server         *grpc.Server
	listener       *pipeListener
	conn           *grpc.ClientConn
	unaryMethods   map[string]struct{}
	hasSendMessage bool
	maxBodyBytes   int

	serveDone chan struct{}
	closeOnce sync.Once
}

// NewUnaryGRPCDispatcher starts serving server over a private in-memory pipe
// and returns a bounded unary dispatcher. The caller must call Close on shutdown.
func NewUnaryGRPCDispatcher(server *grpc.Server, maxRelayPayloadBytes int) (*UnaryGRPCDispatcher, error) {
	if server == nil {
		return nil, errors.New("relay gRPC server is required")
	}
	unaryMethods := make(map[string]struct{})
	hasSendMessage := false
	for svcName, info := range server.GetServiceInfo() {
		for _, m := range info.Methods {
			full := "/" + svcName + "/" + m.Name
			if m.IsClientStream || m.IsServerStream {
				if full == turingv1.ChatService_SendMessage_FullMethodName && !m.IsClientStream && m.IsServerStream {
					hasSendMessage = true
				}
				continue
			}
			unaryMethods[full] = struct{}{}
		}
	}

	lis := newPipeListener()
	serveDone := make(chan struct{})
	go func() {
		defer close(serveDone)
		_ = server.Serve(lis)
	}()

	maxBody := blindrelay.MaxTunnelBodyBytes(maxRelayPayloadBytes)
	if maxBody <= 0 {
		maxBody = blindrelay.MaxTunnelBodyBytes(blindrelay.DefaultMaxPayloadBytes)
	}

	conn, err := grpc.NewClient(
		"passthrough:///turing-blind-relay-local",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.dial(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallSendMsgSize(maxBody+1024),
			grpc.MaxCallRecvMsgSize(maxBody+1024),
		),
	)
	if err != nil {
		_ = lis.Close()
		server.Stop()
		<-serveDone
		return nil, fmt.Errorf("create in-process relay gRPC client: %w", err)
	}

	return &UnaryGRPCDispatcher{
		server:         server,
		listener:       lis,
		conn:           conn,
		unaryMethods:   unaryMethods,
		hasSendMessage: hasSendMessage,
		maxBodyBytes:   maxBody,
		serveDone:      serveDone,
	}, nil
}

// InvokeUnary forwards one unary protobuf request through the in-process
// relay public gRPC server, or executes ChatService/SendMessage as a bounded
// single-ack enqueue when idempotency_key is provided.
func (d *UnaryGRPCDispatcher) InvokeUnary(ctx context.Context, fullMethod string, reqBody []byte, md metadata.MD) ([]byte, codes.Code, string, error) {
	if d == nil {
		return nil, codes.Unavailable, "gRPC bridge unavailable", errors.New("dispatcher is nil")
	}
	if fullMethod == turingv1.ChatService_SendMessage_FullMethodName && d.hasSendMessage {
		return d.invokeSendMessageSingleAck(ctx, reqBody, md)
	}
	if _, ok := d.unaryMethods[fullMethod]; !ok {
		return nil, codes.PermissionDenied, "method is not an allowed unary public RPC", ErrGRPCMethodNotAllowed
	}
	callCtx := ctx
	if len(md) > 0 {
		callCtx = metadata.NewOutgoingContext(ctx, md)
	}
	reqFrame := rawProtoFrame(reqBody)
	var respFrame rawProtoFrame
	err := d.conn.Invoke(
		callCtx,
		fullMethod,
		&reqFrame,
		&respFrame,
		grpc.ForceCodecV2(rawProtoCodec{}),
	)
	if err != nil {
		st, _ := status.FromError(err)
		return nil, st.Code(), st.Message(), nil
	}
	return []byte(respFrame), codes.OK, "", nil
}

func (d *UnaryGRPCDispatcher) invokeSendMessageSingleAck(ctx context.Context, reqBody []byte, md metadata.MD) ([]byte, codes.Code, string, error) {
	var parsed turingv1.SendMessageRequest
	if err := proto.Unmarshal(reqBody, &parsed); err != nil {
		return nil, codes.InvalidArgument, "malformed SendMessageRequest", nil
	}
	if parsed.GetIdempotencyKey() == "" {
		return nil, codes.InvalidArgument, "idempotency_key is required when sending messages over the blind relay", nil
	}

	callCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	if len(md) > 0 {
		callCtx = metadata.NewOutgoingContext(callCtx, md)
	}

	stream, err := d.conn.NewStream(
		callCtx,
		&grpc.StreamDesc{
			StreamName:    "SendMessage",
			ServerStreams: true,
		},
		turingv1.ChatService_SendMessage_FullMethodName,
		grpc.ForceCodecV2(rawProtoCodec{}),
	)
	if err != nil {
		st, _ := status.FromError(err)
		return nil, st.Code(), st.Message(), nil
	}

	reqFrame := rawProtoFrame(reqBody)
	if err := stream.SendMsg(&reqFrame); err != nil {
		st, _ := status.FromError(err)
		return nil, st.Code(), st.Message(), nil
	}
	if err := stream.CloseSend(); err != nil {
		st, _ := status.FromError(err)
		return nil, st.Code(), st.Message(), nil
	}

	var firstFrame rawProtoFrame
	if err := stream.RecvMsg(&firstFrame); err != nil {
		st, _ := status.FromError(err)
		return nil, st.Code(), st.Message(), nil
	}
	var ev turingv1.ChatStreamEvent
	if err := proto.Unmarshal(firstFrame, &ev); err != nil || ev.GetRunQueued() == nil {
		return nil, codes.Internal, "expected initial RunQueued acknowledgment from SendMessage", nil
	}
	return []byte(firstFrame), codes.OK, "", nil
}

// UnaryMethods returns a copy of the closed set of registered unary public
// gRPC method paths this dispatcher permits.
func (d *UnaryGRPCDispatcher) UnaryMethods() map[string]struct{} {
	if d == nil {
		return nil
	}
	out := make(map[string]struct{}, len(d.unaryMethods))
	for k := range d.unaryMethods {
		out[k] = struct{}{}
	}
	return out
}

// Close shuts down the in-process client connection, listener, and server.
func (d *UnaryGRPCDispatcher) Close() {
	if d == nil {
		return
	}
	d.closeOnce.Do(func() {
		if d.conn != nil {
			_ = d.conn.Close()
		}
		if d.listener != nil {
			_ = d.listener.Close()
		}
		if d.server != nil {
			d.server.Stop()
		}
		if d.serveDone != nil {
			<-d.serveDone
		}
	})
}

type rawProtoFrame []byte

type rawProtoCodec struct{}

var _ encoding.CodecV2 = rawProtoCodec{}

func (rawProtoCodec) Name() string { return "proto" }

func (rawProtoCodec) Marshal(v any) (mem.BufferSlice, error) {
	frame, ok := v.(*rawProtoFrame)
	if !ok {
		return nil, fmt.Errorf("rawProtoCodec: unsupported type %T", v)
	}
	if frame == nil || len(*frame) == 0 {
		return nil, nil
	}
	buf := append([]byte(nil), (*frame)...)
	return mem.BufferSlice{mem.SliceBuffer(buf)}, nil
}

func (rawProtoCodec) Unmarshal(data mem.BufferSlice, v any) error {
	frame, ok := v.(*rawProtoFrame)
	if !ok {
		return fmt.Errorf("rawProtoCodec: unsupported type %T", v)
	}
	*frame = rawProtoFrame(data.Materialize())
	return nil
}

type relayNetAddr struct {
	network string
	address string
}

func (a relayNetAddr) Network() string { return a.network }
func (a relayNetAddr) String() string  { return a.address }

type relayConn struct {
	net.Conn
	localAddr  net.Addr
	remoteAddr net.Addr
}

func (c *relayConn) LocalAddr() net.Addr  { return c.localAddr }
func (c *relayConn) RemoteAddr() net.Addr { return c.remoteAddr }

type pipeListener struct {
	addr   net.Addr
	ch     chan net.Conn
	closed chan struct{}
	once   sync.Once
}

func newPipeListener() *pipeListener {
	return &pipeListener{
		addr:   relayNetAddr{network: "blind-relay", address: "blind-relay:hub"},
		ch:     make(chan net.Conn, 8),
		closed: make(chan struct{}),
	}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.ch:
		return conn, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	l.once.Do(func() {
		close(l.closed)
	})
	return nil
}

func (l *pipeListener) Addr() net.Addr { return l.addr }

func (l *pipeListener) dial(ctx context.Context) (net.Conn, error) {
	clientSide, serverSide := net.Pipe()
	// Non-loopback synthetic RemoteAddr guarantees auth.IsLoopbackPeer(ctx) is
	// always false on the server side of the relay bridge.
	wrappedServer := &relayConn{
		Conn:       serverSide,
		localAddr:  l.addr,
		remoteAddr: relayNetAddr{network: "blind-relay", address: "blind-relay:remote"},
	}
	wrappedClient := &relayConn{
		Conn:       clientSide,
		localAddr:  relayNetAddr{network: "blind-relay", address: "blind-relay:remote"},
		remoteAddr: l.addr,
	}
	select {
	case l.ch <- wrappedServer:
		return wrappedClient, nil
	case <-l.closed:
		_ = clientSide.Close()
		_ = serverSide.Close()
		return nil, net.ErrClosed
	case <-ctx.Done():
		_ = clientSide.Close()
		_ = serverSide.Close()
		return nil, ctx.Err()
	}
}
