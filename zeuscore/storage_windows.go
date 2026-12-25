//go:build windows

package zeuscore

import (
 "context"
 "os"
 "path/filepath"
 "syscall"
 "unsafe"
)

var diskFreeSpaceEx=syscall.NewLazyDLL("kernel32.dll").NewProc("GetDiskFreeSpaceExW")

// WindowsStorageState measures the database volume and SQLite sidecars.
func WindowsStorageState(ctx context.Context,dbPath string,preferred uint64)(StorageState,error){
 if err:=ctx.Err();err!=nil{return StorageState{},err}
 absolute,err:=filepath.Abs(dbPath);if err!=nil{return StorageState{},err}
 dir,err:=syscall.UTF16PtrFromString(filepath.Dir(absolute));if err!=nil{return StorageState{},err}
 var available,total,free uint64
 ok,_,callErr:=diskFreeSpaceEx.Call(uintptr(unsafe.Pointer(dir)),uintptr(unsafe.Pointer(&available)),uintptr(unsafe.Pointer(&total)),uintptr(unsafe.Pointer(&free)))
 if ok==0{return StorageState{},callErr}
 s:=StorageState{Known:true,FreeBytes:available,PreferredBytes:preferred}
 for _,suffix:=range []string{"","-wal","-shm","-journal"}{
  info,err:=os.Stat(absolute+suffix)
  if os.IsNotExist(err){continue};if err!=nil{return StorageState{},err}
  if !info.Mode().IsRegular(){return StorageState{},ErrStoragePressure}
  s.KnowledgeBytes+=uint64(info.Size())
 }
 return s,nil
}
