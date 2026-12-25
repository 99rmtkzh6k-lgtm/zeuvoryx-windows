//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"

	"github.com/zeuvoryx/zeuvoryx/zeuscore"
)

// MEMORYSTATUSEX: DWORD fields followed by seven DWORDLONG fields.
type zeusMemoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

var zeusGlobalMemoryStatusEx = syscall.NewLazyDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")

func zeusResourceSnapshot(total, available uint64, success bool) zeuscore.Resources {
	if !success || total == 0 || available > total {
		return zeuscore.Resources{}
	}
	return zeuscore.Resources{Known: true, Total: total, Available: available}
}

// sampleZeusResourcesWindows must be called outside the WebView2 STA.
// Security admission is supplied independently by the desktop coordinator.
func sampleZeusResourcesWindows() zeuscore.Resources {
	var status zeusMemoryStatusEx
	status.Length = uint32(unsafe.Sizeof(status))
	if status.Length != 64 || zeusGlobalMemoryStatusEx.Find() != nil {
		return zeuscore.Resources{}
	}
	ok, _, _ := zeusGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&status)))
	runtime.KeepAlive(&status)
	return zeusResourceSnapshot(status.TotalPhys, status.AvailPhys, ok != 0)
}
