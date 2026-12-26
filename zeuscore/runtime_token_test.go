package zeuscore

import (
 "encoding/hex"
 "testing"
)

func TestRuntimeToken(t *testing.T){
 seen:=map[string]bool{}
 for i:=0;i<128;i++{
 token,err:=NewRuntimeToken()
 if err!=nil{t.Fatal(err)}
 b,err:=hex.DecodeString(token)
 if err!=nil||len(b)!=32||seen[token]{t.Fatal("invalid session capability")}
 seen[token]=true
 }
}
