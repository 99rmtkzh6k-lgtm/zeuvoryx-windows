package zeuscore

import (
 "context"
 "errors"
 "testing"
 "time"
)

type guardFixture struct { writes int; cached Knowledge }
func(f *guardFixture) Lookup(_ context.Context,q,l string)(Knowledge,bool,error){return f.cached,f.cached.Question==q&&f.cached.Language==l,nil}
func(f *guardFixture) Save(_ context.Context,k Knowledge)error{f.writes++;f.cached=k;return nil}

func TestKnowledgeGuard(t *testing.T){
 ctx:=context.Background()
 f:=&guardFixture{}
 state:=StorageState{Known:true,FreeBytes:100*MiB}
 g:=GuardedStore{Store:f,State:func(context.Context)(StorageState,error){return state,nil}}
 calls:=0
 research:=func(_ context.Context,q,l string)(Knowledge,error){calls++;return Knowledge{Question:q,Language:l,Answer:"fixture answer",Source:"https://example.org",VerifiedAt:time.Now().Add(-time.Second),ExpiresAt:time.Now().Add(time.Hour)},nil}
 k,err:=RecallOrResearch(ctx,g,"question","pt",true,research)
 if !errors.Is(err,ErrStoragePressure)||k.Answer!="fixture answer"||f.writes!=0{t.Fatalf("pressure: %+v %v writes=%d",k,err,f.writes)}
 state.FreeBytes=1024*MiB
 if _,err=RecallOrResearch(ctx,g,"question","pt",true,research);err!=nil||f.writes!=1{t.Fatalf("recovery: %v",err)}
 state.FreeBytes=0
 k,err=RecallOrResearch(ctx,g,"question","pt",false,nil)
 if err!=nil||k.Answer!="fixture answer"||calls!=2{t.Fatalf("offline: %+v %v calls=%d",k,err,calls)}
}
