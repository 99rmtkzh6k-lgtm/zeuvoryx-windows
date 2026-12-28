//go:build windows && labmusic19

package main

import (
 "encoding/json"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "testing"
 "time"

 webview "github.com/jchv/go-webview2"
 "github.com/zeuvoryx/zeuvoryx/engine"
)

func TestMusic19NativePreferences(t *testing.T){
 s:=&music19Store{root:t.TempDir()}
 if p,e:=s.load();e!=nil||p!=(music19Pref{Volume:8}){t.Fatalf("default preference: %+v %v",p,e)}
 if _,e:=s.save(3,true);e!=nil{t.Fatal(e)}
 fresh:=&music19Store{root:s.root}
 if p,e:=fresh.load();e!=nil||p!=(music19Pref{Volume:3,Muted:true}){t.Fatalf("persisted preference: %+v %v",p,e)}
 if _,e:=fresh.save(101,false);e==nil{t.Fatal("out-of-range accepted")}
 if p,e:=s.load();e!=nil||p!=(music19Pref{Volume:3,Muted:true}){t.Fatal("invalid save changed preferences")}
 if _,e:=music19Info();e!=nil{t.Fatal(e)}
 if !strings.Contains(music19Attach(desktopHTML),music19JS)||!strings.Contains(music19Attach(desktopHTML),"blob:"){t.Fatal("product HTML attachment not present")}
 if _,e:=music19Chunk(-1);e==nil{t.Fatal("negative chunk accepted")}
 if _,e:=music19Chunk(100000);e==nil{t.Fatal("out-of-range chunk accepted")}
 t.Log("MUSIC19_NATIVE_PREFS_AND_AUTHENTICATED_SOURCE_PASS")
}

func music19RealSessionRunner(t *testing.T) func(string,string){
 t.Setenv("LOCALAPPDATA",t.TempDir())
 t.Setenv("APPDATA",t.TempDir())
 t.Setenv("USERPROFILE",t.TempDir())
 st:=&State{scanner:engine.New(),quarantine:&engine.Quarantine{Dir:t.TempDir()}}
 run:=func(name,script string){
  t.Helper()
  result:=make(chan string,1)
  o:=&desktopSessionOptions{dataPath:t.TempDir(),onSafe:func(){select{case result<-"FAIL: desktop entered safe mode":default:}}}
  o.onReady=func(v webview.RecoveryView,g uint64){
   hwnd:=uintptr(v.Window())
   closeWindow:=func(){desktopUser.NewProc("PostMessageW").Call(hwnd,0x0010,0,0)}
   done:=make(chan struct{});var once sync.Once
   finish:=func(s string){once.Do(func(){close(done);result<-s;closeWindow()})}
   if g!=1{finish("FAIL: unexpected recovery generation");return}
   if e:=v.Bind("labMusic19Receipt",func(s string){finish(s)});e!=nil{finish("FAIL: "+e.Error());return}
   desktopUser.NewProc("SetForegroundWindow").Call(hwnd)
   v.Eval(script)
   // Real Windows input for autoplay policy, not a flag or policy bypass.
   go func(){
    for j:=0;j<5;j++{
     select{case <-done:return;case <-time.After(time.Second):}
     if fg,_,_:=desktopUser.NewProc("GetForegroundWindow").Call();fg==hwnd {
      desktopUser.NewProc("keybd_event").Call(0x41,0,0,0)
      desktopUser.NewProc("keybd_event").Call(0x41,0,2,0)
     }
    }
   }()
   go func(){select{case <-done:return;case <-time.After(45*time.Second):finish("FAIL: WebView DOM proof timeout")}}()
  }
  runDesktopSession(st,o)
  select{case s:=<-result:if !strings.HasPrefix(s,"PASS:"){t.Fatal(name,s)};t.Log(name,s);default:t.Fatal(name,"desktop closed without proof")}
 }
 return run
}

func TestMusic19RealWebView(t *testing.T){
 run:=music19RealSessionRunner(t)
 run("first-open",music19ProofFirst)
 raw,e:=os.ReadFile(filepath.Join(os.Getenv("LOCALAPPDATA"),"ZEUVORYX","music19-v1.json"));if e!=nil{t.Fatal(e)}
 var p music19Pref
 if json.Unmarshal(raw,&p)!=nil||p!=(music19Pref{Volume:3,Muted:true}){t.Fatalf("on-disk preference: %s",raw)}
 run("new WebView profile, same current-user preference",music19ProofSecond)
 t.Log("MUSIC19_WEBVIEW_REOPEN_PASS")
}

func TestMusic19VisibleCredit(t *testing.T){
 run:=music19RealSessionRunner(t)
 s:=newMusic19Store()
 if _,e:=s.save(8,true);e!=nil{t.Fatal(e)}
 run("visible credit only",music19ProofCredit)
}

const music19ProofCredit = `(async()=>{ `+music19ProofHelpers+`
try{
 await wait(()=>controls()&&document.readyState==='complete',12000);
 const d=z('zMusic19Credits'),summary=d?.querySelector('summary');
 eq(d&&summary,'credit disclosure absent');
 summary.scrollIntoView({block:'center'});
 if(!d.open)summary.click();
 await wait(()=>d.open);
 const p=d.querySelector('p'),source=d.querySelector('[data-credit="source"]'),license=d.querySelector('[data-credit="license"]');
 const visible=el=>{if(!el)return false;el.scrollIntoView({block:'center'});const r=el.getBoundingClientRect(),s=getComputedStyle(el);return r.width>0&&r.height>0&&r.bottom>0&&r.top<innerHeight&&r.right>0&&r.left<innerWidth&&s.display!=='none'&&s.visibility==='visible'&&Number(s.opacity)>0;};
 eq(visible(p)&&p.innerText.includes('Sascha Ende')&&p.innerText.includes('Gods of Greece - Hades')&&p.innerText.includes('CC BY 4.0')&&p.innerText.includes('loop, sem cortes'),'credit text not visible or incomplete');
 eq(visible(source)&&source.href==='https://ende.app/en/song/13746-gods-of-greece-hades','source absent or not visible');
 eq(visible(license)&&license.href==='https://creativecommons.org/licenses/by/4.0/','license absent or not visible');
 emit('PASS: visible expanded credit Sascha Ende | Gods of Greece - Hades | CC BY 4.0 | loop without cuts | source and license links');
}catch(e){emit('FAIL: '+String(e?.message||e));}})();`

const music19ProofHelpers = `
const z=id=>document.getElementById(id);let a,m,v,w;
const controls=()=>{a=z('zMusic19Audio');m=z('zMusic19Mute');v=z('zMusic19Volume');w=z('zMusic19');return !!(a&&m&&v&&w)};
const emit=s=>{const rpc=window._rpc=(window._rpc||{nextSeq:1}),id=rpc.nextSeq++;rpc[id]={resolve:()=>{},reject:()=>{}};window.external.invoke(JSON.stringify({id,method:'labMusic19Receipt',params:[s]}));};
const eq=(v,s)=>{if(!v)throw Error(s)};
const wait=async(fn,ms=15000)=>{const end=Date.now()+ms;while(Date.now()<end){if(await fn())return;await new Promise(r=>setTimeout(r,75));}throw Error('timeout: '+JSON.stringify({loaded:w?.dataset.loaded,saved:w?.dataset.saved,paused:a?.paused,muted:a?.muted,time:a?.currentTime,focus:document.hasFocus(),ready:a?.readyState,volume:a?.volume,status:z('zMusic19Status')?.textContent,document:document.readyState,nav:!!document.querySelector('nav'),musicScript:[...document.scripts].some(e=>e.textContent.includes('ZEUVORYX LAB item 19')),binding:typeof window.zvxMusic19Load,control:!!w}));};
const saved=n=>Number(w.dataset.saved||0)>=n;
`
const music19ProofFirst = `(async()=>{ `+music19ProofHelpers+`
try{
 await wait(()=>controls()&&document.readyState==='complete',12000);await wait(()=>w.dataset.loaded==='true'&&!m.disabled);
 eq(Number(v.value)===8&&a.volume===0.08&&a.loop===true&&!a.muted,'wrong default');
 eq(w.querySelector('[data-credit="license"]').href==='https://creativecommons.org/licenses/by/4.0/','license link absent');
 await wait(()=>!a.paused&&a.readyState>=2&&a.currentTime>0.3);
 eq(a.duration>267&&a.duration<270,'wrong decoded MP3 duration');
 const t=a.currentTime;
 v.value='3';v.dispatchEvent(new Event('input',{bubbles:true}));v.dispatchEvent(new Event('change',{bubbles:true}));
 await wait(()=>saved(1)&&a.volume===0.03&&a.currentTime>t+0.15);
 window.zvxMusic19Speech(true);await wait(()=>a.paused);eq(!a.muted,'speech overwrote preference');
 window.zvxMusic19Speech(false);await wait(()=>!a.paused);
 m.click();await wait(()=>saved(2)&&a.muted&&a.paused);eq(m.getAttribute('aria-pressed')==='true','mute not accessible');
 const alerts=document.querySelector('nav [data-page="alerts"]'),overview=document.querySelector('nav [data-page="overview"]');
 alerts.click();overview.click();await new Promise(r=>setTimeout(r,500));
 eq(a.muted&&a.paused&&Number(v.value)===3,'navigation changed mute or volume');
 emit('PASS: real MP3 decoded, currentTime advanced, loop=true, low default 8%, slider 3%, speech arbitration, mute and navigation; preference saved');
}catch(e){emit('FAIL: '+String(e?.message||e));}})();`
const music19ProofSecond = `(async()=>{ `+music19ProofHelpers+`
try{await wait(()=>controls()&&document.readyState==='complete',12000);await wait(()=>w.dataset.loaded==='true'&&!m.disabled);
 await new Promise(r=>setTimeout(r,500));
 eq(a.muted&&a.paused&&Number(v.value)===3&&a.volume===0.03&&m.getAttribute('aria-pressed')==='true','reopen failed to honor saved mute/volume');
 m.click();await wait(()=>saved(1)&&!a.muted&&!a.paused&&a.currentTime>0.25);
 emit('PASS: newly created WebView2 profile reloaded 3% and mute; only explicit unmute resumed real audio');
}catch(e){emit('FAIL: '+String(e?.message||e));}})();`

