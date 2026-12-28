//go:build windows

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// Current user only. No automatic registration, RunOnce, service, task,
// StartupApproved, administrator escalation, or writes during logon.
const startupD1Key = "Software\\Microsoft\\Windows\\CurrentVersion\\Run"
const startupD1Value = "ZEUVORYX SHIELD"

var startupD1Advapi = syscall.NewLazyDLL("advapi32.dll")
var startupD1Set = startupD1Advapi.NewProc("RegSetValueExW")
var startupD1Delete = startupD1Advapi.NewProc("RegDeleteValueW")
var startupD1Create = startupD1Advapi.NewProc("RegCreateKeyExW")

func startupD1Command(exe string) (string, error) {
	if !filepath.IsAbs(exe) || strings.ContainsAny(exe, "\"\r\n\x00") || !strings.EqualFold(filepath.Ext(exe), ".exe") {
		return "", errors.New("caminho de executável inválido para a inicialização")
	}
	command := "\"" + filepath.Clean(exe) + "\" --windows-startup=logon"
	encoded, err := syscall.UTF16FromString(command)
	if err != nil || len(encoded) > 261 {
		return "", errors.New("comando de inicialização excede o limite do Windows")
	}
	return command, nil
}

func startupD1Open(write, create bool) (syscall.Handle, error) {
	var key syscall.Handle
	path, _ := syscall.UTF16PtrFromString(startupD1Key)
	access := uint32(syscall.KEY_QUERY_VALUE)
	if write { access |= syscall.KEY_SET_VALUE }
	err := syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, path, 0, access, &key)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) && create {
		var disposition uint32
		code, _, _ := startupD1Create.Call(uintptr(syscall.HKEY_CURRENT_USER),
			uintptr(unsafe.Pointer(path)), 0, 0, 0, uintptr(access), 0,
			uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&disposition)))
		if code != 0 { return 0, syscall.Errno(code) }
		return key, nil
	}
	return key, err
}

func startupD1Read(key syscall.Handle, name string) (string, bool, error) {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil { return "", false, err }
	var kind uint32
	var data [262]uint16
	size := uint32(len(data)*2)
	err = syscall.RegQueryValueEx(key, p, nil, &kind, (*byte)(unsafe.Pointer(&data[0])), &size)
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) { return "", false, nil }
	if err != nil { return "", false, err }
	if kind != syscall.REG_SZ || size < 2 || size%2 != 0 || size > uint32(len(data)*2) ||
		data[size/2-1] != 0 {
		return "", false, errors.New("valor de inicialização existente tem formato inesperado; preservado")
	}
	for _, v := range data[:size/2-1] {
		if v == 0 { return "", false, errors.New("valor de inicialização inválido; preservado") }
	}
	return syscall.UTF16ToString(data[:size/2]), true, nil
}

func startupD1SetOwn(key syscall.Handle, name, command string) error {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil { return err }
	b, err := syscall.UTF16FromString(command)
	if err != nil { return err }
	code, _, _ := startupD1Set.Call(uintptr(key), uintptr(unsafe.Pointer(p)), 0,
		uintptr(syscall.REG_SZ), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)*2))
	if code != 0 { return syscall.Errno(code) }
	return nil
}

func startupD1DeleteOwn(key syscall.Handle, name string) error {
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil { return err }
	code, _, _ := startupD1Delete.Call(uintptr(key), uintptr(unsafe.Pointer(p)))
	if code != 0 { return syscall.Errno(code) }
	return nil
}

// Returns registration state (not Windows' effective Startup Apps setting).
// Only an explicit enable/disable may write, and only our exact value.
func startupD1Registration(mode, name, command string) (bool, error) {
	if mode != "enable" && mode != "disable" && mode != "status" && mode != "logon" {
		return false, errors.New("modo de inicialização Windows inválido")
	}
	key, err := startupD1Open(mode == "enable" || mode == "disable", mode == "enable")
	if errors.Is(err, syscall.ERROR_FILE_NOT_FOUND) && mode != "enable" { return false, nil }
	if err != nil { return false, err }
	defer syscall.RegCloseKey(key)
	old, present, err := startupD1Read(key, name)
	if err != nil { return false, err }
	if present && old != command {
		return false, errors.New("registro de inicialização divergente; não foi alterado")
	}
	switch mode {
	case "enable":
		if present { return true, nil } // never rewrite an existing registration
		if err = startupD1SetOwn(key, name, command); err != nil { return false, err }
		return true, nil
	case "disable":
		if !present { return false, nil }
		return false, startupD1DeleteOwn(key, name)
	default:
		return present, nil
	}
}

func windowsStartupAction(mode string) (string, error) {
	exe, err := os.Executable()
	if err != nil { return "", err }
	command, err := startupD1Command(exe)
	if err != nil { return "", err }
	registered, err := startupD1Registration(mode, startupD1Value, command)
	if err != nil { return "", err }
	if mode == "logon" {
		// D1 owns registration and the silent entry boundary only.
		// The next separately gated D2 connects the tray to this boundary.
		// Until D2 the logon route exits without starting scanner, WebView or background work.
		return "", nil
	}
	return fmt.Sprintf("Inicialização Windows: registro HKCU=%t; ativação efetiva gerenciada pelo Windows.", registered), nil
}
