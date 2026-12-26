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

func TestZeusRealRuntimeBridgeLAB(t *testing.T) {
 zeusRealRuntimeBridgeLAB(t,false)
}

func TestZeusRealCompleteRuntimeBridgeLAB(t *testing.T) {
 if os.Getenv("ZEUS_LAB_COMPLETE_STATE")!="present"{t.Skip("isolated Complete runtime proof only")}
 zeusRealRuntimeBridgeLAB(t,true)
}

func zeusRealRuntimeBridgeLAB(t *testing.T,complete bool) {
 t.Helper()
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
	if candidate.Balanced.Model != zeusBalancedModel || candidate.Balanced.SHA256 != zeusBalancedModelSHA256 || candidate.Balanced.License != "Apache-2.0" {
		t.Fatal("unexpected balanced candidate")
	}
	model:=zeusBalancedModel
 if complete{model=zeusCompleteModel}
 component,ok:=zeusRuntimeModelAt(dir,model)
 if !ok{t.Fatal("unknown LAB model")}
 manifest := zeuscore.RuntimeManifest{
		Engine: zeuscore.RuntimeComponent{
			Path: filepath.Join(dir, "bin", "llama-server.exe"),
			SHA256: "da6030048199e330adbf4201945d604986543ea35ecc3736f8be2d5fafd2455d",
			License: "MIT",
		},
		Models: map[string]zeuscore.RuntimeComponent{
			model: component,
		},
	}
	// Deliberately poison the parent environment; the launcher must ignore it.
	base,err:=zeusProgramFiles()
	if err!=nil{t.Fatal(err)}
	installed:=zeusRuntimeManifestAt(base)
	if installed.Engine.Path!=manifest.Engine.Path||installed.Models[model].Path!=manifest.Models[model].Path{
		t.Fatal("LAB must exercise the fixed Program Files layout")
	}
	t.Setenv("PATH","untrusted-parent-path")
	t.Setenv("LLAMA_TEST_INHERITED","not-allowed")
	t.Setenv("GGML_TEST_INHERITED","not-allowed")
	resources := zeuscore.Resources{Known: true, Total: 8 * zeuscore.GiB, Available: 4 * zeuscore.GiB}
	otherResources:=zeuscore.Resources{Known:true,Total:16*zeuscore.GiB,Available:10*zeuscore.GiB}
 if complete{resources,otherResources=otherResources,resources}
 if zeuscore.Select(resources).Model != model {t.Fatal("unexpected test profile selection")}
	// Same production launch function; wrapper only captures OS evidence.
	// Exercise the actual desktop factory's fail-closed provisioning check.
	product,probe:=newZeusDesktopBridge(context.Background(),nil)
	defer product.Close()
	product.UpdateResources(resources)
	if product.Status().RuntimeAvailable{t.Fatal("runtime advertised before provisioning proof")}
	if err:=probe();err!=nil{t.Fatalf("desktop provisioning: %v",err)}
	if !product.Status().RuntimeAvailable{t.Fatal("protected installation rejected by desktop factory")}
	t.Log("desktop_provisioning=PASS")
	launch := zeusRuntimeLauncherAt(manifest,base)
	var observed *zeusLABObservedProcess
	bridge := newZeusBridgeWithRuntime(context.Background(), manifest, func(ctx context.Context, selection zeuscore.RuntimeSelection, token string) (zeuscore.RuntimeProcess, error) {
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
		if real.lease==nil||len(real.lease.files)!=len(zeusRuntimeDLLs)+2{
			return nil,errors.Join(errors.New("runtime missing locked file inventory"),real.Close())
		}
		t.Logf("runtime_locked_files=%d",len(real.lease.files))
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
		t.Logf("real llama-server.exe started model=%s pid=%d port=%d", selection.Model,id, real.endpoint.Port)
		return observed, nil
	}, zeuscore.AsyncOptions{}, nil)
	defer bridge.Close()
	bindings := map[string]any{}
	if err := registerZeusCoreBindings(func(name string, fn any) bool {
		bindings[name] = fn
		return true
	}, bridge); err != nil {
		t.Fatal(err)
	}
	submit := bindings["zeusCoreSubmit"].(func(zeuscore.Request)(string,error))
	poll := bindings["zeusCorePoll"].(func(string)zeuscore.AsyncResult)
	status := bindings["zeusCoreStatus"].(func()zeusBridgeStatus)
	const prompt = "Escreva uma saudação curta e amigável em português."
	request := zeuscore.Request{Kind:"conversation", Language:"pt", Question:prompt}
	// No borrowing or silent downgrade to a different model.
 bridge.UpdateResources(otherResources)
 if status().RuntimeAvailable {t.Fatal("unprovisioned profile advertised")}
 if _,err:=submit(request); !errors.Is(err,zeuscore.ErrUnavailable){t.Fatalf("other profile admission: %v",err)}
	bridge.UpdateResources(resources)
	gate:=newZeusSecurityGate(bridge)
	release,ok:=gate.Acquire()
	if !ok {t.Fatal("security admission failed")}
	if status().RuntimeAvailable {t.Fatal("runtime advertised during scan")}
	if _,err:=submit(request); !errors.Is(err,zeuscore.ErrUnavailable){t.Fatalf("security admission: %v",err)}
	release()
	if !status().RuntimeAvailable {t.Fatal("selected runtime not eligible")}
	if observed!=nil {t.Fatal("runtime launched before conversation admission")}
	t.Logf("bridge_security_and_profile_admission=PASS prompt=%q",prompt)
	start := time.Now()
	id,err:=submit(request)
	if err!=nil{t.Fatal(err)}
	deadline:=time.NewTimer(40*time.Second)
	defer deadline.Stop()
	ticker:=time.NewTicker(20*time.Millisecond)
	defer ticker.Stop()
	for status().Async.Busy {
		select{case <-deadline.C:t.Fatal("native bridge inference did not finish");case <-ticker.C:}
	}
	result:=poll(id)
	bridge.Close()
	t.Logf("total_bridge_infer_including_preflight_launch_shutdown=%s", time.Since(start))
	t.Logf("model_response=%q source=%q state=%q", result.Text,result.Source,result.State)
	if result.State!=zeuscore.AsyncStateCompleted||result.Source!="unverified-local-generation"{
		t.Errorf("native bridge result: %+v",result)
	}
	if !status().Closed||status().RuntimeAvailable||status().Async.Busy{t.Error("bridge shutdown incomplete")}
	if observed == nil || !observed.closed {
		t.Error("real process launch/close was not observed")
	} else {
		if observed.lease!=nil{t.Error("runtime lease not released after shutdown")}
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
	if strings.TrimSpace(result.Text) == "" {
		t.Fatal("empty real model response")
	}
}
