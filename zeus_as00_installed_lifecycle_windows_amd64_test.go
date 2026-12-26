//go:build windows && amd64

package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/zeuvoryx/zeuvoryx/zeuscore"
)

// This is a real installed runtime, not a mocked infer function. Pause only
// the test launcher at the boundary after the real child is ready, so a
// cancellation cannot race a fast response. The supervisor owns cleanup.
func TestZeusInstalledRuntimeCancelAS00LAB(t *testing.T) {
 zeusInstalledRuntimeCancelAS00LAB(t,false)
}
func TestZeusInstalledCompleteRuntimeCancelAS00LAB(t *testing.T) {
 if os.Getenv("ZEUS_LAB_COMPLETE_STATE")!="present"{t.Skip("dual-model installed standard-user proof only")}
 zeusInstalledRuntimeCancelAS00LAB(t,true)
}
func zeusInstalledRuntimeCancelAS00LAB(t *testing.T,complete bool) {
 t.Helper()
	if os.Getenv("ZEUS_AS00_INSTALLED_PROOF") != "1" {
		t.Skip("requires isolated standard-user installation proof")
	}
	base, err := zeusProgramFiles()
	if err != nil {
		t.Fatal(err)
	}
	manifest := zeusRuntimeManifestAt(base)
	model:=zeusBalancedModel
 if complete{model=zeusCompleteModel}
	if os.Getenv("ZEUS_REAL_RUNTIME_DIR") != filepath.Dir(manifest.Models[model].Path) {
		t.Fatal("fixed installation required")
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	resources := zeuscore.Resources{Known: true, Total: 8 * zeuscore.GiB, Available: 4 * zeuscore.GiB}
 if complete{resources=zeuscore.Resources{Known:true,Total:16*zeuscore.GiB,Available:10*zeuscore.GiB}}
 if zeuscore.Select(resources).Model!=model{t.Fatal("test policy selected wrong model")}
 product, probe := newZeusDesktopBridge(ctx, nil)
	defer product.Close()
	product.UpdateResources(resources)
	if err := probe(); err != nil || !product.Status().RuntimeAvailable {
		t.Fatalf("installed provisioning: %v", err)
	}
	launch := zeusRuntimeLauncherAt(manifest, base)
	started := make(chan *zeusLABObservedProcess, 1)
	b := newZeusBridgeWithRuntime(ctx, manifest, func(run context.Context, selection zeuscore.RuntimeSelection, token string) (zeuscore.RuntimeProcess, error) {
		if selection.Model!=model{return nil,zeuscore.ErrRuntimePolicy}
  p, err := launch(run, selection, token)
		if err != nil {
			return p, err
		}
		real, ok := p.(*zeusLaunchedRuntime)
		if !ok || real == nil {
			if p != nil {
				_ = p.Close()
			}
			return nil, errors.New("not the real Windows runtime")
		}
		pid, _, pidErr := zeusGetPID.Call(uintptr(real.process))
		if pid == 0 {
			return nil, errors.Join(fmt.Errorf("GetProcessId: %v", pidErr), real.Close())
		}
		witness, err := syscall.OpenProcess(0x00100410, false, uint32(pid))
		if err != nil {
			return nil, errors.Join(err, real.Close())
		}
		observed := &zeusLABObservedProcess{zeusLaunchedRuntime: real, t: t, witness: witness, pid: uint32(pid)}
		if err := real.CheckIdentity(run, selection, real.endpoint); err != nil {
			return observed, err
		}
		if err := zeuscore.WaitRuntimeReady(run, real.endpoint, 20*time.Second); err != nil {
			return observed, err
		}
		t.Logf("AS00_CANCEL_REAL_CHILD model=%s pid=%d port=%d ready=true", model,pid, real.endpoint.Port)
		started <- observed
		// Deliberate test-only synchronization: no mock process and no
		// detached goroutine. The cancellation causes the production
		// supervisor to close the returned real process and its job.
		<-run.Done()
		return observed, run.Err()
	}, zeuscore.AsyncOptions{}, nil)
	defer b.Close()
	b.UpdateResources(resources)
	bindings := map[string]any{}
	if err := registerZeusCoreBindings(func(n string, f any) bool { bindings[n] = f; return true }, b); err != nil {
		t.Fatal(err)
	}
	submit := bindings["zeusCoreSubmit"].(func(zeuscore.Request) (string, error))
	cancel := bindings["zeusCoreCancel"].(func(string) bool)
	poll := bindings["zeusCorePoll"].(func(string) zeuscore.AsyncResult)
	id, err := submit(zeuscore.Request{Kind: "conversation", Language: "pt", Question: "Escreva uma saudação curta e amigável em português."})
	if err != nil {
		t.Fatal(err)
	}
	var observed *zeusLABObservedProcess
	select {
	case observed = <-started:
	case <-time.After(28 * time.Second):
		t.Fatal("real launch did not reach cancellation boundary")
	}
	if r := poll(id); r.State != zeuscore.AsyncStatePending {
		t.Fatalf("expected pending before cancellation: %+v", r)
	}
	if !cancel(id) {
		t.Fatal("native cancellation rejected")
	}
	if r := zeusBridgeTestAwait(t, b, id); r.State != zeuscore.AsyncStateCancelled || r.Text != "" || r.Source != "" {
		t.Fatalf("cancelled request published output: %+v", r)
	}
	if !observed.closed || observed.evidenceErr != nil || observed.lease != nil {
		t.Fatalf("owned job cleanup incomplete: closed=%t error=%v", observed.closed, observed.evidenceErr)
	}
	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", observed.endpoint.Port))
	if err != nil {
		t.Fatalf("cancelled runtime port not reusable: %v", err)
	}
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	// Cancel does not make the bridge unavailable for deterministic help.
	id, err = submit(zeuscore.Request{Kind: "support", Language: "pt", Topic: "defender"})
	if err != nil {
		t.Fatal(err)
	}
	if r := zeusBridgeTestAwait(t, b, id); r.State != zeuscore.AsyncStateCompleted || r.Source != "curated-product-fact" || !strings.Contains(r.Text, "Defender") {
		t.Fatalf("support after cancellation: %+v", r)
	}
	b.Close()
	if s := b.Status(); s.Async.Busy || !s.Closed || s.RuntimeAvailable {
		t.Fatalf("incomplete bridge shutdown: %+v", s)
	}
	t.Log("AS00_CANCEL_NATIVE_PASS real child terminated; lease released; port reusable; support available; no cancelled text")
}

// Run only after the isolated LAB uninstaller has removed the runtime.
// This checks the production desktop factory under the same standard token.
func TestZeusInstalledRuntimeAbsentAS00LAB(t *testing.T) {
	if os.Getenv("ZEUS_AS00_MISSING_RUNTIME") != "1" {
		t.Skip("requires isolated post-uninstall standard-user proof")
	}
	base, err := zeusProgramFiles()
	if err != nil {
		t.Fatal(err)
	}
	m := zeusRuntimeManifestAt(base)
	for _, path := range []string{m.Engine.Path, m.Models[zeusBalancedModel].Path, m.Models[zeusCompleteModel].Path} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("expected absence, not another access error: %s: %v", path, err)
		}
	}
	b, probe := newZeusDesktopBridge(context.Background(), nil)
	defer b.Close()
	b.UpdateResources(zeuscore.Resources{Known: true, Total: 8 * zeuscore.GiB, Available: 4 * zeuscore.GiB})
	if err := probe(); err == nil || b.Status().RuntimeAvailable {
		t.Fatal("missing runtime advertised")
	}
	if _, err := b.Submit(zeuscore.Request{Kind: "conversation", Language: "pt", Question: "Escreva uma saudação curta e amigável em português."}); !errors.Is(err, zeuscore.ErrUnavailable) {
		t.Fatalf("missing runtime admission: %v", err)
	}
	fact, err := b.VerifiedFact("Qual é a capital do Brasil?", "pt")
	if err != nil || !fact.Handled || fact.Text != "Brasília" || fact.Source == "" {
		t.Fatalf("offline verified fact: %+v, %v", fact, err)
	}
	for _, lang := range []string{"pt", "en", "es"} {
		want, ok := zeuscore.SupportAnswer("defender", lang)
		if !ok {
			t.Fatal("missing support oracle")
		}
		id, err := b.Submit(zeuscore.Request{Kind: "support", Language: lang, Topic: "defender"})
		if err != nil {
			t.Fatal(err)
		}
		if r := zeusBridgeTestAwait(t, b, id); r.State != zeuscore.AsyncStateCompleted || r.Text != want || r.Source != "curated-product-fact" {
			t.Fatalf("offline help %s: %+v", lang, r)
		}
	}
	b.Close()
	if s := b.Status(); s.Async.Busy || !s.Closed || s.RuntimeAvailable {
		t.Fatalf("incomplete fallback shutdown: %+v", s)
	}
	t.Log("AS00_ABSENT_RUNTIME_PASS missing engine/model; generation denied; verified fact and PT/EN/ES support available")
}
