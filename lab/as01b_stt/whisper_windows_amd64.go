//go:build windows && amd64

package stt

import (
 "bytes"
 "context"
 "path/filepath"
 "runtime"
 "strings"
 "syscall"
 "time"
 "unicode/utf8"
 "unsafe"
)

// RecognizeWhisperPCM is for the isolated single-use worker. Its caller must
// verify and lease the entire runtime inventory before loading any DLL.
// The LAB desktop does not select this runtime until that integration gate.
func RecognizeWhisperPCM(ctx context.Context, root, language string, pcm []byte)(string,error){
 if !filepath.IsAbs(root)||filepath.Clean(root)!=root||(language!="pt"&&language!="en")||len(pcm)==0||len(pcm)>maxPCM||len(pcm)%2!=0{return "",ErrInvalid}
 if err:=ctx.Err();err!=nil{return "",err}
 bin:=filepath.Join(root,"whisper","bin")
 wchar,e:=syscall.UTF16PtrFromString(bin);if e!=nil{return "",ErrInvalid}
 bin8,e:=syscall.BytePtrFromString(bin);if e!=nil{return "",ErrInvalid}
 model,e:=syscall.BytePtrFromString(filepath.Join(root,"whisper","models","ggml-small-q5_1.bin"));if e!=nil{return "",ErrInvalid}
 vad,e:=syscall.BytePtrFromString(filepath.Join(root,"whisper","models","ggml-silero-v5.1.2.bin"));if e!=nil{return "",ErrInvalid}
 lang,_:=syscall.BytePtrFromString(language)
 dll,e:=syscall.UTF16PtrFromString(filepath.Join(bin,"ZeusWhisperBridge.dll"));if e!=nil{return "",ErrInvalid}
 h,_,_:=loadLibrary.Call(uintptr(unsafe.Pointer(dll)),0,0x900);runtime.KeepAlive(dll);if h==0{return "",ErrUnavailable}
 // Retain the module until the single-use worker exits.
 name,_:=syscall.BytePtrFromString("zvx_whisper_pcm")
 p,_,_:=getProc.Call(h,uintptr(unsafe.Pointer(name)));runtime.KeepAlive(name);if p==0{return "",ErrUnavailable}
 budget:=25*time.Second
 if d,ok:=ctx.Deadline();ok&&time.Until(d)<budget{budget=time.Until(d)}
 if budget<time.Millisecond{return "",context.DeadlineExceeded}
 out:=make([]byte,8193);defer clear(out)
 rc,_,_:=syscall.SyscallN(p,uintptr(unsafe.Pointer(wchar)),uintptr(unsafe.Pointer(bin8)),uintptr(unsafe.Pointer(model)),uintptr(unsafe.Pointer(vad)),uintptr(unsafe.Pointer(lang)),uintptr(unsafe.Pointer(&pcm[0])),uintptr(len(pcm)/2),uintptr(unsafe.Pointer(&out[0])),uintptr(len(out)),uintptr(budget/time.Millisecond))
 runtime.KeepAlive(wchar);runtime.KeepAlive(bin8);runtime.KeepAlive(model);runtime.KeepAlive(vad);runtime.KeepAlive(lang);runtime.KeepAlive(pcm);runtime.KeepAlive(out)
 if err:=ctx.Err();err!=nil{return "",err}
 if rc==1{return "",nil};if rc!=0{return "",ErrUnavailable}
 end:=bytes.IndexByte(out,0);if end<0||!utf8.Valid(out[:end]){return "",ErrUnavailable}
 return strings.TrimSpace(string(out[:end])),nil
}
