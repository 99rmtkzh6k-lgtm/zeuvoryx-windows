package zeuscore

import (
 "strings"
 "unicode/utf8"
)

// Source: IBGE, Limite dos Estados do Brasil (national capital and all 27
// federative units). Reviewed 2026-12-26. The static catalog is release-owned;
// the language model and mutable memory cannot change it.
const verifiedCapitalSource = "https://www.ibge.gov.br/biblioteca/visualizacao/livros/liv64824_transparencia_mapa_limite_uf.pdf"

var verifiedCapitals = map[string]string{
 "acre":"Rio Branco",
 "alagoas":"Maceió",
 "amapa":"Macapá",
 "amazonas":"Manaus",
 "bahia":"Salvador",
 "ceara":"Fortaleza",
 "distrito federal":"Brasília",
 "espirito santo":"Vitória",
 "goias":"Goiânia",
 "maranhao":"São Luís",
 "mato grosso":"Cuiabá",
 "mato grosso do sul":"Campo Grande",
 "minas gerais":"Belo Horizonte",
 "para":"Belém",
 "paraiba":"João Pessoa",
 "parana":"Curitiba",
 "pernambuco":"Recife",
 "piaui":"Teresina",
 "rio de janeiro":"Rio de Janeiro",
 "rio grande do norte":"Natal",
 "rio grande do sul":"Porto Alegre",
 "rondonia":"Porto Velho",
 "roraima":"Boa Vista",
 "santa catarina":"Florianópolis",
 "sao paulo":"São Paulo",
 "sergipe":"Aracaju",
 "tocantins":"Palmas",
 "brasil":"Brasília",
}

// capitalSubject recognizes a deliberately narrow, whole-question grammar.
// A recognized but absent subject must abstain, not fall through to inference.
// Other questions retain their prior intent and unverified generation label.
func capitalSubject(question,language string)(string,bool){
 if len(question)==0||len(question)>1000||!utf8.ValidString(question){return "",false}
 // Do not consume mixed requests or embedded follow-up instructions.
 raw:=strings.TrimSpace(question)
 if strings.ContainsAny(strings.TrimRight(raw,"?."),"?;!\n\r"){return "",false}
 q:=strings.TrimSpace(normalizedWords(raw))
 var prefixes []string
 switch language{
 case "pt":
  // Optional natural-language response-format preamble.
  for _,p:=range []string{"responda em portugues em uma frase curta ","responda em portugues ","responda em uma frase curta "}{
   if strings.HasPrefix(q,p){q=strings.TrimPrefix(q,p);break}
  }
  prefixes=[]string{"qual e a capital do estado de ","qual e a capital do estado do ","qual e a capital do estado da ","qual a capital do estado de ","qual e a capital de ","qual e a capital do ","qual e a capital da ","qual a capital de ","qual a capital do ","qual a capital da "}
 case "en":
  prefixes=[]string{"what is the capital of the state of ","what is the capital of ","what s the capital of ","capital of "}
 case "es":
  prefixes=[]string{"cual es la capital del estado de ","cual es la capital de ","cual es la capital del ","capital de "}
 default:
  return "",false
 }
 for _,p:=range prefixes{
  if strings.HasPrefix(q,p){
   subject:=strings.TrimSpace(strings.TrimPrefix(q,p))
   if subject=="brazil"{subject="brasil"}
   if subject=="brasil"&&(strings.Contains(p,"estado")||strings.Contains(p,"state of")){return "",true}
   return subject,true
  }
 }
 return "",false
}

func verifiedAbstention(language string)Response{
 var text string
 switch language{
 case "en":text="I do not have a verified offline answer to that question."
 case "es":text="No tengo una respuesta verificada sin conexión para esa pregunta."
 default:text="Não tenho uma resposta offline verificada para essa pergunta."
 }
 return Response{Text:text,Source:"offline-knowledge-unavailable"}
}

// VerifiedFactAnswer exposes only release-owned catalog data. The bool means
// that the question belongs to the supported factual grammar, not that a
// verified answer was found. An unknown subject produces explicit abstention.
func VerifiedFactAnswer(question,language string)(Response,bool){
 subject,recognized:=capitalSubject(question,language)
 if !recognized{return Response{},false}
 capital,ok:=verifiedCapitals[subject]
 if !ok{return verifiedAbstention(language),true}
 return Response{Text:capital,Source:verifiedCapitalSource},true
}

// RouteVerifiedRequest is pure, bounded, and safe before model admission.
// Explicit product facts, arithmetic and memory requests retain their routes.
func RouteVerifiedRequest(req Request)Request{
 if req.Kind=="conversation"{
  if _,ok:=capitalSubject(req.Question,req.Language);ok{req.Kind="fact"}
 }
 return req
}
