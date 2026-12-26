//go:build windows

package main

import (
 "context"
 "errors"
 "testing"
 "time"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

type zeusBlockingMemory struct { entered, exited chan struct{} }
func(m *zeusBlockingMemory) Lookup(ctx context.Context,q,l string)(zeuscore.Knowledge,bool,error){
 close(m.entered)
 defer close(m.exited)
 <-ctx.Done()
 return zeuscore.Knowledge{},false,ctx.Err()
}
func(m *zeusBlockingMemory) Save(context.Context,zeuscore.Knowledge)error{return errors.New("unexpected write")}

func TestZeusMemorySecurityCancelsActiveLookup(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
 defer cancel()
 m:=&zeusBlockingMemory{entered:make(chan struct{}),exited:make(chan struct{})}
 b:=newZeusBridgeWithMemory(ctx,nil,zeuscore.AsyncOptions{},m)
 defer b.Close()
 b.UpdateResources(zeuscore.Resources{Known:true,Total:8<<30,Available:4<<30})
 req:=zeuscore.Request{Kind:"knowledge",Language:"pt",Question:"test"}
 id,err:=b.Submit(req)
 if err!=nil{t.Fatal(err)}
 select{case <-m.entered:case <-ctx.Done():t.Fatal(ctx.Err())}
 b.SetSecurityActive(true)
 select{case <-m.exited:case <-ctx.Done():t.Fatal("lookup did not cancel")}
 if r:=b.Poll(id);r.State!=zeuscore.AsyncStateCancelled{t.Fatalf("unexpected result: %+v",r)}
 if _,err=b.Submit(req);!errors.Is(err,zeuscore.ErrKnowledgeUnavailable){t.Fatalf("security bypass: %v",err)}
}
func TestZeusMemoryStoragePressurePolicy(t *testing.T){
 for _,tc:=range []struct{name string;s zeuscore.StorageState;allow bool}{
 {"unknown",zeuscore.StorageState{},false},
 {"low",zeuscore.StorageState{Known:true,FreeBytes:255*zeuscore.MiB},false},
 {"normal",zeuscore.StorageState{Known:true,FreeBytes:1024*zeuscore.MiB},true},
 {"overflow",zeuscore.StorageState{Known:true,FreeBytes:1024*zeuscore.MiB,KnowledgeBytes:^uint64(0)},false},
 }{
 t.Run(tc.name,func(t *testing.T){if got:=zeuscore.KnowledgeStoragePolicy(tc.s);got.AllowGrowth!=tc.allow{t.Fatalf("unexpected policy: %+v",got)}})
 }
}
