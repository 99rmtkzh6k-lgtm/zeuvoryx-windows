package zeuscore

import (
 "context"
 "errors"
 "testing"
 "time"
)

type dispatchMemoryFixture struct { k Knowledge; reads, writes int }
func (s *dispatchMemoryFixture) Lookup(context.Context,string,string)(Knowledge,bool,error){s.reads++;return s.k,true,nil}
func (s *dispatchMemoryFixture) Save(context.Context,Knowledge)error{s.writes++;return errors.New("unexpected write")}

func TestOfflineMemoryDispatch(t *testing.T){
 now:=time.Now()
 for _,tc:=range []struct{name string;allowed,expired bool;want bool}{
 {"verified",true,false,true},{"blocked",false,false,false},{"expired",true,true,false},
 }{
 t.Run(tc.name,func(t *testing.T){
  k:=Knowledge{Question:"question",Language:"en",Answer:"verified answer",Source:"https://example.org/source",VerifiedAt:now.Add(-time.Hour),ExpiresAt:now.Add(time.Hour)}
  if tc.expired{k.ExpiresAt=now.Add(-time.Minute)}
  s:=&dispatchMemoryFixture{k:k}
  d:=OfflineMemoryDispatch(s,func()bool{return tc.allowed})
  r,e:=d(context.Background(),Request{Kind:"knowledge",Question:"question",Language:"en"},nil,nil)
  if tc.want {if e!=nil||r.Text!=k.Answer||r.Source!=k.Source{t.Fatalf("unexpected response: %+v %v",r,e)}} else if !errors.Is(e,ErrKnowledgeUnavailable){t.Fatalf("expected unavailable: %v",e)}
  if s.writes!=0||(!tc.allowed&&s.reads!=0){t.Fatal("unauthorized storage access")}
 })
 }
}
func TestOfflineMemoryDispatchCancellation(t *testing.T){
 s:=&dispatchMemoryFixture{}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 _,e:=OfflineMemoryDispatch(s,func()bool{return true})(ctx,Request{Kind:"knowledge",Language:"pt",Question:"teste"},nil,nil)
 if !errors.Is(e,context.Canceled)||s.reads!=0||s.writes!=0{t.Fatalf("cancelled dispatch accessed store: %v",e)}
}
func TestOfflineMemoryDispatchPreservesArithmetic(t *testing.T){
 req:=Request{Kind:"arithmetic",Language:"pt",Initial:"2",Steps:[]ArithmeticStep{{Operation:"+",Operand:"3"}}}
 want,e:=Dispatch(context.Background(),req,nil,nil)
 got,err:=OfflineMemoryDispatch(nil,nil)(context.Background(),req,nil,nil)
 if (e==nil)!=(err==nil)||got!=want{t.Fatalf("dispatch changed: %+v %v / %+v %v",want,e,got,err)}
}
