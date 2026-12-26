//go:build windows

package main

import (
 "context"
 "sync/atomic"
 "testing"
 "time"
)
func TestZeusSTTServiceLifecycle(t *testing.T){
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 var allowed atomic.Bool;allowed.Store(true)
 started:=make(chan struct{},2)
 finish:=make(chan struct{})
 service:=newZeusSTTService(ctx,func(run context.Context,language string)zeusSTTReply{
  started<-struct{}{}
  select{case <-run.Done():return zeusSTTReply{Status:"ready",Text:"late text"}
  case <-finish:return zeusSTTReply{Status:"ready",Text:"hello"}}
 },allowed.Load)
 defer service.close()
 if service.start(1,"en",false)||service.start(1,"invalid",true){t.Fatal("unconsented/invalid capture")}
 if !service.start(1,"en",true){t.Fatal("consented start rejected")}
 select{case <-started:case <-time.After(time.Second):t.Fatal("worker not started")}
 if service.poll(1).Status!="pending"||service.start(2,"en",true){t.Fatal("pending/single-flight broken")}
 if !service.cancelID(1){t.Fatal("cancel failed")}
 deadline:=time.Now().Add(time.Second)
 for{
  service.mu.Lock();done:=service.done==nil;service.mu.Unlock()
  if done{break};if time.Now().After(deadline){t.Fatal("worker not reaped")};time.Sleep(time.Millisecond)
 }
 if r:=service.poll(1);r.Status!="cancelled"||r.Text!=""{t.Fatal("late result leaked",r)}
 allowed.Store(false)
 if service.start(2,"pt",true){t.Fatal("security block bypass")}
 allowed.Store(true)
 if service.start(1,"pt",true)||!service.start(2,"pt",true){t.Fatal("ticket lifecycle broken")}
 close(finish)
 for{
  r:=service.poll(2)
  if r.Status=="ready"{if r.Text!="hello"{t.Fatal(r)};break}
  if r.Status!="pending"||time.Now().After(deadline.Add(time.Second)){t.Fatal("result not delivered",r)}
  time.Sleep(time.Millisecond)
 }
 if r:=service.poll(2);r.Text!=""{t.Fatal("transcript retained")}
 service.close()
 if service.start(3,"en",true){t.Fatal("closed service accepted")}
}

func TestZeusSTTSecurityGateCancels(t *testing.T){
 bridge:=newZeusBridge(context.Background(),nil);defer bridge.Close()
 gate:=newZeusSecurityGate(bridge)
 started:=make(chan struct{})
 stopped:=make(chan struct{})
 service:=newZeusSTTService(context.Background(),func(ctx context.Context,_ string)zeusSTTReply{
  close(started);<-ctx.Done();close(stopped);return zeusSTTReply{Status:"ready",Text:"must not escape"}
 },func()bool{return !bridge.Status().SecurityActive})
 defer service.close()
 gate.cancelSTT=service.cancelActive
 if !service.start(1,"pt",true){t.Fatal("start")}
 select{case <-started:case <-time.After(time.Second):t.Fatal("start timeout")}
 release,ok:=gate.Acquire();if !ok{t.Fatal("security admission")};defer release()
 select{case <-stopped:case <-time.After(time.Second):t.Fatal("security did not cancel STT")}
 if r:=service.poll(1);r.Status!="cancelled"||r.Text!=""{t.Fatal(r)}
 if service.start(2,"pt",true){t.Fatal("capture during security")}
}
