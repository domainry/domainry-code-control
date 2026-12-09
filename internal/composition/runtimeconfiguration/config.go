package runtimeconfiguration

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"strings"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

const maximumConfigurationBytes = 64 << 10

type CodingAgentPolicy struct {
	Provider string                     `json:"provider"`
	Modes    []protocol.CodingAgentMode `json:"modes"`
}

type fileConfiguration struct {
	Driver                  domain.DriverKind         `json:"driver"`
	RuntimeImage            protocol.OCIImage         `json:"runtimeImage"`
	RuntimeProfiles         []protocol.RuntimeProfile `json:"runtimeProfiles"`
	CodingAgents            []CodingAgentPolicy       `json:"codingAgents"`
	SecurityProfileRevision string                    `json:"securityProfileRevision"`
	NetworkPolicyRevision   string                    `json:"networkPolicyRevision"`
	GitBrokerOrigin         string                    `json:"gitBrokerOrigin"`
}

type Config struct {
	Driver                  domain.DriverKind
	RuntimeImage            protocol.OCIImage
	RuntimeProfiles         []protocol.RuntimeProfile
	CodingAgents            []CodingAgentPolicy
	SecurityProfileRevision string
	NetworkPolicyRevision   string
	GitBrokerOrigin         string
	development             bool
	profiles                map[string]protocol.RuntimeProfile
	agents                  map[string]map[protocol.CodingAgentMode]struct{}
}

func FromEnvironment(development bool) (Config, error) {
	file := strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_RUNTIME_CONFIG_FILE"))
	if file == "" {
		return Config{}, errors.New("Control Runtime configuration file is required")
	}
	info, err := os.Lstat(file)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > maximumConfigurationBytes {
		return Config{}, errors.New("Control Runtime configuration file is invalid")
	}
	content, err := os.ReadFile(file)
	if err != nil {
		return Config{}, errors.New("Control Runtime configuration file is unavailable")
	}
	defer clear(content)
	var input fileConfiguration
	decoder := json.NewDecoder(strings.NewReader(string(content)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		return Config{}, errors.New("Control Runtime configuration is invalid")
	}
	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return Config{}, errors.New("Control Runtime configuration is invalid")
	}
	config := Config{
		Driver: input.Driver, RuntimeImage: input.RuntimeImage, RuntimeProfiles: input.RuntimeProfiles, CodingAgents: input.CodingAgents,
		SecurityProfileRevision: input.SecurityProfileRevision, NetworkPolicyRevision: input.NetworkPolicyRevision,
		GitBrokerOrigin: strings.TrimSpace(input.GitBrokerOrigin), development: development,
	}
	if err := config.initialize(); err != nil {
		return Config{}, err
	}
	return config, nil
}

func (config *Config) initialize() error {
	if config == nil || config.Driver.Validate() != nil || config.Driver == domain.DriverLocalDocker && !config.development ||
		(domain.Image{Reference: config.RuntimeImage.Reference, Digest: config.RuntimeImage.Digest}).Validate() != nil ||
		!validIdentifier(config.SecurityProfileRevision) || !validIdentifier(config.NetworkPolicyRevision) || !validBrokerOrigin(config.GitBrokerOrigin, config.development) ||
		len(config.RuntimeProfiles) == 0 || len(config.RuntimeProfiles) > 32 || len(config.CodingAgents) == 0 || len(config.CodingAgents) > 16 {
		return errors.New("Control Runtime configuration is invalid")
	}
	config.profiles = make(map[string]protocol.RuntimeProfile, len(config.RuntimeProfiles))
	for _, profile := range config.RuntimeProfiles {
		if !validIdentifier(profile.ExecutionProfile) || profile.Resources.CPUMillis == 0 || profile.Resources.CPUMillis%1000 != 0 ||
			profile.Resources.CPUMillis/1000 > domain.MaxCPUCount || profile.Resources.MemoryBytes == 0 || profile.Resources.MemoryBytes > uint64(domain.MaxMemoryBytes) ||
			profile.Resources.VolumeBytes == 0 || profile.Resources.VolumeBytes > uint64(domain.MaxVolumeBytes) || profile.Resources.PIDsLimit == 0 ||
			profile.Resources.PIDsLimit > domain.MaxPIDLimit || profile.IdleTimeoutSeconds == nil || *profile.IdleTimeoutSeconds == 0 ||
			time.Duration(*profile.IdleTimeoutSeconds)*time.Second > domain.MaxIdleTimeout {
			return errors.New("Control Runtime profile is invalid")
		}
		if _, duplicate := config.profiles[profile.ExecutionProfile]; duplicate {
			return errors.New("Control Runtime profile is duplicated")
		}
		config.profiles[profile.ExecutionProfile] = profile
	}
	config.agents = make(map[string]map[protocol.CodingAgentMode]struct{}, len(config.CodingAgents))
	for _, agent := range config.CodingAgents {
		if !validIdentifier(agent.Provider) || len(agent.Modes) == 0 || len(agent.Modes) > 3 {
			return errors.New("Control Coding Agent policy is invalid")
		}
		if _, duplicate := config.agents[agent.Provider]; duplicate {
			return errors.New("Control Coding Agent policy is duplicated")
		}
		modes := make(map[protocol.CodingAgentMode]struct{}, len(agent.Modes))
		for _, mode := range agent.Modes {
			if domain.CodingAgentMode(mode).Validate() != nil {
				return errors.New("Control Coding Agent mode is invalid")
			}
			modes[mode] = struct{}{}
		}
		if len(modes) != len(agent.Modes) {
			return errors.New("Control Coding Agent mode is duplicated")
		}
		config.agents[agent.Provider] = modes
	}
	return nil
}

func (config Config) Profile(name string) (protocol.RuntimeProfile, bool) {
	profile, found := config.profiles[name]
	return profile, found
}

func (config Config) AllowsAgent(provider string, mode protocol.CodingAgentMode) bool {
	modes, found := config.agents[provider]
	if !found {
		return false
	}
	_, allowed := modes[mode]
	return allowed
}

func (config Config) RuntimeDriver() domain.DriverKind {
	return config.Driver
}

func (config Config) GitRepositoryBrokerOrigin() string {
	return config.GitBrokerOrigin
}

func (config Config) ControlConfiguration() protocol.ControlConfiguration {
	profiles := append([]protocol.RuntimeProfile(nil), config.RuntimeProfiles...)
	return protocol.ControlConfiguration{ProtocolVersion: protocol.CurrentProtocolVersion(), RuntimeImage: config.RuntimeImage, RuntimeProfiles: profiles}
}

func (config Config) RuntimeSpec(tenantID string, runtimeID domain.RuntimeID, ownerKey domain.OwnerKey, nodeID domain.NodeID, executionProfile string) (domain.RuntimeSpec, error) {
	profile, found := config.Profile(executionProfile)
	if !found || profile.IdleTimeoutSeconds == nil {
		return domain.RuntimeSpec{}, domain.ErrInvalid
	}
	value := domain.RuntimeSpec{
		TenantID: tenantID, RuntimeID: runtimeID, OwnerKey: ownerKey, Driver: config.Driver, NodeID: nodeID,
		Image: domain.Image{Reference: config.RuntimeImage.Reference, Digest: config.RuntimeImage.Digest},
		Resources: domain.ResourceProfile{
			CPUCount: uint16(profile.Resources.CPUMillis / 1000), MemoryBytes: int64(profile.Resources.MemoryBytes),
			VolumeBytes: int64(profile.Resources.VolumeBytes), PIDLimit: profile.Resources.PIDsLimit,
			IdleTimeout: time.Duration(*profile.IdleTimeoutSeconds) * time.Second, ReadOnlyRootFS: true,
		},
		SecurityProfileRevision: config.SecurityProfileRevision, NetworkPolicyRevision: config.NetworkPolicyRevision, FencingRevision: 1,
	}
	if value.Validate() != nil {
		return domain.RuntimeSpec{}, fmt.Errorf("Control Runtime profile %q cannot produce a valid Runtime", executionProfile)
	}
	return value, nil
}

func validIdentifier(value string) bool {
	return domain.Owner{TenantID: value, UserID: "validation", ExecutionProfile: "validation"}.Validate() == nil
}

func validBrokerOrigin(raw string, development bool) bool {
	parsed, err := url.Parse(raw)
	if err != nil || raw == "" || parsed.Host == "" || parsed.User != nil || parsed.Path != "" || parsed.RawPath != "" ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" {
		return false
	}
	if parsed.Scheme == "https" {
		return true
	}
	return development && parsed.Scheme == "http"
}
