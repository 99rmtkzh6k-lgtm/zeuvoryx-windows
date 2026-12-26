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
	Faults, Total, Active, TotalTerminatedProcesses uint32
}

type zeusLABObservedProcess struct {
	*zeusLaunchedRuntime
	t       *testing.T
	witness syscall.Handle // independent process handle; does not keep the job alive
	pid     uint32
	closed  bool
	evidenceErr error
}

// JobObjectBasicProcessIdList contains the IDs of current job members.
// The process snapshot is used for names and parent IDs, not to infer membership.
type zeusLABJobPIDList struct {
	Assigned, Listed uint32
	PIDs             [4096]uintptr
}

type zeusLABProcessEntry struct {
	Size, Usage, PID uint32
	HeapID           uintptr
	ModuleID, Threads, ParentProcessID uint32
	Priority         int32
	Flags            uint32
	ExeFile          [260]uint16
}

type zeusLABProcessWitness struct {
	pid uint32
	handle syscall.Handle
}

func (p *zeusLABObservedProcess) captureJobTree() ([]zeusLABProcessWitness, error) {
	var members zeusLABJobPIDList
	query := zeusJobKernel.NewProc("QueryInformationJobObject")
	ok, _, err := query.Call(uintptr(p.job.handle), 3, uintptr(unsafe.Pointer(&members)), unsafe.Sizeof(members), 0)
	if ok == 0 || members.Listed == 0 || members.Listed != members.Assigned || members.Listed > uint32(len(members.PIDs)) {
		return nil, fmt.Errorf("job PID list: result=%d assigned=%d listed=%d error=%v", ok, members.Assigned, members.Listed, err)
	}
	ids := make(map[uint32]bool, int(members.Listed))
	for _, value := range members.PIDs[:members.Listed] {
		if value == 0 || value > uintptr(^uint32(0)) || ids[uint32(value)] {
			return nil, fmt.Errorf("invalid job PID: %d", value)
		}
		ids[uint32(value)] = true
	}
	if !ids[p.pid] {
		return nil, errors.New("principal process missing from job PID list")
	}
	snapshot, _, err := zeusJobKernel.NewProc("CreateToolhelp32Snapshot").Call(2, 0)
	if snapshot == ^uintptr(0) || snapshot == 0 {
		return nil, fmt.Errorf("CreateToolhelp32Snapshot: %v", err)
	}
	defer syscall.CloseHandle(syscall.Handle(snapshot))
	first := zeusJobKernel.NewProc("Process32FirstW")
	next := zeusJobKernel.NewProc("Process32NextW")
	inJob := zeusJobKernel.NewProc("IsProcessInJob")
	var entry zeusLABProcessEntry
	entry.Size = uint32(unsafe.Sizeof(entry))
	var witnesses []zeusLABProcessWitness
	var evidenceErr error
	ok, _, err = first.Call(snapshot, uintptr(unsafe.Pointer(&entry)))
	for ok != 0 {
		if ids[entry.PID] {
			delete(ids, entry.PID)
			p.t.Logf("job_process pid=%d name=%q ParentProcessId=%d", entry.PID, syscall.UTF16ToString(entry.ExeFile[:]), entry.ParentProcessID)
			// The main process already has an independent witness. Hold a
			// process handle (never a job handle) for every other member.
			if entry.PID != p.pid {
				h, openErr := syscall.OpenProcess(0x00101000, false, entry.PID)
				if openErr != nil {
					evidenceErr = errors.Join(evidenceErr, fmt.Errorf("OpenProcess job member %d: %w", entry.PID, openErr))
				} else {
					var belongs int32
					check, _, checkErr := inJob.Call(uintptr(h), uintptr(p.job.handle), uintptr(unsafe.Pointer(&belongs)))
					if check == 0 || belongs == 0 {
						evidenceErr = errors.Join(evidenceErr, fmt.Errorf("job membership check pid=%d result=%d belongs=%d error=%v", entry.PID, check, belongs, checkErr), syscall.CloseHandle(h))
					} else {
						witnesses = append(witnesses, zeusLABProcessWitness{pid: entry.PID, handle: h})
					}
				}
			}
		}
		if len(ids) == 0 {
			break
		}
		ok, _, err = next.Call(snapshot, uintptr(unsafe.Pointer(&entry)))
	}
	if len(ids) != 0 {
		evidenceErr = errors.Join(evidenceErr, fmt.Errorf("job members missing from process snapshot: %v; snapshot result=%v", ids, err))
	}
	return witnesses, evidenceErr
}

func (p *zeusLABObservedProcess) Close() error {
	p.t.Helper()
	if p.closed {
		p.evidenceErr = errors.Join(p.evidenceErr, errors.New("supervisor called Close twice"))
		return p.zeusLaunchedRuntime.Close()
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
	p.t.Logf("job_before_close Active=%d Total=%d TotalTerminatedProcesses=%d", accounting.Active, accounting.Total, accounting.TotalTerminatedProcesses)
	if ok == 0 || accounting.Total < 1 {
		evidenceErr = errors.Join(evidenceErr, fmt.Errorf("job accounting: result=%d active=%d total=%d terminated=%d error=%v", ok, accounting.Active, accounting.Total, accounting.TotalTerminatedProcesses, jobErr))
	}
	witnesses, treeErr := p.captureJobTree()
	evidenceErr = errors.Join(evidenceErr, treeErr)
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
	for _, witness := range witnesses {
		memberState, memberErr := syscall.WaitForSingleObject(witness.handle, 5000)
		memberCloseErr := syscall.CloseHandle(witness.handle)
		p.t.Logf("job_member_shutdown pid=%d wait_state=%d wait_error=%v witness_close_error=%v", witness.pid, memberState, memberErr, memberCloseErr)
		if memberErr != nil || memberState != syscall.WAIT_OBJECT_0 {
			evidenceErr = errors.Join(evidenceErr, fmt.Errorf("job member termination not proved: pid=%d state=%d error=%v", witness.pid, memberState, memberErr))
		}
		evidenceErr = errors.Join(evidenceErr, memberCloseErr)
	}
	if err := p.zeusLaunchedRuntime.Close(); err != nil {
		evidenceErr = errors.Join(evidenceErr, fmt.Errorf("idempotent Close: %w", err))
	}
	p.evidenceErr = errors.Join(p.evidenceErr, evidenceErr, handleErr)
	return closeErr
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
		if observed.evidenceErr != nil {
			t.Errorf("runtime evidence: %v", observed.evidenceErr)
		}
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
