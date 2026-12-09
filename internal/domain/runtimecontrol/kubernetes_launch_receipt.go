package runtimecontrol

import "time"

type KubernetesLaunchReceipt struct {
	TenantID                 string
	RuntimeID                RuntimeID
	OwnerKey                 OwnerKey
	ImageDigest              string
	SecurityProfileRevision  string
	NetworkPolicyRevision    string
	FencingRevision          uint64
	PodUID                   string
	PersistentVolumeClaimUID string
	ServiceUID               string
	NetworkPolicyUID         string
	LaunchedAt               time.Time
	ObservedAt               time.Time
}

func (value KubernetesLaunchReceipt) Validate() error {
	if !validIdentifier(value.TenantID) || value.RuntimeID.Validate() != nil || value.OwnerKey.Validate() != nil ||
		(Image{Reference: "receipt", Digest: value.ImageDigest}).Validate() != nil ||
		!validIdentifier(value.SecurityProfileRevision) || !validIdentifier(value.NetworkPolicyRevision) || value.FencingRevision == 0 ||
		!validIdentifier(value.PodUID) || !validIdentifier(value.PersistentVolumeClaimUID) || !validIdentifier(value.ServiceUID) ||
		!validIdentifier(value.NetworkPolicyUID) || value.LaunchedAt.IsZero() || value.ObservedAt.IsZero() || value.LaunchedAt.After(value.ObservedAt) {
		return ErrInvalid
	}
	return nil
}

func (value KubernetesLaunchReceipt) Matches(observation Observation) bool {
	return value.Validate() == nil && observation.Driver == DriverKubernetes && value.TenantID == observation.TenantID &&
		value.RuntimeID == observation.RuntimeID && value.OwnerKey == observation.OwnerKey && value.ImageDigest == observation.ImageDigest &&
		value.SecurityProfileRevision == observation.SecurityProfileRevision && value.NetworkPolicyRevision == observation.NetworkPolicyRevision &&
		value.FencingRevision == observation.FencingRevision && value.ObservedAt.Equal(observation.ObservedAt)
}
