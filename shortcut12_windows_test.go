//go:build windows && labshortcut12

package main

import (
 "encoding/json"
 "fmt"
 "context"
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
 result:=make(chan error,1)
 raw:=filepath.Join(t.TempDir(),"rendered.json")
 options:=&desktopSessionOptions{dataPath:t.TempDir()}
 options.onReady=func(v webview.RecoveryView, generation uint64){
   hwnd:=uintptr(any(v).(interface{ Window() unsafe.Pointer }).Window())
   type message struct{stage,value,status string}
   events:=make(chan message,4)
   if e:=v.Bind("labShortcut12Receipt",func(stage,value,status string){events<-message{stage,value,status}});e!=nil{
      result<-e;desktopUser.NewProc("PostMessageW").Call(hwnd,0x0010,0,0);return
   }
   // Test-only receipt channel; the real shortcut invokes the untouched product
   // onclick and reportText315 bridge. Never call reportText315 from this probe.
   v.Eval(`(function(){
      const emit=(stage,value='',status='')=>{
         const rpc=window._rpc=(window._rpc||{nextSeq:1}),id=rpc.nextSeq++;
         rpc[id]={resolve:()=>{},reject:()=>{}};
         window.external.invoke(JSON.stringify({id,method:'labShortcut12Receipt',params:[stage,value,status]}));
      };
      const visible=e=>!!e&&e.getClientRects().length>0&&getComputedStyle(e).visibility!=='hidden';
      const frame=f=>requestAnimationFrame(()=>requestAnimationFrame(f));
      try{
        const button=document.getElementById('z315ReportShortcut'),area=document.getElementById('z315Text'),status=document.getElementById('z315ReportStatus');
        if(!visible(button)||!area||area.value!==''||typeof window.reportText315!=='function')throw Error('initial shortcut or native binding invalid');
        button.scrollIntoView({block:'center'});
        window.__lab12Click=()=>{try{
          button.click();
          const end=Date.now()+15000;
          const timer=setInterval(()=>{try{
            if(!area.value){if(Date.now()>end){clearInterval(timer);emit('error','report did not arrive',status.innerText)};return}
            clearInterval(timer);
            if(!visible(document.getElementById('reports315'))||document.getElementById('z315ReportSource').value!=='current'||!visible(status))throw Error('report center not visible or wrong source');
            const report=JSON.parse(area.value),text=status.innerText;
            const lang=document.documentElement.dataset.zLang||'pt-BR';
            const labels={'pt-BR':['Cobertura de arquivos','Cobertura comportamental (Sysmon)','contabilização não confirmada'],'en-US':['File coverage','Behavioral coverage (Sysmon)','accounting unconfirmed'],'es-ES':['Cobertura de archivos','Cobertura conductual (Sysmon)','contabilidad no confirmada']}[lang];
            if(!labels||!text.includes(labels[0])||!text.includes(labels[1]))throw Error('coverage labels absent for '+lang+': '+text);
            if(report.behavior_coverage==='unavailable'&&!text.includes(report.behavior_problem))throw Error('behavior reason absent for '+lang+': '+text);
            if(report.file_coverage_accounting==='unconfirmed'&&!text.includes(labels[2]))throw Error('unknown accounting hidden for '+lang+': '+text);
            status.scrollIntoView({block:'center'});frame(()=>emit('coverage',area.value,text));
          }catch(e){clearInterval(timer);emit('error',String(e),status.innerText)}},100);
        }catch(e){emit('error',String(e))}};
        window.__lab12Report=()=>{area.scrollIntoView({block:'center'});frame(()=>emit('report',area.value,status.innerText))};
        frame(()=>emit('ready'));
      }catch(e){emit('error',String(e))}
   })()`)
   go func(){
     proof:=func()error{
       await:=func(stage string)(message,error){
         select{
         case m:=<-events:
           if m.stage!=stage{_ = os.WriteFile(filepath.Join(out,"12-sonda-falha.txt"),[]byte(m.value+"\n"+m.status),0600);return m,fmt.Errorf("native DOM stage %s expected %s: %s %s",m.stage,stage,m.value,m.status)}
           return m,nil
         case <-time.After(20*time.Second):return message{},fmt.Errorf("probe did not receive %s",stage)
         }
       }
       capture:=func(name string)error{
         ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
         cmd:=exec.CommandContext(ctx,"powershell.exe","-NoProfile","-NonInteractive","-ExecutionPolicy","Bypass","-File","lab/shortcut12_capture.ps1","-Hwnd",fmt.Sprint(hwnd),"-Out",filepath.Join(out,name))
         cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
         return cmd.Run()
       }
       if _,e:=await("ready");e!=nil{return e}
       if e:=capture("12-atalho.png");e!=nil{return fmt.Errorf("shortcut capture: %w",e)}
       fmt.Println("12.4 clicking actual WebView DOM shortcut")
       v.Dispatch(func(){v.Eval("window.__lab12Click()")})
       m,e:=await("coverage");if e!=nil{return e}
       if m.status==""{return fmt.Errorf("missing visible status")}
       if e=os.WriteFile(filepath.Join(out,"12-cobertura-texto.txt"),[]byte(m.status),0600);e!=nil{return e}
       if e=capture("12-cobertura.png");e!=nil{return fmt.Errorf("coverage capture: %w",e)}
       v.Dispatch(func(){v.Eval("window.__lab12Report()")})
       final,e:=await("report");if e!=nil{return e}
       if final.value!=m.value{return fmt.Errorf("rendered report changed between captures")}
       if e=os.WriteFile(raw,[]byte(final.value),0600);e!=nil{return e}
       if e=capture("12-relatorio.png");e!=nil{return fmt.Errorf("report capture: %w",e)}
       fmt.Println("12.5 received actual native JSON from visible report text area")
       return nil
     }
     result<-proof()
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
