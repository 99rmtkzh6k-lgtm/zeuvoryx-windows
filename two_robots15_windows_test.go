//go:build windows && labrobots15

package main

import (
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "testing"
 "time"
 "unsafe"

 webview "github.com/jchv/go-webview2"
 "github.com/zeuvoryx/zeuvoryx/engine"
)

// Lab only: actual native State, native WebView2, production-generated desktop.
// No mocked scanner response, no new product binding, no ClamAV download.
func TestTwoRobots15Native(t *testing.T) {
 out:=os.Getenv("ROBOT15_OUT")
 if out==""{t.Fatal("missing evidence directory")}
 t.Setenv("APPDATA",t.TempDir())
 root:=t.TempDir()
 data:=bytes.Repeat([]byte("benign item 15 independent robot scan fixture\n"),32768)
 for i:=0;i<256;i++{if e:=os.WriteFile(filepath.Join(root,fmt.Sprintf("%03d.bin",i)),data,0600);e!=nil{t.Fatal(e)}}
 st:=&State{scanner:engine.New(),quarantine:&engine.Quarantine{Dir:t.TempDir()}}
 result:=make(chan error,1)
 options:=&desktopSessionOptions{dataPath:t.TempDir()}
 options.onReady=func(v webview.RecoveryView,generation uint64){
   hwnd:=uintptr(any(v).(interface{ Window() unsafe.Pointer }).Window())
   type message struct{stage,value string}
   events:=make(chan message,5)
   if e:=v.Bind("labTwoRobots15Receipt",func(stage,value string){events<-message{stage,value}});e!=nil{
      result<-e;desktopUser.NewProc("PostMessageW").Call(hwnd,0x0010,0,0);return
   }
   v.Eval(`(function(){
     const emit=(stage,value='')=>{
       const rpc=window._rpc=(window._rpc||{nextSeq:1}),id=rpc.nextSeq++;
       rpc[id]={resolve:()=>{},reject:()=>{}};
       window.external.invoke(JSON.stringify({id,method:'labTwoRobots15Receipt',params:[stage,value]}));
     };
     const get=()=>{const a=document.getElementById('zCompanionRobot3D'),b=document.getElementById('zCompanionRobot3DSecond'),p=document.getElementById('zCompanionPortrait');
       if(!a||!b||!p||!p.naturalWidth)throw Error('missing original robot or portrait');
       const r=a.getBoundingClientRect(),s=b.getBoundingClientRect();
       if(r.width<=0||r.height<=0||s.width<=0||s.height<=0||!(r.right<=s.left||s.right<=r.left||r.bottom<=s.top||s.bottom<=r.top))throw Error('missing or overlap');
       if(a.querySelectorAll('.zr-box').length!==11||b.querySelectorAll('.zr-box').length!==11)throw Error('geometry differs');
       return {first:a.dataset.state,second:b.dataset.state,firstBoxes:11,secondBoxes:11,firstAnimation:getComputedStyle(a.querySelector('.zr-core')).animationName,secondAnimation:getComputedStyle(b.querySelector('.zr-core')).animationName};
     };
     const until=(stage,first,second)=>{const deadline=Date.now()+18000;const timer=setInterval(()=>{try{
       const state=get();
       if(state.first===first&&state.second===second){clearInterval(timer);emit(stage,JSON.stringify(state))}
       else if(Date.now()>deadline){clearInterval(timer);emit('error',stage+' states '+JSON.stringify(state))}
     }catch(e){if(Date.now()>deadline){clearInterval(timer);emit('error',String(e))}}},100)};
     window.__lab15Wait=(stage,first,second)=>until(stage,first,second);
     window.__lab15ObserveNow=(stage)=>{try{emit(stage,JSON.stringify(get()))}catch(e){emit('error',String(e))}};
     document.getElementById('zCompanionTop')?.scrollIntoView({block:'center'});
     until('ready','idle','idle');
   })()`)
   go func(){
     proof:=func()error{
       await:=func(stage string)(message,error){
         select{case m:=<-events:
           if m.stage!=stage{return m,fmt.Errorf("native DOM stage %s expected %s: %s",m.stage,stage,m.value)}
           return m,nil
         case <-time.After(22*time.Second):return message{},fmt.Errorf("no native receipt for %s",stage)}
       }
       cancelScan:=func(){st.mu.Lock();if st.cancel!=nil{st.cancel()};st.mu.Unlock()}
       if _,e:=await("ready");e!=nil{return e}
       v.Dispatch(func(){v.Eval("window.__lab15Wait('running','idle','processing')")})
       if !st.startScan(root,false){return fmt.Errorf("native scan rejected")}
       defer cancelScan()
       run,e:=await("running");if e!=nil{return e}
       st.mu.Lock();isRunning:=st.running;scanID:=st.report.ScanID;done:=st.scanDone;st.mu.Unlock()
       if !isRunning||scanID==""{return fmt.Errorf("native scan had already stopped before capture")}
       ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
       cmd:=exec.CommandContext(ctx,"powershell.exe","-NoProfile","-NonInteractive","-ExecutionPolicy","Bypass","-File","lab/shortcut12_capture.ps1","-Hwnd",fmt.Sprint(hwnd),"-Out",filepath.Join(out,"15-native-idle-processing.png"))
       cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
       if e=cmd.Run();e!=nil{return fmt.Errorf("native capture: %w",e)}
       v.Dispatch(func(){v.Eval("window.__lab15ObserveNow('after')")})
       after,e:=await("after");if e!=nil{return e}
       var pair struct{First,Second string}
       if e=json.Unmarshal([]byte(after.value),&pair);e!=nil||pair.First!="idle"||pair.Second!="processing"{return fmt.Errorf("native pair after capture: %s",after.value)}
       st.mu.Lock();stillRunning:=st.running;currentID:=st.report.ScanID;st.mu.Unlock()
       if !stillRunning||currentID!=scanID{return fmt.Errorf("scan not active continuously around capture")}
       v.Dispatch(func(){v.Eval("window.__lab15Wait('stopped','idle','idle')")})
       cancelScan()
       select{case <-done:case <-time.After(12*time.Second):return fmt.Errorf("native scan failed to stop")}
       stopped,e:=await("stopped");if e!=nil{return e}
       receipt:=map[string]any{"scan_id":scanID,"source":"real State scan and native WebView2 bridge","before_capture":json.RawMessage(run.value),"after_capture":json.RawMessage(after.value),"after_cancel":json.RawMessage(stopped.value)}
       raw,e:=json.MarshalIndent(receipt,"","  ");if e!=nil{return e}
       if e=os.WriteFile(filepath.Join(out,"15-native-receipt.json"),raw,0600);e!=nil{return e}
       fmt.Printf("ITEM15 NATIVE PASS scan_id=%s before=%s after=%s stopped=%s\n",scanID,run.value,after.value,stopped.value)
       return nil
     }
     e:=proof()
     if e!=nil{_ = os.WriteFile(filepath.Join(out,"15-native-failure.txt"),[]byte(e.Error()),0600)}
     result<-e
     desktopUser.NewProc("PostMessageW").Call(hwnd,0x0010,0,0)
   }()
 }
 runDesktopSession(st,options)
 select{case e:=<-result:if e!=nil{t.Fatal(e)};default:t.Fatal("native window closed before item 15 proof")}
}
