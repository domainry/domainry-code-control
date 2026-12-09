package runtimecontrol

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	"github.com/domainry/praxis-identity/securefile"
	protocol "github.com/domainry/praxis-protocol/go/v7"
)

const runtimeAccessKeyBytes = 32

type RuntimeIdentityAuthority interface {
	IssueRuntimeBootstrap(context.Context, domain.Owner, domain.RuntimeSpec, time.Time) (domain.RuntimeIdentityBootstrap, error)
}

type RuntimeAccessSecrets struct {
	mutex sync.RWMutex
	key   []byte
}

func OpenRuntimeAccessSecretsFromEnvironment() (*RuntimeAccessSecrets, error) {
	path := strings.TrimSpace(os.Getenv("PRAXIS_CONTROL_RUNTIME_ACCESS_KEY_FILE"))
	if path == "" {
		return nil, errors.New("Control Runtime access key file is required")
	}
	encoded, err := securefile.Read(path, securefile.Policy{Label: "Control Runtime access key", Maximum: 128})
	if err != nil {
		return nil, errors.New("Control Runtime access key is invalid")
	}
	defer clear(encoded)
	key, err := base64.RawURLEncoding.DecodeString(strings.TrimSpace(string(encoded)))
	if err != nil || len(key) != runtimeAccessKeyBytes {
		clear(key)
		return nil, errors.New("Control Runtime access key is invalid")
	}
	return &RuntimeAccessSecrets{key: key}, nil
}

func (secrets *RuntimeAccessSecrets) Derive(spec domain.RuntimeSpec) (string, error) {
	encoded, err := secrets.DeriveBytes(spec)
	if err != nil {
		return "", err
	}
	defer clear(encoded)
	return string(encoded), nil
}

func (secrets *RuntimeAccessSecrets) DeriveBytes(spec domain.RuntimeSpec) ([]byte, error) {
	if secrets == nil || spec.Validate() != nil {
		return nil, domain.ErrInvalid
	}
	secrets.mutex.RLock()
	defer secrets.mutex.RUnlock()
	if len(secrets.key) != runtimeAccessKeyBytes {
		return nil, errors.New("Control Runtime access key is unavailable")
	}
	mac := hmac.New(sha256.New, secrets.key)
	for _, value := range []string{
		"praxis-runtime-access-v1", spec.TenantID, string(spec.OwnerKey), string(spec.RuntimeID),
		strconv.FormatUint(spec.FencingRevision, 10), spec.Image.Digest,
		spec.SecurityProfileRevision, spec.NetworkPolicyRevision,
	} {
		_, _ = mac.Write([]byte(strconv.Itoa(len(value))))
		_, _ = mac.Write([]byte{':'})
		_, _ = mac.Write([]byte(value))
		_, _ = mac.Write([]byte{'\n'})
	}
	return []byte(base64.RawURLEncoding.EncodeToString(mac.Sum(nil))), nil
}

func (secrets *RuntimeAccessSecrets) Close() {
	if secrets == nil {
		return
	}
	secrets.mutex.Lock()
	clear(secrets.key)
	secrets.key = nil
	secrets.mutex.Unlock()
}

func (*RuntimeAccessSecrets) String() string { return "[redacted]" }

func (*RuntimeAccessSecrets) GoString() string { return "[redacted]" }

type BootstrapIssuer struct {
	identity RuntimeIdentityAuthority
	secrets  *RuntimeAccessSecrets
	now      func() time.Time
}

type KubernetesConnectionRegistry interface {
	RegisterKubernetesRuntime(domain.Owner, domain.RuntimeSpec, domain.Observation, []byte, time.Time) error
}

type DirectConnectionBinder struct {
	registry KubernetesConnectionRegistry
	secrets  *RuntimeAccessSecrets
}

func NewDirectConnectionBinder(registry KubernetesConnectionRegistry, secrets *RuntimeAccessSecrets) (*DirectConnectionBinder, error) {
	if registry == nil || secrets == nil {
		return nil, errors.New("Kubernetes Runtime connection dependencies are required")
	}
	return &DirectConnectionBinder{registry: registry, secrets: secrets}, nil
}

func (binder *DirectConnectionBinder) BindRuntimeConnection(
	_ context.Context,
	owner domain.Owner,
	spec domain.RuntimeSpec,
	observation domain.Observation,
	now time.Time,
) error {
	if binder == nil {
		return domain.ErrInvalid
	}
	accessSecret, err := binder.secrets.DeriveBytes(spec)
	if err != nil {
		return err
	}
	defer clear(accessSecret)
	return binder.registry.RegisterKubernetesRuntime(owner, spec, observation, accessSecret, now)
}

func NewBootstrapIssuer(identity RuntimeIdentityAuthority, secrets *RuntimeAccessSecrets) (*BootstrapIssuer, error) {
	if identity == nil || secrets == nil {
		return nil, errors.New("Runtime bootstrap dependencies are required")
	}
	return &BootstrapIssuer{identity: identity, secrets: secrets, now: time.Now}, nil
}

func (issuer *BootstrapIssuer) IssueBootstrap(
	ctx context.Context,
	owner domain.Owner,
	spec domain.RuntimeSpec,
) (handlers.RuntimeBootstrap, error) {
	if issuer == nil || ctx == nil || owner.Validate() != nil || spec.Validate() != nil ||
		owner.TenantID != spec.TenantID || spec.Driver != domain.DriverKubernetes {
		return nil, domain.ErrInvalid
	}
	now := issuer.now().UTC()
	identity, err := issuer.identity.IssueRuntimeBootstrap(ctx, owner, spec, now)
	if err != nil {
		return nil, err
	}
	accessSecret, err := issuer.secrets.Derive(spec)
	if err != nil {
		return nil, err
	}
	bootstrap := protocol.RuntimeBootstrap{
		Version: protocol.RuntimeBootstrapVersion, AccessSecret: accessSecret,
		RuntimeID: protocol.RuntimeID(spec.RuntimeID), RuntimeOwnerKey: protocol.RuntimeOwnerKey(spec.OwnerKey),
		Identity: protocol.RuntimeIdentityBootstrap{
			IdentityEndpoint: identity.IdentityEndpoint, BootstrapID: identity.BootstrapID,
			BootstrapSecret: identity.BootstrapSecret, Audience: identity.Audience,
			ExecutionProfile: identity.ExecutionProfile, ExpiresAt: protocol.UnixMillis(identity.ExpiresAt.UnixMilli()),
		},
	}
	payload, err := json.Marshal(bootstrap)
	bootstrap.AccessSecret = ""
	bootstrap.Identity.BootstrapSecret = ""
	if err != nil {
		clear(payload)
		return nil, errors.New("Runtime bootstrap serialization failed")
	}
	return NewOwnedBootstrap(payload)
}
