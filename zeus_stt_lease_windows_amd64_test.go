//go:build windows && amd64

package main

import (
 "context"
 "os"
 "path/filepath"
 "testing"
 "time"

 "github.com/zeuvoryx/zeuvoryx/lab/as01b_stt"
)

func TestZeusSTTUnprotectedLAB(t *testing.T){
 root,digest:=os.Getenv("ZEUS_STT_PROTECTED_LAB"),os.Getenv("ZEUS_STT_WORKER_DIGEST_LAB")
 if root==""{t.Skip("STT protected LAB staging not configured")}
 l,e:=zeusAcquireSTTLeaseLAB(context.Background(),root,digest)
 if e==nil{l.Close();t.Fatal("writable runtime accepted")}
 t.Log("STT_WRITABLE_ROOT=DENIED")
}

func TestZeusSTTProtectedLAB(t *testing.T){
 root,digest:=os.Getenv("ZEUS_STT_PROTECTED_LAB"),os.Getenv("ZEUS_STT_WORKER_DIGEST_LAB")
 if root==""{t.Skip("STT protected LAB staging not configured")}
 ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
 bad,e:=zeusAcquireSTTLeaseLAB(ctx,root,"0000000000000000000000000000000000000000000000000000000000000000")
 if e==nil{bad.Close();t.Fatal("wrong worker digest accepted")}
 l,e:=zeusAcquireSTTLeaseLAB(ctx,root,digest);if e!=nil{t.Fatal(e)}
 defer l.Close()
 if len(l.files)!=49{t.Fatal("STT inventory lease count differs")}
 exe:=filepath.Join(root,"ZeusSTT.exe")
 if f,e:=os.OpenFile(exe,os.O_WRONLY,0);e==nil{f.Close();t.Fatal("write permitted while leased")}
 if e:=os.Rename(exe,exe+".renamed");e==nil{t.Fatal("rename permitted while leased")}
 for _,language:=range []string{"pt","en","es"}{
  reply,e:=stt.RunWorker(ctx,exe,root,language,true,make([]byte,stt.Rate*2))
  if e!=nil||reply.Status!="silence"||reply.Text!=""{t.Fatalf("leased worker %s: %+v %v",language,reply,e)}
 }
 if e:=l.Close();e!=nil{t.Fatal(e)}
 t.Log("STT_49_FILES_LEASED; WORKER_DIGEST_REJECTED; WRITE_RENAME_DENIED; PT_EN_ES_SILENCE_PASS")
}
