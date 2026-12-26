//go:build windows && amd64

package main

import (
 "context"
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
 return zeuscore.RuntimeManifest{
  Engine:zeuscore.RuntimeComponent{Path:filepath.Join(root,"bin","llama-server.exe"),SHA256:zeusEngineSHA256,License:"MIT"},
  Models:map[string]zeuscore.RuntimeComponent{"Qwen2.5-0.5B-Instruct-Q4_K_M":{
   Path:filepath.Join(root,"model.gguf"),SHA256:zeusBalancedModelSHA256,License:"Apache-2.0",
  }},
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
 return b,func()error{
  const model="Qwen2.5-0.5B-Instruct-Q4_K_M"
  s:=zeuscore.RuntimeSelection{Model:model,EnginePath:m.Engine.Path,ModelPath:m.Models[model].Path}
  lease,err:=zeusAcquireRuntimeLease(ctx,s,m,base)
  if err!=nil{return err}
  if err=lease.Close();err!=nil{return err}
  b.mu.Lock();defer b.mu.Unlock()
  if !b.closed&&ctx.Err()==nil{b.runtimePresent=true;return nil}
  return zeuscore.ErrAsyncClosed
 }
}
