//go:build windows

package main

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

// Existing original executable icon, not a generated or altered asset.
//go:embed lab/as00_identity/ZEUVORYX-original-exe.ico
var startupD2OriginalIcon []byte

const (
	startupD2IconID = 1
	startupD2Callback = 0x8000 + 327
	startupD2OpenID = 1
	startupD2ExitID = 2
)

var startupD2Class = eStr("ZEUVORYX.LAB.StartupTray.327")
var startupD2Shell = syscall.NewLazyDLL("shell32.dll")
var startupD2Notify = startupD2Shell.NewProc("Shell_NotifyIconW")

// NOTIFYICONDATAW, modern Windows layout. No NIF_INFO or balloon data are set.
type startupD2NID struct {
	Size uint32
	Hwnd uintptr
	ID, Flags, Callback uint32
	Icon uintptr
	Tip [128]uint16
	State, StateMask uint32
	Info [256]uint16
	Version uint32
	InfoTitle [64]uint16
	InfoFlags uint32
	GUID [16]byte
	BalloonIcon uintptr
}

type startupD2Identifier struct {
	Size uint32
	Hwnd uintptr
	ID uint32
	GUID [16]byte
}

func startupD2NotifyCall(op uintptr, n *startupD2NID) bool {
	result, _, _ := startupD2Notify.Call(op, uintptr(unsafe.Pointer(n)))
	runtime.KeepAlive(n)
	return result != 0
}

func startupD2Icon(data []byte, size int) (uintptr, error) {
	if len(data) < 6 || binary.LittleEndian.Uint16(data[:2]) != 0 || binary.LittleEndian.Uint16(data[2:4]) != 1 || size < 1 || size > 256 {
		return 0, errors.New("ícone original inválido")
	}
	count := int(binary.LittleEndian.Uint16(data[4:6]))
	if count < 1 || count > 256 || len(data) < 6+16*count { return 0, errors.New("diretório ICO inválido") }
	best, bestScore := -1, int(^uint(0)>>1)
	for i:=0; i<count; i++ {
		e := data[6+16*i:6+16*(i+1)]
		w,h := int(e[0]),int(e[1])
		if w==0 { w=256 }; if h==0 { h=256 }
		n,off := uint64(binary.LittleEndian.Uint32(e[8:12])),uint64(binary.LittleEndian.Uint32(e[12:16]))
		if n==0 || off<uint64(6+16*count) || off+n>uint64(len(data)) { return 0, errors.New("imagem ICO fora dos limites") }
		dw,dh:=w-size,h-size
		if dw<0 {dw=-dw+64}; if dh<0 {dh=-dh+64}
		score:=(dw+dh)*64-int(binary.LittleEndian.Uint16(e[6:8]))
		if score<bestScore { best,bestScore=i,score }
	}
	if best<0 { return 0, errors.New("ícone sem imagem") }
	e:=data[6+16*best:6+16*(best+1)]
	n,off:=int(binary.LittleEndian.Uint32(e[8:12])),int(binary.LittleEndian.Uint32(e[12:16]))
	icon:=eU("CreateIconFromResourceEx",ePtr(unsafe.Pointer(&data[off])),uintptr(n),1,0x00030000,uintptr(size),uintptr(size),0)
	runtime.KeepAlive(data)
	if icon==0 { return 0,errors.New("Windows recusou o ícone original") }
	return icon,nil
}

type startupD2State struct {
	hwnd, icon uintptr
	nid startupD2NID
	added bool
	exe string
	manualActive atomic.Bool
	taskbarCreated uint32
	result error
}

func (s *startupD2State) add() bool {
	s.nid.Version=0
	if !startupD2NotifyCall(0,&s.nid) { return false } // NIM_ADD
	s.added=true
	s.nid.Version=4
	if !startupD2NotifyCall(4,&s.nid) { s.remove(); return false } // NIM_SETVERSION
	return true
}

func (s *startupD2State) remove() {
	if s.added {
		startupD2NotifyCall(2,&s.nid) // NIM_DELETE
		s.added=false
	}
}

func (s *startupD2State) command(id uintptr) {
	switch id {
	case startupD2OpenID:
		// One outstanding user-initiated launch per tray; the child also
		// acquires the manual session role in main before the native gate.
		if !s.manualActive.CompareAndSwap(false,true) { return }
		cmd:=exec.Command(s.exe) // no logon flag: unchanged manual main/native gate
		cmd.Dir=filepath.Dir(s.exe)
		if err:=cmd.Start(); err!=nil {
			s.manualActive.Store(false)
			eU("MessageBoxW",s.hwnd,ePtr(unsafe.Pointer(eStr("Não foi possível abrir o ZEUVORYX."))),ePtr(unsafe.Pointer(eStr("ZEUVORYX SHIELD"))),0x10)
			return
		}
		go func(){ _=cmd.Wait(); s.manualActive.Store(false) }()
	case startupD2ExitID:
		eU("DestroyWindow",s.hwnd)
	}
}

func (s *startupD2State) menu(wp uintptr) {
	menu:=eU("CreatePopupMenu")
	if menu==0 { return }
	defer eU("DestroyMenu",menu)
	if eU("AppendMenuW",menu,0,startupD2OpenID,ePtr(unsafe.Pointer(eStr("Abrir ZEUVORYX"))))==0 ||
		eU("AppendMenuW",menu,0,startupD2ExitID,ePtr(unsafe.Pointer(eStr("Sair"))))==0 { return }
	x,y:=int32(int16(wp&0xffff)),int32(int16((wp>>16)&0xffff))
	// Keyboard invocation may supply -1,-1; anchor to current cursor instead.
	if x==-1 && y==-1 {
		var pt entryPoint
		if eU("GetCursorPos",ePtr(unsafe.Pointer(&pt)))!=0 {x,y=pt.X,pt.Y}
	}
	eU("SetForegroundWindow",s.hwnd)
	id:=eU("TrackPopupMenuEx",menu,0x0100|0x0080|0x0002,eInt(x),eInt(y),s.hwnd,0)
	eU("PostMessageW",s.hwnd,0,0,0) // dismiss menu reliably
	if id!=0 { s.command(id) } else if s.added { startupD2NotifyCall(3,&s.nid) }
}

func (s *startupD2State) wnd(hwnd uintptr,msg uint32,wp,lp uintptr) uintptr {
	if s.taskbarCreated!=0 && msg==s.taskbarCreated {
		// Explorer recreated its taskbar; re-register our icon only. Never restart Explorer.
		s.added=false
		if !s.add() { s.result=errors.New("bandeja Windows indisponível após recriação");eU("DestroyWindow",hwnd) }
		return 0
	}
	switch msg {
	case startupD2Callback:
		// Version 4 delivers event in LOWORD(lParam) and icon ID in HIWORD.
		if (lp>>16)&0xffff!=startupD2IconID {return 0}
		switch lp&0xffff {
		case 0x0400,0x0401: // NIN_SELECT, NIN_KEYSELECT
			s.command(startupD2OpenID)
		case 0x007b: // WM_CONTEXTMENU
			s.menu(wp)
		}
		return 0
	case 0x0111: // WM_COMMAND, same native menu command handler
		s.command(wp&0xffff);return 0
	case 0x0011: // WM_QUERYENDSESSION
		return 1
	case 0x0016: // WM_ENDSESSION
		if wp!=0 { eU("DestroyWindow",hwnd) };return 0
	case 0x0010: // WM_CLOSE
		eU("DestroyWindow",hwnd);return 0
	case 0x0002: // WM_DESTROY
		s.remove()
		eU("PostQuitMessage",0)
		return 0
	}
	return eU("DefWindowProcW",hwnd,uintptr(msg),wp,lp)
}

func startupD2Tray(exe string) error {
	// The tray is a companion role, not the manual UI role. Acquire before any HWND/icon.
	release, acquired, err := startupD3Acquire("tray")
	if err != nil { return err }
	if !acquired { return nil }
	defer release()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	size:=int(eU("GetSystemMetrics",49)) // SM_CXSMICON
	if size<16 {size=16}
	icon,err:=startupD2Icon(startupD2OriginalIcon,size)
	if err!=nil {return err}
	defer eU("DestroyIcon",icon)
	s:=&startupD2State{icon:icon,exe:exe}
	s.taskbarCreated=uint32(eU("RegisterWindowMessageW",ePtr(unsafe.Pointer(eStr("TaskbarCreated")))))
	if s.taskbarCreated==0 {return errors.New("RegisterWindowMessageW falhou")}
	instance,_,_:=entryKernel.NewProc("GetModuleHandleW").Call(0)
	callback:=syscall.NewCallback(s.wnd)
	wc:=entryClass{Size:uint32(unsafe.Sizeof(entryClass{})),Proc:callback,Instance:instance,Name:startupD2Class}
	if instance==0||eU("RegisterClassExW",ePtr(unsafe.Pointer(&wc)))==0 {return errors.New("classe da bandeja indisponível")}
	defer eU("UnregisterClassW",ePtr(unsafe.Pointer(startupD2Class)),instance)
	// A hidden top-level tool window receives shell broadcasts, never ShowWindow.
	s.hwnd=eU("CreateWindowExW",0x80,ePtr(unsafe.Pointer(startupD2Class)),0,0,0,0,0,0,0,0,instance,0)
	if s.hwnd==0 {return errors.New("janela técnica da bandeja indisponível")}
	defer func(){if eU("IsWindow",s.hwnd)!=0{eU("DestroyWindow",s.hwnd)}}()
	s.nid=startupD2NID{Size:uint32(unsafe.Sizeof(startupD2NID{})),Hwnd:s.hwnd,ID:startupD2IconID,Flags:1|2|4|0x80,Callback:startupD2Callback,Icon:icon}
	text,_:=syscall.UTF16FromString("ZEUVORYX SHIELD")
	copy(s.nid.Tip[:],text)
	// A bounded grace period at logon, then fail without a visible window.
	for attempt:=0;attempt<10;attempt++ {
		if s.add() {break}
		if attempt<9 {time.Sleep(500*time.Millisecond)}
	}
	if !s.added {return errors.New("Shell_NotifyIcon não registrou a bandeja")}
	defer s.remove()
	var msg entryMsg
	for {
		r:=int32(eU("GetMessageW",ePtr(unsafe.Pointer(&msg)),0,0,0))
		if r==0 {return s.result}
		if r<0 {return fmt.Errorf("GetMessageW da bandeja falhou")}
		eU("TranslateMessage",ePtr(unsafe.Pointer(&msg)))
		eU("DispatchMessageW",ePtr(unsafe.Pointer(&msg)))
	}
}
