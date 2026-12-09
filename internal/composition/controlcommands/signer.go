package controlcommands

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/domainry/praxis-identity/securefile"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

const (
	maximumSigningKeyFileBytes = 256
	commandLifetime            = 30 * time.Second
)

type Config struct {
	KeyID          string
	SigningKeyFile string
}

func ConfigFromEnvironment() (Config, error) {
	config := Config{
		KeyID:          strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_COMMAND_SIGNING_KEY_ID")),
		SigningKeyFile: strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_COMMAND_SIGNING_KEY_FILE")),
	}
	if !validKeyID(config.KeyID) || config.SigningKeyFile == "" {
		return Config{}, errors.New("Control command signing configuration is invalid")
	}
	return config, nil
}

type Signer struct {
	mutex      sync.RWMutex
	keyID      string
	privateKey ed25519.PrivateKey
}

func Open(config Config) (*Signer, error) {
	if !validKeyID(config.KeyID) || strings.TrimSpace(config.SigningKeyFile) == "" {
		return nil, errors.New("Control command signing configuration is invalid")
	}
	content, err := securefile.Read(config.SigningKeyFile, securefile.Policy{
		Label: "Control command signing key", Maximum: maximumSigningKeyFileBytes, Private: true,
	})
	if err != nil {
		return nil, errors.New("Control command signing key is invalid")
	}
	defer clear(content)
	encoded := strings.TrimSpace(string(content))
	if encoded == "" || strings.ContainsAny(encoded, " \t\r\n") {
		return nil, errors.New("Control command signing key is invalid")
	}
	seed, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(seed) != ed25519.SeedSize || base64.RawURLEncoding.EncodeToString(seed) != encoded {
		clear(seed)
		return nil, errors.New("Control command signing key is invalid")
	}
	privateKey := ed25519.NewKeyFromSeed(seed)
	clear(seed)
	return &Signer{keyID: config.KeyID, privateKey: privateKey}, nil
}

func (signer *Signer) SignNodeResponse(
	nodeID protocol.NodeID,
	response *protocol.NodeHeartbeatResponse,
	now time.Time,
) error {
	if signer == nil || response == nil || nodeID == "" || now.IsZero() || response.AcknowledgedSequence == 0 ||
		int64(response.AcknowledgedAt) != now.UTC().UnixMilli() {
		return errors.New("Control command response is invalid")
	}
	signer.mutex.RLock()
	defer signer.mutex.RUnlock()
	if len(signer.privateKey) != ed25519.PrivateKeySize || !validKeyID(signer.keyID) {
		return errors.New("Control command signer is unavailable")
	}
	issuedAt := now.UTC()
	response.Authentication = protocol.ControlCommandAuthentication{
		KeyID: signer.keyID, IssuedAt: protocol.UnixMillis(issuedAt.UnixMilli()),
		ExpiresAt: protocol.UnixMillis(issuedAt.Add(commandLifetime).UnixMilli()),
	}
	payload, err := protocol.NodeHeartbeatResponseSigningPayload(nodeID, *response)
	if err != nil {
		return errors.New("Control command response cannot be signed")
	}
	defer clear(payload)
	response.Authentication.Signature = base64.RawURLEncoding.EncodeToString(ed25519.Sign(signer.privateKey, payload))
	return nil
}

func (signer *Signer) Close() {
	if signer == nil {
		return
	}
	signer.mutex.Lock()
	clear(signer.privateKey)
	signer.privateKey = nil
	signer.mutex.Unlock()
}

func (*Signer) String() string   { return "[redacted]" }
func (*Signer) GoString() string { return "[redacted]" }

func validKeyID(value string) bool {
	return value != "" && len(value) <= 128 && value == strings.TrimSpace(value) && strings.IndexFunc(value, func(character rune) bool {
		return !(character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' || character == '-' || character == '_' || character == '.' || character == ':')
	}) == -1
}
