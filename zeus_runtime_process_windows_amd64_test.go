//go:build windows && amd64

package main

import (
 "context"
 "errors"
 "testing"
)

func TestZeusProcessRejectsUntrustedInputs(t *testing.T){
 if _,err:=startZeusSuspended(context.Background(),nil,"relative.exe","","relative");err==nil{t.Fatal("invalid launch accepted")}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,err:=startZeusSuspended(ctx,nil,"","","");!errors.Is(err,context.Canceled){t.Fatal(err)}
}
