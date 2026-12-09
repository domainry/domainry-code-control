package runtimecontrol

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var (
	ErrInvalid             = errors.New("runtime control value is invalid")
	ErrNotFound            = errors.New("runtime control value was not found")
	ErrConflict            = errors.New("runtime control state conflicts with the request")
	ErrIdempotencyConflict = errors.New("runtime control command identity was reused with different content")
	ErrObservationDrift    = errors.New("runtime observation does not match the desired specification")
)

const (
	MaxIdentifierBytes           = 191
	MaxImageReferenceBytes       = 512
	MaxEndpointBytes             = 2 << 10
	MaxCPUCount                  = 64
	MaxMemoryBytes         int64 = 512 << 30
	MaxVolumeBytes         int64 = 4 << 40
	MaxPIDLimit                  = 32_768
	MaxIdleTimeout               = 24 * time.Hour
)

type DriverKind string

const (
	DriverLocalDocker  DriverKind = "local_docker"
	DriverRemoteDocker DriverKind = "remote_docker"
	DriverKubernetes   DriverKind = "kubernetes"
)

func (value DriverKind) Validate() error {
	switch value {
	case DriverLocalDocker, DriverRemoteDocker, DriverKubernetes:
		return nil
	default:
		return ErrInvalid
	}
}

type Owner struct {
	TenantID         string
	UserID           string
	ExecutionProfile string
}

func (value Owner) Validate() error {
	if !validIdentifier(value.TenantID) || !validIdentifier(value.UserID) || !validIdentifier(value.ExecutionProfile) {
		return ErrInvalid
	}
	return nil
}

type OwnerKey string

func (value OwnerKey) Validate() error {
	if !validIdentifier(string(value)) {
		return ErrInvalid
	}
	return nil
}

type RuntimeID string

func (value RuntimeID) Validate() error {
	if !validIdentifier(string(value)) {
		return ErrInvalid
	}
	return nil
}

type NodeID string

func (value NodeID) Validate() error {
	if value == "" {
		return nil
	}
	if !validIdentifier(string(value)) {
		return ErrInvalid
	}
	return nil
}

type Image struct {
	Reference string
	Digest    string
}

func (value Image) Validate() error {
	if value.Reference == "" || len(value.Reference) > MaxImageReferenceBytes || strings.ContainsAny(value.Reference, "\r\n\x00@") {
		return ErrInvalid
	}
	hash, ok := strings.CutPrefix(value.Digest, "sha256:")
	if !ok || len(hash) != sha256.Size*2 {
		return ErrInvalid
	}
	for _, character := range hash {
		if !unicode.IsDigit(character) && (character < 'a' || character > 'f') {
			return ErrInvalid
		}
	}
	return nil
}

type ResourceProfile struct {
	CPUCount       uint16
	MemoryBytes    int64
	VolumeBytes    int64
	PIDLimit       uint32
	IdleTimeout    time.Duration
	ReadOnlyRootFS bool
}

func (value ResourceProfile) Validate() error {
	if value.CPUCount == 0 || value.CPUCount > MaxCPUCount || value.MemoryBytes <= 0 || value.MemoryBytes > MaxMemoryBytes ||
		value.VolumeBytes <= 0 || value.VolumeBytes > MaxVolumeBytes || value.PIDLimit == 0 || value.PIDLimit > MaxPIDLimit ||
		value.IdleTimeout <= 0 || value.IdleTimeout > MaxIdleTimeout || !value.ReadOnlyRootFS {
		return ErrInvalid
	}
	return nil
}

type RuntimeSpec struct {
	TenantID                string
	RuntimeID               RuntimeID
	OwnerKey                OwnerKey
	Driver                  DriverKind
	NodeID                  NodeID
	Image                   Image
	Resources               ResourceProfile
	SecurityProfileRevision string
	NetworkPolicyRevision   string
	FencingRevision         uint64
}

func (value RuntimeSpec) Validate() error {
	if !validIdentifier(value.TenantID) || value.RuntimeID.Validate() != nil || value.OwnerKey.Validate() != nil ||
		value.Driver.Validate() != nil || value.NodeID.Validate() != nil || value.Image.Validate() != nil ||
		value.Resources.Validate() != nil || !validIdentifier(value.SecurityProfileRevision) ||
		!validIdentifier(value.NetworkPolicyRevision) || value.FencingRevision == 0 {
		return ErrInvalid
	}
	if value.Driver == DriverRemoteDocker && value.NodeID == "" {
		return ErrInvalid
	}
	if value.Driver != DriverRemoteDocker && value.NodeID != "" {
		return ErrInvalid
	}
	return nil
}

func (value RuntimeSpec) Digest() (string, error) {
	if err := value.Validate(); err != nil {
		return "", err
	}
	parts := []string{
		value.TenantID,
		string(value.RuntimeID),
		string(value.OwnerKey),
		string(value.Driver),
		string(value.NodeID),
		value.Image.Reference,
		value.Image.Digest,
		strconv.FormatUint(uint64(value.Resources.CPUCount), 10),
		strconv.FormatInt(value.Resources.MemoryBytes, 10),
		strconv.FormatInt(value.Resources.VolumeBytes, 10),
		strconv.FormatUint(uint64(value.Resources.PIDLimit), 10),
		strconv.FormatInt(value.Resources.IdleTimeout.Milliseconds(), 10),
		strconv.FormatBool(value.Resources.ReadOnlyRootFS),
		value.SecurityProfileRevision,
		value.NetworkPolicyRevision,
		strconv.FormatUint(value.FencingRevision, 10),
	}
	hash := sha256.New()
	for _, part := range parts {
		hash.Write([]byte(strconv.Itoa(len(part))))
		hash.Write([]byte{':'})
		hash.Write([]byte(part))
		hash.Write([]byte{'\n'})
	}
	return "sha256:" + hex.EncodeToString(hash.Sum(nil)), nil
}

type RuntimeState string

const (
	StateProvisioning RuntimeState = "provisioning"
	StateReady        RuntimeState = "ready"
	StateStopping     RuntimeState = "stopping"
	StateStopped      RuntimeState = "stopped"
	StateFailed       RuntimeState = "failed"
)

func (value RuntimeState) Validate() error {
	switch value {
	case StateProvisioning, StateReady, StateStopping, StateStopped, StateFailed:
		return nil
	default:
		return ErrInvalid
	}
}

type Observation struct {
	TenantID                string
	RuntimeID               RuntimeID
	OwnerKey                OwnerKey
	Driver                  DriverKind
	NodeID                  NodeID
	ImageDigest             string
	SecurityProfileRevision string
	NetworkPolicyRevision   string
	FencingRevision         uint64
	State                   RuntimeState
	Endpoint                string
	ObservedAt              time.Time
	KubernetesLaunchReceipt *KubernetesLaunchReceipt
}

func (value Observation) Validate() error {
	if !validIdentifier(value.TenantID) || value.RuntimeID.Validate() != nil || value.OwnerKey.Validate() != nil ||
		value.Driver.Validate() != nil || value.NodeID.Validate() != nil || value.State.Validate() != nil ||
		!validIdentifier(value.SecurityProfileRevision) || !validIdentifier(value.NetworkPolicyRevision) ||
		value.FencingRevision == 0 || value.ObservedAt.IsZero() || len(value.Endpoint) > MaxEndpointBytes ||
		strings.ContainsAny(value.Endpoint, "\r\n\x00") {
		return ErrInvalid
	}
	if value.Driver == DriverRemoteDocker && value.NodeID == "" {
		return ErrInvalid
	}
	if value.Driver != DriverRemoteDocker && value.NodeID != "" {
		return ErrInvalid
	}
	if value.State == StateReady && value.Endpoint == "" {
		return ErrInvalid
	}
	if value.Driver == DriverKubernetes && value.State == StateReady {
		if value.KubernetesLaunchReceipt == nil || !value.KubernetesLaunchReceipt.Matches(value) {
			return ErrInvalid
		}
	} else if value.KubernetesLaunchReceipt != nil {
		return ErrInvalid
	}
	return Image{Reference: "observation", Digest: value.ImageDigest}.Validate()
}

func (value RuntimeSpec) Accepts(observation Observation) error {
	if value.Validate() != nil || observation.Validate() != nil || value.TenantID != observation.TenantID ||
		value.RuntimeID != observation.RuntimeID || value.OwnerKey != observation.OwnerKey || value.Driver != observation.Driver ||
		value.NodeID != observation.NodeID || value.Image.Digest != observation.ImageDigest ||
		value.SecurityProfileRevision != observation.SecurityProfileRevision ||
		value.NetworkPolicyRevision != observation.NetworkPolicyRevision || value.FencingRevision != observation.FencingRevision {
		return ErrObservationDrift
	}
	return nil
}

type Identity struct {
	TenantID        string
	RuntimeID       RuntimeID
	OwnerKey        OwnerKey
	FencingRevision uint64
}

func (value Identity) Validate() error {
	if !validIdentifier(value.TenantID) || value.RuntimeID.Validate() != nil || value.OwnerKey.Validate() != nil || value.FencingRevision == 0 {
		return ErrInvalid
	}
	return nil
}

func (value RuntimeSpec) Identity() Identity {
	return Identity{TenantID: value.TenantID, RuntimeID: value.RuntimeID, OwnerKey: value.OwnerKey, FencingRevision: value.FencingRevision}
}

func validIdentifier(value string) bool {
	if value == "" || len(value) > MaxIdentifierBytes || value[0] == '-' || value[len(value)-1] == '-' {
		return false
	}
	for _, character := range value {
		if unicode.IsLetter(character) || unicode.IsDigit(character) || strings.ContainsRune("._:-", character) {
			continue
		}
		return false
	}
	return true
}
