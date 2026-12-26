//go:build windows && amd64

package main

import (
 "context"
 "path/filepath"
 "strings"

 "github.com/zeuvoryx/zeuvoryx/lab/as01b_stt"
)
// Injected exclusively by the trusted LAB build, empty by default.
var zeusSTTWorkerSHA string

func newZeusDesktopSTTService(ctx context.Context,allowed func()bool)*zeusSTTService{
 return newZeusSTTService(ctx,func(run context.Context,language string)zeusSTTReply{
  unavailable:=zeusSTTReply{Status:"unavailable"}
  if len(zeusSTTWorkerSHA)!=64{return unavailable}
  base,e:=zeusProgramFiles();if e!=nil{return unavailable}
  product:=filepath.Join(base,"ZEUVORYX")
  root:=filepath.Join(product,"ZeusSTT")
  lease,e:=zeusAcquireSTTLeaseLAB(run,root,zeusSTTWorkerSHA);if e!=nil{return unavailable}
  defer lease.Close()
  // The parent product directory must also be administrator protected.
  checked:=false
  for i,d:=range lease.dirPaths{if strings.EqualFold(d,product){if zeusCheckProtectedACL(lease.dirs[i])!=nil{return unavailable};checked=true;break}}
  if !checked||run.Err()!=nil||!allowed(){return unavailable}
  reply,e:=stt.RunWorker(run,filepath.Join(root,"ZeusSTT.exe"),root,language,true,nil)
  if e!=nil{return unavailable}
  return zeusSTTReply{Status:reply.Status,Text:reply.Text}
 },allowed)
}
