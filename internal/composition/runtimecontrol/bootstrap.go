package runtimecontrol

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

const MaxBootstrapBytes = 64 << 10

type OwnedBootstrap struct {
	mu        sync.Mutex
	payload   []byte
	delivered bool
}

func NewOwnedBootstrap(payload []byte) (*OwnedBootstrap, error) {
	if len(payload) == 0 || len(payload) > MaxBootstrapBytes {
		clear(payload)
		return nil, errors.New("runtime bootstrap size is invalid")
	}
	owned := append([]byte(nil), payload...)
	clear(payload)
	return &OwnedBootstrap{payload: owned}, nil
}

func (bootstrap *OwnedBootstrap) Deliver(ctx context.Context, consume func([]byte) error) error {
	if bootstrap == nil || ctx == nil || consume == nil {
		return errors.New("runtime bootstrap delivery is invalid")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	bootstrap.mu.Lock()
	if bootstrap.delivered || len(bootstrap.payload) == 0 {
		bootstrap.mu.Unlock()
		return errors.New("runtime bootstrap was already consumed")
	}
	delivery := append([]byte(nil), bootstrap.payload...)
	clear(bootstrap.payload)
	bootstrap.payload = nil
	bootstrap.delivered = true
	bootstrap.mu.Unlock()
	defer clear(delivery)
	return consume(delivery)
}

func (*OwnedBootstrap) String() string { return "[redacted]" }

func (*OwnedBootstrap) GoString() string { return "[redacted]" }

func (bootstrap *OwnedBootstrap) Format(state fmt.State, _ rune) {
	_, _ = state.Write([]byte("[redacted]"))
}
