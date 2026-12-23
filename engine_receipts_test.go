package main

import (
    "encoding/json"
    "errors"
    "os"
    "strings"
    "sync"
    "testing"
    "time"
)

func TestEngineReceipts315(t *testing.T) {
    t.Setenv("HOME",t.TempDir())
    t.Setenv("USERPROFILE",os.Getenv("HOME"))
    start:=time.Now()
    id:="48259909cd961ce207042a740737bd43"
    a:=ownReceipt(newReceipt("ZEUVORYX","quick"),id,start,start.Add(113015*time.Millisecond),3439,true,false,"",
        map[string]any{"bytes":11219011113,"skipped":17,"error_count":16,"heuristic_alerts":1})
    d:=defenderReceipt(newReceipt("DEFENDER","full"),map[string]any{"scanMode":"full","scanState":"observed_completed","threatCount":0},nil)
    b:=ownReceipt(newReceipt("ZEUVORYX","quick"),"second",start,start.Add(time.Second),2,false,false,"",nil)
    ids:=map[string]bool{}
    for _,r:=range []engineReceipt{a,d,b} {
        sessionReceipts.add(r)
        key:="request/"+r.Motor+"/"+r.ID
        path,e:=saveReceipt(key)
        if e!=nil {t.Fatal(e)}
        raw,e:=os.ReadFile(path)
        if e!=nil {t.Fatal(e)}
        text,e:=readLastReportText315()
        if e!=nil {t.Fatal(e)}
        var got engineReceipt
        if json.Unmarshal(raw,&got)!=nil || got.ID!=r.ID || ids[got.ID] || got.Motor!=r.Motor || len(got.ID)!=36 || !strings.Contains(text,got.ID) { t.Fatal("request mismatch") }
        ids[got.ID]=true
        if got.Motor=="DEFENDER" && (got.Native!=nil || got.Files!=nil || got.Threats!=nil || got.State!="UNVERIFIED" || strings.Contains(text,id)) {t.Fatal("reused local result")}
        if got.ID==a.ID && (got.State!="PARTIAL" || *got.Files!=3439 || *got.Duration!=113015) {t.Fatal("field fixture changed")}
    }
    if _,e:=saveReceipt("request/DEFENDER/"+a.ID); e==nil {t.Fatal("cross-engine selection")}
    if _,e:=saveReceipt("request/ZEUVORYX/unknown");e==nil {t.Fatal("unknown selection")}
}

func TestNoAttribution315(t *testing.T) {
    for _,state:=range []string{"ambiguous","unavailable","observed_cancelled","truncated","no_events","observed_completed"} {
        r:=defenderReceipt(newReceipt("DEFENDER","full"),map[string]any{"scanMode":"full","scanState":state,"observedScanId":"foreign"},nil)
        if r.Native!=nil || r.Files!=nil || r.Threats!=nil || r.State!="UNVERIFIED" {t.Fatal(state)}
    }
    for _,reason:=range []string{"busy","timeout","cancelled"} {
        r:=defenderReceipt(newReceipt("DEFENDER","quick"),nil,errors.New(reason))
        if r.Problem!=reason || r.Native!=nil || r.Threats!=nil { t.Fatal(reason) }
    }
    c:=clamReceipt(newReceipt("CLAMAV","quick"),"unavailable","missing",nil,0)
    if c.State!="ENGINE_UNAVAILABLE" || c.Threats!=nil || c.Files!=nil || c.Native!=nil {t.Fatal(c.State)}
}

func TestConcurrentReceipts315(t *testing.T){
    var book receiptBook
    var wg sync.WaitGroup
    for i:=0;i<40;i++ {
        wg.Add(1)
        go func(){
            defer wg.Done()
            book.add(newReceipt("DEFENDER","full"))
            book.list()
        }()
    }
    wg.Wait()
    if len(book.list())!=32 { t.Fatal("unbounded session") }
    for _,entry:=range book.list(){
        data,e:=book.read(entry.Key)
        if e!=nil || !json.Valid(data) {t.Fatal("invalid receipt")}
    }
}
