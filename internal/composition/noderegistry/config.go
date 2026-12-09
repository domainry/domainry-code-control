package noderegistry

import (
	"encoding/base64"
	"errors"
	"os"
	"strings"

	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	"github.com/domainry/praxis-identity/securefile"
)

const maximumEnrollmentKeyFileBytes = 256

type Config struct {
	EnrollmentKeyFile string
}

func ConfigFromEnvironment() (Config, error) {
	config := Config{EnrollmentKeyFile: strings.TrimSpace(os.Getenv("PRAXIS_NODE_ENROLLMENT_KEY_FILE"))}
	if config.EnrollmentKeyFile == "" {
		return Config{}, errors.New("Node enrollment key file is required")
	}
	return config, nil
}

func Open(config Config) (*handlers.NodeEnrollmentVerifier, error) {
	content, err := securefile.Read(config.EnrollmentKeyFile, securefile.Policy{
		Label: "Node enrollment key", Maximum: maximumEnrollmentKeyFileBytes, Private: true,
	})
	if err != nil {
		return nil, err
	}
	defer clear(content)
	encoded := strings.TrimSpace(string(content))
	if encoded == "" || strings.ContainsAny(encoded, " \t\r\n") {
		return nil, errors.New("Node enrollment key is invalid")
	}
	key, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || base64.RawURLEncoding.EncodeToString(key) != encoded {
		clear(key)
		return nil, errors.New("Node enrollment key is invalid")
	}
	return handlers.NewNodeEnrollmentVerifier(key)
}
