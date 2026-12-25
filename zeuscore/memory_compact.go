package zeuscore

import "context"

// Compact reclaims unused database pages without deleting knowledge rows.
// Caller must serialize maintenance against writes and ensure sufficient disk space.
func(s SQLStore) Compact(ctx context.Context)error{
 if s.DB==nil{return ErrKnowledgeUnavailable}
 if _,err:=s.DB.ExecContext(ctx,"INSERT INTO zeus_knowledge_fts(zeus_knowledge_fts) VALUES('optimize')");err!=nil{return err}
 if _,err:=s.DB.ExecContext(ctx,"VACUUM");err!=nil{return err}
 _,err:=s.DB.ExecContext(ctx,"PRAGMA optimize")
 return err
}
