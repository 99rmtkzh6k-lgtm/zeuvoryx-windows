package zeuscore

import (
 "context"
 "strings"
 "testing"
)

func TestVerifiedCapitalCatalog(t *testing.T){
 // Expected answers independently enumerated from the source table.
 cases:=[]struct{subject,want string}{
  {"acre","Rio Branco"},
  {"alagoas","Maceió"},
  {"amapa","Macapá"},
  {"amazonas","Manaus"},
  {"bahia","Salvador"},
  {"ceara","Fortaleza"},
  {"distrito federal","Brasília"},
  {"espirito santo","Vitória"},
  {"goias","Goiânia"},
  {"maranhao","São Luís"},
  {"mato grosso","Cuiabá"},
  {"mato grosso do sul","Campo Grande"},
  {"minas gerais","Belo Horizonte"},
  {"para","Belém"},
  {"paraiba","João Pessoa"},
  {"parana","Curitiba"},
  {"pernambuco","Recife"},
  {"piaui","Teresina"},
  {"rio de janeiro","Rio de Janeiro"},
  {"rio grande do norte","Natal"},
  {"rio grande do sul","Porto Alegre"},
  {"rondonia","Porto Velho"},
  {"roraima","Boa Vista"},
  {"santa catarina","Florianópolis"},
  {"sao paulo","São Paulo"},
  {"sergipe","Aracaju"},
  {"tocantins","Palmas"},
  {"brasil","Brasília"},
 }
 if len(verifiedCapitals)!=28{t.Fatalf("catalog size %d",len(verifiedCapitals))}
 for _,c:=range cases{
  for _,q:=range []struct{language,question string}{
   {"pt","Qual é a capital de "+c.subject+"?"},
   {"en","What is the capital of "+c.subject+"?"},
   {"es","¿Cuál es la capital de "+c.subject+"?"},
  }{
   t.Run(q.language+"/"+c.subject,func(t *testing.T){
    called:=false
    infer:=func(context.Context,string,string)(string,error){called=true;return "incorrect generated answer",nil}
    got,err:=Dispatch(context.Background(),Request{Kind:"conversation",Language:q.language,Question:q.question},nil,infer)
    if err!=nil||got.Text!=c.want||got.Source!=verifiedCapitalSource||called{t.Fatalf("got %+v %v called=%t",got,err,called)}
   })
  }
 }
}

func TestVerifiedFactRegressionAndAbstention(t *testing.T){
 for _,c:=range []struct{language,question,want string}{
  {"pt","Responda em português, em uma frase curta: qual é a capital do Brasil?","Brasília"},
  {"en","What is the capital of Brazil?","Brasília"},
  {"es","¿Cuál es la capital de Ceará?","Fortaleza"},
  {"pt","Qual é a capital do estado de Goiás?","Goiânia"},
 }{
  got,ok:=VerifiedFactAnswer(c.question,c.language)
  if !ok||got.Text!=c.want||got.Source!=verifiedCapitalSource{t.Fatalf("%+v",got)}
 }
 controller:=&Controller{}
 controller.Update(Resources{Known:true,Total:8*GiB,Available:4*GiB})
 calls:=0
 infer:=func(context.Context,string,string)(string,error){calls++;return "creative response",nil}
 for _,q:=range []string{"Qual é a capital da França?","Qual é a capital do estado de Brasil?","Qual é a capital de Atlantis?","Qual é a capital de Brasil e França?"}{
  got,err:=Dispatch(context.Background(),Request{Kind:"conversation",Language:"pt",Question:q},controller,infer)
  if err!=nil||got.Source!="offline-knowledge-unavailable"||!strings.Contains(got.Text,"Não tenho"){t.Fatalf("%q: %+v %v",q,got,err)}
 }
 if calls!=0{t.Fatal("unverified capital request invoked model")}
 for _,q:=range []string{"Qual é a capital do Brasil? Como abro o scanner?","O Defender detectou ameaças; qual é a capital do Brasil?","Escreva uma saudação."}{
  if _,ok:=VerifiedFactAnswer(q,"pt");ok{t.Fatalf("consumed mixed or unrelated question: %q",q)}
 }
 got,err:=Dispatch(context.Background(),Request{Kind:"conversation",Language:"pt",Question:"Escreva uma saudação."},controller,infer)
 if err!=nil||got.Source!="unverified-local-generation"||calls!=1{t.Fatalf("generation: %+v %v",got,err)}
 // Explicit fact mode never guesses, even outside the catalog grammar.
 got,err=Dispatch(context.Background(),Request{Kind:"fact",Language:"pt",Question:"Quem inventou essa coisa?"},controller,infer)
 if err!=nil||got.Source!="offline-knowledge-unavailable"||calls!=1{t.Fatalf("fact mode: %+v %v",got,err)}
}
