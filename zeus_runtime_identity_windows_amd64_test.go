//go:build windows && amd64

package main

import (
 "context"
 "encoding/binary"
 "net"
 "os"
 "testing"
)

func TestZeusListenerOwnership(t *testing.T){
 l,err:=net.Listen("tcp4","127.0.0.1:0");if err!=nil{t.Fatal(err)}
 defer l.Close()
 port:=uint16(l.Addr().(*net.TCPAddr).Port)
 if err:=zeusListenerOwner(context.Background(),port,uint32(os.Getpid()));err!=nil{t.Fatal(err)}
 if err:=zeusListenerOwner(context.Background(),port,uint32(os.Getpid())+1);err==nil{t.Fatal("wrong PID accepted")}
}
func TestZeusTCPRowPolicy(t *testing.T){
 data:=make([]byte,28)
 binary.LittleEndian.PutUint32(data,1)
 binary.LittleEndian.PutUint32(data[4:],2)
 copy(data[8:],[]byte{127,0,0,1})
 binary.BigEndian.PutUint16(data[12:],12345)
 binary.LittleEndian.PutUint32(data[24:],99)
 if err:=zeusCheckTCPRows(data,12345,99);err!=nil{t.Fatal(err)}
 for _,bad:=range [][]byte{nil,data[:27],append([]byte{2,0,0,0},data[4:]...)}{
 if zeusCheckTCPRows(bad,12345,99)==nil{t.Fatal("malformed table accepted")}
 }
 data[8]=0
 if zeusCheckTCPRows(data,12345,99)==nil{t.Fatal("wildcard accepted")}
}
