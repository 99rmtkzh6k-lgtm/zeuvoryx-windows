package main
import("html";"encoding/json";"errors";"io";"os";"path/filepath";"testing";"strings")
func TestReport315DurableFile(t *testing.T){
 dir:=filepath.Join(t.TempDir(),"ZEUVORYX-Relatórios")
 for _,partial:=range []bool{true,false}{
  name,e:=writeReport315(dir,"varredura",func(w io.Writer)error{return json.NewEncoder(w).Encode(map[string]any{"partial":partial,"files":42,"windows_local_314":map[string]any{"source":"Defender"}})})
  if e!=nil{t.Fatal(e)};b,e:=os.ReadFile(name);if e!=nil{t.Fatal(e)}
  var v struct{Partial bool;Files int};if e=json.Unmarshal(b,&v);e!=nil||v.Partial!=partial||v.Files!=42{t.Fatalf("JSON inválido %s %v",b,e)}
 }
 if _,e:=writeReport315(dir,"fail",func(w io.Writer)error{_,_=io.WriteString(w,"partial");return errors.New("write failure")});e==nil{t.Fatal("false success")}
 if _,e:=writeReport315(dir,"empty",func(w io.Writer)error{return nil});e==nil{t.Fatal("empty success")}
 files,e:=os.ReadDir(dir);if e!=nil||len(files)!=2{t.Fatalf("residue %v %v",files,e)}
}

func TestReport315DurableFileAutomatic(t *testing.T){
 dir:=t.TempDir()
 first,e:=writeAutoReport315(dir,"zeuvoryx-auto-parcial",map[string]any{"partial":true,"files":3});if e!=nil{t.Fatal(e)}
 final,e:=writeAutoReport315(dir,"zeuvoryx-auto-final",map[string]any{"partial":false,"files":4});if e!=nil{t.Fatal(e)}
 if first==final{t.Fatal("overwrote recovery file")}
 for _,p:=range []string{first,final}{b,e:=os.ReadFile(p);if e!=nil||!json.Valid(b){t.Fatalf("invalid JSON: %s %v",p,e)}}
 if _,e=writeAutoReport315(dir,"fail",make(chan int));e==nil{t.Fatal("encoding failure reported as success")}
 files,e:=os.ReadDir(dir);if e!=nil||len(files)!=2{t.Fatalf("unexpected residue: %v %v",files,e)}
}

func TestReport315DurableFileCopyText(t *testing.T){
 s,e:=formatReportText315(map[string]any{"partial":true,"files":42,"note":"ação"})
 if e!=nil||!json.Valid([]byte(s)){t.Fatalf("invalid display: %q %v",s,e)}
 var v struct{Partial bool;Files int;Note string};if e=json.Unmarshal([]byte(s),&v);e!=nil||!v.Partial||v.Files!=42||v.Note!="ação"{t.Fatal(v,e)}
 if _,e=formatRawReportText315([]byte("{"));e==nil{t.Fatal("accepted invalid JSON")}
 if _,e=formatRawReportText315(make([]byte,maxReportText315+1));e==nil{t.Fatal("accepted oversized report")}
}

func TestReport315DurableFilePublishAfterWrite(t *testing.T){
 dir:=t.TempDir()
 name,e:=writeReport315(dir,"atomic",func(w io.Writer)error{
  if _,e:=io.WriteString(w,"{");e!=nil{return e}
  paths,e:=filepath.Glob(filepath.Join(dir,"*.json"));if e!=nil||len(paths)!=0{t.Fatalf("unfinished JSON exposed: %v %v",paths,e)}
  _,e=io.WriteString(w,"\"partial\":true}");return e
 })
 if e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(name);if e!=nil||!json.Valid(b){t.Fatal("invalid published JSON",e)}
 tmp,e:=filepath.Glob(filepath.Join(dir,"*.tmp"));if e!=nil||len(tmp)!=0{t.Fatal("temporary residue",tmp,e)}
}

func TestReport315DurableFileHTML(t *testing.T){
 dir:=t.TempDir()
 p,e:=writeHTMLReport315(dir,"test",map[string]any{"partial":true,"files":1,"skipped":1,"error_count":1,"skipped_details":[]map[string]any{{"path":"<script>alert(1)</script>","codigo_windows":32}}})
 if e!=nil{t.Fatal(e)};if filepath.Ext(p)!=".html"{t.Fatal(p)}
 b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)};s:=string(b)
 if strings.Contains(s,"<script>alert(1)</script>")||!strings.Contains(s,"&lt;script&gt;")||!strings.Contains(s,"skipped_details")||!strings.Contains(s,"codigo_windows"){t.Fatal(s)}
 if _,e=writeHTMLReport315(dir,"invalid",make(chan int));e==nil{t.Fatal("invalid report accepted")}
}

func TestReport315IndependentReceipts(t *testing.T){
 dir:=t.TempDir()
 raw:=json.RawMessage(`{"scan_id":"test","files":9007199254740993,"scanner_duration_ms":1000,"signature_reports":[{"root":"C:\\\\test","scanned_files":17,"engine_reported_errors":-1,"evidence_315":{"error_count_known":false}},{"root":"D:\\\\test","scanned_files":29,"engine_duration_seconds":2.5,"problem":"<script>alert(1)</script>"}]}`)
 jp,e:=writeAutoReport315(dir,"json",raw);if e!=nil{t.Fatal(e)}
 hp,e:=writeHTMLReport315(dir,"html",raw);if e!=nil{t.Fatal(e)}
 jb,e:=os.ReadFile(jp);if e!=nil{t.Fatal(e)}
 hb,e:=os.ReadFile(hp);if e!=nil{t.Fatal(e)}
 page:=string(hb)
 if strings.Count(page,"ClamAV — recibo independente")!=2{t.Fatal("missing independent receipts")}
 if !strings.Contains(page,"<dd>9007199254740993</dd>"){t.Fatal("integer precision lost")}
 if !strings.Contains(page,"<dd>17</dd>")||!strings.Contains(page,"<dd>29</dd>"){t.Fatal("engine counts missing")}
 if strings.Contains(page,"<script>alert(1)</script>"){t.Fatal("unescaped content")}
 _,tail,ok:=strings.Cut(page,"<pre>");if !ok{t.Fatal("missing full JSON")}
 embedded,_,ok:=strings.Cut(tail,"</pre>");if !ok{t.Fatal("missing JSON terminator")}
 normalize:=func(data []byte)string{var out strings.Builder;var v any;dec:=json.NewDecoder(strings.NewReader(string(data)));dec.UseNumber();if err:=dec.Decode(&v);err!=nil{t.Fatal(err)};if err:=json.NewEncoder(&out).Encode(v);err!=nil{t.Fatal(err)};return out.String()}
 if normalize(jb)!=normalize([]byte(html.UnescapeString(embedded))){t.Fatal("JSON and HTML evidence differ")}
}


func TestLAB327ReportEngineSeparation(t *testing.T) {
 for _, present := range []bool{false,true} {
  v := map[string]any{"files":42,"partial":true}
  if present {
   v["windows_local_314"]=map[string]any{"source":"Defender","status":"<observed>"}
   v["signature_reports"]=[]map[string]any{{"scanned_files":17}}
  }
  p,e:=writeHTMLReport315(t.TempDir(),"engines",v)
  if e!=nil{t.Fatal(e)}
  b,e:=os.ReadFile(p);if e!=nil{t.Fatal(e)}
  s:=string(b)
  for _,want:=range []string{"ZEUVORYX — recibo da varredura própria","Microsoft Defender — evidência de consulta ao Windows","Consulta de estado não comprova varredura do Defender"} {
   if !strings.Contains(s,want){t.Fatalf("missing %q",want)}
  }
  if present {
   if !strings.Contains(s,"ClamAV — recibo independente")||!strings.Contains(s,"<dd>17</dd>")||strings.Contains(s,"<observed>"){t.Fatal("incorrect engine evidence")}
  }else{
   if !strings.Contains(s,"Sem evidência de consulta disponível")||!strings.Contains(s,"ClamAV — sem recibo de varredura disponível"){t.Fatal("missing explicit unavailable state")}
  }
 }
}

func TestReport315DurableFileInvalidJSON(t *testing.T){
 dir:=t.TempDir()
 for _,data:=range []string{"{", "{\"partial\":true}{}", "{\"files\":1,}", "[1,]", "null junk", "not JSON"}{
  if _,e:=writeReport315(dir,"invalid",func(w io.Writer)error{_,e:=io.WriteString(w,data);return e});e==nil{t.Fatalf("published invalid JSON: %q",data)}
 }
 files,e:=os.ReadDir(dir);if e!=nil||len(files)!=0{t.Fatalf("invalid JSON residue: %v %v",files,e)}
 good:="{\"partial\":true,\"findings\":[],\"skipped_details\":[{\"path\":\"C:/test\",\"reason\":\"locked\"}]}\n"
 p,e:=writeReport315(dir,"good",func(w io.Writer)error{_,e:=io.WriteString(w,good);return e})
 if e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(p);if e!=nil||!json.Valid(b)||string(b)!=good{t.Fatalf("JSON evidence changed: %s %v",b,e)}
}
