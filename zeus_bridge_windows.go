//go:build windows

package main

import (
 "context"
 "fmt"
 "sync"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

type zeusBridgeStatus struct {
 Async zeuscore.AsyncStatus `json:"async"`
 Policy zeuscore.Policy `json:"policy"`
 SecurityActive bool `json:"security_active"`
 RuntimeAvailable bool `json:"runtime_available"`
 ResourcesKnown bool `json:"resources_known"`
 AvailableRAMBytes uint64 `json:"available_ram_bytes"`
 TotalRAMBytes uint64 `json:"total_ram_bytes"`
 Closed bool `json:"closed"`
}

type zeusBridge struct {
 mu sync.Mutex
 controller *zeuscore.Controller
 async *zeuscore.AsyncManager
 runtimePresent bool
 runtime *zeuscore.RuntimeSupervisor
 runtimeModels map[string]bool
 closed bool
 securityActive bool
 activeConvID string
 activeKnowledgeID string
 memoryPresent bool
 resources zeuscore.Resources
}

// Resource sampling belongs to the caller's background worker.
// No system resource queries run inside a binding or admission lock.
func newZeusBridge(root context.Context, infer zeuscore.Infer)*zeusBridge {
 return newZeusBridgeWithOptions(root,infer,zeuscore.AsyncOptions{})
}

func newZeusBridgeWithOptions(root context.Context,infer zeuscore.Infer,opts zeuscore.AsyncOptions)*zeusBridge {
 return newZeusBridgeWithMemory(root,infer,opts,nil)
}

func newZeusBridgeWithMemory(root context.Context,infer zeuscore.Infer,opts zeuscore.AsyncOptions,store zeuscore.KnowledgeStore)*zeusBridge {
 c:=&zeuscore.Controller{}
 b:=&zeusBridge{controller:c,runtimePresent:infer!=nil,memoryPresent:store!=nil}
 if store!=nil {opts.Dispatch=zeuscore.OfflineMemoryDispatch(store,b.memoryAllowed)}
 b.async=zeuscore.NewAsyncManager(root,c,infer,opts)
 return b
}

// newZeusBridgeWithRuntime wires the same supervisor used by the verified
// launcher to the async native bridge. Only a trusted caller may supply
// runtime paths and launch; this constructor does not discover or install files.
func newZeusBridgeWithRuntime(root context.Context, manifest zeuscore.RuntimeManifest, launch zeuscore.RuntimeLaunch, opts zeuscore.AsyncOptions, store zeuscore.KnowledgeStore)*zeusBridge {
 if launch==nil{return newZeusBridgeWithMemory(root,nil,opts,store)}
 supervisor:=zeuscore.NewRuntimeSupervisor(manifest,launch)
 b:=newZeusBridgeWithMemory(root,supervisor.Infer,opts,store)
 b.runtime=supervisor
 b.runtimeModels=make(map[string]bool,len(manifest.Models))
 for model:=range manifest.Models{b.runtimeModels[model]=true}
 return b
}

func(b *zeusBridge) runtimeEligible(r zeuscore.Resources)bool{
 model:=zeuscore.Select(r).Model
 return b.runtimePresent&&model!=""&&(b.runtime==nil||b.runtimeModels[model])
}

func(b *zeusBridge) memoryAllowed()bool{
 b.mu.Lock();defer b.mu.Unlock()
 r:=b.effectiveResources()
 return b.memoryPresent&&!b.closed&&r.Known&&r.Total>0&&r.Available<=r.Total&&!r.ScanActive
}

func(b *zeusBridge) effectiveResources()zeuscore.Resources {
 r:=b.resources
 r.ScanActive=r.ScanActive||b.securityActive
 return r
}

func(b *zeusBridge) applyResources(){
 r:=b.effectiveResources()
 if !b.runtimeEligible(r) && b.activeConvID!="" {
  b.async.Cancel(b.activeConvID)
 }
 if (!r.Known||r.Total==0||r.Available>r.Total||r.ScanActive)&&b.activeKnowledgeID!=""{b.async.Cancel(b.activeKnowledgeID)}
 b.controller.Update(r)
 if b.runtime!=nil{b.runtime.Update(r)}
}

// UpdateResources receives an already sampled resource snapshot.
func(b *zeusBridge) UpdateResources(r zeuscore.Resources){
 b.mu.Lock()
 defer b.mu.Unlock()
 if b.closed{return}
 old:=zeuscore.Select(b.effectiveResources())
 b.resources=r
 next:=zeuscore.Select(b.effectiveResources())
 if old.Model!=next.Model && b.activeConvID!=""{b.async.Cancel(b.activeConvID)}
 b.applyResources()
}

func(b *zeusBridge) Submit(r zeuscore.Request)(string,error){
 b.mu.Lock()
 defer b.mu.Unlock()
 if b.closed||b.async.Status().Closed{return "",zeuscore.ErrAsyncClosed}
 r=zeuscore.RouteVerifiedRequest(r)
 if r.Kind=="conversation" && !b.runtimeEligible(b.effectiveResources()){
  return "",zeuscore.ErrUnavailable
 }
 resources:=b.effectiveResources()
 if r.Kind=="knowledge"&&(!b.memoryPresent||!resources.Known||resources.Total==0||resources.Available>resources.Total||resources.ScanActive){return "",zeuscore.ErrKnowledgeUnavailable}
 id,err:=b.async.Submit(r)
 if err==nil{
  b.activeConvID=""
  b.activeKnowledgeID=""
  if r.Kind=="knowledge"{b.activeKnowledgeID=id}
  if r.Kind=="conversation"{b.activeConvID=id}
 }
 return id,err
}

func(b *zeusBridge) Poll(id string)zeuscore.AsyncResult{return b.async.Poll(id)}
func(b *zeusBridge) Cancel(id string)bool{return b.async.Cancel(id)}

func(b *zeusBridge) Status()zeusBridgeStatus{
 b.mu.Lock()
 defer b.mu.Unlock()
 a:=b.async.Status()
 r:=b.effectiveResources()
 p:=zeuscore.Select(r)
 return zeusBridgeStatus{Async:a,Policy:p,SecurityActive:r.ScanActive,RuntimeAvailable:b.runtimeEligible(r)&&!a.Closed&&!b.closed,ResourcesKnown:r.Known,AvailableRAMBytes:r.Available,TotalRAMBytes:r.Total,Closed:b.closed||a.Closed}
}

func(b *zeusBridge) SetSecurityActive(active bool){
 b.mu.Lock()
 defer b.mu.Unlock()
 if b.closed{return}
 b.securityActive=active
 b.applyResources()
}

// Close waits for cooperative dispatch cleanup; never call from STA.
func(b *zeusBridge) Close(){
 b.mu.Lock()
 b.closed=true
 if b.runtime!=nil{b.runtime.Stop()}
 b.mu.Unlock()
 b.async.Close()
}

// The desktop companion may query the bounded, immutable catalog without
// starting the model or touching the memory store. No scanner state is read.
type zeusFactReply struct {
 Handled bool `json:"handled"`
 Text string `json:"text"`
 Source string `json:"source"`
}

func(b *zeusBridge) VerifiedFact(question,language string)(zeusFactReply,error){
 b.mu.Lock()
 defer b.mu.Unlock()
 if b.closed||b.async.Status().Closed{return zeusFactReply{},zeuscore.ErrAsyncClosed}
 fact,ok:=zeuscore.VerifiedFactAnswer(question,language)
 return zeusFactReply{Handled:ok,Text:fact.Text,Source:fact.Source},nil
}

func registerZeusCoreBindings(bind func(string,any)bool,b *zeusBridge)error{
 if bind==nil||b==nil{return fmt.Errorf("zeus bridge: missing binding dependency")}
 for _,item:=range []struct{name string;fn any}{
 {"zeusCoreSubmit",b.Submit},{"zeusCorePoll",b.Poll},{"zeusCoreCancel",b.Cancel},{"zeusCoreStatus",b.Status},{"zeusCoreVerifiedFact",b.VerifiedFact},
 }{
  if !bind(item.name,item.fn){return fmt.Errorf("zeus bridge: binding failed: %s",item.name)}
 }
 return nil
}
