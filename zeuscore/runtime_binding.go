package zeuscore

import (
 "context"
 "errors"
)

var ErrRuntimeIdentity=errors.New("runtime identity not established")

// RuntimeIdentityCheck must establish the live process, endpoint and model
// identity. A successful HTTP probe alone is insufficient.
type RuntimeIdentityCheck func(context.Context,RuntimeSelection,RuntimeEndpoint)error

// BindVerifiedRuntime gates every inference on the selected model and an
// independently supplied identity check. No production checker is implied.
func BindVerifiedRuntime(selection RuntimeSelection,endpoint RuntimeEndpoint,check RuntimeIdentityCheck)(Infer,error){
 if selection.Model==""||selection.EnginePath==""||selection.ModelPath==""||check==nil{return nil,ErrRuntimeIdentity}
 infer,err:=endpoint.Inference();if err!=nil{return nil,err}
 return func(ctx context.Context,model,question string)(string,error){
 if err:=ctx.Err();err!=nil{return "",err}
 if model!=selection.Model{return "",ErrRuntimeIdentity}
 if err:=check(ctx,selection,endpoint);err!=nil{return "",err}
 if err:=ctx.Err();err!=nil{return "",err}
 return infer(ctx,model,question)
 },nil
}
