package runtimecontrol

import "time"

type RuntimeCommandKind string

const (
	CommandCreate RuntimeCommandKind = "create"
	CommandStart  RuntimeCommandKind = "start"
	CommandStop   RuntimeCommandKind = "stop"
	CommandDelete RuntimeCommandKind = "delete"
)

func (value RuntimeCommandKind) Validate() error {
	switch value {
	case CommandCreate, CommandStart, CommandStop, CommandDelete:
		return nil
	default:
		return ErrInvalid
	}
}

type RuntimeCommandStatus string

const (
	CommandPending   RuntimeCommandStatus = "pending"
	CommandDelivered RuntimeCommandStatus = "delivered"
	CommandCompleted RuntimeCommandStatus = "completed"
	CommandFailed    RuntimeCommandStatus = "failed"
)

func (value RuntimeCommandStatus) Validate() error {
	switch value {
	case CommandPending, CommandDelivered, CommandCompleted, CommandFailed:
		return nil
	default:
		return ErrInvalid
	}
}

type QueuedRuntimeCommand struct {
	CommandID   string
	Kind        RuntimeCommandKind
	Order       uint16
	Status      RuntimeCommandStatus
	Reason      string
	Sleep       bool
	Owner       Owner
	Spec        RuntimeSpec
	CreatedAt   time.Time
	DeliveredAt time.Time
}

func (value QueuedRuntimeCommand) Validate() error {
	if !validIdentifier(value.CommandID) || value.Kind.Validate() != nil || value.Order == 0 ||
		value.Status != CommandPending && value.Status != CommandDelivered || value.Owner.Validate() != nil ||
		value.Spec.Validate() != nil || value.Owner.TenantID != value.Spec.TenantID || value.Spec.Driver != DriverRemoteDocker ||
		value.CreatedAt.IsZero() || value.Status == CommandPending && !value.DeliveredAt.IsZero() ||
		value.Status == CommandDelivered && value.DeliveredAt.IsZero() {
		return ErrInvalid
	}
	if value.Kind == CommandStop {
		if !validIdentifier(value.Reason) {
			return ErrInvalid
		}
	} else if value.Reason != "" || value.Sleep {
		return ErrInvalid
	}
	return nil
}

type RuntimeCommandObservation struct {
	RuntimeID       RuntimeID
	OwnerKey        OwnerKey
	FencingRevision uint64
	Status          string
}

func (value RuntimeCommandObservation) Validate() error {
	if value.RuntimeID.Validate() != nil || value.OwnerKey.Validate() != nil || value.FencingRevision == 0 || !validIdentifier(value.Status) {
		return ErrInvalid
	}
	return nil
}
