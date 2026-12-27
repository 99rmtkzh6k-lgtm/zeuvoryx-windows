package main

import (
 "os"
 "os/exec"
 "path/filepath"
 "syscall"
 "testing"
 "time"
 "unsafe"
)

// The runner's TEMP can contain a DOS 8.3 alias. Test the ordinary canonical
// fixture, not a path the production guard is explicitly designed to reject.
func pa2TestRoot(t *testing.T)string{
 t.Helper()
 root:=t.TempDir()
 p,e:=syscall.UTF16PtrFromString(root);if e!=nil{t.Fatal(e)}
 var buf [32768]uint16
 n,_,e:=syscall.NewLazyDLL("kernel32.dll").NewProc("GetLongPathNameW").Call(uintptr(unsafe.Pointer(p)),uintptr(unsafe.Pointer(&buf[0])),uintptr(len(buf)))
 if n==0||n>=uintptr(len(buf)){t.Fatalf("fixture long path: %v",e)}
 return syscall.UTF16ToString(buf[:n])
}
func pa2Fixture(t *testing.T,root,name string)string{
 t.Helper()
 p:=filepath.Join(root,name)
 if e:=os.WriteFile(p,[]byte("abc"),0600);e!=nil{t.Fatal(e)}
 past:=time.Now().Add(-8*24*time.Hour)
 if e:=os.Chtimes(p,past,past);e!=nil{t.Fatal(e)}
 return p
}
func TestPA2CleanupWindows(t *testing.T){
 root:=pa2TestRoot(t)
 old:=pa2Fixture(t,root,"old.tmp")
 keep:=pa2Fixture(t,root,"keep.txt")
 if e:=os.Mkdir(filepath.Join(root,"Zeus"),0700);e!=nil{t.Fatal(e)}
 nested:=pa2Fixture(t,filepath.Join(root,"Zeus"),"keep.tmp")
 if e:=os.Mkdir(filepath.Join(root,"quarantine"),0700);e!=nil{t.Fatal(e)}
 quarantined:=pa2Fixture(t,filepath.Join(root,"quarantine"),"sentinel.tmp")
 other:=pa2Fixture(t,pa2TestRoot(t),"personal.tmp")
 if e:=os.Link(other,filepath.Join(root,"hard.tmp"));e!=nil{t.Fatal(e)}
 if e:=os.Symlink(other,filepath.Join(root,"symlink.tmp"));e!=nil{t.Fatal(e)}
 fresh:=filepath.Join(root,"fresh.tmp");if e:=os.WriteFile(fresh,[]byte("x"),0600);e!=nil{t.Fatal(e)}
 plan,e:=pa2PlanTemp(root,time.Now());if e!=nil||len(plan.files)!=1{t.Fatalf("unexpected preview: %+v %v",plan,e)}
 n,b,skip:=pa2ApplyTemp(plan,time.Now());if n!=1||b!=3||skip!=0{t.Fatalf("deleted=%d bytes=%d skip=%d",n,b,skip)}
 if _,e=os.Stat(old);!os.IsNotExist(e){t.Fatal("old file remains",e)}
 for _,p:=range []string{keep,nested,quarantined,other,fresh,filepath.Join(root,"hard.tmp"),filepath.Join(root,"symlink.tmp")}{if _,e=os.Stat(p);e!=nil{t.Fatal(p,e)}}
}
func TestPA2CleanupReplacementAndOpenHandle(t *testing.T){
 root:=pa2TestRoot(t)
 replaced:=pa2Fixture(t,root,"replaced.tmp")
 held:=pa2Fixture(t,root,"held.tmp")
 plan,e:=pa2PlanTemp(root,time.Now());if e!=nil||len(plan.files)!=2{t.Fatal(plan,e)}
 if e=os.Rename(replaced,filepath.Join(root,"original.bak"));e!=nil{t.Fatal(e)}
 pa2Fixture(t,root,"replaced.tmp")
 p,_:=syscall.UTF16PtrFromString(held)
 h,e:=syscall.CreateFile(p,syscall.GENERIC_READ,syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE,nil,syscall.OPEN_EXISTING,0,0);if e!=nil{t.Fatal(e)};defer syscall.CloseHandle(h)
 n,b,skip:=pa2ApplyTemp(plan,time.Now());if n!=0||b!=0||skip!=2{t.Fatal(n,b,skip)}
 for _,p:=range []string{replaced,held,filepath.Join(root,"original.bak")}{if _,e=os.Stat(p);e!=nil{t.Fatal(e)}}
}
func TestPA2CleanupJunction(t *testing.T){
 root:=pa2TestRoot(t);other:=pa2TestRoot(t);sentinel:=pa2Fixture(t,other,"sentinel.tmp")
 if _,e:=pa2PlanTemp(root,time.Now());e!=nil{t.Fatal("ordinary control root",e)}
 junction:=filepath.Join(root,"junction")
 out,e:=exec.Command("cmd.exe","/d","/c","mklink","/J",junction,other).CombinedOutput();if e!=nil{t.Fatalf("mklink: %v %s",e,out)}
 defer os.Remove(junction)
 if p,e:=pa2PlanTemp(junction,time.Now());e==nil{t.Fatalf("junction accepted: %+v",p)}
 if _,e:=os.Stat(sentinel);e!=nil{t.Fatal(e)}
}
func TestPA2CleanupConsentToken(t *testing.T){
 root:=pa2TestRoot(t);p:=pa2Fixture(t,root,"old.tmp");now:=time.Now()
 plan,e:=pa2PlanTemp(root,now);if e!=nil{t.Fatal(e)}
 token:=plan.token
 if _,e:=pa2Consume(&plan,"",now);e==nil{t.Fatal("missing consent token accepted")}
 if _,e:=pa2Consume(&plan,token,now.Add(time.Minute));e==nil{t.Fatal("expired token accepted")}
 if _,e:=pa2Consume(&plan,token,now);e!=nil{t.Fatal(e)}
 if _,e:=pa2Consume(&plan,token,now);e==nil{t.Fatal("replay accepted")}
 if _,e:=os.Stat(p);e!=nil{t.Fatal("consuming a token must not delete",e)}
}
