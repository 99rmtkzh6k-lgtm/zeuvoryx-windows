//go:build windows && amd64 && zeus_stt_hybrid_lab

package main

import (
 "context"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "syscall"
 "testing"
 "time"
 "unsafe"

 webview "github.com/jchv/go-webview2"
 "github.com/zeuvoryx/zeuvoryx/audit"
 "github.com/zeuvoryx/zeuvoryx/engine"
 "golang.org/x/sys/windows"
)

// Never select by name or terminate an enumerated process. The PID must come
// from this isolated WebView2 instance, then be corroborated by its direct
// owner, creation time and executable through the retained process handle.
func pa23Parent(pid uint32)(uint32,error){
 snap,e:=windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS,0);if e!=nil{return 0,e};defer windows.CloseHandle(snap)
 var entry windows.ProcessEntry32;entry.Size=uint32(unsafe.Sizeof(entry))
 if e=windows.Process32First(snap,&entry);e!=nil{return 0,e}
 for{if entry.ProcessID==pid{return entry.ParentProcessID,nil};if e=windows.Process32Next(snap,&entry);e!=nil{return 0,e}}
}
func pa23CrashOwnedBrowser(w webview.RecoveryView,createdAfter time.Time)(uint32,error){
 pid,e:=w.RecoveryBrowserPID();if e!=nil{return 0,e}
 parent,e:=pa23Parent(pid);if e!=nil||parent!=uint32(os.Getpid()){return 0,fmt.Errorf("browser PID %d not proven direct child: parent=%d err=%v",pid,parent,e)}
 h,e:=windows.OpenProcess(windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE,false,pid);if e!=nil{return 0,e};defer windows.CloseHandle(h)
 var path [32768]uint16;n:=uint32(len(path))
 if e=windows.QueryFullProcessImageName(h,0,&path[0],&n);e!=nil{return 0,e}
 if !strings.EqualFold(filepath.Base(windows.UTF16ToString(path[:n])),"msedgewebview2.exe"){return 0,fmt.Errorf("browser image not WebView2")}
 var c,x,k,u windows.Filetime
 if e=windows.GetProcessTimes(h,&c,&x,&k,&u);e!=nil{return 0,e}
 if time.Unix(0,c.Nanoseconds()).Before(createdAfter){return 0,fmt.Errorf("browser predates the isolated instance")}
 parent,e=pa23Parent(pid);if e!=nil||parent!=uint32(os.Getpid()){return 0,fmt.Errorf("browser ownership changed")}
 status,e:=windows.WaitForSingleObject(h,0);if e!=nil||status!=uint32(windows.WAIT_TIMEOUT){return 0,fmt.Errorf("browser no longer running")}
 if e=windows.TerminateProcess(h,19);e!=nil{return 0,e}
 status,e=windows.WaitForSingleObject(h,10000);if e!=nil||status!=windows.WAIT_OBJECT_0{return 0,fmt.Errorf("owned browser termination not confirmed")}
 return pid,nil
}
func pa23Fixture(t *testing.T,n int)(*State,string,string){
 t.Helper()
 env:=t.TempDir();app:=filepath.Join(env,"AppData");home:=filepath.Join(env,"Home")
 for _,p:=range []string{app,home}{if e:=os.Mkdir(p,0700);e!=nil{t.Fatal(e)}}
 t.Setenv("APPDATA",app);t.Setenv("USERPROFILE",home)
 q,e:=engine.NewQuarantine();if e!=nil{t.Fatal(e)}
 root:=t.TempDir()
 data:=make([]byte,32768);copy(data,[]byte("ZEUVORYX benign controlled scan fixture"))
 for i:=0;i<n;i++{
  if e=os.WriteFile(filepath.Join(root,fmt.Sprintf("file-%06d.txt",i)),data,0600);e!=nil{t.Fatal(e)}
 }
 return &State{scanner:engine.New(),quarantine:q},root,filepath.Join(env,"IsolatedWebView2")
}
func pa23Current(s *State)(id string,running,cancelled bool,done chan struct{}){
 s.mu.Lock();defer s.mu.Unlock();return s.report.ScanID,s.running,s.report.Cancelled,s.scanDone
}
func pa23CheckReceipts(t *testing.T,s *State,id string){
 t.Helper()
 s.mu.Lock();rep:=s.report;s.mu.Unlock()
 if rep.ScanID!=id||rep.Cancelled||rep.Finished.IsZero()||rep.Files==0||rep.AuditError!=""{t.Fatalf("scanner receipt incomplete: ID=%s cancelled=%v files=%d audit=%s",rep.ScanID,rep.Cancelled,rep.Files,rep.AuditError)}
 store,e:=audit.Default();if e!=nil{t.Fatal(e)}
 if _,e=store.ReadReport(id);e!=nil{t.Fatal("persisted authenticated report",e)}
 hist,e:=store.History();if e!=nil{t.Fatal(e)}
 started,finished:=0,0
 for _,v:=range hist.Events{if v.ScanID==id{if v.Kind=="scan_started"{started++};if v.Kind=="scan_finished"{finished++}}}
 if started!=1||finished!=1||hist.Invalid!=0{t.Fatalf("receipt counts start=%d finish=%d invalid=%d",started,finished,hist.Invalid)}
 t.Logf("REAL_SCAN_RECEIPT id=%s files=%d bytes=%d cancelled=false start=%d finish=%d",id,rep.Files,rep.Bytes,started,finished)
}

func TestPA23RealWebViewRecoveryScanner(t *testing.T){
 s,root,profile:=pa23Fixture(t,25000)
 at:=time.Now();var id string;var ready int;var testErr error;var pair,failed bool;var safe bool
 options:=&desktopSessionOptions{dataPath:profile,onEvent:func(g uint64,source string,kind int32){
  t.Logf("native generation=%d %s %d",g,source,kind)
  if g==1&&source=="ProcessFailed"&&kind==0{failed=true}
  if g==1&&source=="BrowserProcessExited"&&kind==1{pair=true}
 },onSafe:func(){safe=true}}
 options.onReady=func(w webview.RecoveryView,g uint64){
  ready++
  if g==1{
   if !s.startScan(root,false){testErr=fmt.Errorf("scanner not admitted");w.Destroy();return}
   var running bool;id,running,_,_=pa23Current(s);if !running||id==""{testErr=fmt.Errorf("scanner not running");w.Destroy();return}
   pid,e:=pa23CrashOwnedBrowser(w,at);if e!=nil{testErr=e;w.Destroy();return};t.Logf("OWNED_WEBVIEW_CHILD_TERMINATED pid=%d",pid)
  }else if g==2{
   same,running,cancelled,done:=pa23Current(s)
   if same!=id||!running||cancelled||done==nil{testErr=fmt.Errorf("scan failed to survive reconnect: same=%v running=%v cancelled=%v",same==id,running,cancelled);w.Destroy();return}
   t.Logf("RECONNECTED_SAME_ACTIVE_SCAN generation=%d id=%s",g,id)
   go func(){<-done;w.Destroy()}()
  }else{testErr=fmt.Errorf("unexpected generation %d",g);w.Destroy()}
 }
 runDesktopSession(s,options)
 if testErr!=nil{t.Fatal(testErr)}
 if ready!=2||!failed||!pair||safe{t.Fatalf("native recovery missing ready=%d process=%v browser=%v safe=%v",ready,failed,pair,safe)}
 pa23CheckReceipts(t,s,id)
}
func TestPA23RealWebViewBudgetSafe(t *testing.T){
 s,root,profile:=pa23Fixture(t,8000)
 at:=time.Now();var ready int;var testErr error;var safe bool;var id string;var delays []int32;var processCount,exitCount int;var lastWindow uintptr
 options:=&desktopSessionOptions{dataPath:profile,onEvent:func(g uint64,source string,kind int32){
  t.Logf("native generation=%d %s %d",g,source,kind)
  if source=="backoff-ms"{delays=append(delays,kind)}
  if source=="ProcessFailed"&&kind==0{processCount++}
  if source=="BrowserProcessExited"&&kind==1{exitCount++}
 },onSafe:func(){safe=true;same,running,cancelled,_:=pa23Current(s);alive,_,_:=desktopUser.NewProc("IsWindow").Call(lastWindow);if same!=id||!running||cancelled||alive!=0{testErr=fmt.Errorf("scanner/window not preserved at safe-mode entry: running=%v live HWND=%d",running,alive)}}}
 options.onReady=func(w webview.RecoveryView,g uint64){
  ready++;lastWindow=uintptr(w.Window())
  if g>4{testErr=fmt.Errorf("fourth recovery not forbidden");w.Destroy();return}
  if g==4{
   if !s.startScan(root,false){testErr=fmt.Errorf("scanner not admitted");w.Destroy();return}
   id,_,_,_=pa23Current(s)
  }
  pid,e:=pa23CrashOwnedBrowser(w,at);if e!=nil{testErr=e;w.Destroy();return}
  t.Logf("OWNED_WEBVIEW_CHILD_TERMINATED generation=%d pid=%d",g,pid)
 }
 runDesktopSession(s,options)
 if testErr!=nil{t.Fatal(testErr)}
 if !safe||ready!=4||processCount!=4||exitCount!=4||fmt.Sprint(delays)!="[1000 2000 4000]"{t.Fatalf("budget/safe mismatch ready=%d process=%d exit=%d safe=%v delays=%v",ready,processCount,exitCount,safe,delays)}
 pa23CheckReceipts(t,s,id)
 t.Log("REAL_SAFE_MODE_BUDGET_3_PASS")
}
func TestPA23JobObjectOwnedOnly(t *testing.T){
 exe:=filepath.Join(os.Getenv("SystemRoot"),"System32","ping.exe")
 cmdline:=`ping.exe -n 60 127.0.0.1`
 sentinel:=exec.Command(exe,"-n","60","127.0.0.1")
 if e:=sentinel.Start();e!=nil{t.Fatal(e)}
 defer func(){_ = sentinel.Process.Kill();_ = sentinel.Wait()}()
 hSent,e:=windows.OpenProcess(windows.SYNCHRONIZE,false,uint32(sentinel.Process.Pid));if e!=nil{t.Fatal(e)};defer windows.CloseHandle(hSent)
 job,e:=newZeusRuntimeJob();if e!=nil{t.Fatal(e)};defer job.Close()
 h,e:=startZeusSuspended(context.Background(),job,exe,cmdline,filepath.Dir(exe));if e!=nil{t.Fatal(e)};defer syscall.CloseHandle(h)
 if e=job.Close();e!=nil{t.Fatal(e)}
 st,e:=windows.WaitForSingleObject(windows.Handle(h),10000);if e!=nil||st!=windows.WAIT_OBJECT_0{t.Fatal("owned job child remains",st,e)}
 st,e=windows.WaitForSingleObject(hSent,0);if e!=nil||st!=uint32(windows.WAIT_TIMEOUT){t.Fatal("independent sentinel interfered",st,e)}
 t.Log("REAL_JOB_OWNED_TERMINATED_INDEPENDENT_SENTINEL_ALIVE")
}

func TestPA23RealCloseDuringBackoff(t *testing.T){
 s,_,profile:=pa23Fixture(t,0)
 at:=time.Now();var view webview.RecoveryView;var ready int;var delay bool;var safe bool;var testErr error
 o:=&desktopSessionOptions{dataPath:profile,onSafe:func(){safe=true}}
 o.onReady=func(w webview.RecoveryView,g uint64){
  ready++;view=w
  if g!=1{testErr=fmt.Errorf("unexpected recreation after close");w.Destroy();return}
  if _,e:=pa23CrashOwnedBrowser(w,at);e!=nil{testErr=e;w.Destroy()}
 }
 o.onEvent=func(g uint64,source string,kind int32){
  if source=="backoff-ms"{delay=true;view.Destroy()}
 }
 runDesktopSession(s,o)
 if testErr!=nil{t.Fatal(testErr)}
 if ready!=1||!delay||safe{t.Fatal("close did not cancel wait",ready,delay,safe)}
 t.Log("REAL_CLOSE_DURING_BACKOFF_NO_RECREATION")
}

func TestPA23RealScanFinishesDuringBackoff(t *testing.T){
 s,root,profile:=pa23Fixture(t,5000)
 at:=time.Now();var ready int;var id string;var safe bool;var testErr error;var endedDuringWait,activeAtBackoff bool;var delays []int32
 o:=&desktopSessionOptions{dataPath:profile,onSafe:func(){safe=true}}
 o.onReady=func(w webview.RecoveryView,g uint64){
  ready++
  if g>3{testErr=fmt.Errorf("new generation after scanner should have completed in backoff");w.Destroy();return}
  if g==3{
   if !s.startScan(root,false){testErr=fmt.Errorf("scanner not admitted");w.Destroy();return}
   var running bool;id,running,_,_=pa23Current(s);if !running{testErr=fmt.Errorf("scanner not active at start");w.Destroy();return}
  }
  if _,e:=pa23CrashOwnedBrowser(w,at);e!=nil{testErr=e;w.Destroy()}
 }
 o.onEvent=func(g uint64,source string,kind int32){
  if source=="backoff-ms"{delays=append(delays,kind);if g==3{same,running,cancelled,_:=pa23Current(s);activeAtBackoff=same==id&&running&&!cancelled;t.Logf("SCAN_ACTIVE_AT_BACKOFF=%v id=%s",activeAtBackoff,id)}}
  if g==3&&source=="scan-finished-during-backoff"{endedDuringWait=true}
 }
 runDesktopSession(s,o)
 if testErr!=nil{t.Fatal(testErr)}
 if !safe||ready!=3||!endedDuringWait||!activeAtBackoff||fmt.Sprint(delays)!="[1000 2000 4000]"{t.Fatalf("scan completion did not cancel backoff: ready=%d safe=%v ended=%v delays=%v",ready,safe,endedDuringWait,delays)}
 pa23CheckReceipts(t,s,id)
 t.Log("REAL_SCAN_COMPLETED_DURING_BACKOFF_NO_RECREATION")
}
