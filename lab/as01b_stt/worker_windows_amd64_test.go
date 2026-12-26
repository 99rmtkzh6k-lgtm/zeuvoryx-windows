//go:build windows && amd64
package stt

import (
 "context"
 "errors"
 "os"
 "path/filepath"
 "strings"
 "testing"
 "time"
)
func TestWorkerRealLAB(t *testing.T){
 root:=os.Getenv("ZEUS_STT_LAB_ROOT");exe:=os.Getenv("ZEUS_STT_LAB_WORKER")
 if root==""||exe==""{t.Skip("isolated worker staging unavailable")}
 if _,e:=RunWorker(context.Background(),exe,root,"en",false,nil);!errors.Is(e,ErrInvalid){t.Fatal("unconsented admission")}
 pcm,e:=os.ReadFile(filepath.Join(root,"en.pcm"));if e!=nil{t.Fatal(e)}
 r,e:=RunWorker(context.Background(),exe,root,"en",true,pcm)
 if e!=nil||r.Status!="ready"||!strings.Contains(r.Text,"hello"){t.Fatalf("real worker speech: %+v %v",r,e)}
 t.Logf("AS01B_WORKER_SPEECH_PASS %s",r.Text)
 for _,lang:=range []string{"pt","en","es"}{
  r,e:=RunWorker(context.Background(),exe,root,lang,true,make([]byte,Rate*2))
  if e!=nil||r.Status!="silence"{t.Fatalf("worker silence %s: %+v %v",lang,r,e)}
 }
 ctx,cancel:=context.WithCancel(context.Background())
 defer cancel()
 var pid int
 start:=time.Now()
 _,e=runWorker(ctx,exe,root,"en",true,pcm,func(p int){pid=p;time.AfterFunc(100*time.Millisecond,cancel)})
 if pid<=0||!errors.Is(e,context.Canceled)||time.Since(start)>2*time.Second{t.Fatalf("active worker cancellation: %v elapsed=%s",e,time.Since(start))}
 t.Logf("AS01B_WORKER_CANCEL_PASS elapsed=%s",time.Since(start))
 // A reaped worker releases its executable; Windows denies replacement
 // while an executable image is still mapped by an orphan process.
 moved:=exe+".retired"
 if e:=os.Rename(exe,moved);e!=nil{t.Fatalf("worker image still locked: %v",e)}
 if e:=os.Rename(moved,exe);e!=nil{t.Fatal(e)}
 t.Log("AS01B_WORKER_IMAGE_RELEASED")
}
