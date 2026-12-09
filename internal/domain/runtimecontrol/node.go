package runtimecontrol

import "time"

type NodeRegistration struct {
	NodeID               NodeID
	PublicKey            string
	RegistrationIssuedAt time.Time
	HeartbeatSequence    uint64
	LastSeenAt           time.Time
}

func (value NodeRegistration) Validate() error {
	if value.NodeID == "" || value.NodeID.Validate() != nil || value.PublicKey == "" || len(value.PublicKey) > 256 ||
		value.RegistrationIssuedAt.IsZero() || value.HeartbeatSequence > 0 && value.LastSeenAt.IsZero() {
		return ErrInvalid
	}
	return nil
}

type NodeHeartbeatCommit struct {
	NodeID           NodeID
	ExpectedSequence uint64
	Sequence         uint64
	Status           string
	CapabilitiesJSON []byte
	ObservedAt       time.Time
}

func (value NodeHeartbeatCommit) Validate() error {
	if value.NodeID == "" || value.NodeID.Validate() != nil || value.Sequence == 0 || value.Sequence <= value.ExpectedSequence ||
		!validIdentifier(value.Status) || len(value.CapabilitiesJSON) == 0 || len(value.CapabilitiesJSON) > 256<<10 || value.ObservedAt.IsZero() {
		return ErrInvalid
	}
	return nil
}
