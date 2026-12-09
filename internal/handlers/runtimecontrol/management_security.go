package runtimecontrol

import (
	"context"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
)

type ManagementRateLimitRequest struct {
	TenantID string
	UserID   string
	PolicyID string
	Limit    int64
	Window   time.Duration
	Now      time.Time
}

func (value ManagementRateLimitRequest) Validate() error {
	if !ValidTenantID(value.TenantID) || !ValidScopeIdentifier(value.UserID) || !ValidScopeIdentifier(value.PolicyID) ||
		value.Limit < 1 || value.Limit > 1_000_000 || value.Window < time.Second || value.Window > 24*time.Hour || value.Now.IsZero() {
		return domain.ErrInvalid
	}
	return nil
}

type ManagementRateLimitDecision struct {
	Allowed    bool
	RetryAfter time.Duration
}

func (value ManagementRateLimitDecision) Validate() error {
	if value.Allowed && value.RetryAfter != 0 || !value.Allowed && value.RetryAfter <= 0 || value.RetryAfter > 24*time.Hour {
		return domain.ErrInvalid
	}
	return nil
}

type ManagementRateLimiter interface {
	AllowManagementRequest(context.Context, ManagementRateLimitRequest) (ManagementRateLimitDecision, error)
}

type ManagementSecurityEvent struct {
	EventID               string
	PolicyID              string
	Method                string
	Reason                string
	TenantID              string
	UserID                string
	AuthorizationRevision string
	OriginDigest          string
	OccurredAt            time.Time
}

func (value ManagementSecurityEvent) Validate() error {
	if !validHexDigest(value.EventID) || !ValidScopeIdentifier(value.PolicyID) || !managementMethod(value.Method) ||
		!ValidScopeIdentifier(value.Reason) || value.OccurredAt.IsZero() {
		return domain.ErrInvalid
	}
	if value.TenantID == "" || value.UserID == "" || value.AuthorizationRevision == "" {
		if value.TenantID != "" || value.UserID != "" || value.AuthorizationRevision != "" {
			return domain.ErrInvalid
		}
	} else if !ValidTenantID(value.TenantID) || !ValidScopeIdentifier(value.UserID) || !ValidScopeIdentifier(value.AuthorizationRevision) {
		return domain.ErrInvalid
	}
	if value.OriginDigest != "" && !validHexDigest(value.OriginDigest) {
		return domain.ErrInvalid
	}
	return nil
}

func managementMethod(value string) bool {
	switch value {
	case http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions:
		return true
	default:
		return false
	}
}

type ManagementSecurityEventRecorder interface {
	RecordManagementSecurityEvent(context.Context, ManagementSecurityEvent) error
}

func validHexDigest(value string) bool {
	if len(value) != 64 || strings.ToLower(value) != value {
		return false
	}
	decoded, err := hex.DecodeString(value)
	return err == nil && len(decoded) == 32
}
