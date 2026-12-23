package main

import (
    "crypto/rand"
    "encoding/json"
    "fmt"
    "sync"
    "time"
)

// One capture per request. A native scan identifier is never synthesized.
type reportRequest struct {
    ID string `json:"request_id"`
    Motor string `json:"engine"`
    Mode string `json:"mode"`
    Requested time.Time `json:"requested_at"`
}
type engineReceipt struct {
    reportRequest
    Native *string `json:"scan_id"`
    Source string `json:"source"`
    Version string `json:"version"`
    Start *time.Time `json:"started_at"`
    End *time.Time `json:"finished_at"`
    Duration *int64 `json:"duration_ms"`
    Captured time.Time `json:"captured_at"`
    State string `json:"state"`
    Coverage string `json:"coverage"`
    Files *int64 `json:"files_scanned"`
    Threats *int64 `json:"threats_detected"`
    Evidence any `json:"evidence"`
    Limit string `json:"limitations"`
    Problem string `json:"error,omitempty"`
}

func newReceipt(motor,mode string) engineReceipt {
    var b [16]byte
    rand.Read(b[:])
    b[6]=(b[6]&15)|64
    b[8]=(b[8]&63)|128
    id:=fmt.Sprintf("%x-%x-%x-%x-%x",b[:4],b[4:6],b[6:8],b[8:10],b[10:])
    return engineReceipt{reportRequest:reportRequest{id,motor,mode,time.Now().UTC()},
        Version:"3.0.26 LAB",State:"UNVERIFIED",Coverage:"UNKNOWN"}
}

// Immutable session index. Never fall back to another request on a miss.
type receiptEntry struct {
    Key string `json:"key"`
    Label string `json:"label"`
    data json.RawMessage
}
type receiptBook struct {
    mu sync.Mutex
    rows []receiptEntry
}
var sessionReceipts receiptBook

func (b *receiptBook) add(r engineReceipt) {
    r.Captured=time.Now().UTC()
    data,err:=json.Marshal(r)
    if err!=nil || len(data)>512*1024 {
        r.Evidence=nil
        r.State="UNVERIFIED"
        r.Files=nil
        r.Threats=nil
        r.Coverage="UNKNOWN"
        r.Limit="Evidência excedeu o limite ou falhou na serialização."
        data,err=json.Marshal(r)
        if err!=nil { return }
    }
    key:="request/"+r.Motor+"/"+r.ID
    label:=fmt.Sprintf("%s · %s · %s · %s · %s",r.Motor,r.Mode,r.Requested.Local().Format("02/01 15:04:05"),r.State,r.ID)
    b.mu.Lock()
    defer b.mu.Unlock()
    for _,v:=range b.rows { if v.Key==key { return } }
    b.rows=append([]receiptEntry{{key,label,data}},b.rows...)
    if len(b.rows)>32 { b.rows[32]=receiptEntry{}; b.rows=b.rows[:32] }
}
func (b *receiptBook) list() []receiptEntry {
    b.mu.Lock()
    defer b.mu.Unlock()
    out:=make([]receiptEntry,len(b.rows))
    for i,v:=range b.rows { out[i]=receiptEntry{Key:v.Key,Label:v.Label} }
    return out
}
func (b *receiptBook) read(key string) (json.RawMessage,error) {
    b.mu.Lock()
    defer b.mu.Unlock()
    for _,v:=range b.rows { if v.Key==key { return append(json.RawMessage(nil),v.data...),nil } }
    return nil,fmt.Errorf("Solicitação ausente ou expirada. Selecione outra.")
}
func saveReceipt(key string)(string,error){
    raw,err:=sessionReceipts.read(key)
    if err!=nil { return "",err }
    var r reportRequest
    if err=json.Unmarshal(raw,&r);err!=nil{return "",err}
    return jsonReport315("zeuvoryx-"+r.Motor+"-"+r.ID,raw)
}

func ownReceipt(r engineReceipt,id string,start,end time.Time,files int64,partial,cancelled bool,problem string,summary any) engineReceipt {
    r.Source="ZEUVORYX/local"
    r.Problem=problem
    if id=="" || start.IsZero() || end.Before(start) {
        r.Limit="Identificação ou período inválido."
        return r
    }
    ms:=end.Sub(start).Milliseconds()
    r.Native=&id
    r.Start,r.End,r.Duration=&start,&end,&ms
    r.Files=&files
    r.State,r.Coverage="COMPLETED","REQUESTED_SCOPE"
    if partial { r.State,r.Coverage="PARTIAL","PARTIAL" }
    if problem!="" { r.State,r.Coverage="FAILED","PARTIAL" }
    if cancelled { r.State,r.Coverage="INTERRUPTED","PARTIAL" }
    r.Evidence=summary
    r.Limit="Alertas não equivalem a ameaças confirmadas. Sem somar outros motores."
    return r
}

func clamReceipt(r engineReceipt,state,problem string,roots any,count int) engineReceipt {
    r.Source="ClamAV/signature_reports"
    r.Problem=problem
    r.Limit="Etapa de assinaturas. Contagens por raiz não são somadas."
    r.State="UNVERIFIED"
    switch state {
    case "unavailable": r.State="ENGINE_UNAVAILABLE"
    case "cancelled","interrupted": r.State="INTERRUPTED"
    case "partial": r.State="PARTIAL"
    case "finished": if count>0 && problem=="" { r.State="STAGE_FINISHED" }
    }
    r.Evidence=map[string]any{"signature_state":state}
    if count>0 && state!="unavailable" { r.Evidence=map[string]any{"signature_state":state,"roots":roots} }
    return r
}

func defenderReceipt(r engineReceipt,result map[string]any,err error) engineReceipt {
    r.Source="Microsoft-Windows-Windows Defender/Operational"
    r.Limit="Sem vínculo exclusivo com a solicitação. Eventos observados não comprovam o resultado."
    if err!=nil { r.Problem=err.Error(); return r }
    if result["scanMode"]!=r.Mode { r.Problem="Modalidade não confirmada";return r }
    evidence:=map[string]any{}
    for _,field:=range []string{"requestState","requestedUtc","markerRecordId","eventQueryState","scanState","events","observedScanId"} {
        if v,ok:=result[field];ok {evidence[field]=v}
    }
    // Start-MpScan exposes no exclusive request token. Even one matching
    // temporal pair remains an observation, never a verified native ID.
    r.Evidence=evidence
    return r
}

func receiptHeuristics(findings any) any {
    data,err:=json.Marshal(findings)
    if err!=nil { return nil }
    var items []struct{Kind string `json:"kind"`}
    if json.Unmarshal(data,&items)!=nil {return nil}
    n:=0
    for _,f:=range items {
        if f.Kind=="" {return nil}
        if f.Kind=="heuristic" || f.Kind=="heuristic_alert" {n++}
    }
    return n
}
