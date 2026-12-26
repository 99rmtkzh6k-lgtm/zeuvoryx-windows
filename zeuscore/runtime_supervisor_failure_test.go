package zeuscore

import (
 "context"
 "errors"
 "sync/atomic"
 "testing"
)

func TestRuntimeSupervisorClosesRejectedProcess(t *testing.T){
 m,r,model:=supervisorManifest(t)
 var closed atomic.Int32
 s:=NewRuntimeSupervisor(m,func(context.Context,RuntimeSelection,string)(RuntimeProcess,error){
 return &supervisorFixture{RuntimeEndpoint{Port:1,Token:"wrong"},&closed},nil
 })
 s.Update(r)
 if _,err:=s.Infer(context.Background(),model,"q");!errors.Is(err,ErrRuntimeIdentity){t.Fatal(err)}
 if closed.Load()!=1{t.Fatal("process not closed")}
}
func TestRuntimeSupervisorRejectsChangedManifestFile(t *testing.T){
 m,r,model:=supervisorManifest(t)
 m.Engine.SHA256="0000000000000000000000000000000000000000000000000000000000000000"
 s:=NewRuntimeSupervisor(m,func(context.Context,RuntimeSelection,string)(RuntimeProcess,error){
 t.Error("unverified runtime launched");return nil,ErrRuntimeIdentity
 })
 s.Update(r)
 if _,err:=s.Infer(context.Background(),model,"q");err==nil{t.Fatal("invalid digest accepted")}
}
