package main
import (
 "context"
 "time"
 "slices"
 "github.com/zeuvoryx/zeuvoryx/engine"
 "github.com/zeuvoryx/zeuvoryx/signatureav"
)
const liveFindingLimit=500
const liveErrorLimit=20
// Source owns its worker mutex. Copy only new, immutable finding and error entries.
type scanIdentity309 struct{}
func(s *State) publishLiveFor(ctx context.Context,src engine.Report) {
 id,_:=ctx.Value(scanIdentity309{}).(string)
 src.ScanID=id
 s.publishLive(src)
}
func(s *State) publishLive(src engine.Report) {
 s.mu.Lock();defer s.mu.Unlock()
 if !s.running||src.ScanID==""||src.ScanID!=s.report.ScanID{return}
 old:=s.report
 if src.Files<old.Files||src.Bytes<old.Bytes||src.Skipped<old.Skipped||src.ErrorCount<old.ErrorCount||len(src.Findings)<len(old.Findings)||len(src.Errors)<len(old.Errors){return}
 src.ScanID=old.ScanID;src.ScanMode=old.ScanMode
 if src.Inventory314.State==""{src.Inventory314=old.Inventory314}
 if src.SignatureState==""{src.SignatureState=old.SignatureState;src.SignatureProblem=old.SignatureProblem;src.SignatureRoots=old.SignatureRoots;src.SignatureReports=old.SignatureReports}
 if src.SignatureActivity==nil{src.SignatureActivity=old.SignatureActivity}
 if src.SignatureStartedMS315==0{src.SignatureStartedMS315=old.SignatureStartedMS315;src.SignatureFinishedMS315=old.SignatureFinishedMS315;src.SignatureDurationMS315=old.SignatureDurationMS315}
 if src.BehaviorLocal==nil{src.BehaviorLocal=old.BehaviorLocal;src.BehaviorProblem=old.BehaviorProblem}
 src.ChangeMonitor315=old.ChangeMonitor315
 src.SignatureRecent314=old.SignatureRecent314;src.SignatureRecentLimit314=old.SignatureRecentLimit314
 if src.WindowsLocal314==nil{src.WindowsLocal314=old.WindowsLocal314;src.WindowsProblem314=old.WindowsProblem314}
 if src.Started.IsZero(){src.Started=old.Started}
 src.Finished=time.Time{}
 src.InProgress=true;src.Partial=true;src.SnapshotAt=time.Now()
 src.EngineVersion=engine.ScanEngineVersion;src.BuildCommit=old.BuildCommit
 for _,f:=range src.Findings[len(old.Findings):]{
  f.Reasons=slices.Clone(f.Reasons);if f.AdaptiveScore!=nil{v:=*f.AdaptiveScore;f.AdaptiveScore=&v};old.Findings=append(old.Findings,f)
 }
 src.Findings=old.Findings
 src.EnsureFindings()
 src.Errors=append(old.Errors,src.Errors[len(old.Errors):]...)
 src.ErrorCategories=cloneErrorCounts(src.ErrorCategories)
 if src.ErrorCount<len(src.Errors){src.ErrorCount=len(src.Errors)}
 src.OmittedErrorDetails=src.ErrorCount-len(src.Errors)
 src.SkippedDetails=slices.Clone(src.SkippedDetails)
 s.report=src;s.files=src.Files;s.bytes=src.Bytes
}
func cloneErrorCounts(m map[string]int)map[string]int{
 if m==nil{return nil};n:=make(map[string]int,len(m));for k,v:=range m{n[k]=v};return n
}
// Caller holds State.mu. Copy the mutable slices before returning to WebView/JSON.
func(s *State) reportSnapshotLocked(view bool)(engine.Report,int){
 r:=s.report;total:=len(r.Findings)
 r.SignatureRoots=slices.Clone(r.SignatureRoots)
 r.SignatureReports=signatureav.CloneReports(r.SignatureReports)
 r.SignatureActivity=signatureav.CloneActivity(r.SignatureActivity)
 r.SignatureRecent314=slices.Clone(r.SignatureRecent314)
 if r.ScannerDurationMS!=nil{v:=*r.ScannerDurationMS;r.ScannerDurationMS=&v}
 r.ChangeMonitor315=changeMonitor315Snapshot()
 if view&&s.running&&len(r.Findings)>liveFindingLimit{r.Findings=r.Findings[len(r.Findings)-liveFindingLimit:]}
 if view&&len(r.Errors)>liveErrorLimit{r.Errors=r.Errors[len(r.Errors)-liveErrorLimit:]}
 r.Findings=append([]engine.Finding{},r.Findings...)
 for i:=range r.Findings{r.Findings[i].Reasons=slices.Clone(r.Findings[i].Reasons);if r.Findings[i].AdaptiveScore!=nil{v:=*r.Findings[i].AdaptiveScore;r.Findings[i].AdaptiveScore=&v}}
 r.Errors=append([]string(nil),r.Errors...)
 // Limit only the UI snapshot; exports retain all recorded skipped details.
 if view&&len(r.SkippedDetails)>liveErrorLimit{r.SkippedDetails=r.SkippedDetails[len(r.SkippedDetails)-liveErrorLimit:]}
 if view{r.OmittedErrorDetails=r.ErrorCount-len(r.Errors);if r.OmittedErrorDetails<0{r.OmittedErrorDetails=0}}
 r.SkippedDetails=slices.Clone(r.SkippedDetails)
 r.ErrorCategories=cloneErrorCounts(r.ErrorCategories)
 if s.running{r.SignatureRecent314=signatureRecentFindings314();r.SignatureRecentLimit314=100;r.InProgress=true;r.Partial=true;r.Finished=time.Time{};r.SnapshotAt=time.Now()}
 if r.SignatureStartedMS315>0&&r.SignatureFinishedMS315==0{elapsed:=time.Now().UnixMilli()-r.SignatureStartedMS315;if elapsed>=0{r.SignatureDurationMS315=elapsed}}
 r.UpdateCoverage()
 return r,total
}
func(s *State) snapshotForExport()(engine.Report,bool){
 s.mu.Lock();r,_:=s.reportSnapshotLocked(false);ok:=!r.Started.IsZero();s.mu.Unlock()
 if ok&&r.InProgress{r.Finished=r.SnapshotAt;r.Summarize();r.Finished=time.Time{};r.Partial=true}
 return r,ok
}
