package zeuscore

import (
 "context"
 "database/sql"
 "path/filepath"
 "testing"
 "time"
 _ "modernc.org/sqlite"
)

func TestKnowledgeCompact(t *testing.T){
 ctx:=context.Background()
 db,err:=sql.Open("sqlite",filepath.Join(t.TempDir(),"knowledge.db"));if err!=nil{t.Fatal(err)}
 defer db.Close()
 db.SetMaxOpenConns(1)
 s:=SQLStore{DB:db}
 if err=s.Init(ctx);err!=nil{t.Fatal(err)}
 now:=time.Now().Truncate(time.Second)
 k:=Knowledge{Question:"criptografia",Language:"pt",Answer:"fixture conhecimento",Source:"https://example.org",VerifiedAt:now.Add(-time.Minute),ExpiresAt:now.Add(time.Hour)}
 if err=s.Save(ctx,k);err!=nil{t.Fatal(err)}
 if err=s.Compact(ctx);err!=nil{t.Fatal(err)}
 got,found,err:=s.Lookup(ctx,k.Question,k.Language)
 if err!=nil||!found||got.Question!=k.Question||got.Language!=k.Language||got.Answer!=k.Answer||got.Source!=k.Source||!got.VerifiedAt.Equal(k.VerifiedAt)||!got.ExpiresAt.Equal(k.ExpiresAt){t.Fatalf("knowledge changed: %+v %v",got,err)}
 rows,err:=s.Search(ctx,"criptografia","pt")
 if err!=nil||len(rows)!=1||rows[0].Answer!=k.Answer{t.Fatalf("search changed: %+v %v",rows,err)}
 var integrity string
 if err=db.QueryRowContext(ctx,"PRAGMA integrity_check").Scan(&integrity);err!=nil||integrity!="ok"{t.Fatalf("integrity: %s %v",integrity,err)}
}
