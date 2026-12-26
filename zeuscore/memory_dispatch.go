package zeuscore

import (
 "context"
 "errors"
)

// OfflineMemoryDispatch adds explicit verified recall without changing existing
// support, arithmetic or inference behavior. It never researches or writes.
func OfflineMemoryDispatch(store KnowledgeStore, allowed func() bool) AsyncDispatchFunc {
 return func(ctx context.Context, req Request, controller *Controller, infer Infer) (Response,error) {
  if err:=ctx.Err();err!=nil{return Response{},err}
  if req.Kind!="knowledge" {return Dispatch(ctx,req,controller,infer)}
  if store==nil || allowed==nil || !allowed(){return Response{},ErrKnowledgeUnavailable}
  k,err:=RecallOrResearch(ctx,store,req.Question,req.Language,false,nil)
  if err!=nil{return Response{},err}
  if err:=ctx.Err();err!=nil{return Response{},err}
  if !allowed(){return Response{},ErrKnowledgeUnavailable}
  return Response{Text:k.Answer,Source:k.Source},nil
 }
}

// IsKnowledgeUnavailable distinguishes missing verified knowledge from failures.
func IsKnowledgeUnavailable(err error) bool {
 return errors.Is(err,ErrKnowledgeUnavailable)
}
