package localdockerdriver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

const (
	labelManaged      = "io.praxis.local-runtime"
	labelOwnerScope   = "io.praxis.owner-scope"
	labelRuntimeScope = "io.praxis.runtime-scope"
	labelSpecDigest   = "io.praxis.spec-digest"
	labelImageDigest  = "io.praxis.image-digest"
	labelSecurity     = "io.praxis.security-revision"
	labelNetwork      = "io.praxis.network-revision"
	labelFencing      = "io.praxis.fencing-revision"
	labelVolumeBytes  = "io.praxis.volume-bytes"
	labelEgressBroker = "io.praxis.local-egress"
	runtimePort       = "3000/tcp"
)

type dockerInspection struct {
	ID     string `json:"Id"`
	Name   string `json:"Name"`
	Config struct {
		User       string            `json:"User"`
		Image      string            `json:"Image"`
		WorkingDir string            `json:"WorkingDir"`
		Env        []string          `json:"Env"`
		Cmd        []string          `json:"Cmd"`
		Labels     map[string]string `json:"Labels"`
	} `json:"Config"`
	HostConfig struct {
		Privileged     bool              `json:"Privileged"`
		ReadonlyRootfs bool              `json:"ReadonlyRootfs"`
		AutoRemove     bool              `json:"AutoRemove"`
		Init           *bool             `json:"Init"`
		PidMode        string            `json:"PidMode"`
		IpcMode        string            `json:"IpcMode"`
		UTSMode        string            `json:"UTSMode"`
		CgroupnsMode   string            `json:"CgroupnsMode"`
		NetworkMode    string            `json:"NetworkMode"`
		CapAdd         []string          `json:"CapAdd"`
		CapDrop        []string          `json:"CapDrop"`
		SecurityOpt    []string          `json:"SecurityOpt"`
		Devices        []json.RawMessage `json:"Devices"`
		Binds          []string          `json:"Binds"`
		Mounts         []struct {
			Type          string `json:"Type"`
			Source        string `json:"Source"`
			Target        string `json:"Target"`
			ReadOnly      bool   `json:"ReadOnly"`
			VolumeOptions *struct {
				Subpath string `json:"Subpath"`
			} `json:"VolumeOptions"`
		} `json:"Mounts"`
		Links        []string `json:"Links"`
		VolumesFrom  []string `json:"VolumesFrom"`
		ExtraHosts   []string `json:"ExtraHosts"`
		Memory       int64    `json:"Memory"`
		MemorySwap   int64    `json:"MemorySwap"`
		NanoCPUs     int64    `json:"NanoCpus"`
		PidsLimit    int64    `json:"PidsLimit"`
		PortBindings map[string][]struct {
			HostIP   string `json:"HostIp"`
			HostPort string `json:"HostPort"`
		} `json:"PortBindings"`
		RestartPolicy struct {
			Name string `json:"Name"`
		} `json:"RestartPolicy"`
		LogConfig struct {
			Type string `json:"Type"`
		} `json:"LogConfig"`
	} `json:"HostConfig"`
	State struct {
		Running   bool   `json:"Running"`
		StartedAt string `json:"StartedAt"`
	} `json:"State"`
	NetworkSettings struct {
		Ports map[string][]struct {
			HostIP   string `json:"HostIp"`
			HostPort string `json:"HostPort"`
		} `json:"Ports"`
		Networks map[string]struct {
			IPAddress string `json:"IPAddress"`
		} `json:"Networks"`
	} `json:"NetworkSettings"`
	Mounts []struct {
		Type        string `json:"Type"`
		Name        string `json:"Name"`
		Source      string `json:"Source"`
		Destination string `json:"Destination"`
		RW          bool   `json:"RW"`
	} `json:"Mounts"`
}

func inspectContainer(ctx context.Context, runner commandRunner, name string) (dockerInspection, error) {
	raw, err := runner.Run(ctx, nil, "inspect", "--format", "{{json .}}", name)
	if err != nil {
		return dockerInspection{}, err
	}
	var inspected dockerInspection
	if json.Unmarshal(raw, &inspected) != nil {
		return dockerInspection{}, domain.ErrObservationDrift
	}
	return inspected, nil
}

func containerExists(ctx context.Context, runner commandRunner, name string) bool {
	_, err := runner.Run(ctx, nil, "inspect", name)
	return err == nil
}

func objectExists(ctx context.Context, runner commandRunner, kind, name string) bool {
	_, err := runner.Run(ctx, nil, kind, "inspect", name)
	return err == nil
}

func (driver *Driver) ensureOwnerVolume(ctx context.Context, spec domain.RuntimeSpec, names resourceNames) error {
	if !objectExists(ctx, driver.runner, "volume", names.ownerVolume) {
		arguments := []string{"volume", "create", "--driver", driver.config.VolumeDriver,
			"--label", labelManaged + "=true", "--label", labelOwnerScope + "=" + names.ownerScope,
			"--label", labelVolumeBytes + "=" + strconv.FormatInt(spec.Resources.VolumeBytes, 10)}
		for _, option := range driver.config.VolumeOptions {
			arguments = append(arguments, "--opt", option)
		}
		arguments = append(arguments, "--opt", strings.Replace(driver.config.VolumeQuotaOptionTemplate, "{bytes}", strconv.FormatInt(spec.Resources.VolumeBytes, 10), 1), names.ownerVolume)
		if _, err := driver.runner.Run(ctx, nil, arguments...); err != nil {
			return err
		}
	}
	raw, err := driver.runner.Run(ctx, nil, "volume", "inspect", "--format", "{{json .}}", names.ownerVolume)
	if err != nil {
		return err
	}
	var inspected struct {
		Driver  string            `json:"Driver"`
		Labels  map[string]string `json:"Labels"`
		Options map[string]string `json:"Options"`
	}
	if json.Unmarshal(raw, &inspected) != nil || inspected.Driver != driver.config.VolumeDriver || inspected.Labels[labelManaged] != "true" ||
		inspected.Labels[labelOwnerScope] != names.ownerScope || inspected.Labels[labelVolumeBytes] != strconv.FormatInt(spec.Resources.VolumeBytes, 10) {
		return domain.ErrObservationDrift
	}
	expectedOptions := make(map[string]string, len(driver.config.VolumeOptions)+1)
	for _, option := range driver.config.VolumeOptions {
		key, value, _ := strings.Cut(option, "=")
		expectedOptions[key] = value
	}
	quota := strings.Replace(driver.config.VolumeQuotaOptionTemplate, "{bytes}", strconv.FormatInt(spec.Resources.VolumeBytes, 10), 1)
	quotaKey, quotaValue, _ := strings.Cut(quota, "=")
	expectedOptions[quotaKey] = quotaValue
	if len(inspected.Options) != len(expectedOptions) {
		return domain.ErrObservationDrift
	}
	for key, value := range expectedOptions {
		if inspected.Options[key] != value {
			return domain.ErrObservationDrift
		}
	}
	image := spec.Image.Reference + "@" + spec.Image.Digest
	_, err = driver.runner.Run(ctx, nil, "run", "--rm", "--network", "none", "--user", "0:0", "--cap-drop", "ALL", "--cap-add", "CHOWN",
		"--security-opt", "no-new-privileges=true", "--security-opt", "seccomp=builtin", "--read-only", "--pids-limit", "32", "--memory", "64m",
		"--memory-swap", "64m", "--cpus", "0.250", "--entrypoint", "/bin/sh", "--mount", "type=volume,src="+names.ownerVolume+",dst=/owner",
		image, "-c", "set -eu; umask 077; mkdir -p /owner/workspaces /owner/runtime /owner/home; chown -R 10001:10001 /owner/workspaces /owner/runtime /owner/home; chmod 0700 /owner/workspaces /owner/runtime /owner/home")
	return err
}

func (driver *Driver) ensureRuntimeNetwork(ctx context.Context, names resourceNames) error {
	if !objectExists(ctx, driver.runner, "network", names.network) {
		_, err := driver.runner.Run(ctx, nil, "network", "create", "--driver", "bridge", "--internal", "--ipv6=false",
			"--label", labelManaged+"=true", "--label", labelRuntimeScope+"="+names.runtimeScope,
			"--opt", "com.docker.network.bridge.enable_icc=true", "--opt", "com.docker.network.bridge.host_binding_ipv4=127.0.0.1", names.network)
		if err != nil {
			return err
		}
	}
	peers := []struct{ container, alias string }{{egressBrokerContainer, egressBrokerAlias}}
	for _, peer := range []struct{ container, alias string }{
		{driver.config.DevelopmentIdentityContainer, "praxis-identity"},
		{driver.config.DevelopmentGatewayContainer, "praxis-model"},
		{driver.config.DevelopmentGitBrokerContainer, "praxis-git-broker"},
	} {
		if peer.container != "" {
			peers = append(peers, peer)
		}
	}
	for _, peer := range peers {
		if !containerExists(ctx, driver.runner, peer.container) {
			return errors.New("Local Docker trusted service container is unavailable")
		}
		inspected, err := inspectContainer(ctx, driver.runner, peer.container)
		if err != nil || !inspected.State.Running {
			return errors.New("Local Docker trusted service container is unavailable")
		}
		if _, attached := inspected.NetworkSettings.Networks[names.network]; !attached {
			if _, err := driver.runner.Run(ctx, nil, "network", "connect", "--alias", peer.alias, names.network, peer.container); err != nil {
				return err
			}
		}
	}
	return driver.validateNetwork(ctx, names)
}

func (driver *Driver) validateNetwork(ctx context.Context, names resourceNames) error {
	raw, err := driver.runner.Run(ctx, nil, "network", "inspect", "--format", "{{json .}}", names.network)
	if err != nil {
		return err
	}
	var inspected struct {
		Name       string            `json:"Name"`
		Driver     string            `json:"Driver"`
		Internal   bool              `json:"Internal"`
		Attachable bool              `json:"Attachable"`
		Ingress    bool              `json:"Ingress"`
		EnableIPv6 bool              `json:"EnableIPv6"`
		Labels     map[string]string `json:"Labels"`
		Options    map[string]string `json:"Options"`
		Containers map[string]struct {
			Name        string `json:"Name"`
			IPv4Address string `json:"IPv4Address"`
		} `json:"Containers"`
	}
	if json.Unmarshal(raw, &inspected) != nil || inspected.Name != names.network || inspected.Driver != "bridge" || !inspected.Internal ||
		inspected.Attachable || inspected.Ingress || inspected.EnableIPv6 || inspected.Labels[labelManaged] != "true" ||
		inspected.Labels[labelRuntimeScope] != names.runtimeScope || inspected.Options["com.docker.network.bridge.enable_icc"] != "true" ||
		inspected.Options["com.docker.network.bridge.host_binding_ipv4"] != "127.0.0.1" {
		return domain.ErrObservationDrift
	}
	allowed := map[string]struct{}{egressBrokerContainer: {}, names.container: {}}
	for _, name := range []string{driver.config.DevelopmentIdentityContainer, driver.config.DevelopmentGatewayContainer, driver.config.DevelopmentGitBrokerContainer} {
		if name != "" {
			allowed[name] = struct{}{}
		}
	}
	for _, attached := range inspected.Containers {
		if _, found := allowed[attached.Name]; !found {
			return domain.ErrObservationDrift
		}
	}
	for required := range allowed {
		if required == names.container && !containerExists(ctx, driver.runner, names.container) {
			continue
		}
		found := false
		for _, attached := range inspected.Containers {
			if attached.Name == required {
				found = true
				break
			}
		}
		if !found {
			return domain.ErrObservationDrift
		}
	}
	return nil
}

func validateRuntimeContainer(inspected dockerInspection, spec domain.RuntimeSpec, names resourceNames, admissionTrustBundleFile string) (string, error) {
	specDigest, digestError := spec.Digest()
	if digestError != nil {
		return "", domain.ErrObservationDrift
	}
	initEnabled := inspected.HostConfig.Init != nil && *inspected.HostConfig.Init
	security := make(map[string]struct{}, len(inspected.HostConfig.SecurityOpt))
	for _, value := range inspected.HostConfig.SecurityOpt {
		security[strings.ReplaceAll(value, "=", ":")] = struct{}{}
	}
	if inspected.Name != "/"+names.container || inspected.Config.User != "10001:10001" || inspected.Config.Image != spec.Image.Reference+"@"+spec.Image.Digest ||
		inspected.Config.WorkingDir != "/workspaces" || inspected.Config.Labels[labelManaged] != "true" ||
		inspected.Config.Labels[labelOwnerScope] != names.ownerScope || inspected.Config.Labels[labelRuntimeScope] != names.runtimeScope ||
		inspected.Config.Labels[labelSpecDigest] != specDigest ||
		inspected.Config.Labels[labelImageDigest] != spec.Image.Digest || inspected.Config.Labels[labelSecurity] != spec.SecurityProfileRevision ||
		inspected.Config.Labels[labelNetwork] != spec.NetworkPolicyRevision || inspected.Config.Labels[labelFencing] != strconv.FormatUint(spec.FencingRevision, 10) ||
		inspected.HostConfig.Privileged || !inspected.HostConfig.ReadonlyRootfs || inspected.HostConfig.AutoRemove || !initEnabled ||
		inspected.HostConfig.PidMode != "" || inspected.HostConfig.IpcMode != "private" || inspected.HostConfig.UTSMode != "" ||
		inspected.HostConfig.CgroupnsMode != "private" || inspected.HostConfig.NetworkMode != names.network || len(inspected.HostConfig.CapAdd) != 0 ||
		len(inspected.HostConfig.CapDrop) != 1 || inspected.HostConfig.CapDrop[0] != "ALL" || len(security) != 2 {
		return "", domain.ErrObservationDrift
	}
	if _, found := security["no-new-privileges:true"]; !found {
		return "", domain.ErrObservationDrift
	}
	if _, found := security["seccomp:builtin"]; !found {
		return "", domain.ErrObservationDrift
	}
	if len(inspected.HostConfig.Devices) != 0 || len(inspected.HostConfig.Binds) != 0 || len(inspected.HostConfig.Links) != 0 ||
		len(inspected.HostConfig.VolumesFrom) != 0 || len(inspected.HostConfig.ExtraHosts) != 0 || inspected.HostConfig.Memory != spec.Resources.MemoryBytes ||
		inspected.HostConfig.MemorySwap != spec.Resources.MemoryBytes || inspected.HostConfig.NanoCPUs != int64(spec.Resources.CPUCount)*1_000_000_000 ||
		inspected.HostConfig.PidsLimit != int64(spec.Resources.PIDLimit) || inspected.HostConfig.RestartPolicy.Name != "no" || inspected.HostConfig.LogConfig.Type != "none" {
		return "", domain.ErrObservationDrift
	}
	expectedEnvironment := map[string]string{
		"HTTPS_PROXY":     egressProxyURL,
		"https_proxy":     egressProxyURL,
		"NO_PROXY":        "127.0.0.1,localhost,praxis-identity,praxis-model,praxis-git-broker",
		"no_proxy":        "127.0.0.1,localhost,praxis-identity,praxis-model,praxis-git-broker",
		"HOME":            "/home/praxis",
		"GOOSE_PATH_ROOT": "/var/lib/praxis/goose",
		"XDG_CONFIG_HOME": "/var/lib/praxis/config",
		"XDG_DATA_HOME":   "/var/lib/praxis/data",
	}
	if admissionTrustBundleFile != "" {
		expectedEnvironment["PRAXIS_ADMISSION_TRUST_BUNDLE_FILE"] = "/run/praxis/admission-trust-bundle.json"
	}
	seenEnvironment := make(map[string]struct{}, len(inspected.Config.Env))
	for _, environment := range inspected.Config.Env {
		key, value, found := strings.Cut(environment, "=")
		if !found {
			return "", domain.ErrObservationDrift
		}
		if _, duplicate := seenEnvironment[key]; duplicate {
			return "", domain.ErrObservationDrift
		}
		seenEnvironment[key] = struct{}{}
		if expected, required := expectedEnvironment[key]; required {
			if value != expected {
				return "", domain.ErrObservationDrift
			}
			delete(expectedEnvironment, key)
			continue
		}
		if strings.Contains(strings.ToUpper(key), "PROXY") || forbiddenEnvironment(key) {
			return "", domain.ErrObservationDrift
		}
	}
	if len(expectedEnvironment) != 0 {
		return "", domain.ErrObservationDrift
	}
	expectedMounts := map[string]struct{}{"/workspaces": {}, "/var/lib/praxis": {}, "/home/praxis": {}}
	expectedMountCount := len(expectedMounts)
	if admissionTrustBundleFile != "" {
		expectedMountCount++
	}
	if len(inspected.Mounts) != expectedMountCount {
		return "", domain.ErrObservationDrift
	}
	expectedSubpaths := map[string]string{"/workspaces": "workspaces", "/var/lib/praxis": "runtime", "/home/praxis": "home"}
	if len(inspected.HostConfig.Mounts) != expectedMountCount {
		return "", domain.ErrObservationDrift
	}
	for _, mount := range inspected.HostConfig.Mounts {
		if subpath, expected := expectedSubpaths[mount.Target]; expected {
			if mount.Type != "volume" || mount.Source != names.ownerVolume || mount.ReadOnly || mount.VolumeOptions == nil || mount.VolumeOptions.Subpath != subpath {
				return "", domain.ErrObservationDrift
			}
			delete(expectedSubpaths, mount.Target)
			continue
		}
		if admissionTrustBundleFile == "" || mount.Type != "bind" || mount.Source != admissionTrustBundleFile ||
			mount.Target != "/run/praxis/admission-trust-bundle.json" || !mount.ReadOnly || mount.VolumeOptions != nil {
			return "", domain.ErrObservationDrift
		}
	}
	if len(expectedSubpaths) != 0 {
		return "", domain.ErrObservationDrift
	}
	for _, mount := range inspected.Mounts {
		if _, expected := expectedMounts[mount.Destination]; expected {
			if mount.Type != "volume" || mount.Name != names.ownerVolume || !mount.RW {
				return "", domain.ErrObservationDrift
			}
			delete(expectedMounts, mount.Destination)
			continue
		}
		if admissionTrustBundleFile == "" || mount.Destination != "/run/praxis/admission-trust-bundle.json" || mount.Type != "bind" || mount.RW {
			return "", domain.ErrObservationDrift
		}
	}
	if len(expectedMounts) != 0 {
		return "", domain.ErrObservationDrift
	}
	hostBindings, found := inspected.HostConfig.PortBindings[runtimePort]
	if !found || len(inspected.HostConfig.PortBindings) != 1 || len(hostBindings) != 1 || canonicalIP(hostBindings[0].HostIP) != "127.0.0.1" {
		return "", domain.ErrObservationDrift
	}
	bindings := inspected.NetworkSettings.Ports[runtimePort]
	if !inspected.State.Running {
		return "", nil
	}
	if len(bindings) != 1 || canonicalIP(bindings[0].HostIP) != "127.0.0.1" {
		return "", domain.ErrObservationDrift
	}
	port, err := strconv.ParseUint(bindings[0].HostPort, 10, 16)
	if err != nil || port == 0 {
		return "", domain.ErrObservationDrift
	}
	return net.JoinHostPort("127.0.0.1", strconv.FormatUint(port, 10)), nil
}

func forbiddenEnvironment(name string) bool {
	name = strings.ToUpper(strings.TrimSpace(name))
	return name == "DOCKER_HOST" || name == "KUBECONFIG" || name == "SSH_AUTH_SOCK" || name == "AWS_ACCESS_KEY_ID" ||
		name == "AWS_SESSION_TOKEN" || name == "AWS_CONTAINER_CREDENTIALS_RELATIVE_URI" || name == "AWS_WEB_IDENTITY_TOKEN_FILE" ||
		strings.Contains(name, "TOKEN") || strings.Contains(name, "SECRET") || strings.Contains(name, "PASSWORD") || strings.Contains(name, "CREDENTIAL") ||
		strings.HasSuffix(name, "_API_KEY") || strings.HasSuffix(name, "_ACCESS_KEY") || strings.HasSuffix(name, "_AUTH_TOKEN") ||
		strings.HasSuffix(name, "_DSN") || strings.HasSuffix(name, "_DATABASE_URL") || strings.Contains(name, "PRIVATE_KEY")
}

func netIP(value string) string {
	address := net.ParseIP(strings.Split(value, "/")[0])
	if address == nil || address.IsUnspecified() || address.IsLoopback() || address.IsMulticast() || address.IsLinkLocalUnicast() {
		return ""
	}
	return address.String()
}

func canonicalIP(value string) string {
	address := net.ParseIP(strings.Split(value, "/")[0])
	if address == nil {
		return ""
	}
	return address.String()
}

func waitForPort(ctx context.Context, endpoint string) error {
	dialer := net.Dialer{Timeout: 500 * time.Millisecond}
	for attempt := 0; attempt < 60; attempt++ {
		connection, err := dialer.DialContext(ctx, "tcp", endpoint)
		if err == nil {
			connection.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	return fmt.Errorf("Local Docker Runtime did not become ready")
}
