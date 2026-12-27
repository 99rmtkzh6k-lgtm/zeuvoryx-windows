package main

import (
 "crypto/rand"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "syscall"
 "time"
 "unsafe"
)

const (
 pa2ReadAttributes = 0x80
 pa2Delete = 0x10000
 pa2OpenReparse = 0x00200000
 pa2Directory = 0x02000000
 pa2ReparseAttribute = 0x400
)

var pa2FinalPath = syscall.NewLazyDLL("kernel32.dll").NewProc("GetFinalPathNameByHandleW")
var pa2SetFileInformation = syscall.NewLazyDLL("kernel32.dll").NewProc("SetFileInformationByHandle")
var pa2KnownFolder = syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath")
var pa2Free = syscall.NewLazyDLL("ole32.dll").NewProc("CoTaskMemFree")

// Resolve the current user's known folder, not renderer input or TEMP.
func pa2TempRoot() (string,error) {
 id:=syscall.GUID{Data1:0xf1b32785,Data2:0x6fba,Data3:0x4fcf,Data4:[8]byte{0x9d,0x55,0x7b,0x8e,0x7f,0x15,0x70,0x91}}
 var ptr *uint16
 hr,_,_:=pa2KnownFolder.Call(uintptr(unsafe.Pointer(&id)),0,0,uintptr(unsafe.Pointer(&ptr)))
 if int32(hr)<0 || ptr==nil {return "",fmt.Errorf("LocalAppData indisponível: HRESULT %08x",uint32(hr))}
 defer pa2Free.Call(uintptr(unsafe.Pointer(ptr)))
 var units []uint16
 for i:=0;i<32768;i++ {c:=*(*uint16)(unsafe.Add(unsafe.Pointer(ptr),i*2));if c==0 {break};units=append(units,c)}
 if len(units)==0||len(units)==32768{return "",fmt.Errorf("LocalAppData inválido")}
 return filepath.Join(syscall.UTF16ToString(units),"Temp"),nil
}

func pa2Open(path string, access, share uint32) (syscall.Handle,syscall.ByHandleFileInformation,error) {
 var info syscall.ByHandleFileInformation
 p,e:=syscall.UTF16PtrFromString(path);if e!=nil{return 0,info,e}
 h,e:=syscall.CreateFile(p,access,share,nil,syscall.OPEN_EXISTING,pa2OpenReparse|pa2Directory,0)
 if e!=nil{return 0,info,e}
 if e=syscall.GetFileInformationByHandle(h,&info);e!=nil{syscall.CloseHandle(h);return 0,info,e}
 // Verify the resolved name as well as the attributes; fail closed for aliases.
 var buf [32768]uint16
 n,_,_:=pa2FinalPath.Call(uintptr(h),uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)),0)
 if n==0||n>=uintptr(len(buf))||!strings.EqualFold(syscall.UTF16ToString(buf[:n]),"\\\\?\\"+path){syscall.CloseHandle(h);return 0,info,fmt.Errorf("caminho resolvido divergente (%q != %q)",syscall.UTF16ToString(buf[:]),path)}
 return h,info,nil
}

func pa2CloseAll(hs []syscall.Handle) {for i:=len(hs)-1;i>=0;i--{syscall.CloseHandle(hs[i])}}

// Pin each ancestor before resolving its child. No DELETE sharing; no reparse points.
// Refuse UNC/device paths, junctions and redirected ancestors rather than following them.
func pa2Pin(root string)([]syscall.Handle,syscall.ByHandleFileInformation,error){
 var hs []syscall.Handle
 var info syscall.ByHandleFileInformation
 root=filepath.Clean(root);vol:=filepath.VolumeName(root)
 if len(vol)!=2 || vol[1]!=':' || !filepath.IsAbs(root)||len(root)<=3{return nil,info,fmt.Errorf("raiz temporária inválida")}
 path:=vol+"\\"
 parts:=strings.Split(root[3:],"\\")
 for _,part:=range append([]string{""},parts...){
  if part!=""{if strings.ContainsAny(part,":/")||strings.TrimRight(part," .")!=part{pa2CloseAll(hs);return nil,info,fmt.Errorf("componente inválido")};path=filepath.Join(path,part)}
  h,v,e:=pa2Open(path,pa2ReadAttributes,syscall.FILE_SHARE_READ)
  if e!=nil{pa2CloseAll(hs);return nil,info,e}
  hs=append(hs,h);info=v
  if v.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY==0||v.FileAttributes&pa2ReparseAttribute!=0{pa2CloseAll(hs);return nil,info,fmt.Errorf("raiz não ordinária")}
 }
 return hs,info,nil
}

func pa2SameID(a,b syscall.ByHandleFileInformation)bool{
 return a.VolumeSerialNumber==b.VolumeSerialNumber&&a.FileIndexHigh==b.FileIndexHigh&&a.FileIndexLow==b.FileIndexLow
}
func pa2Size(i syscall.ByHandleFileInformation)int64{return int64(uint64(i.FileSizeHigh)<<32|uint64(i.FileSizeLow))}
func pa2Eligible(i syscall.ByHandleFileInformation,now time.Time)bool{
 // Reject directories, reparse points, read-only, hidden, system and encrypted files.
 return i.FileAttributes&(syscall.FILE_ATTRIBUTE_DIRECTORY|pa2ReparseAttribute|1|2|4|0x4000)==0&&i.NumberOfLinks==1&&pa2Size(i)>=0&&now.Sub(time.Unix(0,i.LastWriteTime.Nanoseconds()))>=7*24*time.Hour
}
func pa2Name(name string)bool{
 return name!=""&&filepath.Base(name)==name&&!strings.ContainsAny(name,":/\\")&&strings.TrimRight(name," .")==name&&strings.EqualFold(filepath.Ext(name),".tmp")
}

type pa2Candidate struct{name string;info syscall.ByHandleFileInformation}
type pa2Plan struct{root string;rootID syscall.ByHandleFileInformation;files []pa2Candidate;bytes int64;token string;expires time.Time}
func pa2PlanTemp(root string,now time.Time)(*pa2Plan,error){
 hs,ri,e:=pa2Pin(root);if e!=nil{return nil,e};defer pa2CloseAll(hs)
 entries,e:=os.ReadDir(root);if e!=nil{return nil,e}
 var nonce [32]byte;if _,e=rand.Read(nonce[:]);e!=nil{return nil,e}
 plan:=&pa2Plan{root:root,rootID:ri,token:hex.EncodeToString(nonce[:]),expires:now.Add(60*time.Second)}
 for _,d:=range entries{
  if !pa2Name(d.Name()){continue}
  h,i,e:=pa2Open(filepath.Join(root,d.Name()),pa2ReadAttributes,0);if e!=nil{continue};syscall.CloseHandle(h)
  if pa2Eligible(i,now)&&i.VolumeSerialNumber==ri.VolumeSerialNumber{if len(plan.files)>=10000||pa2Size(i)>int64(^uint64(0)>>1)-plan.bytes{return nil,fmt.Errorf("prévia excede limite seguro")};plan.files=append(plan.files,pa2Candidate{d.Name(),i});plan.bytes+=pa2Size(i)}
 }
 return plan,nil
}
func pa2ApplyTemp(p *pa2Plan,now time.Time)(n int,b int64,skip int){
 hs,ri,e:=pa2Pin(p.root);if e!=nil{return 0,0,len(p.files)};defer pa2CloseAll(hs)
 if !pa2SameID(p.rootID,ri){return 0,0,len(p.files)}
 for _,v:=range p.files{
  if !pa2Name(v.name){skip++;continue}
  h,i,e:=pa2Open(filepath.Join(p.root,v.name),pa2ReadAttributes|pa2Delete,0)
  if e!=nil{skip++;continue}
  // Revalidate on the very handle used for deletion; never call Remove by path.
  match:=pa2SameID(i,v.info)&&i.CreationTime==v.info.CreationTime&&i.LastWriteTime==v.info.LastWriteTime&&pa2Size(i)==pa2Size(v.info)&&pa2Eligible(i,now)
  if match {flag:=byte(1);ok,_,_:=pa2SetFileInformation.Call(uintptr(h),4,uintptr(unsafe.Pointer(&flag)),1);match=ok!=0}
  closed:=syscall.CloseHandle(h)==nil
  if match&&closed{n++;b+=pa2Size(i)}else{skip++}
 }
 return
}

func pa2Consume(p **pa2Plan,token string,now time.Time)(*pa2Plan,error){
 v:=*p
 if v==nil||token==""||token!=v.token||!now.Before(v.expires){return nil,fmt.Errorf("Prévia ausente, inválida ou vencida")}
 *p=nil
 return v,nil
}

// Reject overlap with the actual quarantine location (including a nonstandard root).
func pa2Overlap(a,b string)bool{
 a=strings.ToLower(filepath.Clean(a));b=strings.ToLower(filepath.Clean(b))
 return a==b||strings.HasPrefix(a,b+"\\")||strings.HasPrefix(b,a+"\\")
}
