package zeuscore

import "context"

type Request struct {
 Kind string
 Language string
 Topic SupportTopic
 Question string
 Initial string
 Steps []ArithmeticStep
}

type Response struct {
 Text string
 Source string
}

// Dispatch accepts explicit, validated intent from the caller.
// Generative output is never used to authorize operations or override facts.
func Dispatch(ctx context.Context, req Request, controller *Controller, infer Infer) (Response,error) {
 if err:=ctx.Err();err!=nil{return Response{},err}
 req=RouteVerifiedRequest(req)
 switch req.Kind {
 case "fact":
  if fact,ok:=VerifiedFactAnswer(req.Question,req.Language);ok{return fact,nil}
  return verifiedAbstention(req.Language),nil
 case "support":
  answer,ok:=SupportAnswer(req.Topic,req.Language)
  if !ok {
   if official,found:=OfficialProductAnswer(string(req.Topic),req.Language);found{return official,nil}
   return Response{},ErrUnavailable
  }
  return Response{Text:answer,Source:"curated-product-fact"},nil
 case "arithmetic":
  answer,err:=Calculate(req.Initial,req.Steps)
  if err!=nil{return Response{},err}
  return Response{Text:answer,Source:"exact-arithmetic"},nil
 case "conversation":
  if controller==nil{return Response{},ErrUnavailable}
  answer,err:=controller.Ask(ctx,req.Question,infer)
  if err!=nil{return Response{},err}
  return Response{Text:answer,Source:"unverified-local-generation"},nil
 default:
  return Response{},ErrUnavailable
 }
}
