//go:build windows && amd64

package main

import (
 "context"
 "path/filepath"
 "syscall"
 "unsafe"
)

var zeusResumeThread=zeusJobKernel.NewProc("ResumeThread")

// startZeusSuspended is an internal launcher primitive. Its caller must
// establish protected executable and dependency paths before calling it.
func startZeusSuspended(ctx context.Context,job *zeusRuntimeJob,exe,commandLine,dir string)(syscall.Handle,error){
 return startZeusSuspendedWithEnv(ctx,job,exe,commandLine,dir,nil)
}

// Production runtime receives an explicit Unicode environment instead of
// inheriting user PATH, LLAMA_*, GGML_* or arbitrary loader settings.
func startZeusSuspendedWithEnv(ctx context.Context,job *zeusRuntimeJob,exe,commandLine,dir string,env []uint16)(syscall.Handle,error){
 if err:=ctx.Err();err!=nil{return 0,err}
 if job==nil||!filepath.IsAbs(exe)||!filepath.IsAbs(dir){return 0,syscall.EINVAL}
 app,err:=syscall.UTF16PtrFromString(exe);if err!=nil{return 0,err}
 cmd,err:=syscall.UTF16PtrFromString(commandLine);if err!=nil{return 0,err}
 cwd,err:=syscall.UTF16PtrFromString(dir);if err!=nil{return 0,err}
 var si syscall.StartupInfo
 si.Cb=uint32(unsafe.Sizeof(si))
 var pi syscall.ProcessInformation
 var envPtr *uint16
 flags:=uint32(0x00000004|0x08000000)
 if len(env)>0{envPtr=&env[0];flags|=0x400}
 if err:=syscall.CreateProcess(app,cmd,nil,nil,false,flags,envPtr,cwd,&si,&pi);err!=nil{return 0,err}
 defer syscall.CloseHandle(pi.Thread)
 success:=false
 defer func(){if !success{_ = syscall.TerminateProcess(pi.Process,1);_ = syscall.CloseHandle(pi.Process)}}()
 if err:=job.AssignSuspended(pi.Process);err!=nil{return 0,err}
 if err:=ctx.Err();err!=nil{return 0,err}
 n,_,e:=zeusResumeThread.Call(uintptr(pi.Thread))
 if uint32(n)!=1{if uint32(n)==0xffffffff{return 0,e};return 0,syscall.EINVAL}
 success=true
 return pi.Process,nil
}

func zeusSystemDirectory(proc *syscall.LazyProc)(string,error){
 var buf [32768]uint16
 n,_,err:=proc.Call(uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)))
 if n==0||n>=uintptr(len(buf)){return "",err}
 path:=syscall.UTF16ToString(buf[:n])
 if !zeusLocalPath(path){return "",syscall.EINVAL}
 return path,nil
}
func zeusRuntimeEnvironment()([]uint16,error){
 system,err:=zeusSystemDirectory(zeusJobKernel.NewProc("GetSystemDirectoryW"));if err!=nil{return nil,err}
 windows,err:=zeusSystemDirectory(zeusJobKernel.NewProc("GetSystemWindowsDirectoryW"));if err!=nil{return nil,err}
 values:=[]string{"PATH="+system+";"+windows,"SystemDrive="+filepath.VolumeName(windows),"SystemRoot="+windows,"WINDIR="+windows}
 var env []uint16
 for _,v:=range values{encoded,e:=syscall.UTF16FromString(v);if e!=nil{return nil,e};env=append(env,encoded...)}
 return append(env,0),nil
}
