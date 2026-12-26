package zeuscore

import (
 "context"
 "crypto/sha256"
 "fmt"
 "errors"
 "os"
 "path/filepath"
 "testing"
)

func TestRuntimeIntegrity(t *testing.T){
 data:=[]byte("test fixture, not a runtime")
 p:=filepath.Join(t.TempDir(),"fixture.bin")
 if err:=os.WriteFile(p,data,0600);err!=nil{t.Fatal(err)}
 digest:=fmt.Sprintf("%x",sha256.Sum256(data))
 for _,tc:=range []struct{name,path,hash string;limit int64;ok bool}{
 {"valid",p,digest,1024,true},
 {"wrong digest",p,fmt.Sprintf("%064x",0),1024,false},
 {"malformed",p,"bad",1024,false},
 {"oversize",p,digest,1,false},
 {"relative","fixture.bin",digest,1024,false},
 {"missing",p+".missing",digest,1024,false},
 {"directory",filepath.Dir(p),digest,1024,false},
 {"invalid limit",p,digest,0,false},
 }{
 t.Run(tc.name,func(t *testing.T){
 err:=VerifyRuntimeFile(context.Background(),tc.path,tc.hash,tc.limit)
 if tc.ok&&err!=nil||!tc.ok&&!errors.Is(err,ErrRuntimeIntegrity){t.Fatalf("unexpected: %v",err)}
 })
 }
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if err:=VerifyRuntimeFile(ctx,p,digest,1024);!errors.Is(err,context.Canceled){t.Fatal(err)}
 if err:=os.WriteFile(p,[]byte("changed"),0600);err!=nil{t.Fatal(err)}
 if err:=VerifyRuntimeFile(context.Background(),p,digest,1024);!errors.Is(err,ErrRuntimeIntegrity){t.Fatal(err)}
}
