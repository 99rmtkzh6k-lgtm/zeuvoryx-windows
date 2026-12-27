//go:build windows && amd64 && zeus_stt_hybrid_lab

package main

import (
 "context"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
 "unicode"

 "github.com/zeuvoryx/zeuvoryx/lab/as01b_stt"
)

func hybridDigest(t *testing.T) string {
 t.Helper()
 var m struct{ Worker string `json:"worker_sha256"` }
 if json.Unmarshal(zeusSTTHybridInventory,&m)!=nil||len(m.Worker)!=64{t.Fatal("missing trusted hybrid build pin")}
 return m.Worker
}
func hybridNormalize(s string) string {
 s=strings.ToLower(s)
 s=strings.NewReplacer("á","a","à","a","â","a","ã","a","é","e","ê","e","í","i","ó","o","ô","o","õ","o","ú","u","ç","c").Replace(s)
 return strings.Join(strings.Fields(strings.Map(func(r rune)rune{if unicode.IsLetter(r)||unicode.IsNumber(r)||unicode.IsSpace(r){return r};return ' '},s))," ")
}
func TestZeusHybridStandardLAB(t *testing.T) {
 fixtures:=os.Getenv("ZEUS_HYBRID_FIXTURES")
 if fixtures==""{t.Fatal("explicit hybrid fixture path required")}
 base,e:=zeusProgramFiles();if e!=nil{t.Fatal(e)}
 product:=filepath.Join(base,"ZEUVORYX")
 root:=filepath.Join(product,"ZeusSTT")
 digest:=hybridDigest(t)
 exe:=filepath.Join(root,"ZeusSTT.exe")
 // ACL-only denial, before acquiring any lease.
 if f,e:=os.OpenFile(exe,os.O_WRONLY,0);e==nil{f.Close();t.Fatal("standard account can write worker")}
 if e:=os.Rename(exe,exe+".rename");e==nil{t.Fatal("standard account can rename worker")}
 ctx,cancel:=context.WithTimeout(context.Background(),220*time.Second);defer cancel()
 bad,e:=zeusAcquireSTTLeaseLAB(ctx,root,strings.Repeat("0",64))
 if e==nil{bad.Close();t.Fatal("wrong worker digest accepted")}
 l,e:=zeusAcquireSTTLeaseLAB(ctx,root,digest);if e!=nil{t.Fatal(e)}
 defer l.Close()
 if len(l.files)!=29{t.Fatal("hybrid lease coverage differs")}
 checked:=false
 for i,d:=range l.dirPaths{if strings.EqualFold(d,product){if e:=zeusCheckProtectedACL(l.dirs[i]);e!=nil{t.Fatal(e)};checked=true}}
 if !checked{t.Fatal("product parent ACL missing")}
 for _,lang:=range []string{"pt","en","es"}{
  r,e:=stt.RunWorker(ctx,exe,root,lang,true,make([]byte,stt.Rate*2))
  if e!=nil||r.Status!="silence"||r.Text!=""{t.Fatalf("silence %s: %+v %v",lang,r,e)}
 }
 for _,lang:=range []string{"pt","en"}{
  for _,kind:=range []string{"silence-6","noise-2","tone-2"}{
   pcm,e:=os.ReadFile(filepath.Join(fixtures,kind+".pcm"));if e!=nil{t.Fatal(e)}
   r,e:=stt.RunWorker(ctx,exe,root,lang,true,pcm);clear(pcm)
   if e!=nil||r.Status!="silence"||r.Text!=""{t.Fatalf("negative %s/%s: %+v %v",lang,kind,r,e)}
  }
 }
 type clip struct{ File string; Bytes int; SHA256 string; Reference string }
 var corpus struct{ Revision string; Languages map[string]struct{ Clips []clip } }
 raw,e:=os.ReadFile(filepath.Join(fixtures,"manifest.json"));if e!=nil{t.Fatal(e)}
 if json.Unmarshal(raw,&corpus)!=nil||corpus.Revision!="70bb2e84b976b7e960aa89f1c648e09c59f894dd"{t.Fatal("corpus origin differs")}
 for _,lang:=range []string{"pt","en"}{
  indices:=[]int{2,5};if lang=="en"{indices=[]int{2,3}}
  for _,i:=range indices{
   clips:=corpus.Languages[lang].Clips
   if i>=len(clips){t.Fatal("missing fixture")}
   c:=clips[i];if c.File!=fmt.Sprintf("%s-%d.pcm",lang,i){t.Fatal("unexpected fixture path")}
   pcm,e:=os.ReadFile(filepath.Join(fixtures,c.File));if e!=nil{t.Fatal(e)}
   if len(pcm)!=c.Bytes||fmt.Sprintf("%x",sha256.Sum256(pcm))!=c.SHA256{t.Fatal("fixture identity differs")}
   started:=time.Now()
   r,e:=stt.RunWorker(ctx,exe,root,lang,true,pcm);clear(pcm)
   t.Logf("HYBRID_SPEECH %s/%d status=%s text=%q elapsed=%s",lang,i,r.Status,r.Text,time.Since(started))
   if e!=nil||r.Status!="ready"||hybridNormalize(r.Text)!=c.Reference{t.Fatalf("positive %s/%d: %+v %v expected=%q",lang,i,r,e,c.Reference)}
  }
 }
 pcm,e:=os.ReadFile(filepath.Join(fixtures,"spanish","es-2.pcm"));if e!=nil{t.Fatal(e)}
 r,e:=stt.RunWorker(ctx,exe,root,"es",true,pcm);clear(pcm)
 t.Logf("HYBRID_ES status=%s text=%q",r.Status,r.Text)
 if e!=nil||r.Status!="ready"||!strings.Contains(hybridNormalize(r.Text),"buenas tardes"){t.Fatalf("Spanish regression: %+v %v",r,e)}
 // Cancellation while a real worker has a full PCM request, not microphone capture.
 pcm,e=os.ReadFile(filepath.Join(fixtures,"pt-2.pcm"));if e!=nil{t.Fatal(e)}
 cctx,stop:=context.WithTimeout(ctx,500*time.Millisecond)
 started:=time.Now()
 _,e=stt.RunWorker(cctx,exe,root,"pt",true,pcm);stop();clear(pcm)
 if e==nil||cctx.Err()==nil||time.Since(started)>3*time.Second{t.Fatalf("worker cancellation failed: %v",e)}
 if e:=l.Close();e!=nil{t.Fatal(e)}
 t.Log("HYBRID_STANDARD_29_LEASED_PT_EN_ES_POSITIVE_NEGATIVE_CANCEL_PASS")
}
