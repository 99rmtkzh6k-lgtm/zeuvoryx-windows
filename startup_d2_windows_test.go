//go:build windows && labstartupd2

package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// In the disposable CI harness only, spawn this same test executable
// with actual main args. The tray's ordinary unflagged launch inherits
// this environment and enters the same manual main, with no test hooks
// in the product.
func TestMain(m *testing.M) {
	if os.Getenv("LAB_D2_REAL_MAIN")=="1" {
		flag.CommandLine=flag.NewFlagSet(os.Args[0],flag.ExitOnError)
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func d2Child(ctx context.Context,args ...string)*exec.Cmd{
	c:=exec.CommandContext(ctx,os.Args[0],args...)
	c.Env=append(os.Environ(),"LAB_D2_REAL_MAIN=1")
	return c
}

func d2Mode(t *testing.T, mode string) string {
	t.Helper()
	ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second)
	defer cancel()
	out,err:=d2Child(ctx,"--windows-startup="+mode).CombinedOutput()
	if err!=nil{t.Fatalf("mode %s: %v %s",mode,err,out)}
	return string(out)
}

func d2Window(class *uint16, pid int) uintptr {
	h:=eU("FindWindowW",ePtr(unsafe.Pointer(class)),0)
	if h==0{return 0}
	var got uint32
	eU("GetWindowThreadProcessId",h,ePtr(unsafe.Pointer(&got)))
	if pid!=0 && int(got)!=pid{return 0}
	return h
}

func d2WaitWindow(t *testing.T,class *uint16,pid int)uintptr{
	t.Helper()
	deadline:=time.Now().Add(15*time.Second)
	for time.Now().Before(deadline){if h:=d2Window(class,pid);h!=0{return h};time.Sleep(40*time.Millisecond)}
	t.Fatal("native window not observed")
	return 0
}

func d2Rect(hwnd uintptr)(entryRect,bool){
	id:=startupD2Identifier{Size:uint32(unsafe.Sizeof(startupD2Identifier{})),Hwnd:hwnd,ID:startupD2IconID}
	var r entryRect
	hr,_,_:=startupD2Shell.NewProc("Shell_NotifyIconGetRect").Call(ePtr(unsafe.Pointer(&id)),ePtr(unsafe.Pointer(&r)))
	runtime.KeepAlive(&id)
	return r,int32(hr)==0 && r.w()>0 && r.h()>0
}

func d2VisibleOwn(pid int)int{
	n:=0
	cb:=syscall.NewCallback(func(hwnd,lp uintptr)uintptr{
		var got uint32
		eU("GetWindowThreadProcessId",hwnd,ePtr(unsafe.Pointer(&got)))
		if int(got)==pid && eU("IsWindowVisible",hwnd)!=0{n++}
		return 1
	})
	eU("EnumWindows",cb,0)
	return n
}

// Capture actual on-screen native popup region, not an illustration or
// reconstructed icon. No changes to taskbar placement or Explorer settings.
func d2Capture(r entryRect,path string)error{
	w,h:=int(r.w()),int(r.h())
	if w<20||h<20||w>4096||h>2160{return fmt.Errorf("bad capture bounds %dx%d",w,h)}
	screen:=eU("GetDC",0);if screen==0{return errors.New("GetDC")}
	defer eU("ReleaseDC",0,screen)
	mem:=eG("CreateCompatibleDC",screen);if mem==0{return errors.New("CreateCompatibleDC")}
	defer eG("DeleteDC",mem)
	bmp:=eG("CreateCompatibleBitmap",screen,uintptr(w),uintptr(h));if bmp==0{return errors.New("CreateCompatibleBitmap")}
	defer eG("DeleteObject",bmp)
	old:=eG("SelectObject",mem,bmp);if old==0{return errors.New("SelectObject")}
	ok:=eG("BitBlt",mem,0,0,uintptr(w),uintptr(h),screen,eInt(r.Left),eInt(r.Top),0x40cc0020)
	eG("SelectObject",mem,old)
	if ok==0{return errors.New("native screen BitBlt")}
	raw:=make([]byte,w*h*4)
	header:=entryBitmapHeader{Size:40,Width:int32(w),Height:-int32(h),Planes:1,BitCount:32}
	if eG("GetDIBits",screen,bmp,0,uintptr(h),ePtr(unsafe.Pointer(&raw[0])),ePtr(unsafe.Pointer(&header)),0)!=uintptr(h){return errors.New("GetDIBits")}
	out:=image.NewRGBA(image.Rect(0,0,w,h))
	colors:=map[uint32]bool{}
	for i:=0;i<len(raw);i+=4{
		out.Pix[i],out.Pix[i+1],out.Pix[i+2],out.Pix[i+3]=raw[i+2],raw[i+1],raw[i],255
		colors[uint32(raw[i])|uint32(raw[i+1])<<8|uint32(raw[i+2])<<16]=true
	}
	if len(colors)<3{return errors.New("capture has no rendered detail")}
	f,err:=os.Create(path);if err!=nil{return err}
	err=png.Encode(f,out);ce:=f.Close();if err!=nil{return err};return ce
}

func TestStartupD2OriginalIcon(t *testing.T){
	if len(startupD2OriginalIcon)!=176947{t.Fatal("original ICO size differs")}
	for _,size:=range []int{16,32,48}{
		icon,err:=startupD2Icon(startupD2OriginalIcon,size)
		if err!=nil||icon==0{t.Fatalf("original icon %d: %v",size,err)}
		if eU("DestroyIcon",icon)==0{t.Fatal("DestroyIcon")}
	}
	if _,err:=startupD2Icon([]byte{0,0,1,0,1,0},16);err==nil{t.Fatal("truncated icon accepted")}
	t.Logf("D2_ORIGINAL_ICON sha256=%x rendered Win32 16/32/48",sha256.Sum256(startupD2OriginalIcon))
}

func TestStartupD2ActualTray(t *testing.T){
	outDir:=os.Getenv("STARTUP_D2_CAPTURE_DIR");if outDir==""{t.Fatal("capture directory absent")}
	exe,err:=os.Executable();if err!=nil{t.Fatal(err)}
	command,err:=startupD1Command(exe);if err!=nil{t.Fatal(err)}
	key,err:=startupD1Open(false,false)
	if err==nil{
		_,present,readErr:=startupD1Read(key,startupD1Value)
		syscall.RegCloseKey(key)
		if readErr!=nil||present{t.Fatal("preexisting registration; no mutation",readErr)}
	}else if !errors.Is(err,syscall.ERROR_FILE_NOT_FOUND){t.Fatal(err)}
	defer func(){if _,e:=startupD1Registration("disable",startupD1Value,command);e!=nil{t.Error(e)}}()
	if s:=d2Mode(t,"status");!strings.Contains(s,"HKCU=false"){t.Fatal(s)}
	if s:=d2Mode(t,"logon");s!=""{t.Fatal("opt-out logon emitted text",s)}
	if d2Window(startupD2Class,0)!=0{t.Fatal("opt-out created tray")}
	if s:=d2Mode(t,"enable");!strings.Contains(s,"HKCU=true"){t.Fatal(s)}
	ctx,cancel:=context.WithTimeout(context.Background(),65*time.Second)
	defer cancel()
	p:=d2Child(ctx,"--windows-startup=logon")
	var log bytes.Buffer
	p.Stdout,p.Stderr=&log,&log
	if err=p.Start();err!=nil{t.Fatal(err)}
	done:=make(chan error,1)
	go func(){done<-p.Wait()}()
	waited:=false
	defer func(){if !waited{cancel();<-done}}()
	tray:=d2WaitWindow(t,startupD2Class,p.Process.Pid)
	deadline:=time.Now().Add(12*time.Second)
	var rect entryRect
	var found bool
	for time.Now().Before(deadline){
		if rect,found=d2Rect(tray);found{break}
		time.Sleep(100*time.Millisecond)
	}
	if !found{t.Fatal("real Shell_NotifyIcon icon rectangle unavailable")}
	t.Logf("D2_SHELL_ICON_RECT left=%d top=%d right=%d bottom=%d",rect.Left,rect.Top,rect.Right,rect.Bottom)
	if d2VisibleOwn(p.Process.Pid)!=0||d2Window(entryClassName,0)!=0{t.Fatal("logon showed a window")}
	// Native shell version-4 context callback; real TrackPopupMenuEx window.
	x,y:=uint16(rect.Left),uint16(rect.Top)
	eU("PostMessageW",tray,startupD2Callback,uintptr(x)|uintptr(y)<<16,uintptr(startupD2IconID)<<16|0x007b)
	menuClass:=eStr("#32768")
	menu:=d2WaitWindow(t,menuClass,p.Process.Pid)
	var mr entryRect
	if eU("GetWindowRect",menu,ePtr(unsafe.Pointer(&mr)))==0||eU("IsWindowVisible",menu)==0{t.Fatal("native popup missing")}
	if err=d2Capture(mr,filepath.Join(outDir,"tray-menu-native.png"));err!=nil{t.Fatal(err)}
	eU("PostMessageW",menu,0x0100,0x1b,0) // native Escape message
	eU("PostMessageW",tray,0x001f,0,0) // WM_CANCELMODE
	deadline=time.Now().Add(5*time.Second)
	for d2Window(menuClass,p.Process.Pid)!=0 && time.Now().Before(deadline){time.Sleep(40*time.Millisecond)}
	if d2Window(menuClass,p.Process.Pid)!=0{t.Fatal("native popup did not dismiss")}
	// Genuine manual subprocess via shell's selection callback; existing
	// gate must appear and the tray must stay present until explicit exit.
	eU("PostMessageW",tray,startupD2Callback,0,uintptr(startupD2IconID)<<16|0x0401)
	manual:=d2WaitWindow(t,entryClassName,0)
	defer eU("PostMessageW",manual,0x0010,0,0)
	var manualPID uint32
	eU("GetWindowThreadProcessId",manual,ePtr(unsafe.Pointer(&manualPID)))
	if int(manualPID)==p.Process.Pid||manualPID==0{t.Fatal("manual process identity wrong")}
	eU("PostMessageW",manual,0x0010,0,0)
	deadline=time.Now().Add(8*time.Second)
	for d2Window(entryClassName,int(manualPID))!=0&&time.Now().Before(deadline){time.Sleep(50*time.Millisecond)}
	if d2Window(entryClassName,int(manualPID))!=0{t.Fatal("manual gate did not close")}
	if _,ok:=d2Rect(tray);!ok{t.Fatal("tray lost after manual launch")}
	// Native menu command Sair exercises the same product handler.
	eU("PostMessageW",tray,0x0111,startupD2ExitID,0)
	select{
	case err=<-done:waited=true;if err!=nil{t.Fatalf("tray exit: %v %s",err,log.String())}
	case <-time.After(10*time.Second):t.Fatal("tray did not exit")
	}
	if log.Len()!=0{t.Fatalf("logon output: %q",log.String())}
	if d2Window(startupD2Class,p.Process.Pid)!=0{t.Fatal("tray HWND residue")}
	deadline=time.Now().Add(5*time.Second)
	for time.Now().Before(deadline){if _,ok:=d2Rect(tray);!ok{break};time.Sleep(100*time.Millisecond)}
	if _,ok:=d2Rect(tray);ok{t.Fatal("shell icon residue")}
	if s:=d2Mode(t,"status");!strings.Contains(s,"HKCU=true"){t.Fatal("tray changed opt-in",s)}
	if s:=d2Mode(t,"disable");!strings.Contains(s,"HKCU=false"){t.Fatal(s)}
	if s:=d2Mode(t,"logon");s!=""{t.Fatal("disabled logon emitted text")}
	t.Log("D2_REAL_SHELL registered icon, hidden owner, real menu capture, manual gate after selection, clean exit and icon removal, opt-in preserved")
}
