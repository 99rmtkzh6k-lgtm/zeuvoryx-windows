//go:build windows && amd64

package main

import (
 "context"
 "crypto/sha256"
 "fmt"
 "os"
 "os/exec"
 "path/filepath"
 "strings"
 "syscall"
 "testing"
)

func TestZeusRuntimeFileLeaseWindows(t *testing.T){
 dir:=t.TempDir()
 path:=filepath.Join(dir,"fixture.bin")
 data:=[]byte("runtime lease fixture")
 if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}
 digest:=fmt.Sprintf("%x",sha256.Sum256(data))
 l:=&zeusRuntimeLease{}
 defer l.Close()
 if err:=l.lockFile(context.Background(),path,digest,1024,false);err!=nil{t.Fatal(err)}
 if f,err:=os.OpenFile(path,os.O_WRONLY,0);err==nil{f.Close();t.Fatal("write access granted during lease")}
 if err:=os.Rename(path,path+".renamed");err==nil{t.Fatal("rename granted during lease")}
 if err:=os.Remove(path);err==nil{t.Fatal("deletion granted during lease")}
 t.Log("lease_write_rename_delete=DENIED")
 if err:=l.Close();err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(path,[]byte("changed"),0600);err!=nil{t.Fatalf("lease did not release: %v",err)}
 if err:=l.lockFile(context.Background(),path,digest,1024,false);err==nil{t.Fatal("tampered file accepted")}
 if err:=l.Close();err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(path,data,0600);err!=nil{t.Fatal(err)}
 if err:=os.Link(path,path+".link");err!=nil{t.Fatal(err)}
 if err:=l.lockFile(context.Background(),path,digest,1024,false);err==nil{t.Fatal("hard link accepted")}
 t.Log("tamper_and_hardlink=DENIED")
}

func TestZeusRuntimeDirectoryAndInventoryWindows(t *testing.T){
 dir:=t.TempDir()
 target:=filepath.Join(dir,"target")
 if err:=os.Mkdir(target,0700);err!=nil{t.Fatal(err)}
 junction:=filepath.Join(dir,"redirect")
 system,err:=zeusSystemDirectory(zeusJobKernel.NewProc("GetSystemDirectoryW"));if err!=nil{t.Fatal(err)}
 cmd:=exec.Command(filepath.Join(system,"cmd.exe"),"/c","mklink","/J",junction,target)
 if out,err:=cmd.CombinedOutput();err!=nil{t.Fatalf("junction fixture: %v %s",err,out)}
 defer os.Remove(junction)
 l:=&zeusRuntimeLease{}
 defer l.Close()
 if err:=l.lockDir(junction,map[string]bool{});err==nil{t.Fatal("junction accepted")}
 if err:=l.Close();err!=nil{t.Fatal(err)}
 if zeusLocalPath("\\\\server\\share\\file")||zeusLocalPath(filepath.Join(dir,"file:stream")){t.Fatal("remote or ADS path accepted")}
 if err:=os.WriteFile(filepath.Join(target,"llama-server.exe"),[]byte("fixture"),0600);err!=nil{t.Fatal(err)}
 for _,d:=range zeusRuntimeDLLs{if err:=os.WriteFile(filepath.Join(target,d.name),[]byte("fixture"),0600);err!=nil{t.Fatal(err)}}
 if err:=zeusCheckRuntimeInventory(target);err!=nil{t.Fatal(err)}
 if err:=os.WriteFile(filepath.Join(target,"unexpected.dll"),[]byte("fixture"),0600);err!=nil{t.Fatal(err)}
 if err:=zeusCheckRuntimeInventory(target);err==nil{t.Fatal("unexpected DLL accepted")}
 t.Log("junction_and_unexpected_dll=DENIED")
}

func TestZeusRuntimeEnvironmentWindows(t *testing.T){
 t.Setenv("LLAMA_TEST_INHERITED","not-allowed")
 t.Setenv("GGML_TEST_INHERITED","not-allowed")
 t.Setenv("PATH","untrusted-user-path")
 block,err:=zeusRuntimeEnvironment();if err!=nil{t.Fatal(err)}
 if len(block)<2||block[len(block)-1]!=0||block[len(block)-2]!=0{t.Fatal("not double-NUL terminated")}
 var entries []string;start:=0
 for i,v:=range block{if v==0{if i==start{break};entries=append(entries,syscall.UTF16ToString(block[start:i]));start=i+1}}
 if len(entries)!=4||!strings.HasPrefix(entries[0],"PATH=")||strings.Contains(strings.Join(entries,";"),"not-allowed")||strings.Contains(strings.Join(entries,";"),"untrusted-user-path"){t.Fatal(entries)}
 t.Log("restricted_child_environment=PASS")
}

// Run before sealing the separately staged LAB candidate.
func TestZeusUnprotectedRuntimeLAB(t *testing.T){
 dir:=os.Getenv("ZEUS_REAL_RUNTIME_DIR")
 if dir==""{t.Skip("LAB staging not configured")}
 h,_,err:=zeusOpenRuntimeHandle(dir,true);if err!=nil{t.Fatal(err)}
 defer syscall.CloseHandle(h)
 if err:=zeusCheckProtectedACL(h);err==nil{t.Fatal("user-writable LAB root accepted as protected")}
 t.Log("user_writable_runtime_acl=DENIED")
}
