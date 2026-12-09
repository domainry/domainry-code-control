package artifactupload

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strings"
	"time"

	domain "github.com/domainry/praxis-control/internal/domain/runtimecontrol"
	handlers "github.com/domainry/praxis-control/internal/handlers/runtimecontrol"
	protocol "github.com/domainry/praxis-protocol/go/v9"
)

const (
	BasePath            = "/internal/artifacts/v1"
	snapshotContentType = "application/vnd.praxis.runtime-snapshot+tar"
	uploadTimeout       = 5 * time.Minute
)

type Clock interface{ Now() time.Time }

type routes struct {
	capabilities handlers.ArtifactUploadCapabilities
	objects      handlers.ArtifactObjectStore
	clock        Clock
}

func NewRoutes(capabilities handlers.ArtifactUploadCapabilities, objects handlers.ArtifactObjectStore, clock Clock) (http.Handler, error) {
	if capabilities == nil || objects == nil {
		return nil, errors.New("Artifact upload dependencies are required")
	}
	if clock == nil {
		clock = systemClock{}
	}
	value := &routes{capabilities: capabilities, objects: objects, clock: clock}
	mux := http.NewServeMux()
	mux.HandleFunc("PUT "+BasePath+"/uploads/{upload_id}", value.upload)
	mux.HandleFunc("/", func(response http.ResponseWriter, _ *http.Request) {
		writeError(response, http.StatusNotFound, "not_found")
	})
	return securityHeaders(mux), nil
}

func (routes *routes) upload(response http.ResponseWriter, request *http.Request) {
	controller := http.NewResponseController(response)
	deadline := time.Now().Add(uploadTimeout)
	if err := controller.SetReadDeadline(deadline); err != nil && !errors.Is(err, http.ErrNotSupported) {
		writeError(response, http.StatusServiceUnavailable, "artifact_upload_unavailable")
		return
	}
	if err := controller.SetWriteDeadline(deadline); err != nil && !errors.Is(err, http.ErrNotSupported) {
		writeError(response, http.StatusServiceUnavailable, "artifact_upload_unavailable")
		return
	}
	uploadID := request.PathValue("upload_id")
	token, ok := uniqueBearer(request)
	if !ok || !safeIdentifier(uploadID) {
		writeError(response, http.StatusUnauthorized, "artifact_upload_unauthorized")
		return
	}
	if request.Header.Get("Content-Type") != snapshotContentType || request.Header.Get("Content-Encoding") != "" || request.Header.Get("Cookie") != "" {
		writeError(response, http.StatusUnsupportedMediaType, "artifact_upload_content_invalid")
		return
	}
	now := routes.clock.Now().UTC()
	claim, err := routes.capabilities.BeginArtifactUpload(request.Context(), uploadID, domain.ArtifactTokenDigest(token), now)
	if err != nil {
		writeError(response, http.StatusUnauthorized, "artifact_upload_unauthorized")
		return
	}
	if claim.MaxBytes >= math.MaxInt64 || request.ContentLength <= 0 || uint64(request.ContentLength) > claim.MaxBytes {
		_ = routes.capabilities.FailArtifactUpload(request.Context(), uploadID, now)
		writeError(response, http.StatusRequestEntityTooLarge, "artifact_upload_size_invalid")
		return
	}
	request.Body = http.MaxBytesReader(response, request.Body, int64(claim.MaxBytes))
	object, err := routes.objects.Write(request.Context(), uploadID, claim.MaxBytes, request.Body)
	if err != nil {
		_ = routes.capabilities.FailArtifactUpload(request.Context(), uploadID, routes.clock.Now().UTC())
		var maximum *http.MaxBytesError
		if errors.As(err, &maximum) {
			writeError(response, http.StatusRequestEntityTooLarge, "artifact_upload_size_invalid")
		} else {
			writeError(response, http.StatusBadRequest, "artifact_upload_failed")
		}
		return
	}
	completedAt := routes.clock.Now().UTC()
	result := domain.ArtifactUploadResult{
		UploadID: uploadID, ContentDigest: object.ContentDigest, SizeBytes: object.SizeBytes, CompletedAt: completedAt,
	}
	if err := routes.capabilities.CompleteArtifactUpload(request.Context(), result, object.RelativePath); err != nil {
		_ = routes.objects.Remove(request.Context(), object.RelativePath)
		_ = routes.capabilities.FailArtifactUpload(request.Context(), uploadID, completedAt)
		writeError(response, http.StatusConflict, "artifact_upload_conflict")
		return
	}
	writeJSON(response, http.StatusCreated, protocol.ArtifactUploadReceipt{
		UploadID: uploadID, ContentDigest: object.ContentDigest, SizeBytes: object.SizeBytes,
		CompletedAt: protocol.UnixMillis(completedAt.UnixMilli()),
	})
}

func uniqueBearer(request *http.Request) (string, bool) {
	values := request.Header.Values("Authorization")
	if len(values) != 1 || !strings.HasPrefix(values[0], "Bearer ") {
		return "", false
	}
	token := strings.TrimPrefix(values[0], "Bearer ")
	return token, len(token) >= 32 && len(token) <= 512 && strings.TrimSpace(token) == token && !strings.ContainsAny(token, " \t\r\n")
}

func safeIdentifier(value string) bool {
	if len(value) < 8 || len(value) > domain.MaxIdentifierBytes {
		return false
	}
	for _, character := range value {
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' ||
			character == '-' || character == '_' {
			continue
		}
		return false
	}
	return true
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		response.Header().Set("Cache-Control", "no-store")
		response.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		response.Header().Set("Referrer-Policy", "no-referrer")
		response.Header().Set("X-Content-Type-Options", "nosniff")
		next.ServeHTTP(response, request)
	})
}

func writeJSON(response http.ResponseWriter, status int, value any) {
	response.Header().Set("Content-Type", "application/json")
	response.WriteHeader(status)
	_ = json.NewEncoder(response).Encode(value)
}

func writeError(response http.ResponseWriter, status int, code string) {
	writeJSON(response, status, map[string]any{"code": code, "retryable": status >= 500})
}

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }
