package zeuscore

import (
 "context"
 "errors"
 "testing"
)

func TestRuntimeBindingFailsClosed(t *testing.T){
 token,err:=NewRuntimeToken();if err!=nil{t.Fatal(err)}
 e:=RuntimeEndpoint{Port:1,Token:token}
 s:=RuntimeSelection{Model:"test",EnginePath:"engine",ModelPath:"model"}
 if _,err:=BindVerifiedRuntime(s,e,nil);!errors.Is(err,ErrRuntimeIdentity){t.Fatal(err)}
 calls:=0
 infer,err:=BindVerifiedRuntime(s,e,func(context.Context,RuntimeSelection,RuntimeEndpoint)error{calls++;return ErrRuntimeIdentity})
 if err!=nil{t.Fatal(err)}
 if _,err:=infer(context.Background(),"other","question");!errors.Is(err,ErrRuntimeIdentity)||calls!=0{t.Fatal(err,calls)}
 if _,err:=infer(context.Background(),"test","question");!errors.Is(err,ErrRuntimeIdentity)||calls!=1{t.Fatal(err,calls)}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,err:=infer(ctx,"test","question");!errors.Is(err,context.Canceled)||calls!=1{t.Fatal(err,calls)}
}
