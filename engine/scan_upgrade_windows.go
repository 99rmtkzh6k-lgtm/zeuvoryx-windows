//go:build windows

package engine

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"unsafe"
)

var systemKernel = syscall.NewLazyDLL("kernel32.dll")
var trustOnce sync.Once
var trustProc *syscall.LazyProc

func wintrustProc() *syscall.LazyProc {
	trustOnce.Do(func() {
		var buf [32768]uint16
		getDir := systemKernel.NewProc("GetSystemDirectoryW")
		if getDir.Find() != nil {
			return
		}
		n, _, _ := getDir.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n == 0 || n >= uintptr(len(buf)) {
			return
		}
		dir := syscall.UTF16ToString(buf[:n])
		if !filepath.IsAbs(dir) {
			return
		}
		proc := syscall.NewLazyDLL(filepath.Join(dir, "wintrust.dll")).NewProc("WinVerifyTrust")
		if proc.Find() == nil {
			trustProc = proc
		}
	})
	return trustProc
}

func protectedRoots() ([]string, error) {
	var buf [32768]uint16
	proc := systemKernel.NewProc("GetSystemWindowsDirectoryW")
	if e := proc.Find(); e != nil {
		return nil, e
	}
	n, _, _ := proc.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || n >= uintptr(len(buf)) {
		return nil, errors.New("não foi possível localizar diretório protegido do Windows")
	}
	win := syscall.UTF16ToString(buf[:n])
	if !filepath.IsAbs(win) {
		return nil, errors.New("diretório do Windows inválido")
	}
	roots := []string{win, filepath.Join(filepath.VolumeName(win)+"\\", "Program Files"), filepath.Join(filepath.VolumeName(win)+"\\", "Program Files (x86)"), filepath.Join(filepath.VolumeName(win)+"\\", "ProgramData", "Microsoft", "Windows Defender")}
	for _, k := range []string{"ProgramFiles", "ProgramFiles(x86)", "ProgramW6432"} {
		if p := os.Getenv(k); filepath.IsAbs(p) {
			roots = append(roots, p)
		}
	}
	if p := os.Getenv("ProgramData"); filepath.IsAbs(p) {
		roots = append(roots, filepath.Join(p, "Microsoft", "Windows Defender"), filepath.Join(p, "Microsoft", "Windows Defender Advanced Threat Protection"))
	}
	return roots, nil
}

type trustGUID struct {
	A    uint32
	B, C uint16
	D    [8]byte
}
type trustFile struct {
	Size    uint32
	Path    *uint16
	Handle  syscall.Handle
	Subject *trustGUID
}
type trustData struct {
	Size                   uint32
	Policy, SIP            uintptr
	UI, Revocation, Choice uint32
	File                   *trustFile
	StateAction            uint32
	State                  syscall.Handle
	URL                    *uint16
	Flags, UIContext       uint32
	SignatureSettings      uintptr
}

// File-choice Authenticode verification, offline/cache only. Catalog-only and other
// unverifiable cases remain unknown; a valid signature never suppresses an IOC.
func signatureStatus(path string) string {
	proc := wintrustProc()
	if proc == nil {
		return "unverified"
	}
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return "unverified"
	}
	guid := trustGUID{0x00aac56b, 0xcd44, 0x11d0, [8]byte{0x8c, 0xc2, 0x00, 0xc0, 0x4f, 0xc2, 0x95, 0xee}}
	f := trustFile{Path: p}
	f.Size = uint32(unsafe.Sizeof(f))
	// WTD_UI_NONE, WTD_REVOKE_NONE, WTD_CHOICE_FILE, WTD_STATEACTION_VERIFY,
	// WTD_CACHE_ONLY_URL_RETRIEVAL | WTD_REVOCATION_CHECK_NONE.
	d := trustData{UI: 2, Choice: 1, File: &f, StateAction: 1, Flags: 0x1000 | 0x10}
	d.Size = uint32(unsafe.Sizeof(d))
	result, _, _ := proc.Call(^uintptr(0), uintptr(unsafe.Pointer(&guid)), uintptr(unsafe.Pointer(&d)))
	d.StateAction = 2
	_, _, _ = proc.Call(^uintptr(0), uintptr(unsafe.Pointer(&guid)), uintptr(unsafe.Pointer(&d)))
	runtime.KeepAlive(p)
	runtime.KeepAlive(f)
	runtime.KeepAlive(d)
	runtime.KeepAlive(guid)
	if uint32(result) == 0 {
		return "authenticode_valid_offline"
	}
	return "unverified"
}

func maybeSignature(path string, data []byte, hit *Finding) {
	if hit == nil || strings.Contains(path, " :: ") {
		return
	}
	ext := strings.ToLower(filepath.Ext(path))
	if len(data) >= 2 && data[0] == 'M' && data[1] == 'Z' || ext == ".ps1" || ext == ".psm1" || ext == ".psd1" {
		hit.Trust = signatureStatus(path)
	}
}
