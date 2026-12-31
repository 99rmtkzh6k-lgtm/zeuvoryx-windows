package main

import (
 "bufio"
 "unicode/utf8"
 "bytes"
 "encoding/json"
 "fmt"
 "html/template"
 "io"
 "os"
 "path/filepath"
 "sync"
)

// Validate the complete temporary JSON before publishing it. Stream tokens to
// avoid loading the entire report into memory; reject trailing JSON values.
func validateReportJSON315(path string) error {
 f,e:=os.Open(path);if e!=nil{return e}
 defer f.Close()
 // The decoder silently substitutes U+FFFD for malformed UTF-8.
 r:=bufio.NewReader(f)
 for {
  ch,n,err:=r.ReadRune()
  if err==io.EOF {break}
  if err!=nil {return err}
  if ch==utf8.RuneError && n==1 {return fmt.Errorf("Relatório com UTF-8 inválido")}
 }
 if _,e=f.Seek(0,io.SeekStart);e!=nil{return e}
 d:=json.NewDecoder(f);d.UseNumber()
 first,e:=d.Token();if e!=nil{return fmt.Errorf("Relatório JSON inválido: %w",e)}
 depth:=0
 if delim,ok:=first.(json.Delim);ok&&(delim=='{'||delim=='['){depth=1}
 for depth>0{
  token,e:=d.Token();if e!=nil{return fmt.Errorf("Relatório JSON inválido: %w",e)}
  if delim,ok:=token.(json.Delim);ok{
   switch delim{case '{','[':depth++;if depth>10000{return fmt.Errorf("Relatório excede a profundidade do leitor JSON")};case '}',']':depth--}
  }
 }
 if _,e=d.Token();e!=io.EOF{
  if e==nil{return fmt.Errorf("Relatório contém mais de um valor JSON")}
  return fmt.Errorf("Dados extras no relatório JSON: %w",e)
 }
 return nil
}

// Save to a unique real file. No partial file survives a failed write.
func writeReport315(dir,prefix string,write func(io.Writer)error)(string,error){return writeReportExt315(dir,prefix,".json",write)}
func writeReportExt315(dir,prefix,ext string,write func(io.Writer)error)(string,error){
 if ext!=".json"&&ext!=".html"{return "",fmt.Errorf("Invalid report extension")}
 if e:=os.MkdirAll(dir,0700);e!=nil{return "",e}
 f,e:=os.CreateTemp(dir,prefix+"-*"+ext+".tmp");if e!=nil{return "",e}
 temp:=f.Name();name:=temp[:len(temp)-len(".tmp")];ok:=false
 defer func(){if !ok{_ = f.Close();_ = os.Remove(temp)}}()
 if e=write(f);e!=nil{return "",e}
 if e=f.Sync();e!=nil{return "",e}
 if e=f.Close();e!=nil{return "",e}
 if ext==".json"{if e=validateReportJSON315(temp);e!=nil{return "",e}}
 st,e:=os.Stat(temp);if e!=nil{return "",e};if !st.Mode().IsRegular()||st.Size()==0{return "",fmt.Errorf("Relatório vazio ou inválido")}
 // Publish only after the full write is closed and synced; interrupted writes
 // leave a .tmp, never a misleading completed .json. Same-directory rename.
 if _,e=os.Lstat(name);!os.IsNotExist(e){return "",fmt.Errorf("Destino de relatório já existe ou não pôde ser verificado")}
 if e=os.Rename(temp,name);e!=nil{return "",e}
 ok=true
 return name,nil
}
var transfer315 struct{sync.Mutex;path string;info os.FileInfo}
func saveReport315(prefix string,write func(io.Writer)error)(string,error){
 home,e:=os.UserHomeDir();if e!=nil{return "",e}
 path,e:=writeReport315(filepath.Join(home,"ZEUVORYX-Relatorios"),prefix,write);if e!=nil{return "",e}
 st,e:=os.Lstat(path);if e!=nil{return "",e}
 transfer315.Lock();transfer315.path=path;transfer315.info=st;transfer315.Unlock()
 return path,nil
}
func jsonReport315(prefix string,v any)(string,error){return saveReport315(prefix,func(w io.Writer)error{return json.NewEncoder(w).Encode(v)})}
func lastReport315()(string,error){
 transfer315.Lock();defer transfer315.Unlock()
 if transfer315.path==""||transfer315.info==nil{return "",fmt.Errorf("Salve um relatório primeiro")}
 st,e:=os.Lstat(transfer315.path);if e!=nil{return "",e}
 if !st.Mode().IsRegular()||!os.SameFile(st,transfer315.info)||st.Size()!=transfer315.info.Size()||!st.ModTime().Equal(transfer315.info.ModTime()){return "",fmt.Errorf("O arquivo foi alterado; salve novamente")}
 return transfer315.path,nil
}

// Automatic recovery uses separate files; it never changes the manual transfer selection.
func writeAutoReport315(dir,prefix string,v any)(string,error){
 return writeReport315(dir,prefix,func(w io.Writer)error{return json.NewEncoder(w).Encode(v)})
}

const maxReportText315=2<<20
// Do not truncate JSON or silently change evidence. Large reports remain files.
func formatRawReportText315(data []byte)(string,error){
 if len(data)>maxReportText315{return "",fmt.Errorf("Relatório grande demais para a caixa de texto; use Salvar arquivo JSON")}
 if !utf8.Valid(data)||!json.Valid(data){return "",fmt.Errorf("Relatório JSON inválido")}
 var out bytes.Buffer
 if e:=json.Indent(&out,data,"","  ");e!=nil{return "",e}
 if out.Len()>maxReportText315{return "",fmt.Errorf("Relatório grande demais para a caixa de texto; use Salvar arquivo JSON")}
 return out.String(),nil
}
func formatReportText315(v any)(string,error){
 b,e:=json.Marshal(v);if e!=nil{return "",e};return formatRawReportText315(b)
}
func readLastReportText315()(string,error){
 path,e:=lastReport315();if e!=nil{return "",e}
 f,e:=os.Open(path);if e!=nil{return "",e};defer f.Close()
 b,e:=io.ReadAll(io.LimitReader(f,maxReportText315+1));if e!=nil{return "",e}
 return formatRawReportText315(b)
}

var htmlReportTemplate315=template.Must(template.New("report").Parse(`<!doctype html><html lang="pt-BR"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>ZEUVORYX LAB — Relatório</title><style>body{font:16px system-ui;margin:2rem auto;max-width:1000px;padding:0 1rem;color:#182438}pre{white-space:pre-wrap;overflow-wrap:anywhere;background:#f0f3f7;padding:1rem;border-radius:8px}dl{display:grid;grid-template-columns:max-content 1fr;gap:8px}dt{font-weight:bold}</style><h1>ZEUVORYX LAB — Relatório local</h1><p>Scanner sob demanda. Sem bloqueio preventivo. Resultados parciais não comprovam ausência de ameaças.</p><h2>ZEUVORYX — recibo da varredura própria</h2><dl>{{range .Summary}}<dt>{{.Name}}</dt><dd>{{.Value}}</dd>{{end}}</dl><h2>Cobertura comportamental (Sysmon)</h2><dl>{{range .Behavior}}<dt>{{.Name}}</dt><dd>{{.Value}}</dd>{{end}}</dl><h2>Microsoft Defender — evidência de consulta ao Windows</h2><p>Consulta de estado não comprova varredura do Defender nem ausência de ameaças.</p><dl>{{range .Windows}}<dt>{{.Name}}</dt><dd>{{.Value}}</dd>{{end}}</dl>{{if not .Signature}}<h2>ClamAV — sem recibo de varredura disponível</h2><p>Consulte o estado da etapa de assinaturas; ausência de recibo não significa ausência de ameaças.</p>{{end}}{{range .Signature}}<h2>ClamAV — recibo independente</h2><dl>{{range .}}<dt>{{.Name}}</dt><dd>{{.Value}}</dd>{{end}}</dl>{{end}}<h2>Dados completos (findings, skipped_details e demais evidências)</h2><pre>{{.JSON}}</pre></html>`))
// JSON null is retained in the full evidence; the HTML summary names its meaning.
func reportValue315(v any) string {
 if v == nil { return "Desconhecido / não informado" }
 return fmt.Sprint(v)
}
func writeHTMLReport315(dir,prefix string,v any)(string,error){
 var buf bytes.Buffer;enc:=json.NewEncoder(&buf);enc.SetEscapeHTML(false);enc.SetIndent("","  ");if e:=enc.Encode(v);e!=nil{return "",e};raw:=buf.Bytes()
 var fields map[string]any;dec:=json.NewDecoder(bytes.NewReader(raw));dec.UseNumber();if e:=dec.Decode(&fields);e!=nil{return "",e}
 type pair struct{Name,Value string}
 data:=struct{Summary []pair;Behavior []pair;Windows []pair;Signature [][]pair;JSON string}{JSON:string(raw)}
 for _,k:=range []string{"scan_id","started","finished","partial","file_scan_execution","file_coverage","file_coverage_accounting","files","skipped","error_count","scanner_duration_ms","duration_ms","files_per_second","mb_per_second","ioc_matches","heuristic_alerts","eicar_tests","signature_state","signature_duration_ms"}{if value,ok:=fields[k];ok{data.Summary=append(data.Summary,pair{k,reportValue315(value)})}}
 for _,k:=range []string{"behavior_coverage","behavior_problem"}{if value,ok:=fields[k];ok{data.Behavior=append(data.Behavior,pair{k,reportValue315(value)})}}
 if len(data.Behavior)==0{data.Behavior=append(data.Behavior,pair{"estado","Sem evidência comportamental registrada"})}
 for _,k:=range []string{"windows_local_314","windows_problem_314"}{if value,ok:=fields[k];ok{b,e:=json.Marshal(value);if e!=nil{return "",e};data.Windows=append(data.Windows,pair{k,string(b)})}}
 if len(data.Windows)==0{data.Windows=append(data.Windows,pair{"estado","Sem evidência de consulta disponível"})}
 if reports,ok:=fields["signature_reports"].([]any);ok{
  for _,item:=range reports{
   q,ok:=item.(map[string]any);if !ok{continue}
   var receipt []pair
   for _,k:=range []string{"root","roots","engine_database_version","database_status","scanned_files","engine_reported_infected_files","known_signatures","engine_reported_errors","engine_duration_seconds","native_summary_present","partial","status","coverage_note","unavailable_roots","problem"}{
    if value,ok:=q[k];ok{receipt=append(receipt,pair{k,reportValue315(value)})}
   }
   if evidence,ok:=q["evidence_315"].(map[string]any);ok{
    for _,k:=range []string{"signature_records","heuristic_or_limit_records","test_records","unclassified_records","error_count_known","summary_usable","coverage_complete"}{
     if value,ok:=evidence[k];ok{receipt=append(receipt,pair{k,reportValue315(value)})}
    }
   }
   data.Signature=append(data.Signature,receipt)
  }
 }
 return writeReportExt315(dir,prefix,".html",func(w io.Writer)error{return htmlReportTemplate315.Execute(w,data)})
}
func htmlReport315(prefix string,v any)(string,error){
 home,e:=os.UserHomeDir();if e!=nil{return "",e};return writeHTMLReport315(filepath.Join(home,"ZEUVORYX-Relatorios"),prefix,v)
}
