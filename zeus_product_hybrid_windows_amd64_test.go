//go:build windows && amd64 && zeus_stt_hybrid_lab

package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "testing"
 "time"
)

func TestZeusProductHybridInstalledLAB(t *testing.T) {
 base,e:=zeusProgramFiles();if e!=nil{t.Fatal(e)}
 product:=filepath.Join(base,"ZEUVORYX")
 app,e:=os.ReadFile(filepath.Join(product,"ZEUVORYX-3.0.27-LAB.exe"));if e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(filepath.Join(product,"product-composition.json"));if e!=nil{t.Fatal(e)}
 var receipt struct{ Identity string `json:"identity_exe_sha256"` }
 if json.Unmarshal(raw,&receipt)!=nil||fmt.Sprintf("%x",sha256.Sum256(app))!=receipt.Identity{t.Fatal("installed identity-gated EXE differs")}
 var m struct{ Files []zeusSTTPinnedFile `json:"files"` }
 if json.Unmarshal(zeusSTTHybridInventory,&m)!=nil||len(m.Files)!=28||!bytes.Contains(app,[]byte(hybridDigest(t))){t.Fatal("installed EXE hybrid pin missing")}
 for _,f:=range m.Files{if !bytes.Contains(app,[]byte(f.SHA256)){t.Fatal("installed EXE missing pin",f.Path)}}
 TestZeusHybridStandardLAB(t)
 t.Log("HYBRID_INSTALLED_IDENTITY_AND_STANDARD_PASS")
}

func TestZeusProductHybridAbsentLAB(t *testing.T) {
 base,e:=zeusProgramFiles();if e!=nil{t.Fatal(e)}
 if _,e:=os.Stat(filepath.Join(base,"ZEUVORYX","ZeusSTT"));!os.IsNotExist(e){t.Fatal("hybrid runtime remains or absence unknown",e)}
 old:=zeusSTTWorkerSHA;zeusSTTWorkerSHA=hybridDigest(t);defer func(){zeusSTTWorkerSHA=old}()
 s:=newZeusDesktopSTTService(context.Background(),func()bool{return true});defer s.close()
 if !s.start(1,"pt",true){t.Fatal("missing-runtime fallback request rejected")}
 deadline:=time.Now().Add(5*time.Second)
 for time.Now().Before(deadline){
  r:=s.poll(1)
  if r.Status=="unavailable"&&r.Text==""{t.Log("HYBRID_ABSENT_FALLBACK_PASS");return}
  if r.Status!="pending"{t.Fatal(r)}
  time.Sleep(25*time.Millisecond)
 }
 t.Fatal("missing-runtime fallback timed out")
}
