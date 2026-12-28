//go:build windows && labstartupd3 && !labstartupd2

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// CI subprocesses execute the real main, including its unmodified
// manual confirmation, scanner CLI and tray path. No product test hook.
func TestMain(m *testing.M){
	if os.Getenv("LAB_D3_REAL_MAIN")=="1"{
		flag.CommandLine=flag.NewFlagSet(os.Args[0],flag.ExitOnError)
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestStartupD3Inert(t *testing.T){
	path:=os.Getenv("LAB_D3_INERT_READY")
	if path==""{return}
	if err:=os.WriteFile(path,[]byte("unrelated"),0600);err!=nil{t.Fatal(err)}
	time.Sleep(100*time.Second)
}

type d3Process struct{
	cmd *exec.Cmd
	cancel context.CancelFunc
	done chan error
	out bytes.Buffer
	waited bool
}

func d3Start(t *testing.T,exe string, extra []string,args ...string)*d3Process{
	t.Helper()
	ctx,cancel:=context.WithCancel(context.Background())
	p:=&d3Process{cmd:exec.CommandContext(ctx,exe,args...),cancel:cancel,done:make(chan error,1)}
	p.cmd.Env=append(os.Environ(),extra...)
	p.cmd.Stdout,p.cmd.Stderr=&p.out,&p.out
	if err:=p.cmd.Start();err!=nil{cancel();t.Fatal(err)}
	go func(){p.done<-p.cmd.Wait()}()
	t.Cleanup(func(){if !p.waited{p.cancel();<-p.done};p.cancel()})
	return p
}

func d3Main(t *testing.T,args ...string)*d3Process{
	t.Helper()
	return d3Start(t,os.Args[0],[]string{"LAB_D3_REAL_MAIN=1"},args...)
}

func (p *d3Process) wait(t *testing.T,timeout time.Duration,wantOK bool)string{
	t.Helper()
	select{
	case err:=<-p.done:
		p.waited=true
		if (err==nil)!=wantOK{t.Fatalf("pid %d exit=%v: %s",p.cmd.Process.Pid,err,p.out.String())}
		return p.out.String()
	case <-time.After(timeout):
		t.Fatalf("pid %d did not exit in %s",p.cmd.Process.Pid,timeout)
	}
	return ""
}

func d3PID(hwnd uintptr)int{
	var pid uint32
	eU("GetWindowThreadProcessId",hwnd,ePtr(unsafe.Pointer(&pid)))
	return int(pid)
}

func d3Window(class,title *uint16)uintptr{
	return eU("FindWindowW",ePtr(unsafe.Pointer(class)),ePtr(unsafe.Pointer(title)))
}

func d3WaitWindow(t *testing.T,class,title *uint16,pids ...int)uintptr{
	t.Helper()
	deadline:=time.Now().Add(30*time.Second)
	for time.Now().Before(deadline){
		if hwnd:=d3Window(class,title);hwnd!=0{
			if len(pids)==0{return hwnd}
			pid:=d3PID(hwnd)
			for _,p:=range pids{if pid==p{return hwnd}}
		}
		time.Sleep(40*time.Millisecond)
	}
	t.Fatal("expected product HWND not observed")
	return 0
}

func d3ShellRect(hwnd uintptr)bool{
	id:=startupD2Identifier{Size:uint32(unsafe.Sizeof(startupD2Identifier{})),Hwnd:hwnd,ID:startupD2IconID}
	var r entryRect
	hr,_,_:=startupD2Shell.NewProc("Shell_NotifyIconGetRect").Call(ePtr(unsafe.Pointer(&id)),ePtr(unsafe.Pointer(&r)))
	return int32(hr)==0&&r.w()>0&&r.h()>0
}

func d3AwaitTray(t *testing.T,pids ...int)uintptr{
	t.Helper()
	h:=d3WaitWindow(t,startupD2Class,nil,pids...)
	deadline:=time.Now().Add(12*time.Second)
	for time.Now().Before(deadline){if d3ShellRect(h){return h};time.Sleep(100*time.Millisecond)}
	t.Fatal("real tray icon absent")
	return 0
}

func d3ChildCount(t *testing.T,pid int)int{
	t.Helper()
	h,err:=syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS,0)
	if err!=nil{t.Fatal(err)}
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size=uint32(unsafe.Sizeof(p))
	if err=syscall.Process32First(h,&p);err!=nil{t.Fatal(err)}
	n:=0
	for {
		if int(p.ParentProcessID)==pid{n++}
		err=syscall.Process32Next(h,&p)
		if err==syscall.ERROR_NO_MORE_FILES{return n}
		if err!=nil{t.Fatal(err)}
	}
}

func d3Session(t *testing.T,pid int)uint32{
	t.Helper()
	var id uint32
	ok,_,err:=entryKernel.NewProc("ProcessIdToSessionId").Call(uintptr(pid),ePtr(unsafe.Pointer(&id)))
	if ok==0{t.Fatal(err)}
	return id
}

func TestStartupD3Kernel(t *testing.T){
	for _,role:=range []string{"manual","tray"}{
		name,err:=startupD3Name(role);if err!=nil||!strings.HasPrefix(name,"Local\\"){t.Fatal(name,err)}
		release,ok,err:=startupD3Acquire(role)
		if err!=nil||!ok{t.Fatalf("role %s: %t %v",role,ok,err)}
		if extra,ok,e:=startupD3Acquire(role);ok||e!=nil{if extra!=nil{extra()};release();t.Fatalf("duplicate role %s: %t %v",role,ok,e)}
		release();release()
		release,ok,err=startupD3Acquire(role)
		if !ok||err!=nil{t.Fatalf("role did not release %s: %v",role,err)}
		release()
		// A wrong-type named kernel object must fail closed, not be replaced.
		p,_:=syscall.UTF16PtrFromString(name)
		h,_,last:=entryKernel.NewProc("CreateEventW").Call(0,0,0,ePtr(unsafe.Pointer(p)))
		if h==0||last==syscall.ERROR_ALREADY_EXISTS{if h!=0{syscall.CloseHandle(syscall.Handle(h))};t.Fatal("fixture event not uniquely created",last)}
		lease,ok,err:=startupD3Acquire(role)
		if lease!=nil{lease()}
		if ok||err==nil{syscall.CloseHandle(syscall.Handle(h));t.Fatal("wrong object type accepted")}
		syscall.CloseHandle(syscall.Handle(h))
		release,ok,err=startupD3Acquire(role)
		if !ok||err!=nil{t.Fatal("role unavailable after collision removal",err)}
		release()
	}
	if _,ok,err:=startupD3Acquire("unknown");ok||err==nil{t.Fatal("unknown role accepted")}
	t.Log("D3_KERNEL Local namespace, atomic duplicate refused, own handles closed, wrong object type refused, reacquire")
}

func TestStartupD3ActualRoutes(t *testing.T){
	exe,err:=os.Executable();if err!=nil{t.Fatal(err)}
	command,err:=startupD1Command(exe);if err!=nil{t.Fatal(err)}
	key,err:=startupD1Open(false,false)
	if err==nil{
		_,present,readErr:=startupD1Read(key,startupD1Value)
		syscall.RegCloseKey(key)
		if readErr!=nil||present{t.Fatal("preexisting registration; no mutation",readErr)}
	}else if !errors.Is(err,syscall.ERROR_FILE_NOT_FOUND){t.Fatal(err)}
	defer func(){if _,e:=startupD1Registration("disable",startupD1Value,command);e!=nil{t.Error(e)}}()
	if s:=d3Main(t,"--windows-startup=logon").wait(t,12*time.Second,true);s!=""{t.Fatal("opt-out output",s)}
	if d3Window(startupD2Class,nil)!=0{t.Fatal("tray at opt-out")}

	// Unrelated same-basename process: a copy of the test harness running
	// only an inert fixture, not the ZEUVORYX main or a third-party executable.
	tmp:=t.TempDir()
	inertPath:=filepath.Join(tmp,"ZEUVORYX.exe")
	source,err:=os.Open(exe);if err!=nil{t.Fatal(err)}
	target,err:=os.Create(inertPath);if err!=nil{source.Close();t.Fatal(err)}
	_,err=io.Copy(target,source);source.Close();closeErr:=target.Close()
	if err!=nil||closeErr!=nil{t.Fatal(err,closeErr)}
	ready:=filepath.Join(tmp,"inert-ready")
	inert:=d3Start(t,inertPath,[]string{"LAB_D3_INERT_READY="+ready},"-test.run=^TestStartupD3Inert$")
	deadline:=time.Now().Add(15*time.Second)
	for time.Now().Before(deadline){if _,e:=os.Stat(ready);e==nil{break};time.Sleep(50*time.Millisecond)}
	if _,err=os.Stat(ready);err!=nil{t.Fatal("unrelated fixture absent",err)}

	// Two genuinely concurrent manual starts; exactly one confirmation wins.
	a,b:=d3Main(t),d3Main(t)
	manual:=d3WaitWindow(t,entryClassName,nil,a.cmd.Process.Pid,b.cmd.Process.Pid)
	winner,loser:=a,b
	if d3PID(manual)==b.cmd.Process.Pid{winner,loser=b,a}
	loser.wait(t,12*time.Second,true)
	manualPID:=winner.cmd.Process.Pid
	if d3Session(t,manualPID)!=d3Session(t,os.Getpid()){t.Fatal("manual/test session differs")}
	if d3PID(d3Window(entryClassName,nil))!=manualPID{t.Fatal("manual owner lost")}
	d3Main(t).wait(t,12*time.Second,true)

	// Two registered logon starts while first manual is active.
	if s:=d3Main(t,"--windows-startup=enable").wait(t,12*time.Second,true);!strings.Contains(s,"HKCU=true"){t.Fatal(s)}
	c,d:=d3Main(t,"--windows-startup=logon"),d3Main(t,"--windows-startup=logon")
	tray:=d3AwaitTray(t,c.cmd.Process.Pid,d.cmd.Process.Pid)
	trayWinner,trayLoser:=c,d
	if d3PID(tray)==d.cmd.Process.Pid{trayWinner,trayLoser=d,c}
	if s:=trayLoser.wait(t,12*time.Second,true);s!=""{t.Fatal("duplicate tray output",s)}
	if d3Session(t,trayWinner.cmd.Process.Pid)!=d3Session(t,manualPID){t.Fatal("tray/manual session differs")}
	t.Logf("D3_SESSION_ID=%d manual PID=%d tray PID=%d distinct companion roles",d3Session(t,manualPID),manualPID,trayWinner.cmd.Process.Pid)
	if eU("IsWindowVisible",tray)!=0{t.Fatal("tray owner visible")}
	if d3PID(d3Window(entryClassName,nil))!=manualPID{t.Fatal("manual confirmation lost with tray")}

	// Activate existing native confirmation to reach the real desktop.
	okButton:=eU("GetDlgItem",manual,1);if okButton==0{t.Fatal("Confirmar button missing")}
	eU("PostMessageW",okButton,0x00f5,0,0)
	title:=eStr("ZEUVORYX | 3.0.27 LAB")
	desktop:=d3WaitWindow(t,nil,title,manualPID)
	if eU("IsWindowVisible",desktop)==0{
		deadline=time.Now().Add(15*time.Second)
		for eU("IsWindowVisible",desktop)==0&&time.Now().Before(deadline){time.Sleep(50*time.Millisecond)}
	}
	if eU("IsWindowVisible",desktop)==0{t.Fatal("desktop not visible")}
	d3Main(t).wait(t,12*time.Second,true)
	if d3Window(entryClassName,nil)!=0||d3PID(d3Window(nil,title))!=manualPID{t.Fatal("duplicate main/gate while desktop open")}

	// The genuine CLI scan and version remain independent of both roles.
	if s:=d3Main(t,"--version").wait(t,12*time.Second,true);!strings.Contains(s,"-lab"){t.Fatal(s)}
	sample:=filepath.Join(tmp,"d3-benign.txt")
	if err=os.WriteFile(sample,[]byte("D3 harmless CLI fixture"),0600);err!=nil{t.Fatal(err)}
	scanOut:=d3Main(t,"--scan="+sample).wait(t,20*time.Second,true)
	hasJSON:=false
	for _,line:=range strings.Split(scanOut,"\n"){if json.Valid([]byte(strings.TrimSpace(line))){hasJSON=true}}
	if !hasJSON{t.Fatal("CLI scan output missing JSON",scanOut)}
	if s:=d3Main(t,"--windows-startup=status").wait(t,12*time.Second,true);!strings.Contains(s,"HKCU=true"){t.Fatal(s)}

	// A tray selection with the manual desktop already active must not create
	// a second confirmed/interactive window. The new child's atomic gate is
	// the same main path, even if spawned before the existing UI closes.
	eU("SendMessageW",tray,startupD2Callback,0,uintptr(startupD2IconID)<<16|0x0401)
	deadline=time.Now().Add(10*time.Second)
	for d3ChildCount(t,trayWinner.cmd.Process.Pid)!=0&&time.Now().Before(deadline){time.Sleep(100*time.Millisecond)}
	if d3ChildCount(t,trayWinner.cmd.Process.Pid)!=0{t.Fatal("duplicate tray-launched child did not exit")}
	time.Sleep(150*time.Millisecond)
	if d3Window(entryClassName,nil)!=0||d3PID(d3Window(nil,title))!=manualPID{t.Fatal("tray selection created second UI")}
	eU("PostMessageW",desktop,0x0010,0,0)
	winner.wait(t,30*time.Second,true)
	if !d3ShellRect(tray){t.Fatal("tray lost when manual closed")}

	// Open again from the approved tray. Actual manual child must still
	// reach the approved confirmation, then cancel normally.
	eU("PostMessageW",tray,startupD2Callback,0,uintptr(startupD2IconID)<<16|0x0401)
	fromTray:=d3WaitWindow(t,entryClassName,nil)
	if d3PID(fromTray)==trayWinner.cmd.Process.Pid{t.Fatal("tray used wrong role")}
	childHandle,_,childErr:=entryKernel.NewProc("OpenProcess").Call(0x00100000,0,uintptr(d3PID(fromTray)))
	if childHandle==0{t.Fatal("open own manual child",childErr)}
	eU("PostMessageW",fromTray,0x0010,0,0)
	closed,_,_:=entryKernel.NewProc("WaitForSingleObject").Call(childHandle,10000)
	syscall.CloseHandle(syscall.Handle(childHandle))
	if closed!=0||d3Window(entryClassName,nil)!=0{t.Fatal("manual child did not close")}

	// Forced termination of our own manual test process; kernel must release
	// its non-inherited handle automatically and admit another manual start.
	crash:=d3Main(t)
	d3WaitWindow(t,entryClassName,nil,crash.cmd.Process.Pid)
	if err=crash.cmd.Process.Kill();err!=nil{t.Fatal(err)}
	crash.wait(t,10*time.Second,false)
	reopen:=d3Main(t)
	reopenWindow:=d3WaitWindow(t,entryClassName,nil,reopen.cmd.Process.Pid)
	eU("PostMessageW",reopenWindow,0x0010,0,0)
	reopen.wait(t,15*time.Second,true)
	eU("PostMessageW",tray,0x0111,startupD2ExitID,0)
	if s:=trayWinner.wait(t,15*time.Second,true);s!=""{t.Fatal(s)}
	again:=d3Main(t,"--windows-startup=logon")
	againTray:=d3AwaitTray(t,again.cmd.Process.Pid)
	eU("PostMessageW",againTray,0x0111,startupD2ExitID,0)
	again.wait(t,15*time.Second,true)
	if d3Window(startupD2Class,nil)!=0{t.Fatal("tray window residue")}
	if s:=d3Main(t,"--windows-startup=disable").wait(t,12*time.Second,true);!strings.Contains(s,"HKCU=false"){t.Fatal(s)}
	if s:=d3Main(t,"--windows-startup=logon").wait(t,12*time.Second,true);s!=""{t.Fatal(s)}
	select{case err:=<-inert.done:inert.waited=true;t.Fatalf("unrelated basename process ended: %v",err);default:}
	inert.cancel();inert.wait(t,10*time.Second,false)
	t.Log("D3_REAL_ROUTES concurrent manual and tray duplicates denied, desktop held lease, tray open/manual gate preserved, CLI scan/version/status independent, unrelated basename alive, manual crash and tray clean reopen")
	fmt.Println("D3_REAL_ROUTES_PASS")
}
