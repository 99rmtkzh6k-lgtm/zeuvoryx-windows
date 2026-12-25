//go:build windows

package main

import (
	"context"
	"sync"
	"testing"

	"github.com/zeuvoryx/zeuvoryx/zeuscore"
)

func TestZeusSecurityLeaseLifecycle(t *testing.T) {
	b := newZeusBridge(context.Background(), nil)
	defer b.Close()
	b.UpdateResources(zeuscore.Resources{Known:true, Total:16*zeuscore.GiB, Available:10*zeuscore.GiB})
	g := newZeusSecurityGate(b)
	a, ok := g.Acquire()
	if !ok { t.Fatal("first admission rejected") }
	defer a()
	c, ok := g.Acquire()
	if !ok { t.Fatal("second admission rejected") }
	defer c()
	if s:=b.Status(); !s.SecurityActive || s.Policy.Model!="" { t.Fatalf("%+v",s) }
	a()
	a()
	if !b.Status().SecurityActive { t.Fatal("premature release") }
	c()
	if s:=b.Status(); s.SecurityActive || s.Policy.Profile!="complete" { t.Fatalf("%+v",s) }
}

func TestZeusSecuritySeal(t *testing.T) {
	b := newZeusBridge(context.Background(), nil)
	defer b.Close()
	g := newZeusSecurityGate(b)
	release, ok := g.Acquire()
	if !ok { t.Fatal("admission rejected") }
	g.Seal()
	g.Seal()
	release()
	if _, ok := g.Acquire(); ok { t.Fatal("admission after seal") }
	if !b.Status().SecurityActive { t.Fatal("shutdown block lost") }
}

func TestZeusSecurityConcurrentLeases(t *testing.T) {
	b := newZeusBridge(context.Background(), nil)
	defer b.Close()
	g := newZeusSecurityGate(b)
	var wg sync.WaitGroup
	for i:=0;i<16;i++ {
		wg.Add(1)
		go func(){
			defer wg.Done()
			for j:=0;j<100;j++ {
				release,ok:=g.Acquire()
				if !ok { t.Error("unexpected rejection"); return }
				if !b.Status().SecurityActive { t.Error("active lease without security block") }
				release()
				release()
			}
		}()
	}
	wg.Wait()
	if b.Status().SecurityActive { t.Fatal("security block leaked") }
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.active!=0 { t.Fatalf("leaked leases: %d",g.active) }
}
