//go:build windows && amd64

package main

import (
 "testing"
 "unsafe"
)

func TestZeusRuntimeJobABI(t *testing.T){
 var v zeusJobLimits
 if unsafe.Sizeof(v)!=144||unsafe.Offsetof(v.Flags)!=16||unsafe.Offsetof(v.IO)!=64||unsafe.Offsetof(v.ProcessMemory)!=112{t.Fatalf("unexpected job ABI: %d",unsafe.Sizeof(v))}
}
func TestZeusRuntimeJobLifecycle(t *testing.T){
 j,err:=newZeusRuntimeJob()
 if err!=nil{t.Fatal(err)}
 defer j.Close()
 if j.handle==0{t.Fatal("missing job")}
 if err:=j.AssignSuspended(0);err==nil{t.Fatal("invalid process accepted")}
 if err:=j.Close();err!=nil{t.Fatal(err)}
 if err:=j.Close();err!=nil{t.Fatal(err)}
 if err:=j.AssignSuspended(1);err==nil{t.Fatal("closed job accepted process")}
}
