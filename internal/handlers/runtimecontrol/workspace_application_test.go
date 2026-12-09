package runtimecontrol

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v8"
)

func TestWorkspaceCreateRejectsClientPlacementBeforeRepositoryAccess(t *testing.T) {
	repository := &workspaceRepositoryStub{}
	application := newWorkspaceApplicationTest(t, repository)
	nodeID := protocol.NodeID("node-attacker")
	command := validCreateWorkspaceCommand("create-a", "workspace-a")
	input := command.Params().(protocol.CreateWorkspaceCommand)
	input.PreferredNodeID = &nodeID
	command = protocol.NewCreateWorkspaceCommand(input)

	if _, err := application.Execute(t.Context(), "tenant-a", "user-a", command, workspaceApplicationTestNow); !errors.Is(err, domain.ErrInvalid) {
		t.Fatalf("error=%v", err)
	}
	if repository.calls != 0 {
		t.Fatalf("repository calls=%d", repository.calls)
	}
}

func TestRuntimeWorkspacePolicyContainsOnlyCredentialFreeRepositoryRoute(t *testing.T) {
	binding, err := domain.NewRepositoryBinding(
		"tenant-a", "repository-a", "connection-a", "domainry/praxis-code.git", "main", domain.RepositoryReadOnly, true,
	)
	if err != nil {
		t.Fatal(err)
	}
	repository := &workspaceRepositoryStub{binding: binding}
	application := newWorkspaceApplicationTest(t, repository)
	workspace, err := domain.NewWorkspace("tenant-a", "workspace-a", "owner-a", domain.WorkspaceSpec{
		DisplayName: "Workspace", CodingAgentProvider: "codex-acp", CodingAgentMode: domain.CodingAgentSmartApprove,
		ExecutionProfile: "standard", WorkspaceDiskBytes: 1 << 30, RepositoryBindingID: "repository-a",
	}, "create-a", workspaceApplicationTestNow)
	if err != nil {
		t.Fatal(err)
	}
	command, _, err := application.runtimeWorkspaceCommand(t.Context(), workspace)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(command)
	if err != nil {
		t.Fatal(err)
	}
	text := string(encoded)
	for _, required := range []string{"https://git.example.com", "repository-a", binding.Revision, "read_only"} {
		if !strings.Contains(text, required) {
			t.Fatalf("route missing %q: %s", required, text)
		}
	}
	for _, forbidden := range []string{"connection-a", "domainry/praxis-code.git", "secret", "grant", "github.com"} {
		if strings.Contains(text, forbidden) {
			t.Fatalf("route leaked %q: %s", forbidden, text)
		}
	}
}

func TestWorkspaceCreateIdempotencyConflictCannotReserveRuntime(t *testing.T) {
	command := validCreateWorkspaceCommand("create-a", "workspace-a")
	repository := &workspaceRepositoryStub{
		commandFound: true,
		command: domain.WorkspaceCommandRecord{
			TenantID: "tenant-a", UserID: "user-a", CommandID: "create-a", WorkspaceID: "workspace-other",
			Kind: domain.WorkspaceCommandCreate, RequestDigest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
			ObservedState: domain.WorkspacePending, CreatedAt: workspaceApplicationTestNow, UpdatedAt: workspaceApplicationTestNow,
		},
	}
	application := newWorkspaceApplicationTest(t, repository)

	if _, err := application.Execute(t.Context(), "tenant-a", "user-a", command, workspaceApplicationTestNow); !errors.Is(err, domain.ErrIdempotencyConflict) {
		t.Fatalf("error=%v", err)
	}
	if repository.runtimeLookups != 0 || repository.nodeSelections != 0 || repository.reservations != 0 {
		t.Fatalf("runtime lookup=%d node selections=%d reservations=%d", repository.runtimeLookups, repository.nodeSelections, repository.reservations)
	}
}

func TestWorkspaceCreateReplayReturnsExistingStateWithoutRuntimeSideEffect(t *testing.T) {
	command := validCreateWorkspaceCommand("create-a", "workspace-a")
	digest, err := workspaceCommandDigest(command)
	if err != nil {
		t.Fatal(err)
	}
	repository := &workspaceRepositoryStub{
		commandFound: true,
		command: domain.WorkspaceCommandRecord{
			TenantID: "tenant-a", UserID: "user-a", CommandID: "create-a", WorkspaceID: "workspace-a",
			Kind: domain.WorkspaceCommandCreate, RequestDigest: digest, ObservedState: domain.WorkspaceStarting,
			CreatedAt: workspaceApplicationTestNow, UpdatedAt: workspaceApplicationTestNow,
		},
		workspace: domain.Workspace{State: domain.WorkspaceStarting},
	}
	application := newWorkspaceApplicationTest(t, repository)

	result, err := application.Execute(t.Context(), "tenant-a", "user-a", command, workspaceApplicationTestNow)
	if err != nil {
		t.Fatal(err)
	}
	accepted, ok := result.Data().(protocol.WorkspaceCommandAccepted)
	if result.Result() != "accepted" || !ok || accepted.ObservedStatus != protocol.WorkspaceStarting {
		t.Fatalf("result=%#v", result)
	}
	if repository.runtimeLookups != 0 || repository.nodeSelections != 0 || repository.reservations != 0 {
		t.Fatalf("runtime lookup=%d node selections=%d reservations=%d", repository.runtimeLookups, repository.nodeSelections, repository.reservations)
	}
}

var workspaceApplicationTestNow = time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)

func validCreateWorkspaceCommand(commandID, workspaceID string) protocol.WorkspaceCommand {
	return protocol.NewCreateWorkspaceCommand(protocol.CreateWorkspaceCommand{
		CommandID: protocol.CommandID(commandID), WorkspaceID: protocol.WorkspaceID(workspaceID),
		Spec: protocol.WorkspaceSpec{
			DisplayName: "Workspace", CodingAgentProvider: "codex-acp", CodingAgentMode: protocol.CodingAgentSmartApprove,
			ExecutionProfile: "standard", WorkspaceDiskBytes: 1 << 30,
		},
	})
}

func newWorkspaceApplicationTest(t *testing.T, repository *workspaceRepositoryStub) *WorkspaceApplication {
	t.Helper()
	application, err := NewWorkspaceApplication(repository, workspacePolicyStub{}, workspaceRuntimeStub{})
	if err != nil {
		t.Fatal(err)
	}
	return application
}

type workspaceRepositoryStub struct {
	calls          int
	commandFound   bool
	command        domain.WorkspaceCommandRecord
	workspace      domain.Workspace
	runtimeLookups int
	nodeSelections int
	reservations   int
	binding        domain.RepositoryBinding
	bindingErr     error
}

func (stub *workspaceRepositoryStub) Reserve(context.Context, domain.Owner, domain.RuntimeSpec) (domain.RuntimeSpec, error) {
	stub.calls++
	stub.reservations++
	return domain.RuntimeSpec{}, domain.ErrInvalid
}

func (stub *workspaceRepositoryStub) RuntimeForOwner(context.Context, domain.Owner) (domain.RuntimeSpec, domain.RuntimeState, error) {
	stub.calls++
	stub.runtimeLookups++
	return domain.RuntimeSpec{}, "", domain.ErrNotFound
}

func (stub *workspaceRepositoryStub) SelectRuntimeNode(context.Context, protocol.RuntimeResources, time.Time) (domain.NodeID, error) {
	stub.calls++
	stub.nodeSelections++
	return "node-a", nil
}

func (stub *workspaceRepositoryStub) ListNodeDirectory(context.Context) ([]protocol.NodeSummary, error) {
	stub.calls++
	return nil, nil
}

func (stub *workspaceRepositoryStub) FindWorkspaceCommand(context.Context, string, string, string) (domain.WorkspaceCommandRecord, bool, error) {
	stub.calls++
	return stub.command, stub.commandFound, nil
}

func (stub *workspaceRepositoryStub) CreateWorkspaceCommand(context.Context, domain.Owner, domain.Workspace, domain.WorkspaceCommandRecord) (domain.Workspace, bool, error) {
	stub.calls++
	return domain.Workspace{}, false, domain.ErrInvalid
}

func (stub *workspaceRepositoryStub) RequestWorkspaceState(context.Context, string, string, domain.WorkspaceID, domain.WorkspaceCommandRecord, domain.WorkspaceDesiredState, domain.WorkspaceState, bool, time.Time) (domain.Workspace, bool, error) {
	stub.calls++
	return domain.Workspace{}, false, domain.ErrInvalid
}

func (stub *workspaceRepositoryStub) GetWorkspaceForUser(context.Context, string, string, domain.WorkspaceID) (domain.Workspace, error) {
	stub.calls++
	return stub.workspace, nil
}

func (stub *workspaceRepositoryStub) ListWorkspacesForUser(context.Context, string, string, *domain.WorkspaceID, uint32) ([]domain.Workspace, *domain.WorkspaceID, error) {
	stub.calls++
	return nil, nil, nil
}

func (stub *workspaceRepositoryStub) ListWorkspacesForReconciliation(context.Context, uint16) ([]domain.WorkspaceReconciliation, error) {
	stub.calls++
	return nil, nil
}

func (stub *workspaceRepositoryStub) ApplyWorkspaceObservation(context.Context, string, domain.Workspace, uint64, bool) error {
	stub.calls++
	return nil
}

func (stub *workspaceRepositoryStub) RepositoryBinding(context.Context, string, string) (domain.RepositoryBinding, error) {
	stub.calls++
	if stub.bindingErr != nil {
		return domain.RepositoryBinding{}, stub.bindingErr
	}
	if stub.binding.Validate() != nil {
		return domain.RepositoryBinding{}, domain.ErrNotFound
	}
	return stub.binding, nil
}

type workspacePolicyStub struct{}

func (workspacePolicyStub) Profile(string) (protocol.RuntimeProfile, bool) {
	idle := uint32(3600)
	return protocol.RuntimeProfile{ExecutionProfile: "standard", Resources: protocol.RuntimeResources{
		CPUMillis: 2000, MemoryBytes: 4 << 30, VolumeBytes: 20 << 30, PIDsLimit: 1024,
	}, IdleTimeoutSeconds: &idle}, true
}

func (workspacePolicyStub) RuntimeDriver() domain.DriverKind { return domain.DriverRemoteDocker }

func (workspacePolicyStub) AllowsAgent(provider string, mode protocol.CodingAgentMode) bool {
	return provider == "codex-acp" && mode == protocol.CodingAgentSmartApprove
}

func (workspacePolicyStub) ControlConfiguration() protocol.ControlConfiguration {
	return protocol.ControlConfiguration{}
}

func (workspacePolicyStub) GitRepositoryBrokerOrigin() string {
	return "https://git.example.com"
}

func (workspacePolicyStub) RuntimeSpec(string, domain.RuntimeID, domain.OwnerKey, domain.NodeID, string) (domain.RuntimeSpec, error) {
	return domain.RuntimeSpec{}, domain.ErrInvalid
}

type workspaceRuntimeStub struct{}

func (workspaceRuntimeStub) ExecuteWorkspaceCommand(context.Context, time.Time, string, string, protocol.RuntimeWorkspaceCommand, protocol.CommandID, protocol.WorkspaceID) (protocol.RuntimeWorkspaceCommandResult, error) {
	return protocol.RuntimeWorkspaceCommandResult{}, ErrWorkspaceRuntimeUnavailable
}
