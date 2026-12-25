package zeuscore

import (
 "context"
 "database/sql"
 "time"
)

// SQLStore uses a caller-owned SQLite connection with FTS5 enabled.
type SQLStore struct { DB *sql.DB }

func(s SQLStore) Init(ctx context.Context) error {
 tx,err:=s.DB.BeginTx(ctx,nil);if err!=nil{return err};defer tx.Rollback()
 for _,q:=range []string{
 "CREATE TABLE IF NOT EXISTS zeus_knowledge (question TEXT NOT NULL, language TEXT NOT NULL, answer TEXT NOT NULL, source TEXT NOT NULL, verified INTEGER NOT NULL, expires INTEGER NOT NULL, PRIMARY KEY(question,language))",
 "CREATE VIRTUAL TABLE IF NOT EXISTS zeus_knowledge_fts USING fts5(question,language UNINDEXED,answer, tokenize='unicode61')",
 } {if _,err=tx.ExecContext(ctx,q);err!=nil{return err}}
 return tx.Commit()
}

func(s SQLStore) Lookup(ctx context.Context,q,lang string)(Knowledge,bool,error){
 k:=Knowledge{Question:q,Language:lang};var v,e int64
 err:=s.DB.QueryRowContext(ctx,"SELECT answer,source,verified,expires FROM zeus_knowledge WHERE question=? AND language=?",q,lang).Scan(&k.Answer,&k.Source,&v,&e)
 if err==sql.ErrNoRows{return Knowledge{},false,nil};if err!=nil{return Knowledge{},false,err}
 k.VerifiedAt=time.Unix(v,0);k.ExpiresAt=time.Unix(e,0)
 return k,true,nil
}

func(s SQLStore) Save(ctx context.Context,k Knowledge)error{
 if !validKnowledge(k,k.Question,k.Language,time.Now()){return ErrKnowledgeUnavailable}
 tx,err:=s.DB.BeginTx(ctx,nil);if err!=nil{return err};defer tx.Rollback()
 if _,err=tx.ExecContext(ctx,"INSERT INTO zeus_knowledge(question,language,answer,source,verified,expires) VALUES(?,?,?,?,?,?) ON CONFLICT(question,language) DO UPDATE SET answer=excluded.answer,source=excluded.source,verified=excluded.verified,expires=excluded.expires",k.Question,k.Language,k.Answer,k.Source,k.VerifiedAt.Unix(),k.ExpiresAt.Unix());err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"DELETE FROM zeus_knowledge_fts WHERE question=? AND language=?",k.Question,k.Language);err!=nil{return err}
 if _,err=tx.ExecContext(ctx,"INSERT INTO zeus_knowledge_fts(question,language,answer) VALUES(?,?,?)",k.Question,k.Language,k.Answer);err!=nil{return err}
 return tx.Commit()
}
