//go:build windows && amd64

package main

import (
 "context"
 "os"
 "runtime"
 "strings"
 "testing"
 "time"

 webview "github.com/jchv/go-webview2"
 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

// This is a real WebView2 control with the actual companion/core scripts and
// production native bindings, not CDP or a fake model. Only the profile is
// supplied by the isolated test fixture; no production user data is opened.
func TestZeusRealWebViewCreationLAB(t *testing.T) {
 if os.Getenv("ZEUS_REAL_RUNTIME_DIR")=="" {t.Skip("protected Windows LAB runtime required")}
 runtime.LockOSThread()
 defer runtime.UnlockOSThread()
 core,err:=os.ReadFile("assistant_lab/core.cjs");if err!=nil{t.Fatal(err)}
 companion,err:=os.ReadFile("assistant_lab/companion.js");if err!=nil{t.Fatal(err)}
 const export="module.exports={profile,welcome,alerts,answer};"
 if strings.Count(string(core),export)!=1{t.Fatal("unexpected core export")}
 coreJS:=strings.Replace(string(core),export,"window.ZvxCompanionCore={profile,welcome,alerts,answer};",1)
 if strings.Contains(strings.ToLower(coreJS+string(companion)),"</script"){t.Fatal("unsafe script terminator")}
 ctx,cancel:=context.WithCancel(context.Background());defer cancel()
 bridge,probe:=newZeusDesktopBridge(ctx,nil);defer bridge.Close()
 bridge.UpdateResources(zeuscore.Resources{Known:true,Total:8*zeuscore.GiB,Available:4*zeuscore.GiB})
 if err:=probe();err!=nil{t.Fatal(err)}
 if !bridge.Status().RuntimeAvailable{t.Fatal("protected runtime unavailable")}
 w:=webview.NewWithOptions(webview.WebViewOptions{Debug:false,WindowOptions:webview.WindowOptions{Title:"ZEUS LAB proof",Width:620,Height:480}})
 if w==nil{t.Fatal("WebView2 initialization failed")}
 defer w.Destroy()
 if err:=registerZeusCoreBindings(func(name string,fn any)bool{return w.Bind(name,fn)==nil},bridge);err!=nil{t.Fatal(err)}
 if err:=w.Bind("zvxAssistantProfileLoad",func()map[string]any{return map[string]any{"name":"LAB","voice":false,"reminders":true}});err!=nil{t.Fatal(err)}
 result:=make(chan string,1)
 finish:=func(value string){
  select{case result<-value:w.Dispatch(func(){w.Terminate()});default:}
 }
 if err:=w.Bind("zLABFinish",func(value string)bool{finish(value);return true});err!=nil{t.Fatal(err)}
 timer:=time.AfterFunc(65*time.Second,func(){finish("FAIL: WebView2 UI timeout")})
 defer timer.Stop()
 const script=`
(async()=>{
 const el=id=>document.getElementById('zCompanion'+id);
 const wait=async(test,ms)=>{const end=Date.now()+ms;while(Date.now()<end){if(test())return;await new Promise(r=>setTimeout(r,50))}throw Error('condition timeout')};
 try{
  await wait(()=>el('Question')&&el('Greeting')?.textContent.includes('LAB'),10000);
  el('Yes').click();
  const ask=q=>{el('Question').value=q;el('Form').dispatchEvent(new Event('submit',{cancelable:true}));};
  ask('Qual é a capital do Brasil?');
  await wait(()=>el('Answer').textContent.includes('Brasília')&&el('Source').textContent.includes('https://'),5000);
  ask('Escreva uma saudação curta e amigável em português.');
  await wait(()=>el('Answer').textContent.includes('Criação local não verificada')&&el('Source').textContent.includes('unverified-local-generation'),38000);
  const content=el('Answer').textContent;
  if(!content.includes('Zeus: Criação local não verificada')||!el('CreationCancel').hidden)throw Error('generation DOM state incorrect');
  await zLABFinish('PASS: real WebView2 fact + generated local answer; source label visible');
 }catch(e){await zLABFinish('FAIL: '+String(e?.message||e))}
})();`
 html:="<!doctype html><html lang='pt-BR'><head><meta charset='utf-8'></head><body><main><header>LAB</header></main><script>(function(){"+coreJS+"})();window.ZvxCompanionHelp={pt:[]};</script><script>"+string(companion)+"</script><script>"+script+"</script></body></html>"
 w.SetHtml(html)
 w.Run()
 select{
 case value:=<-result:
  if !strings.HasPrefix(value,"PASS:"){t.Fatal(value)}
  t.Log(value)
 default:t.Fatal("WebView2 exited before completing proof")
 }
 bridge.Close()
 if bridge.Status().Async.Busy{t.Fatal("bridge busy after close")}
}
