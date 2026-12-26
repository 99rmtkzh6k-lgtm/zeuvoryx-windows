package zeuscore

import (
 "context"
 "errors"
 "testing"
)

func TestOfficialProductRouting(t *testing.T){
 for _,lang:=range []string{"pt","en","es"}{
  for _,topic:=range []string{"identity","scanner","engines","classics","gallery","profiles","memory","release","creator","history","interface","storage","voice","robot","music","cleanup","family","microsoft","diagnostics","authenticity","research"}{
   want,ok:=OfficialProductAnswer(topic,lang)
   if !ok||want.Text==""{t.Fatalf("missing %s/%s",topic,lang)}
   got,err:=Dispatch(context.Background(),Request{Kind:"support",Topic:SupportTopic(topic),Language:lang},nil,nil)
   if err!=nil||got!=want{t.Fatalf("routing %s/%s: %+v %v",topic,lang,got,err)}
  }
  for _,topic:=range []SupportTopic{"defender","protections","quarantine","completion","telemetry","scope","receipts","eco"}{
   want,ok:=SupportAnswer(topic,lang)
   got,err:=Dispatch(context.Background(),Request{Kind:"support",Topic:topic,Language:lang},nil,nil)
   if !ok||err!=nil||got.Text!=want||got.Source!="curated-product-fact"{t.Fatalf("legacy regression %s/%s",topic,lang)}
  }
 }
 for _,req:=range []Request{{Kind:"support",Topic:"unknown",Language:"pt"},{Kind:"support",Topic:"identity",Language:"xx"}}{
  if _,err:=Dispatch(context.Background(),req,nil,nil);!errors.Is(err,ErrUnavailable){t.Fatalf("invalid topic/language accepted: %v",err)}
 }
}
