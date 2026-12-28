package main
import("context";"crypto/sha256";"encoding/json";"fmt";"os";"path/filepath";"sync";"time";"unsafe";"github.com/zeuvoryx/zeuvoryx/scanplan";"github.com/zeuvoryx/zeuvoryx/engine";"github.com/zeuvoryx/zeuvoryx/scopeprogress";"github.com/zeuvoryx/zeuvoryx/signatureav")
type parallelKey314 struct{}
func constrainedScan315()bool{
 m:=pMemory{Length:uint32(unsafe.Sizeof(pMemory{}))}
 ok,_,_:=pMem.Call(uintptr(unsafe.Pointer(&m)))
 return scanplan.Serial(ok!=0,m.Total,m.Available)
}
var signatureStage314 = make(chan struct{}, 1)
type behaviorResult314 struct{data map[string]any; problem string}
type windowsResult314 struct{data map[string]any; problem string}
// One ClamAV process plus the bounded ZEUVORYX worker pool, no per-file process fanout.
// Windows resident protection is not disabled or replaced. No parallel destructive operations.
func(s *State) concurrent314(ctx context.Context,roots []string,run func()(engine.Report,error))(engine.Report,error){
 scanID,_:=ctx.Value(scanIdentity309{}).(string)
 // Caller holds s.mu. Diagnostics without an active scan never publish to State.
 active:=func()bool{return s.running&&scanID!=""&&s.report.ScanID==scanID}
 s.mu.Lock();if active(){resetSignature314()};s.mu.Unlock()
 auxOpen:=true // guarded by s.mu; late auxiliary results cannot mutate another session
 invOpen:=true
 publishScope:=func(v scopeprogress.Inventory){s.mu.Lock();defer s.mu.Unlock();if active()&&invOpen{s.report.Inventory314=v}}
 publishScope(scopeprogress.Inventory{State:"counting"})
 self,_:=os.Executable()
 // Inventory must not delay the start of the actual scanner or signature engine.
 // Cancel its independent context when scanning ends; never claim full coverage from a partial inventory.
 invCtx,cancelInv:=context.WithCancel(ctx);defer cancelInv()
 invCh:=make(chan scopeprogress.Inventory,1)
 go func(){
  v:=scopeprogress.Enumerate(invCtx,roots,func(path string)bool{
   if s.quarantine!=nil&&s.quarantine.IsQuarantined(path){return true}
   return self!=""&&samePath(path,self)
  },publishScope)
  invCh<-v
 }()
 s.mu.Lock();mode:=s.report.ScanMode;if active(){s.report.SignatureState="pending"};s.mu.Unlock()
 serial:=constrainedScan315()
 if serial{s.mu.Lock();if active(){s.report.SignatureProblem="Modo de recursos limitados: ClamAV aguardará o scanner próprio"};s.mu.Unlock()}
 sig := make(chan engine.Report, 1)
 var sigCtx context.Context
 var stopSignature context.CancelFunc
 var signatureStarted time.Time
 var signatureMu sync.Mutex
 signatureOpen := true
 var lastSignatureActivity *signatureav.Activity
 var lastSignatureReports []signatureav.Report
 publishSignature := func(r *engine.Report) {
  signatureMu.Lock()
  defer signatureMu.Unlock()
  if signatureOpen { lastSignatureActivity = signatureav.CloneActivity(r.SignatureActivity); lastSignatureReports = signatureav.CloneReports(r.SignatureReports); s.publishSignatureProgress314(scanID,r) }
 }
 observeSignature := func(f signatureav.Finding) {
  signatureMu.Lock()
  defer signatureMu.Unlock()
  if signatureOpen { s.mu.Lock();if active(){publishSignature314(f)};s.mu.Unlock() }
 }
 beh:=make(chan behaviorResult314,1);win:=make(chan windowsResult314,1)
 firstWindowsAudit := make(chan struct{})
 watchCtx,stopWatch:=context.WithCancel(ctx);defer stopWatch()
 go func(){
  latest:=windowsResult314{problem:"Consulta Windows ainda não concluída"}
  refresh:=func(){
   v,e:=windowsSecurityAuditContext(watchCtx)
   if watchCtx.Err()!=nil{return}
   latest=windowsResult314{data:v};if e!=nil{latest.problem=e.Error()}
   if latest.data!=nil{latest.data["observedAt"]=time.Now().UTC().Format(time.RFC3339)}
   s.mu.Lock();if active()&&auxOpen{s.report.WindowsLocal314=latest.data;s.report.WindowsProblem314=latest.problem};s.mu.Unlock()
  }
  refresh()
  close(firstWindowsAudit)
  tick:=time.NewTicker(time.Minute);defer tick.Stop()
  for{select{case <-watchCtx.Done():win<-latest;return;case <-tick.C:refresh()}}
 }()
 limit := scanplan.SignatureBudget(mode)
 startSignature := func() {
  sigCtx, stopSignature = context.WithTimeout(ctx, limit)
  signatureStarted = time.Now()
  go func(stageCtx context.Context, started time.Time) {
   r := engine.Report{
    SignatureRoots: append([]string(nil), roots...),
    SignatureStartedMS315: started.UnixMilli(),
   }
   if stageCtx.Err()!=nil {
    r.SignatureState="partial"
    r.SignatureProblem="Etapa de assinaturas cancelada antes da execução; cobertura incompleta."
    r.Cancelled=true
    r.SignatureFinishedMS315=time.Now().UnixMilli()
    r.SignatureDurationMS315=time.Since(started).Milliseconds()
    publishSignature(&r)
    sig<-r
    return
   }
   publishSignature(&r)
   select {
   case signatureStage314 <- struct{}{}:
    known, total, _ := scanplan.Memory()
    if !scanplan.ClamCapacity(known, total) {
     r.SignatureState = "unavailable"
     r.SignatureProblem = "RAM física abaixo da recomendação do ClamAV (3 GiB); cobertura de assinaturas incompleta."
    } else {
     signaturePhase312(stageCtx, &r, publishSignature, observeSignature)
    }
    <-signatureStage314
   default:
    r.SignatureState = "unavailable"
    r.SignatureProblem = "A etapa anterior do ClamAV ainda está encerrando; cobertura de assinaturas incompleta."
   }
   if stageCtx.Err() == context.DeadlineExceeded && ctx.Err() == nil {
    r.SignatureState = "partial"
    r.SignatureProblem = fmt.Sprintf("ClamAV: limite de %d minutos da etapa de assinaturas atingido; cobertura incompleta.", int(limit/time.Minute))
   }
   r.SignatureFinishedMS315 = time.Now().UnixMilli()
   r.SignatureDurationMS315 = time.Since(started).Milliseconds()
   publishSignature(&r)
   sig <- r
  }(sigCtx, signatureStarted)
 }
 if !serial { startSignature() }
 behaviorCtx,stopBehavior:=context.WithCancel(ctx);defer stopBehavior()
 go func(){v,e:=behavior313Context(behaviorCtx);b:=behaviorResult314{data:v};if e!=nil{b.problem=e.Error()};s.mu.Lock();if active()&&auxOpen&&behaviorCtx.Err()==nil{s.report.BehaviorLocal=b.data;s.report.BehaviorProblem=b.problem};s.mu.Unlock();beh<-b}()
 scannerStarted:=time.Now()
 rep,e:=run()
 scannerElapsed:=time.Since(scannerStarted).Milliseconds()
 rep.ScannerDurationMS=&scannerElapsed
 if serial { startSignature() }
 // A completed scanner does not imply a completed inventory. Give inventory a
 // bounded opportunity to finish naturally; cancel only when it exceeds the budget.
 inv,invOK:=scopeprogress.AwaitResultContext(ctx,invCh,5*time.Second)
 cancelInv()
 s.mu.Lock();invOpen=false;if !invOK{inv=s.report.Inventory314;inv.State="partial";inv.Errors++};inv.ScannerDone=true;if active(){s.report.Inventory314=inv};s.mu.Unlock()
 b,bOK:=scopeprogress.AwaitResultContext(ctx,beh,10*time.Second);stopBehavior();if !bOK{b.problem="Sysmon opcional: consulta comportamental não terminou no prazo; cobertura indisponível"};if b.data==nil&&b.problem==""{b.problem="Sysmon opcional: sem evidência comportamental; cobertura indisponível"}
 r, signatureOK := scopeprogress.AwaitShutdown(sigCtx, sig, 10*time.Second)
 stopSignature()

 // Keep collecting Windows evidence while engines are active. A very short
 // scan gives its first read-only query a bounded chance to return as well.
 auditGrace, stopAuditGrace := context.WithTimeout(ctx, 10*time.Second)
 select {
 case <-firstWindowsAudit:
 case <-auditGrace.Done():
 }
 stopAuditGrace()
 stopWatch()
 w,wOK:=scopeprogress.AwaitResultContext(ctx,win,5*time.Second)
 if !wOK { w.problem="Consulta Windows não terminou no prazo de finalização; cobertura parcial" }
 s.mu.Lock();auxOpen=false;s.mu.Unlock()
 signatureMu.Lock()
 signatureOpen = false
 if !signatureOK { r.SignatureActivity = lastSignatureActivity; r.SignatureReports = lastSignatureReports }
 signatureMu.Unlock()
 if !signatureOK {
  r.SignatureState = "partial"
  r.SignatureStartedMS315 = signatureStarted.UnixMilli()
  r.SignatureDurationMS315 = time.Since(signatureStarted).Milliseconds()
  r.SignatureProblem = "ClamAV não confirmou o encerramento após o cancelamento da etapa; cobertura incompleta."
 }
 if !invOK || inv.Incomplete() || !wOK || r.SignatureState != "finished" { rep.Partial = true }
 rep.WindowsLocal314=w.data;rep.WindowsProblem314=w.problem
 rep.SignatureRoots=append([]string(nil),roots...)
 rep.SignatureActivity=r.SignatureActivity
 rep.SignatureState=r.SignatureState;rep.SignatureProblem=r.SignatureProblem;rep.SignatureReports=r.SignatureReports
 rep.SignatureStartedMS315=r.SignatureStartedMS315;rep.SignatureFinishedMS315=r.SignatureFinishedMS315;rep.SignatureDurationMS315=r.SignatureDurationMS315
 s.mu.Lock();if active(){rep.SignatureRecent314=signatureRecentFindings314();rep.SignatureRecentLimit314=100};s.mu.Unlock()
 rep.BehaviorLocal=b.data;rep.BehaviorProblem=b.problem
 rep.Inventory314=inv
 rep.ChangeMonitor315=changeMonitor315Snapshot()
 rep.Finished=time.Now();rep.Cancelled=rep.Cancelled||ctx.Err()!=nil
 return rep,e
}
func(s *State) parallelCustom314(ctx context.Context,path string,progress func(int,int64))(engine.Report,error){
 return s.concurrent314(ctx,[]string{path},func()(engine.Report,error){return s.scanner.Scan(engine.WithLiveReport(ctx,func(r engine.Report){s.publishLiveFor(ctx,r)}),path,progress)})
}
type diagnostic314 struct{
 Version string
 LocalFile bool
 ScannerFiles int
 ScannerAlerts int
 ClamState string
 ClamProblem string
 ClamVersion string
 ClamSignatures int64
 ClamFiles int64
 Windows map[string]any
 WindowsProblem string
 Behavior map[string]any
 BehaviorProblem string
 At time.Time
}
func realDiagnostic314()(diagnostic314,error){
 d:=diagnostic314{Version:engine.ScanEngineVersion,At:time.Now().UTC(),ClamState:"unavailable"}
 dir,e:=os.MkdirTemp("","zeuvoryx-diagnostic-");if e!=nil{return d,e};defer os.RemoveAll(dir)
 path:=filepath.Join(dir,"benign.txt");data:=[]byte("ZEUVORYX benign local diagnostic file")
 if e=os.WriteFile(path,data,0600);e!=nil{return d,e};back,e:=os.ReadFile(path);if e!=nil{return d,e}
 d.LocalFile=sha256.Sum256(data)==sha256.Sum256(back)
 ctx,cancel:=context.WithTimeout(context.Background(),20*time.Minute);defer cancel()
 st:=&State{scanner:engine.New()}
 r,e:=st.parallelCustom314(ctx,path,nil);d.ScannerFiles=r.Files;d.ScannerAlerts=len(r.Findings)
 d.ClamState=r.SignatureState;d.ClamProblem=r.SignatureProblem;d.Behavior=r.BehaviorLocal;d.BehaviorProblem=r.BehaviorProblem
 if len(r.SignatureReports)==1{v:=r.SignatureReports[0];d.ClamVersion=v.Version;d.ClamSignatures=v.KnownSignatures;d.ClamFiles=v.Scanned;if v.Problem!=""{d.ClamProblem=v.Problem};if v.Infected!=0{d.ClamState="unexpected_detection"}}
 if e!=nil{return d,e}
 d.Windows,e=windowsSecurityAudit();if e!=nil{d.WindowsProblem=e.Error()}
 return d,nil
}
func diagnosticCLI314()int{
 d,e:=realDiagnostic314();if e!=nil{fmt.Fprintln(os.Stderr,e);return 2}
 if e=json.NewEncoder(os.Stdout).Encode(d);e!=nil{return 2}
 if !d.LocalFile||d.ScannerFiles!=1||d.ScannerAlerts!=0||d.ClamState!="finished"||d.ClamFiles!=1||d.ClamSignatures<=0{return 2};return 0
}
