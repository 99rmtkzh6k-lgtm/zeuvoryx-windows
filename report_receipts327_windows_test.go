package main

import (
 "encoding/json"
 "errors"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestLAB327ReceiptFiles(t *testing.T) {
 dir:=t.TempDir()
 r:=map[string]any{"scan_id":"fixture","files":42,"signature_reports":[]map[string]any{{"scanned_files":17}},"windows_local_314":map[string]any{"source":"Defender"}}
 op:=defenderState{Operation:"quick",Result:map[string]any{"scanState":"unconfirmed"}}
 p,e:=exportEngineReceipts327(dir,"fixture",r,op,func()(string,error){return writeAutoReport315(dir,"zeuvoryx-report",r)})
 if e!=nil{t.Fatal(e)}
 files,e:=os.ReadDir(dir);if e!=nil||len(files)!=4{t.Fatalf("files=%v err=%v",files,e)}
 for _,f:=range files{
  b,e:=os.ReadFile(filepath.Join(dir,f.Name()));if e!=nil{t.Fatal(e)}
  var v map[string]json.RawMessage
  if e=json.Unmarshal(b,&v);e!=nil{t.Fatal(e)}
  switch{
  case strings.HasPrefix(f.Name(),"zeuvoryx-native-"):
   var evidence map[string]json.RawMessage
   if e=json.Unmarshal(v["evidence"],&evidence);e!=nil{t.Fatal(e)}
   if string(evidence["files"])!="42"||evidence["signature_reports"]!=nil||evidence["windows_local_314"]!=nil{t.Fatal("mixed native evidence")}
  case strings.HasPrefix(f.Name(),"zeuvoryx-defender-"):
   if !strings.Contains(string(b),"unconfirmed")||v["association"]==nil||v["status_query"]==nil{t.Fatal("missing independent Windows evidence")}
  case strings.HasPrefix(f.Name(),"zeuvoryx-clamav-"):
   var evidence map[string]json.RawMessage
   if e=json.Unmarshal(v["evidence"],&evidence);e!=nil{t.Fatal(e)}
   if evidence["files"]!=nil||!strings.Contains(string(evidence["signature_reports"]),"17"){t.Fatal("mixed ClamAV evidence")}
  case strings.HasPrefix(f.Name(),"zeuvoryx-report-"):
   if filepath.Join(dir,f.Name())!=p||string(v["files"])!="42"{t.Fatal("consolidated report mismatch")}
  default:t.Fatal("unexpected file",f.Name())
  }
 }
}

func TestLAB327ReceiptFailureCleanup(t *testing.T) {
 dir:=t.TempDir()
 sentinel:=errors.New("consolidated write failure")
 _,e:=exportEngineReceipts327(dir,"fixture",map[string]any{"files":1},defenderState{},func()(string,error){return "",sentinel})
 if !errors.Is(e,sentinel){t.Fatal(e)}
 files,e:=os.ReadDir(dir);if e!=nil||len(files)!=0{t.Fatalf("residue=%v err=%v",files,e)}
}
