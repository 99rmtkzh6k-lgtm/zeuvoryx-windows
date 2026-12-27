package main

import "testing"

func TestLabRootOverlap(t *testing.T) {
 for _,p:=range [][2]string{{"C:\\","c:\\data"},{"C:\\data","C:\\"},{"C:\\Tmp","c:\\tmp\\child"}} {
  if !pa2Overlap(p[0],p[1]) {t.Fatal("root overlap missed",p)}
 }
 if pa2Overlap("C:\\foo","C:\\foobar") || pa2Overlap("C:\\","D:\\data") {t.Fatal("distinct paths conflated")}
}
