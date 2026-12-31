package slack

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"crypto/tls"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	backendegress "github.com/mcasillas17/TuringAgent/turing-backend/internal/egress"
)

const (
	wsGUID             = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	maxWSEnvelopeBytes = 256 * 1024
	wsHandshakeTimeout = 15 * time.Second
	wsWriteTimeout     = 10 * time.Second
	opContinuation     = 0x0
	opText             = 0x1
	opBinary           = 0x2
	opClose            = 0x8
	opPing             = 0x9
	opPong             = 0xA
)

// WSConn is the minimal framed WebSocket contract used by Slack Socket Mode.
type WSConn interface {
	ReadMessage(ctx context.Context) ([]byte, error)
	WriteText(ctx context.Context, payload []byte) error
	Close() error
}

// WSDialFunc dials an outbound WebSocket URL. Production dials wss:// through
// an SSRF-checked public address resolver with TLS >= 1.2 verification.
type WSDialFunc func(ctx context.Context, rawURL string) (WSConn, error)

type wsClient struct {
	conn    net.Conn
	reader  *bufio.Reader
	writeMu sync.Mutex
	closed  chan struct{}
	once    sync.Once
}

// NewSafeWSDialer returns a production RFC 6455 WebSocket dialer restricted to
// wss:// on public IP addresses with TLS 1.2+ certificate verification.
func NewSafeWSDialer(lookupIP backendegress.LookupIP) WSDialFunc {
	if lookupIP == nil {
		lookupIP = net.DefaultResolver.LookupIPAddr
	}
	return func(ctx context.Context, rawURL string) (WSConn, error) {
		return dialRFC6455(ctx, rawURL, false, func(dCtx context.Context, network, addr string) (net.Conn, error) {
			resolved, err := backendegress.ResolvePublicAddress(dCtx, addr, lookupIP)
			if err != nil {
				return nil, err
			}
			dialer := &net.Dialer{Timeout: wsHandshakeTimeout, KeepAlive: 30 * time.Second}
			return dialer.DialContext(dCtx, network, resolved)
		}, nil)
	}
}

func dialRFC6455(
	ctx context.Context,
	rawURL string,
	allowPlainWS bool,
	dialTCP func(context.Context, string, string) (net.Conn, error),
	tlsConfig *tls.Config,
) (WSConn, error) {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || !parsed.IsAbs() || parsed.Host == "" {
		return nil, errors.New("invalid websocket URL")
	}
	switch parsed.Scheme {
	case "wss":
	case "ws":
		if !allowPlainWS {
			return nil, errors.New("slack socket mode requires wss://")
		}
	default:
		return nil, fmt.Errorf("unsupported websocket scheme %q", parsed.Scheme)
	}

	host := parsed.Hostname()
	port := parsed.Port()
	if port == "" {
		if parsed.Scheme == "wss" {
			port = "443"
		} else {
			port = "80"
		}
	}
	hsCtx, hsCancel := context.WithTimeout(ctx, wsHandshakeTimeout)
	defer hsCancel()

	addr := net.JoinHostPort(host, port)
	if dialTCP == nil {
		dialer := &net.Dialer{Timeout: wsHandshakeTimeout, KeepAlive: 30 * time.Second}
		dialTCP = dialer.DialContext
	}
	rawConn, err := dialTCP(hsCtx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	if deadline, ok := hsCtx.Deadline(); ok {
		_ = rawConn.SetDeadline(deadline)
	}
	conn := rawConn
	if parsed.Scheme == "wss" {
		cfg := &tls.Config{
			MinVersion: tls.VersionTLS12,
			ServerName: host,
		}
		if tlsConfig != nil {
			cfg = tlsConfig.Clone()
			if cfg.ServerName == "" {
				cfg.ServerName = host
			}
			if cfg.MinVersion < tls.VersionTLS12 {
				cfg.MinVersion = tls.VersionTLS12
			}
		}
		tlsConn := tls.Client(rawConn, cfg)
		if err := tlsConn.HandshakeContext(hsCtx); err != nil {
			_ = rawConn.Close()
			return nil, err
		}
		conn = tlsConn
	}

	keyBytes := make([]byte, 16)
	if _, err := rand.Read(keyBytes); err != nil {
		_ = conn.Close()
		return nil, err
	}
	key := base64.StdEncoding.EncodeToString(keyBytes)

	reqURI := parsed.RequestURI()
	if reqURI == "" {
		reqURI = "/"
	}
	if deadline, ok := hsCtx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	}
	var req strings.Builder
	req.WriteString("GET " + reqURI + " HTTP/1.1\r\n")
	req.WriteString("Host: " + parsed.Host + "\r\n")
	req.WriteString("Upgrade: websocket\r\n")
	req.WriteString("Connection: Upgrade\r\n")
	req.WriteString("Sec-WebSocket-Key: " + key + "\r\n")
	req.WriteString("Sec-WebSocket-Version: 13\r\n\r\n")
	if _, err := io.WriteString(conn, req.String()); err != nil {
		_ = conn.Close()
		return nil, err
	}

	br := bufio.NewReaderSize(conn, 16*1024)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("websocket handshake failed: %w", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = conn.Close()
		return nil, fmt.Errorf("websocket handshake rejected with HTTP %d", resp.StatusCode)
	}
	wantAccept := computeWSAccept(key)
	if strings.TrimSpace(resp.Header.Get("Sec-WebSocket-Accept")) != wantAccept {
		_ = conn.Close()
		return nil, errors.New("websocket handshake returned invalid Sec-WebSocket-Accept")
	}
	_ = conn.SetDeadline(time.Time{})

	return &wsClient{
		conn:   conn,
		reader: br,
		closed: make(chan struct{}),
	}, nil
}

func computeWSAccept(key string) string {
	// RFC 6455 §1.3 mandates SHA-1 for Sec-WebSocket-Accept.
	sum := sha1.Sum([]byte(key + wsGUID))
	return base64.StdEncoding.EncodeToString(sum[:])
}

func (c *wsClient) Close() error {
	var err error
	c.once.Do(func() {
		close(c.closed)
		_ = c.writeFrame(opClose, nil)
		err = c.conn.Close()
	})
	return err
}

func (c *wsClient) WriteText(ctx context.Context, payload []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return c.writeFrame(opText, payload)
}

func (c *wsClient) writeFrame(opcode byte, payload []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	_ = c.conn.SetWriteDeadline(time.Now().Add(wsWriteTimeout))
	defer func() { _ = c.conn.SetWriteDeadline(time.Time{}) }()

	var maskKey [4]byte
	if _, err := rand.Read(maskKey[:]); err != nil {
		return err
	}
	header := make([]byte, 0, 14)
	header = append(header, 0x80|opcode)
	n := len(payload)
	switch {
	case n <= 125:
		header = append(header, 0x80|byte(n))
	case n <= 65535:
		header = append(header, 0x80|126, byte(n>>8), byte(n))
	default:
		header = append(header, 0x80|127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n))
		header = append(header, ext[:]...)
	}
	header = append(header, maskKey[:]...)
	masked := make([]byte, n)
	for i := range n {
		masked[i] = payload[i] ^ maskKey[i%4]
	}
	if _, err := c.conn.Write(header); err != nil {
		return err
	}
	if n > 0 {
		if _, err := c.conn.Write(masked); err != nil {
			return err
		}
	}
	return nil
}

func (c *wsClient) ReadMessage(ctx context.Context) ([]byte, error) {
	// Stop blocking read if ctx cancels.
	stopWatch := make(chan struct{})
	defer close(stopWatch)
	go func() {
		select {
		case <-ctx.Done():
			_ = c.conn.SetReadDeadline(time.Now())
		case <-c.closed:
		case <-stopWatch:
		}
	}()

	var assembled []byte
	inFragment := false
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		fin, opcode, payload, err := c.readFrame()
		if err != nil {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			return nil, err
		}
		switch opcode {
		case opPing:
			_ = c.writeFrame(opPong, payload)
			continue
		case opPong:
			continue
		case opClose:
			_ = c.Close()
			return nil, io.EOF
		case opText, opBinary:
			if inFragment {
				return nil, errors.New("unexpected data frame during fragmented message")
			}
			assembled = append(assembled[:0], payload...)
			if fin {
				return assembled, nil
			}
			inFragment = true
		case opContinuation:
			if !inFragment {
				return nil, errors.New("unexpected continuation frame")
			}
			if len(assembled)+len(payload) > maxWSEnvelopeBytes {
				return nil, errors.New("websocket message exceeds size limit")
			}
			assembled = append(assembled, payload...)
			if fin {
				return assembled, nil
			}
		default:
			return nil, fmt.Errorf("unsupported websocket opcode %d", opcode)
		}
	}
}

func (c *wsClient) readFrame() (bool, byte, []byte, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(c.reader, hdr[:]); err != nil {
		return false, 0, nil, err
	}
	fin := (hdr[0] & 0x80) != 0
	opcode := hdr[0] & 0x0F
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7F)
	switch length {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(c.reader, ext[:]); err != nil {
			return false, 0, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(c.reader, ext[:]); err != nil {
			return false, 0, nil, err
		}
		length = binary.BigEndian.Uint64(ext[:])
	}
	if length > maxWSEnvelopeBytes {
		return false, 0, nil, errors.New("websocket frame exceeds size limit")
	}
	var maskKey [4]byte
	if masked {
		if _, err := io.ReadFull(c.reader, maskKey[:]); err != nil {
			return false, 0, nil, err
		}
	}
	payload := make([]byte, int(length))
	if length > 0 {
		if _, err := io.ReadFull(c.reader, payload); err != nil {
			return false, 0, nil, err
		}
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return fin, opcode, payload, nil
}
