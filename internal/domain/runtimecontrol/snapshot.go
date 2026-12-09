package runtimecontrol

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"
)

type SnapshotState string

const (
	SnapshotRequested SnapshotState = "requested"
	SnapshotReady     SnapshotState = "ready"
	SnapshotFailed    SnapshotState = "failed"
)

func (value SnapshotState) Validate() error {
	switch value {
	case SnapshotRequested, SnapshotReady, SnapshotFailed:
		return nil
	default:
		return ErrInvalid
	}
}

type RuntimeSnapshot struct {
	TenantID           string
	RequestCommandID   string
	NodeCommandID      string
	SnapshotID         string
	NodeSnapshotID     string
	RuntimeID          RuntimeID
	OwnerKey           OwnerKey
	NodeID             NodeID
	FencingRevision    uint64
	CheckpointID       string
	CheckpointCreated  time.Time
	State              SnapshotState
	ArtifactUploadID   string
	ContentDigest      string
	SizeBytes          uint64
	CreatedAt          time.Time
	UpdatedAt          time.Time
	CommandDeliveredAt time.Time
}

func (value RuntimeSnapshot) Validate() error {
	if !validIdentifier(value.TenantID) || !validIdentifier(value.RequestCommandID) || !validIdentifier(value.NodeCommandID) ||
		!validIdentifier(value.SnapshotID) || !validIdentifier(value.NodeSnapshotID) || value.RuntimeID.Validate() != nil || value.OwnerKey.Validate() != nil || value.NodeID.Validate() != nil ||
		value.FencingRevision == 0 || !validIdentifier(value.CheckpointID) || value.CheckpointCreated.IsZero() ||
		value.State.Validate() != nil || value.CreatedAt.IsZero() || value.UpdatedAt.IsZero() || value.UpdatedAt.Before(value.CreatedAt) {
		return ErrInvalid
	}
	if value.State == SnapshotReady {
		if !validIdentifier(value.ArtifactUploadID) || !validContentDigest(value.ContentDigest) || value.SizeBytes == 0 {
			return ErrInvalid
		}
	} else if value.ArtifactUploadID != "" || value.ContentDigest != "" || value.SizeBytes != 0 {
		return ErrInvalid
	}
	return nil
}

type SnapshotObservation struct {
	SnapshotID       string
	RuntimeID        RuntimeID
	OwnerKey         OwnerKey
	NodeID           NodeID
	FencingRevision  uint64
	CheckpointID     string
	CheckpointAt     time.Time
	State            SnapshotState
	ArtifactUploadID string
	ContentDigest    string
	SizeBytes        uint64
	ObservedAt       time.Time
}

func (value SnapshotObservation) Validate() error {
	if !validIdentifier(value.SnapshotID) || value.RuntimeID.Validate() != nil || value.OwnerKey.Validate() != nil || value.NodeID.Validate() != nil ||
		value.FencingRevision == 0 || !validIdentifier(value.CheckpointID) || value.CheckpointAt.IsZero() || value.State.Validate() != nil ||
		value.ObservedAt.IsZero() {
		return ErrInvalid
	}
	if value.State == SnapshotReady {
		if !validIdentifier(value.ArtifactUploadID) || !validContentDigest(value.ContentDigest) || value.SizeBytes == 0 {
			return ErrInvalid
		}
	} else if value.ArtifactUploadID != "" || value.ContentDigest != "" || value.SizeBytes != 0 {
		return ErrInvalid
	}
	return nil
}

type ArtifactUploadCapability struct {
	UploadID   string
	Token      string
	SnapshotID string
	RuntimeID  RuntimeID
	NodeID     NodeID
	MaxBytes   uint64
	ExpiresAt  time.Time
}

func (value ArtifactUploadCapability) Validate() error {
	if !validIdentifier(value.UploadID) || len(value.Token) < 32 || len(value.Token) > 512 || strings.TrimSpace(value.Token) != value.Token ||
		!validIdentifier(value.SnapshotID) || value.RuntimeID.Validate() != nil || value.NodeID.Validate() != nil || value.MaxBytes == 0 ||
		value.ExpiresAt.IsZero() {
		return ErrInvalid
	}
	return nil
}

type ArtifactUploadClaim struct {
	UploadID   string
	SnapshotID string
	RuntimeID  RuntimeID
	NodeID     NodeID
	MaxBytes   uint64
	ExpiresAt  time.Time
}

func (value ArtifactUploadClaim) Validate() error {
	if !validIdentifier(value.UploadID) || !validIdentifier(value.SnapshotID) || value.RuntimeID.Validate() != nil ||
		value.NodeID.Validate() != nil || value.MaxBytes == 0 || value.ExpiresAt.IsZero() {
		return ErrInvalid
	}
	return nil
}

type ArtifactUploadResult struct {
	UploadID      string
	ContentDigest string
	SizeBytes     uint64
	CompletedAt   time.Time
}

func (value ArtifactUploadResult) Validate() error {
	if !validIdentifier(value.UploadID) || !validContentDigest(value.ContentDigest) || value.SizeBytes == 0 || value.CompletedAt.IsZero() {
		return ErrInvalid
	}
	return nil
}

func ArtifactTokenDigest(token string) string {
	digest := sha256.Sum256([]byte(token))
	return hex.EncodeToString(digest[:])
}

func validContentDigest(value string) bool {
	if len(value) != len("sha256:")+sha256.Size*2 || !strings.HasPrefix(value, "sha256:") {
		return false
	}
	_, err := hex.DecodeString(strings.TrimPrefix(value, "sha256:"))
	return err == nil
}
