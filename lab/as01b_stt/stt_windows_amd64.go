//go:build windows && amd64

// Package stt is the bounded native capture/recognition core. The caller must
// provide a verified, leased runtime directory. No network or persistent audio.
package stt

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "path/filepath"
 "runtime"
 "sync"
 "math"
 "strings"
 "sync/atomic"
 "syscall"
 "time"
 "unicode/utf8"
 "unsafe"
)

const (
 Rate = 16000
 MaxSeconds = 6
 maxPCM = Rate*2*MaxSeconds
)
var (
 ErrUnavailable = errors.New("local audio unavailable")
 ErrInvalid = errors.New("invalid audio request")
)
type waveFormat struct {
 Format, Channels uint16
 Rate, AvgBytes uint32
 Align, Bits, Extra uint16
}
type waveHeader struct {
 Data uintptr
 Length, Recorded uint32
 User uintptr
 Flags, Loops uint32
 Next, Reserved uintptr
}
var (
 kernel = syscall.NewLazyDLL("kernel32.dll")
 alloc = kernel.NewProc("VirtualAlloc")
 free = kernel.NewProc("VirtualFree")
 loadLibrary = kernel.NewProc("LoadLibraryExW")
 getProc = kernel.NewProc("GetProcAddress")
 freeLibrary = kernel.NewProc("FreeLibrary")
)
func systemDLL(name string) (*syscall.DLL,error) {
 var buf [32768]uint16
 n,_,_:=kernel.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)))
 if n==0||n>=uintptr(len(buf)){return nil,ErrUnavailable}
 return syscall.LoadDLL(filepath.Join(syscall.UTF16ToString(buf[:n]),name))
}
func validDuration(d time.Duration) bool {return d>=time.Second && d<=MaxSeconds*time.Second && d%time.Second==0}

// Capture captures the default input only after the caller's explicit consent.
// One fixed buffer, no file, no callback, and reset/unprepare/close on every exit.
var captureMu sync.Mutex
var captureBroken bool
var winmmOnce sync.Once
var winmm *syscall.DLL
var winmmErr error
func Capture(ctx context.Context, duration time.Duration, consent bool) ([]byte,error) {
 if !consent||!validDuration(duration){return nil,ErrInvalid}
 if err:=ctx.Err();err!=nil{return nil,err}
 if !captureMu.TryLock(){return nil,ErrUnavailable};defer captureMu.Unlock()
 if captureBroken{return nil,ErrUnavailable}
 winmmOnce.Do(func(){winmm,winmmErr=systemDLL("winmm.dll")})
 if winmmErr!=nil{return nil,ErrUnavailable}
 return capture(ctx,duration,winmm)
}
func capture(ctx context.Context,duration time.Duration,dll *syscall.DLL)(out []byte,err error){
 names:=[]string{"waveInOpen","waveInPrepareHeader","waveInAddBuffer","waveInStart","waveInReset","waveInUnprepareHeader","waveInClose"}
 p:=make([]*syscall.Proc,len(names));for i,n:=range names {p[i],err=dll.FindProc(n);if err!=nil{return nil,ErrUnavailable}}
 size:=uintptr(duration/time.Second)*Rate*2
 hSize:=unsafe.Sizeof(waveHeader{})
 mem,_,_:=alloc.Call(0,hSize+size,0x3000,4)
 if mem==0{return nil,ErrUnavailable}
 safeFree:=true
 defer func(){if safeFree{free.Call(mem,0,0x8000)}}()
 hdr:=(*waveHeader)(unsafe.Pointer(mem));hdr.Data=mem+hSize;hdr.Length=uint32(size)
 f:=waveFormat{Format:1,Channels:1,Rate:Rate,AvgBytes:Rate*2,Align:2,Bits:16}
 var handle uintptr
 rc,_,_:=p[0].Call(uintptr(unsafe.Pointer(&handle)),0xffffffff,uintptr(unsafe.Pointer(&f)),0,0,0)
 runtime.KeepAlive(f)
 if rc!=0{return nil,ErrUnavailable}
 prepared:=false
 defer func(){
  // Reset before unprepare; do not free any driver-owned memory on failure.
  reset,_,_:=p[4].Call(handle)
  var unprepare uintptr
  if prepared{unprepare,_,_=p[5].Call(handle,mem,hSize)}
  closed,_,_:=p[6].Call(handle)
  if reset!=0||unprepare!=0||closed!=0{safeFree=false;captureBroken=true;out=nil;err=fmt.Errorf("audio cleanup failed")}
 }()
 if rc,_,_=p[1].Call(handle,mem,hSize);rc!=0{return nil,ErrUnavailable};prepared=true
 if rc,_,_=p[2].Call(handle,mem,hSize);rc!=0{return nil,ErrUnavailable}
 if ctx.Err()!=nil{return nil,ctx.Err()}
 if rc,_,_=p[3].Call(handle);rc!=0{return nil,ErrUnavailable}
 timer:=time.NewTimer(duration+2*time.Second);defer timer.Stop()
 tick:=time.NewTicker(20*time.Millisecond);defer tick.Stop()
 for {
  if atomic.LoadUint32(&hdr.Flags)&1!=0{
   if ctx.Err()!=nil{return nil,ctx.Err()}
   count:=atomic.LoadUint32(&hdr.Recorded)
   if count==0||count>uint32(size)||count%2!=0{return nil,ErrUnavailable}
   out=append([]byte(nil),unsafe.Slice((*byte)(unsafe.Pointer(hdr.Data)),int(count))...)
   return out,nil
  }
  select{case <-ctx.Done():return nil,ctx.Err();case <-timer.C:return nil,ErrUnavailable;case <-tick.C:}
 }
}
// RecognizePCM decodes 16 kHz mono signed PCM. Caller must hold read-only
// integrity leases for the DLL, its dependencies and the selected model.
// Run in a bounded worker process in the product, never directly on UI thread.
func RecognizePCM(ctx context.Context, dllPath, modelPath string, pcm []byte) (string,error) {
 if len(pcm)==0||len(pcm)>maxPCM||len(pcm)%2!=0||!filepath.IsAbs(dllPath)||!filepath.IsAbs(modelPath)||!strings.EqualFold(filepath.Base(dllPath),"libvosk.dll"){return "",ErrInvalid}
 if ctx.Err()!=nil{return "",ctx.Err()}
 ptr,err:=syscall.UTF16PtrFromString(dllPath);if err!=nil{return "",ErrInvalid}
 h,_,_:=loadLibrary.Call(uintptr(unsafe.Pointer(ptr)),0,0x1100);runtime.KeepAlive(ptr)
 if h==0{return "",ErrUnavailable};defer freeLibrary.Call(h)
 names:=[]string{"vosk_set_log_level","vosk_model_new","vosk_model_free","vosk_recognizer_new","vosk_recognizer_accept_waveform","vosk_recognizer_result","vosk_recognizer_final_result","vosk_recognizer_free"}
 p:=make([]uintptr,len(names))
 for i,n:=range names{b,_:=syscall.BytePtrFromString(n);p[i],_,_=getProc.Call(h,uintptr(unsafe.Pointer(b)));runtime.KeepAlive(b);if p[i]==0{return "",ErrUnavailable}}
 // Windows x64 float arguments use XMM registers. Go SyscallN supports float
 // bit patterns in both integer and floating registers on Windows amd64.
 call:=func(i int,args ...uintptr)uintptr{r,_,_:=syscall.SyscallN(p[i],args...);return r}
 call(0,uintptr(^uint32(0)))
 path,err:=syscall.BytePtrFromString(modelPath);if err!=nil{return "",ErrInvalid}
 model:=call(1,uintptr(unsafe.Pointer(path)));runtime.KeepAlive(path);if model==0{return "",ErrUnavailable};defer call(2,model)
 rec:=call(3,model,uintptr(math.Float32bits(Rate)));if rec==0{return "",ErrUnavailable};defer call(7,rec)
 var parts []string
 read:=func(addr uintptr)error{
  if addr==0{return ErrUnavailable};buf:=make([]byte,0,256)
  for i:=uintptr(0);i<65536;i++{b:=*(*byte)(unsafe.Pointer(addr+i));if b==0{var r struct{Text string `json:"text"`};if json.Unmarshal(buf,&r)!=nil||!utf8.ValidString(r.Text)||len(r.Text)>8192{return ErrUnavailable};parts=append(parts,r.Text);return nil};buf=append(buf,b)}
  return ErrUnavailable
 }
 for start:=0;start<len(pcm);start+=8000{
  if ctx.Err()!=nil{return "",ctx.Err()}
  end:=start+8000;if end>len(pcm){end=len(pcm)}
  r:=int32(call(4,rec,uintptr(unsafe.Pointer(&pcm[start])),uintptr(end-start)));runtime.KeepAlive(pcm)
  if r<0{return "",ErrUnavailable};if r==1{if err:=read(call(5,rec));err!=nil{return "",err}}
 }
 if err:=read(call(6,rec));err!=nil{return "",err}
 if ctx.Err()!=nil{return "",ctx.Err()}
 return strings.TrimSpace(strings.Join(parts," ")),nil
}
