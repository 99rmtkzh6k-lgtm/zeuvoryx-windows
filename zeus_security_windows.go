//go:build windows

package main

import "sync"

// zeusSecurityGate tracks admitted security operations independently of
// resource sampling. Acquire must precede operation start; release must follow
// actual completion, including cancellation and failed admission.
type zeusSecurityGate struct {
	mu sync.Mutex
	bridge *zeusBridge
	active uint64
	closed bool
	cancelSTT func()
}

func newZeusSecurityGate(bridge *zeusBridge) *zeusSecurityGate {
	return &zeusSecurityGate{bridge: bridge}
}

// Acquire returns an idempotent release function. A closed gate rejects
// admission; the caller must not start an operation after rejection.
func (g *zeusSecurityGate) Acquire() (func(), bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.closed || g.bridge == nil || g.active == ^uint64(0) {
		return nil, false
	}
	g.active++
	g.bridge.SetSecurityActive(true)
	if g.cancelSTT!=nil {g.cancelSTT()}
	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			defer g.mu.Unlock()
			g.active--
			if g.active == 0 && !g.closed {
				g.bridge.SetSecurityActive(false)
			}
		})
	}, true
}

// Seal prevents new admission and keeps inference disabled during shutdown.
// It does not wait for workers or close the bridge while holding the lock.
func (g *zeusSecurityGate) Seal() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.closed = true
	if g.cancelSTT!=nil {g.cancelSTT()}
	if g.bridge != nil {
		g.bridge.SetSecurityActive(true)
	}
}
