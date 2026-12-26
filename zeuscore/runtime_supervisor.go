package zeuscore

import (
 "context"
 "errors"
 "sync"
 "time"
)

// RuntimeProcess is a provisioned process with independently verified identity.
// Close must terminate the owned process and release its resources.
type RuntimeProcess interface {
 Endpoint() RuntimeEndpoint
 CheckIdentity(context.Context,RuntimeSelection,RuntimeEndpoint) error
 Close() error
}
type RuntimeLaunch func(context.Context,RuntimeSelection,string)(RuntimeProcess,error)

// RuntimeSupervisor owns one process per request, with no idle resident model.
// A production launcher must enforce protected paths and OS containment.
type RuntimeSupervisor struct {
 mu sync.Mutex
 active bool
 closed bool
 cancel context.CancelFunc
 done chan struct{}
 resources Resources
 manifest RuntimeManifest
 launch RuntimeLaunch
}
func NewRuntimeSupervisor(m RuntimeManifest,launch RuntimeLaunch)*RuntimeSupervisor{
 models:=make(map[string]RuntimeComponent,len(m.Models))
 for k,v:=range m.Models{models[k]=v}
 m.Models=models
 return &RuntimeSupervisor{manifest:m,launch:launch}
}
func(s *RuntimeSupervisor) Update(r Resources){
 s.mu.Lock();defer s.mu.Unlock()
 old:=Select(s.resources).Model
 s.resources=r
 next:=Select(r).Model
 if s.cancel!=nil&&(next==""||next!=old){s.cancel()}
}
func(s *RuntimeSupervisor) Infer(ctx context.Context,model,question string)(answer string,err error){
 if len(question)==0||len(question)>8192{return "",ErrUnavailable}
 s.mu.Lock()
 r:=s.resources
 if s.closed||s.launch==nil||model==""||Select(r).Model!=model{s.mu.Unlock();return "",ErrUnavailable}
 if s.active{s.mu.Unlock();return "",ErrBusy}
 run,cancel:=context.WithTimeout(ctx,30*time.Second)
 done:=make(chan struct{})
 s.active=true;s.cancel=cancel;s.done=done
 s.mu.Unlock()
 defer func(){
 cancel()
 s.mu.Lock();s.active=false;s.cancel=nil;close(done);s.mu.Unlock()
 }()
 selection,err:=VerifyRuntimeSelection(run,r,s.manifest);if err!=nil{return "",err}
 token,err:=NewRuntimeToken();if err!=nil{return "",err}
 if err:=run.Err();err!=nil{return "",err}
 p,err:=s.launch(run,selection,token)
 if p!=nil{defer func(){if closeErr:=p.Close();closeErr!=nil{answer="";err=errors.Join(err,closeErr)}}()}
 if err!=nil{return "",err}
 if p==nil{return "",ErrRuntimeIdentity}
 endpoint:=p.Endpoint()
 if endpoint.Token!=token{return "",ErrRuntimeIdentity}
 if err:=p.CheckIdentity(run,selection,endpoint);err!=nil{return "",err}
 if err:=WaitRuntimeReady(run,endpoint,20*time.Second);err!=nil{return "",err}
 infer,err:=BindVerifiedRuntime(selection,endpoint,p.CheckIdentity);if err!=nil{return "",err}
 answer,err=infer(run,model,question)
 if run.Err()!=nil{return "",run.Err()}
 return answer,err
}
func(s *RuntimeSupervisor) Stop(){
 s.mu.Lock();defer s.mu.Unlock()
 s.closed=true
 if s.cancel!=nil{s.cancel()}
}
func(s *RuntimeSupervisor) Wait(ctx context.Context)error{
 s.mu.Lock()
 if !s.closed{s.mu.Unlock();return ErrRuntimePolicy}
 done:=s.done
 s.mu.Unlock()
 if done==nil{return nil}
 select{case <-done:return nil;case <-ctx.Done():return ctx.Err()}
}
