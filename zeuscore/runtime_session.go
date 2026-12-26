package zeuscore

import (
 "context"
 "errors"
 "sync"
)

var ErrRuntimeSessionClosed = errors.New("runtime session closed")

// RuntimeSession owns cancellation for one local inference session.
// It does not launch a process or attest operating-system cleanup.
type RuntimeSession struct {
 mu sync.Mutex
 root context.Context
 cancel context.CancelFunc
 active bool
 closed bool
 done chan struct{}
}
func NewRuntimeSession(root context.Context)*RuntimeSession{
 ctx,cancel:=context.WithCancel(root)
 return &RuntimeSession{root:ctx,cancel:cancel}
}
func(s *RuntimeSession) Run(fn func(context.Context)error)error{
 if fn==nil{return ErrRuntimePolicy}
 s.mu.Lock()
 if s.closed||s.root.Err()!=nil{s.mu.Unlock();return ErrRuntimeSessionClosed}
 if s.active{s.mu.Unlock();return ErrBusy}
 s.active=true
 done:=make(chan struct{})
 s.done=done
 s.mu.Unlock()
 defer func(){s.mu.Lock();s.active=false;close(done);s.mu.Unlock()}()
 return fn(s.root)
}
// Stop is nonblocking and permanently seals this session.
func(s *RuntimeSession) Stop(){
 s.mu.Lock();defer s.mu.Unlock()
 s.closed=true;s.cancel()
}
// Wait observes cooperative cleanup, not process termination.
func(s *RuntimeSession) Wait(ctx context.Context)error{
 s.mu.Lock()
 if !s.closed{s.mu.Unlock();return ErrRuntimePolicy}
 done:=s.done
 s.mu.Unlock()
 if done==nil{return nil}
 select{case <-done:return nil;case <-ctx.Done():return ctx.Err()}
}
