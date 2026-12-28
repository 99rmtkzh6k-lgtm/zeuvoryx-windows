package main

import (
 "crypto/rand"
 "encoding/hex"
 "fmt"
 "encoding/json"
 "errors"
 "io"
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
func pa2LocalRoot() (string,error) {
 id:=syscall.GUID{Data1:0xf1b32785,Data2:0x6fba,Data3:0x4fcf,Data4:[8]byte{0x9d,0x55,0x7b,0x8e,0x7f,0x15,0x70,0x91}}
 var ptr *uint16
 hr,_,_:=pa2KnownFolder.Call(uintptr(unsafe.Pointer(&id)),0,0,uintptr(unsafe.Pointer(&ptr)))
 if int32(hr)<0 || ptr==nil {return "",fmt.Errorf("LocalAppData indisponível: HRESULT %08x",uint32(hr))}
 defer pa2Free.Call(uintptr(unsafe.Pointer(ptr)))
 var units []uint16
 for i:=0;i<32768;i++ {c:=*(*uint16)(unsafe.Add(unsafe.Pointer(ptr),i*2));if c==0 {break};units=append(units,c)}
 if len(units)==0||len(units)==32768{return "",fmt.Errorf("LocalAppData inválido")}
 return syscall.UTF16ToString(units),nil
}

func pa2TempRoot() (string,error) {
 root,e:=pa2LocalRoot();if e!=nil{return "",e}
 return filepath.Join(root,"Temp"),nil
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
// PA2-LOG-01: fixed local schema; no raw errors, file contents, tokens or RPC data.
type pa2Refusal struct {
 Path string `json:"path"`
 Reason string `json:"reason"`
 Time string `json:"time"`
 Phase string `json:"phase"`
}
type pa2Recorder func(path,reason,phase string,now time.Time) error
func pa2Record(rec pa2Recorder,path,reason,phase string,now time.Time)error{
 if rec==nil{return nil};if e:=rec(path,reason,phase,now);e!=nil{return fmt.Errorf("Auditoria local indisponível; limpeza interrompida")};return nil
}
func pa2ErrorReason(e error)string{
 var errno syscall.Errno
 if errors.As(e,&errno){return fmt.Sprintf("win32_%d",uint32(errno))}
 return "path_or_handle_validation_failed"
}
func pa2Ineligible(i syscall.ByHandleFileInformation,now time.Time)string{
 if i.FileAttributes&pa2ReparseAttribute!=0{return "reparse_point"}
 if i.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY!=0{return "directory"}
 if i.NumberOfLinks!=1{return "hardlink_or_link_count"}
 if i.FileAttributes&(1|2|4|0x4000)!=0{return "protected_attributes"}
 if pa2Size(i)<0{return "invalid_size"}
 if now.Sub(time.Unix(0,i.LastWriteTime.Nanoseconds()))<7*24*time.Hour{return "not_old_enough"}
 return "ineligible"
}

func pa2PlanTemp(root string,now time.Time)(*pa2Plan,error){
 return pa2PlanTempLogged(root,now,nil)
}
func pa2PlanTempLogged(root string,now time.Time,rec pa2Recorder)(*pa2Plan,error){
 hs,ri,e:=pa2Pin(root);if e!=nil{if x:=pa2Record(rec,root,pa2ErrorReason(e),"preview",now);x!=nil{return nil,x};return nil,e};defer pa2CloseAll(hs)
 entries,e:=os.ReadDir(root);if e!=nil{if x:=pa2Record(rec,root,pa2ErrorReason(e),"preview",now);x!=nil{return nil,x};return nil,e}
 var nonce [32]byte;if _,e=rand.Read(nonce[:]);e!=nil{return nil,e}
 plan:=&pa2Plan{root:root,rootID:ri,token:hex.EncodeToString(nonce[:]),expires:now.Add(60*time.Second)}
 for _,d:=range entries{
  if !strings.EqualFold(filepath.Ext(d.Name()),".tmp"){continue}
  path:=filepath.Join(root,d.Name())
  if !pa2Name(d.Name()){if e:=pa2Record(rec,path,"invalid_name","preview",now);e!=nil{return nil,e};continue}
  h,i,e:=pa2Open(path,pa2ReadAttributes,0);if e!=nil{if x:=pa2Record(rec,path,pa2ErrorReason(e),"preview",now);x!=nil{return nil,x};continue}
  if e=syscall.CloseHandle(h);e!=nil{if x:=pa2Record(rec,path,"handle_close_failed","preview",now);x!=nil{return nil,x};continue}
  if !pa2Eligible(i,now){if e:=pa2Record(rec,path,pa2Ineligible(i,now),"preview",now);e!=nil{return nil,e};continue}
  if i.VolumeSerialNumber!=ri.VolumeSerialNumber{if e:=pa2Record(rec,path,"volume_mismatch","preview",now);e!=nil{return nil,e};continue}
  if len(plan.files)>=10000||pa2Size(i)>int64(^uint64(0)>>1)-plan.bytes{return nil,fmt.Errorf("prévia excede limite seguro")}
  plan.files=append(plan.files,pa2Candidate{d.Name(),i});plan.bytes+=pa2Size(i)
 }
 return plan,nil
}
func pa2ApplyTemp(p *pa2Plan,now time.Time)(n int,b int64,skip int){
 n,b,skip,_=pa2ApplyTempLogged(p,now,nil);return
}
func pa2ApplyTempLogged(p *pa2Plan,now time.Time,rec pa2Recorder)(n int,b int64,skip int,err error){
 refuse:=func(v pa2Candidate,reason string)error{skip++;return pa2Record(rec,filepath.Join(p.root,v.name),reason,"apply",now)}
 hs,ri,e:=pa2Pin(p.root)
 if e!=nil||!pa2SameID(p.rootID,ri){
  if e==nil{pa2CloseAll(hs)}
  reason:="root_identity_changed";if e!=nil{reason=pa2ErrorReason(e)}
  for _,v:=range p.files{if e:=refuse(v,reason);e!=nil{return n,b,skip,e}}
  return
 }
 defer pa2CloseAll(hs)
 for _,v:=range p.files{
  if !pa2Name(v.name){if e:=refuse(v,"invalid_name");e!=nil{return n,b,skip,e};continue}
  h,i,e:=pa2Open(filepath.Join(p.root,v.name),pa2ReadAttributes|pa2Delete,0)
  if e!=nil{if e:=refuse(v,pa2ErrorReason(e));e!=nil{return n,b,skip,e};continue}
  reason:=""
  if !pa2Eligible(i,now){reason=pa2Ineligible(i,now)}else if !pa2SameID(i,v.info)||i.CreationTime!=v.info.CreationTime||i.LastWriteTime!=v.info.LastWriteTime||pa2Size(i)!=pa2Size(v.info){reason="identity_or_metadata_changed"}
  if reason==""{flag:=byte(1);ok,_,e:=pa2SetFileInformation.Call(uintptr(h),4,uintptr(unsafe.Pointer(&flag)),1);if ok==0{reason=pa2ErrorReason(e)}}
  if syscall.CloseHandle(h)!=nil{reason="handle_close_failed"}
  if reason==""{n++;b+=pa2Size(i)}else{if e:=refuse(v,reason);e!=nil{return n,b,skip,e}}
 }
 return
}

// Two bounded rotating JSONL slots, exclusively open by handle; no path rename/delete.
// Pin ancestors; refuse reparse points, aliases, hardlinks and abnormal file types.
const pa2LogLimit int64 = 1<<20
type pa2Audit struct { dirs []syscall.Handle; files [2]*os.File; active int; limit int64 }
func pa2AuditFile(path string)(*os.File,error){
 ptr,e:=syscall.UTF16PtrFromString(path);if e!=nil{return nil,e}
 h,e:=syscall.CreateFile(ptr,syscall.GENERIC_READ|syscall.GENERIC_WRITE,0,nil,syscall.OPEN_ALWAYS,pa2OpenReparse,0)
 if e!=nil{return nil,e}
 var i syscall.ByHandleFileInformation
 var buf [32768]uint16
 n,_,_:=pa2FinalPath.Call(uintptr(h),uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)),0)
 e=syscall.GetFileInformationByHandle(h,&i)
 if e!=nil||n==0||n>=uintptr(len(buf))||!strings.EqualFold(syscall.UTF16ToString(buf[:n]),"\\\\?\\"+path)||i.NumberOfLinks!=1||i.FileAttributes&(pa2ReparseAttribute|syscall.FILE_ATTRIBUTE_DIRECTORY|1|2|4|0x4000)!=0{
  syscall.CloseHandle(h);return nil,fmt.Errorf("arquivo de auditoria não ordinário")
 }
 return os.NewFile(uintptr(h),path),nil
}
func pa2OpenAudit(dir string,limit int64)(*pa2Audit,error){
 a:=&pa2Audit{limit:limit}
 if limit<=0{return nil,fmt.Errorf("limite de auditoria inválido")}
 hs,_,e:=pa2Pin(dir);if e!=nil{return nil,e};a.dirs=hs
 var info [2]os.FileInfo
 for j:=range a.files{
  a.files[j],e=pa2AuditFile(filepath.Join(dir,fmt.Sprintf("cleanup-refusals-%d.jsonl",j)))
  if e!=nil{a.Close();return nil,e}
  info[j],e=a.files[j].Stat();if e!=nil||info[j].Size()>limit{a.Close();return nil,fmt.Errorf("auditoria inválida ou acima do limite")}
 }
 if info[1].Size()>0&&(info[0].Size()==0||info[1].ModTime().After(info[0].ModTime())){a.active=1}
 return a,nil
}
func pa2OpenLocalAudit()(*pa2Audit,error){
 root,e:=pa2LocalRoot();if e!=nil{return nil,e}
 // Pin parent before creating each single child; never recursively follow an alias.
 for _,part:=range []string{"ZEUVORYX","CleanupAudit"}{
  hs,_,e:=pa2Pin(root);if e!=nil{return nil,e}
  next:=filepath.Join(root,part);e=os.Mkdir(next,0700);pa2CloseAll(hs)
  if e!=nil&&!os.IsExist(e){return nil,e}
  root=next
 }
 return pa2OpenAudit(root,pa2LogLimit)
}
func(a *pa2Audit)Close(){
 for _,f:=range a.files{if f!=nil{f.Close()}}
 pa2CloseAll(a.dirs)
}
func(a *pa2Audit)Record(path,reason,phase string,now time.Time)error{
 if !filepath.IsAbs(path){return fmt.Errorf("caminho de auditoria inválido")}
 data,e:=json.Marshal(pa2Refusal{Path:path,Reason:reason,Time:now.UTC().Format(time.RFC3339Nano),Phase:phase});if e!=nil{return e}
 data=append(data,'\n')
 if int64(len(data))>a.limit{return fmt.Errorf("registro de auditoria excede limite")}
 f:=a.files[a.active];size,e:=f.Seek(0,io.SeekEnd);if e!=nil{return e}
 if size+int64(len(data))>a.limit{
  a.active=1-a.active;f=a.files[a.active]
  if e=f.Truncate(0);e!=nil{return e};if _,e=f.Seek(0,io.SeekStart);e!=nil{return e}
 }
 n,e:=f.Write(data);if e!=nil{return e};if n!=len(data){return io.ErrShortWrite};return f.Sync()
}

func pa2Consume(p **pa2Plan,token string,now time.Time)(*pa2Plan,error){
 v:=*p
 if v==nil||token==""||token!=v.token||!now.Before(v.expires){return nil,fmt.Errorf("Prévia ausente, inválida ou vencida")}
 *p=nil
 return v,nil
}

// Reject overlap with the actual quarantine location (including a nonstandard root).
func pa2Overlap(a,b string)bool{
 // Fail closed: drive-relative paths (including C:) cannot establish disjointness.
 if !filepath.IsAbs(a) || !filepath.IsAbs(b) { return true }
 a=strings.ToLower(filepath.Clean(a));b=strings.ToLower(filepath.Clean(b))
 prefix:=func(s string)string{if strings.HasSuffix(s,"\\"){return s};return s+"\\"}
 return a==b||strings.HasPrefix(a,prefix(b))||strings.HasPrefix(b,prefix(a))
}
