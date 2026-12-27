//go:build windows && labvideo

package main

import (
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestLabVideoNegative(t *testing.T) {
 p:=filepath.Join(t.TempDir(),"empty.mp4")
 if err:=os.WriteFile(p,[]byte("invalid mp4 fixture"),0600);err!=nil{t.Fatal(err)}
 r,err:=verifyVideo(p)
 if err!=nil{t.Fatal(err)}
 status,_:=r["status"].(string)
 if !strings.HasPrefix(status,"inconclusivo:"){t.Fatalf("unexpected assessment %q",status)}
 t.Log(status)
 if _,err=verifyVideo(p+".txt");err==nil{t.Fatal("wrong type accepted")}
}
