package kubernetesdriver

import (
	"errors"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"
)

const (
	RuntimePort        int32 = 3000
	EgressProxyPort    int32 = 32100
	RuntimeUserID      int64 = 10001
	RuntimeGroupID     int64 = 10001
	BootstrapMountPath       = "/run/praxis/bootstrap"
	BootstrapFilePath        = BootstrapMountPath + "/runtime.json"
	OwnerRuntimePath         = "/var/lib/praxis"
	OwnerHomePath            = "/home/praxis"
	WorkspacesPath           = "/workspaces"
)

type PeerSelector struct {
	NamespaceLabels map[string]string
	PodLabels       map[string]string
}

func (selector PeerSelector) Validate() error {
	if len(selector.NamespaceLabels) == 0 || len(selector.PodLabels) == 0 ||
		validateLabels(selector.NamespaceLabels) != nil || validateLabels(selector.PodLabels) != nil {
		return errors.New("Kubernetes peer selector is invalid")
	}
	return nil
}

type Config struct {
	Namespace               string
	ServiceAccountName      string
	StorageClassName        string
	RuntimeClassName        string
	PodSecurityVersion      string
	SecurityProfileRevision string
	NetworkPolicyRevision   string
	EphemeralStorageBytes   int64
	ControlPeer             PeerSelector
	EgressGatewayPeer       PeerSelector
	DNSPeer                 PeerSelector
}

func (config Config) Validate() error {
	if len(validation.IsDNS1123Label(config.Namespace)) != 0 ||
		len(validation.IsDNS1123Subdomain(config.ServiceAccountName)) != 0 ||
		len(validation.IsDNS1123Subdomain(config.StorageClassName)) != 0 ||
		len(validation.IsDNS1123Subdomain(config.RuntimeClassName)) != 0 ||
		!validPodSecurityVersion(config.PodSecurityVersion) ||
		!validRevision(config.SecurityProfileRevision) ||
		!validRevision(config.NetworkPolicyRevision) ||
		config.EphemeralStorageBytes < 256<<20 || config.EphemeralStorageBytes > 64<<30 ||
		config.ControlPeer.Validate() != nil || config.EgressGatewayPeer.Validate() != nil || config.DNSPeer.Validate() != nil {
		return errors.New("Kubernetes Runtime Driver configuration is invalid")
	}
	return nil
}

func validPodSecurityVersion(value string) bool {
	majorMinor, ok := strings.CutPrefix(value, "v")
	if !ok {
		return false
	}
	major, minor, ok := strings.Cut(majorMinor, ".")
	if !ok || major == "" || minor == "" || strings.Contains(minor, ".") {
		return false
	}
	majorValue, majorError := strconv.ParseUint(major, 10, 16)
	minorValue, minorError := strconv.ParseUint(minor, 10, 16)
	return majorError == nil && minorError == nil && majorValue == 1 && minorValue >= 25
}

func validRevision(value string) bool {
	if value == "" || len(value) > 191 || strings.ContainsAny(value, "\r\n\x00") {
		return false
	}
	return true
}

func validateLabels(labels map[string]string) error {
	for key, value := range labels {
		if len(validation.IsQualifiedName(key)) != 0 || len(validation.IsValidLabelValue(value)) != 0 {
			return errors.New("Kubernetes label selector is invalid")
		}
	}
	return nil
}

func copyLabels(source map[string]string) map[string]string {
	result := make(map[string]string, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}
