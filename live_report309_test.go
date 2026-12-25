package main
import("testing";"github.com/zeuvoryx/zeuvoryx/scanretry";"time";"context";"os";"path/filepath";"github.com/zeuvoryx/zeuvoryx/engine";"github.com/zeuvoryx/zeuvoryx/signatureav")
func Test309LiveReportSnapshots(t *testing.T){
 s:=&State{running:true,report:engine.Report{ScanID:"test",ScanMode:"full",Started:time.Now()}}
 raw:=engine.Report{ScanID:"test",Root:"test",Started:time.Now(),Files:1,Bytes:10,Findings:[]engine.Finding{{Path:"first",Risk:100}},Errors:[]string{"denied"},ErrorCount:1,Skipped:1,ErrorCategories:map[string]int{"access_denied":1}}
 s.publishLive(raw)
 a,n:=s.reportSnapshotLocked(true)
 if !a.InProgress||!a.Partial||!a.Finished.IsZero()||n!=1||a.ErrorCount!=1||a.ScanID!="test"{t.Fatalf("invalid partial %+v",a)}
 raw.ErrorCategories["access_denied"]=2;raw.Findings=append(raw.Findings,engine.Finding{Path:"second"})
 raw.Files=2;raw.Bytes=20;s.publishLive(raw)
 b,ok:=s.snapshotForExport();if !ok||!b.InProgress||!b.Partial||!b.Finished.IsZero()||len(b.Findings)!=2||b.Files!=2{t.Fatalf("export %+v",b)}
 if len(a.Findings)!=1||a.ErrorCategories["access_denied"]!=1{t.Fatal("snapshot mutated")}
 for i:=0;i<600;i++{raw.Findings=append(raw.Findings,engine.Finding{Path:"test"})};s.publishLive(raw)
 c,total:=s.reportSnapshotLocked(true);d,_:=s.snapshotForExport()
 if len(c.Findings)!=500||total!=602||len(d.Findings)!=602{t.Fatal("display cap lost full report")}
 s.running=false;s.publishLive(engine.Report{Files:1000});if s.report.Files!=2{t.Fatal("late publication")}
}
func Test309RootLiveBeforeCompletion(t *testing.T){
 dir:=t.TempDir();q:=filepath.Join(t.TempDir(),"q");if e:=os.Mkdir(q,0700);e!=nil{t.Fatal(e)}
 data:=[]byte("X5O!P%@AP[4\\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*")
 if e:=os.WriteFile(filepath.Join(dir,"test.txt"),data,0600);e!=nil{t.Fatal(e)}
 s:=&State{running:true,scanner:engine.New(),quarantine:&engine.Quarantine{Dir:q},report:engine.Report{ScanID:"test",Started:time.Now()}}
 observed:=false;r:=s.scanRoots(context.WithValue(context.Background(),scanIdentity309{},"test"),[]string{dir},"",func(n int,b int64){if n>0{v,_:=s.snapshotForExport();if v.InProgress&&len(v.Findings)==1{observed=true}}})
 if !observed||len(r.Findings)!=1||r.Files!=1{t.Fatalf("no live alert before end: %v %+v",observed,r)}
}
func Test309CustomLiveBeforeCompletion(t *testing.T){
 dir:=t.TempDir();if e:=os.WriteFile(filepath.Join(dir,"plain.txt"),[]byte("ordinary file"),0600);e!=nil{t.Fatal(e)}
 s:=&State{running:true,report:engine.Report{ScanID:"test",Started:time.Now()}}
 r,e:=engine.New().Scan(engine.WithLiveReport(context.Background(),func(r engine.Report){s.publishLiveFor(context.WithValue(context.Background(),scanIdentity309{},"test"),r)}),dir,nil)
 v,_:=s.snapshotForExport()
 if e!=nil||r.Files!=1||v.Files!=1||!v.InProgress{t.Fatalf("custom live %+v %+v %v",r,v,e)}
}

func Test314SignatureReportSurvivesScannerSnapshot(t *testing.T){
 s:=&State{running:true,report:engine.Report{ScanID:"test314",Started:time.Now()}}
 roots:=[]string{"root-a","root-b"}
 rep:=engine.Report{SignatureState:"running",SignatureRoots:roots,SignatureReports:[]signatureav.Report{{Root:"root-a",Partial:true,Scanned:-1,Findings:[]signatureav.Finding{{Kind:"heuristic_or_limit",Signature:"Heuristics.Limits.Exceeded.MaxScanTime"}}}}}
 s.publishSignatureProgress314("test314",&rep)
 s.publishLive(engine.Report{ScanID:"test314",Files:4,Bytes:10})
 snap,ok:=s.snapshotForExport()
 if !ok||snap.SignatureState!="running"||len(snap.SignatureReports)!=1||snap.SignatureReports[0].Scanned!=-1||!snap.Partial{t.Fatalf("lost signature progress: %+v",snap)}
 rep.SignatureReports=append(rep.SignatureReports,signatureav.Report{Root:"root-b",Scanned:2})
 rep.SignatureState="partial";s.publishSignatureProgress314("test314",&rep)
 after,_:=s.snapshotForExport()
 if len(after.SignatureReports)!=2||after.SignatureState!="partial"||len(snap.SignatureReports)!=1{t.Fatal("snapshot changed or missing second root")}
 s.running=false;rep.SignatureState="finished";s.publishSignatureProgress314("test314",&rep)
 if s.report.SignatureState!="partial"{t.Fatal("late report changed finished session")}
}

func TestP0SkippedSnapshotIsolation(t *testing.T){
 s:=&State{running:true,report:engine.Report{ScanID:"test",Started:time.Now()}}
 raw:=engine.Report{ScanID:"test",Skipped:1,ErrorCount:1,SkippedDetails:[]scanretry.SkippedError{{Path:"locked.tmp",CodigoWindows:32,Hora:time.Now().UTC(),Motivo:"sharing violation"}}}
 s.publishLive(raw);raw.SkippedDetails[0].Path="changed"
 a,_:=s.snapshotForExport();if len(a.SkippedDetails)!=1||a.SkippedDetails[0].Path!="locked.tmp"{t.Fatal(a.SkippedDetails)}
 a.SkippedDetails[0].Path="changed again"
 b,_:=s.snapshotForExport();if len(b.SkippedDetails)!=1||b.SkippedDetails[0].Path!="locked.tmp"{t.Fatal(b.SkippedDetails)}
}

func Test309RejectForeignSession(t *testing.T){
 s:=&State{running:true,report:engine.Report{ScanID:"new",Started:time.Now()}}
 old:=context.WithValue(context.Background(),scanIdentity309{},"old")
 current:=context.WithValue(context.Background(),scanIdentity309{},"new")
 s.publishLiveFor(current,engine.Report{Files:2,Bytes:20})
 s.publishLiveFor(old,engine.Report{Files:99,Bytes:999})
 s.publishLiveFor(context.Background(),engine.Report{Files:100,Bytes:1000})
 s.publishSignatureProgress314("old",&engine.Report{SignatureState:"finished"})
 s.publishSignatureProgress314("",&engine.Report{SignatureState:"finished"})
 if s.report.Files!=2||s.report.Bytes!=20||s.report.SignatureState!=""{t.Fatal("foreign session modified active report")}
 s.publishSignatureProgress314("new",&engine.Report{SignatureState:"running"})
 if s.report.SignatureState!="running"{t.Fatal("valid signature publication rejected")}
 s.running=false
 s.publishLiveFor(current,engine.Report{Files:3,Bytes:30})
 if s.report.Files!=2{t.Fatal("finished session accepted publication")}
}

func Test327SkippedViewCap(t *testing.T) {
 s := &State{report: engine.Report{Started: time.Now(), ErrorCount: 40, Skipped: 40, ErrorCategories: map[string]int{"access_denied": 40}}}
 for i := 0; i < 40; i++ {
  s.report.SkippedDetails = append(s.report.SkippedDetails, scanretry.SkippedError{Path: "locked.tmp", CodigoWindows: 5})
  if i < 30 { s.report.Errors = append(s.report.Errors, "denied") }
 }
 s.report.OmittedErrorDetails = 10
 for _, running := range []bool{true, false} {
  s.running = running
  view, _ := s.reportSnapshotLocked(true)
  full, _ := s.reportSnapshotLocked(false)
  if len(view.SkippedDetails) != 20 || len(view.Errors) != 20 || view.OmittedErrorDetails != 20 || view.ErrorCount != 40 || view.ErrorCategories["access_denied"] != 40 { t.Fatal("invalid bounded view") }
  if len(full.SkippedDetails) != 40 || len(full.Errors) != 30 || full.OmittedErrorDetails != 10 { t.Fatal("export evidence lost") }
 }
}
