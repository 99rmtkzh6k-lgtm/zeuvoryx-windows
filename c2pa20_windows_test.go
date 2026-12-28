//go:build windows && labc2pa20

package main

import (
 "crypto/sha256"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "testing"
)

func TestC2PA20ExactStagedHelper(t *testing.T) {
 self,err:=os.Executable()
 if err!=nil {t.Fatal(err)}
 tool:=filepath.Join(filepath.Dir(self),"media-verifier","c2patool.exe")
 b,err:=os.ReadFile(tool)
 if err!=nil {t.Fatal(err)}
 if len(b)!=29233152 || fmt.Sprintf("%x",sha256.Sum256(b))!="53c2b1be901bca2041d99c9ae78719066dc2bf98ae5136af88c6a72e10b7c0b1" {t.Fatal("staged helper differs")}
 cmd:=exec.Command(tool,"--version");cmd.Dir=filepath.Dir(tool)
 out,err:=cmd.CombinedOutput()
 if err!=nil || strings.TrimSpace(string(out))!="c2patool 0.29.0" {t.Fatalf("version: %s %v",out,err)}
 t.Log("C2PA20_EXACT_ADJACENT_HELPER",strings.TrimSpace(string(out)))
}
