//go:build windows && amd64

package main

import (
 "context"
 "encoding/binary"
 "errors"
 "syscall"
 "unsafe"
)

var zeusIPHelper=syscall.NewLazyDLL("iphlpapi.dll")
var zeusTCPTable=zeusIPHelper.NewProc("GetExtendedTcpTable")
var zeusGetPID=zeusJobKernel.NewProc("GetProcessId")
var errZeusEndpointOwner=errors.New("runtime endpoint ownership not established")

// TCP_TABLE_OWNER_PID_LISTENER, AF_INET. No remote connection is made.
func zeusListenerOwner(ctx context.Context,port uint16,pid uint32)error{
 if err:=ctx.Err();err!=nil{return err}
 if port==0||pid==0{return errZeusEndpointOwner}
 var size uint32
 code,_,_:=zeusTCPTable.Call(0,uintptr(unsafe.Pointer(&size)),0,2,3,0)
 if code!=122||size<4||size>16<<20{return errZeusEndpointOwner}
 data:=make([]byte,size)
 code,_,_ = zeusTCPTable.Call(uintptr(unsafe.Pointer(&data[0])),uintptr(unsafe.Pointer(&size)),0,2,3,0)
 if code!=0||size>uint32(len(data)){return errZeusEndpointOwner}
 if err:=ctx.Err();err!=nil{return err}
 return zeusCheckTCPRows(data[:size],port,pid)
}
func zeusCheckTCPRows(data []byte,port uint16,pid uint32)error{
 if len(data)<4||port==0||pid==0{return errZeusEndpointOwner}
 count:=binary.LittleEndian.Uint32(data)
 if uint64(count)*24+4>uint64(len(data)){return errZeusEndpointOwner}
 matches:=0
 for i:=uint32(0);i<count;i++{
 row:=data[4+int(i)*24:4+int(i+1)*24]
 if binary.BigEndian.Uint16(row[8:10])!=port{continue}
 // Reject wildcard and competing listeners, even if the expected PID exists.
 if binary.LittleEndian.Uint32(row[:4])!=2||row[4]!=127||row[5]!=0||row[6]!=0||row[7]!=1||binary.LittleEndian.Uint32(row[20:24])!=pid{return errZeusEndpointOwner}
 matches++
 }
 if matches!=1{return errZeusEndpointOwner}
 return nil
}
func zeusCheckProcessListener(ctx context.Context,process syscall.Handle,port uint16)error{
 if process==0{return errZeusEndpointOwner}
 state,err:=syscall.WaitForSingleObject(process,0)
 if err!=nil||state!=258{return errZeusEndpointOwner}
 pid,_,_:=zeusGetPID.Call(uintptr(process))
 if pid==0{return errZeusEndpointOwner}
 if err:=zeusListenerOwner(ctx,port,uint32(pid));err!=nil{return err}
 state,err=syscall.WaitForSingleObject(process,0)
 if err!=nil||state!=258{return errZeusEndpointOwner}
 return nil
}
