//go:build windows && amd64

package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"runtime"
	"sync"
	"syscall"
	"time"

	"github.com/zeuvoryx/zeuvoryx/zeuscore"
)

// Immutable model identities. The Balanced path and digest are preserved.
// Complete is eligible only after its own protected-file verification.
const zeusBalancedModel = "Qwen2.5-0.5B-Instruct-Q4_K_M"
const zeusCompleteModel = "Qwen2.5-1.5B-Instruct-Q4_K_M"
const zeusBalancedModelSHA256 = "74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db"
const zeusCompleteModelSHA256 = "6a1a2eb6d15622bf3c96857206351ba97e1af16c30d7a74ee38970e434e9407e"

func zeusRuntimeModelAt(root, name string) (zeuscore.RuntimeComponent, bool) {
 switch name {
 case zeusBalancedModel:
  return zeuscore.RuntimeComponent{Path: filepath.Join(root,"model.gguf"),SHA256:zeusBalancedModelSHA256,License:"Apache-2.0"},true
 case zeusCompleteModel:
  return zeuscore.RuntimeComponent{Path: filepath.Join(root,"model-complete.gguf"),SHA256:zeusCompleteModelSHA256,License:"Apache-2.0"},true
 default:
  return zeuscore.RuntimeComponent{},false
 }
}

type zeusLaunchedRuntime struct {
	endpoint zeuscore.RuntimeEndpoint
	job      *zeusRuntimeJob
	mu       sync.Mutex
	process  syscall.Handle
	lease    *zeusRuntimeLease
	closed   bool
	closeErr error
}

func (p *zeusLaunchedRuntime) Endpoint() zeuscore.RuntimeEndpoint {
	return p.endpoint
}

// CheckIdentity waits for the listener, then proves ownership.
// The supervisor calls this before WaitRuntimeReady, so readiness
// of the socket is established here, identity right after.
func (p *zeusLaunchedRuntime) CheckIdentity(ctx context.Context, _ zeuscore.RuntimeSelection, endpoint zeuscore.RuntimeEndpoint) error {
	if endpoint != p.endpoint {
		return errZeusEndpointOwner
	}
	deadline := time.Now().Add(20 * time.Second)
	for {
		p.mu.Lock()
		if p.closed {
			p.mu.Unlock()
			return errZeusEndpointOwner
		}
		err := zeusCheckProcessListener(ctx, p.process, p.endpoint.Port)
		p.mu.Unlock()
		if err == nil {
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if time.Now().After(deadline) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (p *zeusLaunchedRuntime) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return p.closeErr
	}
	p.closed = true
	// Closing the job triggers kill-on-close for the whole tree.
	if err := p.job.Close(); err != nil {
		p.closeErr = err
	}
	event, err := syscall.WaitForSingleObject(p.process, 5000)
	if err != nil {
		p.closeErr = errors.Join(p.closeErr, err)
	} else if event != syscall.WAIT_OBJECT_0 {
		p.closeErr = errors.Join(p.closeErr, fmt.Errorf("runtime did not exit: event %d", event))
	}
	if err := syscall.CloseHandle(p.process); err != nil {
		p.closeErr = errors.Join(p.closeErr, err)
	}
	if p.lease!=nil{p.closeErr=errors.Join(p.closeErr,p.lease.Close());p.lease=nil}
	return p.closeErr
}

func zeusFreeLoopbackPort() (uint16, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return uint16(listener.Addr().(*net.TCPAddr).Port), nil
}

// DLLs from the verified b13689 inventory, including every
// CPU-specific ggml variant the loader may select.
// The runtime lease verifies and holds every approved file until shutdown.
var zeusRuntimeDLLs = []struct{ name, sha256 string }{
	{"llama-server-impl.dll", "f3894e6f720062c487e3f3fef5013d8c5bea6b95c1b5b3a76f9e58e70e6ca771"},
	{"llama-common.dll", "0a310a65602e404e04a2f09d2f83da598f5f63842e45b7e95fc1ee8379c56ee2"},
	{"llama.dll", "04e32f1a70eb5b9d393f3a416f29ab30c1c9daebd523973b9515d52c6f18e3e3"},
	{"mtmd.dll", "981fce91b56c5c6b1b48a2582dbbe53c84349de2a1ce3a77b3be01dbd2cd24e6"},
	{"ggml.dll", "8f2727705129402274d5b1ebfcddd2a92a1c9d9f0be1b244b1ec23e5ebdec6e1"},
	{"ggml-base.dll", "b1750f382a04fef421e1518afc5b50c49fc3ad320b4146ba850e2f74ff619369"},
	{"ggml-rpc.dll", "a53dd18f9c7379095f368328c45dc8aa01c2030f4e60ff88a2904be94b5ba19b"},
	{"libomp.dll", "1e4222f195d84e7355109d778e751dfe3c085e42c947f7fe3d7853181329dd40"},
	{"ggml-cpu-alderlake.dll", "9f436f6135e8652328c1b537628ef3a8f0c02ece4e0464ac2d058ac566160fbf"},
	{"ggml-cpu-cannonlake.dll", "871ddb98bf580ff4c32700440478100b65f15d1d9823f28f7336127b3160cc87"},
	{"ggml-cpu-cascadelake.dll", "bc39c70e60d89819c590fdf5f66a7df32e68f2ff14a5439b021ed292ee944e93"},
	{"ggml-cpu-cooperlake.dll", "fdf9fee6baf69c105b1f23151799f56ac76e3695f69c7c0dd52524f322c1c8e2"},
	{"ggml-cpu-haswell.dll", "e17f886e614f2582f7232ebde3f8e442b1107260855913dd59c2ce34f75571bc"},
	{"ggml-cpu-icelake.dll", "83745c67d6e142d63ca7ee345f5b0b55d3acb0b246bc08cbbdf108f5c447424f"},
	{"ggml-cpu-ivybridge.dll", "f9c3719809a5c7375fc04e57875a9e1122db2215aed4888e21af22c18d737476"},
	{"ggml-cpu-piledriver.dll", "7aa92bb5fdac66940d2947d342163f61531fbb048c31911f77c764dd777e2691"},
	{"ggml-cpu-sandybridge.dll", "b06ba1c4ffc7e35dc2fac025b5e0617e24d0433dd3d93f73476145a9e71b95bb"},
	{"ggml-cpu-sapphirerapids.dll", "f42fb6538cafde50b0143927c289202258ac4764b027ad9ddb98e22cf42e038a"},
	{"ggml-cpu-skylakex.dll", "ea8009944eb2a9d92aa7fd3d99b001957f687d592f19d9005c82d6eeac1bf425"},
	{"ggml-cpu-sse42.dll", "aa3582d282cf39fc3009250b58b625bd1d9be0f8448b2fb0bfe80eafe30b9ae8"},
	{"ggml-cpu-x64.dll", "fcf7a1300932d70cad801868372d7971526bc7f721b4485396bdaa4119d3ee04"},
	{"ggml-cpu-zen4.dll", "7c605175fc24e5b4fa847c4f79360b2e9402abbe5926c27e9d385e69ae22336f"},
}

func zeusLaunchRuntime(ctx context.Context, selection zeuscore.RuntimeSelection, token string, lease *zeusRuntimeLease) (zeuscore.RuntimeProcess, error) {
	if lease==nil{return nil,zeuscore.ErrRuntimePolicy}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	dir := filepath.Dir(selection.EnginePath)
	if filepath.Base(selection.EnginePath) != "llama-server.exe" {
		return nil, zeuscore.ErrRuntimePolicy
	}
	env,err:=zeusRuntimeEnvironment()
	if err!=nil{return nil,err}
	port, err := zeusFreeLoopbackPort()
	if err != nil {
		return nil, err
	}
	endpoint := zeuscore.RuntimeEndpoint{Port: port, Token: token}
	threads := runtime.NumCPU()
	if threads > 4 {
		threads = 4
	}
	if threads < 1 {
		threads = 1
	}
	commandLine, err := zeusRuntimeCommand(selection, endpoint, threads)
	if err != nil {
		return nil, err
	}
	job, err := newZeusRuntimeJob()
	if err != nil {
		return nil, err
	}
	process, err := startZeusSuspendedWithEnv(ctx, job, selection.EnginePath, commandLine, dir, env)
	if err != nil {
		job.Close()
		return nil, err
	}
	return &zeusLaunchedRuntime{endpoint: endpoint, job: job, process: process, lease:lease}, nil
}

// zeusRuntimeLauncher binds a pinned manifest and transfers its locked
// file/directory lease to the actual child process. No unverified file is
// executed or loaded from the candidate directory.
func zeusRuntimeLauncher(manifest zeuscore.RuntimeManifest) zeuscore.RuntimeLaunch {
 return zeusRuntimeLauncherAt(manifest,"")
}
func zeusRuntimeLauncherAt(manifest zeuscore.RuntimeManifest,protectedBase string)zeuscore.RuntimeLaunch{
 return func(ctx context.Context, selection zeuscore.RuntimeSelection, token string)(zeuscore.RuntimeProcess,error){
  lease,err:=zeusAcquireRuntimeLease(ctx,selection,manifest,protectedBase)
  if err!=nil{return nil,err}
  process,err:=zeusLaunchRuntime(ctx,selection,token,lease)
  if err!=nil{return nil,errors.Join(err,lease.Close())}
  return process,nil
 }
}
