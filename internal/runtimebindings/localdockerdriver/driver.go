package localdockerdriver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

type Driver struct {
	config Config
	runner commandRunner
	policy *policyStore
	now    func() time.Time
	mutex  sync.Mutex
}

func Open(ctx context.Context, config Config) (*Driver, error) {
	if ctx == nil || config.Validate() != nil {
		return nil, errors.New("Local Docker Runtime Driver configuration is invalid")
	}
	if err := preparePrivateDirectory(config.DataDirectory); err != nil {
		return nil, err
	}
	if config.AdmissionTrustBundleFile != "" {
		info, err := os.Lstat(config.AdmissionTrustBundleFile)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Size() <= 0 || info.Size() > 1<<20 {
			return nil, errors.New("Local Docker admission trust bundle is invalid")
		}
	}
	runner, err := openDockerCLI()
	if err != nil {
		return nil, err
	}
	policy, err := openPolicyStore(config.DataDirectory, config.EgressDestinations)
	if err != nil {
		return nil, err
	}
	driver := &Driver{config: config, runner: runner, policy: policy, now: time.Now}
	if err := driver.preflight(ctx); err != nil {
		return nil, err
	}
	return driver, nil
}

func (driver *Driver) preflight(ctx context.Context) error {
	version, err := driver.runner.Run(ctx, nil, "version", "--format", "{{.Server.Version}}")
	if err != nil {
		return errors.New("Docker daemon is unavailable")
	}
	major, err := strconv.ParseUint(strings.SplitN(string(version), ".", 2)[0], 10, 16)
	if err != nil || major < 28 {
		return errors.New("Docker Engine 28 or newer is required for loopback port isolation")
	}
	security, err := driver.runner.Run(ctx, nil, "info", "--format", "{{json .SecurityOptions}}")
	if err != nil || !strings.Contains(string(security), "name=seccomp,profile=builtin") {
		return errors.New("Docker daemon must provide the builtin seccomp profile")
	}
	if _, err := driver.runner.Run(ctx, nil, "image", "inspect", driver.config.EgressBrokerImage); err != nil {
		return errors.New("Local Docker Egress Broker image is unavailable")
	}
	for _, container := range []string{driver.config.DevelopmentIdentityContainer, driver.config.DevelopmentGatewayContainer, driver.config.DevelopmentGitBrokerContainer} {
		if container == "" {
			continue
		}
		inspected, err := inspectContainer(ctx, driver.runner, container)
		if err != nil || !inspected.State.Running {
			return errors.New("Local Docker trusted service container is unavailable")
		}
	}
	if err := driver.ensureEgressBroker(ctx); err != nil {
		return err
	}
	return driver.refreshEgressPolicy(ctx)
}

func (driver *Driver) Provision(ctx context.Context, request handlers.ProvisionRequest) (domain.Observation, error) {
	if driver == nil || ctx == nil || request.Bootstrap == nil || driver.validateSpec(request.Spec) != nil {
		return domain.Observation{}, domain.ErrInvalid
	}
	driver.mutex.Lock()
	defer driver.mutex.Unlock()
	names, _ := namesFor(request.Spec.Identity())
	if containerExists(ctx, driver.runner, names.container) {
		return driver.inspectLocked(ctx, request.Spec)
	}
	image := request.Spec.Image.Reference + "@" + request.Spec.Image.Digest
	if _, err := driver.runner.Run(ctx, nil, "image", "inspect", image); err != nil {
		return domain.Observation{}, errors.New("Local Docker Runtime image is unavailable")
	}
	if err := driver.ensureOwnerVolume(ctx, request.Spec, names); err != nil {
		return domain.Observation{}, err
	}
	if err := driver.ensureRuntimeNetwork(ctx, names); err != nil {
		return domain.Observation{}, err
	}
	arguments, err := driver.runtimeCreateArguments(request.Spec, names)
	if err != nil {
		return domain.Observation{}, err
	}
	if _, err := driver.runner.Run(ctx, nil, arguments...); err != nil {
		return domain.Observation{}, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_, _ = driver.runner.Run(context.Background(), nil, "rm", "--force", names.container)
		}
	}()
	if err := driver.validateNetwork(ctx, names); err != nil {
		return domain.Observation{}, err
	}
	created, err := inspectContainer(ctx, driver.runner, names.container)
	if err != nil {
		return domain.Observation{}, err
	}
	if _, err := validateRuntimeContainer(created, request.Spec, names, driver.config.AdmissionTrustBundleFile); err != nil {
		return domain.Observation{}, err
	}
	if err := driver.refreshEgressPolicy(ctx); err != nil {
		return domain.Observation{}, err
	}
	if _, err := driver.runner.Run(ctx, nil, "start", names.container); err != nil {
		return domain.Observation{}, err
	}
	if err := driver.refreshEgressPolicy(ctx); err != nil {
		_, _ = driver.runner.Run(context.Background(), nil, "stop", "--time", "5", names.container)
		return domain.Observation{}, err
	}
	if err := request.Bootstrap.Deliver(ctx, func(payload []byte) error {
		if err := validateBootstrap(payload, request.Spec); err != nil {
			return err
		}
		_, deliveryError := driver.runner.Run(ctx, payload, "exec", "--interactive", names.container, "sh", "-c",
			"rm -f /tmp/praxis-runtime-bootstrap-consumed /tmp/praxis-runtime-bootstrap; umask 077; temporary=/tmp/praxis-runtime-bootstrap.tmp; cat > \"$temporary\"; mv \"$temporary\" /tmp/praxis-runtime-bootstrap")
		return deliveryError
	}); err != nil {
		_, _ = driver.runner.Run(context.Background(), nil, "stop", "--time", "5", names.container)
		return domain.Observation{}, errors.New("Local Docker Runtime bootstrap delivery failed")
	}
	if err := driver.waitBootstrapConsumed(ctx, names.container); err != nil {
		_, _ = driver.runner.Run(context.Background(), nil, "stop", "--time", "5", names.container)
		return domain.Observation{}, err
	}
	inspected, err := inspectContainer(ctx, driver.runner, names.container)
	if err != nil {
		return domain.Observation{}, err
	}
	endpoint, err := validateRuntimeContainer(inspected, request.Spec, names, driver.config.AdmissionTrustBundleFile)
	if err != nil || endpoint == "" {
		return domain.Observation{}, domain.ErrObservationDrift
	}
	if err := waitForPort(ctx, endpoint); err != nil {
		_, _ = driver.runner.Run(context.Background(), nil, "stop", "--time", "5", names.container)
		return domain.Observation{}, err
	}
	cleanup = false
	return driver.observation(request.Spec, domain.StateReady, "http://"+endpoint)
}

func (driver *Driver) Stop(ctx context.Context, identity domain.Identity) (domain.Observation, error) {
	if driver == nil || ctx == nil || identity.Validate() != nil {
		return domain.Observation{}, domain.ErrInvalid
	}
	driver.mutex.Lock()
	defer driver.mutex.Unlock()
	names, _ := namesFor(identity)
	if !containerExists(ctx, driver.runner, names.container) {
		return domain.Observation{}, handlers.ErrRuntimeNotFound
	}
	inspected, err := inspectContainer(ctx, driver.runner, names.container)
	if err != nil || inspected.Config.Labels[labelRuntimeScope] != names.runtimeScope || inspected.Config.Labels[labelFencing] != strconv.FormatUint(identity.FencingRevision, 10) {
		return domain.Observation{}, domain.ErrObservationDrift
	}
	if inspected.State.Running {
		if _, err := driver.runner.Run(ctx, nil, "stop", "--time", "20", names.container); err != nil {
			return domain.Observation{}, err
		}
	}
	if err := driver.refreshEgressPolicy(ctx); err != nil {
		return domain.Observation{}, err
	}
	return driver.observationFromLabels(identity, inspected.Config.Labels, domain.StateStopped)
}

func (driver *Driver) Remove(ctx context.Context, identity domain.Identity) error {
	if driver == nil || ctx == nil || identity.Validate() != nil {
		return domain.ErrInvalid
	}
	driver.mutex.Lock()
	defer driver.mutex.Unlock()
	names, _ := namesFor(identity)
	if !containerExists(ctx, driver.runner, names.container) {
		return handlers.ErrRuntimeNotFound
	}
	inspected, err := inspectContainer(ctx, driver.runner, names.container)
	if err != nil || inspected.Config.Labels[labelRuntimeScope] != names.runtimeScope || inspected.Config.Labels[labelFencing] != strconv.FormatUint(identity.FencingRevision, 10) {
		return domain.ErrObservationDrift
	}
	if _, err := driver.runner.Run(ctx, nil, "rm", "--force", names.container); err != nil {
		return err
	}
	for _, peer := range []string{egressBrokerContainer, driver.config.DevelopmentIdentityContainer, driver.config.DevelopmentGatewayContainer, driver.config.DevelopmentGitBrokerContainer} {
		if peer != "" {
			_, _ = driver.runner.Run(ctx, nil, "network", "disconnect", names.network, peer)
		}
	}
	if _, err := driver.runner.Run(ctx, nil, "network", "rm", names.network); err != nil {
		return err
	}
	return driver.refreshEgressPolicy(ctx)
}

func (driver *Driver) Inspect(ctx context.Context, spec domain.RuntimeSpec) (domain.Observation, error) {
	if driver == nil || ctx == nil || driver.validateSpec(spec) != nil {
		return domain.Observation{}, domain.ErrInvalid
	}
	driver.mutex.Lock()
	defer driver.mutex.Unlock()
	return driver.inspectLocked(ctx, spec)
}

func (driver *Driver) inspectLocked(ctx context.Context, spec domain.RuntimeSpec) (domain.Observation, error) {
	names, _ := namesFor(spec.Identity())
	if !containerExists(ctx, driver.runner, names.container) {
		return domain.Observation{}, handlers.ErrRuntimeNotFound
	}
	if err := driver.validateNetwork(ctx, names); err != nil {
		_, _ = driver.runner.Run(context.Background(), nil, "stop", "--time", "5", names.container)
		return domain.Observation{}, err
	}
	inspected, err := inspectContainer(ctx, driver.runner, names.container)
	if err != nil {
		return domain.Observation{}, err
	}
	endpoint, err := validateRuntimeContainer(inspected, spec, names, driver.config.AdmissionTrustBundleFile)
	if err != nil {
		_, _ = driver.runner.Run(context.Background(), nil, "stop", "--time", "5", names.container)
		return domain.Observation{}, err
	}
	if err := driver.refreshEgressPolicy(ctx); err != nil {
		return domain.Observation{}, err
	}
	if !inspected.State.Running {
		return driver.observation(spec, domain.StateStopped, "")
	}
	if endpoint == "" {
		return domain.Observation{}, domain.ErrObservationDrift
	}
	return driver.observation(spec, domain.StateReady, "http://"+endpoint)
}

func (driver *Driver) validateSpec(spec domain.RuntimeSpec) error {
	if spec.Validate() != nil || spec.Driver != domain.DriverLocalDocker || spec.NodeID != "" ||
		spec.SecurityProfileRevision != driver.config.SecurityProfileRevision || spec.NetworkPolicyRevision != driver.config.NetworkPolicyRevision {
		return domain.ErrInvalid
	}
	return nil
}

func (driver *Driver) observation(spec domain.RuntimeSpec, state domain.RuntimeState, endpoint string) (domain.Observation, error) {
	value := domain.Observation{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, Driver: domain.DriverLocalDocker,
		ImageDigest: spec.Image.Digest, SecurityProfileRevision: spec.SecurityProfileRevision,
		NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingRevision: spec.FencingRevision,
		State: state, Endpoint: endpoint, ObservedAt: driver.now().UTC(),
	}
	if value.Validate() != nil || spec.Accepts(value) != nil {
		return domain.Observation{}, domain.ErrObservationDrift
	}
	return value, nil
}

func (driver *Driver) observationFromLabels(identity domain.Identity, labels map[string]string, state domain.RuntimeState) (domain.Observation, error) {
	value := domain.Observation{
		TenantID: identity.TenantID, RuntimeID: identity.RuntimeID, OwnerKey: identity.OwnerKey, Driver: domain.DriverLocalDocker,
		ImageDigest: labels[labelImageDigest], SecurityProfileRevision: labels[labelSecurity], NetworkPolicyRevision: labels[labelNetwork],
		FencingRevision: identity.FencingRevision, State: state, ObservedAt: driver.now().UTC(),
	}
	if value.Validate() != nil {
		return domain.Observation{}, domain.ErrObservationDrift
	}
	return value, nil
}

func (driver *Driver) runtimeCreateArguments(spec domain.RuntimeSpec, names resourceNames) ([]string, error) {
	digest, err := spec.Digest()
	if err != nil {
		return nil, err
	}
	arguments := []string{"create", "--name", names.container,
		"--label", labelManaged + "=true", "--label", labelOwnerScope + "=" + names.ownerScope,
		"--label", labelRuntimeScope + "=" + names.runtimeScope, "--label", labelSpecDigest + "=" + digest,
		"--label", labelImageDigest + "=" + spec.Image.Digest, "--label", labelSecurity + "=" + spec.SecurityProfileRevision,
		"--label", labelNetwork + "=" + spec.NetworkPolicyRevision, "--label", labelFencing + "=" + strconv.FormatUint(spec.FencingRevision, 10),
		"--network", names.network, "--user", "10001:10001", "--workdir", "/workspaces", "--publish", "127.0.0.1::3000",
		"--cpus", strconv.FormatUint(uint64(spec.Resources.CPUCount), 10), "--memory", strconv.FormatInt(spec.Resources.MemoryBytes, 10),
		"--memory-swap", strconv.FormatInt(spec.Resources.MemoryBytes, 10), "--pids-limit", strconv.FormatUint(uint64(spec.Resources.PIDLimit), 10),
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges=true", "--security-opt", "seccomp=builtin", "--ipc", "private", "--cgroupns", "private",
		"--restart", "no", "--log-driver", "none", "--init", "--read-only", "--tmpfs", "/tmp:rw,noexec,nosuid,nodev,size=256m",
		"--ulimit", "core=0", "--ulimit", "nofile=4096:4096", "--env", "HTTPS_PROXY=" + egressProxyURL, "--env", "https_proxy=" + egressProxyURL,
		"--env", "NO_PROXY=127.0.0.1,localhost,praxis-identity,praxis-model,praxis-git-broker", "--env", "no_proxy=127.0.0.1,localhost,praxis-identity,praxis-model,praxis-git-broker",
		"--env", "HOME=/home/praxis", "--env", "GOOSE_PATH_ROOT=/var/lib/praxis/goose", "--env", "XDG_CONFIG_HOME=/var/lib/praxis/config", "--env", "XDG_DATA_HOME=/var/lib/praxis/data"}
	for _, mount := range []struct{ subpath, destination string }{{"workspaces", "/workspaces"}, {"runtime", "/var/lib/praxis"}, {"home", "/home/praxis"}} {
		arguments = append(arguments, "--mount", fmt.Sprintf("type=volume,src=%s,dst=%s,volume-subpath=%s", names.ownerVolume, mount.destination, mount.subpath))
	}
	if driver.config.AdmissionTrustBundleFile != "" {
		arguments = append(arguments, "--mount", fmt.Sprintf("type=bind,src=%s,dst=/run/praxis/admission-trust-bundle.json,readonly", driver.config.AdmissionTrustBundleFile),
			"--env", "PRAXIS_ADMISSION_TRUST_BUNDLE_FILE=/run/praxis/admission-trust-bundle.json")
	}
	arguments = append(arguments, spec.Image.Reference+"@"+spec.Image.Digest)
	if driver.config.DevelopmentGatewayContainer != "" {
		arguments = append(arguments, "--development-gateway-host", "praxis-model")
	}
	if driver.config.DevelopmentGitBrokerContainer != "" {
		arguments = append(arguments, "--development-git-broker-host", "praxis-git-broker")
	}
	return arguments, nil
}

func validateBootstrap(payload []byte, spec domain.RuntimeSpec) error {
	if len(payload) == 0 || len(payload) > 64<<10 {
		return errors.New("Local Docker Runtime bootstrap is invalid")
	}
	var value struct {
		Version         uint16                   `json:"version"`
		AccessSecret    json.RawMessage          `json:"accessSecret"`
		RuntimeID       protocol.RuntimeID       `json:"runtimeId"`
		RuntimeOwnerKey protocol.RuntimeOwnerKey `json:"runtimeOwnerKey"`
		Identity        struct {
			IdentityEndpoint string              `json:"identityEndpoint"`
			BootstrapID      string              `json:"bootstrapId"`
			BootstrapSecret  json.RawMessage     `json:"bootstrapSecret"`
			Audience         string              `json:"audience"`
			ExecutionProfile string              `json:"executionProfile"`
			ExpiresAt        protocol.UnixMillis `json:"expiresAt"`
		} `json:"identity"`
	}
	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields()
	decodeError := decoder.Decode(&value)
	trailingError := decoder.Decode(&struct{}{})
	defer clear(value.AccessSecret)
	defer clear(value.Identity.BootstrapSecret)
	if decodeError != nil || !errors.Is(trailingError, io.EOF) || value.Version != protocol.RuntimeBootstrapVersion ||
		value.RuntimeID != protocol.RuntimeID(spec.RuntimeID) || value.RuntimeOwnerKey != protocol.RuntimeOwnerKey(spec.OwnerKey) ||
		!canonicalEncodedSecret(value.AccessSecret) || value.Identity.IdentityEndpoint == "" || value.Identity.BootstrapID == "" ||
		!canonicalEncodedSecret(value.Identity.BootstrapSecret) || value.Identity.Audience == "" ||
		value.Identity.ExecutionProfile == "" || value.Identity.ExpiresAt <= protocol.UnixMillis(time.Now().UnixMilli()) {
		return errors.New("Local Docker Runtime bootstrap is invalid")
	}
	return nil
}

func canonicalEncodedSecret(value []byte) bool {
	if len(value) < 3 || value[0] != '"' || value[len(value)-1] != '"' {
		return false
	}
	for _, character := range value[1 : len(value)-1] {
		if (character < 'a' || character > 'z') && (character < 'A' || character > 'Z') &&
			(character < '0' || character > '9') && character != '-' && character != '_' {
			return false
		}
	}
	return true
}

func (driver *Driver) waitBootstrapConsumed(ctx context.Context, container string) error {
	for attempt := 0; attempt < 50; attempt++ {
		if _, err := driver.runner.Run(ctx, nil, "exec", container, "test", "-f", "/tmp/praxis-runtime-bootstrap-consumed"); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
	return errors.New("Local Docker Runtime did not consume its bootstrap")
}

func (driver *Driver) ensureEgressBroker(ctx context.Context) error {
	if _, err := driver.runner.Run(ctx, nil, "network", "inspect", egressOutboundNetwork); err != nil {
		if _, err := driver.runner.Run(ctx, nil, "network", "create", "--driver", "bridge", "--ipv6=false", "--label", labelEgressBroker+"=true",
			"--opt", "com.docker.network.bridge.enable_icc=false", "--opt", "com.docker.network.bridge.host_binding_ipv4=127.0.0.1", egressOutboundNetwork); err != nil {
			return err
		}
	}
	if !containerExists(ctx, driver.runner, egressBrokerContainer) {
		brokerUser, userError := currentDockerUser()
		if userError != nil {
			return userError
		}
		_, err := driver.runner.Run(ctx, nil, "create", "--name", egressBrokerContainer, "--label", labelEgressBroker+"=true", "--network", egressOutboundNetwork,
			"--user", brokerUser, "--cap-drop", "ALL", "--security-opt", "no-new-privileges=true", "--security-opt", "seccomp=builtin", "--read-only",
			"--ipc", "private", "--cgroupns", "private", "--init",
			"--tmpfs", "/tmp:rw,noexec,nosuid,nodev,size=16m", "--pids-limit", "128", "--memory", "256m", "--memory-swap", "256m", "--cpus", "0.500",
			"--restart", "no", "--log-driver", "local", "--log-opt", "max-size=10m", "--log-opt", "max-file=3", "--mount", driver.policy.mount(),
			driver.config.EgressBrokerImage, "egress", "--policy-file", "/run/praxis-egress/policy.json", "--listen", "0.0.0.0:32100")
		if err != nil {
			return err
		}
	}
	inspected, err := inspectContainer(ctx, driver.runner, egressBrokerContainer)
	expectedUser, userError := currentDockerUser()
	if userError != nil {
		return userError
	}
	security := make(map[string]struct{}, len(inspected.HostConfig.SecurityOpt))
	for _, value := range inspected.HostConfig.SecurityOpt {
		security[strings.ReplaceAll(value, "=", ":")] = struct{}{}
	}
	expectedCommand := []string{"egress", "--policy-file", "/run/praxis-egress/policy.json", "--listen", "0.0.0.0:32100"}
	if err != nil || inspected.Config.Image != driver.config.EgressBrokerImage || inspected.Config.Labels[labelEgressBroker] != "true" || inspected.HostConfig.Privileged ||
		inspected.Config.User != expectedUser || !equalStrings(inspected.Config.Cmd, expectedCommand) || !inspected.HostConfig.ReadonlyRootfs ||
		inspected.HostConfig.Init == nil || !*inspected.HostConfig.Init || inspected.HostConfig.IpcMode != "private" || inspected.HostConfig.CgroupnsMode != "private" ||
		len(inspected.HostConfig.CapAdd) != 0 || len(inspected.HostConfig.CapDrop) != 1 || inspected.HostConfig.CapDrop[0] != "ALL" || len(security) != 2 ||
		inspected.HostConfig.NetworkMode != egressOutboundNetwork || len(inspected.HostConfig.PortBindings) != 0 ||
		inspected.HostConfig.Memory != 256<<20 || inspected.HostConfig.MemorySwap != 256<<20 || inspected.HostConfig.NanoCPUs != 500_000_000 ||
		inspected.HostConfig.PidsLimit != 128 || inspected.HostConfig.RestartPolicy.Name != "no" || inspected.HostConfig.LogConfig.Type != "local" {
		return domain.ErrObservationDrift
	}
	if _, found := security["no-new-privileges:true"]; !found {
		return domain.ErrObservationDrift
	}
	if _, found := security["seccomp:builtin"]; !found {
		return domain.ErrObservationDrift
	}
	if len(inspected.HostConfig.Mounts) != 1 || inspected.HostConfig.Mounts[0].Type != "bind" ||
		inspected.HostConfig.Mounts[0].Source != filepath.Dir(driver.policy.path) ||
		inspected.HostConfig.Mounts[0].Target != "/run/praxis-egress" || !inspected.HostConfig.Mounts[0].ReadOnly ||
		len(inspected.Mounts) != 1 || inspected.Mounts[0].Type != "bind" ||
		inspected.Mounts[0].Destination != "/run/praxis-egress" || inspected.Mounts[0].RW {
		return domain.ErrObservationDrift
	}
	for _, environment := range inspected.Config.Env {
		key, _, found := strings.Cut(environment, "=")
		if found && (strings.Contains(strings.ToUpper(key), "PROXY") || forbiddenEnvironment(key)) {
			return domain.ErrObservationDrift
		}
	}
	if !inspected.State.Running {
		if _, err := driver.runner.Run(ctx, nil, "start", egressBrokerContainer); err != nil {
			return err
		}
	}
	return driver.validateEgressNetwork(ctx)
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func currentDockerUser() (string, error) {
	current, err := user.Current()
	if err != nil {
		return "", errors.New("Local Docker host user is unavailable")
	}
	uid, uidError := strconv.ParseUint(current.Uid, 10, 32)
	gid, gidError := strconv.ParseUint(current.Gid, 10, 32)
	if uidError != nil || gidError != nil {
		return "", errors.New("Local Docker requires a numeric host user")
	}
	return strconv.FormatUint(uid, 10) + ":" + strconv.FormatUint(gid, 10), nil
}

func (driver *Driver) validateEgressNetwork(ctx context.Context) error {
	raw, err := driver.runner.Run(ctx, nil, "network", "inspect", "--format", "{{json .}}", egressOutboundNetwork)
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
			Name string `json:"Name"`
		} `json:"Containers"`
	}
	if json.Unmarshal(raw, &inspected) != nil || inspected.Name != egressOutboundNetwork || inspected.Driver != "bridge" || inspected.Internal ||
		inspected.Attachable || inspected.Ingress || inspected.EnableIPv6 || inspected.Labels[labelEgressBroker] != "true" ||
		inspected.Options["com.docker.network.bridge.enable_icc"] != "false" ||
		inspected.Options["com.docker.network.bridge.host_binding_ipv4"] != "127.0.0.1" || len(inspected.Containers) != 1 {
		return domain.ErrObservationDrift
	}
	for _, attached := range inspected.Containers {
		if attached.Name != egressBrokerContainer {
			return domain.ErrObservationDrift
		}
	}
	return nil
}

func (driver *Driver) refreshEgressPolicy(ctx context.Context) error {
	raw, err := driver.runner.Run(ctx, nil, "ps", "--filter", "label="+labelManaged+"=true", "--format", "{{.Names}}")
	if err != nil {
		return err
	}
	var grants []egressGrant
	for _, name := range strings.Fields(string(raw)) {
		if !strings.HasPrefix(name, "prx-local-runtime-") {
			continue
		}
		inspected, err := inspectContainer(ctx, driver.runner, name)
		if err != nil || !inspected.State.Running {
			continue
		}
		scope := inspected.Config.Labels[labelRuntimeScope]
		if len(scope) != 64 || !lowerHex(scope) || len(inspected.NetworkSettings.Networks) != 1 {
			return domain.ErrObservationDrift
		}
		for networkName, attachment := range inspected.NetworkSettings.Networks {
			if !strings.HasPrefix(networkName, "prx-local-network-") {
				return domain.ErrObservationDrift
			}
			ip := netIP(attachment.IPAddress)
			if ip == "" {
				return domain.ErrObservationDrift
			}
			grants = append(grants, egressGrant{runtimeScope: scope, sourceIP: ip})
		}
	}
	return driver.policy.replace(grants, driver.now().UTC())
}

func lowerHex(value string) bool {
	for _, character := range value {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return value != ""
}

var _ handlers.RuntimeDriver = (*Driver)(nil)
