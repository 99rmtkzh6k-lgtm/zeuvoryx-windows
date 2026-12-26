package zeuscore

import (
 "context"
 "errors"
 "testing"
 "time"
)

func TestRuntimeReadinessRejectsInvalidAndCancelled(t *testing.T){
 token,err:=NewRuntimeToken();if err!=nil{t.Fatal(err)}
 e:=RuntimeEndpoint{Port:1,Token:token}
 if err:=WaitRuntimeReady(context.Background(),e,31*time.Second);!errors.Is(err,ErrRuntimeEndpoint){t.Fatal(err)}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if err:=WaitRuntimeReady(ctx,e,time.Second);!errors.Is(err,context.Canceled){t.Fatal(err)}
}
