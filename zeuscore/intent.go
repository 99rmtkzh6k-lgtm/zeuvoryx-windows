package zeuscore

import (
 "strings"
 "unicode"
)

func normalizedWords(s string) string {
 s=strings.NewReplacer("á","a","à","a","ã","a","â","a","é","e","ê","e","í","i","ó","o","ô","o","õ","o","ú","u","ç","c","ñ","n").Replace(strings.ToLower(s))
 return " "+strings.Join(strings.FieldsFunc(s,func(r rune)bool{return !unicode.IsLetter(r)&&!unicode.IsDigit(r)})," ")+" "
}

// ClassifySupport recognizes supported topics only. Multiple matches require
// clarification; unknown questions must not be treated as verified facts.
func ClassifySupport(question string)(SupportTopic,bool){
 if len(question)==0||len(question)>8192{return "",false}
 q:=normalizedWords(question)
 rules:=[]struct{topic SupportTopic; terms []string}{
 {"defender",[]string{"substitui","substituir","replace","replaces","sustituye","sustituir"}},
 {"protections",[]string{"firewall","smartscreen","desativar","disable","desactivar","exclusao","exclusions","exclusiones"}},
 {"quarantine",[]string{"quarentena","quarantine","cuarentena"}},
 {"completion",[]string{"cancelada","cancelado","cancelled","canceled","interrompida","partial","parcial"}},
 {"telemetry",[]string{"livre de virus","zero threats","ausencia de ameacas","ausencia de amenazas","sem malware","no malware"}},
 {"scope",[]string{"escopo","scope","alcance","varredura rapida","quick scan","analisis rapido"}},
 {"receipts",[]string{"clamav","recibos","receipts","evidencias independentes","independent evidence"}},
 {"eco",[]string{"eco","4 gb","4gb"}},
 }
 var found SupportTopic
 for _,rule:=range rules {
  for _,term:=range rule.terms {
   if strings.Contains(q," "+term+" ") {
    if found!=""&&found!=rule.topic{return "",false}
    found=rule.topic;break
   }
  }
 }
 return found,found!=""
}
