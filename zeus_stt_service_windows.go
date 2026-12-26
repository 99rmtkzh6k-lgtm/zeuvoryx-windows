//go:build windows

package main

import (
 "context"
 "fmt"
 "sync"
 "time"
 "unicode/utf8"
)

type zeusSTTReply struct {
 Status string `json:"status"`
 Text string `json:"text,omitempty"`
}
type zeusSTTRunner func(context.Context,string) zeusSTTReply

type zeusSTTService struct{
 mu sync.Mutex
 root context.Context
 run zeusSTTRunner
 allowed func()bool
 last uint64
 active uint64
 result zeusSTTReply
 cancel context.CancelFunc
 done chan struct{}
 closed bool
}
func newZeusSTTService(root context.Context,run zeusSTTRunner,allowed func()bool)*zeusSTTService{
 return &zeusSTTService{root:root,run:run,allowed:allowed}
}
// The renderer can request a single consented capture, never supply paths,
// commands, PCM or a runtime identity. A binding returns before any I/O.
func(s *zeusSTTService) start(id uint64,language string,consent bool)bool{
 if id==0||!consent||(language!="pt"&&language!="en"&&language!="es")||s.run==nil||s.allowed==nil||!s.allowed(){return false}
 s.mu.Lock()
 defer s.mu.Unlock()
 if s.closed||s.root.Err()!=nil||s.done!=nil||id<=s.last{return false}
 s.last=id;s.active=id;s.result=zeusSTTReply{Status:"pending"}
 ctx,cancel:=context.WithTimeout(s.root,45*time.Second)
 done:=make(chan struct{});s.cancel=cancel;s.done=done
 go func(){
  defer cancel()
  reply:=zeusSTTReply{Status:"unavailable"}
  if ctx.Err()==nil&&s.allowed(){reply=s.run(ctx,language)}
  if reply.Status=="ready"{
   if reply.Text==""||!utf8.ValidString(reply.Text)||len(reply.Text)>8192{reply=zeusSTTReply{Status:"unavailable"}}
  }else if reply.Status!="silence"&&reply.Status!="unavailable"{reply=zeusSTTReply{Status:"unavailable"}}
  if reply.Status!="ready"{reply.Text=""}
  s.mu.Lock()
  if ctx.Err()!=nil||s.result.Status=="cancelled"||s.closed{reply=zeusSTTReply{Status:"cancelled"}}
  s.result=reply;s.cancel=nil;s.done=nil;close(done)
  s.mu.Unlock()
 }()
 return true
}
func(s *zeusSTTService) poll(id uint64)zeusSTTReply{
 s.mu.Lock();defer s.mu.Unlock()
 if id==0||id!=s.active{return zeusSTTReply{Status:"unavailable"}}
 r:=s.result
 // A completed transcript is one-shot, not retained as history.
 if r.Status=="ready"{s.result=zeusSTTReply{Status:"unavailable"}}
 return r
}
func(s *zeusSTTService) cancelID(id uint64)bool{
 s.mu.Lock();defer s.mu.Unlock()
 if id==0||id!=s.active{return false}
 s.result=zeusSTTReply{Status:"cancelled"}
 if s.cancel!=nil{s.cancel()}
 return true
}
func(s *zeusSTTService) cancelActive(){
 s.mu.Lock();defer s.mu.Unlock()
 if s.active!=0{s.result=zeusSTTReply{Status:"cancelled"}}
 if s.cancel!=nil{s.cancel()}
}
func(s *zeusSTTService) close(){
 s.mu.Lock()
 s.closed=true;s.result=zeusSTTReply{Status:"cancelled"}
 if s.cancel!=nil{s.cancel()}
 done:=s.done;s.mu.Unlock()
 if done!=nil{<-done}
}
func registerZeusSTTBindings(bind func(string,any)bool,s *zeusSTTService)error{
 if bind==nil||s==nil||!bind("zvxAssistantSTTStart",s.start)||!bind("zvxAssistantSTTPoll",s.poll)||!bind("zvxAssistantSTTCancel",s.cancelID){return fmt.Errorf("STT bridge unavailable")}
 return nil
}
