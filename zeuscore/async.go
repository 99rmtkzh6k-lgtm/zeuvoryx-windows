package zeuscore

import (
 "context"
 "crypto/rand"
 "encoding/hex"
 "errors"
 "sync"
 "time"
 "unicode/utf8"
)

const AsyncMaxHistory = 32
const AsyncDefaultTimeout = 30*time.Second
type AsyncState string
const (
 AsyncStatePending AsyncState = "pending"
 AsyncStateCompleted AsyncState = "completed"
 AsyncStateCancelled AsyncState = "cancelled"
 AsyncStateFailed AsyncState = "failed"
 AsyncStateInvalid AsyncState = "invalid"
)
var ErrAsyncClosed = errors.New("async manager closed")
var ErrAsyncInvalid = errors.New("invalid request")
type AsyncDispatchFunc func(context.Context, Request, *Controller, Infer)(Response,error)
type AsyncOptions struct { Timeout, ResultTTL time.Duration; MaxHistory int; Dispatch AsyncDispatchFunc }
type AsyncResult struct {
 ID string `json:"id"`
 State AsyncState `json:"state"`
 Text string `json:"text,omitempty"`
 Source string `json:"source,omitempty"`
 Error string `json:"error,omitempty"`
}
type AsyncStatus struct {
 ActiveID string `json:"active_id,omitempty"`
 Busy bool `json:"busy"`
 Closed bool `json:"closed"`
 HistoryCount int `json:"history_count"`
}
type asyncEntry struct { result AsyncResult; cancel context.CancelFunc; finished time.Time }
type AsyncManager struct {
 mu sync.Mutex
 root context.Context
 cancel context.CancelFunc
 controller *Controller
 infer Infer
 opts AsyncOptions
 closed bool
 active string
 entries map[string]*asyncEntry
 history []string
 wg sync.WaitGroup
}
func NewAsyncManager(root context.Context,c *Controller,infer Infer,o AsyncOptions)*AsyncManager {
 if root==nil {root=context.Background()}
 ctx,cancel:=context.WithCancel(root)
 if o.Timeout<=0 || o.Timeout>AsyncDefaultTimeout {o.Timeout=AsyncDefaultTimeout}
 if o.ResultTTL<=0 {o.ResultTTL=10*time.Minute}
 if o.MaxHistory<=0 || o.MaxHistory>AsyncMaxHistory {o.MaxHistory=AsyncMaxHistory}
 if o.Dispatch==nil {o.Dispatch=Dispatch}
 return &AsyncManager{root:ctx,cancel:cancel,controller:c,infer:infer,opts:o,entries:make(map[string]*asyncEntry)}
}
func validAsyncText(s string,n int)bool{return len(s)<=n && utf8.ValidString(s)}
func (m *AsyncManager) Submit(r Request)(string,error){
 if r.Kind!="support" && r.Kind!="arithmetic" && r.Kind!="conversation" && r.Kind!="knowledge" && r.Kind!="fact" {return "",ErrAsyncInvalid}
 if r.Language!="pt" && r.Language!="en" && r.Language!="es" {return "",ErrAsyncInvalid}
 if !validAsyncText(r.Question,8192)||!validAsyncText(r.Initial,1024)||!validAsyncText(string(r.Topic),1024)||len(r.Steps)>32{return "",ErrAsyncInvalid}
 r.Steps=append([]ArithmeticStep(nil),r.Steps...)
 for _,s:=range r.Steps {if !validAsyncText(s.Operation,1024)||!validAsyncText(s.Operand,1024){return "",ErrAsyncInvalid}}
 var raw [16]byte
 if _,err:=rand.Read(raw[:]);err!=nil{return "",err}
 id:=hex.EncodeToString(raw[:])
 m.mu.Lock()
 defer m.mu.Unlock()
 m.prune()
 if m.closed||m.root.Err()!=nil{return "",ErrAsyncClosed}
 if m.active!=""{return "",ErrBusy}
 if _,exists:=m.entries[id];exists{return "",ErrBusy}
 ctx,cancel:=context.WithTimeout(m.root,m.opts.Timeout)
 e:=&asyncEntry{result:AsyncResult{ID:id,State:AsyncStatePending},cancel:cancel}
 m.entries[id]=e
 m.active=id
 m.wg.Add(1)
 go m.run(ctx,e,r)
 return id,nil
}
func(m *AsyncManager)run(ctx context.Context,e *asyncEntry,r Request){
 defer m.wg.Done()
 result:=AsyncResult{ID:e.result.ID,State:AsyncStateFailed,Error:"dispatch failed"}
 defer func(){
  if recover()!=nil {result=AsyncResult{ID:result.ID,State:AsyncStateFailed,Error:"dispatch panic"}}
  m.mu.Lock()
  defer m.mu.Unlock()
  // Observe cancellation before releasing the context.
  switch ctx.Err(){
  case context.Canceled: result=AsyncResult{ID:result.ID,State:AsyncStateCancelled,Error:"cancelled"}
  case context.DeadlineExceeded: result=AsyncResult{ID:result.ID,State:AsyncStateFailed,Error:"deadline exceeded"}
  }
  e.cancel()
  if e.result.State==AsyncStatePending {e.result=result}
  e.finished=time.Now()
  m.history=append(m.history,result.ID)
  m.active=""
  m.prune()
 }()
 if ctx.Err()!=nil{return}
 resp,err:=m.opts.Dispatch(ctx,r,m.controller,m.infer)
 if err!=nil {
  if errors.Is(err,context.Canceled){result.State=AsyncStateCancelled;result.Error="cancelled"} else if errors.Is(err,context.DeadlineExceeded){result.Error="deadline exceeded"}
  return
 }
 if !validAsyncText(resp.Text,32768)||!validAsyncText(resp.Source,1024){result.Error="invalid or oversized response";return}
 result=AsyncResult{ID:result.ID,State:AsyncStateCompleted,Text:resp.Text,Source:resp.Source}
}
func(m *AsyncManager)prune(){
 now:=time.Now()
 for len(m.history)>0 {
  id:=m.history[0]
  if len(m.history)<=m.opts.MaxHistory && now.Sub(m.entries[id].finished)<m.opts.ResultTTL{break}
  delete(m.entries,id)
  m.history=m.history[1:]
 }
}
func(m *AsyncManager)Poll(id string)AsyncResult{
 m.mu.Lock();defer m.mu.Unlock();m.prune()
 if e:=m.entries[id];e!=nil{return e.result}
 return AsyncResult{State:AsyncStateInvalid}
}
func(m *AsyncManager)Cancel(id string)bool{
 m.mu.Lock();defer m.mu.Unlock()
 e:=m.entries[id]
 if e==nil||e.result.State!=AsyncStatePending{return false}
 e.result.State=AsyncStateCancelled;e.result.Error="cancelled";e.cancel()
 return true
}
func(m *AsyncManager)Status()AsyncStatus{
 m.mu.Lock();defer m.mu.Unlock();m.prune()
 return AsyncStatus{ActiveID:m.active,Busy:m.active!="",Closed:m.closed||m.root.Err()!=nil,HistoryCount:len(m.history)}
}
// Close waits for cooperative dispatch cleanup. Call outside the UI thread.
func(m *AsyncManager)Close(){
 m.mu.Lock();m.closed=true;m.cancel();m.mu.Unlock();m.wg.Wait()
}
