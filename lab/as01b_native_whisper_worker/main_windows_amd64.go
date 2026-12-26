//go:build windows && amd64

// LAB worker: stdin/stdout only; runtime folder is supplied by the trusted
// launcher after verification. Never invoke from an unverified runtime.
package main

import (
 "context"
 "encoding/base64"
 "encoding/json"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "time"

 "github.com/zeuvoryx/zeuvoryx/lab/as01b_stt"
)

type request struct {
 Language string `json:"language"`
 Mode string `json:"mode"`
 Consent bool `json:"consent"`
 PCM string `json:"pcm,omitempty"`
}
type reply struct {
 Status string `json:"status"`
 Text string `json:"text,omitempty"`
}
func run(root string, input io.Reader) reply {
 bad:=reply{Status:"rejected"}
 unavailable:=reply{Status:"unavailable"}
 if !filepath.IsAbs(root)||filepath.Clean(root)!=root{return bad}
 raw,e:=io.ReadAll(io.LimitReader(input,300001));if e!=nil||len(raw)>300000{return bad}
 var q request
 if json.Unmarshal(raw,&q)!=nil||!q.Consent||(q.Language!="en"&&q.Language!="pt"&&q.Language!="es"){return bad}
 if q.Mode!="capture"&&q.Mode!="pcm"{return bad}
 if q.Mode=="capture"&&q.PCM!=""{return bad}
 // This candidate preserves the existing Spanish path; PT/EN use the proved native design.
 var dll,models []string
 if q.Language=="es"{
  dll,e=filepath.Glob(filepath.Join(root,"engine","*","libvosk.dll"));if e!=nil||len(dll)!=1{return unavailable}
  models,e=filepath.Glob(filepath.Join(root,q.Language,"*"));if e!=nil||len(models)!=1{return unavailable}
  if f,e:=os.Stat(models[0]);e!=nil||!f.IsDir(){return unavailable}
 }else{
  for _,rel:=range []string{"whisper/bin/ZeusWhisperBridge.dll","whisper/bin/whisper.dll","whisper/bin/ggml.dll","whisper/models/ggml-small-q5_1.bin","whisper/models/ggml-silero-v5.1.2.bin"}{if f,e:=os.Stat(filepath.Join(root,filepath.FromSlash(rel)));e!=nil||!f.Mode().IsRegular(){return unavailable}}
 }
 ctx,cancel:=context.WithTimeout(context.Background(),25*time.Second);defer cancel()
 var samples []byte
 if q.Mode=="capture"{samples,e=stt.Capture(ctx,6*time.Second,true)}else{samples,e=base64.StdEncoding.Strict().DecodeString(q.PCM)}
 if e!=nil||len(samples)==0||len(samples)>stt.Rate*2*stt.MaxSeconds||len(samples)%2!=0{return unavailable}
 defer clear(samples)
 var text string
 if q.Language=="es"{text,e=stt.RecognizePCM(ctx,dll[0],models[0],samples)}else{text,e=stt.RecognizeWhisperPCM(ctx,root,q.Language,samples)}
 if e!=nil||len(text)>8192{return unavailable}
 if text==""{return reply{Status:"silence"}}
 return reply{Status:"ready",Text:text}
}
func main(){
 if len(os.Args)!=2{fmt.Println(`{"status":"rejected"}`);return}
 out:=run(os.Args[1],os.Stdin)
 if e:=json.NewEncoder(os.Stdout).Encode(out);e!=nil{os.Exit(1)}
}
