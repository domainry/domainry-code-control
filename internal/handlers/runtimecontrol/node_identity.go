package runtimecontrol

import (
	"context"
	"crypto/ed25519"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v4"
)

const (
	runtimeMessageAdmissionLabel = "io.praxis.runtime-message-admission"
	signedArtifactAdmissionV1    = "signed-artifact-v1"
)

const maxNodeProofClockSkew = 2 * time.Minute

var (
	ErrNodeAuthentication = errors.New("node authentication failed")
	ErrNodeNotFound       = errors.New("node not found")
)

type NodeRegistrationCapabilities interface {
	LoadNodeRegistration(context.Context, domain.NodeID) (domain.NodeRegistration, error)
	RegisterNode(context.Context, domain.NodeRegistration, *time.Time, []byte) error
}

type NodeEnrollmentVerifier struct {
	key [sha256.Size]byte
}

func NewNodeEnrollmentVerifier(key []byte) (*NodeEnrollmentVerifier, error) {
	if len(key) != sha256.Size {
		clear(key)
		return nil, domain.ErrInvalid
	}
	verifier := &NodeEnrollmentVerifier{}
	copy(verifier.key[:], key)
	clear(key)
	return verifier, nil
}

func (verifier *NodeEnrollmentVerifier) Register(
	ctx context.Context,
	capabilities NodeRegistrationCapabilities,
	request protocol.RegisterNodeRequest,
	now time.Time,
) error {
	if verifier == nil || ctx == nil || capabilities == nil || request.NodeID == "" || now.IsZero() ||
		request.ProtocolVersion != protocol.CurrentProtocolVersion() || request.Authentication == nil || !validNodeDescriptor(request) {
		return ErrNodeAuthentication
	}
	issuedAt := time.UnixMilli(int64(request.Authentication.IssuedAt)).UTC()
	if !freshNodeProof(issuedAt, now) {
		return ErrNodeAuthentication
	}
	existing, err := capabilities.LoadNodeRegistration(ctx, domain.NodeID(request.NodeID))
	var previous *time.Time
	if err == nil {
		if existing.Validate() != nil || existing.PublicKey != request.PublicKey || !issuedAt.After(existing.RegistrationIssuedAt) {
			return ErrNodeAuthentication
		}
		value := existing.RegistrationIssuedAt
		previous = &value
	} else if !errors.Is(err, ErrNodeNotFound) {
		return err
	} else if !verifier.verifyEnrollment(request, now) {
		return ErrNodeAuthentication
	}
	payload, err := protocol.RegisterNodeSigningPayload(request, request.Authentication.IssuedAt)
	if err != nil || !verifyNodeSignature(request.PublicKey, request.Authentication.Signature, payload) {
		return ErrNodeAuthentication
	}
	registration := domain.NodeRegistration{
		NodeID: domain.NodeID(request.NodeID), PublicKey: request.PublicKey,
		RegistrationIssuedAt: issuedAt, HeartbeatSequence: 0,
	}
	if registration.Validate() != nil {
		return ErrNodeAuthentication
	}
	descriptor := request
	descriptor.Authentication = nil
	descriptor.Enrollment = nil
	descriptorJSON, err := json.Marshal(descriptor)
	if err != nil || len(descriptorJSON) == 0 || len(descriptorJSON) > 256<<10 {
		return ErrNodeAuthentication
	}
	return capabilities.RegisterNode(ctx, registration, previous, descriptorJSON)
}

func validNodeDescriptor(request protocol.RegisterNodeRequest) bool {
	if !validBoundedText(request.DisplayName, 1, 128) || !validNodePlacement(request.Placement) || !validNodeCapabilities(request.Capabilities) {
		return false
	}
	return true
}

func validNodePlacement(value protocol.NodePlacement) bool {
	switch value.Kind {
	case "local":
		return value.RequiresUserSession != nil && value.Provider == "" && value.Region == "" && value.AvailabilityZone == nil &&
			value.SiteID == "" && value.NetworkZone == "" && value.AirGapped == nil
	case "cloud":
		return value.RequiresUserSession == nil && validBoundedText(value.Provider, 1, 64) && validBoundedText(value.Region, 1, 64) &&
			(value.AvailabilityZone == nil || validBoundedText(*value.AvailabilityZone, 1, 64)) && value.SiteID == "" && value.NetworkZone == "" && value.AirGapped == nil
	case "enterprise":
		return value.RequiresUserSession == nil && value.Provider == "" && value.Region == "" && value.AvailabilityZone == nil &&
			validBoundedText(value.SiteID, 1, 128) && validBoundedText(value.NetworkZone, 1, 128) && value.AirGapped != nil
	default:
		return false
	}
}

func validNodeCapabilities(value protocol.NodeCapabilities) bool {
	if value.OperatingSystem != protocol.OperatingSystemMacOS && value.OperatingSystem != protocol.OperatingSystemLinux &&
		value.OperatingSystem != protocol.OperatingSystemWindows {
		return false
	}
	if value.Architecture != protocol.CPUArchitectureAArch64 && value.Architecture != protocol.CPUArchitectureX8664 {
		return false
	}
	if len(value.RuntimeDrivers) != 1 || value.RuntimeDrivers[0] != protocol.RuntimeDriverDocker || value.MaxActiveRuntimes == 0 ||
		value.MaxActiveRuntimes > 4096 || value.Resources.CPUTotalMillis == 0 ||
		value.Resources.CPUAvailableMillis > value.Resources.CPUTotalMillis || value.Resources.MemoryAvailableBytes > value.Resources.MemoryTotalBytes ||
		value.Resources.DiskAvailableBytes > value.Resources.DiskTotalBytes || len(value.Labels) > 32 ||
		value.Labels[runtimeMessageAdmissionLabel] != signedArtifactAdmissionV1 {
		return false
	}
	for key, label := range value.Labels {
		if !validBoundedText(key, 1, 128) || !validBoundedText(label, 0, 256) || sensitiveNodeLabel(key) {
			return false
		}
	}
	return true
}

func validBoundedText(value string, minimum, maximum int) bool {
	if len(value) < minimum || len(value) > maximum || value != strings.TrimSpace(value) {
		return false
	}
	for _, character := range value {
		if character < 0x20 || character == 0x7f {
			return false
		}
	}
	return true
}

func sensitiveNodeLabel(value string) bool {
	normalized := strings.ToLower(value)
	for _, fragment := range []string{"secret", "token", "password", "credential", "private-key", "access-key"} {
		if strings.Contains(normalized, fragment) {
			return true
		}
	}
	return false
}

func (verifier *NodeEnrollmentVerifier) verifyEnrollment(request protocol.RegisterNodeRequest, now time.Time) bool {
	if request.Enrollment == nil || request.Authentication == nil || request.Enrollment.IssuedAt != request.Authentication.IssuedAt ||
		!freshNodeProof(time.UnixMilli(int64(request.Enrollment.IssuedAt)).UTC(), now) {
		return false
	}
	supplied, err := base64.RawURLEncoding.DecodeString(request.Enrollment.MAC)
	if err != nil || len(supplied) != sha256.Size {
		return false
	}
	payload, err := protocol.RegisterNodeEnrollmentPayload(request, request.Enrollment.IssuedAt)
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, verifier.key[:])
	_, _ = mac.Write(payload)
	return hmac.Equal(supplied, mac.Sum(nil))
}

func VerifyNodeHeartbeat(request protocol.NodeHeartbeatRequest, registration domain.NodeRegistration, now time.Time) error {
	if registration.Validate() != nil || request.NodeID != protocol.NodeID(registration.NodeID) || request.Authentication == nil ||
		request.Authentication.IssuedAt != request.SentAt || request.Sequence == 0 || request.Sequence <= registration.HeartbeatSequence ||
		!freshNodeProof(time.UnixMilli(int64(request.SentAt)).UTC(), now) {
		return ErrNodeAuthentication
	}
	payload, err := protocol.NodeHeartbeatSigningPayload(request, request.Authentication.IssuedAt)
	if err != nil || !verifyNodeSignature(registration.PublicKey, request.Authentication.Signature, payload) {
		return ErrNodeAuthentication
	}
	return nil
}

func verifyNodeSignature(publicKeyValue, signatureValue string, payload []byte) bool {
	publicKey, publicErr := base64.RawURLEncoding.DecodeString(publicKeyValue)
	signature, signatureErr := base64.RawURLEncoding.DecodeString(signatureValue)
	return publicErr == nil && signatureErr == nil && len(publicKey) == ed25519.PublicKeySize && len(signature) == ed25519.SignatureSize &&
		ed25519.Verify(ed25519.PublicKey(publicKey), payload, signature)
}

func freshNodeProof(issuedAt, now time.Time) bool {
	issuedAt, now = issuedAt.UTC(), now.UTC()
	return !issuedAt.IsZero() && !now.IsZero() && issuedAt.Sub(now).Abs() <= maxNodeProofClockSkew
}
