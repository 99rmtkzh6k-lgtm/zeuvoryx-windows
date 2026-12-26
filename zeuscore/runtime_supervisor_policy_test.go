package zeuscore

import (
 "context"
 "errors"
 "sync/atomic"
 "testing"
 "time"
)

func TestRuntimeSupervisorPolicyAndCancellation(t *testing.T){
 m,r,model:=supervisorManifest(t)
 entered:=make(chan struct{})
 var launches atomic.Int32
 s:=NewRuntimeSupervisor(m,func(ctx context.Context,_ RuntimeSelection,_ string)(RuntimeProcess,error){
 launches.Add(1);close(entered);<-ctx.Done();return nil,ctx.Err()
 })
 if _,err:=s.Infer(context.Background(),model,"q");!errors.Is(err,ErrUnavailable){t.Fatal(err)}
 s.Update(r)
 result:=make(chan error,1)
 go func(){_,err:=s.Infer(context.Background(),model,"q");result<-err}()
 select{case <-entered:case <-time.After(5*time.Second):t.Fatal("launch not entered")}
 if _,err:=s.Infer(context.Background(),model,"q");!errors.Is(err,ErrBusy){t.Fatal(err)}
 r.ScanActive=true;s.Update(r)
 select{case err:=<-result:if !errors.Is(err,context.Canceled){t.Fatal(err)};case <-time.After(5*time.Second):t.Fatal("cancel timeout")}
 if _,err:=s.Infer(context.Background(),model,"q");!errors.Is(err,ErrUnavailable){t.Fatal(err)}
 if launches.Load()!=1{t.Fatal("unexpected launch")}
 s.Stop()
 if err:=s.Wait(context.Background());err!=nil{t.Fatal(err)}
}
