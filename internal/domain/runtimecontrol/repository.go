package runtimecontrol

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"
)

type GitProvider string

const (
	GitProviderGitHub GitProvider = "github"
	GitProviderGitLab GitProvider = "gitlab"
	GitProviderGitea  GitProvider = "gitea"
	GitProviderPublic GitProvider = "public"
)

func (value GitProvider) Validate() error {
	switch value {
	case GitProviderGitHub, GitProviderGitLab, GitProviderGitea, GitProviderPublic:
		return nil
	default:
		return ErrInvalid
	}
}

type RepositoryAccess string

const (
	RepositoryReadOnly  RepositoryAccess = "read_only"
	RepositoryReadWrite RepositoryAccess = "read_write"
)

func (value RepositoryAccess) Validate() error {
	if value != RepositoryReadOnly && value != RepositoryReadWrite {
		return ErrInvalid
	}
	return nil
}

type GitProviderConnection struct {
	TenantID           string
	ConnectionID       string
	Provider           GitProvider
	UpstreamOrigin     string
	CredentialSecretID string
	CredentialGrantID  string
	Revision           string
	Active             bool
}

func (value GitProviderConnection) Validate() error {
	parsed, err := url.Parse(value.UpstreamOrigin)
	if !validIdentifier(value.TenantID) || !validIdentifier(value.ConnectionID) || value.Provider.Validate() != nil ||
		err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil || parsed.Path != "" ||
		parsed.RawPath != "" || parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" ||
		!validPolicyRevision(value.Revision) {
		return ErrInvalid
	}
	if value.Provider == GitProviderPublic {
		if value.CredentialSecretID != "" || value.CredentialGrantID != "" {
			return ErrInvalid
		}
	} else if !validIdentifier(value.CredentialSecretID) || !validIdentifier(value.CredentialGrantID) {
		return ErrInvalid
	}
	return nil
}

func NewGitProviderConnection(tenantID, connectionID string, provider GitProvider, upstreamOrigin, secretID, grantID string, active bool) (GitProviderConnection, error) {
	value := GitProviderConnection{
		TenantID: tenantID, ConnectionID: connectionID, Provider: provider, UpstreamOrigin: strings.TrimSpace(upstreamOrigin),
		CredentialSecretID: secretID, CredentialGrantID: grantID, Active: active,
	}
	value.Revision = repositoryRevision(string(provider), value.UpstreamOrigin, secretID, grantID)
	return value, value.Validate()
}

type RepositoryBinding struct {
	TenantID            string
	RepositoryBindingID string
	ConnectionID        string
	RepositoryPath      string
	DefaultBranch       string
	Access              RepositoryAccess
	Revision            string
	Active              bool
}

func (value RepositoryBinding) Validate() error {
	if !validIdentifier(value.TenantID) || !validIdentifier(value.RepositoryBindingID) || !validIdentifier(value.ConnectionID) ||
		!validRepositoryPath(value.RepositoryPath) || !validOptionalText(value.DefaultBranch, 255) || value.Access.Validate() != nil ||
		!validPolicyRevision(value.Revision) {
		return ErrInvalid
	}
	return nil
}

func NewRepositoryBinding(tenantID, bindingID, connectionID, repositoryPath, defaultBranch string, access RepositoryAccess, active bool) (RepositoryBinding, error) {
	value := RepositoryBinding{
		TenantID: tenantID, RepositoryBindingID: bindingID, ConnectionID: connectionID,
		RepositoryPath: strings.Trim(strings.TrimSpace(repositoryPath), "/"), DefaultBranch: strings.TrimSpace(defaultBranch), Access: access, Active: active,
	}
	value.Revision = repositoryRevision(connectionID, value.RepositoryPath, value.DefaultBranch, string(access))
	return value, value.Validate()
}

func validRepositoryPath(value string) bool {
	if value == "" || len(value) > 512 || value != strings.Trim(value, "/") || strings.Contains(value, "//") ||
		strings.Contains(value, "/../") || strings.HasPrefix(value, "../") || strings.HasSuffix(value, "/..") {
		return false
	}
	for _, character := range value {
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' ||
			character == '-' || character == '_' || character == '.' || character == '/' {
			continue
		}
		return false
	}
	return true
}

func repositoryRevision(parts ...string) string {
	hash := sha256.New()
	for _, part := range parts {
		_, _ = hash.Write([]byte(part))
		_, _ = hash.Write([]byte{0})
	}
	return "sha256:" + hex.EncodeToString(hash.Sum(nil))
}
