package zeuscore

import (
 "context"
 "errors"
 "testing"
)

type cleanupFailureFixture struct{RuntimeEndpoint; failure error}
func(p cleanupFailureFixture)Endpoint()RuntimeEndpoint{return p.RuntimeEndpoint}
func(p cleanupFailureFixture)CheckIdentity(context.Context,RuntimeSelection,RuntimeEndpoint)error{return ErrRuntimeIdentity}
func(p cleanupFailureFixture)Close()error{return p.failure}
func TestRuntimeSupervisorReportsCleanupFailure(t *testing.T){
 m,r,model:=supervisorManifest(t)
 failure:=errors.New("fixture cleanup failed")
 s:=NewRuntimeSupervisor(m,func(_ context.Context,_ RuntimeSelection,token string)(RuntimeProcess,error){
 return cleanupFailureFixture{RuntimeEndpoint{Port:1,Token:token},failure},nil
 })
 s.Update(r)
 _,err:=s.Infer(context.Background(),model,"q")
 if !errors.Is(err,failure)||!errors.Is(err,ErrRuntimeIdentity){t.Fatal(err)}
}
