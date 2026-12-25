//go:build windows

package main

import (
 "context"
 "errors"
 "sync"
 "testing"
 "time"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

func zeusBridgeTestResources() zeuscore.Resources {
 return zeuscore.Resources{Known:true,Total:16<<30,Available:10<<30}
}
func zeusBridgeTestAwait(t *testing.T,b *zeusBridge,id string) zeuscore.AsyncResult {
 t.Helper()
 timer:=time.NewTimer(5*time.Second);defer timer.Stop()
 tick:=time.NewTicker(time.Millisecond);defer tick.Stop()
 for {
  if !b.Status().Async.Busy{return b.Poll(id)}
  select{case <-timer.C:t.Fatal("worker timeout");case <-tick.C:}
 }
}
func TestZeusNativeBindings(t *testing.T){
 b:=newZeusBridge(context.Background(),nil);defer b.Close()
 var names []string
 if err:=registerZeusCoreBindings(func(n string,f any)bool{names=append(names,n);return f!=nil},b);err!=nil{t.Fatal(err)}
 want:=[]string{"zeusCoreSubmit","zeusCorePoll","zeusCoreCancel","zeusCoreStatus"}
 if len(names)!=len(want){t.Fatal(names)}
 for i,n:=range want{if names[i]!=n{t.Fatal(names)}}
 if registerZeusCoreBindings(func(string,any)bool{return false},b)==nil{t.Fatal("binding failure ignored")}
}
func TestZeusNativeResourcePolicy(t *testing.T){
 b:=newZeusBridge(context.Background(),nil);defer b.Close()
 if s:=b.Status();s.Policy.Profile!="eco"||s.RuntimeAvailable{t.Fatalf("%+v",s)}
 b.UpdateResources(zeusBridgeTestResources())
 if s:=b.Status();s.Policy.Profile!="complete"||s.RuntimeAvailable{t.Fatalf("%+v",s)}
 if _,err:=b.Submit(zeuscore.Request{Kind:"conversation",Language:"pt",Question:"oi"});!errors.Is(err,zeuscore.ErrUnavailable){t.Fatal(err)}
}
func TestZeusNativeSecurityAdmission(t *testing.T){
 started,release:=make(chan struct{}),make(chan struct{})
 var once sync.Once
 unblock:=func(){once.Do(func(){close(release)})}
 infer:=func(ctx context.Context,_,_ string)(string,error){
  close(started)
  <-release
  return "late",nil
 }
 b:=newZeusBridge(context.Background(),infer);defer b.Close();defer unblock()
 b.UpdateResources(zeusBridgeTestResources())
 req:=zeuscore.Request{Kind:"conversation",Language:"pt",Question:"oi"}
 id,err:=b.Submit(req);if err!=nil{t.Fatal(err)}
 select{case <-started:case <-time.After(5*time.Second):t.Fatal("inference not started")}
 b.SetSecurityActive(true)
 if r:=b.Poll(id);r.State!=zeuscore.AsyncStateCancelled{t.Fatalf("%+v",r)}
 if _,err=b.Submit(req);!errors.Is(err,zeuscore.ErrUnavailable){t.Fatal(err)}
 if _,err=b.Submit(zeuscore.Request{Kind:"arithmetic",Language:"pt",Initial:"2"});!errors.Is(err,zeuscore.ErrBusy){t.Fatal(err)}
 unblock()
 if r:=zeusBridgeTestAwait(t,b,id);r.State!=zeuscore.AsyncStateCancelled||r.Text!=""{t.Fatalf("%+v",r)}
 if s:=b.Status();!s.SecurityActive||s.Policy.Profile!="eco"{t.Fatalf("%+v",s)}
}
func TestZeusNativeSupportArithmeticAdmission(t *testing.T){
 b:=newZeusBridgeWithOptions(context.Background(),nil,zeuscore.AsyncOptions{Dispatch:func(_ context.Context,r zeuscore.Request,_ *zeuscore.Controller,_ zeuscore.Infer)(zeuscore.Response,error){return zeuscore.Response{Text:r.Kind},nil}})
 defer b.Close()
 b.SetSecurityActive(true)
 for _,kind:=range []string{"support","arithmetic"}{
  id,err:=b.Submit(zeuscore.Request{Kind:kind,Language:"pt",Initial:"2"});if err!=nil{t.Fatal(err)}
  if r:=zeusBridgeTestAwait(t,b,id);r.State!=zeuscore.AsyncStateCompleted||r.Text!=kind{t.Fatalf("%+v",r)}
 }
}
func TestZeusNativeConcurrentLifecycle(t *testing.T){
 root,cancel:=context.WithCancel(context.Background());defer cancel()
 b:=newZeusBridgeWithOptions(root,nil,zeuscore.AsyncOptions{Dispatch:func(ctx context.Context,_ zeuscore.Request,_ *zeuscore.Controller,_ zeuscore.Infer)(zeuscore.Response,error){<-ctx.Done();return zeuscore.Response{},ctx.Err()}})
 defer b.Close()
 var wg sync.WaitGroup
 for i:=0;i<6;i++{wg.Add(1);go func(){defer wg.Done();for j:=0;j<30;j++{
  b.UpdateResources(zeusBridgeTestResources());b.SetSecurityActive(j%2==0)
  if id,e:=b.Submit(zeuscore.Request{Kind:"support",Language:"pt"});e==nil{b.Poll(id);b.Cancel(id)}
  b.Status()
 }}()}
 wg.Add(2);go func(){defer wg.Done();cancel();b.Close()}();go func(){defer wg.Done();b.Close()}()
 wg.Wait()
 if s:=b.Status();!s.Closed||s.Async.Busy{t.Fatalf("%+v",s)}
 if _,err:=b.Submit(zeuscore.Request{Kind:"support",Language:"pt"});!errors.Is(err,zeuscore.ErrAsyncClosed){t.Fatal(err)}
}
