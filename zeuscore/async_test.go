package zeuscore

import (
 "context"
 "errors"
 "strings"
 "sync"
 "testing"
 "time"
)

func asyncTestRequest() Request { return Request{Kind:"support",Language:"pt",Question:"test"} }
func asyncAwait(t *testing.T,m *AsyncManager,id string) AsyncResult {
 t.Helper()
 deadline:=time.NewTimer(5*time.Second);defer deadline.Stop()
 tick:=time.NewTicker(time.Millisecond);defer tick.Stop()
 for {
  if !m.Status().Busy{return m.Poll(id)}
  select{case <-deadline.C:t.Fatal("worker did not finish");case <-tick.C:}
 }
}
func TestAsyncCompletion(t *testing.T){
 m:=NewAsyncManager(context.Background(),nil,nil,AsyncOptions{Dispatch:func(context.Context,Request,*Controller,Infer)(Response,error){return Response{Text:"ok",Source:"test"},nil}})
 defer m.Close()
 id,e:=m.Submit(asyncTestRequest());if e!=nil{t.Fatal(e)}
 if r:=asyncAwait(t,m,id);r.State!=AsyncStateCompleted||r.Text!="ok"{t.Fatalf("%+v",r)}
 if m.Poll("missing").State!=AsyncStateInvalid{t.Fatal("invalid ID accepted")}
}
func TestAsyncCancellationAndAdmission(t *testing.T){
 started,release:=make(chan struct{}),make(chan struct{})
 m:=NewAsyncManager(context.Background(),nil,nil,AsyncOptions{Dispatch:func(context.Context,Request,*Controller,Infer)(Response,error){close(started);<-release;return Response{Text:"late"},nil}})
 defer m.Close()
 var once sync.Once
 unblock:=func(){once.Do(func(){close(release)})};defer unblock()
 id,e:=m.Submit(asyncTestRequest());if e!=nil{t.Fatal(e)}
 select{case <-started:case <-time.After(5*time.Second):t.Fatal("not started")}
 if !m.Cancel(id){t.Fatal("cancel rejected")}
 if _,e=m.Submit(asyncTestRequest());!errors.Is(e,ErrBusy){t.Fatalf("expected busy: %v",e)}
 if r:=m.Poll(id);r.State!=AsyncStateCancelled{t.Fatalf("%+v",r)}
 unblock()
 if r:=asyncAwait(t,m,id);r.State!=AsyncStateCancelled||r.Text!=""{t.Fatalf("%+v",r)}
}
func TestAsyncTimeoutAndClose(t *testing.T){
 m:=NewAsyncManager(context.Background(),nil,nil,AsyncOptions{Timeout:10*time.Millisecond,Dispatch:func(ctx context.Context,_ Request,_ *Controller,_ Infer)(Response,error){<-ctx.Done();return Response{},ctx.Err()}})
 defer m.Close()
 id,e:=m.Submit(asyncTestRequest());if e!=nil{t.Fatal(e)}
 if r:=asyncAwait(t,m,id);r.State!=AsyncStateFailed||r.Error!="deadline exceeded"{t.Fatalf("%+v",r)}
 m.Close();m.Close()
 if _,e=m.Submit(asyncTestRequest());!errors.Is(e,ErrAsyncClosed){t.Fatal(e)}
}
func TestAsyncOutputAndPanic(t *testing.T){
 for _,tc:=range []struct{name string;dispatch AsyncDispatchFunc}{
 {"oversize",func(context.Context,Request,*Controller,Infer)(Response,error){return Response{Text:strings.Repeat("9",32769)},nil}},
 {"invalid UTF8",func(context.Context,Request,*Controller,Infer)(Response,error){return Response{Text:string([]byte{255})},nil}},
 {"panic",func(context.Context,Request,*Controller,Infer)(Response,error){panic("private details")}},
 }{t.Run(tc.name,func(t *testing.T){
 m:=NewAsyncManager(context.Background(),nil,nil,AsyncOptions{Dispatch:tc.dispatch});defer m.Close()
 id,e:=m.Submit(asyncTestRequest());if e!=nil{t.Fatal(e)}
 if r:=asyncAwait(t,m,id);r.State!=AsyncStateFailed||r.Text!=""||strings.Contains(r.Error,"private details"){t.Fatalf("%+v",r)}
 })}
}
func TestAsyncInputAndHistory(t *testing.T){
 m:=NewAsyncManager(context.Background(),nil,nil,AsyncOptions{MaxHistory:2,Dispatch:func(context.Context,Request,*Controller,Infer)(Response,error){return Response{Text:"ação"},nil}})
 defer m.Close()
 r:=asyncTestRequest();r.Language="fr";if _,e:=m.Submit(r);!errors.Is(e,ErrAsyncInvalid){t.Fatal(e)}
 r=asyncTestRequest();r.Question=strings.Repeat("x",8193);if _,e:=m.Submit(r);!errors.Is(e,ErrAsyncInvalid){t.Fatal(e)}
 r=asyncTestRequest();r.Steps=make([]ArithmeticStep,33);if _,e:=m.Submit(r);!errors.Is(e,ErrAsyncInvalid){t.Fatal(e)}
 var first string
 for i:=0;i<3;i++{id,e:=m.Submit(asyncTestRequest());if e!=nil{t.Fatal(e)};if i==0{first=id};if r:=asyncAwait(t,m,id);r.Text!="ação"{t.Fatalf("%+v",r)}}
 if m.Status().HistoryCount!=2||m.Poll(first).State!=AsyncStateInvalid{t.Fatal("history limit")}
}
func TestAsyncConcurrentClose(t *testing.T){
 m:=NewAsyncManager(context.Background(),nil,nil,AsyncOptions{Dispatch:func(ctx context.Context,_ Request,_ *Controller,_ Infer)(Response,error){<-ctx.Done();return Response{},ctx.Err()}})
 defer m.Close()
 var wg sync.WaitGroup
 for i:=0;i<8;i++{wg.Add(1);go func(){defer wg.Done();for j:=0;j<30;j++{if id,e:=m.Submit(asyncTestRequest());e==nil{m.Poll(id);m.Cancel(id)};m.Status()}}()}
 wg.Add(1);go func(){defer wg.Done();m.Close()}()
 wg.Wait()
 if s:=m.Status();!s.Closed||s.Busy{t.Fatalf("%+v",s)}
}
