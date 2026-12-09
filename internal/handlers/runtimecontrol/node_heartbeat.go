package runtimecontrol

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

type NodeHeartbeatCapabilities interface {
	NodeRegistrationCapabilities
	ResolveRuntimeAssignmentCapabilities
	CommitNodeHeartbeat(context.Context, domain.NodeHeartbeatCommit) error
}

type NodeCommandCapabilities interface {
	NodeHeartbeatCapabilities
	NodeSnapshotCapabilities
	ReconcileNodeCommands(context.Context, domain.NodeID, []domain.RuntimeCommandObservation, time.Time) error
	ListNodeCommands(context.Context, domain.NodeID, uint16) ([]domain.QueuedRuntimeCommand, error)
	MarkNodeCommandsDelivered(context.Context, domain.NodeID, []string, time.Time) error
}

type RuntimeConnection struct {
	Driver                 domain.DriverKind
	TenantID               string
	UserID                 string
	ExecutionProfile       string
	RuntimeID              string
	NodeID                 string
	Endpoint               string
	AccessToken            string
	AccessExpiresAt        time.Time
	PrincipalAccessToken   string
	PrincipalExpiresAt     time.Time
	ControlToken           string
	ControlExpiresAt       time.Time
	FencingRevision        uint64
	AuthorizationRevision  string
	SupportsEncryptedRelay bool
}

func (value RuntimeConnection) String() string {
	return fmt.Sprintf("RuntimeConnection{driver:%q, tenant_id:%q, user_id:%q, execution_profile:%q, runtime_id:%q, node_id:%q, endpoint:%q, access_token:[redacted], principal_access_token:[redacted], control_token:[redacted], access_expires_at:%s, principal_expires_at:%s, control_expires_at:%s, fencing_revision:%d, authorization_revision:%q, supports_encrypted_relay:%t}",
		value.Driver, value.TenantID, value.UserID, value.ExecutionProfile, value.RuntimeID, value.NodeID, value.Endpoint, value.AccessExpiresAt.UTC().Format(time.RFC3339),
		value.PrincipalExpiresAt.UTC().Format(time.RFC3339), value.ControlExpiresAt.UTC().Format(time.RFC3339), value.FencingRevision, value.AuthorizationRevision, value.SupportsEncryptedRelay)
}

func (value RuntimeConnection) GoString() string { return value.String() }

func (value RuntimeConnection) Format(state fmt.State, _ rune) {
	_, _ = state.Write([]byte(value.String()))
}

type RuntimeConnectionPublisher interface {
	ValidateNodeConnections(domain.NodeID, []RuntimeConnection, time.Time) error
	ReplaceNodeConnections(domain.NodeID, []RuntimeConnection)
}

type NodeRelayCommandSource interface {
	RelayCommands(domain.NodeID, time.Time) ([]protocol.NodeCommand, error)
}

type NodeCommandResponseSigner interface {
	SignNodeResponse(protocol.NodeID, *protocol.NodeHeartbeatResponse, time.Time) error
}

func ProcessNodeHeartbeat(
	ctx context.Context,
	capabilities NodeCommandCapabilities,
	authority RuntimePrincipalAuthority,
	connections RuntimeConnectionPublisher,
	relayCommands NodeRelayCommandSource,
	commandSigner NodeCommandResponseSigner,
	request protocol.NodeHeartbeatRequest,
	now time.Time,
) (protocol.NodeHeartbeatResponse, error) {
	if ctx == nil || capabilities == nil || authority == nil || connections == nil || relayCommands == nil || commandSigner == nil || now.IsZero() || !validProtocolNodeStatus(request.Status) ||
		!validNodeCapabilities(request.Capabilities) || len(request.ActiveLeases) > 4096 || len(request.ObservedSnapshots) > 4096 ||
		len(request.ObservedRuntimes) > 4096 {
		return protocol.NodeHeartbeatResponse{}, domain.ErrInvalid
	}
	registration, err := capabilities.LoadNodeRegistration(ctx, domain.NodeID(request.NodeID))
	if err != nil {
		return protocol.NodeHeartbeatResponse{}, err
	}
	if err := VerifyNodeHeartbeat(request, registration, now); err != nil {
		return protocol.NodeHeartbeatResponse{}, err
	}
	leases, err := validateHeartbeatLeases(request)
	if err != nil {
		return protocol.NodeHeartbeatResponse{}, err
	}
	publishedConnections := make([]RuntimeConnection, 0, len(request.ObservedRuntimes))
	launchReceipts := make([]domain.RuntimeLaunchReceipt, 0, len(request.ObservedRuntimes))
	runtimeObservations := make([]domain.Observation, 0, len(request.ObservedRuntimes))
	for _, observation := range request.ObservedRuntimes {
		lease, found := leases[string(observation.Runtime.RuntimeID)]
		if !found || !validProtocolRuntimeStatus(observation.Runtime.Status) || lease != observation.Runtime.Lease || observation.Runtime.NodeID != request.NodeID ||
			observation.Runtime.RuntimeOwnerKey != observation.Runtime.Lease.RuntimeOwnerKey || observation.Runtime.Spec.Driver != protocol.RuntimeDriverDocker {
			return protocol.NodeHeartbeatResponse{}, domain.ErrObservationDrift
		}
		input := RuntimePrincipalObservation{
			RuntimeID: domain.RuntimeID(observation.Runtime.RuntimeID), OwnerKey: domain.OwnerKey(observation.Runtime.RuntimeOwnerKey),
			NodeID: domain.NodeID(request.NodeID), FencingRevision: observation.Runtime.Lease.FencingToken,
			Audience: domain.RuntimePrincipalAudience,
		}
		var owner domain.Owner
		var spec domain.RuntimeSpec
		if observation.Runtime.Status == protocol.RuntimeReady {
			if observation.LaunchReceipt == nil || observation.PrincipalAccess == nil || observation.Access == nil || observation.ControlAccess == nil || observation.ControlEndpoint == nil {
				return protocol.NodeHeartbeatResponse{}, ErrRuntimePrincipalRejected
			}
			input.AccessToken = observation.PrincipalAccess.DPoPAccessToken
			input.Audience = observation.PrincipalAccess.Audience
			assignment, principal, err := ValidateRuntimePrincipalObservation(ctx, capabilities, authority, input, now)
			if err != nil {
				return protocol.NodeHeartbeatResponse{}, err
			}
			if assignment.Spec.Driver != domain.DriverRemoteDocker || observation.Runtime.Spec.Image.Digest != assignment.Spec.Image.Digest ||
				!principalAccessMatches(*observation.PrincipalAccess, principal) {
				return protocol.NodeHeartbeatResponse{}, ErrRuntimePrincipalRejected
			}
			owner, spec = assignment.Owner, assignment.Spec
			receipt, err := validateRuntimeLaunchReceipt(*observation.LaunchReceipt, observation, assignment.Spec, now)
			if err != nil {
				return protocol.NodeHeartbeatResponse{}, err
			}
			launchReceipts = append(launchReceipts, receipt)
			publishedConnections = append(publishedConnections, RuntimeConnection{
				Driver:   domain.DriverRemoteDocker,
				TenantID: assignment.Owner.TenantID, UserID: assignment.Owner.UserID, ExecutionProfile: assignment.Owner.ExecutionProfile,
				RuntimeID: string(assignment.Spec.RuntimeID), NodeID: string(assignment.Spec.NodeID), Endpoint: *observation.ControlEndpoint,
				AccessToken: observation.Access.Token, AccessExpiresAt: time.UnixMilli(int64(observation.Access.ExpiresAt)).UTC(),
				PrincipalAccessToken: observation.PrincipalAccess.DPoPAccessToken, PrincipalExpiresAt: principal.ExpiresAt,
				ControlToken: observation.ControlAccess.Token, ControlExpiresAt: time.UnixMilli(int64(observation.ControlAccess.ExpiresAt)).UTC(),
				FencingRevision: assignment.Spec.FencingRevision, AuthorizationRevision: principal.AuthorizationRevision,
				SupportsEncryptedRelay: request.Capabilities.SupportsEncryptedRelay,
			})
		} else {
			if observation.LaunchReceipt != nil || observation.PrincipalAccess != nil || observation.Access != nil || observation.ControlAccess != nil || observation.ControlEndpoint != nil {
				return protocol.NodeHeartbeatResponse{}, ErrRuntimePrincipalRejected
			}
			resolvedOwner, resolvedSpec, err := capabilities.ResolveRuntimeAssignment(ctx, input.RuntimeID, input.OwnerKey, input.NodeID, input.FencingRevision)
			if err != nil || resolvedOwner.Validate() != nil || resolvedSpec.Validate() != nil || resolvedSpec.Driver != domain.DriverRemoteDocker ||
				observation.Runtime.Spec.Image.Digest != resolvedSpec.Image.Digest {
				return protocol.NodeHeartbeatResponse{}, domain.ErrObservationDrift
			}
			owner, spec = resolvedOwner, resolvedSpec
		}
		state, err := observedRuntimeState(observation.Runtime.Status)
		if err != nil || owner.Validate() != nil || spec.Validate() != nil {
			return protocol.NodeHeartbeatResponse{}, domain.ErrObservationDrift
		}
		endpoint := ""
		if observation.ControlEndpoint != nil {
			endpoint = *observation.ControlEndpoint
		}
		runtimeObservations = append(runtimeObservations, domain.Observation{
			TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, Driver: spec.Driver, NodeID: spec.NodeID,
			ImageDigest: spec.Image.Digest, SecurityProfileRevision: spec.SecurityProfileRevision,
			NetworkPolicyRevision: spec.NetworkPolicyRevision, FencingRevision: spec.FencingRevision,
			State: state, Endpoint: endpoint, ObservedAt: now.UTC(),
		})
	}
	snapshotObservations, err := validateSnapshotObservations(request, now)
	if err != nil {
		return protocol.NodeHeartbeatResponse{}, err
	}
	if err := connections.ValidateNodeConnections(domain.NodeID(request.NodeID), publishedConnections, now); err != nil {
		return protocol.NodeHeartbeatResponse{}, domain.ErrObservationDrift
	}
	capabilitiesJSON, err := json.Marshal(request.Capabilities)
	if err != nil {
		return protocol.NodeHeartbeatResponse{}, domain.ErrInvalid
	}
	commit := domain.NodeHeartbeatCommit{
		NodeID: domain.NodeID(request.NodeID), ExpectedSequence: registration.HeartbeatSequence, Sequence: request.Sequence,
		Status: string(request.Status), CapabilitiesJSON: capabilitiesJSON, LaunchReceipts: launchReceipts,
		RuntimeObservations: runtimeObservations, ObservedAt: now.UTC(),
	}
	durableCommands, runtimeDelivered, snapshotDelivered, err := prepareDurableNodeCommands(ctx, capabilities, authority, request, snapshotObservations, now)
	if err != nil {
		return protocol.NodeHeartbeatResponse{}, err
	}
	relay, err := relayCommands.RelayCommands(domain.NodeID(request.NodeID), now)
	if err != nil {
		return protocol.NodeHeartbeatResponse{}, err
	}
	durableCommands = append(durableCommands, relay...)
	durableCommands = append(durableCommands, renewalCommands(request, now)...)
	response := protocol.NodeHeartbeatResponse{
		AcknowledgedSequence: request.Sequence, AcknowledgedAt: protocol.UnixMillis(now.UTC().UnixMilli()), Commands: durableCommands,
	}
	if err := commandSigner.SignNodeResponse(request.NodeID, &response, now); err != nil {
		return protocol.NodeHeartbeatResponse{}, err
	}
	if err := capabilities.MarkNodeCommandsDelivered(ctx, domain.NodeID(request.NodeID), runtimeDelivered, now); err != nil {
		return protocol.NodeHeartbeatResponse{}, err
	}
	if err := capabilities.MarkNodeSnapshotCommandsDelivered(ctx, domain.NodeID(request.NodeID), snapshotDelivered, now); err != nil {
		return protocol.NodeHeartbeatResponse{}, err
	}
	if err := capabilities.CommitNodeHeartbeat(ctx, commit); err != nil {
		return protocol.NodeHeartbeatResponse{}, err
	}
	connections.ReplaceNodeConnections(domain.NodeID(request.NodeID), publishedConnections)
	return response, nil
}

func observedRuntimeState(status protocol.RuntimeStatus) (domain.RuntimeState, error) {
	switch status {
	case protocol.RuntimeRequested, protocol.RuntimeCreating, protocol.RuntimeStarting:
		return domain.StateProvisioning, nil
	case protocol.RuntimeReady:
		return domain.StateReady, nil
	case protocol.RuntimeStopping, protocol.RuntimeDeleting:
		return domain.StateStopping, nil
	case protocol.RuntimeStopped:
		return domain.StateStopped, nil
	case protocol.RuntimeFailed:
		return domain.StateFailed, nil
	default:
		return "", domain.ErrInvalid
	}
}

func validateSnapshotObservations(
	request protocol.NodeHeartbeatRequest,
	now time.Time,
) ([]domain.SnapshotObservation, error) {
	values := make([]domain.SnapshotObservation, 0, len(request.ObservedSnapshots))
	for _, snapshot := range request.ObservedSnapshots {
		if snapshot.SourceNodeID != request.NodeID || snapshot.FencingToken == 0 || snapshot.Checkpoint.CreatedAt <= 0 ||
			time.UnixMilli(int64(snapshot.Checkpoint.CreatedAt)).UTC().After(now.UTC()) || snapshot.CreatedAt <= 0 ||
			time.UnixMilli(int64(snapshot.CreatedAt)).UTC().After(now.UTC()) {
			return nil, domain.ErrObservationDrift
		}
		value := domain.SnapshotObservation{
			SnapshotID: string(snapshot.SnapshotID), RuntimeID: domain.RuntimeID(snapshot.RuntimeID), OwnerKey: domain.OwnerKey(snapshot.RuntimeOwnerKey),
			NodeID: domain.NodeID(snapshot.SourceNodeID), FencingRevision: snapshot.FencingToken, CheckpointID: snapshot.Checkpoint.CheckpointID,
			CheckpointAt: time.UnixMilli(int64(snapshot.Checkpoint.CreatedAt)).UTC(), ObservedAt: now.UTC(),
		}
		switch snapshot.Status {
		case protocol.SnapshotReady:
			if snapshot.ArtifactUploadID == nil || snapshot.ContentDigest == nil || snapshot.SizeBytes == nil {
				return nil, domain.ErrObservationDrift
			}
			value.State = domain.SnapshotReady
			value.ArtifactUploadID, value.ContentDigest, value.SizeBytes = *snapshot.ArtifactUploadID, *snapshot.ContentDigest, *snapshot.SizeBytes
		case protocol.SnapshotFailed:
			if snapshot.ArtifactUploadID != nil || snapshot.ContentDigest != nil || snapshot.SizeBytes != nil {
				return nil, domain.ErrObservationDrift
			}
			value.State = domain.SnapshotFailed
		default:
			return nil, domain.ErrObservationDrift
		}
		if value.Validate() != nil {
			return nil, domain.ErrObservationDrift
		}
		values = append(values, value)
	}
	return values, nil
}

func validateRuntimeLaunchReceipt(
	receipt protocol.RuntimeLaunchReceipt,
	observation protocol.RuntimeObservation,
	spec domain.RuntimeSpec,
	now time.Time,
) (domain.RuntimeLaunchReceipt, error) {
	launchedAt := time.UnixMilli(int64(receipt.LaunchedAt)).UTC()
	runtimeCreatedAt := time.UnixMilli(int64(observation.Runtime.CreatedAt)).UTC()
	expectedVolumeID := fmt.Sprintf("praxis-owner-%x-data", sha256.Sum256([]byte(spec.OwnerKey)))
	if receipt.RuntimeID != protocol.RuntimeID(spec.RuntimeID) || receipt.NodeID != protocol.NodeID(spec.NodeID) ||
		receipt.Driver != protocol.RuntimeDriverDocker || receipt.ImageDigest != spec.Image.Digest ||
		receipt.SecurityProfileRevision != spec.SecurityProfileRevision || receipt.NetworkPolicyRevision != spec.NetworkPolicyRevision ||
		receipt.FencingToken != spec.FencingRevision || receipt.VolumeID != expectedVolumeID ||
		launchedAt.Before(runtimeCreatedAt.Add(-time.Minute)) || launchedAt.After(now.UTC()) {
		return domain.RuntimeLaunchReceipt{}, domain.ErrObservationDrift
	}
	value := domain.RuntimeLaunchReceipt{
		TenantID: spec.TenantID, RuntimeID: spec.RuntimeID, OwnerKey: spec.OwnerKey, NodeID: spec.NodeID,
		Driver: spec.Driver, ImageDigest: receipt.ImageDigest, SecurityProfileRevision: receipt.SecurityProfileRevision,
		NetworkPolicyRevision: receipt.NetworkPolicyRevision, FencingRevision: receipt.FencingToken,
		WorkloadID: receipt.WorkloadID, VolumeID: receipt.VolumeID, NetworkID: receipt.NetworkID,
		LaunchedAt: launchedAt, ObservedAt: now.UTC(),
	}
	if value.Validate() != nil {
		return domain.RuntimeLaunchReceipt{}, domain.ErrObservationDrift
	}
	return value, nil
}

func prepareDurableNodeCommands(
	ctx context.Context,
	capabilities NodeCommandCapabilities,
	authority RuntimePrincipalAuthority,
	request protocol.NodeHeartbeatRequest,
	snapshotObservations []domain.SnapshotObservation,
	now time.Time,
) ([]protocol.NodeCommand, []string, []string, error) {
	observations := make([]domain.RuntimeCommandObservation, 0, len(request.ObservedRuntimes))
	for _, observation := range request.ObservedRuntimes {
		observations = append(observations, domain.RuntimeCommandObservation{
			RuntimeID: domain.RuntimeID(observation.Runtime.RuntimeID), FencingRevision: observation.Runtime.Lease.FencingToken,
			OwnerKey: domain.OwnerKey(observation.Runtime.RuntimeOwnerKey), Status: string(observation.Runtime.Status),
		})
	}
	nodeID := domain.NodeID(request.NodeID)
	if err := capabilities.ReconcileNodeCommands(ctx, nodeID, observations, now); err != nil {
		return nil, nil, nil, err
	}
	if err := capabilities.ReconcileNodeSnapshots(ctx, nodeID, snapshotObservations, now); err != nil {
		return nil, nil, nil, err
	}
	queued, err := capabilities.ListNodeCommands(ctx, nodeID, 32)
	if err != nil {
		return nil, nil, nil, err
	}
	commands := make([]protocol.NodeCommand, 0, 32)
	runtimeDelivered := make([]string, 0, len(queued))
	for _, command := range queued {
		value, err := buildDurableNodeCommand(ctx, authority, command, now)
		if err != nil {
			return nil, nil, nil, err
		}
		commands = append(commands, value)
		runtimeDelivered = append(runtimeDelivered, command.CommandID)
	}
	snapshotQueued, err := capabilities.ListNodeSnapshotCommands(ctx, nodeID, uint16(32-len(commands)))
	if err != nil {
		return nil, nil, nil, err
	}
	snapshotDelivered := make([]string, 0, len(snapshotQueued))
	for _, snapshot := range snapshotQueued {
		capability, err := capabilities.IssueSnapshotUpload(ctx, snapshot, now)
		if err != nil {
			return nil, nil, nil, err
		}
		value, err := buildSnapshotNodeCommand(snapshot, capability, now)
		if err != nil {
			return nil, nil, nil, err
		}
		commands = append(commands, value)
		snapshotDelivered = append(snapshotDelivered, snapshot.Snapshot.NodeCommandID)
	}
	return commands, runtimeDelivered, snapshotDelivered, nil
}

func buildSnapshotNodeCommand(
	dispatch SnapshotDispatch,
	capability domain.ArtifactUploadCapability,
	now time.Time,
) (protocol.NodeCommand, error) {
	if dispatch.Validate() != nil || capability.Validate() != nil || capability.SnapshotID != dispatch.Snapshot.NodeSnapshotID ||
		capability.RuntimeID != dispatch.Snapshot.RuntimeID || capability.NodeID != dispatch.Snapshot.NodeID || !capability.ExpiresAt.After(now.UTC()) {
		return protocol.NodeCommand{}, domain.ErrInvalid
	}
	lease := protocol.RuntimeLease{
		LeaseID: protocol.LeaseID("lease_" + dispatch.Snapshot.NodeCommandID), RuntimeOwnerKey: protocol.RuntimeOwnerKey(dispatch.Snapshot.OwnerKey),
		RuntimeID: protocol.RuntimeID(dispatch.Snapshot.RuntimeID), NodeID: protocol.NodeID(dispatch.Snapshot.NodeID),
		FencingToken: dispatch.Snapshot.FencingRevision, IssuedAt: protocol.UnixMillis(now.UTC().UnixMilli()),
		ExpiresAt: protocol.UnixMillis(now.UTC().Add(2 * time.Minute).UnixMilli()),
	}
	command := protocol.CreateSnapshotCommand{
		CommandID: protocol.CommandID(dispatch.Snapshot.NodeCommandID), SnapshotID: protocol.SnapshotID(dispatch.Snapshot.NodeSnapshotID), Lease: lease,
		Checkpoint: protocol.SafeCheckpoint{
			CheckpointID: dispatch.Snapshot.CheckpointID, CreatedAt: protocol.UnixMillis(dispatch.Snapshot.CheckpointCreated.UnixMilli()),
		},
		Upload: protocol.ArtifactUploadCapability{
			UploadID: capability.UploadID, BearerToken: capability.Token, Purpose: protocol.ArtifactUploadRuntimeSnapshot,
			RuntimeID: protocol.RuntimeID(capability.RuntimeID), SnapshotID: protocol.SnapshotID(capability.SnapshotID), NodeID: protocol.NodeID(capability.NodeID),
			MaxBytes: capability.MaxBytes, ExpiresAt: protocol.UnixMillis(capability.ExpiresAt.UnixMilli()),
		},
	}
	return protocol.NewSnapshotNodeCommand(protocol.NewCreateSnapshotCommand(command)), nil
}

func buildDurableNodeCommand(
	ctx context.Context,
	authority RuntimePrincipalAuthority,
	command domain.QueuedRuntimeCommand,
	now time.Time,
) (protocol.NodeCommand, error) {
	if command.Validate() != nil {
		return protocol.NodeCommand{}, domain.ErrInvalid
	}
	lease := protocol.RuntimeLease{
		LeaseID: protocol.LeaseID("lease_" + command.CommandID), RuntimeOwnerKey: protocol.RuntimeOwnerKey(command.Spec.OwnerKey),
		RuntimeID: protocol.RuntimeID(command.Spec.RuntimeID), NodeID: protocol.NodeID(command.Spec.NodeID), FencingToken: command.Spec.FencingRevision,
		IssuedAt: protocol.UnixMillis(now.UTC().UnixMilli()), ExpiresAt: protocol.UnixMillis(now.UTC().Add(2 * time.Minute).UnixMilli()),
	}
	commandID := protocol.CommandID(command.CommandID)
	var lifecycle protocol.RuntimeLifecycleCommand
	switch command.Kind {
	case domain.CommandCreate:
		lifecycle = protocol.NewCreateRuntimeCommand(protocol.CreateRuntimeCommand{
			CommandID: commandID, Lease: lease,
			Spec: protocol.RuntimeSpec{
				Driver: protocol.RuntimeDriverDocker,
				Image:  protocol.OCIImage{Reference: command.Spec.Image.Reference, Digest: command.Spec.Image.Digest},
				Resources: protocol.RuntimeResources{
					CPUMillis: uint32(command.Spec.Resources.CPUCount) * 1000, MemoryBytes: uint64(command.Spec.Resources.MemoryBytes),
					VolumeBytes: uint64(command.Spec.Resources.VolumeBytes), PIDsLimit: command.Spec.Resources.PIDLimit,
				},
				SecurityProfileRevision: command.Spec.SecurityProfileRevision,
				NetworkPolicyRevision:   command.Spec.NetworkPolicyRevision,
			},
		})
	case domain.CommandStart:
		credential, err := authority.IssueRuntimeBootstrap(ctx, command.Owner, command.Spec, now)
		if err != nil {
			return protocol.NodeCommand{}, err
		}
		lifecycle = protocol.NewStartRuntimeCommand(protocol.StartRuntimeCommand{
			CommandID: commandID, Lease: lease,
			Identity: protocol.RuntimeIdentityBootstrap{
				IdentityEndpoint: credential.IdentityEndpoint, BootstrapID: credential.BootstrapID, BootstrapSecret: credential.BootstrapSecret,
				Audience: credential.Audience, ExecutionProfile: credential.ExecutionProfile,
				ExpiresAt: protocol.UnixMillis(credential.ExpiresAt.UTC().UnixMilli()),
			},
		})
	case domain.CommandStop:
		lifecycle = protocol.NewStopRuntimeCommand(protocol.StopRuntimeCommand{
			CommandID: commandID, Lease: lease, Reason: command.Reason, Sleep: command.Sleep,
		})
	case domain.CommandDelete:
		lifecycle = protocol.NewDeleteRuntimeCommand(protocol.DeleteRuntimeCommand{CommandID: commandID, Lease: lease})
	default:
		return protocol.NodeCommand{}, domain.ErrInvalid
	}
	return protocol.NewRuntimeNodeCommand(lifecycle), nil
}

func renewalCommands(request protocol.NodeHeartbeatRequest, now time.Time) []protocol.NodeCommand {
	now = now.UTC()
	commands := make([]protocol.NodeCommand, 0, len(request.ActiveLeases))
	issuedAt := now.Truncate(30 * time.Second)
	expiresAt := issuedAt.Add(2 * time.Minute)
	for _, lease := range request.ActiveLeases {
		if time.UnixMilli(int64(lease.ExpiresAt)).UTC().After(now.Add(time.Minute)) {
			continue
		}
		digest := sha256.Sum256([]byte("praxis-runtime-lease-renewal-v1\x00" + string(request.NodeID) + "\x00" + string(lease.RuntimeID) + "\x00" +
			strconv.FormatUint(lease.FencingToken, 10) + "\x00" + strconv.FormatInt(issuedAt.UnixMilli(), 10)))
		identifier := base64.RawURLEncoding.EncodeToString(digest[:18])
		renewal := protocol.RuntimeLease{
			LeaseID: protocol.LeaseID("lease_" + identifier), RuntimeOwnerKey: lease.RuntimeOwnerKey, RuntimeID: lease.RuntimeID,
			NodeID: request.NodeID, FencingToken: lease.FencingToken, IssuedAt: protocol.UnixMillis(issuedAt.UnixMilli()), ExpiresAt: protocol.UnixMillis(expiresAt.UnixMilli()),
		}
		command := protocol.NewRenewRuntimeLeaseCommand(protocol.RenewRuntimeLeaseCommand{
			CommandID: protocol.CommandID("cmd_" + identifier), Lease: renewal,
		})
		commands = append(commands, protocol.NewRuntimeNodeCommand(command))
	}
	return commands
}

func validateHeartbeatLeases(request protocol.NodeHeartbeatRequest) (map[string]protocol.RuntimeLease, error) {
	leases := make(map[string]protocol.RuntimeLease, len(request.ActiveLeases))
	for _, lease := range request.ActiveLeases {
		key := string(lease.RuntimeID)
		if key == "" || lease.RuntimeOwnerKey == "" || lease.NodeID != request.NodeID || lease.FencingToken == 0 ||
			lease.LeaseID == "" || int64(lease.IssuedAt) <= 0 || int64(lease.ExpiresAt) <= int64(lease.IssuedAt) || int64(lease.ExpiresAt) <= int64(request.SentAt) {
			return nil, domain.ErrObservationDrift
		}
		if _, duplicate := leases[key]; duplicate {
			return nil, domain.ErrObservationDrift
		}
		leases[key] = lease
	}
	if len(leases) != len(request.ObservedRuntimes) {
		return nil, domain.ErrObservationDrift
	}
	return leases, nil
}

func principalAccessMatches(access protocol.RuntimePrincipalAccess, principal domain.RuntimePrincipal) bool {
	return access.TenantID == principal.TenantID && access.UserID == principal.UserID &&
		domain.RuntimeID(access.RuntimeID) == principal.RuntimeID && access.ExecutionProfile == principal.ExecutionProfile &&
		access.Audience == principal.Audience && access.FencingRevision == principal.FencingRevision &&
		access.AuthorizationRevision == principal.AuthorizationRevision && access.PublicKeyThumbprint == principal.PublicKeyThumbprint &&
		int64(access.ExpiresAt) == principal.ExpiresAt.UTC().UnixMilli()
}

func validProtocolNodeStatus(value protocol.NodeStatus) bool {
	switch value {
	case protocol.NodeOnline, protocol.NodeBusy, protocol.NodeSleeping, protocol.NodeOffline:
		return true
	default:
		return false
	}
}

func validProtocolRuntimeStatus(value protocol.RuntimeStatus) bool {
	switch value {
	case protocol.RuntimeRequested, protocol.RuntimeCreating, protocol.RuntimeStarting, protocol.RuntimeReady,
		protocol.RuntimeStopping, protocol.RuntimeStopped, protocol.RuntimeFailed, protocol.RuntimeDeleting:
		return true
	default:
		return false
	}
}
