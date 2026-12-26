package zeuscore

import (
 "context"
 "errors"
 "path/filepath"
)

var ErrRuntimePolicy = errors.New("local runtime policy rejected")

// RuntimeComponent is supplied by a trusted, release-controlled manifest,
// never by a web response or a user-provided digest.
type RuntimeComponent struct {
 Path, SHA256, License string
}
type RuntimeManifest struct {
 Engine RuntimeComponent
 Models map[string]RuntimeComponent
}
type RuntimeSelection struct {
 Model, EnginePath, ModelPath string
}

// VerifyRuntimeSelection is a preflight only. The launcher must separately
// enforce trusted manifest provenance, protected paths and process isolation.
func VerifyRuntimeSelection(ctx context.Context,r Resources,m RuntimeManifest)(RuntimeSelection,error){
 if err:=ctx.Err();err!=nil{return RuntimeSelection{},err}
 p:=Select(r)
 if p.Model==""{return RuntimeSelection{},ErrRuntimePolicy}
 model,ok:=m.Models[p.Model]
 if !ok||m.Engine.License!="MIT"||model.License!="Apache-2.0"{return RuntimeSelection{},ErrRuntimePolicy}
 if !filepath.IsAbs(m.Engine.Path)||!filepath.IsAbs(model.Path)||filepath.Clean(m.Engine.Path)==filepath.Clean(model.Path){return RuntimeSelection{},ErrRuntimePolicy}
 if err:=VerifyRuntimeFile(ctx,m.Engine.Path,m.Engine.SHA256,256*int64(MiB));err!=nil{return RuntimeSelection{},err}
 if err:=VerifyRuntimeFile(ctx,model.Path,model.SHA256,2*int64(GiB));err!=nil{return RuntimeSelection{},err}
 return RuntimeSelection{Model:p.Model,EnginePath:m.Engine.Path,ModelPath:model.Path},nil
}
