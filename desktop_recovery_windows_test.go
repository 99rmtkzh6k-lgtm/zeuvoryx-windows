package main

import (
	"context"
	"testing"
	"time"
)

func TestDesktopRecoveryBudget(t *testing.T) {
	var b desktopRecoveryBudget
	for _, want := range []time.Duration{time.Second, 2*time.Second, 4*time.Second} {
		got, ok := b.reserve()
		if !ok || got != want { t.Fatalf("delay=%v allowed=%v want=%v", got, ok, want) }
	}
	for i := 0; i < 2; i++ {
		if _, ok := b.reserve(); ok { t.Fatal("exhausted budget allowed recovery") }
	}
}

func TestDesktopRecoveryCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := waitDesktopRecovery(ctx, time.Hour); err != context.Canceled {
		t.Fatalf("expected cancellation, got %v", err)
	}
}

func TestDesktopRecoveryWaitCompletes(t *testing.T) {
	if err := waitDesktopRecovery(context.Background(), 0); err != nil {
		t.Fatal(err)
	}
}
