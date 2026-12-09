package serviceprincipal

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/domainry/praxis-identity/serviceidentity"
)

type Config struct {
	Issuer          string
	TrustBundleFile string
}

func ConfigFromEnvironment() (Config, error) {
	config := Config{
		Issuer:          strings.TrimSpace(os.Getenv("PRAXIS_IDENTITY_RUNTIME_ISSUER")),
		TrustBundleFile: strings.TrimSpace(os.Getenv("PRAXIS_IDENTITY_TRUST_BUNDLE_FILE")),
	}
	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (config Config) Validate() error {
	if strings.TrimSpace(config.Issuer) == "" || strings.TrimSpace(config.TrustBundleFile) == "" ||
		!filepath.IsAbs(strings.TrimSpace(config.TrustBundleFile)) {
		return errors.New("Control service principal issuer and absolute trust bundle file are required")
	}
	return nil
}

func Open(config Config) (*serviceidentity.Verifier, error) {
	if err := config.Validate(); err != nil {
		return nil, err
	}
	return serviceidentity.LoadVerifier(strings.TrimSpace(config.Issuer), strings.TrimSpace(config.TrustBundleFile))
}
