package zeuscore

import (
 "context"
 "strings"
 "time"
 "unicode"
)

// Search returns candidates, not verified answers to a new question.
// The caller must assess relevance before using any candidate.
func(s SQLStore) Search(ctx context.Context,question,language string)([]Knowledge,error){
 if len(question)>8192||(language!="pt"&&language!="en"&&language!="es"){return nil,ErrKnowledgeUnavailable}
 words:=strings.FieldsFunc(strings.ToLower(question),func(r rune)bool{return !unicode.IsLetter(r)&&!unicode.IsDigit(r)})
 terms:=make([]string,0,16)
 for _,w:=range words{if len([]rune(w))<3{continue};terms=append(terms,"\""+w+"\"");if len(terms)==16{break}}
 if len(terms)==0{return nil,nil}
 rows,err:=s.DB.QueryContext(ctx,"SELECT k.question,k.language,k.answer,k.source,k.verified,k.expires FROM zeus_knowledge_fts JOIN zeus_knowledge k ON k.question=zeus_knowledge_fts.question AND k.language=zeus_knowledge_fts.language WHERE zeus_knowledge_fts MATCH ? AND k.language=? AND k.expires>? ORDER BY bm25(zeus_knowledge_fts) LIMIT 5",strings.Join(terms," OR "),language,time.Now().Unix())
 if err!=nil{return nil,err};defer rows.Close()
 var result []Knowledge
 for rows.Next(){var k Knowledge;var v,e int64;if err=rows.Scan(&k.Question,&k.Language,&k.Answer,&k.Source,&v,&e);err!=nil{return nil,err};k.VerifiedAt=time.Unix(v,0);k.ExpiresAt=time.Unix(e,0);if validKnowledge(k,k.Question,k.Language,time.Now()){result=append(result,k)}}
 return result,rows.Err()
}
