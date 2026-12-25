package main
import("context";"errors";"fmt";"os";"os/exec";"path/filepath";"strings";"syscall";"time";"github.com/zeuvoryx/zeuvoryx/signatureav")
var bundled314Gate=make(chan struct{},1)
// The app is installed per user without elevated privileges. Never search PATH or external installation.
func bundled314()(string,error){
 app,e:=os.Executable();if e!=nil{return "",e};return bundled314At(app)
}
func bundled314At(app string)(string,error){
 if !filepath.IsAbs(app){return "",errors.New("Caminho absoluto do ZEUVORYX obrigatório")}
 dir:=filepath.Join(filepath.Dir(app),"clamav")
 for _,name:=range []string{"clamscan.exe","freshclam.exe","libclamav.dll"}{
  p:=filepath.Join(dir,name);st,e:=os.Lstat(p);if e!=nil||!st.Mode().IsRegular(){return "",fmt.Errorf("Motor integrado incompleto: %s. Reinstale o pacote ZEUVORYX.",name)}
 }
 return filepath.Join(dir,"clamscan.exe"),nil
}
func ensureClam314(ctx context.Context, force bool)(string,error){
 select{case bundled314Gate<-struct{}{}:defer func(){<-bundled314Gate}();case <-ctx.Done():return "",ctx.Err()}
 if err:=ctx.Err();err!=nil{return "",err}
 exe,e:=bundled314();if e!=nil{return "",e};dir:=filepath.Dir(exe);db:=signatureav.BundledDatabase(exe)
 if e=os.MkdirAll(db,0700);e!=nil{return "",e}
 marker:=filepath.Join(db,"zeuvoryx-refresh-ok")
 attempt:=filepath.Join(db,"zeuvoryx-refresh-attempt")
 localVersion:=func()(string,string){
  vc,stop:=context.WithTimeout(ctx,15*time.Second);defer stop()
  v,e:=signatureav.VersionAt(vc,exe,db);if e!=nil{return "","unknown"};return v,signatureav.DatabaseStatus(v,time.Now())
 }
 cached,status:=localVersion()
 cachedOK:=status=="fresh"||status=="stale"
 ageOK:=func(p string,d time.Duration)bool{st,e:=os.Stat(p);if e!=nil{return false};age:=time.Since(st.ModTime());return age>=0&&age<d}
 describe:=func(v,state,why string)string{return v+" | "+why+" | estado da base: "+state}
 if !force&&cachedOK{
  if status=="fresh"&&ageOK(marker,24*time.Hour){return cached,nil}
  if ageOK(attempt,time.Hour){return describe(cached,status,"Usando base local; atualização será tentada novamente após intervalo de 1 hora"),nil}
 }
 fallback:=func(cause error)(string,error){
  if !force&&ctx.Err()==nil{if v,st:=localVersion();st=="fresh"||st=="stale"{return describe(v,st,"Atualização não confirmada; usando base local: "+cause.Error()),nil}}
  return "",cause
 }
 if strings.ContainsAny(db,"\"\r\n"){return "",errors.New("invalid database path")}
 conf:=filepath.Join(dir,"freshclam.conf")
 if e=os.WriteFile(conf,[]byte("DatabaseMirror database.clamav.net\nTestDatabases yes\nDatabaseDirectory \""+db+"\"\n"),0600);e!=nil{return fallback(e)}
 // Persist attempt before the network call so repeated scans do not hammer the CDN.
 if e=os.WriteFile(attempt,[]byte(time.Now().UTC().Format(time.RFC3339)),0600);e!=nil{return fallback(e)}
 budget:=15*time.Minute;if !force&&cachedOK{budget=20*time.Second}
 upctx,cancel:=context.WithTimeout(ctx,budget);defer cancel()
 cmd:=exec.CommandContext(upctx,filepath.Join(dir,"freshclam.exe"),"--config-file="+conf);cmd.WaitDelay=5*time.Second;cmd.Dir=dir;cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true}
 var out limit313;cmd.Stdout=&out;cmd.Stderr=&out
 if e=cmd.Run();e!=nil||out.overflow{return fallback(fmt.Errorf("FreshClam não confirmou atualização: %v",e))}
 v,st:=localVersion();if st!="fresh"{return fallback(fmt.Errorf("Base oficial atual não confirmada: %s",st))}
 if e=os.WriteFile(marker,[]byte(v),0600);e!=nil{return fallback(e)};return v,nil
}
