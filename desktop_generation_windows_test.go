package main

import "testing"

func TestDesktopGenerationRejectsStaleEvents(t *testing.T) {
	var g desktopGeneration
	first, ok := g.begin()
	if !ok || first == 0 { t.Fatal("first generation") }
	if _, ok := g.begin(); ok { t.Fatal("overlapping generation") }
	if !g.observe(first, desktopExitRecoverable) { t.Fatal("valid failure rejected") }
	if r, ok := g.retire(first); !ok || r != desktopExitRecoverable { t.Fatal("retire failure") }
	second, ok := g.begin()
	if !ok || second == first { t.Fatal("second generation") }
	if g.observe(first, desktopExitFatal) { t.Fatal("stale event accepted") }
	if _, ok := g.retire(first); ok { t.Fatal("stale retirement accepted") }
	if g.observe(second, desktopExitReason(255)) { t.Fatal("invalid event accepted") }
	if !g.observe(second, desktopExitVoluntary) { t.Fatal("close rejected") }
	if g.observe(second, desktopExitRecoverable) { t.Fatal("terminal decision overwritten") }
	if r, ok := g.retire(second); !ok || r != desktopExitVoluntary { t.Fatal("close lost") }
	if g.observe(second, desktopExitFatal) { t.Fatal("retired event accepted") }
}

func TestDesktopGenerationUnknownOutcome(t *testing.T) {
	var g desktopGeneration
	id, ok := g.begin()
	if !ok { t.Fatal("begin failed") }
	if r, ok := g.retire(id); !ok || r != desktopExitUnknown { t.Fatal("invented exit reason") }
}
