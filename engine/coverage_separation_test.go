package engine

import (
    "testing"
    "github.com/zeuvoryx/zeuvoryx/auditmetrics"
    "github.com/zeuvoryx/zeuvoryx/signatureav"
)
func TestCoverageSeparation(t *testing.T) {
    for _,tc:=range []struct{name string; errs int64; sysmon bool; skipped int; windowsProblem string; running bool; wantPartial bool; wantExecution,wantCoverage,wantAccounting,wantBehavior string}{
        {"optional Sysmon absent, known errors",0,false,0,"",false,false,"complete","complete","confirmed","unavailable"},
        {"optional Sysmon absent, unknown errors",-1,false,0,"",false,false,"complete","partial","unconfirmed","unavailable"},
        {"Sysmon present",0,true,0,"",false,false,"complete","complete","confirmed","available"},
        {"mandatory native skipped",0,true,1,"",false,true,"partial","partial","unconfirmed","available"},
        {"mandatory Windows evidence incomplete",0,false,0,"Windows query failed",false,true,"complete","complete","confirmed","unavailable"},
        {"running",0,false,0,"",true,true,"partial","partial","unconfirmed","unavailable"},
    } {
        t.Run(tc.name,func(t *testing.T){
            r:=Report{SignatureState:"finished",Skipped:tc.skipped,WindowsProblem314:tc.windowsProblem,InProgress:tc.running}
            q:=signatureav.Report{Errors:tc.errs,NativeSummaryPresent:true,Evidence:auditmetrics.Signature(1,0,100,tc.errs,nil,false)}
            r.SignatureReports=[]signatureav.Report{q}
            if tc.sysmon{r.BehaviorLocal=map[string]any{"test_fixture":true}}else{r.BehaviorProblem="Sysmon opcional: cobertura indisponível"}
            r.Summarize()
            if r.Partial!=tc.wantPartial||r.FileScanExecution!=tc.wantExecution||r.FileCoverage!=tc.wantCoverage||r.FileCoverageAccounting!=tc.wantAccounting||r.BehaviorCoverage!=tc.wantBehavior{t.Fatalf("coverage contract %+v",r)}
            if tc.errs<0&&(r.SignatureReports[0].Errors!=-1||r.SignatureReports[0].Evidence.ErrorCountKnown||r.SignatureReports[0].Evidence.EngineErrors!=nil){t.Fatal("unknown turned into zero")}
        })
    }
    r:=Report{SignatureState:"partial",SignatureReports:[]signatureav.Report{{Partial:true}}}
    r.Summarize()
    if !r.Partial||r.FileScanExecution!="partial"||r.FileCoverage!="partial"{t.Fatal("ClamAV incomplete incorrectly accepted")}
}
