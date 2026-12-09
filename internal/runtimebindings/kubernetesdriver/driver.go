package kubernetesdriver

import (
	"context"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ handlers.RuntimeDriver = (*Driver)(nil)

type Driver struct {
	config   Config
	cluster  clusterClient
	executor bootstrapExecutor
	now      func() time.Time
}

func OpenInCluster(config Config) (*Driver, error) {
	cluster, executor, err := inClusterClients()
	if err != nil {
		return nil, err
	}
	return newDriver(config, cluster, executor, time.Now)
}

func newDriver(config Config, cluster clusterClient, executor bootstrapExecutor, now func() time.Time) (*Driver, error) {
	if config.Validate() != nil || cluster == nil || executor == nil || now == nil {
		return nil, errors.New("Kubernetes Runtime Driver dependencies are invalid")
	}
	return &Driver{config: config, cluster: cluster, executor: executor, now: now}, nil
}

func (driver *Driver) Provision(ctx context.Context, request handlers.ProvisionRequest) (domain.Observation, error) {
	if driver == nil || ctx == nil || request.Bootstrap == nil || driver.validateSpec(request.Spec) != nil {
		discardBootstrap(request.Bootstrap)
		return domain.Observation{}, domain.ErrInvalid
	}
	names, err := namesFor(request.Spec.Identity())
	if err != nil {
		discardBootstrap(request.Bootstrap)
		return domain.Observation{}, err
	}
	if err := driver.validateClusterBoundary(ctx); err != nil {
		discardBootstrap(request.Bootstrap)
		return domain.Observation{}, err
	}
	if err := driver.ensureBaselinePolicy(ctx); err != nil {
		discardBootstrap(request.Bootstrap)
		return domain.Observation{}, err
	}
	if err := driver.ensureOwnerVolume(ctx, request.Spec, names); err != nil {
		discardBootstrap(request.Bootstrap)
		return domain.Observation{}, err
	}
	if err := driver.ensureRuntimeNetworkPolicy(ctx, names); err != nil {
		discardBootstrap(request.Bootstrap)
		return domain.Observation{}, err
	}
	if err := driver.ensureRuntimeService(ctx, names); err != nil {
		discardBootstrap(request.Bootstrap)
		return domain.Observation{}, err
	}
	desiredPod, err := buildRuntimePod(driver.config, request.Spec, names)
	if err != nil {
		discardBootstrap(request.Bootstrap)
		return domain.Observation{}, err
	}
	pod, err := driver.cluster.CreatePod(ctx, driver.config.Namespace, desiredPod)
	if apierrors.IsAlreadyExists(err) {
		pod, err = driver.cluster.GetPod(ctx, driver.config.Namespace, names.pod)
		if err == nil {
			err = validateRuntimePod(pod, desiredPod)
		}
		discardBootstrap(request.Bootstrap)
		if err != nil {
			return domain.Observation{}, normalizeKubernetesError(err)
		}
		return driver.observation(ctx, request.Spec, pod)
	}
	if err != nil {
		discardBootstrap(request.Bootstrap)
		driver.cleanupProvision(context.Background(), names)
		return domain.Observation{}, normalizeKubernetesError(err)
	}
	if err := validateRuntimePod(pod, desiredPod); err != nil {
		discardBootstrap(request.Bootstrap)
		driver.cleanupProvision(context.Background(), names)
		return domain.Observation{}, err
	}
	if _, err := driver.waitForPod(ctx, names.pod, podContainerRunning); err != nil {
		discardBootstrap(request.Bootstrap)
		driver.cleanupProvision(context.Background(), names)
		return domain.Observation{}, err
	}
	deliveryError := request.Bootstrap.Deliver(ctx, func(payload []byte) error {
		return driver.executor.Deliver(ctx, driver.config.Namespace, names.pod, runtimeContainerName, payload)
	})
	if deliveryError != nil {
		driver.cleanupProvision(context.Background(), names)
		return domain.Observation{}, errors.New("Kubernetes Runtime bootstrap could not be delivered")
	}
	ready, err := driver.waitForPod(ctx, names.pod, podReady)
	if err != nil {
		driver.cleanupProvision(context.Background(), names)
		return domain.Observation{}, err
	}
	if err := validateRuntimePod(ready, desiredPod); err != nil {
		driver.cleanupProvision(context.Background(), names)
		return domain.Observation{}, err
	}
	if err := driver.reconcileEgressPolicy(ctx); err != nil {
		driver.cleanupProvision(context.Background(), names)
		return domain.Observation{}, err
	}
	return driver.observation(ctx, request.Spec, ready)
}

func (driver *Driver) Stop(ctx context.Context, identity domain.Identity) (domain.Observation, error) {
	if driver == nil || ctx == nil || identity.Validate() != nil {
		return domain.Observation{}, domain.ErrInvalid
	}
	names, err := namesFor(identity)
	if err != nil {
		return domain.Observation{}, err
	}
	pod, err := driver.cluster.GetPod(ctx, driver.config.Namespace, names.pod)
	if apierrors.IsNotFound(err) {
		return domain.Observation{}, handlers.ErrRuntimeNotFound
	}
	if err != nil {
		return domain.Observation{}, normalizeKubernetesError(err)
	}
	if err := validateObservedPodSafety(pod, driver.config); err != nil {
		return domain.Observation{}, err
	}
	if err := driver.deleteRuntimeResources(ctx, names); err != nil {
		return domain.Observation{}, err
	}
	if err := driver.waitForPodDeletion(ctx, names.pod); err != nil {
		return domain.Observation{}, err
	}
	if err := driver.reconcileEgressPolicy(ctx); err != nil {
		return domain.Observation{}, err
	}
	return driver.stoppedObservation(identity, pod)
}

func (driver *Driver) Remove(ctx context.Context, identity domain.Identity) error {
	if driver == nil || ctx == nil || identity.Validate() != nil {
		return domain.ErrInvalid
	}
	names, err := namesFor(identity)
	if err != nil {
		return err
	}
	if err := driver.deleteRuntimeResources(ctx, names); err != nil {
		return err
	}
	if err := driver.waitForPodDeletion(ctx, names.pod); err != nil {
		return err
	}
	return driver.reconcileEgressPolicy(ctx)
}

func (driver *Driver) Inspect(ctx context.Context, spec domain.RuntimeSpec) (domain.Observation, error) {
	if driver == nil || ctx == nil || driver.validateSpec(spec) != nil {
		return domain.Observation{}, domain.ErrInvalid
	}
	names, err := namesFor(spec.Identity())
	if err != nil {
		return domain.Observation{}, err
	}
	pod, err := driver.cluster.GetPod(ctx, driver.config.Namespace, names.pod)
	if apierrors.IsNotFound(err) {
		return domain.Observation{}, handlers.ErrRuntimeNotFound
	}
	if err != nil {
		return domain.Observation{}, normalizeKubernetesError(err)
	}
	desired, err := buildRuntimePod(driver.config, spec, names)
	if err != nil || validateRuntimePod(pod, desired) != nil {
		return domain.Observation{}, domain.ErrObservationDrift
	}
	if err := driver.reconcileEgressPolicy(ctx); err != nil {
		return domain.Observation{}, err
	}
	return driver.observation(ctx, spec, pod)
}

func (driver *Driver) validateSpec(spec domain.RuntimeSpec) error {
	if spec.Validate() != nil || spec.Driver != domain.DriverKubernetes || spec.NodeID != "" ||
		spec.SecurityProfileRevision != driver.config.SecurityProfileRevision || spec.NetworkPolicyRevision != driver.config.NetworkPolicyRevision {
		return domain.ErrInvalid
	}
	return nil
}

func (driver *Driver) validateClusterBoundary(ctx context.Context) error {
	namespace, err := driver.cluster.GetNamespace(ctx, driver.config.Namespace)
	if err != nil {
		return normalizeKubernetesError(err)
	}
	if err := validateRuntimeNamespace(namespace, driver.config); err != nil {
		return err
	}
	account, err := driver.cluster.GetServiceAccount(ctx, driver.config.Namespace, driver.config.ServiceAccountName)
	if err != nil {
		return normalizeKubernetesError(err)
	}
	return validateRuntimeServiceAccount(account, driver.config)
}

func (driver *Driver) ensureBaselinePolicy(ctx context.Context) error {
	desired := buildBaselineNetworkPolicy(driver.config)
	actual, err := driver.cluster.GetNetworkPolicy(ctx, driver.config.Namespace, desired.Name)
	if apierrors.IsNotFound(err) {
		actual, err = driver.cluster.CreateNetworkPolicy(ctx, driver.config.Namespace, desired)
	}
	if err != nil {
		return normalizeKubernetesError(err)
	}
	return validateNetworkPolicy(actual, desired)
}

func (driver *Driver) ensureOwnerVolume(ctx context.Context, spec domain.RuntimeSpec, names resourceNames) error {
	desired := buildOwnerVolume(driver.config, spec, names)
	actual, err := driver.cluster.GetPersistentVolumeClaim(ctx, driver.config.Namespace, desired.Name)
	if apierrors.IsNotFound(err) {
		actual, err = driver.cluster.CreatePersistentVolumeClaim(ctx, driver.config.Namespace, desired)
	}
	if err != nil {
		return normalizeKubernetesError(err)
	}
	return validateOwnerVolume(actual, desired)
}

func (driver *Driver) ensureRuntimeService(ctx context.Context, names resourceNames) error {
	desired := buildRuntimeService(driver.config, names)
	actual, err := driver.cluster.GetService(ctx, driver.config.Namespace, desired.Name)
	if apierrors.IsNotFound(err) {
		actual, err = driver.cluster.CreateService(ctx, driver.config.Namespace, desired)
	}
	if err != nil {
		return normalizeKubernetesError(err)
	}
	return validateRuntimeService(actual, desired)
}

func (driver *Driver) ensureRuntimeNetworkPolicy(ctx context.Context, names resourceNames) error {
	desired := buildRuntimeNetworkPolicy(driver.config, names)
	actual, err := driver.cluster.GetNetworkPolicy(ctx, driver.config.Namespace, desired.Name)
	if apierrors.IsNotFound(err) {
		actual, err = driver.cluster.CreateNetworkPolicy(ctx, driver.config.Namespace, desired)
	}
	if err != nil {
		return normalizeKubernetesError(err)
	}
	return validateNetworkPolicy(actual, desired)
}

func (driver *Driver) observation(ctx context.Context, spec domain.RuntimeSpec, pod *corev1.Pod) (domain.Observation, error) {
	identity := spec.Identity()
	names, err := namesFor(identity)
	if err != nil || pod == nil || pod.Namespace != driver.config.Namespace || pod.Name != names.pod ||
		pod.Labels[labelOwnerScope] != names.ownerScope || pod.Labels[labelRuntimeScope] != names.runtimeScope ||
		pod.Annotations[annotationFencing] != strconv.FormatUint(identity.FencingRevision, 10) ||
		pod.Annotations[annotationSecurity] != driver.config.SecurityProfileRevision ||
		pod.Annotations[annotationNetwork] != driver.config.NetworkPolicyRevision || len(pod.Spec.Containers) != 1 ||
		!strings.HasSuffix(pod.Spec.Containers[0].Image, "@"+pod.Annotations[annotationImage]) {
		return domain.Observation{}, domain.ErrObservationDrift
	}
	if err := validateObservedPodSafety(pod, driver.config); err != nil {
		return domain.Observation{}, err
	}
	observedAt := driver.now().UTC()
	state := observedPodState(pod, observedAt)
	endpoint := ""
	if state == domain.StateReady {
		endpoint = "http://" + names.service + "." + driver.config.Namespace + ".svc:" + strconv.FormatInt(int64(RuntimePort), 10)
	}
	observation := domain.Observation{
		TenantID:                identity.TenantID,
		RuntimeID:               identity.RuntimeID,
		OwnerKey:                identity.OwnerKey,
		Driver:                  domain.DriverKubernetes,
		ImageDigest:             pod.Annotations[annotationImage],
		SecurityProfileRevision: pod.Annotations[annotationSecurity],
		NetworkPolicyRevision:   pod.Annotations[annotationNetwork],
		FencingRevision:         identity.FencingRevision,
		State:                   state,
		Endpoint:                endpoint,
		ObservedAt:              observedAt,
	}
	if state == domain.StateReady {
		receipt, err := driver.kubernetesLaunchReceipt(ctx, spec, pod, names, observedAt)
		if err != nil {
			return domain.Observation{}, err
		}
		observation.KubernetesLaunchReceipt = &receipt
	}
	if observation.Validate() != nil {
		return domain.Observation{}, domain.ErrObservationDrift
	}
	return observation, nil
}

func (driver *Driver) kubernetesLaunchReceipt(
	ctx context.Context,
	spec domain.RuntimeSpec,
	pod *corev1.Pod,
	names resourceNames,
	observedAt time.Time,
) (domain.KubernetesLaunchReceipt, error) {
	claim, err := driver.cluster.GetPersistentVolumeClaim(ctx, driver.config.Namespace, names.ownerVolume)
	if err != nil {
		return domain.KubernetesLaunchReceipt{}, normalizeKubernetesError(err)
	}
	if claim == nil {
		return domain.KubernetesLaunchReceipt{}, domain.ErrObservationDrift
	}
	if err := validateOwnerVolume(claim, buildOwnerVolume(driver.config, spec, names)); err != nil {
		return domain.KubernetesLaunchReceipt{}, err
	}
	service, err := driver.cluster.GetService(ctx, driver.config.Namespace, names.service)
	if err != nil {
		return domain.KubernetesLaunchReceipt{}, normalizeKubernetesError(err)
	}
	if service == nil {
		return domain.KubernetesLaunchReceipt{}, domain.ErrObservationDrift
	}
	if err := validateRuntimeService(service, buildRuntimeService(driver.config, names)); err != nil {
		return domain.KubernetesLaunchReceipt{}, err
	}
	policy, err := driver.cluster.GetNetworkPolicy(ctx, driver.config.Namespace, names.networkPolicy)
	if err != nil {
		return domain.KubernetesLaunchReceipt{}, normalizeKubernetesError(err)
	}
	if policy == nil {
		return domain.KubernetesLaunchReceipt{}, domain.ErrObservationDrift
	}
	if err := validateNetworkPolicy(policy, buildRuntimeNetworkPolicy(driver.config, names)); err != nil {
		return domain.KubernetesLaunchReceipt{}, err
	}
	launchedAt := time.Time{}
	for _, status := range pod.Status.ContainerStatuses {
		if status.Name == runtimeContainerName && status.State.Running != nil {
			launchedAt = status.State.Running.StartedAt.Time.UTC()
			break
		}
	}
	receipt := domain.KubernetesLaunchReceipt{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, ImageDigest: spec.Image.Digest,
		SecurityProfileRevision: spec.SecurityProfileRevision, NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingRevision: spec.FencingRevision,
		PodUID: string(pod.UID), PersistentVolumeClaimUID: string(claim.UID), ServiceUID: string(service.UID), NetworkPolicyUID: string(policy.UID),
		LaunchedAt: launchedAt, ObservedAt: observedAt,
	}
	if receipt.Validate() != nil {
		return domain.KubernetesLaunchReceipt{}, domain.ErrObservationDrift
	}
	return receipt, nil
}

func (driver *Driver) stoppedObservation(identity domain.Identity, pod *corev1.Pod) (domain.Observation, error) {
	names, err := namesFor(identity)
	if err != nil || pod == nil || pod.Namespace != driver.config.Namespace || pod.Name != names.pod ||
		pod.Labels[labelOwnerScope] != names.ownerScope || pod.Labels[labelRuntimeScope] != names.runtimeScope ||
		pod.Annotations[annotationFencing] != strconv.FormatUint(identity.FencingRevision, 10) {
		return domain.Observation{}, domain.ErrObservationDrift
	}
	value := domain.Observation{
		TenantID: identity.TenantID, RuntimeID: identity.RuntimeID, OwnerKey: identity.OwnerKey, Driver: domain.DriverKubernetes,
		ImageDigest: pod.Annotations[annotationImage], SecurityProfileRevision: pod.Annotations[annotationSecurity],
		NetworkPolicyRevision: pod.Annotations[annotationNetwork], FencingRevision: identity.FencingRevision,
		State: domain.StateStopped, ObservedAt: driver.now().UTC(),
	}
	if value.Validate() != nil {
		return domain.Observation{}, domain.ErrObservationDrift
	}
	return value, nil
}

func validateObservedPodSafety(pod *corev1.Pod, config Config) error {
	if pod.Spec.HostNetwork || pod.Spec.HostPID || pod.Spec.HostIPC || len(pod.Spec.HostAliases) != 0 ||
		pod.Spec.AutomountServiceAccountToken == nil || *pod.Spec.AutomountServiceAccountToken ||
		pod.Spec.ShareProcessNamespace == nil || *pod.Spec.ShareProcessNamespace || len(pod.Spec.Containers) != 1 || len(pod.Spec.InitContainers) != 1 || len(pod.Spec.Volumes) != 3 ||
		pod.Spec.EnableServiceLinks == nil || *pod.Spec.EnableServiceLinks || pod.Spec.ServiceAccountName != config.ServiceAccountName ||
		pod.Spec.RuntimeClassName == nil || *pod.Spec.RuntimeClassName != config.RuntimeClassName ||
		!reflect.DeepEqual(pod.Spec.NodeSelector, map[string]string{config.RuntimeNodeSelectorKey: config.RuntimeNodeSelectorValue}) ||
		!reflect.DeepEqual(pod.Spec.Tolerations, []corev1.Toleration{{Key: config.RuntimeTolerationKey, Operator: corev1.TolerationOpEqual, Value: config.RuntimeTolerationValue, Effect: corev1.TaintEffectNoSchedule}}) {
		return domain.ErrObservationDrift
	}
	ownerScope := pod.Labels[labelOwnerScope]
	if pod.Labels[labelName] != "praxis-runtime" || pod.Labels[labelManagedBy] != "praxis-control" || len(ownerScope) != 64 || !lowerHexValue(ownerScope) ||
		len(pod.Labels[labelRuntimeScope]) != 64 || !lowerHexValue(pod.Labels[labelRuntimeScope]) {
		return domain.ErrObservationDrift
	}
	volumes := make(map[string]corev1.Volume, len(pod.Spec.Volumes))
	for _, volume := range pod.Spec.Volumes {
		if volume.HostPath != nil || volume.Secret != nil || volume.Projected != nil || volume.ConfigMap != nil || volume.DownwardAPI != nil {
			return domain.ErrObservationDrift
		}
		if _, duplicate := volumes[volume.Name]; duplicate {
			return domain.ErrObservationDrift
		}
		volumes[volume.Name] = volume
	}
	ownerVolume, ownerFound := volumes[ownerVolumeName]
	bootstrapVolume, bootstrapFound := volumes[bootstrapVolumeName]
	temporaryVolume, temporaryFound := volumes[temporaryVolumeName]
	if !ownerFound || ownerVolume.PersistentVolumeClaim == nil || ownerVolume.PersistentVolumeClaim.ReadOnly ||
		ownerVolume.PersistentVolumeClaim.ClaimName != "prx-owner-"+ownerScope[:32] || !bootstrapFound || bootstrapVolume.EmptyDir == nil ||
		bootstrapVolume.EmptyDir.Medium != corev1.StorageMediumMemory || !temporaryFound || temporaryVolume.EmptyDir == nil ||
		temporaryVolume.EmptyDir.Medium != corev1.StorageMediumMemory {
		return domain.ErrObservationDrift
	}
	for _, container := range append(append([]corev1.Container{}, pod.Spec.InitContainers...), pod.Spec.Containers...) {
		security := container.SecurityContext
		if security == nil || security.Privileged == nil || *security.Privileged || security.AllowPrivilegeEscalation == nil || *security.AllowPrivilegeEscalation ||
			security.ReadOnlyRootFilesystem == nil || !*security.ReadOnlyRootFilesystem || security.RunAsNonRoot == nil || !*security.RunAsNonRoot ||
			security.Capabilities == nil || !containsCapability(security.Capabilities.Drop, "ALL") || len(security.Capabilities.Add) != 0 ||
			len(container.EnvFrom) != 0 || len(container.VolumeDevices) != 0 {
			return domain.ErrObservationDrift
		}
		for _, environment := range container.Env {
			if environment.ValueFrom != nil {
				return domain.ErrObservationDrift
			}
		}
		if container.Name == runtimeContainerName {
			if validateRuntimeEnvironment(container.Env) != nil {
				return domain.ErrObservationDrift
			}
		} else if container.Name != ownerInitContainerName || len(container.Env) != 0 {
			return domain.ErrObservationDrift
		}
	}
	return nil
}

func validateRuntimeEnvironment(values []corev1.EnvVar) error {
	expected := map[string]string{
		"HOME": OwnerHomePath, "GOOSE_PATH_ROOT": OwnerRuntimePath + "/goose",
		"HTTPS_PROXY": "http://praxis-egress:32100", "NO_PROXY": "127.0.0.1,localhost",
		"PRAXIS_RUNTIME_BOOTSTRAP_PATH": BootstrapFilePath, "PRAXIS_WORKSPACES_ROOT": WorkspacesPath,
		"XDG_CONFIG_HOME": OwnerRuntimePath + "/config", "XDG_DATA_HOME": OwnerRuntimePath + "/data",
		"https_proxy": "http://praxis-egress:32100", "no_proxy": "127.0.0.1,localhost",
	}
	if len(values) != len(expected) {
		return domain.ErrObservationDrift
	}
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if value.ValueFrom != nil || expected[value.Name] != value.Value {
			return domain.ErrObservationDrift
		}
		if _, duplicate := seen[value.Name]; duplicate {
			return domain.ErrObservationDrift
		}
		seen[value.Name] = struct{}{}
	}
	return nil
}

func containsCapability(values []corev1.Capability, expected corev1.Capability) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func observedPodState(pod *corev1.Pod, now time.Time) domain.RuntimeState {
	if pod.DeletionTimestamp != nil {
		return domain.StateStopping
	}
	if !pod.CreationTimestamp.IsZero() && now.After(pod.CreationTimestamp.Time.UTC().Add(2*time.Minute)) && !podReady(pod) {
		return domain.StateFailed
	}
	switch pod.Status.Phase {
	case corev1.PodPending:
		return domain.StateProvisioning
	case corev1.PodRunning:
		if podReady(pod) {
			return domain.StateReady
		}
		return domain.StateProvisioning
	case corev1.PodSucceeded:
		return domain.StateStopped
	case corev1.PodFailed, corev1.PodUnknown:
		return domain.StateFailed
	default:
		return domain.StateFailed
	}
}

func podContainerRunning(pod *corev1.Pod) bool {
	for _, status := range pod.Status.ContainerStatuses {
		if status.Name == runtimeContainerName && status.State.Running != nil {
			return true
		}
	}
	return false
}

func podReady(pod *corev1.Pod) bool {
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady && condition.Status == corev1.ConditionTrue {
			return true
		}
	}
	return false
}

func (driver *Driver) waitForPod(ctx context.Context, name string, ready func(*corev1.Pod) bool) (*corev1.Pod, error) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		pod, err := driver.cluster.GetPod(ctx, driver.config.Namespace, name)
		if err != nil {
			return nil, normalizeKubernetesError(err)
		}
		if pod.Status.Phase == corev1.PodFailed || pod.Status.Phase == corev1.PodSucceeded {
			return nil, errors.New("Kubernetes Runtime Pod terminated before becoming ready")
		}
		if ready(pod) {
			return pod, nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}

func (driver *Driver) waitForPodDeletion(ctx context.Context, name string) error {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		_, err := driver.cluster.GetPod(ctx, driver.config.Namespace, name)
		if apierrors.IsNotFound(err) {
			return nil
		}
		if err != nil {
			return normalizeKubernetesError(err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}

func (driver *Driver) deleteRuntimeResources(ctx context.Context, names resourceNames) error {
	grace := int64(30)
	propagation := metav1.DeletePropagationForeground
	for _, operation := range []func() error{
		func() error {
			return driver.cluster.DeleteService(ctx, driver.config.Namespace, names.service, metav1.DeleteOptions{})
		},
		func() error {
			return driver.cluster.DeletePod(ctx, driver.config.Namespace, names.pod, metav1.DeleteOptions{GracePeriodSeconds: &grace, PropagationPolicy: &propagation})
		},
		func() error {
			return driver.cluster.DeleteNetworkPolicy(ctx, driver.config.Namespace, names.networkPolicy, metav1.DeleteOptions{})
		},
	} {
		if err := operation(); err != nil && !apierrors.IsNotFound(err) {
			return normalizeKubernetesError(err)
		}
	}
	return nil
}

func (driver *Driver) cleanupProvision(ctx context.Context, names resourceNames) {
	cleanupContext, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	_ = driver.deleteRuntimeResources(cleanupContext, names)
}

func discardBootstrap(bootstrap handlers.RuntimeBootstrap) {
	if bootstrap != nil {
		_ = bootstrap.Deliver(context.Background(), func(payload []byte) error { return nil })
	}
}

func normalizeKubernetesError(err error) error {
	if err == nil {
		return nil
	}
	if apierrors.IsNotFound(err) {
		return handlers.ErrRuntimeNotFound
	}
	if errors.Is(err, domain.ErrObservationDrift) || errors.Is(err, domain.ErrInvalid) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return errors.New("Kubernetes Runtime Driver operation failed")
}
