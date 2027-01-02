package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTempCleanup(t *testing.T) {
	d:=t.TempDir()
	old,fresh,keep:=filepath.Join(d,"old.tmp"),filepath.Join(d,"fresh.tmp"),filepath.Join(d,"keep.txt")
	for _,p:=range []string{old,fresh,keep}{if e:=os.WriteFile(p,[]byte("abc"),0600);e!=nil{t.Fatal(e)}}
	past:=time.Now().Add(-8*24*time.Hour)
	if e:=os.Chtimes(old,past,past);e!=nil{t.Fatal(e)}
	p,e:=planTemp(d,time.Now());if e!=nil||len(p)!=1{t.Fatal(p,e)}
	n,b,skip:=cleanTemp(p)
	if n!=0||b!=0||skip!=1{t.Fatal(n,b,skip)}
	for _,v:=range []string{old,fresh,keep}{if data,e:=os.ReadFile(v);e!=nil||string(data)!="abc"{t.Fatal("legacy cleanup changed fixture",v,e)}}
}

func TestDeleteQuarantine(t *testing.T) {
	d:=t.TempDir();id:=strings.Repeat("a",32)
	meta,bin:=filepath.Join(d,id+".json"),filepath.Join(d,id+".bin")
	if e:=os.WriteFile(meta,[]byte("{\"id\":\""+id+"\"}"),0600);e!=nil{t.Fatal(e)}
	if e:=os.WriteFile(bin,[]byte("test"),0600);e!=nil{t.Fatal(e)}
	for _,target:=range []string{"../bad",id}{if e:=deleteIsolated(d,target);e==nil{t.Fatal("unguarded delete accepted",target)}}
	for _,p:=range []string{meta,bin}{if _,e:=os.Stat(p);e!=nil{t.Fatal("unguarded delete changed fixture",p,e)}}
}
