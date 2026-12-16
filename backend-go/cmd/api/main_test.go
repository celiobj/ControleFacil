package main

import (
	"context"
	"testing"
)

type negotiationCancellerStub struct {
	calls int
}

func (s *negotiationCancellerStub) CancelExpiredNegotiations(context.Context) (int64, error) {
	s.calls++
	return 0, nil
}

func TestExpiredNegotiationWorkerDoesNotRunWhenDisabled(t *testing.T) {
	store := &negotiationCancellerStub{}
	started := startExpiredNegotiationWorker(context.Background(), store, false)

	if started {
		t.Fatal("worker must not start when disabled")
	}
	if store.calls != 0 {
		t.Fatalf("disabled worker executed a database mutation %d times", store.calls)
	}
}
