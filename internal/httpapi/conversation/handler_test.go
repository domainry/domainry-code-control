package conversation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/domainry/praxis-control/internal/composition/guardclient"
	"github.com/domainry/praxis-control/internal/composition/runtimeconnections"
	protocol "github.com/domainry/praxis-protocol/go/v4"
)

type retryRuntimeStub struct {
	revisions []protocol.EventSequence
	index     int
	submits   int
}

func (stub *retryRuntimeStub) ConversationRevision(context.Context, time.Time, string, string, string, string) (protocol.ConversationRevision, error) {
	revision := stub.revisions[stub.index]
	return protocol.ConversationRevision{WorkspaceID: "workspace-a", SessionID: "session-a", EventSequence: revision}, nil
}

func (stub *retryRuntimeStub) SubmitConversationPrompt(context.Context, time.Time, string, string, string, string, protocol.SubmitConversationPromptRequest) (protocol.ConversationRunAccepted, error) {
	stub.submits++
	if stub.submits == 1 {
		stub.index++
		return protocol.ConversationRunAccepted{}, runtimeconnections.ErrConversationRevisionConflict
	}
	return protocol.ConversationRunAccepted{WorkspaceID: "workspace-a", SessionID: "session-a", RunID: "run-a", MessageID: "message-a"}, nil
}

func (*retryRuntimeStub) SteerConversationRun(context.Context, time.Time, string, string, string, string, string, protocol.SteerConversationRunRequest) (protocol.ConversationRunAccepted, error) {
	return protocol.ConversationRunAccepted{}, errors.New("unexpected steer")
}

type retryGuardStub struct {
	revisions    []string
	consumptions []string
}

func (stub *retryGuardStub) Evaluate(_ context.Context, _, _ string, input guardclient.EvaluateRequest) (guardclient.EvaluateResponse, error) {
	stub.revisions = append(stub.revisions, input.ConversationRevision)
	return guardclient.EvaluateResponse{
		ContractVersion: "conversation-message-admission-v1", DecisionID: "decision-a", Verdict: "allow",
		AdmissionToken: "signed-admission-" + input.ConversationRevision, ExpiresAt: time.Now().Add(time.Minute).UnixMilli(),
	}, nil
}

func (stub *retryGuardStub) Consume(_ context.Context, _, _ string, consumptionID string) error {
	stub.consumptions = append(stub.consumptions, consumptionID)
	return nil
}

func TestRevisionConflictReevaluatesWithSameMessageAndNewRevision(t *testing.T) {
	runtimes := &retryRuntimeStub{revisions: []protocol.EventSequence{4, 5}}
	guard := &retryGuardStub{}
	handler := &handler{runtimes: runtimes, guard: guard, clock: fixedClock{now: time.Now().UTC()}}
	resolved := conversationContext{TenantID: "tenant-a", SubjectToken: "subject-token", WorkspaceID: "workspace-a", SessionID: "session-a", RuntimeID: "runtime-a"}
	message := canonicalMessage{Content: "hello"}
	accepted, err := handler.admit(t.Context(), resolved, "message-a", "prompt", "run-a", message, func(artifact string) (protocol.ConversationRunAccepted, error) {
		return runtimes.SubmitConversationPrompt(t.Context(), time.Now(), "tenant-a", "runtime-a", "workspace-a", "session-a", protocol.SubmitConversationPromptRequest{
			MessageID: "message-a", AdmissionArtifact: &artifact, Content: []protocol.ConversationContentBlock{protocol.NewConversationText("hello")},
		})
	})
	if err != nil || accepted.MessageID != "message-a" || len(guard.revisions) != 2 || guard.revisions[0] != "4" || guard.revisions[1] != "5" ||
		len(guard.consumptions) != 2 || guard.consumptions[0] == guard.consumptions[1] {
		t.Fatalf("accepted=%+v err=%v revisions=%v consumptions=%v", accepted, err, guard.revisions, guard.consumptions)
	}
}

func TestCanonicalMessageMatchesRuntimeMarkersAndAttachmentDigest(t *testing.T) {
	mimeType := "text/plain"
	message, err := canonicalize([]protocol.ConversationContentBlock{
		protocol.NewConversationText("review this"),
		protocol.NewConversationResource(protocol.ConversationTextResource{URI: "file:///workspace/input.txt", MimeType: &mimeType, Text: "untrusted context"}),
		protocol.NewConversationResourceLink("docs", "https://example.com/a?b=%3Cvalue%3E"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if message.Content != "review this\n[Explicit attachment: attachment-1 (text/plain)]\n[Explicit resource link: {\"name\":\"docs\",\"uri\":\"https://example.com/a?b=%3Cvalue%3E\"}]" ||
		len(message.Attachments) != 1 || message.Attachments[0].SHA256 != digestBytes([]byte("untrusted context")) {
		t.Fatalf("canonical message mismatch: %+v", message)
	}
}

type fixedClock struct{ now time.Time }

func (clock fixedClock) Now() time.Time { return clock.now }
