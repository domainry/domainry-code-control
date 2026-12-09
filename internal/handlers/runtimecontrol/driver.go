package runtimecontrol

import (
	"context"
	"errors"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

var ErrRuntimeNotFound = errors.New("runtime not found")

type RuntimeDriver interface {
	Provision(context.Context, ProvisionRequest) (domain.Observation, error)
	Stop(context.Context, domain.Identity) (domain.Observation, error)
	Remove(context.Context, domain.Identity) error
	Inspect(context.Context, domain.RuntimeSpec) (domain.Observation, error)
}

type RuntimeBootstrap interface {
	Deliver(context.Context, func([]byte) error) error
}

type ProvisionRequest struct {
	Spec      domain.RuntimeSpec
	Bootstrap RuntimeBootstrap
}

type RuntimeSnapshotDriver interface {
	CreateSnapshot(context.Context, domain.Identity, SnapshotRequest) (SnapshotReceipt, error)
}

type RuntimeExecDriver interface {
	ExecuteDiagnostic(context.Context, domain.Identity, DiagnosticRequest) (DiagnosticReceipt, error)
}

type RuntimeQuotaDriver interface {
	InspectQuota(context.Context, domain.Identity) (QuotaObservation, error)
}

type RuntimeRelayDriver interface {
	ConnectRelay(context.Context, domain.Identity, RelayTicket) (RelayReceipt, error)
}

type SnapshotRequest struct {
	SnapshotID       string
	CheckpointDigest string
}

type SnapshotReceipt struct {
	SnapshotID string
	Digest     string
	SizeBytes  int64
	CreatedAt  time.Time
}

type DiagnosticRequest struct {
	Operation string
}

type DiagnosticReceipt struct {
	Operation string
	ExitCode  int
	Output    []byte
}

type QuotaObservation struct {
	LimitBytes int64
	UsedBytes  int64
	ObservedAt time.Time
}

type RelayTicket struct {
	TicketID  string
	Audience  string
	ExpiresAt time.Time
}

type RelayReceipt struct {
	RouteID     string
	ConnectedAt time.Time
}
