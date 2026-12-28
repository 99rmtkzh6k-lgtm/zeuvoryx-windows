//go:build windows

package main

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

// Stable LAB identity, not a process basename and not a Global mutex.
// Separate roles preserve the approved tray companion + manual UI design.
// These session-local coordination objects are not a security boundary.
const startupD3Identity = "Local\\ZEUVORYX.Shield.LAB327.7D175A80-925E-4B0D-AFE3-F385C4EBBDB4."

func startupD3Name(role string) (string,error) {
	switch role {
	case "manual","tray":
		return startupD3Identity+role,nil
	default:
		return "",errors.New("papel de instância ZEUVORYX desconhecido")
	}
}

var startupD3CreateMutex = syscall.NewLazyDLL("kernel32.dll").NewProc("CreateMutexW")

// The handle keeps the named object alive for the role's whole lifetime.
// Do not own or wait on the mutex: CreateMutexW + ERROR_ALREADY_EXISTS
// elects the single holder atomically. NULL attributes prohibit inheritance.
func startupD3Acquire(role string) (release func(), acquired bool, err error) {
	name,err:=startupD3Name(role)
	if err!=nil{return nil,false,err}
	p,err:=syscall.UTF16PtrFromString(name)
	if err!=nil{return nil,false,err}
	h,_,last:=startupD3CreateMutex.Call(0,0,uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
	if h==0{return nil,false,fmt.Errorf("coordenação de instância ZEUVORYX (%s): %w",role,last)}
	if last==syscall.ERROR_ALREADY_EXISTS{
		_ = syscall.CloseHandle(syscall.Handle(h))
		return nil,false,nil
	}
	var once sync.Once
	return func(){once.Do(func(){_ = syscall.CloseHandle(syscall.Handle(h))})},true,nil
}
