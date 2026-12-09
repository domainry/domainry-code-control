package runtimecontrol

import (
	"testing"
	"time"
)

func TestWorkspacePathIsDerivedAndCannotBecomeAHostPath(t *testing.T) {
	now := time.Now().UTC()
	workspace, err := NewWorkspace("tenant-a", "workspace-a", "owner-a", now)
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
	workspace, _ := NewWorkspace("tenant-a", "workspace-a", "owner-a", now)
	deleting, err := workspace.MarkDeleting(now.Add(time.Second))
	if err != nil || deleting.State != WorkspaceDeleting {
		t.Fatalf("workspace=%+v err=%v", deleting, err)
	}
	if _, err := deleting.MarkDeleting(now.Add(2 * time.Second)); err == nil {
		t.Fatal("workspace deletion transition repeated")
	}
}
