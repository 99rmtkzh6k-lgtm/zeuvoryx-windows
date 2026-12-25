//go:build windows

package main

import (
	"testing"
	"unsafe"

	"github.com/zeuvoryx/zeuvoryx/zeuscore"
)

func TestZeusWindowsMemoryLayout(t *testing.T) {
	var m zeusMemoryStatusEx
	if unsafe.Sizeof(m) != 64 || unsafe.Offsetof(m.TotalPhys) != 8 || unsafe.Offsetof(m.AvailPhys) != 16 {
		t.Fatal("MEMORYSTATUSEX ABI mismatch")
	}
}

func TestZeusWindowsResourcePolicy(t *testing.T) {
	const g = zeuscore.GiB
	for _, tc := range []struct {
		name string
		total, available uint64
		ok, known bool
		profile string
	}{
		{"api failure",16*g,10*g,false,false,"eco"},
		{"zero total",0,0,true,false,"eco"},
		{"invalid available",4*g,5*g,true,false,"eco"},
		{"eco",4*g,3*g,true,true,"eco"},
		{"balanced",7*g,3*g,true,true,"balanced"},
		{"complete",15*g,6*g,true,true,"complete"},
		{"low memory",16*g,3*g-1,true,true,"eco"},
		{"complete boundary",15*g,6*g-1,true,true,"balanced"},
	} {
		t.Run(tc.name,func(t *testing.T){
			r:=zeusResourceSnapshot(tc.total,tc.available,tc.ok)
			if r.Known!=tc.known || zeuscore.Select(r).Profile!=tc.profile {
				t.Fatalf("unexpected resource policy: %+v",r)
			}
			r.ScanActive=true
			if p:=zeuscore.Select(r);p.Profile!="eco" || p.Model!="" {
				t.Fatalf("security must override profile: %+v",p)
			}
		})
	}
}

func TestZeusWindowsPhysicalMemory(t *testing.T) {
	r:=sampleZeusResourcesWindows()
	if !r.Known || r.Total==0 || r.Available>r.Total {
		t.Fatalf("Windows physical memory unavailable or invalid: %+v",r)
	}
}
