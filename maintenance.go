package main
import("os";"path/filepath";"time";"fmt";"strings")
type tempCandidate struct { path string; info os.FileInfo }
// Only old, ordinary top-level files in the user temp directory; no directories or browser profiles.
func planTemp(root string, now time.Time)([]tempCandidate,error){
 root,e:=filepath.Abs(root);if e!=nil{return nil,e};st,e:=os.Lstat(root);if e!=nil{return nil,e};if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return nil,fmt.Errorf("diretório temporário inválido")}
 entries,e:=os.ReadDir(root);if e!=nil{return nil,e}; var p []tempCandidate
 for _,d:=range entries { if !d.Type().IsRegular(){continue};if !strings.EqualFold(filepath.Ext(d.Name()),".tmp"){continue};path:=filepath.Join(root,d.Name());v,e:=os.Lstat(path);if e==nil&&v.Mode().IsRegular()&&now.Sub(v.ModTime())>=7*24*time.Hour{p=append(p,tempCandidate{path,v})} };return p,nil
}
// Historical entry points intentionally fail closed. PA2 is separate and unchanged.
func cleanTemp(p []tempCandidate)(n int,b int64,skip int){return 0,0,len(p)}
func deleteIsolated(dir,id string)error{return fmt.Errorf("exclusão direta sem consentimento nativo bloqueada")}
