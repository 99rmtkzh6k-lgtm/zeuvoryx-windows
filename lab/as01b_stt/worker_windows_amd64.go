//go:build windows && amd64

package stt

import (
 "bytes"
 "context"
 "encoding/base64"
 "encoding/json"
 "errors"
 "io"
 "os/exec"
 "path/filepath"
 "strings"
 "syscall"
 "time"
 "unicode/utf8"
)
type WorkerReply struct {
 Status string `json:"status"`
 Text string `json:"text,omitempty"`
}
type workerRequest struct {
 Language string `json:"language"`
 Mode string `json:"mode"`
 Consent bool `json:"consent"`
 PCM string `json:"pcm,omitempty"`
}
type boundedOutput struct{ bytes.Buffer }
func (b *boundedOutput)Write(p []byte)(int,error){if b.Len()+len(p)>32768{return 0,errors.New("STT output limit")};return b.Buffer.Write(p)}

// RunWorker expects absolute, protected, integrity-verified leased paths.
// Renderer code cannot select paths or commands. The worker does not start
// any subprocess and is reaped by Run on success, error, timeout or cancel.
func RunWorker(ctx context.Context,exe,root,language string,consent bool,pcm []byte)(WorkerReply,error){
 return runWorker(ctx,exe,root,language,consent,pcm,nil)
}
func runWorker(ctx context.Context,exe,root,language string,consent bool,pcm []byte,started func(int))(WorkerReply,error){
 if !consent||(language!="pt"&&language!="en"&&language!="es")||!filepath.IsAbs(exe)||!filepath.IsAbs(root)||filepath.Clean(exe)!=exe||filepath.Clean(root)!=root||!strings.EqualFold(filepath.Base(exe),"ZeusSTT.exe"){return WorkerReply{},ErrInvalid}
 if len(pcm)>maxPCM||len(pcm)%2!=0{return WorkerReply{},ErrInvalid}
 if err:=ctx.Err();err!=nil{return WorkerReply{},err}
 q:=workerRequest{Language:language,Mode:"capture",Consent:true}
 if pcm!=nil{if len(pcm)==0{return WorkerReply{},ErrInvalid};q.Mode="pcm";q.PCM=base64.StdEncoding.EncodeToString(pcm)}
 raw,err:=json.Marshal(q);if err!=nil{return WorkerReply{},err}
 ctx,cancel:=context.WithTimeout(ctx,30*time.Second);defer cancel()
 cmd:=exec.CommandContext(ctx,exe,root)
 cmd.Dir=filepath.Dir(exe)
 cmd.SysProcAttr=&syscall.SysProcAttr{HideWindow:true,CreationFlags:0x08000000}
 cmd.Stdin=bytes.NewReader(raw);cmd.Stderr=io.Discard;cmd.WaitDelay=time.Second
 var out boundedOutput;cmd.Stdout=&out
 if err=cmd.Start();err!=nil{return WorkerReply{},ErrUnavailable}
 if started!=nil{started(cmd.Process.Pid)}
 err=cmd.Wait()
 if ctx.Err()!=nil{return WorkerReply{},ctx.Err()}
 if err!=nil{return WorkerReply{},ErrUnavailable}
 var reply WorkerReply
 if json.Unmarshal(out.Bytes(),&reply)!=nil||len(reply.Text)>8192||!utf8.ValidString(reply.Text){return WorkerReply{},ErrUnavailable}
 switch reply.Status{case "ready":if strings.TrimSpace(reply.Text)==""{return WorkerReply{},ErrUnavailable}
 case "silence","unavailable","rejected":if reply.Text!=""{return WorkerReply{},ErrUnavailable}
 default:return WorkerReply{},ErrUnavailable}
 return reply,nil
}
