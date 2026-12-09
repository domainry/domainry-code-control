package kubernetesdriver

import (
	"errors"
	"reflect"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	apiequality "k8s.io/apimachinery/pkg/api/equality"
	apiresource "k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

const (
	baselineNetworkPolicyName = "praxis-runtime-default-deny"
	runtimeContainerName      = "runtime"
	ownerInitContainerName    = "owner-volume-init"
	ownerVolumeName           = "owner-data"
	bootstrapVolumeName       = "runtime-bootstrap"
	temporaryVolumeName       = "runtime-tmp"
	ownerInitMountPath        = "/owner"
)

func buildOwnerVolume(config Config, spec domain.RuntimeSpec, names resourceNames) *corev1.PersistentVolumeClaim {
	volumeMode := corev1.PersistentVolumeFilesystem
	storageClass := config.StorageClassName
	return &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      names.ownerVolume,
			Namespace: config.Namespace,
			Labels: map[string]string{
				labelName:       "praxis-runtime-owner-volume",
				labelComponent:  "coding-runtime-storage",
				labelManagedBy:  "praxis-control",
				labelOwnerScope: names.ownerScope,
			},
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteOnce},
			StorageClassName: &storageClass,
			VolumeMode:       &volumeMode,
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: *apiresource.NewQuantity(spec.Resources.VolumeBytes, apiresource.BinarySI),
				},
			},
		},
	}
}

func buildRuntimePod(config Config, spec domain.RuntimeSpec, names resourceNames) (*corev1.Pod, error) {
	annotations, err := runtimeAnnotations(spec)
	if err != nil {
		return nil, err
	}
	falseValue := false
	trueValue := true
	userID := RuntimeUserID
	groupID := RuntimeGroupID
	gracePeriod := int64(30)
	fsGroupChange := corev1.FSGroupChangeOnRootMismatch
	procMount := corev1.DefaultProcMount
	runtimeClass := config.RuntimeClassName
	image := spec.Image.Reference + "@" + spec.Image.Digest
	mainResources := corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:              *apiresource.NewQuantity(int64(spec.Resources.CPUCount), apiresource.DecimalSI),
			corev1.ResourceMemory:           *apiresource.NewQuantity(spec.Resources.MemoryBytes, apiresource.BinarySI),
			corev1.ResourceEphemeralStorage: *apiresource.NewQuantity(config.EphemeralStorageBytes, apiresource.BinarySI),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:              *apiresource.NewQuantity(int64(spec.Resources.CPUCount), apiresource.DecimalSI),
			corev1.ResourceMemory:           *apiresource.NewQuantity(spec.Resources.MemoryBytes, apiresource.BinarySI),
			corev1.ResourceEphemeralStorage: *apiresource.NewQuantity(config.EphemeralStorageBytes, apiresource.BinarySI),
		},
	}
	initResources := corev1.ResourceRequirements{
		Requests: corev1.ResourceList{
			corev1.ResourceCPU:              apiresource.MustParse("50m"),
			corev1.ResourceMemory:           apiresource.MustParse("32Mi"),
			corev1.ResourceEphemeralStorage: apiresource.MustParse("32Mi"),
		},
		Limits: corev1.ResourceList{
			corev1.ResourceCPU:              apiresource.MustParse("250m"),
			corev1.ResourceMemory:           apiresource.MustParse("128Mi"),
			corev1.ResourceEphemeralStorage: apiresource.MustParse("128Mi"),
		},
	}
	securityContext := func() *corev1.SecurityContext {
		return &corev1.SecurityContext{
			AllowPrivilegeEscalation: &falseValue,
			Capabilities:             &corev1.Capabilities{Drop: []corev1.Capability{"ALL"}},
			Privileged:               &falseValue,
			ProcMount:                &procMount,
			ReadOnlyRootFilesystem:   &trueValue,
			RunAsNonRoot:             &trueValue,
			RunAsUser:                &userID,
			RunAsGroup:               &groupID,
			SeccompProfile:           &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
			AppArmorProfile:          &corev1.AppArmorProfile{Type: corev1.AppArmorProfileTypeRuntimeDefault},
		}
	}
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:        names.pod,
			Namespace:   config.Namespace,
			Labels:      runtimeLabels(names),
			Annotations: annotations,
		},
		Spec: corev1.PodSpec{
			AutomountServiceAccountToken:  &falseValue,
			EnableServiceLinks:            &falseValue,
			HostIPC:                       false,
			HostNetwork:                   false,
			HostPID:                       false,
			RestartPolicy:                 corev1.RestartPolicyAlways,
			RuntimeClassName:              &runtimeClass,
			NodeSelector:                  map[string]string{config.RuntimeNodeSelectorKey: config.RuntimeNodeSelectorValue},
			ServiceAccountName:            config.ServiceAccountName,
			ShareProcessNamespace:         &falseValue,
			TerminationGracePeriodSeconds: &gracePeriod,
			Tolerations: []corev1.Toleration{{
				Key:      config.RuntimeTolerationKey,
				Operator: corev1.TolerationOpEqual,
				Value:    config.RuntimeTolerationValue,
				Effect:   corev1.TaintEffectNoSchedule,
			}},
			OS: &corev1.PodOS{Name: corev1.Linux},
			SecurityContext: &corev1.PodSecurityContext{
				RunAsNonRoot:        &trueValue,
				RunAsUser:           &userID,
				RunAsGroup:          &groupID,
				FSGroup:             &groupID,
				FSGroupChangePolicy: &fsGroupChange,
				SeccompProfile:      &corev1.SeccompProfile{Type: corev1.SeccompProfileTypeRuntimeDefault},
			},
			InitContainers: []corev1.Container{
				{
					Name:            ownerInitContainerName,
					Image:           image,
					ImagePullPolicy: corev1.PullIfNotPresent,
					Command: []string{
						"/bin/sh", "-c",
						"set -eu; umask 077; mkdir -p /owner/workspaces /owner/runtime /owner/home; chmod 0700 /owner/workspaces /owner/runtime /owner/home",
					},
					Resources:       initResources,
					SecurityContext: securityContext(),
					VolumeMounts: []corev1.VolumeMount{
						{Name: ownerVolumeName, MountPath: ownerInitMountPath},
					},
					TerminationMessagePolicy: corev1.TerminationMessageReadFile,
				},
			},
			Containers: []corev1.Container{
				{
					Name:            runtimeContainerName,
					Image:           image,
					ImagePullPolicy: corev1.PullIfNotPresent,
					Env: []corev1.EnvVar{
						{Name: "HOME", Value: OwnerHomePath},
						{Name: "GOOSE_PATH_ROOT", Value: OwnerRuntimePath + "/goose"},
						{Name: "HTTPS_PROXY", Value: "http://praxis-egress:32100"},
						{Name: "NO_PROXY", Value: "127.0.0.1,localhost"},
						{Name: "PRAXIS_RUNTIME_BOOTSTRAP_PATH", Value: BootstrapFilePath},
						{Name: "PRAXIS_WORKSPACES_ROOT", Value: WorkspacesPath},
						{Name: "XDG_CONFIG_HOME", Value: OwnerRuntimePath + "/config"},
						{Name: "XDG_DATA_HOME", Value: OwnerRuntimePath + "/data"},
						{Name: "https_proxy", Value: "http://praxis-egress:32100"},
						{Name: "no_proxy", Value: "127.0.0.1,localhost"},
					},
					Ports: []corev1.ContainerPort{{Name: "http", ContainerPort: RuntimePort, Protocol: corev1.ProtocolTCP}},
					ReadinessProbe: &corev1.Probe{
						ProbeHandler:        corev1.ProbeHandler{HTTPGet: &corev1.HTTPGetAction{Path: "/health", Port: intstr.FromString("http"), Scheme: corev1.URISchemeHTTP}},
						PeriodSeconds:       5,
						TimeoutSeconds:      2,
						FailureThreshold:    3,
						SuccessThreshold:    1,
						InitialDelaySeconds: 0,
					},
					LivenessProbe: &corev1.Probe{
						ProbeHandler:     corev1.ProbeHandler{HTTPGet: &corev1.HTTPGetAction{Path: "/health", Port: intstr.FromString("http"), Scheme: corev1.URISchemeHTTP}},
						PeriodSeconds:    10,
						TimeoutSeconds:   2,
						FailureThreshold: 3,
					},
					StartupProbe: &corev1.Probe{
						ProbeHandler:     corev1.ProbeHandler{HTTPGet: &corev1.HTTPGetAction{Path: "/health", Port: intstr.FromString("http"), Scheme: corev1.URISchemeHTTP}},
						PeriodSeconds:    2,
						TimeoutSeconds:   1,
						FailureThreshold: 60,
					},
					Resources:       mainResources,
					SecurityContext: securityContext(),
					VolumeMounts: []corev1.VolumeMount{
						{Name: ownerVolumeName, MountPath: WorkspacesPath, SubPath: "workspaces"},
						{Name: ownerVolumeName, MountPath: OwnerRuntimePath, SubPath: "runtime"},
						{Name: ownerVolumeName, MountPath: OwnerHomePath, SubPath: "home"},
						{Name: bootstrapVolumeName, MountPath: BootstrapMountPath},
						{Name: temporaryVolumeName, MountPath: "/tmp"},
					},
					TerminationMessagePolicy: corev1.TerminationMessageReadFile,
				},
			},
			Volumes: []corev1.Volume{
				{Name: ownerVolumeName, VolumeSource: corev1.VolumeSource{PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{ClaimName: names.ownerVolume}}},
				{Name: bootstrapVolumeName, VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{Medium: corev1.StorageMediumMemory, SizeLimit: apiresource.NewQuantity(128<<10, apiresource.BinarySI)}}},
				{Name: temporaryVolumeName, VolumeSource: corev1.VolumeSource{EmptyDir: &corev1.EmptyDirVolumeSource{Medium: corev1.StorageMediumMemory, SizeLimit: apiresource.NewQuantity(config.EphemeralStorageBytes, apiresource.BinarySI)}}},
			},
		},
	}, nil
}

func buildRuntimeService(config Config, names resourceNames) *corev1.Service {
	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{Name: names.service, Namespace: config.Namespace, Labels: runtimeLabels(names)},
		Spec: corev1.ServiceSpec{
			Type:     corev1.ServiceTypeClusterIP,
			Selector: map[string]string{labelInstance: names.instance},
			Ports: []corev1.ServicePort{
				{Name: "http", Protocol: corev1.ProtocolTCP, Port: RuntimePort, TargetPort: intstr.FromString("http")},
			},
			PublishNotReadyAddresses: false,
		},
	}
}

func buildBaselineNetworkPolicy(config Config) *networkingv1.NetworkPolicy {
	return &networkingv1.NetworkPolicy{
		ObjectMeta: metav1.ObjectMeta{
			Name: baselineNetworkPolicyName, Namespace: config.Namespace,
			Labels: map[string]string{labelName: "praxis-runtime-default-deny", labelManagedBy: "praxis-control"},
		},
		Spec: networkingv1.NetworkPolicySpec{
			PodSelector: metav1.LabelSelector{MatchLabels: map[string]string{labelName: "praxis-runtime"}},
			PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress, networkingv1.PolicyTypeEgress},
		},
	}
}

func buildRuntimeNetworkPolicy(config Config, names resourceNames) *networkingv1.NetworkPolicy {
	tcp := corev1.ProtocolTCP
	udp := corev1.ProtocolUDP
	runtimePort := intstr.FromInt32(RuntimePort)
	egressPort := intstr.FromInt32(EgressProxyPort)
	dnsPort := intstr.FromInt32(53)
	peer := func(selector PeerSelector) networkingv1.NetworkPolicyPeer {
		return networkingv1.NetworkPolicyPeer{
			NamespaceSelector: &metav1.LabelSelector{MatchLabels: copyLabels(selector.NamespaceLabels)},
			PodSelector:       &metav1.LabelSelector{MatchLabels: copyLabels(selector.PodLabels)},
		}
	}
	return &networkingv1.NetworkPolicy{
		ObjectMeta: metav1.ObjectMeta{Name: names.networkPolicy, Namespace: config.Namespace, Labels: runtimeLabels(names)},
		Spec: networkingv1.NetworkPolicySpec{
			PodSelector: metav1.LabelSelector{MatchLabels: map[string]string{labelInstance: names.instance}},
			PolicyTypes: []networkingv1.PolicyType{networkingv1.PolicyTypeIngress, networkingv1.PolicyTypeEgress},
			Ingress: []networkingv1.NetworkPolicyIngressRule{
				{From: []networkingv1.NetworkPolicyPeer{peer(config.ControlPeer), peer(config.RuntimeGatewayPeer)}, Ports: []networkingv1.NetworkPolicyPort{{Protocol: &tcp, Port: &runtimePort}}},
			},
			Egress: []networkingv1.NetworkPolicyEgressRule{
				{To: []networkingv1.NetworkPolicyPeer{peer(config.DNSPeer)}, Ports: []networkingv1.NetworkPolicyPort{{Protocol: &udp, Port: &dnsPort}, {Protocol: &tcp, Port: &dnsPort}}},
				{To: []networkingv1.NetworkPolicyPeer{peer(config.EgressGatewayPeer)}, Ports: []networkingv1.NetworkPolicyPort{{Protocol: &tcp, Port: &egressPort}}},
			},
		},
	}
}

func validateOwnerVolume(actual, desired *corev1.PersistentVolumeClaim) error {
	if !requiredMetadataMatches(actual.ObjectMeta, desired.ObjectMeta) || actual.Spec.StorageClassName == nil || desired.Spec.StorageClassName == nil ||
		*actual.Spec.StorageClassName != *desired.Spec.StorageClassName || actual.Spec.VolumeMode == nil || *actual.Spec.VolumeMode != corev1.PersistentVolumeFilesystem ||
		!reflect.DeepEqual(actual.Spec.AccessModes, desired.Spec.AccessModes) || actual.Spec.Resources.Requests.Storage().Cmp(*desired.Spec.Resources.Requests.Storage()) != 0 {
		return domain.ErrObservationDrift
	}
	return nil
}

func validateRuntimePod(actual, desired *corev1.Pod) error {
	if !requiredMetadataMatches(actual.ObjectMeta, desired.ObjectMeta) || len(actual.Spec.Containers) != 1 || len(actual.Spec.InitContainers) != 1 ||
		len(actual.Spec.Volumes) != 3 || actual.Spec.HostNetwork || actual.Spec.HostPID || actual.Spec.HostIPC || len(actual.Spec.HostAliases) != 0 ||
		actual.Spec.AutomountServiceAccountToken == nil || *actual.Spec.AutomountServiceAccountToken || actual.Spec.ShareProcessNamespace == nil || *actual.Spec.ShareProcessNamespace ||
		!apiequality.Semantic.DeepDerivative(desired.Spec, actual.Spec) {
		return domain.ErrObservationDrift
	}
	for _, volume := range actual.Spec.Volumes {
		if volume.HostPath != nil || volume.Secret != nil || volume.Projected != nil || volume.ConfigMap != nil || volume.DownwardAPI != nil {
			return domain.ErrObservationDrift
		}
	}
	for _, container := range append(append([]corev1.Container{}, actual.Spec.InitContainers...), actual.Spec.Containers...) {
		if len(container.EnvFrom) != 0 || len(container.VolumeDevices) != 0 || container.SecurityContext == nil ||
			container.SecurityContext.Privileged == nil || *container.SecurityContext.Privileged ||
			container.SecurityContext.AllowPrivilegeEscalation == nil || *container.SecurityContext.AllowPrivilegeEscalation ||
			container.SecurityContext.ReadOnlyRootFilesystem == nil || !*container.SecurityContext.ReadOnlyRootFilesystem ||
			container.SecurityContext.RunAsNonRoot == nil || !*container.SecurityContext.RunAsNonRoot {
			return domain.ErrObservationDrift
		}
		for _, environment := range container.Env {
			if environment.ValueFrom != nil {
				return domain.ErrObservationDrift
			}
		}
	}
	return nil
}

func validateRuntimeService(actual, desired *corev1.Service) error {
	if !requiredMetadataMatches(actual.ObjectMeta, desired.ObjectMeta) || actual.Spec.Type != corev1.ServiceTypeClusterIP ||
		len(actual.Spec.ExternalIPs) != 0 || len(actual.Spec.LoadBalancerSourceRanges) != 0 || actual.Spec.ExternalName != "" ||
		!reflect.DeepEqual(actual.Spec.Selector, desired.Spec.Selector) || !apiequality.Semantic.DeepDerivative(desired.Spec.Ports, actual.Spec.Ports) {
		return domain.ErrObservationDrift
	}
	for _, port := range actual.Spec.Ports {
		if port.NodePort != 0 {
			return domain.ErrObservationDrift
		}
	}
	return nil
}

func validateNetworkPolicy(actual, desired *networkingv1.NetworkPolicy) error {
	if !requiredMetadataMatches(actual.ObjectMeta, desired.ObjectMeta) || !apiequality.Semantic.DeepDerivative(desired.Spec, actual.Spec) {
		return domain.ErrObservationDrift
	}
	return nil
}

func requiredMetadataMatches(actual, desired metav1.ObjectMeta) bool {
	if actual.Name != desired.Name || actual.Namespace != desired.Namespace {
		return false
	}
	for key, value := range desired.Labels {
		if actual.Labels[key] != value {
			return false
		}
	}
	for key, value := range desired.Annotations {
		if actual.Annotations[key] != value {
			return false
		}
	}
	return true
}

func validateRuntimeNamespace(namespace *corev1.Namespace, config Config) error {
	if namespace == nil || namespace.Name != config.Namespace || namespace.Labels["pod-security.kubernetes.io/enforce"] != "restricted" ||
		namespace.Labels["pod-security.kubernetes.io/enforce-version"] != config.PodSecurityVersion {
		return errors.New("Kubernetes Runtime namespace does not enforce the configured Restricted Pod Security version")
	}
	return nil
}

func validateRuntimeServiceAccount(account *corev1.ServiceAccount, config Config) error {
	if account == nil || account.Namespace != config.Namespace || account.Name != config.ServiceAccountName ||
		account.AutomountServiceAccountToken == nil || *account.AutomountServiceAccountToken || len(account.Secrets) != 0 ||
		len(account.ImagePullSecrets) != 0 || len(account.Annotations) != 0 {
		return errors.New("Kubernetes Runtime ServiceAccount must disable token automount and legacy token references")
	}
	return nil
}
