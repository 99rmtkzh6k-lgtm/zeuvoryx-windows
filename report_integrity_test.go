package main

import (
 "io"
 "os"
 "strings"
 "testing"
)

func TestReport315IntegrityLimits(t *testing.T) {
 for _,tc:=range []struct{name,data string; valid bool}{
  {"encoding", "\"\xff\"", false},
  {"depth",strings.Repeat("[",10001)+strings.Repeat("]",10001),false},
  {"limit",strings.Repeat("[",10000)+strings.Repeat("]",10000),true},
  {"utf8","\""+strings.Repeat("a",4094)+"🛡�ação\"",true},
 }{
  t.Run(tc.name,func(t *testing.T){
   d:=t.TempDir()
   p,e:=writeReport315(d,"probe",func(w io.Writer)error{_,err:=io.WriteString(w,tc.data);return err})
   var displayErr error
   if tc.name!="limit" {_,displayErr=formatRawReportText315([]byte(tc.data))}
   if !tc.valid {
    if e==nil {t.Error("published incompatible report")}
    if displayErr==nil {t.Error("accepted incompatible text")}
    if entries,err:=os.ReadDir(d);err!=nil||len(entries)!=0 {t.Error("residue")}
    return
   }
   if e!=nil {t.Fatal(e)}
   if b,err:=os.ReadFile(p);err!=nil||string(b)!=tc.data {t.Error("changed bytes")}
   if tc.name=="utf8" && displayErr!=nil {t.Fatal(displayErr)}
  })
 }
}
