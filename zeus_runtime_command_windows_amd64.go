//go:build windows && amd64

package main

import (
 "encoding/hex"
 "path/filepath"
 "strconv"
 "strings"
 "syscall"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

// Only fixed arguments are accepted. No question or user command enters argv.
func zeusRuntimeCommand(selection zeuscore.RuntimeSelection,endpoint zeuscore.RuntimeEndpoint,threads int)(string,error){
 token,err:=hex.DecodeString(endpoint.Token)
 if err!=nil||len(token)!=32||endpoint.Port==0||threads<1||threads>4{return "",zeuscore.ErrRuntimePolicy}
 if !filepath.IsAbs(selection.EnginePath)||!filepath.IsAbs(selection.ModelPath)||!strings.EqualFold(filepath.Base(selection.EnginePath),"llama-server.exe"){return "",zeuscore.ErrRuntimePolicy}
 switch selection.Model{
 case "Qwen2.5-0.5B-Instruct-Q4_K_M","Qwen2.5-1.5B-Instruct-Q4_K_M":
 default:return "",zeuscore.ErrRuntimePolicy
 }
 args:=[]string{selection.EnginePath,"--model",selection.ModelPath,"--alias",selection.Model,"--host","127.0.0.1","--port",strconv.Itoa(int(endpoint.Port)),"--api-key",endpoint.Token,"--threads",strconv.Itoa(threads),"--ctx-size","2048","--parallel","1","--n-gpu-layers","0"}
 for i:=range args{if strings.ContainsRune(args[i],0){return "",zeuscore.ErrRuntimePolicy};args[i]=syscall.EscapeArg(args[i])}
 return strings.Join(args," "),nil
}
