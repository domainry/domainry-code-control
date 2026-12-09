package runtimecontrol

import (
	"testing"
	"time"
)

func TestWorkspacePathIsDerivedAndCannotBecomeAHostPath(t *testing.T) {
	now := time.Now().UTC()
	workspace, err := NewWorkspace("tenant-a", "workspace-a", "owner-a", testWorkspaceSpec(), "command-a", now)
	if err != nil {
		t.Fatal(err)
	}
	if workspace.RelativePath != "/workspaces/workspace-a" || workspace.Validate() != nil {
		t.Fatalf("workspace=%+v", workspace)
	}
	for _, candidate := range []string{"/tmp/workspace-a", "/workspaces/../other", "/Users/tiger/project", "workspaces/workspace-a"} {
		invalid := workspace
		invalid.RelativePath = candidate
		if invalid.Validate() == nil {
			t.Fatalf("accepted workspace path %q", candidate)
		}
	}
}

func TestWorkspaceDeletionIsAnExplicitStateTransition(t *testing.T) {
	now := time.Now().UTC()
	workspace, _ := NewWorkspace("tenant-a", "workspace-a", "owner-a", testWorkspaceSpec(), "command-a", now)
	deleting, err := workspace.Request(WorkspaceDesiredDeleted, WorkspaceDeleting, "command-delete", true, now.Add(time.Second))
	if err != nil || deleting.State != WorkspaceDeleting {
		t.Fatalf("workspace=%+v err=%v", deleting, err)
	}
	if _, err := deleting.Request(WorkspaceDesiredDeleted, WorkspaceDeleting, "command-delete-again", true, now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	if deleting.DesiredRevision == workspace.DesiredRevision {
		t.Fatal("workspace deletion transition repeated")
	}
}

func testWorkspaceSpec() WorkspaceSpec {
	return WorkspaceSpec{
		DisplayName: "Workspace A", CodingAgentProvider: "codex-acp", CodingAgentMode: CodingAgentSmartApprove,
		ExecutionProfile: "standard", WorkspaceDiskBytes: 20 << 30,
	}
}
