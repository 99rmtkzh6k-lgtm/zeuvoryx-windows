//go:build windows && amd64

package main

import (
 "context"
 "errors"
 "fmt"
 "net"
 "net/http/httptrace"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "sync/atomic"
 "syscall"
 "testing"
 "time"

 webview "github.com/jchv/go-webview2"
 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

// Observation only: the second successful identity check is the production
// BindVerifiedRuntime check immediately before the completion HTTP request.
type as01ObservedRuntime struct {
 *zeusLABObservedProcess
 checks int
 inferenceReady *atomic.Bool
}
func (p *as01ObservedRuntime) CheckIdentity(ctx context.Context, s zeuscore.RuntimeSelection, e zeuscore.RuntimeEndpoint) error {
 if err:=p.zeusLaunchedRuntime.CheckIdentity(ctx,s,e);err!=nil{return err}
 p.checks++
 if p.checks==2 {p.inferenceReady.Store(true)}
 return nil
}

const as01CancelPrompt="Escreva uma história curta sobre natureza em português."

func TestZeusAS01ARealWebViewLAB(t *testing.T) {
 zeusAS01ARealWebViewLAB(t,false)
}
func TestZeusAS01ARealCompleteWebViewLAB(t *testing.T){
 if os.Getenv("ZEUS_LAB_COMPLETE_STATE")!="present"{t.Skip("protected Complete runtime proof only")}
 zeusAS01ARealWebViewLAB(t,true)
}
func zeusAS01ARealWebViewLAB(t *testing.T,complete bool) {
 t.Helper()
 dir:=os.Getenv("ZEUS_REAL_RUNTIME_DIR")
 if dir=="" {t.Skip("protected runtime required")}
 base,err:=zeusProgramFiles();if err!=nil{t.Fatal(err)}
 m:=zeusRuntimeManifestAt(base)
 if filepath.Clean(dir)!=filepath.Dir(m.Models["Qwen2.5-0.5B-Instruct-Q4_K_M"].Path){t.Fatal("fixed runtime required")}
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 resources:=zeuscore.Resources{Known:true,Total:8*zeuscore.GiB,Available:4*zeuscore.GiB}
 expected:=zeusBalancedModel
 if complete{resources=zeuscore.Resources{Known:true,Total:16*zeuscore.GiB,Available:10*zeuscore.GiB};expected=zeusCompleteModel}
 if zeuscore.Select(resources).Model!=expected{t.Fatal("test policy selected wrong model")}
 product,probe:=newZeusDesktopBridge(ctx,nil)
 product.UpdateResources(resources)
 err=probe()
 available:=product.Status().RuntimeAvailable
 product.Close()
 if err!=nil||!available{t.Fatalf("real provisioning: %v",err)}
 launch:=zeusRuntimeLauncherAt(m,base)
 var ready,written atomic.Bool
 var observed []*zeusLABObservedProcess
 // Trace observes the actual completion request after the second identity
 // check. Hold only its write callback until cancel so a fast model cannot
 // complete the native request before the UI cancels. No mocked response.
 opts:=zeuscore.AsyncOptions{Dispatch:func(run context.Context,r zeuscore.Request,c *zeuscore.Controller,infer zeuscore.Infer)(zeuscore.Response,error){
  ready.Store(false)
  if r.Question==as01CancelPrompt {
   trace:=&httptrace.ClientTrace{WroteRequest:func(info httptrace.WroteRequestInfo){
    if info.Err==nil&&ready.Load(){written.Store(true);<-run.Done()}
   }}
   run=httptrace.WithClientTrace(run,trace)
  }
  return zeuscore.Dispatch(run,r,c,infer)
 }}
 b:=newZeusBridgeWithRuntime(ctx,m,func(run context.Context,s zeuscore.RuntimeSelection,token string)(zeuscore.RuntimeProcess,error){
  if s.Model!=expected{return nil,zeuscore.ErrRuntimePolicy}
  p,err:=launch(run,s,token);if err!=nil{return p,err}
  real,ok:=p.(*zeusLaunchedRuntime)
  if !ok||real==nil{if p!=nil{_ = p.Close()};return nil,errors.New("not real runtime")}
  pid,_,pidErr:=zeusGetPID.Call(uintptr(real.process))
  if pid==0{return nil,errors.Join(fmt.Errorf("GetProcessId: %v",pidErr),real.Close())}
  witness,err:=syscall.OpenProcess(0x00100410,false,uint32(pid));if err!=nil{return nil,errors.Join(err,real.Close())}
  o:=&zeusLABObservedProcess{zeusLaunchedRuntime:real,t:t,witness:witness,pid:uint32(pid)}
  observed=append(observed,o)
  return &as01ObservedRuntime{zeusLABObservedProcess:o,inferenceReady:&ready},nil
 },opts,nil)
 defer b.Close()
 b.UpdateResources(resources)
 as01WebView(t,b,func()bool{return written.Load()},as01RealScript)
 b.Close()
 if len(observed)!=3{t.Fatalf("expected exactly three actual model launches, got %d",len(observed))}
 for _,o:=range observed{
  if !o.closed||o.evidenceErr!=nil||o.lease!=nil{t.Fatalf("runtime cleanup pid=%d: %v",o.pid,o.evidenceErr)}
  l,err:=net.Listen("tcp4",fmt.Sprintf("127.0.0.1:%d",o.endpoint.Port));if err!=nil{t.Fatal(err)}
  if err:=l.Close();err!=nil{t.Fatal(err)}
  t.Logf("AS01A_OWNED_JOB_AND_PORT_PASS model=%s pid=%d port=%d",expected,o.pid,o.endpoint.Port)
 }
 if !written.Load(){t.Fatal("actual completion request was not written")}
 if s:=b.Status();s.Async.Busy||!s.Closed||s.RuntimeAvailable{t.Fatal("bridge not closed")}
}

func TestZeusAS01AMissingWebViewLAB(t *testing.T){
 if os.Getenv("ZEUS_AS01A_MISSING")!="1"{t.Skip("explicit pre-staging proof only")}
 base,err:=zeusProgramFiles();if err!=nil{t.Fatal(err)}
 m:=zeusRuntimeManifestAt(base)
 for _,p:=range []string{m.Engine.Path,m.Models["Qwen2.5-0.5B-Instruct-Q4_K_M"].Path,m.Models[zeusCompleteModel].Path}{
  if _,err:=os.Stat(p);!errors.Is(err,os.ErrNotExist){t.Fatalf("not an absent fixture: %s: %v",p,err)}
 }
 b,probe:=newZeusDesktopBridge(context.Background(),nil);defer b.Close()
 b.UpdateResources(zeuscore.Resources{Known:true,Total:8*zeuscore.GiB,Available:4*zeuscore.GiB})
 if err:=probe();err==nil||b.Status().RuntimeAvailable{t.Fatal("missing runtime admitted")}
 as01WebView(t,b,func()bool{return false},as01MissingScript)
 b.Close()
 if s:=b.Status();s.Async.Busy||!s.Closed||s.RuntimeAvailable{t.Fatal("missing-runtime bridge not closed")}
}

func as01WebView(t *testing.T,b *zeusBridge,written func()bool,script string,extras ...func(func(string,any)bool)error){
 t.Helper()
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 core,err:=os.ReadFile("assistant_lab/core.cjs");if err!=nil{t.Fatal(err)}
 companion,err:=os.ReadFile("assistant_lab/companion.js");if err!=nil{t.Fatal(err)}
 const export="module.exports={profile,welcome,alerts,answer};"
 if strings.Count(string(core),export)!=1{t.Fatal("unexpected core export")}
 coreJS:=strings.Replace(string(core),export,"window.ZvxCompanionCore={profile,welcome,alerts,answer};",1)
 if strings.Contains(strings.ToLower(coreJS+string(companion)),"</script"){t.Fatal("unsafe script terminator")}
 w:=webview.NewWithOptions(webview.WebViewOptions{Debug:false,WindowOptions:webview.WindowOptions{Title:"ZEUS AS01A LAB proof",Width:620,Height:480}})
 if w==nil{t.Fatal("WebView2 initialization failed")}
 defer w.Destroy()
 if err:=registerZeusCoreBindings(func(n string,f any)bool{return w.Bind(n,f)==nil},b);err!=nil{t.Fatal(err)}
 for _,extra:=range extras{if err:=extra(func(n string,f any)bool{return w.Bind(n,f)==nil});err!=nil{t.Fatal(err)}}
 if err:=w.Bind("zvxAssistantProfileLoad",func()map[string]any{return map[string]any{"name":"LAB","voice":false,"reminders":true}});err!=nil{t.Fatal(err)}
 if err:=w.Bind("zLABWritten",written);err!=nil{t.Fatal(err)}
 if err:=w.Bind("zLABLog",func(s string)bool{t.Log(s);return true});err!=nil{t.Fatal(err)}
 result:=make(chan string,1)
 finish:=func(s string){select{case result<-s:w.Dispatch(func(){w.Terminate()});default:}}
 if err:=w.Bind("zLABFinish",func(s string)bool{finish(s);return true});err!=nil{t.Fatal(err)}
 timer:=time.AfterFunc(150*time.Second,func(){finish("FAIL: AS01A UI timeout")});defer timer.Stop()
 html:="<!doctype html><html lang='pt-BR'><head><meta charset='utf-8'></head><body><main><header>LAB</header></main><script>(function(){"+coreJS+"})();window.ZvxCompanionHelp={pt:[]};</script><script>"+string(companion)+"</script><script>"+script+"</script></body></html>"
 w.SetHtml(html);w.Run()
 select{case s:=<-result:if !strings.HasPrefix(s,"PASS:"){t.Fatal(s)};t.Log(s)
 default:t.Fatal("WebView2 exited before proof completed")}
}

const as01Helpers=`
const el=id=>document.getElementById('zCompanion'+id);
const wait=async(test,ms)=>{const end=Date.now()+ms;while(Date.now()<end){if(await test())return;await new Promise(r=>setTimeout(r,50))}throw Error('condition timeout')};
const ask=q=>{el('Question').value=q;el('Form').dispatchEvent(new Event('submit',{cancelable:true}))};
const eq=(v,msg)=>{if(!v)throw Error(msg)};
await wait(()=>el('Question')&&el('Greeting')?.textContent.includes('LAB'),10000);
el('Yes').click();
`
const as01RealScript=`
(async()=>{try{
`+as01Helpers+`
const submit=window.zeusCoreSubmit,poll=window.zeusCorePoll,cancel=window.zeusCoreCancel;
let id='',hold=false,late=null,releaseLate=null,cancelReceipt=null;
window.zeusCoreSubmit=async r=>{id=await submit(r);return id};
window.zeusCoreCancel=async i=>{const accepted=await cancel(i);cancelReceipt={id:i,accepted};return accepted};
window.zeusCorePoll=async i=>{
 const r=await poll(i);
 if(hold&&r.state==='completed'){
  await new Promise(resolve=>{releaseLate=resolve;late=r});
 }
 return r;
};
const fact='Qual é a capital do Brasil?';
ask(fact);
await wait(()=>el('Answer').textContent.includes('Brasília')&&el('Source').textContent.includes('https://'),5000);
const prompt='Escreva uma saudação curta e amigável em português.';
ask(prompt);
await wait(()=>el('Answer').textContent.includes('Criação local não verificada')&&el('CreationCancel').hidden,38000);
const r=await poll(id);
eq(r.state==='completed'&&r.source==='unverified-local-generation'&&r.text.trim(),'invalid real result');
eq(el('Answer').textContent.includes('Você: '+prompt)&&el('Answer').textContent.includes(r.text)&&el('Source').textContent.includes(r.source),'rendered response differs');
await zLABLog('AS01A_REAL_RENDER '+JSON.stringify({prompt,response:r.text,source:r.source}));
const before=el('Answer').textContent,source=el('Source').textContent;
id='';cancelReceipt=null;
ask('Escreva uma história curta sobre natureza em português.');
await wait(async()=>id&&await zLABWritten()&&!el('CreationCancel').hidden,28000);
const active=id;
eq((await poll(active)).state==='pending','request not active');
el('CreationCancel').click();
await wait(async()=>cancelReceipt?.id===active&&cancelReceipt.accepted&&!(await window.zeusCoreStatus()).async.busy&&el('CreationCancel').hidden,10000);
const stopped=await poll(active);
eq(stopped.state==='cancelled'&&!stopped.text&&!stopped.source,'cancelled native output');
eq(el('Answer').textContent===before&&el('Source').textContent===source&&el('CreationStatus').textContent==='Resposta cancelada.','cancel rendered output');
await zLABLog('AS01A_ACTIVE_HTTP_CANCEL_PASS '+active);
hold=true;id='';cancelReceipt=null;
ask('Escreva um poema curto sobre amizade em português.');
await wait(()=>late!==null&&releaseLate&&!el('CreationCancel').hidden,38000);
eq(late.id===id&&late.text.trim()&&late.source==='unverified-local-generation','not a real late completion');
el('CreationCancel').click();
releaseLate();
await wait(()=>el('CreationCancel').hidden&&cancelReceipt?.id===id,5000);
eq(el('Answer').textContent===before&&el('Source').textContent===source&&el('CreationStatus').textContent==='Resposta cancelada.','late native output reached DOM');
await zLABLog('AS01A_REAL_LATE_RESULT_DISCARDED '+id);
hold=false;
ask(fact);
await wait(()=>el('Answer').textContent.length>before.length&&el('Source').textContent.includes('https://'),5000);
await zLABFinish('PASS: real WebView render, active HTTP cancel, actual delayed completion discarded, verified fact recovery');
}catch(e){await zLABFinish('FAIL: '+String(e?.message||e))}})();
`
const as01MissingScript=`
(async()=>{try{
`+as01Helpers+`
const s=await window.zeusCoreStatus();
eq(s.runtime_available===false&&!s.async.busy,'missing runtime status');
ask('Escreva uma saudação curta e amigável em português.');
await wait(()=>el('CreationStatus').textContent.includes('A geração local não está disponível agora')&&el('CreationCancel').hidden,5000);
eq(!el('Answer').textContent&&!el('Source').textContent,'unexpected generated text');
ask('Qual é a capital do Brasil?');
await wait(()=>el('Answer').textContent.includes('Brasília')&&el('Source').textContent.includes('https://'),5000);
await zLABFinish('PASS: actual absent runtime rejects generation in DOM, verified fact survives');
}catch(e){await zLABFinish('FAIL: '+String(e?.message||e))}})();
`
