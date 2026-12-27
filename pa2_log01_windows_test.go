package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

func pa2AuditRead(t *testing.T,dir string,limit int64) []pa2Refusal {
	t.Helper()
	var records []pa2Refusal
	for _,name:=range []string{"cleanup-refusals-0.jsonl","cleanup-refusals-1.jsonl"}{
		data,e:=os.ReadFile(filepath.Join(dir,name));if e!=nil{t.Fatal(e)}
		if int64(len(data))>limit{t.Fatal("size limit exceeded")}
		for _,line:=range strings.Split(strings.TrimSpace(string(data)),"\n"){
			if line==""{continue}
			var rec pa2Refusal
			if e=json.Unmarshal([]byte(line),&rec);e!=nil{t.Fatal(e)}
			var fields map[string]any
			if e=json.Unmarshal([]byte(line),&fields);e!=nil||len(fields)!=4{t.Fatal("unexpected record schema")}
			if _,e=time.Parse(time.RFC3339Nano,rec.Time);e!=nil||!filepath.IsAbs(rec.Path)||rec.Reason==""{t.Fatal("invalid record")}
			records=append(records,rec)
		}
	}
	return records
}
func TestPA2LogRealRefusals(t *testing.T){
	dir:=pa2TestRoot(t);root:=pa2TestRoot(t);out:=pa2TestRoot(t)
	target:=pa2Fixture(t,out,"outside.tmp");link:=filepath.Join(root,"link.tmp")
	if e:=os.Symlink(target,link);e!=nil{t.Fatal(e)};defer os.Remove(link)
	held:=pa2Fixture(t,root,"held.tmp")
	a,e:=pa2OpenAudit(dir,pa2LogLimit);if e!=nil{t.Fatal(e)}
	plan,e:=pa2PlanTempLogged(root,time.Now(),a.Record);if e!=nil||len(plan.files)!=1{a.Close();t.Fatal(plan,e)}
	p,_:=syscall.UTF16PtrFromString(held)
	h,e:=syscall.CreateFile(p,syscall.GENERIC_READ,0,nil,syscall.OPEN_EXISTING,0,0);if e!=nil{a.Close();t.Fatal(e)}
	n,b,skip,e:=pa2ApplyTempLogged(plan,time.Now(),a.Record)
	syscall.CloseHandle(h);a.Close()
	if e!=nil||n!=0||b!=0||skip!=1{t.Fatal(n,b,skip,e)}
	records:=pa2AuditRead(t,dir,pa2LogLimit)
	if len(records)!=2{t.Fatalf("expected 2 persisted records: %d",len(records))}
	if records[0].Path!=link||records[0].Phase!="preview"||records[1].Path!=held||records[1].Reason!="win32_32"||records[1].Phase!="apply"{t.Fatal("wrong refusal evidence")}
	if records[0].Reason!="reparse_point"&&records[0].Reason!="path_or_handle_validation_failed"{t.Fatal("wrong symlink refusal reason")}
	for _,p:=range []string{target,held}{got,e:=os.ReadFile(p);if e!=nil||string(got)!="abc"{t.Fatal("fixture changed")}}
	for _,name:=range []string{"cleanup-refusals-0.jsonl","cleanup-refusals-1.jsonl"}{
		data,e:=os.ReadFile(filepath.Join(dir,name));if e!=nil||strings.Contains(string(data),plan.token){t.Fatal("token leak or read failure")}
	}
	// Reopen after closing all handles to prove persistence across logger lifetimes.
	a,e=pa2OpenAudit(dir,pa2LogLimit);if e!=nil{t.Fatal(e)}
	if e=a.Record(held,"consent_not_granted_or_expired","consent",time.Now());e!=nil{a.Close();t.Fatal(e)};a.Close()
	if len(pa2AuditRead(t,dir,pa2LogLimit))!=3{t.Fatal("persistent append failed")}
	t.Log("PA2_LOG_01_REAL_REFUSALS_PERSISTED_AND_TOKEN_ABSENT")
}
func TestPA2LogRotationAndLinkRefusal(t *testing.T){
	dir:=pa2TestRoot(t);const limit int64=512
	a,e:=pa2OpenAudit(dir,limit);if e!=nil{t.Fatal(e)}
	path:=filepath.Join(dir,"candidate.tmp")
	for i:=0;i<30;i++{if e=a.Record(path,"win32_32","apply",time.Now());e!=nil{a.Close();t.Fatal(e)}}
	a.Close();rows:=pa2AuditRead(t,dir,limit)
	if len(rows)==0||len(rows)>=30{t.Fatal("rotation not observed")}
	out:=pa2TestRoot(t);target:=pa2Fixture(t,out,"target.tmp")
	other:=pa2TestRoot(t);link:=filepath.Join(other,"cleanup-refusals-0.jsonl")
	if e=os.Link(target,link);e!=nil{t.Fatal(e)}
	if a,e=pa2OpenAudit(other,limit);e==nil{a.Close();t.Fatal("hardlinked log accepted")}
	got,e:=os.ReadFile(target);if e!=nil||string(got)!="abc"{t.Fatal("outside target modified")}
	t.Log("PA2_LOG_01_BOUNDED_ROTATION_AND_HARDLINK_REFUSAL")
}
func TestPA2LogFailureStopsCleanup(t *testing.T){
	root:=pa2TestRoot(t);first:=pa2Fixture(t,root,"a.tmp");second:=pa2Fixture(t,root,"b.tmp")
	plan,e:=pa2PlanTemp(root,time.Now());if e!=nil||len(plan.files)!=2{t.Fatal(plan,e)}
	p,_:=syscall.UTF16PtrFromString(first);h,e:=syscall.CreateFile(p,syscall.GENERIC_READ,0,nil,syscall.OPEN_EXISTING,0,0);if e!=nil{t.Fatal(e)}
	n,b,skip,e:=pa2ApplyTempLogged(plan,time.Now(),func(string,string,string,time.Time)error{return errors.New("simulated audit storage failure")})
	syscall.CloseHandle(h)
	if e==nil||n!=0||b!=0||skip!=1{t.Fatal(n,b,skip,e)}
	if _,e=os.Stat(second);e!=nil{t.Fatal("subsequent file deleted after audit failure")}
	t.Log("PA2_LOG_01_AUDIT_FAILURE_STOPS_FURTHER_DELETION")
}
