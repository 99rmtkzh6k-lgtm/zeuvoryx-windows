//go:build windows && amd64

package main

import (
 "context"
 "os"
 "path/filepath"
 "testing"

 "github.com/zeuvoryx/zeuvoryx/lab/as01b_stt"
)

func TestZeusAS01BProtectedWebViewLAB(t *testing.T){
 root,digest:=os.Getenv("ZEUS_STT_PROTECTED_LAB"),os.Getenv("ZEUS_STT_WORKER_DIGEST_LAB")
 if root==""{t.Skip("explicit protected-runtime LAB proof only")}
 bridge:=newZeusBridge(context.Background(),nil);defer bridge.Close()
 service:=newZeusSTTService(context.Background(),func(ctx context.Context,lang string)zeusSTTReply{
  lease,e:=zeusAcquireSTTLeaseLAB(ctx,root,digest);if e!=nil{return zeusSTTReply{Status:"unavailable"}}
  defer lease.Close()
  // The fixture supplies digital silence in memory. It does not open the host microphone.
  r,e:=stt.RunWorker(ctx,filepath.Join(root,"ZeusSTT.exe"),root,lang,true,make([]byte,stt.Rate*2))
  if e!=nil{return zeusSTTReply{Status:"unavailable"}}
  return zeusSTTReply{Status:r.Status,Text:r.Text}
 },func()bool{return true})
 defer service.close()
 as01WebView(t,bridge,func()bool{return false},as01BSTTScript,func(bind func(string,any)bool)error{return registerZeusSTTBindings(bind,service)})
}
const as01BSTTScript=`
(async()=>{try{
`+as01Helpers+`
const start=window.zvxAssistantSTTStart;let clicks=0;
window.zvxAssistantSTTStart=(...args)=>{clicks++;return start(...args)};
eq(clicks===0,'unexpected automatic microphone request');
el('Question').value='texto existente';
el('Mic').click();
await wait(()=>el('MicState').textContent.includes('Nenhuma fala identificada')&&el('MicCancel').hidden,45000);
eq(clicks===1&&el('Question').value==='texto existente'&&!el('Answer').textContent,'silence corrupted text');
await zLABFinish('PASS: native protected STT worker silence reaches actual WebView; typed draft preserved; no physical microphone');
}catch(e){await zLABFinish('FAIL: '+String(e?.message||e))}})();
`
