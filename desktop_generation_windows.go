package main

import "sync"

// desktopGeneration serializes instance identity and exit classification.
// It owns no COM pointers and never starts or stops the scanner.
type desktopGeneration struct {
	mu sync.Mutex
	id uint64
	active bool
	reason desktopExitReason
}

// begin starts a generation only after the previous one has been retired.
func (g *desktopGeneration) begin() (uint64, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active || g.id == ^uint64(0) {
		return 0, false
	}
	g.id++
	g.active = true
	g.reason = desktopExitUnknown
	return g.id, true
}

// observe accepts only explicitly classified events from the active instance.
// A terminal decision cannot be overwritten by a late recoverable event.
func (g *desktopGeneration) observe(id uint64, reason desktopExitReason) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.active || id == 0 || id != g.id {
		return false
	}
	switch reason {
	case desktopExitVoluntary, desktopExitFatal, desktopExitRecoverable:
	default:
		return false
	}
	if g.reason == desktopExitVoluntary || g.reason == desktopExitFatal {
		return false
	}
	g.reason = reason
	return true
}

func (g *desktopGeneration) retire(id uint64) (desktopExitReason, bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.active || id == 0 || id != g.id {
		return desktopExitUnknown, false
	}
	g.active = false
	return g.reason, true
}
