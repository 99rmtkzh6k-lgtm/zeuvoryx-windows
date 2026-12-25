package main
import (
 "context"
 "time"
 "github.com/zeuvoryx/zeuvoryx/engine"
 "github.com/zeuvoryx/zeuvoryx/signatureav"
)
// Called once per normal desktop scan, outside the State mutex, before persisting the final report.
func signaturePhase312(ctx context.Context, rep *engine.Report, publish func(*engine.Report), observe func(signatureav.Finding)) {
 rep.SignatureState="pending"
 defer func(){rep.Finished=time.Now();if ctx.Err()!=nil{rep.Cancelled=true;rep.SignatureState="partial"};publish(rep)}()
 if ctx.Err()!=nil{rep.SignatureState="partial";return}
 tool,e:=bundled314()
 if e!=nil{rep.SignatureState="unavailable";rep.SignatureProblem=e.Error();return}
 roots:=rep.SignatureRoots
 if len(roots)==0{rep.SignatureState="unavailable";rep.SignatureProblem="No verified roots for signature scan";return}
 rep.SignatureState="running";rep.SignatureProblem="Preparando ou atualizando base de assinaturas ClamAV";publish(rep)
 baseInfo,e:=ensureClam314(ctx,false);if e!=nil{rep.SignatureState="unavailable";rep.SignatureProblem=e.Error();return}
 rep.SignatureProblem="Base disponível; ClamAV examinando arquivos: "+baseInfo;publish(rep)
 observed := signatureav.WithActivityObserver(signatureav.WithObserver(ctx,observe), func(a signatureav.Activity) {
  rep.SignatureActivity = &a
  publish(rep)
 })
 r,e:=signatureav.ScanRoots(observed,tool,roots,signatureav.BundledDatabase(tool))
 rep.SignatureReports=append(rep.SignatureReports,r)
 if e!=nil||r.Partial{rep.SignatureState="partial";if e!=nil{rep.SignatureProblem=e.Error()+" | "+baseInfo}else{rep.SignatureProblem="ClamAV evidence incomplete | "+baseInfo}}else{rep.SignatureState="finished";rep.SignatureProblem=baseInfo}
 publish(rep)
}

// Publish the batch result; the live signal buffer separately supplies partial findings.
func(s *State) publishSignatureProgress314(scanID string,rep *engine.Report){
 s.mu.Lock();defer s.mu.Unlock();if !s.running||scanID==""||s.report.ScanID!=scanID{return}
 if rep.SignatureState!=""{s.report.SignatureState=rep.SignatureState}
 s.report.SignatureStartedMS315=rep.SignatureStartedMS315
 s.report.SignatureFinishedMS315=rep.SignatureFinishedMS315
 s.report.SignatureDurationMS315=rep.SignatureDurationMS315
 s.report.SignatureProblem=rep.SignatureProblem
 s.report.SignatureActivity=signatureav.CloneActivity(rep.SignatureActivity)
 s.report.SignatureRoots=append([]string(nil),rep.SignatureRoots...)
 s.report.SignatureReports=signatureav.CloneReports(rep.SignatureReports)
}
