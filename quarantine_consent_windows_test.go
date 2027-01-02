//go:build windows

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func qTestSession(t *testing.T) *qConsent {
	t.Helper()
	f,e:=os.CreateTemp(t.TempDir(),"journal-*.jsonl")
	if e!=nil{t.Fatal(e)}
	q:=&qConsent{session:"test-session",audit:f}
	t.Cleanup(q.close)
	return q
}

func qTestAttempt(q *qConsent,id,token string,expires time.Time)*qConsentAttempt{
	a:=&qConsentAttempt{request:"test-request",target:qConsentIdentity{id:id},tokenHash:qConsentDigest(token),expires:expires,phase:"preview"}
	q.current=a
	return a
}

func TestK01SingleUseAndWrongTarget(t *testing.T){
	q:=qTestSession(t);id:=strings.Repeat("a",32);token:=strings.Repeat("b",64)
	qTestAttempt(q,id,token,time.Now().Add(time.Minute))
	for _,v:=range [][2]string{{id,""},{id,strings.Repeat("c",64)},{strings.Repeat("d",32),token}}{
		if _,e:=q.consume(v[0],v[1]);e==nil{t.Fatal("invalid authorization consumed")}
	}
	if _,e:=q.consume(id,token);e!=nil{t.Fatal(e)}
	if _,e:=q.consume(id,token);e==nil{t.Fatal("token replay consumed")}
	// No test sends an affirmative dialog response or invokes the effect.
	if ok,e:=q.cancel(id,token);e!=nil||!ok{t.Fatal(ok,e)}
	r,e:=q.status(id,token);if e!=nil||r["state"]!="refused"||r["binRemoved"]!=false||r["metaRemoved"]!=false{t.Fatal(r,e)}
	if _,e=q.consume(id,token);e==nil{t.Fatal("cancelled token consumed")}
}

func TestK01ExpiredAndSessionIsolation(t *testing.T){
	a,b:=qTestSession(t),qTestSession(t)
	id,token:=strings.Repeat("a",32),strings.Repeat("b",64)
	qTestAttempt(a,id,token,time.Now().Add(-time.Second))
	if _,e:=a.consume(id,token);e==nil{t.Fatal("expired token")}
	r,e:=a.status(id,token);if e!=nil||r["state"]!="expired"{t.Fatal(r,e)}
	if _,e=b.consume(id,token);e==nil{t.Fatal("cross-session token")}
}

func TestK01AuditFailureDeniesConsume(t *testing.T){
	q:=qTestSession(t);id,token:=strings.Repeat("a",32),strings.Repeat("b",64)
	a:=qTestAttempt(q,id,token,time.Now().Add(time.Minute))
	if e:=q.audit.Close();e!=nil{t.Fatal(e)}
	if _,e:=q.consume(id,token);e==nil{t.Fatal("consumed without audit")}
	if a.phase!="preview"{t.Fatal("failed journal advanced authorization")}
}

func TestK01ConcurrentConsumeAtMostOne(t *testing.T){
	q:=qTestSession(t);id,token:=strings.Repeat("a",32),strings.Repeat("b",64)
	qTestAttempt(q,id,token,time.Now().Add(time.Minute))
	start:=make(chan struct{});results:=make(chan bool,2)
	for i:=0;i<2;i++{go func(){<-start;_,e:=q.consume(id,token);results<-e==nil}()}
	close(start);n:=0;for i:=0;i<2;i++{if <-results{n++}}
	if n!=1{t.Fatalf("consumed %d times",n)}
}

func TestK01IdentityRevalidationNoEffect(t *testing.T){
	root:=t.TempDir();id:=strings.Repeat("a",32)
	bin,meta:=filepath.Join(root,id+".bin"),filepath.Join(root,id+".json")
	if e:=os.WriteFile(bin,[]byte("benign"),0600);e!=nil{t.Fatal(e)}
	data,e:=json.Marshal(map[string]any{"id":id,"size":6});if e!=nil{t.Fatal(e)}
	if e=os.WriteFile(meta,data,0600);e!=nil{t.Fatal(e)}
	first,e:=qConsentOpen(root,id,false);if e!=nil{t.Fatal(e)}
	snap:=first.identity;first.close()
	if e=os.WriteFile(bin,[]byte("modded"),0600);e!=nil{t.Fatal(e)}
	second,e:=qConsentOpen(root,id,false);if e!=nil{t.Fatal(e)}
	match:=qConsentSame(snap,second.identity);second.close()
	if match{t.Fatal("changed target identity accepted")}
	if data,e=os.ReadFile(bin);e!=nil||string(data)!="modded"{t.Fatal("preview caused effect",e)}
	if _,e=os.Stat(meta);e!=nil{t.Fatal("metadata removed by preview",e)}
}

func TestK01ReceiptOmitsTokenAndRecordsRefusal(t *testing.T){
	q:=qTestSession(t);id,token:=strings.Repeat("a",32),strings.Repeat("b",64)
	qTestAttempt(q,id,token,time.Now().Add(time.Minute))
	if _,e:=q.consume(id,token);e!=nil{t.Fatal(e)}
	if _,e:=q.cancel(id,token);e!=nil{t.Fatal(e)}
	path:=q.audit.Name()
	q.close()
	data,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)}
	s:=string(data)
	for _,v:=range []string{"requested","token_consumed","refused","cancelled",id}{if !strings.Contains(s,v){t.Fatal("missing receipt event",v)}}
	if strings.Contains(s,token){t.Fatal("raw token in receipt")}
}
