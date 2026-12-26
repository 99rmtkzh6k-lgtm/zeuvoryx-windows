//go:build windows && amd64

package main

import (
 "path/filepath"
 "strings"
 "testing"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)
func TestZeusRuntimeCommandPolicy(t *testing.T){
 dir:=t.TempDir()
 s:=zeuscore.RuntimeSelection{EnginePath:filepath.Join(dir,"llama-server.exe"),ModelPath:filepath.Join(dir,"model with spaces.gguf"),Model:"Qwen2.5-0.5B-Instruct-Q4_K_M"}
 e:=zeuscore.RuntimeEndpoint{Port:12345,Token:strings.Repeat("ab",32)}
 cmd,err:=zeusRuntimeCommand(s,e,2)
 if err!=nil||!strings.Contains(cmd,"--host 127.0.0.1")||!strings.Contains(cmd,"--parallel 1")||!strings.Contains(cmd,"--n-gpu-layers 0"){t.Fatal("invalid fixed command",err)}
 if _,err:=zeusRuntimeCommand(s,e,5);err==nil{t.Fatal("thread limit bypass")}
 e.Token="invalid"
 if _,err:=zeusRuntimeCommand(s,e,2);err==nil{t.Fatal("invalid token accepted")}
}
