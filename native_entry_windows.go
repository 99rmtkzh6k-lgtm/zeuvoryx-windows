//go:build windows

package main

import (
 "bytes"
 "compress/zlib"
 "crypto/sha256"
 _ "embed"
 "encoding/hex"
 "errors"
 "fmt"
 "io"
 "log"
 "runtime"
 "sync"
 "sync/atomic"
 "syscall"
 "time"
 "unsafe"
)

// Original artist-provided file, immutable.
//go:embed lab/native-entry/screen.webp
var entryOriginal []byte

// Lossless RGB decode cache of the approved WebP, not an alternative image.
//go:embed lab/native-entry/screen.rgb.zlib
var entryRGBZlib []byte

const entryWidth=1200
const entryHeight=1536
const entryRGBSize=entryWidth*entryHeight*3
const entryOriginalSHA="ae2a59dce78b4d524a49bed4db69c788ec5d44edac749747d037f02c2c15a4ba"
const entryCacheSHA="f9bf4b073f1a90431eb4c9b7d2d816fb1d02fdea00c0b62a79127fc733f8ebbb"
const entryRGBSHA="fd2dadcee3c1aa5ac2be04ea6f2185838c1ca5de43f55fb3ceca9ebdb027aa5c"

type entryRect struct{Left,Top,Right,Bottom int32}
func (r entryRect) w()int32{return r.Right-r.Left}
func (r entryRect) h()int32{return r.Bottom-r.Top}
type entryPoint struct{X,Y int32}
type entryMonitorInfo struct{Size uint32;Monitor,Work entryRect;Flags uint32}
type entryPaint struct{DC uintptr;Erase int32;Rect entryRect;Restore,IncUpdate int32;Reserved [32]byte}
type entryMsg struct{Hwnd uintptr;Message uint32;WParam,LParam uintptr;Time uint32;Pt entryPoint;Private uint32}
type entryClass struct{Size,Style uint32;Proc uintptr;ClsExtra,WndExtra int32;Instance,Icon,Cursor,Background uintptr;Menu,Name *uint16;SmallIcon uintptr}
type entryDrawItem struct{CtlType,CtlID,ItemID,Action,State uint32;Hwnd,DC uintptr;Rect entryRect;Data uintptr}
type entryBitmapHeader struct{Size uint32;Width,Height int32;Planes,BitCount uint16;Compression,SizeImage uint32;XPels,YPels int32;Used,Important uint32}

var entryUser=syscall.NewLazyDLL("user32.dll")
var entryGDI=syscall.NewLazyDLL("gdi32.dll")
var entryKernel=syscall.NewLazyDLL("kernel32.dll")
func eU(name string,args ...uintptr)uintptr{r,_,_:=entryUser.NewProc(name).Call(args...);return r}
func eG(name string,args ...uintptr)uintptr{r,_,_:=entryGDI.NewProc(name).Call(args...);return r}
func ePtr(v unsafe.Pointer)uintptr{return uintptr(v)}
func eStr(s string)*uint16{p,_:=syscall.UTF16PtrFromString(s);return p}
func eInt(v int32)uintptr{return uintptr(int64(v))}
func entryDigest(b []byte)string{h:=sha256.Sum256(b);return hex.EncodeToString(h[:])}

func entryPixels(original,cache []byte)([]byte,error){
 if len(original)!=207590||entryDigest(original)!=entryOriginalSHA{return nil,errors.New("original da tela de entrada não autenticado")}
 if len(cache)!=2029539||entryDigest(cache)!=entryCacheSHA{return nil,errors.New("buffer da tela de entrada não autenticado")}
 r,e:=zlib.NewReader(bytes.NewReader(cache));if e!=nil{return nil,e}
 rgb,e:=io.ReadAll(io.LimitReader(r,entryRGBSize+1));closeErr:=r.Close()
 if e!=nil||closeErr!=nil||len(rgb)!=entryRGBSize||entryDigest(rgb)!=entryRGBSHA{return nil,errors.New("pixels decodificados divergentes")}
 bgra:=make([]byte,entryWidth*entryHeight*4)
 for i,j:=0,0;i<len(rgb);i,j=i+3,j+4{bgra[j]=rgb[i+2];bgra[j+1]=rgb[i+1];bgra[j+2]=rgb[i]}
 return bgra,nil
}

var entryYearAreas=[2]entryRect{{550,910,579,920},{484,1375,546,1394}}
var entryConfirmArt=entryRect{295,1180,697,1267}
var entryCancelArt=entryRect{726,1189,910,1256}
func entryFit(w,h int32)entryRect{
 if w<=0||h<=0{return entryRect{}}
 dw,dh:=w,int32(int64(w)*entryHeight/entryWidth)
 if dh>h{dh=h;dw=int32(int64(h)*entryWidth/entryHeight)}
 x,y:=(w-dw)/2,(h-dh)/2
 return entryRect{x,y,x+dw,y+dh}
}
func entryMonitorWork(proposed *entryRect)(entryRect,bool){
 monitor:=eU("MonitorFromRect",ePtr(unsafe.Pointer(proposed)),2)
 var info entryMonitorInfo;info.Size=uint32(unsafe.Sizeof(info))
 if monitor==0||eU("GetMonitorInfoW",monitor,ePtr(unsafe.Pointer(&info)))==0{return entryRect{},false}
 return info.Work,true
}
func entryTransform(f,src entryRect)entryRect{
 return entryRect{f.Left+int32(int64(src.Left)*int64(f.w())/entryWidth),f.Top+int32(int64(src.Top)*int64(f.h())/entryHeight),f.Left+int32(int64(src.Right)*int64(f.w())/entryWidth),f.Top+int32(int64(src.Bottom)*int64(f.h())/entryHeight)}
}

type entrySurface struct{dc,bitmap,old uintptr;pixels []byte;source []byte}
func newEntrySurface(source []byte)(*entrySurface,error){
 if len(source)!=entryWidth*entryHeight*4{return nil,errors.New("wrong native buffer size")}
 dc:=eG("CreateCompatibleDC",0);if dc==0{return nil,errors.New("CreateCompatibleDC")}
 header:=entryBitmapHeader{Size:40,Width:entryWidth,Height:-entryHeight,Planes:1,BitCount:32}
 var data uintptr
 bm:=eG("CreateDIBSection",dc,ePtr(unsafe.Pointer(&header)),0,ePtr(unsafe.Pointer(&data)),0,0)
 if bm==0||data==0{if bm!=0{eG("DeleteObject",bm)};eG("DeleteDC",dc);return nil,errors.New("CreateDIBSection")}
 old:=eG("SelectObject",dc,bm)
 if old==0||old==^uintptr(0){eG("DeleteObject",bm);eG("DeleteDC",dc);return nil,errors.New("SelectObject DIB")}
 return &entrySurface{dc:dc,bitmap:bm,old:old,pixels:unsafe.Slice((*byte)(unsafe.Pointer(data)),len(source)),source:source},nil
}
func (s *entrySurface)close(){eG("GdiFlush");eG("SelectObject",s.dc,s.old);eG("DeleteObject",s.bitmap);eG("DeleteDC",s.dc);s.pixels=nil}
func entryColor(r,g,b byte)uintptr{return uintptr(r)|uintptr(g)<<8|uintptr(b)<<16}

func (s *entrySurface)paintYear(n int)error{
 if n<1000||n>9999{return errors.New("invalid local civil year")}
 eG("GdiFlush");copy(s.pixels,s.source)
 for i,area:=range entryYearAreas{
  saved:=eG("SaveDC",s.dc);if saved==0{return errors.New("SaveDC")}
  ok:=func()bool{
   if eG("IntersectClipRect",s.dc,eInt(area.Left),eInt(area.Top),eInt(area.Right),eInt(area.Bottom))==0{return false}
   bg:=entryColor(16,13,9);size:=int32(-10)
   if i==1{bg=entryColor(5,13,24);size=-20}
   brush:=eG("CreateSolidBrush",bg);if brush==0{return false}
   filled:=eU("FillRect",s.dc,ePtr(unsafe.Pointer(&area)),brush);eG("DeleteObject",brush);if filled==0{return false}
   face:=eStr("Times New Roman")
   font:=eG("CreateFontW",eInt(size),0,0,0,400,0,0,0,1,0,0,4,0,ePtr(unsafe.Pointer(face)))
   if font==0{return false}
   previous:=eG("SelectObject",s.dc,font)
   if previous==0||previous==^uintptr(0){eG("DeleteObject",font);return false}
   eG("SetBkMode",s.dc,1);eG("SetTextColor",s.dc,entryColor(205,180,139))
   str:=eStr(fmt.Sprint(n))
   out:=eU("DrawTextW",s.dc,ePtr(unsafe.Pointer(str)),4,ePtr(unsafe.Pointer(&area)),0x825) // CENTER | VCENTER | SINGLELINE | NOPREFIX
   eG("SelectObject",s.dc,previous);eG("DeleteObject",font)
   return out!=0
  }()
  eG("RestoreDC",s.dc,saved)
  if !ok{return errors.New("failed native year overlay")}
 }
 eG("GdiFlush");return nil
}

type nativeEntryWindow struct{
 hwnd,confirm,cancel uintptr
 art *entrySurface
 clock func()time.Time
 year atomic.Int32
 dpi atomic.Uint32
 done,accepted bool
}
var entryMu sync.Mutex
var entryCurrent *nativeEntryWindow
var entryRegister sync.Once
var entryRegisterOK bool
var entryClassName=eStr("ZEUVORYX.LAB.NativeEntry.327")
var entryWndCallback=syscall.NewCallback(entryWndProc)

func (w *nativeEntryWindow)finish(accepted bool){
 if w.done{return};w.accepted=accepted;w.done=true
 if w.hwnd!=0{eU("KillTimer",w.hwnd,1);eU("DestroyWindow",w.hwnd)}
}
func (w *nativeEntryWindow)layout(hwnd uintptr){
 if w.confirm==0||w.cancel==0{return}
 var client entryRect
 if eU("GetClientRect",hwnd,ePtr(unsafe.Pointer(&client)))==0{return}
 f:=entryFit(client.w(),client.h())
 for _,b:=range []struct{hwnd uintptr;r entryRect}{{w.confirm,entryConfirmArt},{w.cancel,entryCancelArt}}{
  r:=entryTransform(f,b.r)
  eU("MoveWindow",b.hwnd,eInt(r.Left),eInt(r.Top),eInt(r.w()),eInt(r.h()),1)
 }
 eU("InvalidateRect",hwnd,0,0)
}
func (w *nativeEntryWindow)draw(dst uintptr,f entryRect){
 if f.w()<=0||f.h()<=0{return}
 eG("SetStretchBltMode",dst,4) // HALFTONE
 eG("SetBrushOrgEx",dst,0,0,0)
 eG("StretchBlt",dst,eInt(f.Left),eInt(f.Top),eInt(f.w()),eInt(f.h()),w.art.dc,0,0,entryWidth,entryHeight,0x00CC0020)
}
func entryWndProc(hwnd uintptr,msg uint32,wp,lp uintptr)uintptr{
 w:=entryCurrent
 if w==nil{return eU("DefWindowProcW",hwnd,uintptr(msg),wp,lp)}
 switch msg{
 case 0x000F: // WM_PAINT
  var p entryPaint;var client entryRect
  dc:=eU("BeginPaint",hwnd,ePtr(unsafe.Pointer(&p)))
  if dc!=0{
   eU("GetClientRect",hwnd,ePtr(unsafe.Pointer(&client)))
   eU("FillRect",dc,ePtr(unsafe.Pointer(&client)),eG("GetStockObject",4))
   w.draw(dc,entryFit(client.w(),client.h()));eU("EndPaint",hwnd,ePtr(unsafe.Pointer(&p)))
  };return 0
 case 0x0014:return 1 // WM_ERASEBKGND, complete painting above
 case 0x0005:w.layout(hwnd);return 0 // WM_SIZE
 case 0x02E0: // WM_DPICHANGED
  if lp!=0{
   p:=*(*entryRect)(unsafe.Pointer(lp));w.dpi.Store(uint32(wp&0xffff))
   if work,ok:=entryMonitorWork(&p);ok{
    if p.w()>work.w(){p.Right=p.Left+work.w()}
    if p.h()>work.h(){p.Bottom=p.Top+work.h()}
    if p.Right>work.Right{shift:=p.Right-work.Right;p.Left-=shift;p.Right-=shift}
    if p.Bottom>work.Bottom{shift:=p.Bottom-work.Bottom;p.Top-=shift;p.Bottom-=shift}
    if p.Left<work.Left{shift:=work.Left-p.Left;p.Left+=shift;p.Right+=shift}
    if p.Top<work.Top{shift:=work.Top-p.Top;p.Top+=shift;p.Bottom+=shift}
   }
   eU("SetWindowPos",hwnd,0,eInt(p.Left),eInt(p.Top),eInt(p.w()),eInt(p.h()),0x0014);w.layout(hwnd)
  };return 0
 case 0x002B: // WM_DRAWITEM — native accessible BUTTON with approved art
  if lp==0{return 0};d:=(*entryDrawItem)(unsafe.Pointer(lp))
  var src entryRect
  if d.Hwnd==w.confirm{src=entryConfirmArt}else if d.Hwnd==w.cancel{src=entryCancelArt}else{return 0}
  var client entryRect;eU("GetClientRect",hwnd,ePtr(unsafe.Pointer(&client)))
  f:=entryFit(client.w(),client.h());b:=entryTransform(f,src)
  // Use the identical fitted transform, offset to the child client rectangle.
  f.Left-=b.Left;f.Right-=b.Left;f.Top-=b.Top;f.Bottom-=b.Top
  w.draw(d.DC,f)
  if d.State&0x0010!=0{r:=d.Rect;r.Left+=3;r.Top+=3;r.Right-=3;r.Bottom-=3;eU("DrawFocusRect",d.DC,ePtr(unsafe.Pointer(&r)))}
  return 1
 case 0x0111: // WM_COMMAND/BN_CLICKED
  if wp>>16==0{
   if wp&0xffff==1&&lp==w.confirm&&w.confirm!=0{w.finish(true);return 0}
   if wp&0xffff==2&&lp==w.cancel&&w.cancel!=0{w.finish(false);return 0}
  }
 case 0x0113: // WM_TIMER, civil year can change with the prompt open
  if wp==1{
   n:=w.clock().In(time.Local).Year()
   if n!=int(w.year.Load()){if e:=w.art.paintYear(n);e!=nil{log.Print(e);w.finish(false);return 0};w.year.Store(int32(n));eU("InvalidateRect",hwnd,0,0)}
  };return 0
 case 0x0010:w.finish(false);return 0 // WM_CLOSE
 case 0x0002:w.done=true;return 0 // WM_DESTROY, no process-wide WM_QUIT
 }
 return eU("DefWindowProcW",hwnd,uintptr(msg),wp,lp)
}
func entryRegisterClass(instance uintptr)bool{
 entryRegister.Do(func(){
  wc:=entryClass{Size:uint32(unsafe.Sizeof(entryClass{})),Proc:entryWndCallback,Instance:instance,Cursor:eU("LoadCursorW",0,32512),Name:entryClassName}
  entryRegisterOK=eU("RegisterClassExW",ePtr(unsafe.Pointer(&wc)))!=0
 });return entryRegisterOK
}

// The production entry goes through this gate before any scanner state or WebView is created.
func nativeEntryGate()bool{
 accepted,e:=showNativeEntry(time.Now,nil)
 if e!=nil{log.Printf("Tela de entrada não disponível: %v",e);return false}
 return accepted
}
func showNativeEntry(clock func()time.Time,ready func(*nativeEntryWindow))(bool,error){
 entryMu.Lock();defer entryMu.Unlock()
 runtime.LockOSThread();defer runtime.UnlockOSThread()
 if clock==nil{clock=time.Now}
 source,e:=entryPixels(entryOriginal,entryRGBZlib);if e!=nil{return false,e}
 art,e:=newEntrySurface(source);if e!=nil{return false,e};defer art.close()
 year:=clock().In(time.Local).Year();if e=art.paintYear(year);e!=nil{return false,e}
 dpiProc:=entryUser.NewProc("SetThreadDpiAwarenessContext")
 if e=dpiProc.Find();e!=nil{return false,e}
 prev,_,_:=dpiProc.Call(^uintptr(3));if prev==0{return false,errors.New("native DPI context could not be established")}
 defer dpiProc.Call(prev)
 instance,_,_:=entryKernel.NewProc("GetModuleHandleW").Call(0)
 if instance==0||!entryRegisterClass(instance){return false,errors.New("native window class unavailable")}
 var cursor entryPoint
 if eU("GetCursorPos",ePtr(unsafe.Pointer(&cursor)))==0{return false,errors.New("native cursor monitor unavailable")}
 probe:=entryRect{cursor.X,cursor.Y,cursor.X+1,cursor.Y+1}
 work,ok:=entryMonitorWork(&probe)
 if !ok||work.w()<320||work.h()<310{return false,errors.New("native work area unavailable")}
 // Artwork is portrait; fit inside the current work area without cropping.
 desired:=entryFit(work.w()-40,work.h()-70);width,height:=desired.w(),desired.h()
 if width>640{width=640;height=width*entryHeight/entryWidth}
 if width<260||height<300{return false,errors.New("native work area too small")}
 const windowStyle=0x00C80000 // WS_CAPTION | WS_SYSMENU
 outer:=entryRect{0,0,width,height}
 dp:=eU("GetDpiForSystem");if dp==0{dp=96}
 if eU("AdjustWindowRectExForDpi",ePtr(unsafe.Pointer(&outer)),windowStyle,0,0,dp)==0{return false,errors.New("native window frame calculation")}
 x,y:=work.Left+(work.w()-outer.w())/2,work.Top+(work.h()-outer.h())/2
 win:=&nativeEntryWindow{art:art,clock:clock};win.year.Store(int32(year));entryCurrent=win;defer func(){entryCurrent=nil}()
 title:=eStr("ZEUVORYX SHIELD")
 hwnd:=eU("CreateWindowExW",0,ePtr(unsafe.Pointer(entryClassName)),ePtr(unsafe.Pointer(title)),windowStyle,eInt(x),eInt(y),eInt(outer.w()),eInt(outer.h()),0,0,instance,0)
 if hwnd==0{return false,errors.New("native entry CreateWindowExW")}
 win.hwnd=hwnd;defer func(){if eU("IsWindow",hwnd)!=0{eU("DestroyWindow",hwnd)}}()
 win.dpi.Store(uint32(eU("GetDpiForWindow",hwnd)))
 class:=eStr("BUTTON");okText,cancelText:=eStr("Confirmar"),eStr("Cancelar")
 const buttonStyle=0x5001000B // CHILD | VISIBLE | TABSTOP | OWNERDRAW
 win.confirm=eU("CreateWindowExW",0,ePtr(unsafe.Pointer(class)),ePtr(unsafe.Pointer(okText)),buttonStyle,0,0,0,0,hwnd,1,instance,0)
 win.cancel=eU("CreateWindowExW",0,ePtr(unsafe.Pointer(class)),ePtr(unsafe.Pointer(cancelText)),buttonStyle,0,0,0,0,hwnd,2,instance,0)
 if win.confirm==0||win.cancel==0{return false,errors.New("native confirm/cancel controls unavailable")}
 win.layout(hwnd)
 if eU("SetTimer",hwnd,1,1000,0)==0{return false,errors.New("local civil year timer unavailable")}
 eU("ShowWindow",hwnd,5);eU("UpdateWindow",hwnd);eU("SetForegroundWindow",hwnd);eU("SetFocus",win.confirm)
 if ready!=nil{ready(win)}
 for !win.done{
  var m entryMsg
  res:=int32(eU("GetMessageW",ePtr(unsafe.Pointer(&m)),0,0,0))
  if res<=0{return false,errors.New("native entry message loop ended before decision")}
  if m.Message==0x0100&&(m.Hwnd==hwnd||m.Hwnd==win.confirm||m.Hwnd==win.cancel){
   switch m.WParam{
   case 0x1B:win.finish(false);continue
   case 0x0D:win.finish(eU("GetFocus")!=win.cancel);continue
   case 0x09:if eU("GetFocus")==win.confirm{eU("SetFocus",win.cancel)}else{eU("SetFocus",win.confirm)};continue
   }
  }
  eU("TranslateMessage",ePtr(unsafe.Pointer(&m)));eU("DispatchMessageW",ePtr(unsafe.Pointer(&m)))
 }
 return win.accepted,nil
}
