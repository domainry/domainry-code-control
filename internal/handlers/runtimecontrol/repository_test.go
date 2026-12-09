package runtimecontrol

import (
	"context"
	"errors"
	"testing"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

type repositoryResolverStub struct {
	resolved RepositoryResolution
	err      error
}

func (stub repositoryResolverStub) ResolveRepository(context.Context, RepositoryResolutionRequest) (RepositoryResolution, error) {
	return stub.resolved, stub.err
}

func TestResolveRepositoryRejectsAnyAuthorityMismatch(t *testing.T) {
	request := RepositoryResolutionRequest{
		TenantID: "tenant-a", UserID: "user-a", RuntimeID: "runtime-a", WorkspaceID: "workspace-a",
		RepositoryBindingID: "repository-a", BindingRevision: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
		Operation: RepositoryFetch,
	}
	connection, err := domain.NewGitProviderConnection(
		"tenant-a", "connection-a", domain.GitProviderGitHub, "https://github.com", "secret-a", "grant-a", true,
	)
	if err != nil {
		t.Fatal(err)
	}
	binding, err := domain.NewRepositoryBinding(
		"tenant-a", "repository-a", "connection-a", "domainry/praxis-code.git", "main", domain.RepositoryReadOnly, true,
	)
	if err != nil {
		t.Fatal(err)
	}
	request.BindingRevision = binding.Revision
	base := RepositoryResolution{Request: request, Binding: binding, Connection: connection}
	for name, mutate := range map[string]func(*RepositoryResolution){
		"tenant":     func(value *RepositoryResolution) { value.Binding.TenantID = "tenant-b" },
		"binding":    func(value *RepositoryResolution) { value.Binding.RepositoryBindingID = "repository-b" },
		"connection": func(value *RepositoryResolution) { value.Connection.ConnectionID = "connection-b" },
		"revision": func(value *RepositoryResolution) {
			value.Binding.Revision = "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
		},
	} {
		t.Run(name, func(t *testing.T) {
			resolved := base
			mutate(&resolved)
			if _, err := ResolveRepository(t.Context(), repositoryResolverStub{resolved: resolved}, request); !errors.Is(err, ErrRepositoryForbidden) {
				t.Fatalf("mismatched authority accepted: %v", err)
			}
		})
	}
}
