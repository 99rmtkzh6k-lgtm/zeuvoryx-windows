//go:build windows && amd64

package main

import (
 "context"
 "errors"
 "os"
 "path/filepath"
 "testing"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

func TestZeusCompleteProvisioningLAB(t *testing.T){
 state:=os.Getenv("ZEUS_LAB_COMPLETE_STATE")
 if state==""{t.Skip("isolated model provisioning proof only")}
 if state!="missing"&&state!="tampered"&&state!="present"{t.Fatal("invalid proof phase")}
 ctx:=context.Background()
 base,err:=zeusProgramFiles();if err!=nil{t.Fatal(err)}
 m:=zeusRuntimeManifestAt(base)
 root:=filepath.Dir(filepath.Dir(m.Engine.Path))
 balanced,complete:=m.Models[zeusBalancedModel],m.Models[zeusCompleteModel]
 if balanced.Path!=filepath.Join(root,"model.gguf")||balanced.SHA256!="74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db"||
 complete.Path!=filepath.Join(root,"model-complete.gguf")||complete.SHA256!="6a1a2eb6d15622bf3c96857206351ba97e1af16c30d7a74ee38970e434e9407e"||balanced.Path==complete.Path{t.Fatal("fixed model identities differ")}
 if filepath.Dir(complete.Path)!=os.Getenv("ZEUS_REAL_RUNTIME_DIR"){t.Fatal("not testing fixed installed runtime layout")}
 // Even a trusted caller cannot map Complete to Balanced's file or digest.
 wrong:=zeuscore.RuntimeManifest{Engine:m.Engine,Models:map[string]zeuscore.RuntimeComponent{zeusCompleteModel:balanced}}
 s:=zeuscore.RuntimeSelection{Model:zeusCompleteModel,EnginePath:m.Engine.Path,ModelPath:balanced.Path}
 if l,e:=zeusAcquireRuntimeLease(ctx,s,wrong,base);!errors.Is(e,zeuscore.ErrRuntimePolicy){if l!=nil{l.Close()};t.Fatalf("wrong profile mapping accepted: %v",e)}
 wrong.Models[zeusCompleteModel]=zeuscore.RuntimeComponent{Path:complete.Path,SHA256:balanced.SHA256,License:complete.License}
 s.ModelPath=complete.Path
 if l,e:=zeusAcquireRuntimeLease(ctx,s,wrong,base);!errors.Is(e,zeuscore.ErrRuntimePolicy){if l!=nil{l.Close()};t.Fatalf("wrong digest mapping accepted: %v",e)}
 if state=="missing"{if _,e:=os.Stat(complete.Path);!os.IsNotExist(e){t.Fatalf("missing fixture not absent: %v",e)}}
 l,e:=zeusAcquireRuntimeLease(ctx,s,m,base)
 if state=="present"{
  if e!=nil{t.Fatalf("verified Complete lease: %v",e)}
  if len(l.files)!=len(zeusRuntimeDLLs)+2{l.Close();t.Fatal("incomplete locked file inventory")}
  if e=l.Close();e!=nil{t.Fatal(e)}
 }else{
  if l!=nil{l.Close();t.Fatal("invalid Complete lease returned")}
  if e==nil{t.Fatal("invalid Complete accepted")}
  if state=="tampered"&&!errors.Is(e,zeuscore.ErrRuntimeIntegrity){t.Fatalf("tamper not rejected by digest: %v",e)}
 }
 b,probe:=newZeusDesktopBridge(ctx,nil);defer b.Close()
 br:=zeuscore.Resources{Known:true,Total:8*zeuscore.GiB,Available:4*zeuscore.GiB}
 cr:=zeuscore.Resources{Known:true,Total:16*zeuscore.GiB,Available:10*zeuscore.GiB}
 for _,r:=range []zeuscore.Resources{br,cr}{b.UpdateResources(r);if b.Status().RuntimeAvailable{t.Fatal("model advertised before its probe")}}
 if err:=probe();err!=nil{t.Fatalf("Balanced must remain independently available: %v",err)}
 b.UpdateResources(br)
 if s:=b.Status();!s.RuntimeAvailable||s.Policy.Model!=zeusBalancedModel{t.Fatalf("Balanced disturbed: %+v",s)}
 b.UpdateResources(cr)
 if s:=b.Status();s.RuntimeAvailable!=(state=="present")||s.Policy.Model!=zeusCompleteModel{t.Fatalf("Complete eligibility differs: %+v",s)}
 req:=zeuscore.Request{Kind:"conversation",Language:"pt",Question:"Escreva uma saudação curta."}
 if state!="present"{if _,e:=b.Submit(req);!errors.Is(e,zeuscore.ErrUnavailable){t.Fatalf("invalid Complete admitted: %v",e)}}
 b.SetSecurityActive(true)
 if b.Status().RuntimeAvailable{t.Fatal("model advertised during security operation")}
 if _,e:=b.Submit(req);!errors.Is(e,zeuscore.ErrUnavailable){t.Fatalf("security admission: %v",e)}
 b.SetSecurityActive(false)
 t.Logf("complete_provisioning_state=%s balanced_available=true complete_available=%t wrong_model_and_hash=DENIED security=DENIED",state,state=="present")
}
