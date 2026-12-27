package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// Item 4 only: an actual Win32 sharing violation, not a simulated error.
func TestPA24SharingViolation(t *testing.T) {
	root := pa2TestRoot(t)
	held := pa2Fixture(t, root, "held.tmp")
	plan, err := pa2PlanTemp(root, time.Now())
	if err != nil || len(plan.files) != 1 {
		t.Fatalf("preview: %+v %v", plan, err)
	}
	path, err := syscall.UTF16PtrFromString(held)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(path, syscall.GENERIC_READ, 0, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { if h != 0 { syscall.CloseHandle(h) } }()
	probe, _, err := pa2Open(held, pa2ReadAttributes|pa2Delete, 0)
	if err == nil {
		syscall.CloseHandle(probe)
		t.Fatal("exclusive open unexpectedly succeeded")
	}
	if !errors.Is(err, syscall.Errno(32)) {
		t.Fatalf("expected ERROR_SHARING_VIOLATION (32), got %v", err)
	}
	n, b, skip := pa2ApplyTemp(plan, time.Now())
	if n != 0 || b != 0 || skip != 1 {
		t.Fatalf("deleted=%d bytes=%d skipped=%d", n, b, skip)
	}
	var buf [3]byte
	var read uint32
	if err := syscall.ReadFile(h, buf[:], &read, nil); err != nil || read != 3 || string(buf[:]) != "abc" {
		t.Fatalf("original handle/data not preserved: %d %q %v", read, buf, err)
	}
	// Close only the test-owned handle, after the refusal; never retry deletion.
	if err := syscall.CloseHandle(h); err != nil {
		t.Fatal(err)
	}
	h = 0
	got, err := os.ReadFile(held)
	if err != nil || string(got) != "abc" {
		t.Fatalf("file not preserved: %q %v", got, err)
	}
	t.Log("PA24_REAL_ERROR_SHARING_VIOLATION=32 deleted=0 bytes=0 skipped=1 handle/data preserved; no retry")
}

// Test both exclusion at preview and a reparse point introduced after preview.
func TestPA24OutsideSymlink(t *testing.T) {
	root := pa2TestRoot(t)
	outside := pa2TestRoot(t)
	target := pa2Fixture(t, outside, "outside.tmp")
	before, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link.tmp")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(link)
	info, err := os.Lstat(link)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("not a real symlink: %v %v", info, err)
	}
	plan, err := pa2PlanTemp(root, time.Now())
	if err != nil || len(plan.files) != 0 {
		t.Fatalf("preexisting link accepted: %+v %v", plan, err)
	}
	candidate := pa2Fixture(t, root, "candidate.tmp")
	plan, err = pa2PlanTemp(root, time.Now())
	if err != nil || len(plan.files) != 1 || plan.files[0].name != "candidate.tmp" {
		t.Fatalf("preview: %+v %v", plan, err)
	}
	original := filepath.Join(root, "original.bak")
	if err := os.Rename(candidate, original); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, candidate); err != nil {
		t.Fatal(err)
	}
	defer os.Remove(candidate)
	n, b, skip := pa2ApplyTemp(plan, time.Now())
	if n != 0 || b != 0 || skip != 1 {
		t.Fatalf("deleted=%d bytes=%d skipped=%d", n, b, skip)
	}
	for _, p := range []string{link, candidate} {
		i, err := os.Lstat(p)
		if err != nil || i.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("link was not preserved: %s %v %v", p, i, err)
		}
		resolved, err := os.Stat(p)
		targetInfo, targetErr := os.Stat(target)
		if err != nil || targetErr != nil || !os.SameFile(resolved, targetInfo) {
			t.Fatalf("link target changed: %s %v %v", p, err, targetErr)
		}
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != string(before) {
		t.Fatalf("outside target changed: %q %v", got, err)
	}
	got, err = os.ReadFile(original)
	if err != nil || string(got) != "abc" {
		t.Fatalf("original candidate changed: %q %v", got, err)
	}
	t.Log("PA24_REAL_OUTSIDE_SYMLINK preexisting excluded; swapped link skipped=1 deleted=0 bytes=0; links and outside target preserved")
}
