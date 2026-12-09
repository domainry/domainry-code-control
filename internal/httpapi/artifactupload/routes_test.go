package artifactupload

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
)

func TestArtifactUploadConsumesCapabilityWithoutReflectingToken(t *testing.T) {
	token := strings.Repeat("a", 43)
	capabilities := &capabilityStub{tokenDigest: domain.ArtifactTokenDigest(token)}
	objects := &objectStoreStub{}
	handler, err := NewRoutes(capabilities, objects, artifactClock{})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPut, BasePath+"/uploads/upload-valid-id", strings.NewReader("snapshot"))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", snapshotContentType)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusCreated || capabilities.beginCalls != 1 || capabilities.completeCalls != 1 || objects.writeCalls != 1 {
		t.Fatalf("status=%d begin=%d complete=%d writes=%d body=%s", response.Code, capabilities.beginCalls, capabilities.completeCalls, objects.writeCalls, response.Body.String())
	}
	if strings.Contains(response.Body.String(), token) || response.Header().Get("Cache-Control") != "no-store" || response.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatalf("upload response exposed a credential or browser trust: headers=%#v body=%s", response.Header(), response.Body.String())
	}
}

func TestArtifactUploadRejectsReuseAndOversizedBodyBeforeStorage(t *testing.T) {
	token := strings.Repeat("b", 43)
	capabilities := &capabilityStub{tokenDigest: domain.ArtifactTokenDigest(token), maxBytes: 4}
	objects := &objectStoreStub{}
	handler, err := NewRoutes(capabilities, objects, artifactClock{})
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPut, BasePath+"/uploads/upload-valid-id", strings.NewReader("oversized"))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", snapshotContentType)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusRequestEntityTooLarge || objects.writeCalls != 0 || capabilities.failCalls != 1 {
		t.Fatalf("oversized status=%d writes=%d failures=%d", response.Code, objects.writeCalls, capabilities.failCalls)
	}

	capabilities.consumed = true
	request = httptest.NewRequest(http.MethodPut, BasePath+"/uploads/upload-valid-id", strings.NewReader("data"))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", snapshotContentType)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized || objects.writeCalls != 0 {
		t.Fatalf("reused capability status=%d writes=%d", response.Code, objects.writeCalls)
	}
}

type capabilityStub struct {
	tokenDigest   string
	maxBytes      uint64
	consumed      bool
	beginCalls    int
	completeCalls int
	failCalls     int
}

func (stub *capabilityStub) BeginArtifactUpload(_ context.Context, uploadID string, tokenDigest string, now time.Time) (domain.ArtifactUploadClaim, error) {
	stub.beginCalls++
	if stub.consumed || tokenDigest != stub.tokenDigest {
		return domain.ArtifactUploadClaim{}, domain.ErrConflict
	}
	stub.consumed = true
	maxBytes := stub.maxBytes
	if maxBytes == 0 {
		maxBytes = 1024
	}
	return domain.ArtifactUploadClaim{
		UploadID: uploadID, SnapshotID: "snapshot-node-id", RuntimeID: "runtime-a", NodeID: "node-a", MaxBytes: maxBytes, ExpiresAt: now.Add(time.Minute),
	}, nil
}

func (stub *capabilityStub) CompleteArtifactUpload(_ context.Context, result domain.ArtifactUploadResult, _ string) error {
	stub.completeCalls++
	if result.Validate() != nil {
		return domain.ErrInvalid
	}
	return nil
}

func (stub *capabilityStub) FailArtifactUpload(_ context.Context, _ string, _ time.Time) error {
	stub.failCalls++
	return nil
}

type objectStoreStub struct{ writeCalls int }

func (stub *objectStoreStub) Write(_ context.Context, uploadID string, maxBytes uint64, source io.Reader) (handlers.ArtifactObjectReceipt, error) {
	stub.writeCalls++
	payload, err := io.ReadAll(source)
	if err != nil || len(payload) == 0 || uint64(len(payload)) > maxBytes {
		return handlers.ArtifactObjectReceipt{}, errors.New("invalid payload")
	}
	return handlers.ArtifactObjectReceipt{
		RelativePath: uploadID + ".tar", ContentDigest: "sha256:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", SizeBytes: uint64(len(payload)),
	}, nil
}

func (*objectStoreStub) Remove(context.Context, string) error { return nil }

type artifactClock struct{}

func (artifactClock) Now() time.Time { return time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC) }
