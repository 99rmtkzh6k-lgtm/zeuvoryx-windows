//go:build windows && labshortcut12

package main

import (
 "encoding/json"
 "fmt"
 "net"
 "os"
 "os/exec"
 "path/filepath"
 "testing"
 "time"
 "unsafe"

 webview "github.com/jchv/go-webview2"
 "github.com/zeuvoryx/zeuvoryx/engine"
)

func TestShortcut12Native(t *testing.T) {
 out:=os.Getenv("SHORTCUT12_OUT")
 if out=="" {t.Fatal("missing evidence directory")}
 root:=t.TempDir()
 payload:=[]byte("benign shortcut 12 "+filepath.Base(root))
 if err:=os.WriteFile(filepath.Join(root,"sample.txt"),payload,0600);err!=nil{t.Fatal(err)}
 st:=&State{scanner:engine.New(), quarantine:&engine.Quarantine{Dir:t.TempDir()}}
 t.Log("12.1 native custom scan")
 if !st.startScan(root,false){t.Fatal("startScan rejected")}
 st.mu.Lock();done:=st.scanDone;st.mu.Unlock()
 select{case <-done:case <-time.After(30*time.Second):t.Fatal("native scan timeout")}
 want,ok:=st.snapshotForExport()
 if !ok||want.ScanID==""||want.Files!=1||want.Bytes!=int64(len(payload))||want.InProgress||want.Cancelled||want.Partial||want.ScanError!=""||want.Finished.IsZero(){t.Fatalf("native scan incomplete: %+v",want)}
 if want.FileScanExecution!="complete"||len(want.SignatureReports)==0{t.Fatalf("mandatory file execution incomplete: %+v",want)}
 if want.BehaviorCoverage!="available"&&(want.BehaviorCoverage!="unavailable"||want.BehaviorProblem==""){t.Fatal("missing separate behavioral coverage")}
 confirmed:=true
 for _,q:=range want.SignatureReports{if q.Partial||!q.NativeSummaryPresent||!q.Evidence.SummaryUsable{t.Fatal("incomplete signature execution")};if !q.Evidence.CoverageComplete||!q.Evidence.ErrorCountKnown{confirmed=false};if q.Errors<0&&(q.Evidence.ErrorCountKnown||q.Evidence.EngineErrors!=nil){t.Fatal("unknown ClamAV error count changed")}}
 if confirmed&&(want.FileCoverage!="complete"||want.FileCoverageAccounting!="confirmed"){t.Fatal("confirmed coverage not represented")};if !confirmed&&(want.FileCoverage!="partial"||want.FileCoverageAccounting!="unconfirmed"){t.Fatal("unconfirmed coverage concealed")}
 t.Logf("12.2 coverage execution=%s files=%s accounting=%s behavior=%s reason=%s",want.FileScanExecution,want.FileCoverage,want.FileCoverageAccounting,want.BehaviorCoverage,want.BehaviorProblem)
 t.Logf("12.2 native scan_id=%s files=%d bytes=%d",want.ScanID,want.Files,want.Bytes)
 listener,e:=net.Listen("tcp4","127.0.0.1:0")
 if e!=nil{t.Fatal(e)}
 port:=fmt.Sprint(listener.Addr().(*net.TCPAddr).Port)
 listener.Close()
 t.Setenv("WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS","--remote-debugging-address=127.0.0.1 --remote-debugging-port="+port)
 result:=make(chan error,1)
 raw:=filepath.Join(t.TempDir(),"rendered.json")
 options:=&desktopSessionOptions{dataPath:t.TempDir()}
 options.onReady=func(v webview.RecoveryView, generation uint64){
   hwnd:=uintptr(any(v).(interface{ Window() unsafe.Pointer }).Window())
   go func(){
     cmd:=exec.Command("python","lab/shortcut12_native.py",port,raw)
     cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
     result<-cmd.Run()
     desktopUser.NewProc("PostMessageW").Call(hwnd,0x0010,0,0)
   }()
 }
 t.Log("12.3 waiting for production WebView2 heartbeat")
 runDesktopSession(st,options)
 select{case err:=<-result:if err!=nil{t.Fatal("WebView2 click or native response:",err)};default:t.Fatal("desktop exited before proof")}
 buf,e:=os.ReadFile(raw);if e!=nil{t.Fatal(e)}
 var got engine.Report
 if e=json.Unmarshal(buf,&got);e!=nil{t.Fatal(e)}
 if got.ScanID!=want.ScanID||got.Files!=want.Files||got.Bytes!=want.Bytes||got.Root!=want.Root||got.ScanMode!=want.ScanMode||!got.Finished.Equal(want.Finished)||got.InProgress||got.Cancelled||got.Partial||got.ScanError!=""||got.FileScanExecution!=want.FileScanExecution||got.FileCoverage!=want.FileCoverage||got.FileCoverageAccounting!=want.FileCoverageAccounting||got.BehaviorCoverage!=want.BehaviorCoverage||got.BehaviorProblem!=want.BehaviorProblem{t.Fatal("displayed report does not match native scan")}
 t.Logf("12.6 MATCH scan_id=%s files=%d bytes=%d finished=%v",got.ScanID,got.Files,got.Bytes,got.Finished)
}
