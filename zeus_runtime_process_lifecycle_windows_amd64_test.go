//go:build windows && amd64

package main

import (
 "context"
 "os"
 "path/filepath"
 "syscall"
 "testing"
 "time"
)

func TestZeusJobChildFixture(t *testing.T){
 if os.Getenv("ZEUS_JOB_CHILD_FIXTURE")!="1"{return}
 for { time.Sleep(time.Second) }
}

func TestZeusJobTerminatesChild(t *testing.T){
 exe,err:=os.Executable();if err!=nil{t.Fatal(err)}
 t.Setenv("ZEUS_JOB_CHILD_FIXTURE","1")
 job,err:=newZeusRuntimeJob();if err!=nil{t.Fatal(err)}
 defer job.Close()
 p,err:=startZeusSuspended(context.Background(),job,exe,syscall.EscapeArg(exe)+" -test.run=^TestZeusJobChildFixture$",filepath.Dir(exe))
 if err!=nil{t.Fatal(err)}
 defer syscall.CloseHandle(p)
 defer syscall.TerminateProcess(p,1)
 if state,err:=syscall.WaitForSingleObject(p,200);err!=nil||state!=258{t.Fatalf("child not alive before job close: %d %v",state,err)}
 if err:=job.Close();err!=nil{t.Fatal(err)}
 state,err:=syscall.WaitForSingleObject(p,5000)
 if err!=nil||state!=0{t.Fatalf("child did not terminate: %d %v",state,err)}
}
