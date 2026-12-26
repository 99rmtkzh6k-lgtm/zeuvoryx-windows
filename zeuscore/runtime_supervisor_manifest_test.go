package zeuscore

import (
 "context"
 "testing"
)

func TestRuntimeSupervisorCopiesManifest(t *testing.T){
 m,r,model:=supervisorManifest(t)
 called:=false
 s:=NewRuntimeSupervisor(m,func(context.Context,RuntimeSelection,string)(RuntimeProcess,error){called=true;return nil,ErrRuntimeIdentity})
 delete(m.Models,model)
 s.Update(r)
 _,_=s.Infer(context.Background(),model,"q")
 if !called{t.Fatal("caller mutation affected manifest")}
}
