package blindrelay

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"testing"
	"time"
)

// TestCrossLanguageInteropVectors pins deterministic Go blind-relay vectors
// that are asserted byte-for-byte in the Flutter/Dart client test suite
// (`turing-client/turing_app/test/networking/blind_relay_crypto_test.dart`).
// Any drift in X25519, HKDF-SHA256, AES-256-GCM AAD, Ed25519 envelope
// transcripts, HTTP request signing, or TunnelEnvelope JSON fails either Go or
// Dart immediately.
func TestCrossLanguageInteropVectors(t *testing.T) {
	mustHex := func(s string) []byte {
		t.Helper()
		b, err := hex.DecodeString(s)
		if err != nil {
			t.Fatalf("hex decode %q: %v", s, err)
		}
		return b
	}

	// Peer identity (RFC 8032 TEST 1 Ed25519 seed + RFC 7748 Alice X25519 private key).
	peerEdSeed := mustHex("9d61b19deffd5a60ba844af492ec2cc44449c5697b326919703bac031cae7f60")
	peerEdPriv := ed25519.NewKeyFromSeed(peerEdSeed)
	peerEdPub := peerEdPriv.Public().(ed25519.PublicKey)
	peerBoxPriv, err := ecdh.X25519().NewPrivateKey(
		mustHex("77076d0a7318a57d3c16c17251b26645df4c2f87ebc0992ab177fba51db92c2a"),
	)
	if err != nil {
		t.Fatal(err)
	}
	peer := &Identity{
		ID:       "phone-interop-1",
		SignPriv: peerEdPriv,
		SignPub:  peerEdPub,
		BoxPriv:  peerBoxPriv,
		BoxPub:   peerBoxPriv.PublicKey(),
	}

	// Hub identity (RFC 8032 TEST 2 Ed25519 seed + RFC 7748 Bob X25519 private key).
	hubEdSeed := mustHex("4ccd089b28ff96da9db6c346ec114e0f5b8a319f35aba624da8cf6ed4fb8a6fb")
	hubEdPriv := ed25519.NewKeyFromSeed(hubEdSeed)
	hubEdPub := hubEdPriv.Public().(ed25519.PublicKey)
	hubBoxPriv, err := ecdh.X25519().NewPrivateKey(
		mustHex("5dab087e624a8a4b79e17f8b83800ee66f3bb1292618b6fd1c2f8b27ff88e0eb"),
	)
	if err != nil {
		t.Fatal(err)
	}
	hub := &Identity{
		ID:       "hub-interop-home",
		SignPriv: hubEdPriv,
		SignPub:  hubEdPub,
		BoxPriv:  hubBoxPriv,
		BoxPub:   hubBoxPriv.PublicKey(),
	}

	if got := PublicKeyFingerprint(peer.SignPub); got != "21fe31dfa154a261" {
		t.Fatalf("peer fingerprint = %s, want 21fe31dfa154a261", got)
	}
	if got := PublicKeyFingerprint(hub.SignPub); got != "39f713d0a644253f" {
		t.Fatalf("hub fingerprint = %s, want 39f713d0a644253f", got)
	}

	// Deterministic inner gRPC TunnelRequest plaintext.
	reqPlaintext, err := EncodeTunnelRequest(TunnelRequest{
		RequestID: "req_interop_001",
		Target:    TunnelTargetGRPC,
		Method:    "/turing.v1.HealthService/Check",
		Headers: map[string][]string{
			"Authorization": {"Bearer tdt_interop_token"},
		},
		Body: []byte{0x08, 0x01},
	}, DefaultMaxPayloadBytes)
	if err != nil {
		t.Fatalf("EncodeTunnelRequest: %v", err)
	}
	const wantReqPlaintext = `{"version":1,"kind":"request","request":{"request_id":"req_interop_001","target":"grpc","method":"/turing.v1.HealthService/Check","headers":{"Authorization":["Bearer tdt_interop_token"]},"body":"CAE="}}`
	if string(reqPlaintext) != wantReqPlaintext {
		t.Fatalf("reqPlaintext = %s, want %s", reqPlaintext, wantReqPlaintext)
	}

	// Deterministic ephemeral X25519 key, salt, nonce, envelope ID, and timestamps.
	ephemPriv, err := ecdh.X25519().NewPrivateKey(
		mustHex("a0a1a2a3a4a5a6a7a8a9aaabacadaeafb0b1b2b3b4b5b6b7b8b9babbbcbdbebf"),
	)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := ephemPriv.ECDH(hub.BoxPub)
	if err != nil {
		t.Fatal(err)
	}
	salt := mustHex("000102030405060708090a0b0c0d0e0f")
	nonce := mustHex("101112131415161718191a1b")
	now := time.Unix(1798729200, 0).UTC() // 2026-12-31T15:00:00Z
	env := Envelope{
		Version:         EnvelopeVersion,
		ID:              "env_00112233445566778899aabbccddeeff",
		SenderID:        peer.ID,
		RecipientID:     hub.ID,
		CreatedAtUnix:   now.Unix(),
		ExpiresAtUnix:   now.Add(60 * time.Second).Unix(),
		EphemeralX25519: ephemPriv.PublicKey().Bytes(),
		Salt:            salt,
		Nonce:           nonce,
	}
	aeadKey, err := deriveAEADKey(shared, salt, env.SenderID, env.RecipientID, env.ID)
	if err != nil {
		t.Fatal(err)
	}
	block, err := aes.NewCipher(aeadKey)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	env.Ciphertext = gcm.Seal(nil, nonce, reqPlaintext, envelopeAAD(env))
	env.Signature = ed25519.Sign(peer.SignPriv, envelopeSignatureTranscript(env))

	const (
		wantEphemPubHex = "605a725d2a4adfeeb1a29e17edd621c1b7593ee8cdbc44ac6c4ab6e2f805d23c"
		wantSharedHex   = "0df9c8c145a7099552c0ce4ed17c2c01cc2e34d3bf794ec0dc8ebc61e5941652"
		wantAEADKeyHex  = "24758d10ca88571223ecd99218cf3b4e46399ff666a3259e9e2c5d8122c83a75"
		wantCipherB64   = "gmEpsKvnxBeWvq1gffPgGUVnu/vIYMQgodVgsJbW0o+FJFm7QRhu3HT22v/n1+BdvCYulyUdl5dbNUjDGPHDWnUmZSvbGefwJZGOylqY0EpA188fhEB7k0fdeLmq2knufN85sG6FFUfXNzBbi3UxOLaEcOjx2/o8MuNl+mcruL+ZXU5ghCx0msFEhp+DKG0gHJPg9oUrJbdsMpC5rGjLYaKDBXCYqkF1TRkZB7Qdhee3TFBIrnxXe5aiX3qr72/F89s5qimzx1PmuAYqswiDUpCSSbuGbNdvdg0="
		wantSigB64      = "EmzXXOTsSVZhqJCdE34KHEvgg+NBI0b+pOWQgjeSU+O8AlTMBqX5JR1VONJ+HZeoUq9P/IR9oOJheVdNBwGGAw=="
		wantHTTPSigB64  = "D00NvDWxbGNoZ402bDX/KOCwpPCf2LV+XXk43UUddDZjCHb/zTyUfPDaimL4j1O8pwV0rd1xlKEZnZe9xdFDCw=="
	)

	if got := hex.EncodeToString(env.EphemeralX25519); got != wantEphemPubHex {
		t.Fatalf("ephemeral pub = %s, want %s", got, wantEphemPubHex)
	}
	if got := hex.EncodeToString(shared); got != wantSharedHex {
		t.Fatalf("shared secret = %s, want %s", got, wantSharedHex)
	}
	if got := hex.EncodeToString(aeadKey); got != wantAEADKeyHex {
		t.Fatalf("aead key = %s, want %s", got, wantAEADKeyHex)
	}
	if got := base64.StdEncoding.EncodeToString(env.Ciphertext); got != wantCipherB64 {
		t.Fatalf("ciphertext = %s, want %s", got, wantCipherB64)
	}
	if got := base64.StdEncoding.EncodeToString(env.Signature); got != wantSigB64 {
		t.Fatalf("signature = %s, want %s", got, wantSigB64)
	}

	// 1. Verify OpenEnvelope & VerifyEnvelopeSignature accept the deterministic vector.
	if err := VerifyEnvelopeSignature(env, peer.SignPub); err != nil {
		t.Fatalf("VerifyEnvelopeSignature: %v", err)
	}
	opened, err := OpenEnvelope(hub, peer.Public(), env, now.Add(10*time.Second))
	if err != nil {
		t.Fatalf("OpenEnvelope: %v", err)
	}
	if !bytes.Equal(opened, reqPlaintext) {
		t.Fatalf("opened plaintext mismatch")
	}
	decodedTunnel, err := DecodeTunnelEnvelope(opened, DefaultMaxPayloadBytes)
	if err != nil || decodedTunnel.Request == nil || decodedTunnel.Request.Method != "/turing.v1.HealthService/Check" {
		t.Fatalf("DecodeTunnelEnvelope: %+v, err=%v", decodedTunnel, err)
	}

	// 2. Deterministic HTTP auth signature vector.
	wireBody, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	const httpNonce = "fedcba9876543210fedcba9876543210"
	const httpTS = "1798729200"
	httpSig := ed25519.Sign(
		peer.SignPriv,
		httpAuthTranscript(http.MethodPost, "/v1/envelopes", peer.ID, httpTS, httpNonce, wireBody),
	)
	if got := base64.StdEncoding.EncodeToString(httpSig); got != wantHTTPSigB64 {
		t.Fatalf("http signature = %s, want %s", got, wantHTTPSigB64)
	}
	req, err := http.NewRequest(http.MethodPost, "https://relay.example/v1/envelopes", bytes.NewReader(wireBody))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(HeaderActor, peer.ID)
	req.Header.Set(HeaderTimestamp, httpTS)
	req.Header.Set(HeaderNonce, httpNonce)
	req.Header.Set(HeaderSignature, base64.StdEncoding.EncodeToString(httpSig))
	cache := NewRequestNonceCache(60*time.Second, 64)
	actor, isHub, err := cache.verifyAndConsume(req, wireBody, now, func(actorID string) (ed25519.PublicKey, bool, error, bool) {
		if actorID == peer.ID {
			return peer.SignPub, false, nil, true
		}
		return nil, false, nil, false
	})
	if err != nil || actor != peer.ID || isHub {
		t.Fatalf("verifyAndConsume = (%q, %v, %v)", actor, isHub, err)
	}

	// 3. Verify IdentityFile JSON export/import round-trip matches Dart's schema.
	pubDoc, err := hub.ExportJSON(false)
	if err != nil {
		t.Fatal(err)
	}
	pubRaw, err := json.Marshal(pubDoc)
	if err != nil {
		t.Fatal(err)
	}
	parsedPub, err := ParsePublicIdentityJSON(pubRaw)
	if err != nil || parsedPub.ID != hub.ID || !parsedPub.SignPub.Equal(hub.SignPub) {
		t.Fatalf("ParsePublicIdentityJSON = (%+v, %v)", parsedPub, err)
	}

	// 4. Reverse direction: hub -> peer deterministic TunnelResponse vector.
	respPlaintext, err := EncodeTunnelResponse(TunnelResponse{
		RequestID: "req_interop_001",
		Target:    TunnelTargetGRPC,
		GRPCCode:  0,
		Body:      []byte{0x08, 0x01, 0x12, 0x02, 'o', 'k'},
	}, DefaultMaxPayloadBytes)
	if err != nil {
		t.Fatalf("EncodeTunnelResponse: %v", err)
	}
	const wantRespPlaintext = `{"version":1,"kind":"response","response":{"request_id":"req_interop_001","target":"grpc","body":"CAESAm9r"}}`
	if string(respPlaintext) != wantRespPlaintext {
		t.Fatalf("respPlaintext = %s, want %s", respPlaintext, wantRespPlaintext)
	}
	respEphemPriv, err := ecdh.X25519().NewPrivateKey(
		mustHex("b0b1b2b3b4b5b6b7b8b9babbbcbdbebfc0c1c2c3c4c5c6c7c8c9cacbcccdcecf"),
	)
	if err != nil {
		t.Fatal(err)
	}
	respShared, err := respEphemPriv.ECDH(peer.BoxPub)
	if err != nil {
		t.Fatal(err)
	}
	respSalt := mustHex("f0e1d2c3b4a5968778695a4b3c2d1e0f")
	respNonce := mustHex("2122232425262728292a2b2c")
	respEnv := Envelope{
		Version:         EnvelopeVersion,
		ID:              "env_ffeeddccbbaa99887766554433221100",
		SenderID:        hub.ID,
		RecipientID:     peer.ID,
		CreatedAtUnix:   now.Unix() + 1,
		ExpiresAtUnix:   now.Unix() + 61,
		EphemeralX25519: respEphemPriv.PublicKey().Bytes(),
		Salt:            respSalt,
		Nonce:           respNonce,
	}
	respKey, err := deriveAEADKey(respShared, respSalt, respEnv.SenderID, respEnv.RecipientID, respEnv.ID)
	if err != nil {
		t.Fatal(err)
	}
	respBlock, err := aes.NewCipher(respKey)
	if err != nil {
		t.Fatal(err)
	}
	respGCM, err := cipher.NewGCM(respBlock)
	if err != nil {
		t.Fatal(err)
	}
	respEnv.Ciphertext = respGCM.Seal(nil, respNonce, respPlaintext, envelopeAAD(respEnv))
	respEnv.Signature = ed25519.Sign(hub.SignPriv, envelopeSignatureTranscript(respEnv))
	openedResp, err := OpenEnvelope(peer, hub.Public(), respEnv, now.Add(5*time.Second))
	if err != nil || !bytes.Equal(openedResp, respPlaintext) {
		t.Fatalf("hub->peer OpenEnvelope = (%q, %v)", openedResp, err)
	}
	respWire, err := json.Marshal(respEnv)
	if err != nil {
		t.Fatal(err)
	}
	const wantRespWireJSON = `{"version":1,"id":"env_ffeeddccbbaa99887766554433221100","sender_id":"hub-interop-home","recipient_id":"phone-interop-1","created_at_unix":1798729201,"expires_at_unix":1798729261,"ephemeral_x25519_pub":"Pz5fbYaSbJwSjPhFgVdPloQNmO5atTsew7duK7JblF4=","salt":"8OHSw7Sllod4aVpLPC0eDw==","nonce":"ISIjJCUmJygpKiss","ciphertext":"B2YW73kwQnAmhm7OfiEJ23G0gP4BXP+fznGcyTqUuxLBOS7csSSwzA8BITWx5PNfmSzGetbWGGvchEL3YV9uUTABL0JvC9T/5AbgC28oox0bQcEn9q8esCYOdlOcvSMQZCyZZP3HIvscK3O+Zfm4Py/3/HHRQYHa0g8yeLA=","signature":"DbG/JMTnUKDmV7+xFM8p0hN2shBK187gLmu883bpQjUUqH4Qim3Qt2NjNMlEhKWaa/O5PkQ5etMtf4vW2nhnAw=="}`
	if string(respWire) != wantRespWireJSON {
		t.Fatalf("respWire = %s, want %s", respWire, wantRespWireJSON)
	}
}
