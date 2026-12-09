package runtimeconnections

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	"github.com/domainry/praxis-identity/securefile"
)

const maximumPolicyBytes = 256 << 10

type Policy struct {
	nodes               map[string]nodePolicy
	development         bool
	kubernetesNamespace string
}

type policyDocument struct {
	Nodes []nodePolicyDocument `json:"nodes"`
}

type nodePolicyDocument struct {
	NodeID  string `json:"node_id"`
	Scheme  string `json:"scheme"`
	Host    string `json:"host"`
	PortMin uint16 `json:"port_min"`
	PortMax uint16 `json:"port_max"`
}

type nodePolicy struct {
	scheme  string
	host    string
	portMin uint16
	portMax uint16
}

func PolicyFromEnvironment(development bool) (*Policy, error) {
	path := strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_NODE_CONNECTION_POLICY_FILE"))
	if path == "" {
		return nil, errors.New("Node Runtime connection policy file is required")
	}
	content, err := securefile.Read(path, securefile.Policy{
		Label: "Node Runtime connection policy", Maximum: maximumPolicyBytes,
	})
	if err != nil {
		return nil, errors.New("Node Runtime connection policy is invalid")
	}
	defer clear(content)
	policy, err := ParsePolicy(content, development)
	if err != nil {
		return nil, err
	}
	namespace := normalizeHost(os.Getenv("PRAXIS_CONTROL_KUBERNETES_RUNTIME_NAMESPACE"))
	if namespace != "" && !validDNSLabel(namespace) {
		return nil, errors.New("Kubernetes Runtime namespace is invalid")
	}
	policy.kubernetesNamespace = namespace
	return policy, nil
}

func ParsePolicy(content []byte, development bool) (*Policy, error) {
	if len(content) == 0 || len(content) > maximumPolicyBytes || rejectDuplicateJSONNames(content) != nil {
		return nil, errors.New("Node Runtime connection policy is invalid")
	}
	var document policyDocument
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&document); err != nil || !errors.Is(decoder.Decode(&struct{}{}), io.EOF) || len(document.Nodes) == 0 || len(document.Nodes) > 4096 {
		return nil, errors.New("Node Runtime connection policy is invalid")
	}
	result := &Policy{nodes: make(map[string]nodePolicy, len(document.Nodes)), development: development}
	for _, candidate := range document.Nodes {
		candidate.NodeID = strings.TrimSpace(candidate.NodeID)
		candidate.Scheme = strings.ToLower(strings.TrimSpace(candidate.Scheme))
		candidate.Host = normalizeHost(candidate.Host)
		if !validIdentifier(candidate.NodeID) || candidate.Scheme != "http" || candidate.Host == "" ||
			candidate.PortMin == 0 || candidate.PortMax < candidate.PortMin || !allowedHost(candidate.Host, development) {
			return nil, errors.New("Node Runtime connection policy is invalid")
		}
		if _, duplicate := result.nodes[candidate.NodeID]; duplicate {
			return nil, errors.New("Node Runtime connection policy contains a duplicate Node")
		}
		result.nodes[candidate.NodeID] = nodePolicy{
			scheme: candidate.Scheme, host: candidate.Host, portMin: candidate.PortMin, portMax: candidate.PortMax,
		}
	}
	return result, nil
}

func rejectDuplicateJSONNames(content []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(content))
	var walk func() error
	walk = func() error {
		token, err := decoder.Token()
		if err != nil {
			return err
		}
		delimiter, compound := token.(json.Delim)
		if !compound {
			return nil
		}
		switch delimiter {
		case '{':
			names := map[string]struct{}{}
			for decoder.More() {
				nameToken, err := decoder.Token()
				name, ok := nameToken.(string)
				if err != nil || !ok {
					return errors.New("invalid JSON object")
				}
				if _, duplicate := names[name]; duplicate {
					return errors.New("duplicate JSON object name")
				}
				names[name] = struct{}{}
				if err := walk(); err != nil {
					return err
				}
			}
			closing, err := decoder.Token()
			if err != nil || closing != json.Delim('}') {
				return errors.New("invalid JSON object")
			}
		case '[':
			for decoder.More() {
				if err := walk(); err != nil {
					return err
				}
			}
			closing, err := decoder.Token()
			if err != nil || closing != json.Delim(']') {
				return errors.New("invalid JSON array")
			}
		default:
			return errors.New("invalid JSON delimiter")
		}
		return nil
	}
	if err := walk(); err != nil {
		return err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return errors.New("unexpected trailing JSON value")
	}
	return nil
}

func (policy *Policy) ValidateEndpoint(nodeID, raw string) (*url.URL, error) {
	if policy == nil {
		return nil, errors.New("Runtime endpoint is not allowed")
	}
	if nodeID == "" {
		return policy.validateKubernetesEndpoint(raw)
	}
	if !validIdentifier(nodeID) {
		return nil, errors.New("Runtime endpoint is not allowed")
	}
	allowed, ok := policy.nodes[nodeID]
	if !ok {
		return nil, errors.New("Runtime endpoint is not allowed")
	}
	endpoint, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || endpoint == nil || endpoint.Scheme != allowed.scheme || endpoint.User != nil || endpoint.RawQuery != "" ||
		endpoint.Fragment != "" || endpoint.RawPath != "" || endpoint.Path != "" || endpoint.Hostname() == "" {
		return nil, errors.New("Runtime endpoint is not allowed")
	}
	host := normalizeHost(endpoint.Hostname())
	portValue, err := strconv.ParseUint(endpoint.Port(), 10, 16)
	if err != nil || host != allowed.host || uint16(portValue) < allowed.portMin || uint16(portValue) > allowed.portMax {
		return nil, errors.New("Runtime endpoint is not allowed")
	}
	if !allowedHost(host, policy.development) {
		return nil, errors.New("Runtime endpoint is not allowed")
	}
	endpoint.Scheme = allowed.scheme
	endpoint.Host = net.JoinHostPort(host, strconv.FormatUint(portValue, 10))
	return endpoint, nil
}

func (policy *Policy) ValidateDirectEndpoint(driver domain.DriverKind, raw string) (*url.URL, error) {
	if policy == nil {
		return nil, errors.New("Runtime endpoint is not allowed")
	}
	switch driver {
	case domain.DriverKubernetes:
		return policy.validateKubernetesEndpoint(raw)
	case domain.DriverLocalDocker:
		endpoint, err := url.Parse(strings.TrimSpace(raw))
		if !policy.development || err != nil || endpoint == nil || endpoint.Scheme != "http" || endpoint.User != nil ||
			endpoint.RawQuery != "" || endpoint.Fragment != "" || endpoint.RawPath != "" || endpoint.Path != "" ||
			endpoint.Hostname() != "127.0.0.1" {
			return nil, errors.New("Runtime endpoint is not allowed")
		}
		port, err := strconv.ParseUint(endpoint.Port(), 10, 16)
		if err != nil || port == 0 {
			return nil, errors.New("Runtime endpoint is not allowed")
		}
		endpoint.Host = net.JoinHostPort("127.0.0.1", strconv.FormatUint(port, 10))
		return endpoint, nil
	default:
		return nil, errors.New("Runtime endpoint is not allowed")
	}
}

func (policy *Policy) validateKubernetesEndpoint(raw string) (*url.URL, error) {
	endpoint, err := url.Parse(strings.TrimSpace(raw))
	if policy.kubernetesNamespace == "" || err != nil || endpoint == nil || endpoint.Scheme != "http" || endpoint.User != nil ||
		endpoint.RawQuery != "" || endpoint.Fragment != "" || endpoint.RawPath != "" || endpoint.Path != "" || endpoint.Port() != "3000" {
		return nil, errors.New("Runtime endpoint is not allowed")
	}
	host := normalizeHost(endpoint.Hostname())
	suffix := "." + policy.kubernetesNamespace + ".svc"
	instance := strings.TrimSuffix(host, suffix)
	if instance == host || !strings.HasPrefix(instance, "prx-runtime-") || len(instance) != len("prx-runtime-")+32 || !lowerHex(instance[len("prx-runtime-"):]) {
		return nil, errors.New("Runtime endpoint is not allowed")
	}
	endpoint.Host = net.JoinHostPort(host, "3000")
	return endpoint, nil
}

func allowedHost(host string, development bool) bool {
	address, err := netip.ParseAddr(host)
	if err != nil {
		return development && validDNSName(host)
	}
	address = address.Unmap()
	if address.IsUnspecified() || address.IsMulticast() || address.IsLinkLocalUnicast() || address.IsLinkLocalMulticast() {
		return false
	}
	if address.IsLoopback() {
		return development
	}
	return true
}

func normalizeHost(value string) string {
	value = strings.ToLower(strings.TrimSuffix(strings.TrimSpace(value), "."))
	if address, err := netip.ParseAddr(value); err == nil {
		return address.Unmap().String()
	}
	return value
}

func validDNSName(value string) bool {
	if value == "" || len(value) > 253 || strings.Contains(value, "..") {
		return false
	}
	for _, label := range strings.Split(value, ".") {
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for _, character := range label {
			if character != '-' && (character < 'a' || character > 'z') && (character < '0' || character > '9') {
				return false
			}
		}
	}
	return true
}

func validDNSLabel(value string) bool {
	return !strings.Contains(value, ".") && validDNSName(value)
}

func lowerHex(value string) bool {
	for _, character := range value {
		if (character < '0' || character > '9') && (character < 'a' || character > 'f') {
			return false
		}
	}
	return value != ""
}

func validIdentifier(value string) bool {
	if value == "" || len(value) > 128 || value != strings.TrimSpace(value) {
		return false
	}
	for _, character := range value {
		if character != '-' && character != '_' && character != '.' && character != ':' &&
			(character < 'a' || character > 'z') && (character < 'A' || character > 'Z') && (character < '0' || character > '9') {
			return false
		}
	}
	return true
}
