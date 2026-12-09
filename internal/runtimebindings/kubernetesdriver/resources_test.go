package kubernetesdriver

import (
	"strings"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	corev1 "k8s.io/api/core/v1"
)

func TestRuntimePodUsesRestrictedCredentialFreeShape(t *testing.T) {
	config := testConfig()
	spec := testSpec("runtime-a")
	names, err := namesFor(spec.Identity())
	if err != nil {
		t.Fatal(err)
	}
	pod, err := buildRuntimePod(config, spec, names)
	if err != nil {
		t.Fatal(err)
	}
	if pod.Spec.AutomountServiceAccountToken == nil || *pod.Spec.AutomountServiceAccountToken || pod.Spec.HostNetwork || pod.Spec.HostPID || pod.Spec.HostIPC {
		t.Fatal("Runtime Pod exposes host or Kubernetes identity")
	}
	if pod.Spec.NodeSelector[config.RuntimeNodeSelectorKey] != config.RuntimeNodeSelectorValue || len(pod.Spec.NodeSelector) != 1 ||
		len(pod.Spec.Tolerations) != 1 || pod.Spec.Tolerations[0].Key != config.RuntimeTolerationKey ||
		pod.Spec.Tolerations[0].Value != config.RuntimeTolerationValue || pod.Spec.Tolerations[0].Effect != corev1.TaintEffectNoSchedule {
		t.Fatal("Runtime Pod is not pinned to the dedicated tainted node pool")
	}
	if len(pod.Spec.Containers) != 1 || len(pod.Spec.InitContainers) != 1 || pod.Spec.Containers[0].Image != spec.Image.Reference+"@"+spec.Image.Digest {
		t.Fatal("Runtime Pod image or container shape is not immutable")
	}
	for _, volume := range pod.Spec.Volumes {
		if volume.HostPath != nil || volume.Secret != nil || volume.Projected != nil || volume.ConfigMap != nil || volume.DownwardAPI != nil {
			t.Fatalf("Runtime Pod contains forbidden volume %q", volume.Name)
		}
		if volume.Name == bootstrapVolumeName && (volume.EmptyDir == nil || volume.EmptyDir.Medium != corev1.StorageMediumMemory) {
			t.Fatal("Runtime bootstrap is not stored in memory")
		}
	}
	for _, container := range append(append([]corev1.Container{}, pod.Spec.InitContainers...), pod.Spec.Containers...) {
		security := container.SecurityContext
		if security == nil || security.Privileged == nil || *security.Privileged || security.AllowPrivilegeEscalation == nil || *security.AllowPrivilegeEscalation ||
			security.ReadOnlyRootFilesystem == nil || !*security.ReadOnlyRootFilesystem || !containsCapability(security.Capabilities.Drop, "ALL") {
			t.Fatalf("container %q is not restricted", container.Name)
		}
		for _, environment := range container.Env {
			if environment.ValueFrom != nil || strings.Contains(strings.ToUpper(environment.Name), "TOKEN") || strings.Contains(strings.ToUpper(environment.Name), "SECRET") {
				t.Fatalf("container %q contains credential environment %q", container.Name, environment.Name)
			}
		}
	}
	runtimeEnvironment := make(map[string]string, len(pod.Spec.Containers[0].Env))
	for _, environment := range pod.Spec.Containers[0].Env {
		runtimeEnvironment[environment.Name] = environment.Value
	}
	if runtimeEnvironment["HTTPS_PROXY"] != "http://praxis-egress:32100" || runtimeEnvironment["https_proxy"] != "http://praxis-egress:32100" ||
		runtimeEnvironment["NO_PROXY"] != "127.0.0.1,localhost" || runtimeEnvironment["no_proxy"] != "127.0.0.1,localhost" {
		t.Fatalf("Runtime Pod proxy boundary is invalid: %+v", runtimeEnvironment)
	}
}

func TestRuntimeNetworkPolicyOnlyAllowsControlDNSAndEgressGateway(t *testing.T) {
	config := testConfig()
	names, err := namesFor(testSpec("runtime-a").Identity())
	if err != nil {
		t.Fatal(err)
	}
	policy := buildRuntimeNetworkPolicy(config, names)
	if len(policy.Spec.Ingress) != 1 || len(policy.Spec.Egress) != 2 {
		t.Fatalf("unexpected policy shape: ingress=%d egress=%d", len(policy.Spec.Ingress), len(policy.Spec.Egress))
	}
	for _, rule := range policy.Spec.Ingress {
		for _, peer := range rule.From {
			if peer.IPBlock != nil || peer.NamespaceSelector == nil || peer.PodSelector == nil {
				t.Fatal("Runtime ingress has an unscoped peer")
			}
		}
	}
	for _, rule := range policy.Spec.Egress {
		for _, peer := range rule.To {
			if peer.IPBlock != nil || peer.NamespaceSelector == nil || peer.PodSelector == nil {
				t.Fatal("Runtime egress has an unscoped peer")
			}
		}
	}
}

func TestOwnerVolumeIsStableAcrossRuntimeReplacement(t *testing.T) {
	first, err := namesFor(testSpec("runtime-a").Identity())
	if err != nil {
		t.Fatal(err)
	}
	second, err := namesFor(testSpec("runtime-b").Identity())
	if err != nil {
		t.Fatal(err)
	}
	if first.ownerVolume != second.ownerVolume || first.pod == second.pod || strings.Contains(first.ownerVolume, "tenant-a") || strings.Contains(first.ownerVolume, "owner-a") {
		t.Fatal("Owner PVC or Runtime resource names violate the owner/runtime boundary")
	}
}

func TestObservedRuntimeRejectsDedicatedNodePoolDrift(t *testing.T) {
	config := testConfig()
	spec := testSpec("runtime-a")
	names, err := namesFor(spec.Identity())
	if err != nil {
		t.Fatal(err)
	}
	pod, err := buildRuntimePod(config, spec, names)
	if err != nil {
		t.Fatal(err)
	}
	if err := validateObservedPodSafety(pod, config); err != nil {
		t.Fatalf("valid Runtime Pod was rejected: %v", err)
	}

	pod.Spec.NodeSelector[config.RuntimeNodeSelectorKey] = "shared"
	if err := validateObservedPodSafety(pod, config); err == nil {
		t.Fatal("Runtime Pod escaped the dedicated node selector")
	}
	pod.Spec.NodeSelector[config.RuntimeNodeSelectorKey] = config.RuntimeNodeSelectorValue
	pod.Spec.Tolerations[0].Value = "shared"
	if err := validateObservedPodSafety(pod, config); err == nil {
		t.Fatal("Runtime Pod escaped the dedicated node taint")
	}
}

func TestDedicatedNodePoolConfigurationIsRequired(t *testing.T) {
	config := testConfig()
	config.RuntimeNodeSelectorValue = ""
	if config.Validate() == nil {
		t.Fatal("empty Runtime node selector was accepted")
	}
	config = testConfig()
	config.RuntimeTolerationValue = ""
	if config.Validate() == nil {
		t.Fatal("empty Runtime node toleration was accepted")
	}
}

func testConfig() Config {
	return Config{
		Namespace: "praxis-runtimes", ServiceAccountName: "praxis-runtime", StorageClassName: "encrypted-rwo", RuntimeClassName: "praxis-runtime",
		RuntimeNodeSelectorKey: "praxis.io/runtime-isolation", RuntimeNodeSelectorValue: "dedicated",
		RuntimeTolerationKey: "praxis.io/runtime-isolation", RuntimeTolerationValue: "dedicated",
		PodSecurityVersion: "v1.37", SecurityProfileRevision: "restricted-v1", NetworkPolicyRevision: "egress-v1", EphemeralStorageBytes: 2 << 30,
		ControlPeer:           PeerSelector{NamespaceLabels: map[string]string{"kubernetes.io/metadata.name": "praxis-system"}, PodLabels: map[string]string{"app.kubernetes.io/name": "praxis-control"}},
		RuntimeGatewayPeer:    PeerSelector{NamespaceLabels: map[string]string{"kubernetes.io/metadata.name": "praxis-runtimes"}, PodLabels: map[string]string{"app": "praxis-runtime-gateway"}},
		EgressGatewayPeer:     PeerSelector{NamespaceLabels: map[string]string{"kubernetes.io/metadata.name": "praxis-system"}, PodLabels: map[string]string{"app.kubernetes.io/name": "praxis-egress"}},
		DNSPeer:               PeerSelector{NamespaceLabels: map[string]string{"kubernetes.io/metadata.name": "kube-system"}, PodLabels: map[string]string{"k8s-app": "kube-dns"}},
		EgressPolicyConfigMap: "praxis-runtime-egress-policy",
		EgressDestinations:    []string{"api.openai.com"},
	}
}

func testSpec(runtimeID string) domain.RuntimeSpec {
	return domain.RuntimeSpec{
		TenantID: "tenant-a", RuntimeID: domain.RuntimeID(runtimeID), OwnerKey: "owner-a", Driver: domain.DriverKubernetes,
		Image:                   domain.Image{Reference: "registry.example.test/praxis/runtime", Digest: "sha256:" + strings.Repeat("a", 64)},
		Resources:               domain.ResourceProfile{CPUCount: 2, MemoryBytes: 4 << 30, VolumeBytes: 20 << 30, PIDLimit: 1024, IdleTimeout: 30 * time.Minute, ReadOnlyRootFS: true},
		SecurityProfileRevision: "restricted-v1", NetworkPolicyRevision: "egress-v1", FencingRevision: 7,
	}
}
