//go:build windows && amd64

package main

import (
 "sync"
 "syscall"
 "unsafe"
)

var zeusJobKernel = syscall.NewLazyDLL("kernel32.dll")
var zeusCreateJob = zeusJobKernel.NewProc("CreateJobObjectW")
var zeusSetJob = zeusJobKernel.NewProc("SetInformationJobObject")
var zeusAssignJob = zeusJobKernel.NewProc("AssignProcessToJobObject")

// Windows amd64 JOBOBJECT_EXTENDED_LIMIT_INFORMATION ABI.
type zeusJobLimits struct {
 PerProcess, PerJob int64
 Flags uint32
 _ uint32
 MinWorking, MaxWorking uintptr
 ActiveProcesses uint32
 _ uint32
 Affinity uintptr
 Priority, Scheduling uint32
 IO [6]uint64
 ProcessMemory, JobMemory, PeakProcess, PeakJob uintptr
}
type zeusRuntimeJob struct {
 mu sync.Mutex
 handle syscall.Handle
}
func newZeusRuntimeJob()(*zeusRuntimeJob,error){
 h,_,e:=zeusCreateJob.Call(0,0)
 if h==0{return nil,e}
 j:=&zeusRuntimeJob{handle:syscall.Handle(h)}
 limits:=zeusJobLimits{Flags:0x2000}
 ok,_,e:=zeusSetJob.Call(h,9,uintptr(unsafe.Pointer(&limits)),unsafe.Sizeof(limits))
 if ok==0{_ = j.Close();return nil,e}
 return j,nil
}
// AssignSuspended requires a process created suspended by the trusted launcher.
// It does not itself create or resume a process.
func(j *zeusRuntimeJob) AssignSuspended(process syscall.Handle)error{
 j.mu.Lock();defer j.mu.Unlock()
 if j.handle==0||process==0{return syscall.EINVAL}
 ok,_,e:=zeusAssignJob.Call(uintptr(j.handle),uintptr(process))
 if ok==0{return e}
 return nil
}
func(j *zeusRuntimeJob) Close()error{
 j.mu.Lock();defer j.mu.Unlock()
 if j.handle==0{return nil}
 if err:=syscall.CloseHandle(j.handle);err!=nil{return err}
 j.handle=0
 return nil
}
