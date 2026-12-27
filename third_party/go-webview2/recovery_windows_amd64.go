//go:build windows && amd64

package webview2

import (
 "fmt"
 "time"
 "unsafe"
 "github.com/jchv/go-webview2/pkg/edge"
 "github.com/jchv/go-webview2/internal/w32"
 "golang.org/x/sys/windows"
)

// RecoveryView is an opt-in extension used only by the desktop host. Legacy
// consumers retain the original Run/Destroy behavior.
type RecoveryView interface {
 WebView
 AttachRecovery(func(int32),func(int32,uint32),func()) error
 RecoveryBrowserPID()(uint32,error)
 SuspendRecoveryRPC()
 RunManaged(func()bool) bool
 DisposeManaged()error
}
var recoveryUser=windows.NewLazySystemDLL("user32.dll")
var recoveryPeek=recoveryUser.NewProc("PeekMessageW")
var recoveryWait=recoveryUser.NewProc("MsgWaitForMultipleObjectsEx")

func(w *webview) AttachRecovery(failed func(int32),exited func(int32,uint32),closed func())error{
 if w.managed{return fmt.Errorf("recovery already attached")}
 w.managed=true;w.onManagedClose=closed
 e,ok:=w.browser.(*edge.Chromium);if !ok{return fmt.Errorf("Chromium unavailable")}
 remove,err:=e.SubscribeRecovery(failed,exited)
 if err!=nil{return err}
 w.recoveryCleanup=remove;return nil
}
func(w *webview) RecoveryBrowserPID()(uint32,error){
 e,ok:=w.browser.(*edge.Chromium);if !ok{return 0,fmt.Errorf("Chromium unavailable")}
 return e.RecoveryBrowserPID()
}
func(w *webview) SuspendRecoveryRPC(){
 w.rpcSuspended=true
 w.m.Lock();w.dispatchq=nil;w.m.Unlock()
}
// RunManaged pumps messages on the existing STA, including native close during
// backoff, without posting WM_QUIT. The predicate is evaluated outside COM.
func(w *webview) RunManaged(stop func()bool)bool{
 if !w.managed{return false}
 for {
  if w.managedClosed||getWindowContext(w.hwnd)!=w{return false}
  for i:=0;i<64;i++{
   var msg w32.Msg
   got,_,_:=recoveryPeek.Call(uintptr(unsafe.Pointer(&msg)),0,0,0,1)
   if got==0{break}
   if msg.Message==w32.WMQuit{return false}
   if msg.Message==w32.WMApp{
    w.m.Lock();q:=w.dispatchq;w.dispatchq=nil;w.m.Unlock()
    for _,f:=range q{if !w.rpcSuspended&&!w.managedClosed{f()}}
   }else{
    _,_,_=w32.User32TranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
    _,_,_=w32.User32DispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
   }
   if w.managedClosed||getWindowContext(w.hwnd)!=w{return false}
  }
  if stop(){return true}
  // QS_ALLINPUT, MWMO_INPUTAVAILABLE. A bounded wait also notices scan completion.
  ret,_,_:=recoveryWait.Call(0,0,uintptr((25*time.Millisecond)/time.Millisecond),0x04ff,4)
  if uint32(ret)==0xffffffff{return false}
 }
}
func(w *webview) DisposeManaged()error{
 w.SuspendRecoveryRPC();w.managedClosed=true
 var err error
 if w.recoveryCleanup!=nil{err=w.recoveryCleanup();w.recoveryCleanup=nil}
 if e,ok:=w.browser.(*edge.Chromium);ok{
  if e2:=e.CloseRecoveryController();err==nil{err=e2}
 }
 if getWindowContext(w.hwnd)==w{_,_,_=w32.User32DestroyWindow.Call(w.hwnd)}
 return err
}
