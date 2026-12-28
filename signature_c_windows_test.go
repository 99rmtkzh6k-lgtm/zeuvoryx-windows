//go:build windows && labsignaturec

package main

import (
 "context"
 "encoding/base64"
 "fmt"
 "os"
 "os/exec"
 "strings"
 "sync"
 "sync/atomic"
 "testing"
 "time"
 webview "github.com/jchv/go-webview2"
 "github.com/zeuvoryx/zeuvoryx/engine"
)

func TestSignatureCNative(t *testing.T){
 if !signatureValidBytes(signatureArtwork)||signatureValidBytes(nil){t.Fatal("source validation failure")}
 bad:=append([]byte(nil),signatureArtwork...);bad[0]^=1
 if signatureValidBytes(bad){t.Fatal("adulterated source accepted")}
 if _,e:=signatureChunk(-1);e==nil{t.Fatal("negative chunk accepted")}
 if _,e:=signatureChunk(999);e==nil{t.Fatal("unbounded chunk accepted")}
 var encoded strings.Builder
 for i:=0;i<(signatureSize+signatureChunkSize-1)/signatureChunkSize;i++{p,e:=signatureChunk(i);if e!=nil{t.Fatal(e)};encoded.WriteString(p)}
 b,e:=base64.StdEncoding.DecodeString(encoded.String());if e!=nil||!signatureValidBytes(b){t.Fatal("RPC bytes differ")}
 before:=time.Date(2026,12,31,23,59,59,0,time.Local);after:=before.Add(time.Second)
 if signatureLocalYear(before)!=2026||signatureLocalYear(after)!=2027||signatureLocalYear(time.Now())!=time.Now().Year(){t.Fatal("local year boundary incorrect")}
 if strings.Contains(desktopHTML,"© 2026 ZEUVORYX"){t.Fatal("fixed visible copyright year remains")}
 t.Log("SIGNATURE_C_NATIVE_SOURCE_MISSING_TAMPER_CHUNK_LOCAL_YEAR_PASS")
}

func TestSignatureCWebView(t *testing.T){
 t.Setenv("LOCALAPPDATA",t.TempDir());t.Setenv("APPDATA",t.TempDir());t.Setenv("USERPROFILE",t.TempDir())
 if _,e:=newMusic19Store().save(8,true);e!=nil{t.Fatal(e)}
 st:=&State{scanner:engine.New(),quarantine:&engine.Quarantine{Dir:t.TempDir()}}
 var clock atomic.Int64
 now:=func()time.Time{if v:=clock.Load();v!=0{return time.Unix(0,v)};return time.Now()}
 result:=make(chan string,1)
 o:=&desktopSessionOptions{dataPath:t.TempDir(),signatureClock:now,onSafe:func(){select{case result<-"FAIL: desktop entered safe mode":default:}}}
 o.onReady=func(v webview.RecoveryView,g uint64){
  hwnd:=uintptr(v.Window())
  var once sync.Once
  done:=make(chan struct{})
  finish:=func(s string){once.Do(func(){close(done);result<-s;desktopUser.NewProc("PostMessageW").Call(hwnd,0x0010,0,0)})}
  if g!=1{finish("FAIL: unexpected generation");return}
  if e:=v.Bind("labSignatureAdvance",func(stage int)bool{
    switch stage{case 1:clock.Store(time.Date(2026,12,31,23,59,59,0,time.Local).UnixNano())
    case 2:clock.Store(time.Date(2027,1,1,0,0,0,0,time.Local).UnixNano())
    default:return false};return true
  });e!=nil{finish("FAIL: clock binding "+e.Error());return}
  if e:=v.Bind("labSignatureActualYear",func()int{return time.Now().Year()});e!=nil{finish("FAIL: clock reference "+e.Error());return}
  if e:=v.Bind("labSignatureResize",func(width,height int)bool{
   if (width!=920||height!=650)&&(width!=736||height!=520)&&(width!=613||height!=433)&&(width!=613||height!=650){return false}
   r,_,_:=desktopUser.NewProc("SetWindowPos").Call(hwnd,0,0,0,uintptr(width),uintptr(height),0x0016)
   return r!=0
  });e!=nil{finish("FAIL: resize binding "+e.Error());return}
  if e:=v.Bind("labSignatureReceipt",func(s string){
   if !strings.HasPrefix(s,"PASS:"){finish(s);return}
   go func(){
    out:=os.Getenv("SIGNATURE_CAPTURE")
    if out==""{finish("FAIL: capture path missing");return}
    ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
    cmd:=exec.CommandContext(ctx,"pwsh","-NoProfile","-NonInteractive","-File","lab/shortcut12_capture.ps1","-Hwnd",fmt.Sprint(hwnd),"-Out",out)
    cmd.Stdout=os.Stdout;cmd.Stderr=os.Stderr
    if e:=cmd.Run();e!=nil{finish("FAIL: native signature capture: "+e.Error());return}
    if f,e:=os.Stat(out);e!=nil||f.Size()==0{finish("FAIL: empty screenshot");return}
    dpi,_,_:=desktopUser.NewProc("GetDpiForWindow").Call(hwnd)
    finish(fmt.Sprintf("%s | actual window DPI=%d | native PNG captured",s,dpi))
   }()
  });e!=nil{finish("FAIL: result binding "+e.Error());return}
  desktopUser.NewProc("SetForegroundWindow").Call(hwnd)
  v.Eval(signatureCProof)
  go func(){select{case <-done:return;case <-time.After(55*time.Second):finish("FAIL: WebView signature timeout")}}()
 }
 runDesktopSession(st,o)
 select{case s:=<-result:if !strings.HasPrefix(s,"PASS:"){t.Fatal(s)};t.Log(s);default:t.Fatal("desktop closed without proof")}
}

const signatureCProof = `(async()=>{
 const z=id=>document.getElementById(id),eq=(v,s)=>{if(!v)throw Error(s)};
 const call=(method,...params)=>{const rpc=window._rpc=(window._rpc||{nextSeq:1}),id=rpc.nextSeq++;return new Promise((resolve,reject)=>{rpc[id]={resolve,reject};window.external.invoke(JSON.stringify({id,method,params}));});};
 const emit=s=>{void call('labSignatureReceipt',s);};
 const wait=async(fn,ms=18000)=>{const end=Date.now()+ms;while(Date.now()<end){if(await fn())return;await new Promise(r=>setTimeout(r,75));}throw Error('timeout '+JSON.stringify({ready:document.readyState,year:z('zSignatureArt')?.dataset.year,hidden:z('zSignatureArt')?.hidden,info:typeof window.zvxSignatureInfo}));};
 const frames=()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)));
 try{
  const actual=await call('labSignatureActualYear');
  await wait(()=>z('zSignatureArt')&&!z('zSignatureArt').hidden&&Number(z('zSignatureArt').dataset.year)===actual);
  const c=z('zSignatureArt'),main=document.querySelector('.shell>main'),foot=z('zSignatureFooter'),text=z('zSignatureYearText');
  eq(text.textContent==='© '+actual+' ZEUVORYX','initial real year differs');
  let src='';const info=await window.zvxSignatureInfo();
  for(let i=0;i<Math.ceil(info.bytes/info.chunkSize);i++)src+=await window.zvxSignatureChunk(i);
  const original=new Image();original.src='data:image/webp;base64,'+src;await original.decode();
  const base=document.createElement('canvas');base.width=1536;base.height=1536;const bx=base.getContext('2d',{alpha:false});bx.drawImage(original,0,0);
  const before=bx.getImageData(0,0,1536,1536).data,ctx=c.getContext('2d');
  const compare=(left,right,label)=>{
   let inner=0,outer=0;
   for(let i=0;i<left.length;i+=4){if(left[i]===right[i]&&left[i+1]===right[i+1]&&left[i+2]===right[i+2]&&left[i+3]===right[i+3])continue;const n=i/4,x=n%1536,y=Math.floor(n/1536);if(x>=679&&x<726&&y>=1436&&y<1451)inner++;else outer++}
   eq(outer===0&&inner>0,label+' changed outside authorized digit region or no change: '+inner+'/'+outer);return inner;
  };
  eq(await call('labSignatureAdvance',1),'first year override rejected');await wait(()=>c.dataset.year==='2026'&&text.textContent.includes('2026'));await frames();
  const a=ctx.getImageData(0,0,1536,1536).data,n1=compare(before,a,'2026');
  eq(await call('labSignatureAdvance',2),'second year override rejected');await wait(()=>c.dataset.year==='2027'&&text.textContent.includes('2027'));await frames();
  const b=ctx.getImageData(0,0,1536,1536).data,n2=compare(before,b,'2027'),n3=compare(a,b,'rollover');
  eq(c.getAttribute('aria-label')==='ZEUVORYX © 2027 L·A·BOTELHO','accessible year differs');
  const geometry=()=>{const f=foot.getBoundingClientRect(),m=main.getBoundingClientRect(),r=c.getBoundingClientRect(),t=text.getBoundingClientRect();
    eq(f.width>0&&f.height>0&&m.height>60&&m.bottom<=f.top+1,'footer obscures the main or no usable main: '+JSON.stringify({f:f.toJSON(),m:m.toJSON()}));
    eq(f.bottom<=innerHeight+1&&r.right<=innerWidth+1&&r.bottom<=innerHeight+1&&r.top>=0&&r.width>0&&Math.abs(r.width-r.height)<1,'image outside view or distorted');
    eq(t.width>0&&t.height>0&&parseFloat(getComputedStyle(text).fontSize)>=12,'year text not legible');
    const luminance=color=>{const a=color.match(/[0-9.]+/g).slice(0,3).map(v=>Number(v)/255).map(v=>v<=0.04045?v/12.92:Math.pow((v+0.055)/1.055,2.4));return 0.2126*a[0]+0.7152*a[1]+0.0722*a[2]};
    const a=luminance(getComputedStyle(text).color),b=luminance(getComputedStyle(foot).backgroundColor);eq((Math.max(a,b)+0.05)/(Math.min(a,b)+0.05)>=4.5,'year text contrast below 4.5:1');
    const button=z('quick');eq(button&&main.contains(button),'approved scan control missing');
    return [innerWidth,innerHeight,Math.round(r.width),Math.round(m.height)];
  };
  const aside=document.querySelector('.shell>aside'),navOrder=()=>Array.from(aside.querySelectorAll('nav [data-page]')).map(x=>x.dataset.page+'|'+x.textContent.trim()).join(' / '),originalOrder=navOrder();
  const sizes=[],layout=[];
  const checkNav=async()=>{
   eq(navOrder()===originalOrder,'navigation order or labels changed');
   const small=matchMedia('(max-width:720px) and (max-height:470px)').matches,style=getComputedStyle(aside);
   if(small){
    eq(style.overflowY==='auto'&&aside.clientHeight<=innerHeight*.4+2&&aside.scrollHeight>aside.clientHeight,'narrow short navigation cannot scroll: '+JSON.stringify({h:aside.clientHeight,scroll:aside.scrollHeight,overflow:style.overflowY}));
    const items=Array.from(aside.querySelectorAll('nav [data-page]')),last=items[items.length-1];eq(last&&items.length>1,'navigation controls absent');
    aside.scrollTop=aside.scrollHeight;await frames();const measured=aside.scrollTop;eq(measured>0,'navigation scrollbar did not move');
    last.scrollIntoView({block:'nearest'});await frames();last.focus({preventScroll:true});
    const r=last.getBoundingClientRect(),p=aside.getBoundingClientRect();eq(r.top>=p.top-1&&r.bottom<=p.bottom+1&&document.activeElement===last,'last navigation control not reachable/focusable');
    last.blur();aside.scrollTop=0;await frames();return {limited:true,navHeight:aside.clientHeight,scrollHeight:aside.scrollHeight,lastReachable:true,scrollTop:measured};
   }
   eq(style.maxHeight==='none','narrow-only max-height leaked into normal size');
   if(innerWidth<=720)eq(style.overflowY==='visible','narrow tall navigation behavior changed');
   return {limited:false,navHeight:aside.clientHeight,overflow:style.overflowY};
  };
  for(const [w,h] of [[920,650],[736,520],[613,433],[613,650],[920,650]]){
   eq(await call('labSignatureResize',w,h),'native window resize rejected');await new Promise(r=>setTimeout(r,350));await frames();sizes.push(geometry());layout.push(await checkNav());
  }
  eq(!layout[0].limited&&!layout[1].limited&&layout[2].limited&&!layout[3].limited&&!layout[4].limited,'restriction applied outside authorized window condition');
  eq(sizes[0][0]>sizes[1][0]&&sizes[1][0]>sizes[2][0],'native viewport did not shrink');
  const nav=document.querySelector('nav [data-page="alerts"]'),overview=document.querySelector('nav [data-page="overview"]');
  nav.click();await frames();geometry();overview.click();await frames();geometry();
  eq(c.dataset.year==='2027'&&!c.hidden,'navigation changed art');
  main.scrollTop=main.scrollHeight;await frames();geometry();main.scrollTop=0;await frames();
  eq(await call('labSignatureResize',613,433),'final narrow capture resize rejected');await new Promise(r=>setTimeout(r,350));await frames();geometry();await checkNav();
  emit('PASS: actual local year '+actual+'; 2026→2027 injected native clock tick; outside ROI 0 changed pixels (inside '+[n1,n2,n3].join(',')+'); equivalent resized viewports '+JSON.stringify(sizes)+'; navigation and scroll preserved; narrow-only navigation proof '+JSON.stringify(layout)+'; accessible copyright year');
 }catch(e){emit('FAIL: '+String(e?.message||e));}
})();`
