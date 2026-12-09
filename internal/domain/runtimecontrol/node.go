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
	NodeID              NodeID
	ExpectedSequence    uint64
	Sequence            uint64
	Status              string
	CapabilitiesJSON    []byte
	LaunchReceipts      []RuntimeLaunchReceipt
	RuntimeObservations []Observation
	ObservedAt          time.Time
}

func (value NodeHeartbeatCommit) Validate() error {
	if value.NodeID == "" || value.NodeID.Validate() != nil || value.Sequence == 0 || value.Sequence <= value.ExpectedSequence ||
		!validIdentifier(value.Status) || len(value.CapabilitiesJSON) == 0 || len(value.CapabilitiesJSON) > 256<<10 || value.ObservedAt.IsZero() {
		return ErrInvalid
	}
	if len(value.LaunchReceipts) > 4096 || len(value.RuntimeObservations) > 4096 {
		return ErrInvalid
	}
	runtimes := make(map[RuntimeID]struct{}, len(value.LaunchReceipts))
	workloads := make(map[string]struct{}, len(value.LaunchReceipts))
	volumes := make(map[string]struct{}, len(value.LaunchReceipts))
	networks := make(map[string]struct{}, len(value.LaunchReceipts))
	for _, receipt := range value.LaunchReceipts {
		if receipt.Validate() != nil || receipt.NodeID != value.NodeID || !receipt.ObservedAt.Equal(value.ObservedAt) ||
			containsRuntimeReceipt(runtimes, receipt.RuntimeID) || containsReceiptResource(workloads, receipt.WorkloadID) ||
			containsReceiptResource(volumes, receipt.VolumeID) || containsReceiptResource(networks, receipt.NetworkID) {
			return ErrInvalid
		}
	}
	observations := make(map[RuntimeID]struct{}, len(value.RuntimeObservations))
	for _, observation := range value.RuntimeObservations {
		if observation.Validate() != nil || observation.Driver != DriverRemoteDocker || observation.NodeID != value.NodeID ||
			!observation.ObservedAt.Equal(value.ObservedAt) || containsRuntimeReceipt(observations, observation.RuntimeID) {
			return ErrInvalid
		}
		_, hasReceipt := runtimes[observation.RuntimeID]
		if (observation.State == StateReady) != hasReceipt {
			return ErrInvalid
		}
	}
	if len(observations) != len(value.RuntimeObservations) || len(runtimes) > len(observations) {
		return ErrInvalid
	}
	return nil
}

func containsRuntimeReceipt(values map[RuntimeID]struct{}, value RuntimeID) bool {
	if _, found := values[value]; found {
		return true
	}
	values[value] = struct{}{}
	return false
}

func containsReceiptResource(values map[string]struct{}, value string) bool {
	if _, found := values[value]; found {
		return true
	}
	values[value] = struct{}{}
	return false
}
