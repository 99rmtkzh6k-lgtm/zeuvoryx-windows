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
 if err:=ctx.Err();err!=nil{return 0,err}
 if job==nil||!filepath.IsAbs(exe)||!filepath.IsAbs(dir){return 0,syscall.EINVAL}
 app,err:=syscall.UTF16PtrFromString(exe);if err!=nil{return 0,err}
 cmd,err:=syscall.UTF16PtrFromString(commandLine);if err!=nil{return 0,err}
 cwd,err:=syscall.UTF16PtrFromString(dir);if err!=nil{return 0,err}
 var si syscall.StartupInfo
 si.Cb=uint32(unsafe.Sizeof(si))
 var pi syscall.ProcessInformation
 if err:=syscall.CreateProcess(app,cmd,nil,nil,false,0x00000004|0x08000000,nil,cwd,&si,&pi);err!=nil{return 0,err}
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
