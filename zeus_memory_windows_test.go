//go:build windows

package main

import (
 "context"
 "errors"
 "os"
 "path/filepath"
 "testing"
 "time"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

func TestZeusSQLiteIntegratedRecall(t *testing.T){
 root:=t.TempDir()
 t.Setenv("LOCALAPPDATA",root)
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Second)
 defer cancel()
 path:=filepath.Join(root,"ZEUVORYX","Assistant","Knowledge","knowledge-v1.db")
 now:=time.Now().UTC()
 k:=zeuscore.Knowledge{Question:"verified fixture",Language:"en",Answer:"fixture answer",Source:"https://example.org/fixture",VerifiedAt:now.Add(-time.Hour),ExpiresAt:now.Add(time.Hour)}
 db,err:=zeuscore.OpenLocalMemory(ctx,0)
 if err!=nil{t.Fatal(err)}
 if err=db.Save(ctx,k);err!=nil{db.Close();t.Fatal(err)}
 if err=db.Close();err!=nil{t.Fatal(err)}
 if _,err=os.Stat(path);err!=nil{t.Fatal(err)}
 store:=&zeusLazyMemory{}
 defer store.Close()
 b:=newZeusBridgeWithMemory(ctx,nil,zeuscore.AsyncOptions{},store)
 defer b.Close()
 req:=zeuscore.Request{Kind:"knowledge",Question:k.Question,Language:k.Language}
 if _,err=b.Submit(req);!errors.Is(err,zeuscore.ErrKnowledgeUnavailable){t.Fatalf("unknown resources: %v",err)}
 b.UpdateResources(zeuscore.Resources{Known:true,Total:4<<30,Available:2<<30})
 b.SetSecurityActive(true)
 if _,err=b.Submit(req);!errors.Is(err,zeuscore.ErrKnowledgeUnavailable){t.Fatalf("security admission: %v",err)}
 b.SetSecurityActive(false)
 id,err:=b.Submit(req)
 if err!=nil{t.Fatal(err)}
 ticker:=time.NewTicker(10*time.Millisecond)
 defer ticker.Stop()
 for {
  r:=b.Poll(id)
  if r.State==zeuscore.AsyncStateCompleted{
   if r.Text!=k.Answer||r.Source!=k.Source{t.Fatalf("unexpected recall: %+v",r)}
   break
  }
  if r.State!=zeuscore.AsyncStatePending{t.Fatalf("recall failed: %+v",r)}
  select{case <-ctx.Done():t.Fatal(ctx.Err());case <-ticker.C:}
 }
 if err=store.Save(ctx,k);!errors.Is(err,zeuscore.ErrKnowledgeUnavailable){t.Fatalf("unexpected write: %v",err)}
 b.Close()
 if err=store.Close();err!=nil{t.Fatal(err)}
 if _,_,err=store.Lookup(ctx,k.Question,k.Language);!errors.Is(err,zeuscore.ErrKnowledgeUnavailable){t.Fatalf("closed store: %v",err)}
}

func TestZeusSQLiteLazyCancellationAndUnavailable(t *testing.T){
 root:=t.TempDir()
 t.Setenv("LOCALAPPDATA",root)
 m:=&zeusLazyMemory{}
 defer m.Close()
 ctx,cancel:=context.WithCancel(context.Background())
 cancel()
 if _,_,err:=m.Lookup(ctx,"q","pt");!errors.Is(err,context.Canceled){t.Fatal(err)}
 if _,err:=os.Stat(filepath.Join(root,"ZEUVORYX"));!os.IsNotExist(err){t.Fatalf("cancelled lookup created storage: %v",err)}
 t.Setenv("LOCALAPPDATA","")
 if _,_,err:=m.Lookup(context.Background(),"q","pt");!errors.Is(err,zeuscore.ErrKnowledgeUnavailable){t.Fatalf("missing root: %v",err)}
}

func TestZeusSQLiteCorruptDatabase(t *testing.T){
 root:=t.TempDir()
 t.Setenv("LOCALAPPDATA",root)
 dir:=filepath.Join(root,"ZEUVORYX","Assistant","Knowledge")
 if err:=os.MkdirAll(dir,0700);err!=nil{t.Fatal(err)}
 path:=filepath.Join(dir,"knowledge-v1.db")
 original:=[]byte("not a sqlite database")
 if err:=os.WriteFile(path,original,0600);err!=nil{t.Fatal(err)}
 m:=&zeusLazyMemory{}
 defer m.Close()
 ctx,cancel:=context.WithTimeout(context.Background(),5*time.Second)
 defer cancel()
 if _,_,err:=m.Lookup(ctx,"q","pt");err==nil{t.Fatal("corrupt database accepted")}
 got,err:=os.ReadFile(path)
 if err!=nil||string(got)!=string(original){t.Fatalf("corrupt database modified: %v",err)}
}
