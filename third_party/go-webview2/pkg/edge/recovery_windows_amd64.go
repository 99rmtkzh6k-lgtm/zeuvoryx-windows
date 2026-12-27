//go:build windows && amd64

package edge

import (
 "fmt"
 "sync"
 "syscall"
 "unsafe"
)

// Native COM handler objects contain only the vtable pointer in CoTaskMem.
// The Go callback and reference count live in a registry keyed by that address.
type recoveryHandler struct {
 iid syscall.GUID
 refs uint32
 callback func(uintptr)
}
var recoveryHandlers = struct{sync.Mutex; m map[uintptr]*recoveryHandler}{m:make(map[uintptr]*recoveryHandler)}
var recoveryOle=syscall.NewLazyDLL("ole32.dll")
var recoveryAlloc=recoveryOle.NewProc("CoTaskMemAlloc")
var recoveryFree=recoveryOle.NewProc("CoTaskMemFree")
var iidUnknownRecovery=syscall.GUID{Data4:[8]byte{0xc0,0,0,0,0,0,0,0x46}}
var iidProcessFailedRecovery=syscall.GUID{Data1:0x79e0aea4,Data2:0x990b,Data3:0x42d9,Data4:[8]byte{0xaa,0x1d,0x0f,0xcc,0x2e,0x5b,0xc7,0xf1}}
var iidBrowserExitedRecovery=syscall.GUID{Data1:0xfa504257,Data2:0xa216,Data3:0x4911,Data4:[8]byte{0xa8,0x60,0xfe,0x88,0x25,0x71,0x28,0x61}}
var iidEnvironment5Recovery=syscall.GUID{Data1:0x319e423d,Data2:0xe0d7,Data3:0x4b8d,Data4:[8]byte{0x92,0x54,0xae,0x94,0x75,0xde,0x9b,0x17}}

func recoveryQuery(this,iid,out uintptr)uintptr{
 if out==0{return 0x80004003}
 *(*uintptr)(unsafe.Pointer(out))=0
 if iid==0{return 0x80004003}
 recoveryHandlers.Lock();defer recoveryHandlers.Unlock()
 h:=recoveryHandlers.m[this];if h==nil{return 0x80004002}
 id:=*(*syscall.GUID)(unsafe.Pointer(iid))
 if id!=iidUnknownRecovery&&id!=h.iid{return 0x80004002}
 h.refs++;*(*uintptr)(unsafe.Pointer(out))=this;return 0
}
func recoveryAddRef(this uintptr)uintptr{
 recoveryHandlers.Lock();defer recoveryHandlers.Unlock()
 h:=recoveryHandlers.m[this];if h==nil{return 0};h.refs++;return uintptr(h.refs)
}
func recoveryRelease(this uintptr)uintptr{
 recoveryHandlers.Lock()
 h:=recoveryHandlers.m[this];if h==nil{recoveryHandlers.Unlock();return 0}
 h.refs--;n:=h.refs
 if n==0{delete(recoveryHandlers.m,this)}
 recoveryHandlers.Unlock()
 if n==0{recoveryFree.Call(this)}
 return uintptr(n)
}
func recoveryInvoke(this,sender,args uintptr)uintptr{
 recoveryHandlers.Lock()
 var cb func(uintptr)
 if h:=recoveryHandlers.m[this];h!=nil{cb=h.callback}
 recoveryHandlers.Unlock()
 if cb!=nil&&args!=0{cb(args)}
 return 0
}
var recoveryVtable=[4]uintptr{syscall.NewCallback(recoveryQuery),syscall.NewCallback(recoveryAddRef),syscall.NewCallback(recoveryRelease),syscall.NewCallback(recoveryInvoke)}
func newRecoveryHandler(iid syscall.GUID,cb func(uintptr))(uintptr,error){
 p,_,_:=recoveryAlloc.Call(unsafe.Sizeof(uintptr(0)));if p==0{return 0,fmt.Errorf("COM handler allocation failed")}
 *(*uintptr)(unsafe.Pointer(p))=uintptr(unsafe.Pointer(&recoveryVtable[0]))
 recoveryHandlers.Lock();recoveryHandlers.m[p]=&recoveryHandler{iid:iid,refs:1,callback:cb};recoveryHandlers.Unlock()
 return p,nil
}
func disableRecoveryHandler(p uintptr){
 recoveryHandlers.Lock();defer recoveryHandlers.Unlock()
 if h:=recoveryHandlers.m[p];h!=nil{h.callback=nil}
}
func recoveryMethod(p uintptr,slot int)ComProc{
 return (*[128]ComProc)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(p))))[slot]
}
func recoveryHR(stage string,hr uintptr)error{if failedHRESULT(hr){return fmt.Errorf("%s: HRESULT 0x%08x",stage,uint32(hr))};return nil}
func (e *Chromium) RecoveryBrowserPID()(uint32,error){
 if e.webview==nil{return 0,fmt.Errorf("WebView unavailable")}
 var pid uint32
 hr,_,_:=e.webview.vtbl.GetBrowserProcessID.Call(uintptr(unsafe.Pointer(e.webview)),uintptr(unsafe.Pointer(&pid)))
 if err:=recoveryHR("get_BrowserProcessId",hr);err!=nil{return 0,err}
 if pid==0{return 0,fmt.Errorf("browser PID unavailable")};return pid,nil
}

// SubscribeRecovery is called on the STA. Neither callback closes a controller
// nor runs a message pump. BrowserExited carries the actual browser process ID.
func(e *Chromium) SubscribeRecovery(failed func(int32),exited func(int32,uint32))(func()error,error){
 if e.webview==nil||e.environment==nil{return nil,fmt.Errorf("WebView environment unavailable")}
 view:=uintptr(unsafe.Pointer(e.webview));env:=uintptr(unsafe.Pointer(e.environment))
 var env5 uintptr
 hr,_,_:=e.environment.vtbl.QueryInterface.Call(env,uintptr(unsafe.Pointer(&iidEnvironment5Recovery)),uintptr(unsafe.Pointer(&env5)))
 if err:=recoveryHR("QueryInterface ICoreWebView2Environment5",hr);err!=nil{return nil,err}
 if env5==0{return nil,fmt.Errorf("Environment5 missing")}
 hr1:=func(method string,hr uintptr)error{return recoveryHR(method,hr)}
 var pToken,bToken _EventRegistrationToken
 var p,b uintptr
 pAdded,bAdded:=false,false
 var once sync.Once
 var cleanupErr error
 cleanup:=func()error{
  once.Do(func(){
   if p!=0{disableRecoveryHandler(p)}
   if b!=0{disableRecoveryHandler(b)}
   if pAdded {r,_,_:=e.webview.vtbl.RemoveProcessFailed.Call(view,uintptr(pToken.Value));if err:=hr1("remove_ProcessFailed",r);err!=nil{cleanupErr=err}}
   if bAdded {r,_,_:=recoveryMethod(env5,13).Call(env5,uintptr(bToken.Value));if err:=hr1("remove_BrowserProcessExited",r);err!=nil&&cleanupErr==nil{cleanupErr=err}}
   if p!=0{recoveryRelease(p)}
   if b!=0{recoveryRelease(b)}
   recoveryMethod(env5,2).Call(env5)
  });return cleanupErr
 }
 var err error
 p,err=newRecoveryHandler(iidProcessFailedRecovery,func(args uintptr){
  var kind int32
  r,_,_:=recoveryMethod(args,3).Call(args,uintptr(unsafe.Pointer(&kind)))
  if failedHRESULT(r){failed(-1);return};failed(kind)
 });if err!=nil{cleanup();return nil,err}
 hr,_,_=e.webview.vtbl.AddProcessFailed.Call(view,p,uintptr(unsafe.Pointer(&pToken)))
 if err=recoveryHR("add_ProcessFailed",hr);err!=nil{cleanup();return nil,err};pAdded=true
 b,err=newRecoveryHandler(iidBrowserExitedRecovery,func(args uintptr){
  var kind int32;var pid uint32
  r,_,_:=recoveryMethod(args,3).Call(args,uintptr(unsafe.Pointer(&kind)))
  if failedHRESULT(r){exited(-1,0);return}
  r,_,_=recoveryMethod(args,4).Call(args,uintptr(unsafe.Pointer(&pid)))
  if failedHRESULT(r){exited(-1,0);return};exited(kind,pid)
 });if err!=nil{cleanup();return nil,err}
 hr,_,_=recoveryMethod(env5,12).Call(env5,b,uintptr(unsafe.Pointer(&bToken)))
 if err=recoveryHR("add_BrowserProcessExited",hr);err!=nil{cleanup();return nil,err};bAdded=true
 return cleanup,nil
}

// CloseRecoveryController is called only outside native event callbacks on STA.
// Existing core references: GetCoreWebView2 + the historical explicit AddRef.
func(e *Chromium) CloseRecoveryController()error{
 e.MessageCallback=nil;e.NavigationCompletedCallback=nil;e.AcceleratorKeyCallback=nil;e.WebResourceRequestedCallback=nil
 var err error
 if c:=e.controller;c!=nil{
  hr,_,_:=c.vtbl.Close.Call(uintptr(unsafe.Pointer(c)))
  // On browser failure the runtime may already have closed the controller.
  if failedHRESULT(hr){err=recoveryHR("controller.Close",hr)}
 }
 if v:=e.webview;v!=nil{v.vtbl.Release.Call(uintptr(unsafe.Pointer(v)));v.vtbl.Release.Call(uintptr(unsafe.Pointer(v)));e.webview=nil}
 if c:=e.controller;c!=nil{c.vtbl.Release.Call(uintptr(unsafe.Pointer(c)));e.controller=nil}
 if env:=e.environment;env!=nil{env.vtbl.Release.Call(uintptr(unsafe.Pointer(env)));e.environment=nil}
 return err
}
