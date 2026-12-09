package controlcommands

import (
	"crypto/ed25519"
	"encoding/base64"
	"testing"
	"time"

	protocol "github.com/domainry/praxis-protocol/go/v8"
)

func TestSignerBindsTargetSequenceCommandsAndLifetime(t *testing.T) {
	seed := make([]byte, ed25519.SeedSize)
	for index := range seed {
		seed[index] = byte(index + 1)
	}
	privateKey := ed25519.NewKeyFromSeed(seed)
	signer := &Signer{keyID: "control-key-1", privateKey: privateKey}
	response := protocol.NodeHeartbeatResponse{
		AcknowledgedSequence: 7,
		AcknowledgedAt:       protocol.UnixMillis(time.Unix(1_700_000_000, 0).UnixMilli()),
		Commands:             []protocol.NodeCommand{},
	}
	now := time.Unix(1_700_000_000, 0).UTC()
	if err := signer.SignNodeResponse("node-a", &response, now); err != nil {
		t.Fatal(err)
	}
	payload, err := protocol.NodeHeartbeatResponseSigningPayload("node-a", response)
	if err != nil {
		t.Fatal(err)
	}
	signature, err := base64.RawURLEncoding.DecodeString(response.Authentication.Signature)
	if err != nil || !ed25519.Verify(privateKey.Public().(ed25519.PublicKey), payload, signature) {
		t.Fatal("Control command signature did not verify")
	}
	if response.Authentication.ExpiresAt-response.Authentication.IssuedAt != protocol.UnixMillis(commandLifetime.Milliseconds()) {
		t.Fatal("Control command lifetime changed")
	}

	response.AcknowledgedSequence++
	tampered, err := protocol.NodeHeartbeatResponseSigningPayload("node-a", response)
	if err != nil {
		t.Fatal(err)
	}
	if ed25519.Verify(privateKey.Public().(ed25519.PublicKey), tampered, signature) {
		t.Fatal("signature accepted a different heartbeat sequence")
	}
}
