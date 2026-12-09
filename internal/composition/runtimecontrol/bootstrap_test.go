package runtimecontrol

import (
	"fmt"
	"testing"
)

func TestOwnedBootstrapClearsEveryBufferAndDeliversOnce(t *testing.T) {
	input := []byte("sensitive-runtime-bootstrap")
	bootstrap, err := NewOwnedBootstrap(input)
	if err != nil {
		t.Fatal(err)
	}
	for index, value := range input {
		if value != 0 {
			t.Fatalf("input byte %d was not cleared", index)
		}
	}

	var delivered []byte
	if err := bootstrap.Deliver(t.Context(), func(payload []byte) error {
		if string(payload) != "sensitive-runtime-bootstrap" {
			t.Fatalf("payload=%q", payload)
		}
		delivered = payload
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for index, value := range delivered {
		if value != 0 {
			t.Fatalf("delivery byte %d was not cleared", index)
		}
	}
	if err := bootstrap.Deliver(t.Context(), func([]byte) error { return nil }); err == nil {
		t.Fatal("bootstrap was delivered twice")
	}
	if fmt.Sprintf("%v %#v", bootstrap, bootstrap) != "[redacted] [redacted]" {
		t.Fatalf("bootstrap formatting leaked: %v %#v", bootstrap, bootstrap)
	}
}

func TestOwnedBootstrapRejectsEmptyAndOversizedMaterialAfterClearing(t *testing.T) {
	if _, err := NewOwnedBootstrap(nil); err == nil {
		t.Fatal("empty bootstrap accepted")
	}
	oversized := make([]byte, MaxBootstrapBytes+1)
	for index := range oversized {
		oversized[index] = 7
	}
	if _, err := NewOwnedBootstrap(oversized); err == nil {
		t.Fatal("oversized bootstrap accepted")
	}
	for index, value := range oversized {
		if value != 0 {
			t.Fatalf("oversized byte %d was not cleared", index)
		}
	}
}
