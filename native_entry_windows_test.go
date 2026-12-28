//go:build windows && labnativeentry

package main

import (
 "context"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "strings"
 "sync/atomic"
 "syscall"
 "testing"
 "time"
 "unsafe"
 webview "github.com/jchv/go-webview2"
 "github.com/zeuvoryx/zeuvoryx/engine"
)

func TestNativeEntryPixels(t *testing.T){
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 source,e:=entryPixels(entryOriginal,entryRGBZlib);if e!=nil{t.Fatal(e)}
 if _,e=entryPixels(nil,entryRGBZlib);e==nil{t.Fatal("absent source accepted")}
 bad:=append([]byte(nil),entryOriginal...);bad[0]^=1
 if _,e=entryPixels(bad,entryRGBZlib);e==nil{t.Fatal("tampered source accepted")}
 bad=append([]byte(nil),entryRGBZlib...);bad[0]^=1
 if _,e=entryPixels(entryOriginal,bad);e==nil{t.Fatal("tampered cache accepted")}
 s,e:=newEntrySurface(source);if e!=nil{t.Fatal(e)};defer s.close()
 compare:=func(a,b []byte)[2]int{
  var changed [2]int;outside:=0
  for i:=0;i<len(a);i+=4{
   if a[i]==b[i]&&a[i+1]==b[i+1]&&a[i+2]==b[i+2]&&a[i+3]==b[i+3]{continue}
   x,y:=int32((i/4)%entryWidth),int32((i/4)/entryWidth);inside:=false
   for j,r:=range entryYearAreas{if x>=r.Left&&x<r.Right&&y>=r.Top&&y<r.Bottom{changed[j]++;inside=true;break}}
   if !inside{outside++}
  }
  if outside!=0||changed[0]==0||changed[1]==0{t.Fatalf("outside=%d inside=%v",outside,changed)};return changed
 }
 if e=s.paintYear(2026);e!=nil{t.Fatal(e)}
 a:=append([]byte(nil),s.pixels...);n1:=compare(source,a)
 if e=s.paintYear(2027);e!=nil{t.Fatal(e)}
 b:=append([]byte(nil),s.pixels...);n2:=compare(source,b);n3:=compare(a,b)
 if e=s.paintYear(0);e==nil{t.Fatal("invalid year accepted")}
 before:=time.Date(2026,12,31,23,59,59,0,time.Local)
 if before.Year()!=2026||before.Add(time.Second).Year()!=2027{t.Fatal("local year boundary")}
 t.Logf("NATIVE_ENTRY_EXACT_PIXELS outside=0 inside_2026=%v inside_2027=%v rollover=%v source/cache tamper refused",n1,n2,n3)
}

func entryWindowRect(hwnd uintptr)(entryRect,error){var r entryRect;if eU("GetWindowRect",hwnd,ePtr(unsafe.Pointer(&r)))==0{return r,fmt.Errorf("GetWindowRect")};return r,nil}
func nativeControlIdentity(hwnd uintptr,name string)error{
 var buf [128]uint16
 if eU("GetClassNameW",hwnd,ePtr(unsafe.Pointer(&buf[0])),uintptr(len(buf)))==0||!strings.EqualFold(syscall.UTF16ToString(buf[:]),"Button"){return fmt.Errorf("not a native BUTTON")}
 buf=[128]uint16{}
 if eU("GetWindowTextW",hwnd,ePtr(unsafe.Pointer(&buf[0])),uintptr(len(buf)))==0||syscall.UTF16ToString(buf[:])!=name{return fmt.Errorf("unexpected native control label: %s",syscall.UTF16ToString(buf[:]))}
 if eU("GetWindowLongPtrW",hwnd,uintptr(^uint(15)))&0x10000==0{return fmt.Errorf("native control lacks tab stop")}
 return nil
}
func checkEntryGeometry(w *nativeEntryWindow)error{
 var client entryRect;var origin entryPoint
 if eU("GetClientRect",w.hwnd,ePtr(unsafe.Pointer(&client)))==0||eU("ClientToScreen",w.hwnd,ePtr(unsafe.Pointer(&origin)))==0{return fmt.Errorf("native client geometry unavailable")}
 f:=entryFit(client.w(),client.h())
 if f.w()<=0||f.h()<=0||f.Left<0||f.Top<0||f.Right>client.Right||f.Bottom>client.Bottom{return fmt.Errorf("art not contained: %v",f)}
 for _,b:=range []struct{hwnd uintptr;name string;source entryRect}{{w.confirm,"Confirmar",entryConfirmArt},{w.cancel,"Cancelar",entryCancelArt}}{
  if e:=nativeControlIdentity(b.hwnd,b.name);e!=nil{return e}
  r,e:=entryWindowRect(b.hwnd);if e!=nil{return e}
  want:=entryTransform(f,b.source)
  r.Left-=origin.X;r.Right-=origin.X;r.Top-=origin.Y;r.Bottom-=origin.Y
  if r!=want||r.w()<35||r.h()<14||r.Left<0||r.Top<0||r.Right>client.Right||r.Bottom>client.Bottom{return fmt.Errorf("%s outside image or illegible: %v vs %v client=%v",b.name,r,want,client)}
 }
 return nil
}
func entryCapture(w *nativeEntryWindow,out string)error{
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,"pwsh","-NoProfile","-NonInteractive","-File","lab/shortcut12_capture.ps1","-Hwnd",fmt.Sprint(w.hwnd),"-Out",out);cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
 if e:=cmd.Run();e!=nil{return e};if a,e:=os.Stat(out);e!=nil||a.Size()==0{return fmt.Errorf("native capture missing")};return nil
}

// Run the real native message loop on its STA-like locked UI thread. Drive only its own HWND.
func driveNativeEntry(t *testing.T,clock func()time.Time,drive func(*nativeEntryWindow)error,want bool){
 t.Helper()
 receipt:=make(chan error,1);done:=make(chan struct{})
 accepted,e:=showNativeEntry(clock,func(w *nativeEntryWindow){
  go func(){
   err:=drive(w)
   receipt<-err
   if err!=nil{eU("PostMessageW",w.hwnd,0x0010,0,0)}
  }()
  go func(hwnd uintptr){select{case <-done:return;case <-time.After(42*time.Second):if eU("IsWindow",hwnd)!=0{eU("PostMessageW",hwnd,0x0010,0,0)}}}(w.hwnd)
 });close(done)
 if e!=nil{t.Fatal(e)}
 select{case e:=<-receipt:if e!=nil{t.Fatal(e)};case <-time.After(2*time.Second):t.Fatal("native driver failed to return")}
 if accepted!=want{t.Fatalf("native decision %v want %v",accepted,want)}
}
func TestNativeEntryActualControls(t *testing.T){
 output:=os.Getenv("NATIVE_ENTRY_CAPTURE_DIR");if output==""{t.Fatal("missing capture directory")}
 var clock atomic.Int64
 now:=func()time.Time{n:=clock.Load();if n==0{return time.Now()};return time.Unix(0,n)}
 driveNativeEntry(t,now,func(w *nativeEntryWindow)error{
  time.Sleep(150*time.Millisecond)
  if w.year.Load()!=int32(time.Now().Year()){return fmt.Errorf("actual local year mismatch")}
  clock.Store(time.Date(2026,12,31,23,59,59,0,time.Local).UnixNano())
  time.Sleep(1200*time.Millisecond)
  if w.year.Load()!=2026{return fmt.Errorf("pre-rollover year not rendered")}
  clock.Store(time.Date(2027,1,1,0,0,0,0,time.Local).UnixNano())
  deadline:=time.Now().Add(3*time.Second)
  for w.year.Load()!=2027&&time.Now().Before(deadline){time.Sleep(50*time.Millisecond)}
  if w.year.Load()!=2027{return fmt.Errorf("native WM_TIMER failed to update year")}
  actual:=eU("GetDpiForWindow",w.hwnd)
  for _,dpi:=range []uint32{96,120,144}{
   rect,e:=entryWindowRect(w.hwnd);if e!=nil{return e}
   rect.Right=rect.Left+int32(420*dpi/96);rect.Bottom=rect.Top+int32(580*dpi/96)
   // Synchronous message on this fixture's actual HWND: deliberately not a claim
   // of changing OS monitor DPI, which remains measured separately.
   eU("SendMessageW",w.hwnd,0x02E0,uintptr(dpi)|uintptr(dpi)<<16,ePtr(unsafe.Pointer(&rect)));runtime.KeepAlive(&rect)
   time.Sleep(120*time.Millisecond)
   if w.dpi.Load()!=dpi{return fmt.Errorf("WM_DPICHANGED not handled: %d",dpi)}
   if e=checkEntryGeometry(w);e!=nil{return e}
   out:=filepath.Join(output,fmt.Sprintf("native-entry-%d.png",dpi))
   if e=entryCapture(w,out);e!=nil{return fmt.Errorf("capture %d: %w",dpi,e)}
   window,_:=entryWindowRect(w.hwnd)
   fmt.Printf("NATIVE_ENTRY_DPI_MESSAGE %d actual_monitor_dpi=%d outer=%dx%d live native screenshot\n",dpi,actual,window.w(),window.h())
  }
  eU("SendMessageW",w.confirm,0x00F5,0,0) // BM_CLICK
  return nil
 },true)
 cases:=[]struct{name string;want bool;drive func(*nativeEntryWindow)}{
  {"Cancelar click",false,func(w *nativeEntryWindow){eU("SendMessageW",w.cancel,0x00F5,0,0)}},
  {"Enter default",true,func(w *nativeEntryWindow){eU("PostMessageW",w.confirm,0x0100,0x0D,0)}},
  {"Esc",false,func(w *nativeEntryWindow){eU("PostMessageW",w.confirm,0x0100,0x1B,0)}},
  {"Tab then Enter on Cancelar",false,func(w *nativeEntryWindow){eU("PostMessageW",w.confirm,0x0100,0x09,0);eU("PostMessageW",w.cancel,0x0100,0x0D,0)}},
  {"window close",false,func(w *nativeEntryWindow){eU("PostMessageW",w.hwnd,0x0010,0,0)}},
 }
 for _,tc:=range cases{t.Run(tc.name,func(t *testing.T){driveNativeEntry(t,time.Now,func(w *nativeEntryWindow)error{
  if e:=checkEntryGeometry(w);e!=nil{return e};tc.drive(w);return nil
 },tc.want)})}
 t.Log("NATIVE_ENTRY_REAL_CONFIRM_CANCEL_ENTER_ESC_TAB_CLOSE_AND_YEAR_PASS")
}
func TestNativeEntryBeforeWebView(t *testing.T){
 // Verify the actual entry point retains the gate before scanner/state/WebView;
 // explicit version and CLI scan branches remain untouched.
 raw,e:=os.ReadFile("main.go");if e!=nil{t.Fatal(e)}
 s:=string(raw);i:=strings.Index(s,"func main()");if i<0{t.Fatal("main missing")};s=s[i:]
 gate:=strings.Index(s,"&& *scan == \"\" && !nativeEntryGate()")
 if gate<0||strings.Index(s,"if *version")>gate||strings.Index(s,"s := engine.New()")<gate||strings.Index(s,"runDesktop(state, *auto)")<gate{t.Fatal("entry gate ordering differs")}
 // Only after a real affirmative native decision may this native test invoke
 // the unchanged product WebView path. No other WebView tests are rerun.
 driveNativeEntry(t,time.Now,func(w *nativeEntryWindow)error{eU("SendMessageW",w.confirm,0x00F5,0,0);return nil},true)
 t.Setenv("LOCALAPPDATA",t.TempDir());t.Setenv("APPDATA",t.TempDir());t.Setenv("USERPROFILE",t.TempDir())
 if _,e:=newMusic19Store().save(8,true);e!=nil{t.Fatal(e)}
 st:=&State{scanner:engine.New(),quarantine:&engine.Quarantine{Dir:t.TempDir()}}
 var seen atomic.Bool
 o:=&desktopSessionOptions{dataPath:t.TempDir(),onSafe:func(){},onReady:func(v webview.RecoveryView,g uint64){if g==1{seen.Store(true)};desktopUser.NewProc("PostMessageW").Call(uintptr(v.Window()),0x0010,0,0)}}
 runDesktopSession(st,o)
 if !seen.Load(){t.Fatal("product WebView did not reach the real ready boundary after confirmation")}
 t.Log("NATIVE_ENTRY_GATE_BEFORE_SCANNER_AND_REAL_WEBVIEW_CONFIRMED")
}
