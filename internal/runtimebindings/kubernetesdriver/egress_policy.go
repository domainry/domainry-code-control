package kubernetesdriver

import (
	"context"
	"encoding/json"
	"errors"
	"net/netip"
	"sort"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const egressPolicyKey = "policy.json"

const maxEgressRuntimePolicies = 4096

type egressPolicyDocument struct {
	Version  uint32                `json:"version"`
	Runtimes []egressRuntimePolicy `json:"runtimes"`
}

type egressRuntimePolicy struct {
	RuntimeID            string              `json:"runtimeId"`
	SourceIPs            []string            `json:"sourceIps"`
	IssuedAtUnixMillis   int64               `json:"issuedAtUnixMillis"`
	ExpiresAtUnixMillis  int64               `json:"expiresAtUnixMillis"`
	MaxTunnelSeconds     uint64              `json:"maxTunnelSeconds"`
	MaxTunnelBytes       uint64              `json:"maxTunnelBytes"`
	MaxConcurrentTunnels uint32              `json:"maxConcurrentTunnels"`
	Destinations         []egressDestination `json:"destinations"`
}

type egressDestination struct {
	Host string `json:"host"`
	Port uint16 `json:"port"`
}

func (driver *Driver) reconcileEgressPolicy(ctx context.Context) error {
	pods, err := driver.cluster.ListPods(ctx, driver.config.Namespace, labelName+"=praxis-runtime,"+labelManagedBy+"=praxis-control")
	if err != nil {
		return normalizeKubernetesError(err)
	}
	document, err := buildEgressPolicyDocument(pods.Items, driver.config, driver.now())
	if err != nil {
		return err
	}
	content, err := json.Marshal(document)
	if err != nil || len(content) == 0 || len(content) > 1<<20 {
		clear(content)
		return errors.New("Kubernetes Runtime egress policy is invalid")
	}
	defer clear(content)
	desired := &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{
			Name: driver.config.EgressPolicyConfigMap, Namespace: driver.config.Namespace,
			Labels: map[string]string{labelName: "praxis-runtime-egress-policy", labelManagedBy: "praxis-control"},
		},
		Data: map[string]string{egressPolicyKey: string(content)},
	}
	actual, err := driver.cluster.GetConfigMap(ctx, driver.config.Namespace, desired.Name)
	if apierrors.IsNotFound(err) {
		return errors.New("Kubernetes Runtime egress policy ConfigMap is unavailable")
	} else if err == nil {
		if requiredMetadataMatches(actual.ObjectMeta, desired.ObjectMeta) && actual.Data[egressPolicyKey] == desired.Data[egressPolicyKey] {
			return nil
		}
		desired.ResourceVersion = actual.ResourceVersion
		actual, err = driver.cluster.UpdateConfigMap(ctx, driver.config.Namespace, desired)
	}
	if err != nil {
		return normalizeKubernetesError(err)
	}
	if !requiredMetadataMatches(actual.ObjectMeta, desired.ObjectMeta) || actual.Data[egressPolicyKey] != desired.Data[egressPolicyKey] {
		return errors.New("Kubernetes Runtime egress policy update drifted")
	}
	return driver.restartEgressGateway(ctx)
}

func buildEgressPolicyDocument(pods []corev1.Pod, config Config, current time.Time) (egressPolicyDocument, error) {
	if config.Validate() != nil || current.IsZero() || len(pods) > maxEgressRuntimePolicies {
		return egressPolicyDocument{}, errors.New("Kubernetes Runtime egress policy input is invalid")
	}
	now := current.UTC().Truncate(5 * time.Minute)
	document := egressPolicyDocument{Version: 1, Runtimes: make([]egressRuntimePolicy, 0, len(pods))}
	runtimeIDs := make(map[string]struct{}, len(pods))
	sourceIPs := make(map[string]struct{}, len(pods))
	for index := range pods {
		pod := &pods[index]
		if !podReady(pod) {
			continue
		}
		runtimeID := pod.Labels[labelRuntimeScope]
		if validateObservedPodSafety(pod, config) != nil || !lowerHexValue(runtimeID) || len(runtimeID) != 64 {
			return egressPolicyDocument{}, errors.New("Kubernetes Runtime egress source does not match the managed security boundary")
		}
		if _, duplicate := runtimeIDs[runtimeID]; duplicate {
			return egressPolicyDocument{}, errors.New("Kubernetes Runtime egress identity is duplicated")
		}
		runtimeIDs[runtimeID] = struct{}{}
		addresses := make([]string, 0, len(pod.Status.PodIPs))
		for _, value := range pod.Status.PodIPs {
			address, parseErr := netip.ParseAddr(value.IP)
			if parseErr != nil || !validRuntimePodAddress(address) {
				return egressPolicyDocument{}, errors.New("Kubernetes Runtime Pod has an invalid network identity")
			}
			canonical := address.Unmap().String()
			if _, duplicate := sourceIPs[canonical]; duplicate {
				return egressPolicyDocument{}, errors.New("Kubernetes Runtime Pod network identity is shared")
			}
			sourceIPs[canonical] = struct{}{}
			addresses = append(addresses, canonical)
		}
		if len(addresses) == 0 || len(addresses) > 8 {
			return egressPolicyDocument{}, errors.New("Kubernetes Runtime Pod has no bounded network identity")
		}
		sort.Strings(addresses)
		targets := make([]egressDestination, 0, len(config.EgressDestinations))
		for _, host := range config.EgressDestinations {
			targets = append(targets, egressDestination{Host: host, Port: 443})
		}
		document.Runtimes = append(document.Runtimes, egressRuntimePolicy{
			RuntimeID: runtimeID, SourceIPs: addresses,
			IssuedAtUnixMillis: now.UnixMilli(), ExpiresAtUnixMillis: now.Add(10 * time.Minute).UnixMilli(),
			MaxTunnelSeconds: 300, MaxTunnelBytes: 256 << 20, MaxConcurrentTunnels: 64,
			Destinations: targets,
		})
	}
	sort.Slice(document.Runtimes, func(left, right int) bool {
		return document.Runtimes[left].RuntimeID < document.Runtimes[right].RuntimeID
	})
	return document, nil
}

func (driver *Driver) restartEgressGateway(ctx context.Context) error {
	pods, err := driver.cluster.ListPods(ctx, driver.config.Namespace, "app=praxis-runtime-egress")
	if err != nil {
		return normalizeKubernetesError(err)
	}
	grace := int64(10)
	for index := range pods.Items {
		pod := &pods.Items[index]
		if pod.Labels["app"] != "praxis-runtime-egress" {
			return errors.New("Kubernetes Runtime egress gateway identity drifted")
		}
		if err := driver.cluster.DeletePod(ctx, driver.config.Namespace, pod.Name, metav1.DeleteOptions{GracePeriodSeconds: &grace}); err != nil && !apierrors.IsNotFound(err) {
			return normalizeKubernetesError(err)
		}
	}
	return nil
}

func validRuntimePodAddress(value netip.Addr) bool {
	value = value.Unmap()
	return value.IsValid() && !value.IsUnspecified() && !value.IsLoopback() && !value.IsMulticast() &&
		!value.IsLinkLocalUnicast() && !value.IsLinkLocalMulticast()
}

func lowerHexValue(value string) bool {
	if value == "" {
		return false
	}
	for _, character := range value {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return true
}
