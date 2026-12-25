package zeuscore

import (
 "context"
 "database/sql"
 "path/filepath"
 "testing"
 "time"
)

func TestKnowledgeSearch(t *testing.T){
 ctx:=context.Background()
 db,err:=sql.Open("sqlite",filepath.Join(t.TempDir(),"search.db"));if err!=nil{t.Fatal(err)};defer db.Close()
 s:=SQLStore{DB:db};if err=s.Init(ctx);err!=nil{t.Fatal(err)}
 now:=time.Now()
 for _,k:=range []Knowledge{
 {Question:"Como funciona a criptografia?",Language:"pt",Answer:"Criptografia protege dados.",Source:"https://example.org/pt",VerifiedAt:now.Add(-time.Minute),ExpiresAt:now.Add(time.Hour)},
 {Question:"How does encryption work?",Language:"en",Answer:"Criptografia is encryption.",Source:"https://example.org/en",VerifiedAt:now.Add(-time.Minute),ExpiresAt:now.Add(time.Hour)},
 {Question:"Criptografia antiga",Language:"pt",Answer:"Historical fixture",Source:"https://example.org/old",VerifiedAt:now.Add(-time.Minute),ExpiresAt:now.Add(time.Hour)},
 }{if err=s.Save(ctx,k);err!=nil{t.Fatal(err)}}
 if _,err=db.ExecContext(ctx,"UPDATE zeus_knowledge SET expires=? WHERE question=?",now.Add(-time.Second).Unix(),"Criptografia antiga");err!=nil{t.Fatal(err)}
 results,err:=s.Search(ctx,"Explique criptografia","pt")
 if err!=nil||len(results)!=1||results[0].Source!="https://example.org/pt"{t.Fatalf("search: %+v %v",results,err)}
 results,err=s.Search(ctx,"zzzinexistente","pt");if err!=nil||len(results)!=0{t.Fatalf("unknown: %+v %v",results,err)}
}
