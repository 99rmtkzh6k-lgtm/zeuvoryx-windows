//go:build windows && amd64

package main

import (
 "bytes"
 "context"
 "crypto/sha256"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"

 "github.com/zeuvoryx/zeuvoryx/lab/as01b_stt"
)
// The acceptance probe pins the exact two artifacts from run 52012854433.
// go test -c has a different linker package identity from the desktop EXE;
// the probe therefore does not rely on a main-package -X linker argument.
const zeusSTTProofWorkerSHA="1305178e4df8bded748c000884f220241f6426c593d0fdacdae0fae07acfd94a"
const zeusSTTProofAppSHA="1c436ad96a0b0522674a0c8a1023c6effe987fa97703123df57172a3f88dc854"

func verifyZeusSTTProofApp(path string)error{
 data,e:=os.ReadFile(path);if e!=nil{return e}
 if fmt.Sprintf("%x",sha256.Sum256(data))!=zeusSTTProofAppSHA{return fmt.Errorf("approved desktop digest differs")}
 if !bytes.Contains(data,[]byte(zeusSTTProofWorkerSHA)){return fmt.Errorf("approved desktop does not contain worker digest")}
 return nil
}

// The workflow runs this compiled probe against the approved source artifact
// before attempting Windows installation. It checks the same pins used later.
func TestZeusInstalledSTTProofPins(t *testing.T){
 for _,digest:=range []string{zeusSTTProofWorkerSHA,zeusSTTProofAppSHA}{
  decoded,e:=hex.DecodeString(digest);if e!=nil||len(decoded)!=sha256.Size{t.Fatal("invalid trusted proof pin")}
 }
 if path:=os.Getenv("ZEUS_STT_PROOF_APP");path!=""{
  if e:=verifyZeusSTTProofApp(path);e!=nil{t.Fatal(e)}
  t.Log("AS01B_APPROVED_APP_AND_WORKER_PIN_PREFLIGHT_PASS")
 }
}

func TestZeusInstalledSTTAS01BLAB(t *testing.T){
 fixtures:=os.Getenv("ZEUS_AS01B_FIXTURES")
 if fixtures==""{t.Skip("explicit standard-account LAB proof")}
 base,e:=zeusProgramFiles();if e!=nil{t.Fatal(e)}
 product:=filepath.Join(base,"ZEUVORYX")
 root:=filepath.Join(product,"ZeusSTT")
 ctx,cancel:=context.WithTimeout(context.Background(),240*time.Second);defer cancel()
 if e:=verifyZeusSTTProofApp(filepath.Join(product,"ZEUVORYX-3.0.27-LAB.exe"));e!=nil{t.Fatal(e)}
 lease,e:=zeusAcquireSTTLeaseLAB(ctx,root,zeusSTTProofWorkerSHA);if e!=nil{t.Fatal(e)}
 defer lease.Close()
 parentChecked:=false
 for i,d:=range lease.dirPaths{if strings.EqualFold(d,product){if e:=zeusCheckProtectedACL(lease.dirs[i]);e!=nil{t.Fatal(e)};parentChecked=true}}
 if !parentChecked{t.Fatal("product owner/ACL not checked")}
 exe:=filepath.Join(root,"ZeusSTT.exe")
 // Negative write control uses the standard account while no file lease is
 // necessary; the script also checks ACL denial before calling this test.
 phrases:=map[string][][]string{
  "pt":{{"bom dia"},{"olá","ola"},{"boa tarde"}},
  "en":{{"hello"},{"good morning"},{"how are you"}},
  "es":{{"hola"},{"buenos días","buenos dias"},{"buenas tardes"}},
 }
 for _,lang:=range []string{"pt","en","es"}{
  correct:=0
  for i,variants:=range phrases[lang]{
   pcm,e:=os.ReadFile(filepath.Join(fixtures,lang+"-"+string(rune('0'+i))+".pcm"));if e!=nil{t.Fatal(e)}
   reply,e:=stt.RunWorker(ctx,exe,root,lang,true,pcm);clear(pcm)
   if e!=nil{t.Fatal(e)}
   t.Logf("AS01B_SYNTHETIC_SPEECH lang=%s sample=%d status=%s text=%q",lang,i,reply.Status,reply.Text)
   if reply.Status=="ready"{for _,want:=range variants{if strings.Contains(strings.ToLower(reply.Text),want){correct++;break}}}
  }
  if correct<1{t.Errorf("no correct synthetic utterance for %s",lang)}
 }
 if t.Failed(){return}
 t.Log("AS01B_INSTALLED_STT_PT_EN_ES_POSITIVE_PASS")
}
func TestZeusInstalledSTTAbsentAS01BLAB(t *testing.T){
 if os.Getenv("ZEUS_AS01B_FIXTURES")==""{t.Skip("explicit post-uninstall proof")}
 base,e:=zeusProgramFiles();if e!=nil{t.Fatal(e)}
 if _,e:=os.Stat(filepath.Join(base,"ZEUVORYX","ZeusSTT"));!os.IsNotExist(e){t.Fatal("STT path remains or absence unknown",e)}
 // Only this test process receives the known build pin, never a UI or environment value.
 old:=zeusSTTWorkerSHA;zeusSTTWorkerSHA=zeusSTTProofWorkerSHA;defer func(){zeusSTTWorkerSHA=old}()
 s:=newZeusDesktopSTTService(context.Background(),func()bool{return true});defer s.close()
 if !s.start(1,"pt",true){t.Fatal("fallback request rejected")}
 deadline:=time.Now().Add(5*time.Second)
 for time.Now().Before(deadline){
  r:=s.poll(1)
  if r.Status=="unavailable"&&r.Text==""{t.Log("AS01B_ABSENT_STT_FALLBACK_PASS");return}
  if r.Status!="pending"{t.Fatal(r)}
  time.Sleep(25*time.Millisecond)
 }
 t.Fatal("missing STT fallback timed out")
}
