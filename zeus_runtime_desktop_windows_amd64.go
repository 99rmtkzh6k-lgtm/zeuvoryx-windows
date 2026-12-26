//go:build windows && amd64

package main

import (
 "context"
 "errors"
 "fmt"
 "path/filepath"
 "syscall"
 "unsafe"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

// Resolve the OS-owned Program Files location, never a path supplied by
// JavaScript, environment variables, current directory or a mutable manifest.
func zeusProgramFiles()(string,error){
 system,err:=zeusSystemDirectory(zeusJobKernel.NewProc("GetSystemDirectoryW"));if err!=nil{return "",err}
 shell:=syscall.NewLazyDLL(filepath.Join(system,"shell32.dll"))
 get:=shell.NewProc("SHGetFolderPathW")
 var buf [260]uint16
 hr,_,_:=get.Call(0,0x26,0,0,uintptr(unsafe.Pointer(&buf[0])))
 if hr!=0{return "",zeuscore.ErrRuntimePolicy}
 path:=syscall.UTF16ToString(buf[:])
 if !zeusLocalPath(path){return "",zeuscore.ErrRuntimePolicy}
 return path,nil
}
func zeusRuntimeManifestAt(programFiles string)zeuscore.RuntimeManifest{
 root:=filepath.Join(programFiles,"ZEUVORYX","ZeusRuntime","b13689")
 balanced,_:=zeusRuntimeModelAt(root,zeusBalancedModel)
 complete,_:=zeusRuntimeModelAt(root,zeusCompleteModel)
 return zeuscore.RuntimeManifest{
  Engine:zeuscore.RuntimeComponent{Path:filepath.Join(root,"bin","llama-server.exe"),SHA256:zeusEngineSHA256,License:"MIT"},
  Models:map[string]zeuscore.RuntimeComponent{zeusBalancedModel:balanced,zeusCompleteModel:complete},
 }
}

// No runtime is downloaded or executed by startup. The background worker
// probes the protected installation once; each actual launch revalidates
// all bytes and permissions under a lease. Missing/invalid installation
// leaves ECO, factual answers and local memory available.
func newZeusDesktopBridge(ctx context.Context,store zeuscore.KnowledgeStore)(*zeusBridge,func()error){
 base,err:=zeusProgramFiles()
 if err!=nil{return newZeusBridgeWithMemory(ctx,nil,zeuscore.AsyncOptions{},store),func()error{return err}}
 m:=zeusRuntimeManifestAt(base)
 b:=newZeusBridgeWithRuntime(ctx,m,zeusRuntimeLauncherAt(m,base),zeuscore.AsyncOptions{},store)
 b.runtimePresent=false
 // Manifest membership does not prove installed availability.
 for model:=range b.runtimeModels{b.runtimeModels[model]=false}
 return b,func()error{
  verified:=make(map[string]bool,len(m.Models))
  var failures error
  for _,model:=range []string{zeusBalancedModel,zeusCompleteModel}{
   if err:=ctx.Err();err!=nil{return err}
   s:=zeuscore.RuntimeSelection{Model:model,EnginePath:m.Engine.Path,ModelPath:m.Models[model].Path}
   lease,err:=zeusAcquireRuntimeLease(ctx,s,m,base)
   if err==nil{err=lease.Close()}
   if err!=nil{failures=errors.Join(failures,fmt.Errorf("%s: %w",model,err));continue}
   verified[model]=true
  }
  b.mu.Lock();defer b.mu.Unlock()
  if b.closed||ctx.Err()!=nil{return zeuscore.ErrAsyncClosed}
  b.runtimeModels=verified
  b.runtimePresent=len(verified)>0
  b.applyResources()
  // A missing/invalid optional model never disables a separately verified one.
  if b.runtimePresent{return nil}
  return failures
 }
}
