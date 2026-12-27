package main

import (
	"context"
	"sync"
	"time"
)

// desktopRecoveryBudget limits each fault episode; successful creation alone
// does not reset the budget. Stability is measured by actual UI heartbeats.
type desktopRecoveryBudget struct {
	mu sync.Mutex
	attempts int
 stableSince time.Time
 lastHeartbeat time.Time
}

const desktopRecoveryMaxAttempts = 3

func (b *desktopRecoveryBudget) reserve() (time.Duration, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.attempts >= desktopRecoveryMaxAttempts {
		return 0, false
	}
	delay := time.Second << uint(b.attempts)
	b.attempts++
	return delay, true
}

// waitDesktopRecovery must run outside the STA message pump.
func waitDesktopRecovery(ctx context.Context, delay time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return ctx.Err()
	}
}
