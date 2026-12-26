package main

import (
 "fmt"
 "encoding/json"
 "os"
 "runtime"
 webview "github.com/jchv/go-webview2"
)

func main() {
 if len(os.Args)!=2 { os.Exit(2) }
 runtime.LockOSThread()
 defer runtime.UnlockOSThread()
 w:=webview.NewWithOptions(webview.WebViewOptions{Debug:false,AutoFocus:true,WindowOptions:webview.WindowOptions{Title:"ZEUVORYX provider diagnostic WebView2",Width:620,Height:400}})
 if w==nil { panic("WebView2 creation failed") }
 defer w.Destroy()
 if err:=w.Bind("zvxDiagReady",func() error{
  f,err:=os.OpenFile(os.Args[1],os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
  if err!=nil{return err}
  _,err=fmt.Fprintf(f,"pid=%d\nroot=%d\n",os.Getpid(),uintptr(w.Window()))
  closeErr:=f.Close()
  if err!=nil{return err};return closeErr
 });err!=nil{panic(err)}
 if err:=w.Bind("zvxDiagProof",func(value string,result string) error{
  if value=="" || result!="ZVX_UIA_WEBVIEW_RESULT:"+value{return fmt.Errorf("invalid DOM event")}
  f,err:=os.OpenFile(os.Args[1]+".event",os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
  if err!=nil{return err}
  err=json.NewEncoder(f).Encode(map[string]interface{}{"value":value,"result":result,"pid":os.Getpid()})
  closeErr:=f.Close()
  if err!=nil{return err};return closeErr
 });err!=nil{panic(err)}
 w.SetHtml("<!doctype html><html lang='en'><head><meta charset='utf-8'></head><body><button id='diagToggle' aria-controls='diagDetails' aria-expanded='false'>ZVX_UIA_DISCLOSURE</button><div id='diagDetails' hidden><label for='diagEdit'>ZVX_UIA_WEBVIEW_EDIT</label><input id='diagEdit' value='ZVX_UIA_WEBVIEW_TEXT'><button id='diagButton'>ZVX_UIA_WEBVIEW_BUTTON</button><p id='diagResult'>ZVX_UIA_WEBVIEW_RESULT</p></div><script>const toggle=document.getElementById('diagToggle'),details=document.getElementById('diagDetails');toggle.addEventListener('click',()=>{details.hidden=!details.hidden;toggle.setAttribute('aria-expanded',String(!details.hidden))});document.getElementById('diagButton').addEventListener('click',()=>{const value=document.getElementById('diagEdit').value;const result='ZVX_UIA_WEBVIEW_RESULT:'+value;document.getElementById('diagResult').textContent=result;window.zvxDiagProof(value,document.getElementById('diagResult').textContent)});window.addEventListener('DOMContentLoaded',()=>window.zvxDiagReady())</script></body></html>")
 w.Run()
}
