//go:build windows && amd64

package main

import (
 "context"
 "crypto/sha256"
 "crypto/subtle"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
 "syscall"
 "unsafe"

 "github.com/zeuvoryx/zeuvoryx/zeuscore"
)

const zeusEngineSHA256 = "da6030048199e330adbf4201945d604986543ea35ecc3736f8be2d5fafd2455d"

type zeusRuntimeLease struct {
 files []*os.File
 dirs []syscall.Handle
 dirPaths []string
}

func(l *zeusRuntimeLease) Close()error{
 var err error
 for i:=len(l.files)-1;i>=0;i--{err=errors.Join(err,l.files[i].Close())}
 for i:=len(l.dirs)-1;i>=0;i--{err=errors.Join(err,syscall.CloseHandle(l.dirs[i]))}
 l.files=nil;l.dirs=nil;l.dirPaths=nil
 return err
}

// Accept only canonical local drive paths. No UNC, device paths, ADS or
// ambiguous trailing-dot/space names. Every ancestor is checked below.
func zeusLocalPath(path string)bool{
 if !filepath.IsAbs(path)||filepath.Clean(path)!=path||len(filepath.VolumeName(path))!=2||filepath.VolumeName(path)[1]!=':'{return false}
 for _,part:=range strings.Split(path[3:],string(filepath.Separator)){
  if part!=""&&(strings.ContainsAny(part,":/")||strings.TrimRight(part," .")!=part){return false}
 }
 return true
}

func zeusOpenRuntimeHandle(path string,dir bool)(syscall.Handle,syscall.ByHandleFileInformation,error){
 var info syscall.ByHandleFileInformation
 if !zeusLocalPath(path){return 0,info,zeuscore.ErrRuntimePolicy}
 p,err:=syscall.UTF16PtrFromString(path);if err!=nil{return 0,info,err}
 access,share,flags:=uint32(0x80000000),uint32(1),uint32(0x00200000)
 if dir{access=0x00020080;share=3;flags|=0x02000000}
 h,err:=syscall.CreateFile(p,access,share,nil,3,flags,0)
 if err!=nil{return 0,info,err}
 if err=syscall.GetFileInformationByHandle(h,&info);err!=nil{syscall.CloseHandle(h);return 0,info,err}
 if info.FileAttributes&0x400!=0||(info.FileAttributes&0x10!=0)!=dir||(!dir&&info.NumberOfLinks!=1){
  syscall.CloseHandle(h);return 0,info,zeuscore.ErrRuntimePolicy
 }
 return h,info,nil
}

// Directory handles deny deletion/rename while held. Open from the volume
// root downward so a reparse point in any ancestor cannot be traversed.
func(l *zeusRuntimeLease) lockDir(path string,seen map[string]bool)error{
 if !zeusLocalPath(path){return zeuscore.ErrRuntimePolicy}
 key:=strings.ToLower(path)
 if seen[key]{return nil}
 parent:=filepath.Dir(path)
 if parent!=path{if err:=l.lockDir(parent,seen);err!=nil{return err}}
 h,_,err:=zeusOpenRuntimeHandle(path,true);if err!=nil{return err}
 l.dirs=append(l.dirs,h);l.dirPaths=append(l.dirPaths,path);seen[key]=true
 return nil
}

func(l *zeusRuntimeLease) lockFile(ctx context.Context,path,digest string,max int64,checkACL bool)error{
 if err:=ctx.Err();err!=nil{return err}
 expected,err:=hex.DecodeString(digest)
 if err!=nil||len(expected)!=sha256.Size||max<=0{return zeuscore.ErrRuntimeIntegrity}
 h,info,err:=zeusOpenRuntimeHandle(path,false);if err!=nil{return err}
 f:=os.NewFile(uintptr(h),path)
 if f==nil{syscall.CloseHandle(h);return zeuscore.ErrRuntimeIntegrity}
 l.files=append(l.files,f)
 if checkACL{if err:=zeusCheckProtectedACL(h);err!=nil{return err}}
 size:=int64(info.FileSizeHigh)<<32|int64(info.FileSizeLow)
 if size<=0||size>max{return zeuscore.ErrRuntimeIntegrity}
 hash:=sha256.New();buf:=make([]byte,128*1024);var total int64
 for{
  if err:=ctx.Err();err!=nil{return err}
  n,e:=f.Read(buf)
  total+=int64(n);if total>max{return zeuscore.ErrRuntimeIntegrity}
  if n>0{_,_=hash.Write(buf[:n])}
  if e==io.EOF{break};if e!=nil{return e}
 }
 if total!=size||subtle.ConstantTimeCompare(hash.Sum(nil),expected)!=1{return zeuscore.ErrRuntimeIntegrity}
 return ctx.Err()
}

func zeusCheckRuntimeInventory(bin string)error{
 expected:=map[string]bool{"llama-server.exe":true}
 for _,d:=range zeusRuntimeDLLs{expected[strings.ToLower(d.name)]=true}
 entries,err:=os.ReadDir(bin);if err!=nil{return err}
 if len(entries)!=len(expected){return zeuscore.ErrRuntimePolicy}
 for _,e:=range entries{
  name:=strings.ToLower(e.Name())
  if !expected[name]||e.IsDir(){return zeuscore.ErrRuntimePolicy}
  delete(expected,name)
 }
 if len(expected)!=0{return zeuscore.ErrRuntimePolicy}
 return nil
}

// A production lease requires an administrator-owned, non-writable runtime
// root and binary directory; the same policy is exercised in the LAB gate.
// Holds all verified files open read-only, denying writes/deletion until Close.
func zeusAcquireRuntimeLease(ctx context.Context,s zeuscore.RuntimeSelection,manifest zeuscore.RuntimeManifest,protectedBase string)(lease *zeusRuntimeLease,err error){
 model,ok:=manifest.Models[s.Model]
 bin:=filepath.Dir(s.EnginePath);root:=filepath.Dir(bin)
 if !ok||s.Model!="Qwen2.5-0.5B-Instruct-Q4_K_M"||
  manifest.Engine.Path!=s.EnginePath||manifest.Engine.SHA256!=zeusEngineSHA256||manifest.Engine.License!="MIT"||
  model.Path!=s.ModelPath||model.SHA256!=zeusBalancedModelSHA256||model.License!="Apache-2.0"||
  filepath.Base(bin)!="bin"||filepath.Base(s.EnginePath)!="llama-server.exe"||s.ModelPath!=filepath.Join(root,"model.gguf"){
  return nil,zeuscore.ErrRuntimePolicy
 }
 l:=&zeusRuntimeLease{}
 defer func(){if err!=nil{err=errors.Join(err,l.Close())}}()
 if err=l.lockDir(bin,map[string]bool{});err!=nil{return nil,err}
 // Last two handles are the runtime root and its binary directory.
 if len(l.dirs)<2{return nil,zeuscore.ErrRuntimePolicy}
 first:=len(l.dirs)-2
 if protectedBase!=""{
  found:=false
  for i,p:=range l.dirPaths{if strings.EqualFold(p,protectedBase){first=i;found=true;break}}
  if !found{return nil,zeuscore.ErrRuntimePolicy}
 }
 for i,h:=range l.dirs[first:]{if err=zeusCheckProtectedACL(h);err!=nil{return nil,fmt.Errorf("runtime directory %s: %w",l.dirPaths[first+i],err)}}
 if err=zeusCheckRuntimeInventory(bin);err!=nil{return nil,err}
 if err=l.lockFile(ctx,s.EnginePath,zeusEngineSHA256,256*1024*1024,true);err!=nil{return nil,err}
 for _,d:=range zeusRuntimeDLLs{
  if err=l.lockFile(ctx,filepath.Join(bin,d.name),d.sha256,256*1024*1024,true);err!=nil{return nil,fmt.Errorf("runtime dependency %s: %w",d.name,err)}
 }
 if err=l.lockFile(ctx,s.ModelPath,zeusBalancedModelSHA256,2*1024*1024*1024,true);err!=nil{return nil,err}
 if err=zeusCheckRuntimeInventory(bin);err!=nil{return nil,err}
 return l,nil
}

// GetSecurityInfo reads the owner and DACL from the already opened handle.
// Only built-in administrator, SYSTEM and TrustedInstaller may own or write
// the protected objects. Deny ACEs are conservative; unknown ACEs fail closed.
var zeusAdvapi = syscall.NewLazyDLL("advapi32.dll")
var zeusGetSecurityInfo = zeusAdvapi.NewProc("GetSecurityInfo")
var zeusGetAce = zeusAdvapi.NewProc("GetAce")
var zeusConvertSID = zeusAdvapi.NewProc("ConvertSidToStringSidW")
var zeusLocalFree = zeusJobKernel.NewProc("LocalFree")

func zeusSIDString(sid uintptr)(string,error){
 var out *uint16
 ok,_,err:=zeusConvertSID.Call(sid,uintptr(unsafe.Pointer(&out)))
 if ok==0||out==nil{return "",err}
 defer zeusLocalFree.Call(uintptr(unsafe.Pointer(out)))
 // ConvertSidToStringSidW gives a NUL-terminated SID string.
 var chars []uint16
 for i:=uintptr(0);i<256;i++{v:=*(*uint16)(unsafe.Add(unsafe.Pointer(out),i*2));if v==0{return syscall.UTF16ToString(chars),nil};chars=append(chars,v)}
 return "",zeuscore.ErrRuntimePolicy
}
func zeusTrustedWriter(sid string)bool{
 return sid=="S-1-5-18"||sid=="S-1-5-32-544"||sid=="S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464"
}
type zeusACLHeader struct{ Revision,Reserved byte; Size,Count,Reserved2 uint16 }
type zeusACEHeader struct{ Type,Flags byte; Size uint16 }
func zeusCheckProtectedACL(h syscall.Handle)error{
 var owner,dacl,sd uintptr
 status,_,_:=zeusGetSecurityInfo.Call(uintptr(h),1,5,uintptr(unsafe.Pointer(&owner)),0,uintptr(unsafe.Pointer(&dacl)),0,uintptr(unsafe.Pointer(&sd)))
 if sd!=0{defer zeusLocalFree.Call(sd)}
 if status!=0{return syscall.Errno(status)}
 if owner==0||dacl==0{return zeuscore.ErrRuntimePolicy}
 sid,err:=zeusSIDString(owner);if err!=nil||!zeusTrustedWriter(sid){return fmt.Errorf("untrusted runtime owner: %w",zeuscore.ErrRuntimePolicy)}
 acl:=(*zeusACLHeader)(unsafe.Pointer(dacl))
 if acl.Size<8||acl.Count==0{return zeuscore.ErrRuntimePolicy}
 // FILE_WRITE_DATA/APPEND/EA/ATTRIBUTES, DELETE_CHILD, DELETE, WRITE_DAC,
 // WRITE_OWNER, GENERIC_WRITE/ALL and MAXIMUM_ALLOWED.
 const writeMask uint32=0x00000156|0x000d0000|0x52000000
 for i:=uint16(0);i<acl.Count;i++{
  var p uintptr
  ok,_,err:=zeusGetAce.Call(dacl,uintptr(i),uintptr(unsafe.Pointer(&p)))
  if ok==0||p==0{return err}
  ace:=(*zeusACEHeader)(unsafe.Pointer(p))
  if ace.Size<16{return zeuscore.ErrRuntimePolicy}
  if ace.Flags&8!=0{continue} // INHERIT_ONLY, not effective on this object.
  if ace.Type==1{continue} // ACCESS_DENIED_ACE cannot grant access.
  if ace.Type!=0{return zeuscore.ErrRuntimePolicy}
  mask:=*(*uint32)(unsafe.Pointer(p+4))
  if mask&writeMask==0{continue}
  sid,err:=zeusSIDString(p+8);if err!=nil||!zeusTrustedWriter(sid){return fmt.Errorf("untrusted runtime write permission: %w",zeuscore.ErrRuntimePolicy)}
 }
 return nil
}
