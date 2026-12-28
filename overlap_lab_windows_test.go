package main

import "testing"

func TestLabRootOverlap(t *testing.T) {
 for _,p:=range [][2]string{{"C:\\","c:\\data"},{"C:\\data","C:\\"},{"C:\\Tmp","c:\\tmp\\child"}} {
  if !pa2Overlap(p[0],p[1]) {t.Fatal("root overlap missed",p)}
 }
 if pa2Overlap("C:\\foo","C:\\foobar") || pa2Overlap("C:\\","D:\\data") {t.Fatal("distinct paths conflated")}
}

func TestPA2Overlap07(t *testing.T) {
 cases := []struct{
  name, a, b string
  block bool
 }{
  {"root", `C:\`, `C:\Temp\files`, true},
  {"driveOnly", `C:`, `C:\Temp`, true},
  {"driveOnlyOther", `C:`, `D:\Temp`, true},
  {"driveRelative", `C:Temp`, `C:\Other`, true},
  {"trailing", `C:\Temp\`, `C:\Temp`, true},
  {"childTrailing", `C:\Temp`, `C:\Temp\files\`, true},
  {"case", `c:\tEMp`, `C:\TEMP\files`, true},
  {"sibling", `C:\Temp`, `C:\Temp2`, false},
  {"dotdot", `C:\Work\..\Temp`, `c:\Temp\files`, true},
  {"dotdotSibling", `C:\Temp`, `C:\Temp\..\Temp2`, false},
  {"forward", `C:/Temp/`, `c:/TEMP/files`, true},
  {"forwardRoot", `c:/`, `C:\Temp`, true},
  {"different", `C:\`, `D:\Temp`, false},
 }
 for _,tc:=range cases {
  t.Run(tc.name,func(t *testing.T){
   if pa2Overlap(tc.a,tc.b)!=tc.block || pa2Overlap(tc.b,tc.a)!=tc.block {
    t.Fatalf("expected block=%v for %q and %q in both directions",tc.block,tc.a,tc.b)
   }
  })
 }
}
