package zeuscore

import (
 "context"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
)

func TestRuntimeSelection(t *testing.T){
 dir:=t.TempDir()
 fixture:=func(name,license string)RuntimeComponent{
  t.Helper()
  p:=filepath.Join(dir,name)
  data:=[]byte(name)
  if err:=os.WriteFile(p,data,0600);err!=nil{t.Fatal(err)}
  return RuntimeComponent{Path:p,SHA256:fmt.Sprintf("%x",sha256.Sum256(data)),License:license}
 }
 engine:=fixture("engine","MIT")
 small:=fixture("small","Apache-2.0")
 large:=fixture("large","Apache-2.0")
 m:=RuntimeManifest{Engine:engine,Models:map[string]RuntimeComponent{
 "Qwen2.5-0.5B-Instruct-Q4_K_M":small,
 "Qwen2.5-1.5B-Instruct-Q4_K_M":large,
 }}
 for _,tc:=range []struct{name string;r Resources;want string}{
 {"eco",Resources{Known:true,Total:4*GiB,Available:3*GiB},""},
 {"balanced",Resources{Known:true,Total:8*GiB,Available:4*GiB},small.Path},
 {"complete",Resources{Known:true,Total:16*GiB,Available:8*GiB},large.Path},
 {"scan",Resources{Known:true,Total:16*GiB,Available:8*GiB,ScanActive:true},""},
 {"unknown",Resources{},""},
 {"invalid",Resources{Known:true,Total:8*GiB,Available:9*GiB},""},
 }{
 t.Run(tc.name,func(t *testing.T){
 got,err:=VerifyRuntimeSelection(context.Background(),tc.r,m)
 if tc.want==""{if err==nil{t.Fatal("unexpected admission")};return}
 if err!=nil||got.ModelPath!=tc.want||got.EnginePath!=engine.Path{t.Fatalf("selection: %+v %v",got,err)}
 })
 }
 r:=Resources{Known:true,Total:8*GiB,Available:4*GiB}
 bad:=m;bad.Engine.License="commercial"
 if _,err:=VerifyRuntimeSelection(context.Background(),r,bad);err==nil{t.Fatal("license bypass")}
 bad=m;bad.Engine.SHA256="bad"
 if _,err:=VerifyRuntimeSelection(context.Background(),r,bad);err==nil{t.Fatal("integrity bypass")}
 bad=m;bad.Models=nil
 if _,err:=VerifyRuntimeSelection(context.Background(),r,bad);err==nil{t.Fatal("missing model accepted")}
}
