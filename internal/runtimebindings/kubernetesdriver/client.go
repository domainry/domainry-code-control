package kubernetesdriver

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"

	corev1 "k8s.io/api/core/v1"
	networkingv1 "k8s.io/api/networking/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/remotecommand"
)

type clusterClient interface {
	GetNamespace(context.Context, string) (*corev1.Namespace, error)
	GetServiceAccount(context.Context, string, string) (*corev1.ServiceAccount, error)
	GetPod(context.Context, string, string) (*corev1.Pod, error)
	ListPods(context.Context, string, string) (*corev1.PodList, error)
	CreatePod(context.Context, string, *corev1.Pod) (*corev1.Pod, error)
	DeletePod(context.Context, string, string, metav1.DeleteOptions) error
	GetPersistentVolumeClaim(context.Context, string, string) (*corev1.PersistentVolumeClaim, error)
	CreatePersistentVolumeClaim(context.Context, string, *corev1.PersistentVolumeClaim) (*corev1.PersistentVolumeClaim, error)
	GetService(context.Context, string, string) (*corev1.Service, error)
	CreateService(context.Context, string, *corev1.Service) (*corev1.Service, error)
	DeleteService(context.Context, string, string, metav1.DeleteOptions) error
	GetNetworkPolicy(context.Context, string, string) (*networkingv1.NetworkPolicy, error)
	CreateNetworkPolicy(context.Context, string, *networkingv1.NetworkPolicy) (*networkingv1.NetworkPolicy, error)
	DeleteNetworkPolicy(context.Context, string, string, metav1.DeleteOptions) error
	GetConfigMap(context.Context, string, string) (*corev1.ConfigMap, error)
	UpdateConfigMap(context.Context, string, *corev1.ConfigMap) (*corev1.ConfigMap, error)
}

type clientSetCluster struct {
	client kubernetes.Interface
}

func (cluster clientSetCluster) GetNamespace(ctx context.Context, name string) (*corev1.Namespace, error) {
	return cluster.client.CoreV1().Namespaces().Get(ctx, name, metav1.GetOptions{})
}

func (cluster clientSetCluster) GetServiceAccount(ctx context.Context, namespace, name string) (*corev1.ServiceAccount, error) {
	return cluster.client.CoreV1().ServiceAccounts(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (cluster clientSetCluster) GetPod(ctx context.Context, namespace, name string) (*corev1.Pod, error) {
	return cluster.client.CoreV1().Pods(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (cluster clientSetCluster) ListPods(ctx context.Context, namespace, selector string) (*corev1.PodList, error) {
	return cluster.client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{LabelSelector: selector})
}

func (cluster clientSetCluster) CreatePod(ctx context.Context, namespace string, pod *corev1.Pod) (*corev1.Pod, error) {
	return cluster.client.CoreV1().Pods(namespace).Create(ctx, pod, metav1.CreateOptions{})
}

func (cluster clientSetCluster) DeletePod(ctx context.Context, namespace, name string, options metav1.DeleteOptions) error {
	return cluster.client.CoreV1().Pods(namespace).Delete(ctx, name, options)
}

func (cluster clientSetCluster) GetPersistentVolumeClaim(ctx context.Context, namespace, name string) (*corev1.PersistentVolumeClaim, error) {
	return cluster.client.CoreV1().PersistentVolumeClaims(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (cluster clientSetCluster) CreatePersistentVolumeClaim(ctx context.Context, namespace string, claim *corev1.PersistentVolumeClaim) (*corev1.PersistentVolumeClaim, error) {
	return cluster.client.CoreV1().PersistentVolumeClaims(namespace).Create(ctx, claim, metav1.CreateOptions{})
}

func (cluster clientSetCluster) GetService(ctx context.Context, namespace, name string) (*corev1.Service, error) {
	return cluster.client.CoreV1().Services(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (cluster clientSetCluster) CreateService(ctx context.Context, namespace string, service *corev1.Service) (*corev1.Service, error) {
	return cluster.client.CoreV1().Services(namespace).Create(ctx, service, metav1.CreateOptions{})
}

func (cluster clientSetCluster) DeleteService(ctx context.Context, namespace, name string, options metav1.DeleteOptions) error {
	return cluster.client.CoreV1().Services(namespace).Delete(ctx, name, options)
}

func (cluster clientSetCluster) GetNetworkPolicy(ctx context.Context, namespace, name string) (*networkingv1.NetworkPolicy, error) {
	return cluster.client.NetworkingV1().NetworkPolicies(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (cluster clientSetCluster) CreateNetworkPolicy(ctx context.Context, namespace string, policy *networkingv1.NetworkPolicy) (*networkingv1.NetworkPolicy, error) {
	return cluster.client.NetworkingV1().NetworkPolicies(namespace).Create(ctx, policy, metav1.CreateOptions{})
}

func (cluster clientSetCluster) DeleteNetworkPolicy(ctx context.Context, namespace, name string, options metav1.DeleteOptions) error {
	return cluster.client.NetworkingV1().NetworkPolicies(namespace).Delete(ctx, name, options)
}

func (cluster clientSetCluster) GetConfigMap(ctx context.Context, namespace, name string) (*corev1.ConfigMap, error) {
	return cluster.client.CoreV1().ConfigMaps(namespace).Get(ctx, name, metav1.GetOptions{})
}

func (cluster clientSetCluster) UpdateConfigMap(ctx context.Context, namespace string, value *corev1.ConfigMap) (*corev1.ConfigMap, error) {
	return cluster.client.CoreV1().ConfigMaps(namespace).Update(ctx, value, metav1.UpdateOptions{})
}

type bootstrapExecutor interface {
	Deliver(context.Context, string, string, string, []byte) error
}

type spdyBootstrapExecutor struct {
	config *rest.Config
	client kubernetes.Interface
}

func (executor spdyBootstrapExecutor) Deliver(ctx context.Context, namespace, pod, container string, payload []byte) error {
	if len(payload) == 0 {
		return errors.New("Kubernetes Runtime bootstrap payload is empty")
	}
	request := executor.client.CoreV1().RESTClient().Post().
		Resource("pods").
		Name(pod).
		Namespace(namespace).
		SubResource("exec")
	request.VersionedParams(&corev1.PodExecOptions{
		Container: container,
		Command: []string{
			"/bin/sh", "-c",
			"set -eu; target='" + BootstrapFilePath + "'; test ! -e \"$target\"; umask 077; temporary=\"${target}.tmp\"; trap 'rm -f \"$temporary\"' EXIT; cat > \"$temporary\"; chmod 600 \"$temporary\"; mv \"$temporary\" \"$target\"; trap - EXIT",
		},
		Stdin:  true,
		Stdout: false,
		Stderr: false,
		TTY:    false,
	}, scheme.ParameterCodec)
	stream, err := remotecommand.NewSPDYExecutor(executor.config, http.MethodPost, request.URL())
	if err != nil {
		return errors.New("Kubernetes Runtime bootstrap transport is unavailable")
	}
	if err := stream.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdin:  bytes.NewReader(payload),
		Stdout: io.Discard,
		Stderr: io.Discard,
		Tty:    false,
	}); err != nil {
		return errors.New("Kubernetes Runtime bootstrap delivery failed")
	}
	return nil
}

func inClusterClients() (clusterClient, bootstrapExecutor, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		return nil, nil, errors.New("Kubernetes in-cluster identity is unavailable")
	}
	config = rest.CopyConfig(config)
	config.UserAgent = "praxis-control/kubernetes-runtime-driver"
	config.QPS = 20
	config.Burst = 40
	client, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, nil, errors.New("Kubernetes API client initialization failed")
	}
	return clientSetCluster{client: client}, spdyBootstrapExecutor{config: config, client: client}, nil
}
