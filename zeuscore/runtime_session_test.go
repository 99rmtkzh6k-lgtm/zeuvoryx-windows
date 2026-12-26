package zeuscore

import (
 "context"
 "errors"
 "testing"
 "time"
)

func TestRuntimeSessionLifecycle(t *testing.T){
 s:=NewRuntimeSession(context.Background())
 defer s.Stop()
 entered:=make(chan struct{})
 finished:=make(chan error,1)
 go func(){finished<-s.Run(func(ctx context.Context)error{close(entered);<-ctx.Done();return ctx.Err()})}()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second);defer cancel()
 select{case <-entered:case <-ctx.Done():t.Fatal(ctx.Err())}
 if err:=s.Run(func(context.Context)error{return nil});!errors.Is(err,ErrBusy){t.Fatal(err)}
 if err:=s.Wait(ctx);!errors.Is(err,ErrRuntimePolicy){t.Fatal(err)}
 s.Stop();s.Stop()
 if err:=s.Wait(ctx);err!=nil{t.Fatal(err)}
 select{case err:=<-finished:if !errors.Is(err,context.Canceled){t.Fatal(err)};case <-ctx.Done():t.Fatal(ctx.Err())}
 if err:=s.Run(func(context.Context)error{return nil});!errors.Is(err,ErrRuntimeSessionClosed){t.Fatal(err)}
}
func TestRuntimeSessionWaitBounded(t *testing.T){
 s:=NewRuntimeSession(context.Background())
 entered,release:=make(chan struct{}),make(chan struct{})
 defer close(release)
 go s.Run(func(context.Context)error{close(entered);<-release;return nil})
 select{case <-entered:case <-time.After(5*time.Second):t.Fatal("start timeout")}
 s.Stop()
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if err:=s.Wait(ctx);!errors.Is(err,context.Canceled){t.Fatal(err)}
}
