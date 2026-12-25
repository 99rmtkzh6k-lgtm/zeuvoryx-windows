package zeuscore

import (
 "context"
 "errors"
 "net/url"
 "strings"
 "time"
)

type Knowledge struct {
 Question, Language, Answer, Source string
 VerifiedAt, ExpiresAt time.Time
}

type KnowledgeStore interface {
 Lookup(context.Context,string,string)(Knowledge,bool,error)
 Save(context.Context,Knowledge)error
}

// Research must independently verify provenance and factual accuracy before returning.
// No private scan data or conversation history may be passed to this provider.
type Research func(context.Context,string,string)(Knowledge,error)

var ErrKnowledgeUnavailable=errors.New("verified knowledge unavailable")

func validKnowledge(k Knowledge, question, language string, now time.Time)bool {
 u,err:=url.Parse(k.Source)
 return err==nil&&u.Scheme=="https"&&u.Hostname()!=""&&u.User==nil&&
 k.Question==question&&k.Language==language&&strings.TrimSpace(k.Answer)!=""&&
 len(k.Answer)<=32768&&!k.VerifiedAt.IsZero()&&!k.VerifiedAt.After(now)&&
 k.ExpiresAt.After(now)&&k.ExpiresAt.After(k.VerifiedAt)
}

// RecallOrResearch is offline-first. Online research requires explicit caller consent.
// The store and research provider are injected; neither is implemented here.
func RecallOrResearch(ctx context.Context, store KnowledgeStore, question, language string, onlineConsent bool, research Research)(Knowledge,error){
 question=strings.TrimSpace(question)
 if store==nil||question==""||len(question)>8192||(language!="pt"&&language!="en"&&language!="es"){return Knowledge{},ErrKnowledgeUnavailable}
 if err:=ctx.Err();err!=nil{return Knowledge{},err}
 k,found,err:=store.Lookup(ctx,question,language)
 if err!=nil{return Knowledge{},err}
 if found&&validKnowledge(k,question,language,time.Now()){return k,nil}
 if !onlineConsent||research==nil{return Knowledge{},ErrKnowledgeUnavailable}
 k,err=research(ctx,question,language)
 if err!=nil{return Knowledge{},err}
 if !validKnowledge(k,question,language,time.Now()){return Knowledge{},ErrKnowledgeUnavailable}
 if err=ctx.Err();err!=nil{return Knowledge{},err}
 if err=store.Save(ctx,k);err!=nil{return k,&KnowledgeSaveError{Cause:err}}
 return k,nil
}

// KnowledgeSaveError reports that a verified answer is available but was not saved.
// Callers may display the returned knowledge with a persistence warning.
type KnowledgeSaveError struct { Cause error }
func(e *KnowledgeSaveError) Error()string{return "knowledge available but not saved: "+e.Cause.Error()}
func(e *KnowledgeSaveError) Unwrap()error{return e.Cause}
