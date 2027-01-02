package main

import (
 "github.com/zeuvoryx/zeuvoryx/audit"
 "github.com/zeuvoryx/zeuvoryx/labcheck"
	"context"
    "log"
    "sync"
    "sync/atomic"
	"bytes"
	"os/exec"
	"path/filepath"
	"time"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	webview "github.com/jchv/go-webview2"
)

//go:embed desktop.html
var desktopHTML string

var desktopKernel = syscall.NewLazyDLL("kernel32.dll")
var desktopUser = syscall.NewLazyDLL("user32.dll")

func desktopFixedRoots(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	mask, _, e := desktopKernel.NewProc("GetLogicalDrives").Call()
	if mask == 0 {
		return nil, fmt.Errorf("GetLogicalDrives: %v", e)
	}
	var roots []string
	for i := 0; i < 26; i++ {
		if mask&(1<<i) == 0 {
			continue
		}
		root := fmt.Sprintf("%c:\\", 'A'+i)
		p, _ := syscall.UTF16PtrFromString(root)
		kind, _, _ := desktopKernel.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(p)))
		if kind == 3 {
			roots = append(roots, root)
		}
	}
	if len(roots) == 0 {
		return nil, fmt.Errorf("Nenhum disco local encontrado")
	}
	return roots, nil
}

func desktopError(text string) {
	p, _ := syscall.UTF16PtrFromString(text)
	t, _ := syscall.UTF16PtrFromString("ZEUVORYX")
	desktopUser.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(t)), 16)
}

// stopDesktopScan is the application shutdown boundary, not a UI recovery hook.
func stopDesktopScan(s *State) {
    s.mu.Lock()
    if s.cancel!=nil{s.cancel()}
    done:=s.scanDone
    s.mu.Unlock()
    if done!=nil{<-done}
}

// desktopSession holds security state across renderer generations. Test options
// are native-only (not exposed as bindings, flags, or renderer commands).
type desktopSessionOptions struct {
    dataPath string
    onReady func(webview.RecoveryView,uint64)
    onEvent func(uint64,string,int32)
    onSafe func()
    signatureClock func() time.Time // optional LAB-only native clock; nil in normal execution
}
type desktopSession struct {
    generation desktopGeneration
    events desktopProcessEvents
    budget desktopRecoveryBudget
    native *defenderController
    monitorEnabled atomic.Bool
    options *desktopSessionOptions
    recoveryScanDone chan struct{}
}
func (d *desktopSession) record(id uint64,source string,kind int32){
    log.Printf("desktop recovery generation=%d source=%s kind=%d",id,source,kind)
    if d.options!=nil&&d.options.onEvent!=nil{d.options.onEvent(id,source,kind)}
}
func waitDesktopScanPreserved(s *State){
    s.mu.Lock();done:=s.scanDone;s.mu.Unlock()
    if done!=nil{<-done}
}
func runDesktop(s *State, _ bool) {runDesktopSession(s,nil)}
func runDesktopSession(s *State, options *desktopSessionOptions){
    runtime.LockOSThread()
    defer runtime.UnlockOSThread()
    ole:=syscall.NewLazyDLL("ole32.dll");hr,_,_:=ole.NewProc("CoInitializeEx").Call(0,2)
    if int32(hr)<0{log.Printf("desktop STA initialization failed: 0x%08x",uint32(hr));waitDesktopScanPreserved(s);return};defer ole.NewProc("CoUninitialize").Call()
    appCtx,stopApp:=context.WithCancel(context.Background());defer stopApp()
    d:=&desktopSession{native:&defenderController{ctx:appCtx,run:runDefenderOperation},options:options}
    for{
        id,ok:=d.generation.begin();if !ok||!d.events.begin(id){waitDesktopScanPreserved(s);return}
        outcome:=runDesktopInstance(s,d,id)
        d.events.retire(id)
        d.generation.observe(id,outcome)
        reason,_:=d.generation.retire(id)
        if reason==desktopExitRecoverable{
            if d.recoveryScanDone==nil{continue};select{case <-d.recoveryScanDone:reason=desktopExitFatal;default:continue}
        }
        if reason==desktopExitVoluntary{stopDesktopScan(s);return}
        // Fail closed: no new bindings/operations, no forced cancel of an
        // existing scanner, no process enumeration or global termination.
        d.record(id,"safe-mode",0)
        if options!=nil&&options.onSafe!=nil{options.onSafe()}else{desktopError("Modo seguro: a interface não pôde ser recuperada. Nenhuma nova operação será iniciada. A varredura em curso e os relatórios serão preservados.")}
        waitDesktopScanPreserved(s)
        return
    }
}
func runDesktopInstance(s *State,d *desktopSession,id uint64)(reason desktopExitReason){
    reason=desktopExitFatal
    options:=webview.WebViewOptions{Debug:false,AutoFocus:true,WindowOptions:webview.WindowOptions{Title:"ZEUVORYX | 3.0.27 LAB",Width:920,Height:650,Center:true}}
    if d.options!=nil{options.DataPath=d.options.dataPath}
    w,closedDuringCreation:=webview.NewWithOptionsStatus(options)
    if w==nil{if closedDuringCreation{return desktopExitVoluntary};return desktopExitFatal}
    managed,ok:=w.(webview.RecoveryView);if !ok{w.Destroy();return desktopExitFatal}
    var closing atomic.Bool
    quarantineConsent := newQConsent()
    defer quarantineConsent.close()
    var operationGate sync.Mutex
    var policy desktopFailurePolicy
    var crashScanDone chan struct{}
    var crashObserved bool
    var userClosed bool
    var readyCalled bool
    var lastHeartbeat time.Time
    freeze:=func(){
        closing.Store(true)
        if !crashObserved{
            crashObserved=true
            s.mu.Lock();if s.running{crashScanDone=s.scanDone};s.mu.Unlock()
        }
        closing.Store(true)
        quarantineConsent.close()
        managed.SuspendRecoveryRPC()
    }
    defer func(){
        if e:=managed.DisposeManaged();e!=nil{
            log.Printf("desktop recovery generation=%d teardown: %v",id,e)
            // Any unconfirmed COM teardown prevents another generation.
            if reason==desktopExitRecoverable{reason=desktopExitFatal}
        }
    }()
    pid,e:=managed.RecoveryBrowserPID();if e!=nil{return}
    e=managed.AttachRecovery(func(kind int32){
        d.record(id,"ProcessFailed",kind)
        d.budget.fault()
        event,freezeUI:=policy.process(kind,time.Now())
        if freezeUI{freeze()}
        if event!=0{d.events.observe(id,event)}
    },func(kind int32,exitedPID uint32){
        d.record(id,"BrowserProcessExited",kind)
        if exitedPID!=pid||exitedPID==0{d.record(id,"ignored-browser-pid",kind);return}
        event,freezeUI:=policy.browser(kind,time.Now())
        if freezeUI{d.budget.fault();freeze()}
        if event!=0{d.events.observe(id,event)}
    },func(){
        userClosed=true;closing.Store(true);quarantineConsent.close();d.events.observe(id,desktopProcessVoluntary)
    })
    if e!=nil{log.Printf("desktop recovery subscription failed: %v",e);return}
    w.SetSize(540,400,webview.HintMin)
    desktopUser.NewProc("ShowWindow").Call(uintptr(w.Window()),3)
    nativeCtx,stopNative:=context.WithCancel(context.Background())
    defer stopNative()
    native:=d.native
    zeusMemory := &zeusLazyMemory{}
    zeus, probeZeusRuntime := newZeusDesktopBridge(nativeCtx, zeusMemory)
    zeusSecurity := newZeusSecurityGate(zeus)
    companionSTT := newZeusDesktopSTTService(nativeCtx,func()bool{status:=zeus.Status();return !status.Closed&&!status.SecurityActive})
    zeusSecurity.cancelSTT=companionSTT.cancelActive
    s.mu.Lock();activeScan:=s.running;existingDone:=s.scanDone;s.mu.Unlock()
    if activeScan&&existingDone!=nil{if release,ok:=zeusSecurity.Acquire();ok{go func(){<-existingDone;release()}()}}
    if native.status().Running{
        if release,ok:=zeusSecurity.Acquire();ok{go func(){ticker:=time.NewTicker(100*time.Millisecond);defer ticker.Stop();for native.status().Running{select{case <-nativeCtx.Done():return;case <-ticker.C:}};release()}()}
    }
    defer companionSTT.close()
    zeusDone := make(chan struct{})
    go func() {
        defer close(zeusDone)
        defer zeusMemory.Close()
        defer zeus.Close()
        zeus.UpdateResources(sampleZeusResourcesWindows())
        _ = probeZeusRuntime()
        ticker := time.NewTicker(time.Second)
        defer ticker.Stop()
        for {
            zeus.UpdateResources(sampleZeusResourcesWindows())
            select {
            case <-nativeCtx.Done(): return
            case <-ticker.C:
            }
        }
    }()
    defer func(){zeusSecurity.Seal();stopNative();<-zeusDone}()
    defer func(){
        closing.Store(true)
        stopNative()
        operationGate.Lock();defer operationGate.Unlock()
    }()
    startLocal := func(path string) (bool,error) {
        if !operationGate.TryLock(){return false,fmt.Errorf("Aguarde a operação atual")}; defer operationGate.Unlock()
        if closing.Load(){return false,fmt.Errorf("Interface em encerramento")}
        if native.status().Running { return false,fmt.Errorf("Aguarde a operação do Windows") }
        release, ok := zeusSecurity.Acquire()
        if !ok { return false,fmt.Errorf("Interface em encerramento") }
        if !s.startScan(path,true) { release(); return false,fmt.Errorf("Varredura já em andamento") }
        s.mu.Lock(); done := s.scanDone; s.mu.Unlock()
        if done != nil { go func(){ <-done; release() }() }
        return true,nil
    }
    monitorEnabled:=&d.monitorEnabled
    monitorCtx, stopMonitor := context.WithCancel(context.Background())
    monitorDone:=make(chan struct{})
    defer func(){stopMonitor();<-monitorDone}()
    initChangeMonitor315()
    go func(){defer close(monitorDone);runChangeMonitor315(monitorCtx,monitorEnabled.Load,func()bool{
        if monitorCtx.Err()!=nil||native.status().Running{return false}
        s.mu.Lock(); ready:=!s.running&&len(s.report.Findings)==0;s.mu.Unlock()
        if !ready{return false}
        ok,e:=startLocal(":quick:");return ok&&e==nil
    })}()
    var cleanupMu sync.Mutex
    var cleanupPlan *pa2Plan
    var cleanupPending bool
    var cleanupResult map[string]any
    var cleanupResultToken string
	bind := func(name string, fn any) bool {
		if e := w.Bind(name, fn); e != nil {
			desktopError(e.Error())
			return false
		}
		return true
	}
    if !registerMusic19(bind, newMusic19Store()) { return }
    var signatureClock func() time.Time
    if d.options!=nil {signatureClock=d.options.signatureClock}
    if !registerSignature(bind,signatureClock) {return}
    if err := registerZeusCoreBindings(bind, zeus); err != nil { return }
    if err := registerZeusSTTBindings(bind, companionSTT); err != nil { return }
    // Diagnostics is opt-in; recording stays in memory and never uses a network connection.
    var diag diagRecorder
    collectDiag := func() diagSample {
        s.mu.Lock()
        v:=diagSample{At:time.Now().UTC(),ScanRunning:s.running,Files:s.files,Bytes:s.bytes,ScanFinished:!s.report.Finished.IsZero(),ScanCancelled:s.report.Cancelled,Skipped:s.report.Skipped,Findings:len(s.report.Findings),ScanError:s.err!="",MonitorEnabled:monitorEnabled.Load(),Indicators:len(s.scanner.IOC)}
        s.mu.Unlock()
        var mem runtime.MemStats;runtime.ReadMemStats(&mem);v.GoHeapBytes=mem.HeapAlloc
        n:=native.status();v.DefenderRunning=n.Running;v.DefenderOperation=diagOp(n.Operation);v.DefenderError=n.Error!=""
        if n.Operation=="remediate" && !n.Running && n.Error=="" {v.ActiveBefore=diagCount(n.Result["activeBefore"]);v.ActiveAfter=diagCount(n.Result["activeAfter"])}
        return v
    }
    diagCtx, stopDiag:=context.WithCancel(context.Background())
    diagDone:=make(chan struct{})
    defer func(){stopDiag();<-diagDone}()
    go func(){defer close(diagDone);ticker:=time.NewTicker(2*time.Second);defer ticker.Stop();for{select{case <-diagCtx.Done():return;case <-ticker.C:diag.capture(collectDiag)}}}()
    if !bind("diagStart",func()bool{return diag.begin(time.Now(),collectDiag)}){return}
    if !bind("diagStop",func()bool{return diag.stop(time.Now(),collectDiag)}){return}
    if !bind("diagReport",diag.report){return}
    if !bind("diagExport",func()(string,error){return exportDiag(diag.report())}){return}
	if !bind("zLabCheck", labcheck.Run) { return }
 if !bind("getScanState", func() map[string]any {
        lastHeartbeat=time.Now();policy.heartbeat();d.budget.heartbeat(lastHeartbeat)
		s.mu.Lock()
		defer s.mu.Unlock()
		report,total:=s.reportSnapshotLocked(true)
		return map[string]any{"running": s.running, "files": s.files, "bytes": s.bytes, "report": report, "finding_total":total, "done": !s.running && !report.Finished.IsZero(), "error": s.err, "monitor": monitorEnabled.Load()}
	}) {
		return
	}
	if !bind("minimizeApp", func() bool { w.Dispatch(func(){desktopUser.NewProc("ShowWindow").Call(uintptr(w.Window()),6)}); return true }) { return }
    if !bind("setMonitor", func(enabled bool) bool { monitorEnabled.Store(enabled); return enabled }) { return }
    if !bind("previewCleanup", func() (map[string]any,error) {
        cleanupMu.Lock(); defer cleanupMu.Unlock()
        if cleanupPending||closing.Load(){return nil,fmt.Errorf("Aguarde a operação atual")}
        if !operationGate.TryLock(){return nil,fmt.Errorf("Aguarde a operação atual")};defer operationGate.Unlock()
        s.mu.Lock();running:=s.running;s.mu.Unlock()
        if running||native.status().Running{return nil,fmt.Errorf("Aguarde a operação atual")}
        cleanupPlan=nil
        root,e:=pa2TempRoot();if e!=nil{return nil,e}
        audit,e:=pa2OpenLocalAudit();if e!=nil{return nil,fmt.Errorf("Auditoria local indisponível; limpeza bloqueada")}
        defer audit.Close()
        if pa2Overlap(root,s.quarantine.Dir){if e:=audit.Record(root,"quarantine_overlap","preview",time.Now());e!=nil{return nil,fmt.Errorf("Auditoria local indisponível; limpeza bloqueada")};return nil,fmt.Errorf("Raiz temporária coincide com a quarentena")}
        p,e:=pa2PlanTempLogged(root,time.Now(),audit.Record);if e!=nil{return nil,e}
        cleanupPlan=p
        return map[string]any{"files":len(p.files),"bytes":p.bytes,"token":p.token},nil
    }) { return }
    if !bind("applyCleanup", func(token string) (bool,error) {
        cleanupMu.Lock();defer cleanupMu.Unlock()
        if cleanupPending||closing.Load(){return false,fmt.Errorf("Aguarde a operação atual")}
        p,e:=pa2Consume(&cleanupPlan,token,time.Now());if e!=nil{return false,e}
        if len(p.files)==0{return false,fmt.Errorf("Nenhum arquivo elegível")}
        cleanupPending=true;cleanupResult=nil;cleanupResultToken=token
        // Run the native modal outside the WebView2 callback; no JavaScript boolean authorizes deletion.
        w.Dispatch(func(){
            finish:=func(result map[string]any){cleanupMu.Lock();defer cleanupMu.Unlock();cleanupResult=result;cleanupPending=false}
            audit,e:=pa2OpenLocalAudit();if e!=nil{finish(map[string]any{"error":"Auditoria local indisponível; limpeza bloqueada"});return}
            defer audit.Close()
            refuseAll:=func(reason string)bool{
                for _,v:=range p.files{if e:=audit.Record(filepath.Join(p.root,v.name),reason,"consent",time.Now());e!=nil{finish(map[string]any{"error":"Auditoria local indisponível; limpeza bloqueada"});return false}}
                return true
            }
            if closing.Load()||!time.Now().Before(p.expires){if refuseAll("expired_or_closing"){finish(map[string]any{"error":"Prévia vencida ou interface encerrando"})};return}
            msg,_:=syscall.UTF16PtrFromString(fmt.Sprintf("Remover até %d arquivos .tmp antigos (%d bytes), somente em %s? Não inclui pastas, quarentena ou dados do Zeus.",len(p.files),p.bytes,p.root))
            title,_:=syscall.UTF16PtrFromString("ZEUVORYX — Confirmar limpeza")
            answer,_,_:=desktopUser.NewProc("MessageBoxW").Call(uintptr(w.Window()),uintptr(unsafe.Pointer(msg)),uintptr(unsafe.Pointer(title)),0x134)
            alive,_,_:=desktopUser.NewProc("IsWindow").Call(uintptr(w.Window()))
            if answer!=6||alive==0||closing.Load()||!time.Now().Before(p.expires){if refuseAll("consent_not_granted_or_expired"){finish(map[string]any{"cancelled":true})};return}
            if !operationGate.TryLock(){if refuseAll("operation_busy"){finish(map[string]any{"error":"Operação em andamento"})};return};defer operationGate.Unlock()
            s.mu.Lock();defer s.mu.Unlock()
            if s.running||native.status().Running||closing.Load(){if refuseAll("operation_busy"){finish(map[string]any{"error":"Operação em andamento"})};return}
            n,b,skip,e:=pa2ApplyTempLogged(p,time.Now(),audit.Record)
            if e!=nil{finish(map[string]any{"error":fmt.Sprintf("Auditoria local falhou; limpeza interrompida. Removidos: %d; bytes lógicos: %d; recusados: %d",n,b,skip)});return}
            finish(map[string]any{"files":n,"bytes":b,"skipped":skip})
        })
        return true,nil
    }) { return }
    if !bind("cleanupStatus",func(token string)(map[string]any,error){
        cleanupMu.Lock();defer cleanupMu.Unlock()
        if token==""||token!=cleanupResultToken{return nil,fmt.Errorf("Identificador de limpeza inválido")}
        if cleanupPending{return map[string]any{"pending":true},nil}
        return cleanupResult,nil
    }){return}
    // F-004 K01: request-only renderer. The native host owns the token,
    // target identity, journal and the one real affirmative dialog.
    if !bind("previewQuarantineDelete",func(target string)(map[string]any,error){
        if !operationGate.TryLock(){return quarantineConsent.preview(s.quarantine.Dir,target,false)}
        defer operationGate.Unlock()
        s.mu.Lock();defer s.mu.Unlock()
        return quarantineConsent.preview(s.quarantine.Dir,target,!closing.Load()&&!s.running&&!native.status().Running)
    }){return}
    if !bind("requestQuarantineDelete",func(target,token string)(bool,error){
        a,e:=quarantineConsent.consume(target,token)
        if e!=nil{return false,e}
        w.Dispatch(func(){
            quarantineConsent.show(a,uintptr(w.Window()),zResolveLanguage(zReadLanguage()),closing.Load,&operationGate,s,native)
        })
        return true,nil
    }){return}
    if !bind("quarantineDeleteStatus",quarantineConsent.status){return}
    if !bind("cancelQuarantineDelete",quarantineConsent.cancel){return}

    if !bind("windowsSecurityAudit", windowsSecurityAudit) { return }
    if !bind("nativeStart", func(op string) (bool,error) {
        // Bulk remediation does not identify an exact consented target. Keep
        // Defender's own protections and scan policy intact; refuse this RPC.
        if op=="remediate"{return false,fmt.Errorf("defender_bulk_remediation_not_authorized")}
        operationGate.Lock(); defer operationGate.Unlock()
        if closing.Load(){return false,fmt.Errorf("Interface em encerramento")}
        s.mu.Lock(); defer s.mu.Unlock()
        if s.running { return false,fmt.Errorf("Encerre a varredura ZEUVORYX antes de executar outra operação") }
        release, ok := zeusSecurity.Acquire()
        if !ok { return false,fmt.Errorf("Interface em encerramento") }
        e:=native.start(op)
        if e!=nil { release(); return false,e }
        go func(){
            ticker:=time.NewTicker(100*time.Millisecond);defer ticker.Stop()
            for native.status().Running {
                select {case <-nativeCtx.Done(): return;case <-ticker.C:}
            }
            release()
        }()
        return true,nil
    }) { return }
    if !bind("nativeStatus", native.status) { return }
    if !bind("assessFraud", assessFraud) { return }
    if !bind("incidentPlan", incidentPlan) { return }
    var intelClientInstance = intelClient()
    snapshotPath,snapshotErr:=intelSnapshotPath()
    snapshot:=newIntelSnapshot()
    if snapshotErr==nil { snapshot,snapshotErr=loadSnapshot(snapshotPath) }
    s.mu.Lock();if snapshotErr==nil&&!s.running { merged,e:=mergeIntel(s.scanner.IOC,snapshot.Hashes);snapshotErr=e;if e==nil{s.scanner.IOC=merged} };s.mu.Unlock()
    var lastIntelSync time.Time
    if !bind("assessLink",func(raw string)(LinkAssessment,error){s.mu.Lock();defer s.mu.Unlock();return assessWithReputation(raw,snapshot.URLs)}){return}
    if !bind("importReputation",func(raw string)(int,error){
        urls,e:=parseReputationList(raw);if e!=nil{return 0,e};s.mu.Lock();defer s.mu.Unlock()
        if snapshotErr!=nil{return 0,fmt.Errorf("Base local indisponível: %v",snapshotErr)}
        next:=snapshot;next.URLs=urls;next.Updated=time.Now();if e=saveSnapshot(snapshotPath,next);e!=nil{return 0,e};snapshot=next;return len(urls),nil
    }){return}
    if !bind("clamStatus",func()string{if _,e:=clamExecutable();e!=nil{return e.Error()};return "ClamAV localizado; base e operação serão verificadas ao examinar arquivo"}){return}
    if !bind("chooseClamFile",chooseClamFile){return}
    if !bind("clamScanFile",func(path string)(map[string]any,error){operationGate.Lock();defer operationGate.Unlock();s.mu.Lock();running:=s.running;s.mu.Unlock();if running||native.status().Running{return nil,fmt.Errorf("Aguarde a operação atual")};if closing.Load(){return nil,fmt.Errorf("Interface em encerramento")};release,ok:=zeusSecurity.Acquire();if !ok{return nil,fmt.Errorf("Interface em encerramento")};defer release();return clamScanFile(path)}){return}
    applyIntel := func(added map[string]string, remote bool) (map[string]any,error) {
        operationGate.Lock(); defer operationGate.Unlock()
        s.mu.Lock(); defer s.mu.Unlock()
        if s.running || native.status().Running {return nil,fmt.Errorf("Aguarde o fim das operações de varredura")}
        merged,e:=mergeIntel(s.scanner.IOC,added);if e!=nil{return nil,e}
        if snapshotErr!=nil{return nil,fmt.Errorf("Base local indisponível: %v",snapshotErr)}
        next:=snapshot;next.Hashes=merged;next.Updated=time.Now();if e=saveSnapshot(snapshotPath,next);e!=nil{return nil,e};snapshot=next
        delta:=len(merged)-len(s.scanner.IOC);s.scanner.IOC=merged
        if remote {lastIntelSync=time.Now()}
        return map[string]any{"added":delta,"total":len(merged),"sourceRecords":len(added)},nil
    }
    if !bind("intelStatus",func()map[string]any{
        s.mu.Lock();defer s.mu.Unlock();errText:="";if snapshotErr!=nil{errText=snapshotErr.Error()};return map[string]any{"total":len(s.scanner.IOC),"lastSync":lastIntelSync,"savedAt":snapshot.Updated,"urls":len(snapshot.URLs),"storageError":errText}
    }){return}
    if !bind("importThreatHashes",func(raw string)(map[string]any,error){
        v,e:=parseHashList(raw);if e!=nil{return nil,e};return applyIntel(v,false)
    }){return}
    if !bind("syncThreatHashes",func(key string)(map[string]any,error){
        v,e:=fetchBazaar(nativeCtx,intelClientInstance,key);if e!=nil{return nil,e};return applyIntel(v,true)
    }){return}
    if !bind("checkKnownCVE",func(id string)(kevResult,error){return fetchKEV(nativeCtx,intelClientInstance,id)}){return}
    if !bind("startScan", func() (bool,error) { return startLocal("") }) {
		return
	}
	if !bind("startQuickScan", func() (bool,error) { return startLocal(":quick:") }) { return }
	if !bind("chooseVideo", chooseVideo) { return }
	if !bind("verifyVideo", verifyVideo) { return }
	if !bind("stopScan", func() bool {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.cancel != nil {
			s.cancel()
			return true
		}
		return false
	}) {
		return
	}
	if !bind("quarantineList", s.quarantine.List) {
		return
	}
	if !bind("isolate", func(path string) (bool, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.running {
			return false, fmt.Errorf("Aguarde a varredura")
		}
		if strings.Contains(path, " :: ") {
			return false, fmt.Errorf("Entrada interna de ZIP")
		}
		var hash string
 hitIndex:=-1
		for i, f := range s.report.Findings {
			if f.Path == path && f.QuarantineEligible {
 hitIndex=i
				hash = f.SHA256
				break
			}
		}
		if hash == "" || hitIndex<0 {
			return false, fmt.Errorf("Alerta inválido; refaça a análise")
		}
		info, e := os.Lstat(path)
		if e != nil {
			return false, e
		}
		if !info.Mode().IsRegular() {
			return false, fmt.Errorf("Arquivo não regular")
		}
		f, e := os.Open(path)
		if e != nil {
			return false, e
		}
		h := sha256.New()
		_, e = io.Copy(h, f)
		ce := f.Close()
		if e != nil {
			return false, e
		}
		if ce != nil {
			return false, ce
		}
		if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), hash) {
			return false, fmt.Errorf("Arquivo alterado desde a análise")
		}
		_, e = s.quarantine.AddVerified(s.report.Findings[hitIndex])
        if e==nil {
            findings:=s.report.Findings[:0:0]
            for _,f:=range s.report.Findings { if f.Path!=path { findings=append(findings,f) } }
            s.report.Findings=findings
 s.report.Summarize()
        }
        return e == nil, e
	}) {
		return
	}
	if !bind("restoreItem", func(id string) (bool, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.running {
			return false, fmt.Errorf("Aguarde a varredura")
		}
		e := s.quarantine.Restore(id)
		return e == nil, e
	}) {
		return
	}
	if !bind("auditHistory",func()(audit.History,error){
 a,e:=audit.Default();if e!=nil{return audit.History{},e};return a.History()
 }){return}
 if !bind("auditExportHistory",func(id string)(string,error){
 a,e:=audit.Default();if e!=nil{return "",e};data,e:=a.ReadReport(id);if e!=nil{return "",e}
 return jsonReport315("zeuvoryx-history",data)
 }){return}
 if !bind("openReports315",openReports315){return}
 if !bind("autoReportStatus315",autoReportStatus315){return}
 if !bind("reportText315",func(kind,id string)(string,error){
 switch kind {
 case "current":
  r,ok:=s.snapshotForExport();if !ok{return "",fmt.Errorf("Nenhuma varredura iniciada")}
  return formatReportText315(r)
 case "history":
  a,e:=audit.Default();if e!=nil{return "",e};data,e:=a.ReadReport(id);if e!=nil{return "",e}
  return formatRawReportText315(data)
 case "diag":
  r:=diag.report();if len(r.Samples)==0{return "",fmt.Errorf("Nenhuma amostra de diagnóstico")}
  return formatReportText315(r)
 default:return "",fmt.Errorf("Tipo de relatório inválido")
 }
 }){return}
 if !bind("savedReportText315",readLastReportText315){return}
 if !bind("exportHTML315",func(kind,id string)(string,error){
  switch kind{
  case "current":
   r,ok:=s.snapshotForExport();if !ok{return "",fmt.Errorf("Nenhuma varredura iniciada")};return htmlReport315("zeuvoryx-report",r)
  case "history":
   a,e:=audit.Default();if e!=nil{return "",e};data,e:=a.ReadReport(id);if e!=nil{return "",e};return htmlReport315("zeuvoryx-history",data)
  case "diag":
   r:=diag.report();if len(r.Samples)==0{return "",fmt.Errorf("Nenhuma amostra de diagnóstico")};return htmlReport315("zeuvoryx-diagnostico",r)
  default:return "",fmt.Errorf("Tipo de relatório inválido")
  }
 }){return}
 if !bind("exportReport",func()(string,error){
 r,ok:=s.snapshotForExport();if !ok{return "",fmt.Errorf("Nenhuma varredura iniciada")}
 dir,e:=reportDirectory315();if e!=nil{return "",e}
 return exportEngineReceipts327(dir,r.ScanID,r,native.status(),func()(string,error){return jsonReport315("zeuvoryx-report",r)})
 }){return}
	mode := zReadLanguage()
    lang := zResolveLanguage(mode)
    if !bind("zSetLanguage", func(mode string) (string,error) {
        if err := zSaveLanguage(mode); err != nil { return "",err }
        return zResolveLanguage(mode),nil
    }) { return }
    localized := strings.Replace(desktopHTML, `data-z-mode="auto" data-z-lang="pt-BR"`, `data-z-mode="`+mode+`" data-z-lang="`+lang+`"`,1)
    w.SetHtml(signatureAttach(music19Attach(localized)))
    // The STA pumps real COM events and normal window messages. No nested
    // pump from a ProcessFailed callback.
    alive:=managed.RunManaged(func()bool{
        if !lastHeartbeat.IsZero()&&!readyCalled{
            readyCalled=true
            d.record(id,"ui-heartbeat",0)
            if d.options!=nil&&d.options.onReady!=nil{d.options.onReady(managed,id)}
        }
        if d.events.allowRecovery(id){return true}
        return policy.pairTimedOut(time.Now())
    })
    if userClosed{return desktopExitVoluntary}
    if !alive||!d.events.claimRecovery(id){return desktopExitFatal}
    operationGate.Lock();operationGate.Unlock()
    if crashScanDone==nil{s.mu.Lock();if s.running{crashScanDone=s.scanDone};s.mu.Unlock()}
    delay,ok:=d.budget.reserve()
    if !ok{return desktopExitFatal}
    deadline:=time.Now().Add(delay)
    d.record(id,"backoff-ms",int32(delay/time.Millisecond))
    w.SetTitle("ZEUVORYX — Recuperando interface")
    scanFinished:=func()bool{
        if crashScanDone==nil{return false}
        select{case <-crashScanDone:return true;default:return false}
    }
    // Keep the same host window alive during the wait so a real close can
    // cancel it. The renderer cannot dispatch any new operation.
    alive=managed.RunManaged(func()bool{now:=time.Now();return scanFinished()||policy.pairTimedOut(now)&&!d.events.claimedReady(id)||!now.Before(deadline)&&d.events.claimedReady(id)})
    if userClosed{return desktopExitVoluntary}
    if scanFinished(){d.record(id,"scan-finished-during-backoff",0);return desktopExitFatal}
    if !alive||!d.events.claimedReady(id){return desktopExitFatal}
    // Scanner state is never reset. Only the controller is disposed.
    d.recoveryScanDone=crashScanDone
    return desktopExitRecoverable
}

// chooseVideo opens the standard Windows file picker; no user text is evaluated as a command.
func chooseVideo() (string,error) {
    ps := filepath.Join(os.Getenv("SystemRoot"),"System32","WindowsPowerShell","v1.0","powershell.exe")
    script := `[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false); Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.OpenFileDialog; $d.Filter = 'Vídeos MP4/MOV|*.mp4;*.mov|Todos os arquivos|*.*'; $d.CheckFileExists = $true; if ($d.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { [Console]::WriteLine($d.FileName) }; $d.Dispose()`
    ctx,cancel:=context.WithTimeout(context.Background(),5*time.Minute); defer cancel()
    cmd:=exec.CommandContext(ctx,ps,"-NoProfile","-STA","-Command",script)
    cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true}
    b,e:=cmd.Output(); if e!=nil{return "",e}; return strings.TrimSpace(string(b)),nil
}

func chooseClamFile() (string,error) {
    ps := filepath.Join(os.Getenv("SystemRoot"),"System32","WindowsPowerShell","v1.0","powershell.exe")
    script := `[Console]::OutputEncoding = [System.Text.UTF8Encoding]::new($false); Add-Type -AssemblyName System.Windows.Forms; $d = New-Object System.Windows.Forms.OpenFileDialog; $d.Filter = 'Todos os arquivos|*.*'; $d.CheckFileExists = $true; if ($d.ShowDialog() -eq [System.Windows.Forms.DialogResult]::OK) { [Console]::WriteLine($d.FileName) }; $d.Dispose()`
    ctx,cancel:=context.WithTimeout(context.Background(),5*time.Minute); defer cancel()
    cmd:=exec.CommandContext(ctx,ps,"-NoProfile","-STA","-Command",script)
    cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true}
    b,e:=cmd.Output(); if e!=nil{return "",e}; return strings.TrimSpace(string(b)),nil
}

type limitedMediaOutput struct { b bytes.Buffer; n int }
func (w *limitedMediaOutput) Write(p []byte)(int,error){
    if len(p)>w.n { return 0,fmt.Errorf("relatório excedeu o limite de segurança") }
    n,e:=w.b.Write(p);w.n-=n;return n,e
}

// C2PA reads signed provenance; absence or presence is not a deepfake verdict.
func verifyVideo(path string) (map[string]any,error) {
    path,e:=filepath.Abs(strings.TrimSpace(path));if e!=nil{return nil,e}
    ext:=strings.ToLower(filepath.Ext(path));if ext!=".mp4"&&ext!=".mov" {return nil,fmt.Errorf("selecione um vídeo MP4 ou MOV")}
    st,e:=os.Lstat(path);if e!=nil{return nil,e};if !st.Mode().IsRegular(){return nil,fmt.Errorf("arquivo não regular")}
    exe,e:=os.Executable();if e!=nil{return nil,e}
    tool:=filepath.Join(filepath.Dir(exe),"media-verifier","c2patool.exe")
    if st,e:=os.Stat(tool);e!=nil||!st.Mode().IsRegular(){return nil,fmt.Errorf("verificador C2PA não instalado; reinstale o pacote completo")}
    ctx,cancel:=context.WithTimeout(context.Background(),3*time.Minute);defer cancel()
    cmd:=exec.CommandContext(ctx,tool,path)
    cmd.Dir=filepath.Dir(tool);cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true}
    stdout:=&limitedMediaOutput{n:8<<20};stderr:=&limitedMediaOutput{n:256<<10};cmd.Stdout=stdout;cmd.Stderr=stderr
    e=cmd.Run()
    if ctx.Err()!=nil{return nil,ctx.Err()}
    if e!=nil { msg:=stderr.b.String();if strings.Contains(strings.ToLower(msg),"no claim found"){return map[string]any{"status":"inconclusivo: nenhuma credencial encontrada","details":"A ausência de credenciais não comprova que o vídeo é real ou gerado por IA."},nil};return map[string]any{"status":"inconclusivo: falha ou formato sem suporte","details":msg},nil }
    var report any
    if e=json.Unmarshal(stdout.b.Bytes(),&report);e!=nil{return nil,fmt.Errorf("relatório C2PA inválido: %w",e)}
    return map[string]any{"status":"relatório de procedência disponível; confira a validação e o emissor","details":report},nil
}

func exportEngineReceipts327(dir,scanID string,r any,operation defenderState,saveConsolidated func()(string,error))(string,error){
 // Export separate evidence without attributing independent Windows operations to this scan.
 raw,e:=json.Marshal(r);if e!=nil{return "",e}
 var fields map[string]json.RawMessage
 if e=json.Unmarshal(raw,&fields);e!=nil{return "",e}
 nativeFields:=make(map[string]json.RawMessage)
 clamFields:=make(map[string]json.RawMessage)
 windowsFields:=make(map[string]json.RawMessage)
 for k,v:=range fields{
  switch{
  case strings.HasPrefix(k,"signature_"):clamFields[k]=v
  case strings.HasPrefix(k,"windows_"):windowsFields[k]=v
  default:nativeFields[k]=v
  }
 }
 receipts:=[]struct{prefix string;value any}{
  {"zeuvoryx-native",map[string]any{"engine":"ZEUVORYX","scan_id":scanID,"evidence":nativeFields}},
  {"zeuvoryx-defender",map[string]any{"engine":"Microsoft Defender","related_zeuvoryx_scan_id":scanID,"status_query":windowsFields,"latest_independent_operation":operation,"association":"Latest Windows operation is independent; no exclusive link to this scan is established."}},
  {"zeuvoryx-clamav",map[string]any{"engine":"ClamAV","related_zeuvoryx_scan_id":scanID,"evidence":clamFields,"coverage_note":"Missing receipts do not establish absence of threats."}},
 }
 var created []string
 for _,receipt:=range receipts{
  p,err:=writeAutoReport315(dir,receipt.prefix,receipt.value)
  if err!=nil{for _,f:=range created{_ = os.Remove(f)};return "",fmt.Errorf("Exportação independente: %w",err)}
  created=append(created,p)
 }
 p,e:=saveConsolidated()
 if e!=nil{for _,f:=range created{_ = os.Remove(f)};return "",e}
 return p,e
}
