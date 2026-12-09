package runtimecontrol

import "time"

type RuntimeLaunchReceipt struct {
	TenantID                string
	RuntimeID               RuntimeID
	OwnerKey                OwnerKey
	NodeID                  NodeID
	Driver                  DriverKind
	ImageDigest             string
	SecurityProfileRevision string
	NetworkPolicyRevision   string
	FencingRevision         uint64
	WorkloadID              string
	VolumeID                string
	NetworkID               string
	LaunchedAt              time.Time
	ObservedAt              time.Time
}

func (value RuntimeLaunchReceipt) Validate() error {
	if !validIdentifier(value.TenantID) || value.RuntimeID.Validate() != nil || value.OwnerKey.Validate() != nil ||
		value.NodeID == "" || value.NodeID.Validate() != nil || value.Driver != DriverRemoteDocker ||
		(Image{Reference: "receipt", Digest: value.ImageDigest}).Validate() != nil ||
		!validIdentifier(value.SecurityProfileRevision) || !validIdentifier(value.NetworkPolicyRevision) ||
		value.FencingRevision == 0 || !validDockerResourceID(value.WorkloadID) || !validIdentifier(value.VolumeID) ||
		!validDockerResourceID(value.NetworkID) || value.LaunchedAt.IsZero() || value.ObservedAt.IsZero() || value.LaunchedAt.After(value.ObservedAt) {
		return ErrInvalid
	}
	return nil
}

func validDockerResourceID(value string) bool {
	if len(value) != 64 {
		return false
	}
	for _, character := range value {
		if !unicodeDigitOrLowerHex(character) {
			return false
		}
	}
	return true
}

func unicodeDigitOrLowerHex(character rune) bool {
	return character >= '0' && character <= '9' || character >= 'a' && character <= 'f'
}
