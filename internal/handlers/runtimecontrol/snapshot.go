package runtimecontrol

import (
	"context"
	"errors"
	"io"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

type SnapshotRepository interface {
	SnapshotByRequest(context.Context, string, string) (domain.RuntimeSnapshot, bool, error)
	RuntimeSnapshotTarget(context.Context, string, domain.RuntimeID) (domain.RuntimeSpec, domain.RuntimeState, error)
	RequestRemoteSnapshot(context.Context, domain.RuntimeSpec, string, string, protocol.SafeCheckpoint, time.Time) (domain.RuntimeSnapshot, error)
}

type SnapshotDispatch struct {
	Snapshot domain.RuntimeSnapshot
	MaxBytes uint64
}

func (value SnapshotDispatch) Validate() error {
	if value.Snapshot.Validate() != nil || value.Snapshot.State != domain.SnapshotRequested || value.MaxBytes == 0 {
		return domain.ErrInvalid
	}
	return nil
}

type NodeSnapshotCapabilities interface {
	ListNodeSnapshotCommands(context.Context, domain.NodeID, uint16) ([]SnapshotDispatch, error)
	IssueSnapshotUpload(context.Context, SnapshotDispatch, time.Time) (domain.ArtifactUploadCapability, error)
	MarkNodeSnapshotCommandsDelivered(context.Context, domain.NodeID, []string, time.Time) error
	ReconcileNodeSnapshots(context.Context, domain.NodeID, []domain.SnapshotObservation, time.Time) error
}

type ArtifactUploadCapabilities interface {
	BeginArtifactUpload(context.Context, string, string, time.Time) (domain.ArtifactUploadClaim, error)
	CompleteArtifactUpload(context.Context, domain.ArtifactUploadResult, string) error
	FailArtifactUpload(context.Context, string, time.Time) error
}

type ArtifactObjectReceipt struct {
	RelativePath  string
	ContentDigest string
	SizeBytes     uint64
}

type ArtifactObjectStore interface {
	Write(context.Context, string, uint64, io.Reader) (ArtifactObjectReceipt, error)
	Remove(context.Context, string) error
}

type SnapshotApplication struct {
	repository SnapshotRepository
	runtimes   RuntimeActivityPort
}

func NewSnapshotApplication(repository SnapshotRepository, runtimes RuntimeActivityPort) (*SnapshotApplication, error) {
	if repository == nil || runtimes == nil {
		return nil, errors.New("Runtime Snapshot dependencies are required")
	}
	return &SnapshotApplication{repository: repository, runtimes: runtimes}, nil
}

func (application *SnapshotApplication) Request(
	ctx context.Context,
	tenantID string,
	request protocol.CreateRuntimeSnapshotRequest,
	now time.Time,
) (protocol.SnapshotCommandAccepted, error) {
	if application == nil || ctx == nil || !ValidScopeIdentifier(tenantID) || !ValidScopeIdentifier(string(request.CommandID)) ||
		!ValidScopeIdentifier(string(request.RuntimeID)) || !ValidScopeIdentifier(string(request.SnapshotID)) || now.IsZero() {
		return protocol.SnapshotCommandAccepted{}, domain.ErrInvalid
	}
	if existing, found, err := application.repository.SnapshotByRequest(ctx, tenantID, string(request.CommandID)); err != nil {
		return protocol.SnapshotCommandAccepted{}, err
	} else if found {
		if existing.RuntimeID != domain.RuntimeID(request.RuntimeID) || existing.SnapshotID != string(request.SnapshotID) {
			return protocol.SnapshotCommandAccepted{}, domain.ErrConflict
		}
		return protocol.SnapshotCommandAccepted{
			CommandID: request.CommandID, RuntimeID: request.RuntimeID, SnapshotID: request.SnapshotID,
			ObservedStatus: snapshotProtocolStatus(existing.State),
		}, nil
	}
	spec, state, err := application.repository.RuntimeSnapshotTarget(ctx, tenantID, domain.RuntimeID(request.RuntimeID))
	if err != nil {
		return protocol.SnapshotCommandAccepted{}, err
	}
	if spec.Driver != domain.DriverRemoteDocker || state != domain.StateReady {
		return protocol.SnapshotCommandAccepted{}, domain.ErrConflict
	}
	activity, err := application.runtimes.QuiesceRuntime(ctx, now.UTC(), tenantID, string(request.RuntimeID))
	if err != nil {
		return protocol.SnapshotCommandAccepted{}, err
	}
	if activity.ActiveRuns != 0 || activity.SafeCheckpoint == nil || activity.SafeCheckpoint.CreatedAt <= 0 ||
		!ValidScopeIdentifier(activity.SafeCheckpoint.CheckpointID) {
		_, _ = application.runtimes.ResumeRuntime(ctx, now.UTC(), tenantID, string(request.RuntimeID))
		return protocol.SnapshotCommandAccepted{}, domain.ErrConflict
	}
	_, err = application.repository.RequestRemoteSnapshot(
		ctx, spec, string(request.CommandID), string(request.SnapshotID), *activity.SafeCheckpoint, now.UTC(),
	)
	if err != nil {
		_, _ = application.runtimes.ResumeRuntime(ctx, now.UTC(), tenantID, string(request.RuntimeID))
		return protocol.SnapshotCommandAccepted{}, err
	}
	return protocol.SnapshotCommandAccepted{
		CommandID: request.CommandID, RuntimeID: request.RuntimeID, SnapshotID: request.SnapshotID,
		ObservedStatus: protocol.SnapshotCreating,
	}, nil
}

func snapshotProtocolStatus(value domain.SnapshotState) protocol.SnapshotStatus {
	switch value {
	case domain.SnapshotReady:
		return protocol.SnapshotReady
	case domain.SnapshotFailed:
		return protocol.SnapshotFailed
	default:
		return protocol.SnapshotCreating
	}
}
