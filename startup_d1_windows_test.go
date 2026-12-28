//go:build windows && labstartupd1

package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// The test executable runs the real main entry, not a mock.
// The helper never runs as part of the ordinary gate.
func TestStartupD1Child(t *testing.T) {
	mode, ok := os.LookupEnv("LAB_D1_CHILD")
	if !ok { return }
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	os.Args = []string{os.Args[0]}
	switch mode {
	case "manual":
	case "version": os.Args = append(os.Args, "--version")
	case "conflict": os.Args = append(os.Args, "--windows-startup=enable", "--auto")
	default: os.Args = append(os.Args, "--windows-startup="+mode)
	}
	main()
	os.Exit(0)
}

func startupD1ChildCommand(ctx context.Context, mode string) *exec.Cmd {
	c := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestStartupD1Child$")
	c.Env = append(os.Environ(), "LAB_D1_CHILD="+mode)
	return c
}

func startupD1ReadActual(t *testing.T, name string) (string, bool) {
	t.Helper()
	key, err := startupD1Open(false, false)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) { return "", false }
	if err != nil { t.Fatal(err) }
	defer syscall.RegCloseKey(key)
	v, present, err := startupD1Read(key, name)
	if err != nil { t.Fatal(err) }
	return v, present
}

func startupD1WindowOf(pid int) uintptr {
	hwnd := eU("FindWindowW", ePtr(unsafe.Pointer(entryClassName)), 0)
	if hwnd == 0 { return 0 }
	var got uint32
	eU("GetWindowThreadProcessId", hwnd, ePtr(unsafe.Pointer(&got)))
	if int(got) != pid { return 0 }
	return hwnd
}

func startupD1Child(t *testing.T, mode string, wantWindow bool) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	c := startupD1ChildCommand(ctx, mode)
	var output bytes.Buffer
	c.Stdout, c.Stderr = &output, &output
	if err := c.Start(); err != nil { t.Fatal(err) }
	done := make(chan error, 1)
	go func(){ done <- c.Wait() }()
	saw := false
	ticker := time.NewTicker(15*time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case err := <-done:
			if err != nil { t.Fatalf("child %s: %v %s", mode, err, output.String()) }
			if saw != wantWindow { t.Fatalf("child %s window=%t want=%t", mode, saw, wantWindow) }
			if mode == "logon" && output.Len() != 0 { t.Fatalf("logon emitted output: %q", output.String()) }
			return output.String()
		case <-ticker.C:
			if hwnd := startupD1WindowOf(c.Process.Pid); hwnd != 0 {
				if !wantWindow { cancel(); <-done; t.Fatalf("unexpected visual confirmation for %s", mode) }
				if !saw {
					saw = true
					// Native manual window genuinely reached: cancel without a scan.
					eU("PostMessageW", hwnd, 0x0010, 0, 0)
				}
			}
		case <-ctx.Done():
			<-done
			t.Fatalf("child %s timed out", mode)
		}
	}
}

func TestStartupD1EntryAndHKCU(t *testing.T) {
	// CI disposable user only. Refuse touching a preexisting production value.
	// Command is the actual test executable that invokes main; no final product EXE.
	exe, err := os.Executable()
	if err != nil { t.Fatal(err) }
	command, err := startupD1Command(exe)
	if err != nil { t.Fatal(err) }
	if _, present := startupD1ReadActual(t, startupD1Value); present {
		t.Fatal("preexisting ZEUVORYX startup registration: refusing to modify")
	}
	defer func() {
		if _, e := startupD1Registration("disable", startupD1Value, command); e != nil { t.Errorf("cleanup: %v", e) }
	}()
	if s := startupD1Child(t, "status", false); !strings.Contains(s, "HKCU=false") { t.Fatal(s) }
	startupD1Child(t, "manual", true)
	startupD1Child(t, "logon", false)
	if _, present := startupD1ReadActual(t, startupD1Value); present { t.Fatal("default or logon wrote registry") }
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, e := startupD1ChildCommand(ctx, "conflict").CombinedOutput()
	if e == nil || !strings.Contains(string(out), "deve ser exclusivo") { t.Fatalf("conflict not refused: %v %s", e, out) }
	if _, present := startupD1ReadActual(t, startupD1Value); present { t.Fatal("conflicting flags wrote registry") }
	if s := startupD1Child(t, "enable", false); !strings.Contains(s, "HKCU=true") { t.Fatal(s) }
	if v, present := startupD1ReadActual(t, startupD1Value); !present || v != command { t.Fatalf("registration mismatch %t %q", present, v) }
	startupD1Child(t, "enable", false)
	startupD1Child(t, "logon", false)
	if v, present := startupD1ReadActual(t, startupD1Value); !present || v != command { t.Fatal("logon modified registration") }
	startupD1Child(t, "manual", true)
	if s := startupD1Child(t, "disable", false); !strings.Contains(s, "HKCU=false") { t.Fatal(s) }
	startupD1Child(t, "disable", false)
	startupD1Child(t, "logon", false)
	if _, present := startupD1ReadActual(t, startupD1Value); present { t.Fatal("own registration residue") }
	if s := startupD1Child(t, "version", false); !strings.Contains(s, "-lab") { t.Fatal(s) }
	t.Log("D1_REAL_MAIN_HKCU opt-in=false default; explicit enable/disable; silent logon before/after; manual native confirmation; conflict rejected; no own value residue; version unchanged")
}

func TestStartupD1Collision(t *testing.T) {
	name := fmt.Sprintf("ZEUVORYX LAB D1 collision %d", os.Getpid())
	key, err := startupD1Open(true, false)
	if err != nil { t.Fatal(err) }
	defer syscall.RegCloseKey(key)
	if _, present, e := startupD1Read(key, name); e != nil || present { t.Fatal("unexpected preexisting fixture value", e) }
	const sentinel = "external sentinel -- not ours"
	if err = startupD1SetOwn(key, name, sentinel); err != nil { t.Fatal(err) }
	defer func(){ if e := startupD1DeleteOwn(key, name); e != nil { t.Error(e) } }()
	for _, mode := range []string{"enable","disable","status","logon"} {
		if _, e := startupD1Registration(mode, name, "other"); e == nil { t.Fatalf("collision accepted for %s", mode) }
		v, present, e := startupD1Read(key, name)
		if e != nil || !present || v != sentinel { t.Fatalf("collision altered: %q %t %v", v, present, e) }
	}
	t.Log("D1_COLLISION_PRESERVED all modes; fixture value removed")
}

func TestStartupD1Command(t *testing.T) {
	v, e := startupD1Command("C:\\Program Files\\ZEUVORYX\\ZEUVORYX.exe")
	if e != nil || v != "\"C:\\Program Files\\ZEUVORYX\\ZEUVORYX.exe\" --windows-startup=logon" { t.Fatalf("%q %v", v, e) }
	for _, p := range []string{"relative.exe","C:\\bad\"argument.exe","C:\\folder\\"+strings.Repeat("x",260)+".exe","C:\\file.cmd"} {
		if _, e = startupD1Command(p); e == nil { t.Fatalf("unsafe command accepted: %q", p) }
	}
	t.Log("D1_COMMAND quoted absolute exe, invalid and overlong commands rejected")
}
