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
 "unsafe"
)
func TestCaptureBoundaries(t *testing.T){
 if unsafe.Sizeof(waveHeader{})!=48{t.Fatalf("unexpected WAVEHDR layout: %d",unsafe.Sizeof(waveHeader{}))}
 if _,e:=Capture(context.Background(),time.Second,false);!errors.Is(e,ErrInvalid){t.Fatalf("consent absent: %v",e)}
 if _,e:=Capture(context.Background(),7*time.Second,true);!errors.Is(e,ErrInvalid){t.Fatalf("duration: %v",e)}
 ctx,cancel:=context.WithCancel(context.Background());cancel()
 if _,e:=Capture(ctx,time.Second,true);!errors.Is(e,context.Canceled){t.Fatalf("cancelled request: %v",e)}
 if _,e:=RecognizePCM(context.Background(),"","",[]byte{1});!errors.Is(e,ErrInvalid){t.Fatalf("invalid PCM: %v",e)}
}
func TestPinnedRuntimeReal(t *testing.T){
 root:=os.Getenv("ZEUS_STT_LAB_ROOT")
 if root==""{t.Skip("LAB staging unavailable")}
 dll,err:=filepath.Glob(filepath.Join(root,"engine","*","libvosk.dll"));if err!=nil||len(dll)!=1{t.Fatalf("DLL inventory: %v %v",dll,err)}
 for _,lang:=range []string{"pt","en","es"}{
  t.Run(lang,func(t *testing.T){
   models,e:=filepath.Glob(filepath.Join(root,lang,"*"));if e!=nil||len(models)!=1{t.Fatalf("model inventory: %v %v",models,e)}
   ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
   silence,e:=RecognizePCM(ctx,dll[0],models[0],make([]byte,Rate*2*2))
   if e!=nil||silence!=""{t.Fatalf("silence: %q %v",silence,e)}
   t.Logf("AS01B_GO_VOSK_SILENCE_PASS %s",lang)
   if lang=="en"{
    pcm,e:=os.ReadFile(filepath.Join(root,"en.pcm"));if e!=nil{t.Fatal(e)}
    text,e:=RecognizePCM(ctx,dll[0],models[0],pcm);if e!=nil||!strings.Contains(text,"hello"){t.Fatalf("actual speech: %q %v",text,e)}
    t.Logf("AS01B_GO_VOSK_SPEECH_PASS %s: %s",lang,text)
   }
  })
 }
}
