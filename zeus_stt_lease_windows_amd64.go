//go:build windows && amd64

package main

import (
 "context"
 _ "embed"
 "encoding/json"
 "errors"
 "fmt"
 "os"
 "path/filepath"
 "sort"
 "strings"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

//go:embed lab/as01b_vosk_files.json
var zeusSTTPinnedInventory []byte
var zeusSTTPinnedCount = 48

type zeusSTTPinnedFile struct {
 Path string `json:"path"`
 Bytes int64 `json:"bytes"`
 SHA256 string `json:"sha256"`
}

// LAB boundary only. A future product launcher must fix the installation
// root and embed a trusted build-time worker digest; neither may come from UI.
func zeusAcquireSTTLeaseLAB(ctx context.Context, root, workerDigest string) (lease *zeusRuntimeLease, err error) {
 if !zeusLocalPath(root) || len(workerDigest)!=64 {return nil,zeuscore.ErrRuntimePolicy}
 var manifest struct{ Files []zeusSTTPinnedFile `json:"files"` }
 if json.Unmarshal(zeusSTTPinnedInventory,&manifest)!=nil || len(manifest.Files)!=zeusSTTPinnedCount {return nil,zeuscore.ErrRuntimeIntegrity}
 // A worker is compiled in the same trusted CI job; its exact digest is supplied out of band.
 manifest.Files=append(manifest.Files,zeusSTTPinnedFile{Path:"ZeusSTT.exe",Bytes:64*1024*1024,SHA256:workerDigest})
 files:=map[string]bool{}
 dirs:=map[string]bool{root:true}
 for _,f:=range manifest.Files {
  rel:=filepath.FromSlash(f.Path)
  full:=filepath.Join(root,rel)
  if f.Bytes<=0 || filepath.IsAbs(rel) || filepath.Clean(rel)!=rel || !strings.HasPrefix(full,root+string(filepath.Separator)) || files[full] {return nil,zeuscore.ErrRuntimeIntegrity}
  files[full]=true
  for d:=filepath.Dir(full);d!=root;d=filepath.Dir(d){dirs[d]=true}
 }
 l:=&zeusRuntimeLease{}
 defer func(){if err!=nil {err=errors.Join(err,l.Close())}}()
 ordered:=make([]string,0,len(dirs))
 for d:=range dirs {ordered=append(ordered,d)}
 sort.Strings(ordered)
 seen:=map[string]bool{}
 for _,d:=range ordered {
  if err=ctx.Err();err!=nil{return nil,err}
  if err=l.lockDir(d,seen);err!=nil{return nil,err}
 }
 for i,d:=range l.dirPaths {
  // All runtime directories themselves must have protected ACLs.
  if strings.EqualFold(d,root)||strings.HasPrefix(strings.ToLower(d),strings.ToLower(root)+string(filepath.Separator)){
   if err=zeusCheckProtectedACL(l.dirs[i]);err!=nil{return nil,fmt.Errorf("STT directory %s: %w",d,err)}
  }
 }
 check:=func()error{
  n:=0
  for _,d:=range ordered {
   entries,e:=os.ReadDir(d);if e!=nil{return e}
   for _,entry:=range entries{
    full:=filepath.Join(d,entry.Name())
    if dirs[full]&&entry.IsDir(){continue}
    if !files[full]||entry.IsDir(){return zeuscore.ErrRuntimePolicy}
    n++
   }
  }
  if n!=len(files){return zeuscore.ErrRuntimeIntegrity}
  return nil
 }
 if err=check();err!=nil{return nil,err}
 for _,f:=range manifest.Files{
  full:=filepath.Join(root,filepath.FromSlash(f.Path))
  if err=l.lockFile(ctx,full,f.SHA256,f.Bytes,true);err!=nil{return nil,fmt.Errorf("STT file %s: %w",f.Path,err)}
  if f.Path!="ZeusSTT.exe" {
   info,e:=l.files[len(l.files)-1].Stat()
   if e!=nil{return nil,e}
   if info.Size()!=f.Bytes{return nil,zeuscore.ErrRuntimeIntegrity}
  }
 }
 if err=check();err!=nil{return nil,err}
 if err=ctx.Err();err!=nil{return nil,err}
 return l,nil
}
