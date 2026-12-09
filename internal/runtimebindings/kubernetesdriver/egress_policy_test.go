package kubernetesdriver

import (
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestBuildEgressPolicyBindsOnlyReadyManagedRuntimeNetworkIdentity(t *testing.T) {
	pod := readyRuntimePod(t, "runtime-a", "10.42.0.7")
	now := time.Date(2026, 12, 9, 13, 2, 10, 0, time.UTC)

	document, err := buildEgressPolicyDocument([]corev1.Pod{pod}, []string{"api.openai.com"}, now)
	if err != nil {
		t.Fatal(err)
	}
	if document.Version != 1 || len(document.Runtimes) != 1 {
		t.Fatalf("unexpected document: %+v", document)
	}
	policy := document.Runtimes[0]
	if policy.RuntimeID != pod.Labels[labelRuntimeScope] || len(policy.SourceIPs) != 1 || policy.SourceIPs[0] != "10.42.0.7" ||
		policy.IssuedAtUnixMillis != now.Truncate(5*time.Minute).UnixMilli() || policy.ExpiresAtUnixMillis != now.Truncate(5*time.Minute).Add(10*time.Minute).UnixMilli() ||
		len(policy.Destinations) != 1 || policy.Destinations[0] != (egressDestination{Host: "api.openai.com", Port: 443}) {
		t.Fatalf("Runtime egress capability is not exactly scoped: %+v", policy)
	}
}

func TestBuildEgressPolicyRejectsSharedPodAddress(t *testing.T) {
	first := readyRuntimePod(t, "runtime-a", "10.42.0.7")
	second := readyRuntimePod(t, "runtime-b", "10.42.0.7")
	if _, err := buildEgressPolicyDocument([]corev1.Pod{first, second}, []string{"api.openai.com"}, time.Now().UTC()); err == nil {
		t.Fatal("shared Runtime Pod address was accepted")
	}
}

func TestBuildEgressPolicyRejectsRuntimeSecurityDrift(t *testing.T) {
	pod := readyRuntimePod(t, "runtime-a", "10.42.0.7")
	pod.Spec.Volumes = append(pod.Spec.Volumes, corev1.Volume{
		Name: "cloud-credential", VolumeSource: corev1.VolumeSource{Secret: &corev1.SecretVolumeSource{SecretName: "cloud"}},
	})
	if _, err := buildEgressPolicyDocument([]corev1.Pod{pod}, []string{"api.openai.com"}, time.Now().UTC()); err == nil {
		t.Fatal("Runtime Pod credential drift was accepted")
	}
}

func readyRuntimePod(t *testing.T, runtimeID, address string) corev1.Pod {
	t.Helper()
	spec := testSpec(runtimeID)
	names, err := namesFor(spec.Identity())
	if err != nil {
		t.Fatal(err)
	}
	pod, err := buildRuntimePod(testConfig(), spec, names)
	if err != nil {
		t.Fatal(err)
	}
	pod.CreationTimestamp = metav1.NewTime(time.Now().UTC())
	pod.Status.Phase = corev1.PodRunning
	pod.Status.PodIPs = []corev1.PodIP{{IP: address}}
	pod.Status.Conditions = []corev1.PodCondition{{Type: corev1.PodReady, Status: corev1.ConditionTrue}}
	if len(pod.Labels[labelRuntimeScope]) != 64 || strings.Trim(pod.Labels[labelRuntimeScope], "0123456789abcdef") != "" {
		t.Fatal("test Runtime scope is not opaque")
	}
	return *pod
}
