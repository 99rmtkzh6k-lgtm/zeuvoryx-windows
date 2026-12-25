package main
import("os";"path/filepath";"time";"fmt";"encoding/hex";"encoding/json";"strings")
type tempCandidate struct { path string; info os.FileInfo }
// Only old, ordinary top-level files in the user temp directory; no directories or browser profiles.
func planTemp(root string, now time.Time)([]tempCandidate,error){
 root,e:=filepath.Abs(root);if e!=nil{return nil,e};st,e:=os.Lstat(root);if e!=nil{return nil,e};if !st.IsDir()||st.Mode()&os.ModeSymlink!=0{return nil,fmt.Errorf("diretório temporário inválido")}
 entries,e:=os.ReadDir(root);if e!=nil{return nil,e}; var p []tempCandidate
 for _,d:=range entries { if !d.Type().IsRegular(){continue};if !strings.EqualFold(filepath.Ext(d.Name()),".tmp"){continue};path:=filepath.Join(root,d.Name());v,e:=os.Lstat(path);if e==nil&&v.Mode().IsRegular()&&now.Sub(v.ModTime())>=7*24*time.Hour{p=append(p,tempCandidate{path,v})} };return p,nil
}
func cleanTemp(p []tempCandidate)(n int,b int64,skip int){for _,v:=range p{st,e:=os.Lstat(v.path);if e!=nil||!st.Mode().IsRegular()||!os.SameFile(st,v.info)||st.Size()!=v.info.Size()||!st.ModTime().Equal(v.info.ModTime()){skip++;continue};if e=os.Remove(v.path);e!=nil{skip++;continue};n++;b+=st.Size()};return}
func deleteIsolated(dir,id string)error{
 if len(id)!=32{return fmt.Errorf("identificador inválido")};if _,e:=hex.DecodeString(id);e!=nil{return e}
 d,e:=os.Lstat(dir);if e!=nil{return e};if !d.IsDir()||d.Mode()&os.ModeSymlink!=0{return fmt.Errorf("quarentena inválida")}
 meta,bin:=filepath.Join(dir,id+".json"),filepath.Join(dir,id+".bin")
 for _,p:=range []string{meta,bin}{st,e:=os.Lstat(p);if e!=nil{return e};if !st.Mode().IsRegular(){return fmt.Errorf("item não regular")}}
 data,e:=os.ReadFile(meta);if e!=nil{return e};var m struct{ID string `json:"id"`};if e=json.Unmarshal(data,&m);e!=nil||m.ID!=id{return fmt.Errorf("metadados inconsistentes")};if e=os.Remove(bin);e!=nil{return e};return os.Remove(meta)
}