package localdockerdriver

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
)

const maximumDestinations = 128

type Config struct {
	DataDirectory                 string
	EgressBrokerImage             string
	EgressDestinations            []string
	VolumeDriver                  string
	VolumeQuotaOptionTemplate     string
	VolumeOptions                 []string
	AdmissionTrustBundleFile      string
	DevelopmentIdentityContainer  string
	DevelopmentGatewayContainer   string
	DevelopmentGitBrokerContainer string
	SecurityProfileRevision       string
	NetworkPolicyRevision         string
}

func ConfigFromEnvironment(securityProfileRevision, networkPolicyRevision string) (Config, error) {
	var volumeOptions []string
	if raw := strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_LOCAL_DOCKER_VOLUME_OPTIONS")); raw != "" {
		if err := json.Unmarshal([]byte(raw), &volumeOptions); err != nil {
			return Config{}, errors.New("Local Docker volume options are invalid")
		}
	}
	config := Config{
		DataDirectory:                 strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_LOCAL_DOCKER_DATA_DIR")),
		EgressBrokerImage:             strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_LOCAL_DOCKER_EGRESS_BROKER_IMAGE")),
		EgressDestinations:            splitDestinations(os.Getenv("PRAXIS_CONTROL_LOCAL_DOCKER_EGRESS_DESTINATIONS")),
		VolumeDriver:                  strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_LOCAL_DOCKER_VOLUME_DRIVER")),
		VolumeQuotaOptionTemplate:     strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_LOCAL_DOCKER_VOLUME_QUOTA_OPTION")),
		VolumeOptions:                 volumeOptions,
		AdmissionTrustBundleFile:      strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_LOCAL_DOCKER_ADMISSION_TRUST_BUNDLE_FILE")),
		DevelopmentIdentityContainer:  strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_LOCAL_DOCKER_DEVELOPMENT_IDENTITY_CONTAINER")),
		DevelopmentGatewayContainer:   strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_LOCAL_DOCKER_DEVELOPMENT_GATEWAY_CONTAINER")),
		DevelopmentGitBrokerContainer: strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_LOCAL_DOCKER_DEVELOPMENT_GIT_BROKER_CONTAINER")),
		SecurityProfileRevision:       securityProfileRevision,
		NetworkPolicyRevision:         networkPolicyRevision,
	}
	if err := config.Validate(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (config Config) Validate() error {
	if !filepath.IsAbs(config.DataDirectory) || strings.ContainsAny(config.DataDirectory, "\r\n\x00") ||
		!pinnedImage(config.EgressBrokerImage) || !validDestinations(config.EgressDestinations) ||
		config.VolumeDriver == "" || !safeValue(config.VolumeDriver) ||
		strings.Count(config.VolumeQuotaOptionTemplate, "{bytes}") != 1 || !keyValue(config.VolumeQuotaOptionTemplate) ||
		len(config.VolumeOptions) > 32 || !safeRevision(config.SecurityProfileRevision) || !safeRevision(config.NetworkPolicyRevision) {
		return errors.New("Local Docker Runtime Driver configuration is invalid")
	}
	for _, option := range config.VolumeOptions {
		if !keyValue(option) || strings.Contains(option, "{bytes}") {
			return errors.New("Local Docker Runtime Driver configuration is invalid")
		}
	}
	if config.AdmissionTrustBundleFile != "" && (!filepath.IsAbs(config.AdmissionTrustBundleFile) || strings.ContainsAny(config.AdmissionTrustBundleFile, "\r\n\x00")) {
		return errors.New("Local Docker Runtime Driver configuration is invalid")
	}
	for _, container := range []string{config.DevelopmentIdentityContainer, config.DevelopmentGatewayContainer, config.DevelopmentGitBrokerContainer} {
		if container != "" && !containerName(container) {
			return errors.New("Local Docker Runtime Driver configuration is invalid")
		}
	}
	return nil
}

func splitDestinations(raw string) []string {
	parts := strings.Split(raw, ",")
	values := make([]string, 0, len(parts))
	for _, part := range parts {
		if value := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(part), ".")); value != "" {
			values = append(values, value)
		}
	}
	return values
}

func validDestinations(values []string) bool {
	if len(values) == 0 || len(values) > maximumDestinations {
		return false
	}
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if net.ParseIP(value) != nil || !hostname(value) {
			return false
		}
		if _, found := seen[value]; found {
			return false
		}
		seen[value] = struct{}{}
	}
	return true
}

func pinnedImage(value string) bool {
	reference, digest, found := strings.Cut(value, "@sha256:")
	if !found || reference == "" || strings.ContainsAny(reference, "\r\n\x00@") || len(digest) != 64 {
		return false
	}
	for _, character := range digest {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}

func keyValue(value string) bool {
	key, content, found := strings.Cut(value, "=")
	return found && safeValue(key) && content != "" && !strings.ContainsAny(content, "\r\n\x00")
}

func safeValue(value string) bool {
	return value != "" && len(value) <= 256 && !strings.ContainsAny(value, "\r\n\x00")
}

func safeRevision(value string) bool {
	return value != "" && len(value) <= 191 && !strings.ContainsAny(value, "\r\n\x00")
}

func containerName(value string) bool {
	if value == "" || len(value) > 128 || value[0] == '-' || value[len(value)-1] == '-' {
		return false
	}
	for _, character := range value {
		if (character >= 'a' && character <= 'z') || (character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') || strings.ContainsRune("._-", character) {
			continue
		}
		return false
	}
	return true
}

func hostname(value string) bool {
	if value == "" || len(value) > 253 || strings.Contains(value, "..") {
		return false
	}
	for _, label := range strings.Split(value, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, character := range label {
			if (character < 'a' || character > 'z') && (character < '0' || character > '9') && character != '-' {
				return false
			}
		}
	}
	return true
}
