package runtimecontrol

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

var (
	ErrWorkspaceRuntimeUnavailable = errors.New("Workspace Runtime is unavailable")
	ErrWorkspaceRuntimeRejected    = errors.New("Workspace Runtime request was rejected")
)

type WorkspaceRepository interface {
	Reserve(context.Context, domain.Owner, domain.RuntimeSpec) (domain.RuntimeSpec, error)
	RuntimeForOwner(context.Context, domain.Owner) (domain.RuntimeSpec, domain.RuntimeState, error)
	SelectRuntimeNode(context.Context, protocol.RuntimeResources, time.Time) (domain.NodeID, error)
	ListNodeDirectory(context.Context) ([]protocol.NodeSummary, error)
	FindWorkspaceCommand(context.Context, string, string, string) (domain.WorkspaceCommandRecord, bool, error)
	CreateWorkspaceCommand(context.Context, domain.Owner, domain.Workspace, domain.WorkspaceCommandRecord) (domain.Workspace, bool, error)
	RequestWorkspaceState(context.Context, string, string, domain.WorkspaceID, domain.WorkspaceCommandRecord, domain.WorkspaceDesiredState, domain.WorkspaceState, bool, time.Time) (domain.Workspace, bool, error)
	GetWorkspaceForUser(context.Context, string, string, domain.WorkspaceID) (domain.Workspace, error)
	ListWorkspacesForUser(context.Context, string, string, *domain.WorkspaceID, uint32) ([]domain.Workspace, *domain.WorkspaceID, error)
	ListWorkspacesForReconciliation(context.Context, uint16) ([]domain.WorkspaceReconciliation, error)
	ApplyWorkspaceObservation(context.Context, string, domain.Workspace, uint64, bool) error
	RepositoryBinding(context.Context, string, string) (domain.RepositoryBinding, error)
}

type WorkspaceRuntimePolicy interface {
	RuntimeDriver() domain.DriverKind
	Profile(string) (protocol.RuntimeProfile, bool)
	AllowsAgent(string, protocol.CodingAgentMode) bool
	ControlConfiguration() protocol.ControlConfiguration
	GitRepositoryBrokerOrigin() string
	RuntimeSpec(string, domain.RuntimeID, domain.OwnerKey, domain.NodeID, string) (domain.RuntimeSpec, error)
}

type WorkspaceRuntimePort interface {
	ExecuteWorkspaceCommand(context.Context, time.Time, string, string, protocol.RuntimeWorkspaceCommand, protocol.CommandID, protocol.WorkspaceID) (protocol.RuntimeWorkspaceCommandResult, error)
}

type WorkspaceApplication struct {
	repository WorkspaceRepository
	policy     WorkspaceRuntimePolicy
	runtimes   WorkspaceRuntimePort
}

func NewWorkspaceApplication(repository WorkspaceRepository, policy WorkspaceRuntimePolicy, runtimes WorkspaceRuntimePort) (*WorkspaceApplication, error) {
	if repository == nil || policy == nil || runtimes == nil {
		return nil, errors.New("Workspace application dependencies are required")
	}
	return &WorkspaceApplication{repository: repository, policy: policy, runtimes: runtimes}, nil
}

func (application *WorkspaceApplication) Configuration() protocol.ControlConfiguration {
	return application.policy.ControlConfiguration()
}

func (application *WorkspaceApplication) Nodes(ctx context.Context) (protocol.NodeList, error) {
	items, err := application.repository.ListNodeDirectory(ctx)
	if err != nil {
		return protocol.NodeList{}, err
	}
	return protocol.NodeList{Items: items}, nil
}

func (application *WorkspaceApplication) Execute(
	ctx context.Context,
	tenantID string,
	userID string,
	command protocol.WorkspaceCommand,
	now time.Time,
) (protocol.WorkspaceCommandResult, error) {
	if application == nil || ctx == nil || !ValidTenantID(tenantID) || !ValidScopeIdentifier(userID) || now.IsZero() {
		return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
	}
	switch command.Command() {
	case "create":
		input, ok := command.Params().(protocol.CreateWorkspaceCommand)
		if !ok {
			return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
		}
		return application.create(ctx, tenantID, userID, command, input, now.UTC())
	case "start", "stop", "sleep", "resume":
		input, ok := command.Params().(protocol.WorkspaceIdentityCommand)
		if !ok {
			return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
		}
		return application.requestState(ctx, tenantID, userID, command, input.CommandID, input.WorkspaceID, now.UTC())
	case "delete":
		input, ok := command.Params().(protocol.DeleteWorkspaceCommand)
		if !ok {
			return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
		}
		return application.requestState(ctx, tenantID, userID, command, input.CommandID, input.WorkspaceID, now.UTC())
	case "get":
		input, ok := command.Params().(protocol.GetWorkspaceRequest)
		if !ok || domain.WorkspaceID(input.WorkspaceID).Validate() != nil {
			return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
		}
		workspace, err := application.repository.GetWorkspaceForUser(ctx, tenantID, userID, domain.WorkspaceID(input.WorkspaceID))
		if err != nil {
			return protocol.WorkspaceCommandResult{}, err
		}
		mapped, err := application.workspace(ctx, tenantID, userID, workspace)
		if err != nil {
			return protocol.WorkspaceCommandResult{}, err
		}
		return protocol.NewWorkspaceResult(mapped), nil
	case "list":
		input, ok := command.Params().(protocol.ListWorkspacesRequest)
		if !ok || input.Limit == 0 || input.Limit > 100 {
			return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
		}
		var after *domain.WorkspaceID
		if input.Cursor != nil {
			cursor := domain.WorkspaceID(*input.Cursor)
			if cursor.Validate() != nil {
				return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
			}
			after = &cursor
		}
		items, next, err := application.repository.ListWorkspacesForUser(ctx, tenantID, userID, after, input.Limit)
		if err != nil {
			return protocol.WorkspaceCommandResult{}, err
		}
		mapped := make([]protocol.Workspace, 0, len(items))
		for _, item := range items {
			value, err := application.workspace(ctx, tenantID, userID, item)
			if err != nil {
				return protocol.WorkspaceCommandResult{}, err
			}
			mapped = append(mapped, value)
		}
		var nextCursor *string
		if next != nil {
			value := string(*next)
			nextCursor = &value
		}
		return protocol.NewWorkspaceListResult(protocol.WorkspaceList{Items: mapped, NextCursor: nextCursor}), nil
	default:
		return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
	}
}

func (application *WorkspaceApplication) create(
	ctx context.Context,
	tenantID string,
	userID string,
	command protocol.WorkspaceCommand,
	input protocol.CreateWorkspaceCommand,
	now time.Time,
) (protocol.WorkspaceCommandResult, error) {
	if input.PreferredNodeID != nil || input.Spec.EnvironmentID != nil || input.Spec.BudgetID != nil {
		return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
	}
	workspaceID := domain.WorkspaceID(input.WorkspaceID)
	commandID := string(input.CommandID)
	spec := domain.WorkspaceSpec{
		DisplayName: input.Spec.DisplayName, CodingAgentProvider: input.Spec.CodingAgentProvider,
		CodingAgentMode: domain.CodingAgentMode(input.Spec.CodingAgentMode), ExecutionProfile: input.Spec.ExecutionProfile,
		WorkspaceDiskBytes: input.Spec.WorkspaceDiskBytes,
	}
	if input.Spec.RequestedModelID != nil {
		spec.RequestedModelID = *input.Spec.RequestedModelID
	}
	if input.Spec.RepositoryBindingID != nil {
		spec.RepositoryBindingID = string(*input.Spec.RepositoryBindingID)
		binding, bindingErr := application.repository.RepositoryBinding(ctx, tenantID, spec.RepositoryBindingID)
		if bindingErr != nil || !binding.Active {
			return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
		}
	}
	profile, found := application.policy.Profile(spec.ExecutionProfile)
	if workspaceID.Validate() != nil || !ValidScopeIdentifier(commandID) || spec.Validate() != nil || !found ||
		spec.WorkspaceDiskBytes > profile.Resources.VolumeBytes || !application.policy.AllowsAgent(spec.CodingAgentProvider, input.Spec.CodingAgentMode) {
		return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
	}
	digest, err := workspaceCommandDigest(command)
	if err != nil {
		return protocol.WorkspaceCommandResult{}, err
	}
	existingCommand, replayed, err := application.repository.FindWorkspaceCommand(ctx, tenantID, userID, commandID)
	if err != nil {
		return protocol.WorkspaceCommandResult{}, err
	}
	if replayed {
		if existingCommand.Kind != domain.WorkspaceCommandCreate || existingCommand.WorkspaceID != workspaceID || existingCommand.RequestDigest != digest {
			return protocol.WorkspaceCommandResult{}, domain.ErrIdempotencyConflict
		}
		existing, loadErr := application.repository.GetWorkspaceForUser(ctx, tenantID, userID, workspaceID)
		if loadErr != nil {
			return protocol.WorkspaceCommandResult{}, domain.ErrConflict
		}
		return protocol.NewWorkspaceAcceptedResult(protocol.WorkspaceCommandAccepted{
			CommandID: input.CommandID, WorkspaceID: input.WorkspaceID, ObservedStatus: protocol.WorkspaceStatus(existing.State),
		}), nil
	}
	owner := domain.Owner{TenantID: tenantID, UserID: userID, ExecutionProfile: spec.ExecutionProfile}
	runtime, _, err := application.repository.RuntimeForOwner(ctx, owner)
	if errors.Is(err, domain.ErrNotFound) {
		var nodeID domain.NodeID
		switch application.policy.RuntimeDriver() {
		case domain.DriverRemoteDocker:
			selected, selectErr := application.repository.SelectRuntimeNode(ctx, profile.Resources, now)
			if selectErr != nil {
				return protocol.WorkspaceCommandResult{}, selectErr
			}
			nodeID = selected
		case domain.DriverKubernetes, domain.DriverLocalDocker:
		default:
			return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
		}
		runtimeID, idErr := randomIdentifier("runtime")
		if idErr != nil {
			return protocol.WorkspaceCommandResult{}, idErr
		}
		ownerKey, idErr := randomIdentifier("owner")
		if idErr != nil {
			return protocol.WorkspaceCommandResult{}, idErr
		}
		runtime, err = application.policy.RuntimeSpec(tenantID, domain.RuntimeID(runtimeID), domain.OwnerKey(ownerKey), nodeID, spec.ExecutionProfile)
	}
	if err != nil {
		return protocol.WorkspaceCommandResult{}, err
	}
	runtime, err = application.repository.Reserve(ctx, owner, runtime)
	if err != nil {
		return protocol.WorkspaceCommandResult{}, err
	}
	workspace, err := domain.NewWorkspace(tenantID, workspaceID, runtime.OwnerKey, spec, commandID, now)
	if err != nil {
		return protocol.WorkspaceCommandResult{}, err
	}
	record := domain.WorkspaceCommandRecord{
		TenantID: tenantID, UserID: userID, CommandID: commandID, WorkspaceID: workspaceID, Kind: domain.WorkspaceCommandCreate,
		RequestDigest: digest, ObservedState: workspace.State, CreatedAt: now, UpdatedAt: now,
	}
	workspace, _, err = application.repository.CreateWorkspaceCommand(ctx, owner, workspace, record)
	if err != nil {
		return protocol.WorkspaceCommandResult{}, err
	}
	return protocol.NewWorkspaceAcceptedResult(protocol.WorkspaceCommandAccepted{
		CommandID: input.CommandID, WorkspaceID: input.WorkspaceID, ObservedStatus: protocol.WorkspaceStatus(workspace.State),
	}), nil
}

func (application *WorkspaceApplication) requestState(
	ctx context.Context,
	tenantID string,
	userID string,
	command protocol.WorkspaceCommand,
	commandID protocol.CommandID,
	workspaceID protocol.WorkspaceID,
	now time.Time,
) (protocol.WorkspaceCommandResult, error) {
	kind, desired, state, err := requestedWorkspaceState(command.Command())
	if err != nil || !ValidScopeIdentifier(string(commandID)) || domain.WorkspaceID(workspaceID).Validate() != nil {
		return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
	}
	deleteData := false
	if command.Command() == "delete" {
		input, ok := command.Params().(protocol.DeleteWorkspaceCommand)
		if !ok {
			return protocol.WorkspaceCommandResult{}, domain.ErrInvalid
		}
		deleteData = input.DeleteData
	}
	digest, err := workspaceCommandDigest(command)
	if err != nil {
		return protocol.WorkspaceCommandResult{}, err
	}
	record := domain.WorkspaceCommandRecord{
		TenantID: tenantID, UserID: userID, CommandID: string(commandID), WorkspaceID: domain.WorkspaceID(workspaceID), Kind: kind,
		RequestDigest: digest, ObservedState: state, CreatedAt: now, UpdatedAt: now,
	}
	workspace, _, err := application.repository.RequestWorkspaceState(ctx, tenantID, userID, domain.WorkspaceID(workspaceID), record, desired, state, deleteData, now)
	if err != nil {
		return protocol.WorkspaceCommandResult{}, err
	}
	return protocol.NewWorkspaceAcceptedResult(protocol.WorkspaceCommandAccepted{
		CommandID: commandID, WorkspaceID: workspaceID, ObservedStatus: protocol.WorkspaceStatus(workspace.State),
	}), nil
}

func requestedWorkspaceState(command string) (domain.WorkspaceCommandKind, domain.WorkspaceDesiredState, domain.WorkspaceState, error) {
	switch command {
	case "start":
		return domain.WorkspaceCommandStart, domain.WorkspaceDesiredReady, domain.WorkspaceStarting, nil
	case "stop":
		return domain.WorkspaceCommandStop, domain.WorkspaceDesiredStopped, domain.WorkspaceStopping, nil
	case "sleep":
		return domain.WorkspaceCommandSleep, domain.WorkspaceDesiredSleeping, domain.WorkspaceStopping, nil
	case "resume":
		return domain.WorkspaceCommandResume, domain.WorkspaceDesiredReady, domain.WorkspaceStarting, nil
	case "delete":
		return domain.WorkspaceCommandDelete, domain.WorkspaceDesiredDeleted, domain.WorkspaceDeleting, nil
	default:
		return "", "", "", domain.ErrInvalid
	}
}

func (application *WorkspaceApplication) workspace(ctx context.Context, tenantID, userID string, value domain.Workspace) (protocol.Workspace, error) {
	owner := domain.Owner{TenantID: tenantID, UserID: userID, ExecutionProfile: value.Spec.ExecutionProfile}
	runtime, _, err := application.repository.RuntimeForOwner(ctx, owner)
	if err != nil || runtime.OwnerKey != value.OwnerKey {
		return protocol.Workspace{}, domain.ErrInvalid
	}
	var model *string
	if value.Spec.RequestedModelID != "" {
		modelValue := value.Spec.RequestedModelID
		model = &modelValue
	}
	var repositoryBindingID *protocol.RepositoryBindingID
	if value.Spec.RepositoryBindingID != "" {
		bindingID := protocol.RepositoryBindingID(value.Spec.RepositoryBindingID)
		repositoryBindingID = &bindingID
	}
	return protocol.Workspace{
		WorkspaceID: protocol.WorkspaceID(value.WorkspaceID), RuntimeOwnerKey: protocol.RuntimeOwnerKey(value.OwnerKey),
		Spec: protocol.WorkspaceSpec{
			DisplayName: value.Spec.DisplayName, CodingAgentProvider: value.Spec.CodingAgentProvider, CodingAgentMode: protocol.CodingAgentMode(value.Spec.CodingAgentMode),
			RequestedModelID: model, ExecutionProfile: value.Spec.ExecutionProfile, WorkspaceDiskBytes: value.Spec.WorkspaceDiskBytes,
			RepositoryBindingID: repositoryBindingID,
		},
		Status: protocol.WorkspaceStatus(value.State), AssignedNodeID: nodeIDPointer(runtime.NodeID), ActiveRuntimeID: runtimeIDPointer(runtime.RuntimeID),
		CreatedAt: protocol.UnixMillis(value.CreatedAt.UnixMilli()), UpdatedAt: protocol.UnixMillis(value.UpdatedAt.UnixMilli()),
	}, nil
}

func (application *WorkspaceApplication) Reconcile(ctx context.Context, now time.Time) error {
	items, err := application.repository.ListWorkspacesForReconciliation(ctx, 64)
	if err != nil {
		return err
	}
	var first error
	for _, item := range items {
		itemContext, cancel := context.WithTimeout(ctx, 6*time.Second)
		err := application.reconcileOne(itemContext, item, now.UTC())
		cancel()
		if err != nil && !errors.Is(err, domain.ErrConflict) && first == nil {
			first = err
		}
	}
	return first
}

func (application *WorkspaceApplication) reconcileOne(ctx context.Context, item domain.WorkspaceReconciliation, now time.Time) error {
	if item.Validate() != nil {
		return domain.ErrInvalid
	}
	workspace := item.Workspace
	revision := workspace.DesiredRevision
	if workspace.DesiredState == domain.WorkspaceDesiredDeleted && workspace.AppliedPolicyRevision == "" {
		observed, err := workspace.Observe(domain.WorkspaceDeleting, "", "", now)
		if err != nil {
			return err
		}
		return application.repository.ApplyWorkspaceObservation(ctx, item.Owner.UserID, observed, revision, true)
	}
	if item.RuntimeState != domain.StateReady {
		state := domain.WorkspaceUnavailable
		if workspace.DesiredState == domain.WorkspaceDesiredReady {
			state = domain.WorkspaceStarting
		}
		if workspace.State == state && workspace.LastErrorCode == "runtime_not_ready" {
			return nil
		}
		observed, err := workspace.Observe(state, workspace.AppliedPolicyRevision, "runtime_not_ready", now)
		if err != nil {
			return err
		}
		return application.repository.ApplyWorkspaceObservation(ctx, item.Owner.UserID, observed, revision, false)
	}
	command, commandID, err := application.runtimeWorkspaceCommand(ctx, workspace)
	if err != nil {
		return err
	}
	result, err := application.runtimes.ExecuteWorkspaceCommand(
		ctx, now, workspace.TenantID, string(item.Runtime.RuntimeID), command, commandID, protocol.WorkspaceID(workspace.WorkspaceID),
	)
	if err != nil {
		code, state := "runtime_unavailable", domain.WorkspaceUnavailable
		if errors.Is(err, ErrWorkspaceRuntimeRejected) {
			code = "runtime_request_rejected"
			state = workspace.State
		}
		if workspace.State == state && workspace.LastErrorCode == code {
			return nil
		}
		observed, observeErr := workspace.Observe(state, workspace.AppliedPolicyRevision, code, now)
		if observeErr != nil {
			return observeErr
		}
		return application.repository.ApplyWorkspaceObservation(ctx, item.Owner.UserID, observed, revision, false)
	}
	if result.CommandID != commandID || result.Workspace.WorkspaceID != protocol.WorkspaceID(workspace.WorkspaceID) {
		return domain.ErrObservationDrift
	}
	state, remove, err := observedWorkspaceState(workspace.DesiredState, result.Workspace.Status)
	if err != nil {
		return err
	}
	appliedPolicy := workspace.AppliedPolicyRevision
	if workspace.DesiredState == domain.WorkspaceDesiredReady {
		appliedPolicy = result.Workspace.PolicyRevision
	}
	observed, err := workspace.Observe(state, appliedPolicy, "", now)
	if err != nil {
		return err
	}
	return application.repository.ApplyWorkspaceObservation(ctx, item.Owner.UserID, observed, revision, remove)
}

func (application *WorkspaceApplication) runtimeWorkspaceCommand(
	ctx context.Context,
	workspace domain.Workspace,
) (protocol.RuntimeWorkspaceCommand, protocol.CommandID, error) {
	commandID := protocol.CommandID(reconciliationCommandID(workspace))
	workspaceID := protocol.WorkspaceID(workspace.WorkspaceID)
	switch workspace.DesiredState {
	case domain.WorkspaceDesiredReady:
		if workspace.AppliedPolicyRevision == "" || workspace.AppliedPolicyRevision != workspace.PolicyRevision {
			var model *string
			if workspace.Spec.RequestedModelID != "" {
				value := workspace.Spec.RequestedModelID
				model = &value
			}
			var repositoryRoute *protocol.RuntimeRepositoryRoute
			if workspace.Spec.RepositoryBindingID != "" {
				binding, err := application.repository.RepositoryBinding(ctx, workspace.TenantID, workspace.Spec.RepositoryBindingID)
				if err != nil || !binding.Active {
					return protocol.RuntimeWorkspaceCommand{}, "", domain.ErrInvalid
				}
				access := protocol.RuntimeRepositoryReadOnly
				if binding.Access == domain.RepositoryReadWrite {
					access = protocol.RuntimeRepositoryReadWrite
				}
				var checkout *string
				if binding.DefaultBranch != "" {
					branch := binding.DefaultBranch
					checkout = &branch
				}
				repositoryRoute = &protocol.RuntimeRepositoryRoute{
					BrokerOrigin:        application.policy.GitRepositoryBrokerOrigin(),
					RepositoryBindingID: protocol.RepositoryBindingID(binding.RepositoryBindingID),
					BindingRevision:     binding.Revision, CheckoutRevision: checkout, Access: access,
				}
			}
			policy := protocol.RuntimeWorkspacePolicy{
				Execution: protocol.NewRuntimeExternalAgentRoute(protocol.RuntimeCodingAgentRoute{
					Provider: workspace.Spec.CodingAgentProvider, Mode: protocol.CodingAgentMode(workspace.Spec.CodingAgentMode), Model: model,
				}),
				Repository: repositoryRoute, WorkspaceDiskBytes: workspace.Spec.WorkspaceDiskBytes,
			}
			return protocol.NewEnsureRuntimeWorkspaceCommand(protocol.EnsureRuntimeWorkspaceCommand{
				CommandID: commandID, WorkspaceID: workspaceID, PolicyRevision: workspace.PolicyRevision, Policy: policy,
			}), commandID, nil
		}
		return protocol.NewResumeRuntimeWorkspaceCommand(protocol.RuntimeWorkspaceIdentityCommand{CommandID: commandID, WorkspaceID: workspaceID}), commandID, nil
	case domain.WorkspaceDesiredStopped, domain.WorkspaceDesiredSleeping:
		return protocol.NewQuiesceRuntimeWorkspaceCommand(protocol.RuntimeWorkspaceIdentityCommand{CommandID: commandID, WorkspaceID: workspaceID}), commandID, nil
	case domain.WorkspaceDesiredDeleted:
		return protocol.NewDeleteRuntimeWorkspaceCommand(protocol.DeleteRuntimeWorkspaceCommand{CommandID: commandID, WorkspaceID: workspaceID, DeleteData: workspace.DeleteData}), commandID, nil
	default:
		return protocol.RuntimeWorkspaceCommand{}, "", domain.ErrInvalid
	}
}

func observedWorkspaceState(desired domain.WorkspaceDesiredState, runtime protocol.RuntimeWorkspaceStatus) (domain.WorkspaceState, bool, error) {
	switch desired {
	case domain.WorkspaceDesiredReady:
		if runtime == protocol.RuntimeWorkspaceReady {
			return domain.WorkspaceReady, false, nil
		}
	case domain.WorkspaceDesiredStopped:
		if runtime == protocol.RuntimeWorkspaceQuiesced {
			return domain.WorkspaceStopped, false, nil
		}
	case domain.WorkspaceDesiredSleeping:
		if runtime == protocol.RuntimeWorkspaceQuiesced {
			return domain.WorkspaceSleeping, false, nil
		}
	case domain.WorkspaceDesiredDeleted:
		if runtime == protocol.RuntimeWorkspaceDeleting {
			return domain.WorkspaceDeleting, true, nil
		}
	}
	return "", false, domain.ErrObservationDrift
}

func workspaceCommandDigest(command protocol.WorkspaceCommand) (string, error) {
	content, err := json.Marshal(command)
	if err != nil || len(content) == 0 || len(content) > 64<<10 {
		return "", domain.ErrInvalid
	}
	digest := sha256.Sum256(content)
	clear(content)
	return "sha256:" + hex.EncodeToString(digest[:]), nil
}

func reconciliationCommandID(workspace domain.Workspace) string {
	content := fmt.Sprintf("%s\x00%s\x00%d\x00%s\x00%s\x00%t", workspace.TenantID, workspace.WorkspaceID, workspace.DesiredRevision, workspace.DesiredState, workspace.PolicyRevision, workspace.DeleteData)
	digest := sha256.Sum256([]byte(content))
	return "wsc_" + hex.EncodeToString(digest[:18])
}

func randomIdentifier(prefix string) (string, error) {
	var content [18]byte
	if _, err := rand.Read(content[:]); err != nil {
		return "", errors.New("secure Workspace identity generation failed")
	}
	return prefix + "_" + base64.RawURLEncoding.EncodeToString(content[:]), nil
}

func nodeIDPointer(value domain.NodeID) *protocol.NodeID {
	if value == "" {
		return nil
	}
	mapped := protocol.NodeID(value)
	return &mapped
}

func runtimeIDPointer(value domain.RuntimeID) *protocol.RuntimeID {
	mapped := protocol.RuntimeID(value)
	return &mapped
}
