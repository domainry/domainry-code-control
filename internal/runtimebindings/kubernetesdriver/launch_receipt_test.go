package kubernetesdriver

import (
	"context"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/kubernetes/fake"
)

func TestKubernetesLaunchReceiptUsesAPIServerResourceIdentities(t *testing.T) {
	config := testConfig()
	spec := testSpec("runtime-a")
	names, err := namesFor(spec.Identity())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 10, 2, 3, 4, 0, time.UTC)
	startedAt := metav1.NewTime(now.Add(-time.Minute))
	pod, err := buildRuntimePod(config, spec, names)
	if err != nil {
		t.Fatal(err)
	}
	pod.UID = types.UID("11111111-1111-1111-1111-111111111111")
	pod.CreationTimestamp = metav1.NewTime(now.Add(-2 * time.Minute))
	pod.Status.Phase = corev1.PodRunning
	pod.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}
	pod.Status.ContainerStatuses = []corev1.ContainerStatus{{Name: runtimeContainerName, State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{StartedAt: startedAt}}}}
	claim := buildOwnerVolume(config, spec, names)
	claim.UID = types.UID("22222222-2222-2222-2222-222222222222")
	service := buildRuntimeService(config, names)
	service.UID = types.UID("33333333-3333-3333-3333-333333333333")
	policy := buildRuntimeNetworkPolicy(config, names)
	policy.UID = types.UID("44444444-4444-4444-4444-444444444444")

	cluster := fake.NewSimpleClientset(pod, claim, service, policy)
	driver := &Driver{config: config, cluster: clientSetCluster{client: cluster}, now: func() time.Time { return now }}
	observation, err := driver.observation(context.Background(), spec, pod)
	if err != nil {
		t.Fatal(err)
	}
	receipt := observation.KubernetesLaunchReceipt
	if receipt == nil || receipt.PodUID != string(pod.UID) || receipt.PersistentVolumeClaimUID != string(claim.UID) ||
		receipt.ServiceUID != string(service.UID) || receipt.NetworkPolicyUID != string(policy.UID) || !receipt.LaunchedAt.Equal(startedAt.Time) {
		t.Fatalf("Kubernetes Launch Receipt does not match API Server facts: %+v", receipt)
	}

	changed := pod.DeepCopy()
	changed.UID = ""
	if _, err := driver.observation(context.Background(), spec, changed); err == nil {
		t.Fatal("Kubernetes Runtime without an API Server Pod UID was accepted")
	}
}
