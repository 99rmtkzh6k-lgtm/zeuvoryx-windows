//go:build windows && amd64

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"github.com/zeuvoryx/zeuvoryx/zeuscore"
)

// Test-only observation of the real process. No fake inference or job handle duplication.
type zeusLABMemory struct {
	Size, Faults                                          uint32
	PeakWorking, Working, PeakPaged, Paged, PeakNonPaged  uintptr
	NonPaged, Pagefile, PeakPagefile, Private              uintptr
}

type zeusLABAccounting struct {
	User, Kernel, PeriodUser, PeriodKernel int64
	Faults, Total, Active, Terminated       uint32
}

type zeusLABObservedProcess struct {
	*zeusLaunchedRuntime
	t       *testing.T
	witness syscall.Handle // independent process handle; does not keep the job alive
	pid     uint32
	closed  bool
}

func (p *zeusLABObservedProcess) Close() error {
	p.t.Helper()
	if p.closed {
		return errors.New("supervisor called Close twice")
	}
	p.closed = true
	var evidenceErr error
	mem := zeusLABMemory{Size: uint32(unsafe.Sizeof(zeusLABMemory{}))}
	getMemory := syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "psapi.dll")).NewProc("GetProcessMemoryInfo")
	ok, _, memErr := getMemory.Call(uintptr(p.witness), uintptr(unsafe.Pointer(&mem)), uintptr(mem.Size))
	if ok == 0 || mem.PeakWorking == 0 {
		evidenceErr = fmt.Errorf("GetProcessMemoryInfo: result=%d peak=%d error=%v", ok, mem.PeakWorking, memErr)
	} else {
		p.t.Logf("RAM pid=%d working_set_bytes=%d peak_working_set_bytes=%d private_bytes=%d", p.pid, mem.Working, mem.PeakWorking, mem.Private)
	}
	var accounting zeusLABAccounting
	query := zeusJobKernel.NewProc("QueryInformationJobObject")
	ok, _, jobErr := query.Call(uintptr(p.job.handle), 1, uintptr(unsafe.Pointer(&accounting)), unsafe.Sizeof(accounting), 0)
	if ok == 0 || accounting.Active != 1 || accounting.Total != 1 {
		evidenceErr = errors.Join(evidenceErr, fmt.Errorf("job accounting: result=%d active=%d total=%d error=%v", ok, accounting.Active, accounting.Total, jobErr))
	} else {
		p.t.Logf("job_before_close active=%d total=%d", accounting.Active, accounting.Total)
	}
	closeStart := time.Now()
	closeErr := p.zeusLaunchedRuntime.Close()
	state, waitErr := syscall.WaitForSingleObject(p.witness, 5000)
	handleErr := syscall.CloseHandle(p.witness)
	p.t.Logf("shutdown pid=%d wait_state=%d elapsed=%s job_closed=%t process_close_error=%v witness_close_error=%v", p.pid, state, time.Since(closeStart), p.job.handle == 0, closeErr, handleErr)
	if waitErr != nil || state != syscall.WAIT_OBJECT_0 {
		evidenceErr = errors.Join(evidenceErr, fmt.Errorf("process termination not proved: state=%d error=%v", state, waitErr))
	}
	if p.job.handle != 0 {
		evidenceErr = errors.Join(evidenceErr, errors.New("job handle not closed"))
	}
	if err := p.zeusLaunchedRuntime.Close(); err != nil {
		evidenceErr = errors.Join(evidenceErr, fmt.Errorf("idempotent Close: %w", err))
	}
	return errors.Join(evidenceErr, closeErr, handleErr)
}

func TestZeusRealRuntimeLAB(t *testing.T) {
	dir := os.Getenv("ZEUS_REAL_RUNTIME_DIR")
	if dir == "" {
		t.Skip("real runtime runs only in the separate LAB Windows CI step")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("LAB candidate directory must be absolute")
	}
	data, err := os.ReadFile("zeuscore/lab-runtime-manifest.json")
	if err != nil {
		t.Fatal(err)
	}
	var candidate struct {
		Balanced struct {
			Model, SHA256, License string
		}
	}
	if err := json.Unmarshal(data, &candidate); err != nil {
		t.Fatal(err)
	}
	const model = "Qwen2.5-0.5B-Instruct-Q4_K_M"
	if candidate.Balanced.Model != model || candidate.Balanced.SHA256 != zeusBalancedModelSHA256 || candidate.Balanced.License != "Apache-2.0" {
		t.Fatal("unexpected balanced candidate")
	}
	manifest := zeuscore.RuntimeManifest{
		Engine: zeuscore.RuntimeComponent{
			Path: filepath.Join(dir, "bin", "llama-server.exe"),
			SHA256: "da6030048199e330adbf4201945d604986543ea35ecc3736f8be2d5fafd2455d",
			License: "MIT",
		},
		Models: map[string]zeuscore.RuntimeComponent{
			model: {Path: filepath.Join(dir, "model.gguf"), SHA256: candidate.Balanced.SHA256, License: candidate.Balanced.License},
		},
	}
	// Only the candidate directory and Windows system directories may supply DLLs in this LAB run.
	systemRoot := os.Getenv("SystemRoot")
	if !filepath.IsAbs(systemRoot) {
		t.Fatal("missing Windows SystemRoot")
	}
	t.Setenv("PATH", filepath.Join(systemRoot, "System32")+";"+systemRoot)
	resources := zeuscore.Resources{Known: true, Total: 8 * zeuscore.GiB, Available: 4 * zeuscore.GiB}
	if zeuscore.Select(resources).Model != model {
		t.Fatal("balanced profile did not select Qwen 0.5B")
	}
	// Same production launch function; wrapper only captures OS evidence.
	launch := zeusRuntimeLauncher(manifest)
	var observed *zeusLABObservedProcess
	supervisor := zeuscore.NewRuntimeSupervisor(manifest, func(ctx context.Context, selection zeuscore.RuntimeSelection, token string) (zeuscore.RuntimeProcess, error) {
		p, err := launch(ctx, selection, token)
		if err != nil {
			return p, fmt.Errorf("real launcher: %w", err)
		}
		real, ok := p.(*zeusLaunchedRuntime)
		if !ok || real == nil {
			if p != nil {
				_ = p.Close()
			}
			return nil, errors.New("launcher did not return the real Windows process")
		}
		id, _, pidErr := zeusGetPID.Call(uintptr(real.process))
		if id == 0 {
			return nil, errors.Join(fmt.Errorf("GetProcessId: %v", pidErr), real.Close())
		}
		// SYNCHRONIZE | PROCESS_QUERY_INFORMATION | PROCESS_VM_READ
		witness, err := syscall.OpenProcess(0x00100410, false, uint32(id))
		if err != nil {
			return nil, errors.Join(fmt.Errorf("OpenProcess witness: %w", err), real.Close())
		}
		observed = &zeusLABObservedProcess{zeusLaunchedRuntime: real, t: t, witness: witness, pid: uint32(id)}
		t.Logf("real llama-server.exe started pid=%d port=%d", id, real.endpoint.Port)
		return observed, nil
	})
	supervisor.Update(resources)
	defer supervisor.Stop()

	const prompt = "Responda em português, em uma frase curta: qual é a capital do Brasil?"
	t.Logf("prompt=%q", prompt)
	start := time.Now()
	answer, inferErr := supervisor.Infer(context.Background(), model, prompt)
	t.Logf("total_infer_including_preflight_launch_shutdown=%s", time.Since(start))
	t.Logf("model_response=%q", answer)
	supervisor.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := supervisor.Wait(ctx); err != nil {
		t.Error(err)
	}
	if observed == nil || !observed.closed {
		t.Error("real process launch/close was not observed")
	} else {
		address := fmt.Sprintf("127.0.0.1:%d", observed.endpoint.Port)
		listener, err := net.Listen("tcp4", address)
		if err != nil {
			t.Errorf("port not released: %v", err)
		} else if err := listener.Close(); err != nil {
			t.Error(err)
		} else {
			t.Logf("port_rebind=PASS port=%d", observed.endpoint.Port)
		}
	}
	if inferErr != nil {
		t.Fatal(inferErr)
	}
	if strings.TrimSpace(answer) == "" {
		t.Fatal("empty real model response")
	}
}
