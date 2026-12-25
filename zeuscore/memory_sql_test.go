package zeuscore

import (
 "context"
 "database/sql"
 "path/filepath"
 "testing"
 "time"
 _ "modernc.org/sqlite"
)

func TestKnowledgePersistence(t *testing.T){
 ctx:=context.Background()
 path:=filepath.Join(t.TempDir(),"knowledge.db")
 db,err:=sql.Open("sqlite",path);if err!=nil{t.Fatal(err)}
 s:=SQLStore{DB:db}
 if err=s.Init(ctx);err!=nil{db.Close();t.Fatal(err)}
 calls:=0
 research:=func(_ context.Context,q,l string)(Knowledge,error){
 calls++
 return Knowledge{Question:q,Language:l,Answer:"fixture knowledge",Source:"https://example.org/reference",VerifiedAt:time.Now().Add(-time.Second),ExpiresAt:time.Now().Add(time.Hour)},nil
 }
 if _,err=RecallOrResearch(ctx,s,"fixture question","pt",true,research);err!=nil{db.Close();t.Fatal(err)}
 if err=db.Close();err!=nil{t.Fatal(err)}
 db,err=sql.Open("sqlite",path);if err!=nil{t.Fatal(err)};defer db.Close()
 s=SQLStore{DB:db}
 k,err:=RecallOrResearch(ctx,s,"fixture question","pt",false,nil)
 if err!=nil||k.Answer!="fixture knowledge"||calls!=1{t.Fatalf("offline recall: %v %v %d",k,err,calls)}
 var count int
 if err=db.QueryRowContext(ctx,"SELECT count(*) FROM zeus_knowledge_fts WHERE zeus_knowledge_fts MATCH ?","fixture").Scan(&count);err!=nil||count!=1{t.Fatalf("FTS5: %d %v",count,err)}
}
