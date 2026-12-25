package zeuscore

import (
 "context"
 "errors"
 "sync"
 "testing"
 "time"
)

func TestAsyncLifecycleExpiry(t *testing.T) {
 m:=NewAsyncManager(context.Background(),nil,nil,AsyncOptions{ResultTTL:time.Minute,Dispatch:func(context.Context,Request,*Controller,Infer)(Response,error){return Response{Text:"ok"},nil}})
 defer m.Close()
 id,err:=m.Submit(asyncTestRequest());if err!=nil{t.Fatal(err)}
 if r:=asyncAwait(t,m,id);r.State!=AsyncStateCompleted{t.Fatalf("%+v",r)}
 m.mu.Lock()
 m.entries[id].finished=time.Now().Add(-2*time.Minute)
 m.mu.Unlock()
 if r:=m.Poll(id);r.State!=AsyncStateInvalid{t.Fatalf("%+v",r)}
 if m.Status().HistoryCount!=0{t.Fatal("expired history retained")}
}

func TestAsyncLifecycleInputIsolation(t *testing.T) {
 release:=make(chan struct{})
 var once sync.Once
 unblock:=func(){once.Do(func(){close(release)})}
 m:=NewAsyncManager(context.Background(),nil,nil,AsyncOptions{Dispatch:func(ctx context.Context,r Request,_ *Controller,_ Infer)(Response,error){
 select{case <-release:return Response{Text:r.Steps[0].Operand},nil;case <-ctx.Done():return Response{},ctx.Err()}
 }})
 defer m.Close()
 defer unblock()
 r:=Request{Kind:"arithmetic",Language:"pt",Initial:"1",Steps:[]ArithmeticStep{{Operation:"add",Operand:"42"}}}
 id,err:=m.Submit(r);if err!=nil{t.Fatal(err)}
 r.Steps[0].Operand="999"
 unblock()
 if got:=asyncAwait(t,m,id);got.State!=AsyncStateCompleted||got.Text!="42"{t.Fatalf("%+v",got)}
}

func TestAsyncLifecycleRootCancellation(t *testing.T) {
 root,cancel:=context.WithCancel(context.Background())
 defer cancel()
 started:=make(chan struct{})
 m:=NewAsyncManager(root,nil,nil,AsyncOptions{Dispatch:func(ctx context.Context,_ Request,_ *Controller,_ Infer)(Response,error){
 close(started);<-ctx.Done();return Response{Text:"late"},nil
 }})
 defer m.Close()
 id,err:=m.Submit(asyncTestRequest());if err!=nil{t.Fatal(err)}
 select{case <-started:case <-time.After(5*time.Second):t.Fatal("worker did not start")}
 cancel()
 if got:=asyncAwait(t,m,id);got.State!=AsyncStateCancelled||got.Text!=""{t.Fatalf("%+v",got)}
 if _,err=m.Submit(asyncTestRequest());!errors.Is(err,ErrAsyncClosed){t.Fatalf("expected closed: %v",err)}
}
